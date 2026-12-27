// Package notifications handles FCM HTTP v1 push delivery and WhatsApp Business Bot webhooks.
package notifications

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type serviceAccount struct {
	ProjectID   string `json:"project_id"`
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
}

// Service delivers push notifications via FCM HTTP v1 and handles WhatsApp webhooks.
type Service struct {
	pool   *pgxpool.Pool
	logger *log.Logger
	mu     sync.Mutex
	token  string
	expiry time.Time
}

// NewService creates a Notification service.
func NewService(pool *pgxpool.Pool, logger *log.Logger) *Service {
	return &Service{pool: pool, logger: logger}
}

// Configured reports whether FCM credentials exist in environment variables.
func (s *Service) Configured() bool {
	return strings.TrimSpace(os.Getenv("FCM_SERVICE_ACCOUNT_FILE")) != "" ||
		strings.TrimSpace(os.Getenv("FCM_SERVICE_ACCOUNT_JSON")) != ""
}

// RegisterRoutes mounts device token registration and WhatsApp webhook routes.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/mobile/devices", s.registerDevice)
	mux.HandleFunc("GET /api/webhooks/whatsapp", s.whatsappVerify)
	mux.HandleFunc("POST /api/webhooks/whatsapp", s.whatsappBotWebhook)
}

func (s *Service) registerDevice(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		FCMToken string `json:"fcm_token"`
		AppKind  string `json:"app_kind"`
		Platform string `json:"platform"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.FCMToken) == "" {
		platform.WriteError(w, http.StatusBadRequest, "fcm_token required")
		return
	}
	if in.AppKind == "" {
		in.AppKind = "consumer"
	}
	if in.Platform == "" {
		in.Platform = "android"
	}
	_, err := s.pool.Exec(r.Context(), `
		INSERT INTO mobile_devices (tenant_id, username, role, app_kind, platform, fcm_token, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (tenant_id, fcm_token) DO UPDATE SET username = EXCLUDED.username, role = EXCLUDED.role, updated_at = NOW()
	`, id.TenantID, id.Username, id.Role, in.AppKind, in.Platform, strings.TrimSpace(in.FCMToken))
	if err != nil {
		platform.DatabaseError(s.logger, w, "register fcm device", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"registered": true})
}

func (s *Service) SendToUser(ctx context.Context, tenantID, username, title, body string) error {
	rows, err := s.pool.Query(ctx, `SELECT fcm_token FROM mobile_devices WHERE tenant_id = $1::uuid AND username = $2 ORDER BY updated_at DESC LIMIT 20`, tenantID, username)
	if err != nil {
		return err
	}
	defer rows.Close()
	tokens := make([]string, 0)
	for rows.Next() {
		var t string
		if rows.Scan(&t) == nil {
			tokens = append(tokens, t)
		}
	}
	return s.send(ctx, tokens, title, body)
}

func (s *Service) SendToRole(ctx context.Context, tenantID, role, title, body string) error {
	rows, err := s.pool.Query(ctx, `SELECT fcm_token FROM mobile_devices WHERE tenant_id = $1::uuid AND role = $2 ORDER BY updated_at DESC LIMIT 100`, tenantID, role)
	if err != nil {
		return err
	}
	defer rows.Close()
	tokens := make([]string, 0)
	for rows.Next() {
		var t string
		if rows.Scan(&t) == nil {
			tokens = append(tokens, t)
		}
	}
	return s.send(ctx, tokens, title, body)
}

func (s *Service) loadServiceAccount() (serviceAccount, error) {
	var raw []byte
	var err error
	if f := strings.TrimSpace(os.Getenv("FCM_SERVICE_ACCOUNT_FILE")); f != "" {
		raw, err = os.ReadFile(f)
	} else if j := strings.TrimSpace(os.Getenv("FCM_SERVICE_ACCOUNT_JSON")); j != "" {
		raw = []byte(j)
	} else {
		return serviceAccount{}, fmt.Errorf("FCM not configured")
	}
	if err != nil {
		return serviceAccount{}, err
	}
	var sa serviceAccount
	if err := json.Unmarshal(raw, &sa); err != nil {
		return serviceAccount{}, err
	}
	sa.PrivateKey = strings.ReplaceAll(sa.PrivateKey, `\n`, "\n")
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	return sa, nil
}

func (s *Service) accessToken(ctx context.Context, sa serviceAccount) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && time.Now().Before(s.expiry.Add(-2*time.Minute)) {
		return s.token, nil
	}
	now := time.Now().Unix()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claimsJSON, _ := json.Marshal(map[string]any{
		"iss":   sa.ClientEmail,
		"scope": "https://www.googleapis.com/auth/firebase.messaging",
		"aud":   sa.TokenURI,
		"iat":   now,
		"exp":   now + 3600,
	})
	unsigned := header + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)
	block, _ := pem.Decode([]byte(sa.PrivateKey))
	if block == nil {
		return "", fmt.Errorf("invalid PEM private key")
	}
	keyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	key := keyAny.(*rsa.PrivateKey)
	h := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, h[:])
	if err != nil {
		return "", err
	}
	assertion := unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	resp, err := (&http.Client{Timeout: 8 * time.Second}).PostForm(sa.TokenURI, form)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var tokResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokResp); err != nil {
		return "", err
	}
	s.token = tokResp.AccessToken
	s.expiry = time.Now().Add(time.Duration(tokResp.ExpiresIn) * time.Second)
	return s.token, nil
}

func (s *Service) send(ctx context.Context, tokens []string, title, body string) error {
	if len(tokens) == 0 || !s.Configured() {
		return nil
	}
	sa, err := s.loadServiceAccount()
	if err != nil {
		return err
	}
	tok, err := s.accessToken(ctx, sa)
	if err != nil {
		return err
	}
	endpoint := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", sa.ProjectID)
	client := &http.Client{Timeout: 6 * time.Second}
	for _, dev := range tokens {
		payload, _ := json.Marshal(map[string]any{
			"message": map[string]any{
				"token":        dev,
				"notification": map[string]string{"title": title, "body": body},
			},
		})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		if resp, err := client.Do(req); err == nil {
			_ = resp.Body.Close()
		}
	}
	return nil
}
