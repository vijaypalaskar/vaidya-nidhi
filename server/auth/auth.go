// Package auth handles multi-tenant authentication, rotating refresh tokens, OTP login, and strict RBAC.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratedge/vaidya-nidhi-server/platform"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookieName = "vn_session"
	sessionLifetime   = 8 * time.Hour
	refreshLifetime   = 30 * 24 * time.Hour
)

type identityCtxKey struct{}

// Identity represents the authenticated principal scoped to one tenant.
type Identity struct {
	TenantID         string `json:"tenant_id"`
	TenantSlug       string `json:"tenant_slug"`
	TenantName       string `json:"tenant_name"`
	Username         string `json:"username"`
	FullName         string `json:"full_name"`
	Role             string `json:"role"`
	SubRole          string `json:"sub_role,omitempty"`
	Department       string `json:"department,omitempty"`
	Phone            string `json:"phone,omitempty"`
	ImpersonatedBy   string `json:"impersonated_by,omitempty"`
	ImpersonatedRole string `json:"impersonated_role,omitempty"`
}

// IdentityFromContext extracts the authenticated Identity from request context.
func IdentityFromContext(ctx context.Context) Identity {
	if id, ok := ctx.Value(identityCtxKey{}).(Identity); ok {
		return id
	}
	return Identity{}
}

// Service manages multi-tenant sessions, accounts, and RBAC middleware.
type Service struct {
	pool         *pgxpool.Pool
	logger       *log.Logger
	cookieSecure bool
}

// NewService constructs a new Auth service.
func NewService(cookieSecure bool, logger *log.Logger, pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, logger: logger, cookieSecure: cookieSecure}
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// RegisterRoutes registers auth endpoints on mux.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("POST /api/auth/refresh", s.refresh)
	mux.HandleFunc("POST /api/auth/otp/request", s.requestOTP)
	mux.HandleFunc("POST /api/auth/otp/verify", s.verifyOTP)
	mux.HandleFunc("GET /api/session", s.session)
	mux.HandleFunc("POST /api/auth/change-password", s.changePassword)
	mux.HandleFunc("POST /api/auth/impersonate/{id}", s.impersonateUser)
	mux.HandleFunc("POST /api/auth/stop-impersonation", s.stopImpersonation)
	mux.HandleFunc("GET /api/users", s.listUsers)
	mux.HandleFunc("GET /api/users/export.csv", s.exportUsersCSV)
	mux.HandleFunc("POST /api/users", s.createUser)
	mux.HandleFunc("PATCH /api/users/{id}", s.updateUser)
}

func isPublicRoute(method, path string) bool {
	if path == "/api/healthz" || path == "/api/docs" || path == "/api/openapi.yaml" {
		return true
	}
	if method == http.MethodPost && (path == "/api/login" || path == "/api/logout" ||
		path == "/api/auth/refresh" || path == "/api/auth/otp/request" || path == "/api/auth/otp/verify") {
		return true
	}
	if strings.HasPrefix(path, "/api/public/") || strings.HasPrefix(path, "/api/webhooks/") {
		return true
	}
	return false
}

func extractBearerOrCookie(r *http.Request) string {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
		return strings.TrimSpace(authz[7:])
	}
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		return c.Value
	}
	return ""
}

// Middleware authenticates requests, injects tenant_id + Identity into context, and enforces RBAC.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") || isPublicRoute(r.Method, r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		token := extractBearerOrCookie(r)
		if token == "" {
			platform.WriteError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		var id Identity
		err := s.pool.QueryRow(r.Context(), `
			SELECT s.tenant_id::text, t.slug, t.name, s.username, s.full_name, s.role,
			       COALESCE(u.sub_role,''), COALESCE(u.department,''),
			       COALESCE(s.orig_username,''), COALESCE(s.orig_role,'')
			FROM auth_sessions s
			JOIN tenants t ON t.id = s.tenant_id
			LEFT JOIN user_accounts u ON u.tenant_id = s.tenant_id AND u.username = s.username
			WHERE s.token_hash = $1 AND s.expires_at > NOW() AND t.status <> 'Suspended'
		`, hashToken(token)).Scan(&id.TenantID, &id.TenantSlug, &id.TenantName, &id.Username, &id.FullName, &id.Role, &id.SubRole, &id.Department, &id.ImpersonatedBy, &id.ImpersonatedRole)
		if err != nil {
			platform.WriteError(w, http.StatusUnauthorized, "session expired or invalid")
			return
		}
		if !s.canAccessDynamic(r.Context(), id.TenantID, id.Role, r.Method, r.URL.Path) {
			platform.WriteError(w, http.StatusForbidden, "role not permitted for this action")
			return
		}
		ctx := context.WithValue(r.Context(), identityCtxKey{}, id)
		ctx = platform.WithTenantID(ctx, id.TenantID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Service) issueSession(ctx context.Context, w http.ResponseWriter, id Identity) (map[string]any, error) {
	accessRaw, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	refreshRaw, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	accessExp := time.Now().UTC().Add(sessionLifetime)
	refreshExp := time.Now().UTC().Add(refreshLifetime)
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO auth_sessions (token_hash, tenant_id, username, role, full_name, expires_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6)
	`, hashToken(accessRaw), id.TenantID, id.Username, id.Role, id.FullName, accessExp); err != nil {
		return nil, err
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO refresh_tokens (token_hash, tenant_id, username, role, expires_at)
		VALUES ($1, $2::uuid, $3, $4, $5)
	`, hashToken(refreshRaw), id.TenantID, id.Username, id.Role, refreshExp); err != nil {
		return nil, err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    accessRaw,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  accessExp,
	})
	return map[string]any{
		"tenant_id":     id.TenantID,
		"tenant_slug":   id.TenantSlug,
		"tenant_name":   id.TenantName,
		"username":      id.Username,
		"full_name":     id.FullName,
		"role":          id.Role,
		"sub_role":      id.SubRole,
		"department":    id.Department,
		"token":         accessRaw,
		"refresh_token": refreshRaw,
		"expires_at":    accessExp.Format(time.RFC3339),
	}, nil
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TenantSlug string `json:"tenant_slug"`
		Username   string `json:"username"`
		Password   string `json:"password"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	username := strings.TrimSpace(in.Username)
	if username == "" || in.Password == "" {
		platform.WriteError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	slug := strings.TrimSpace(in.TenantSlug)
	var id Identity
	var hash string
	var err error
	if slug != "" {
		err = s.pool.QueryRow(r.Context(), `
			SELECT u.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.role, COALESCE(u.sub_role,''), u.department, u.password_hash
			FROM user_accounts u
			JOIN tenants t ON t.id = u.tenant_id
			WHERE LOWER(t.slug) = LOWER($1) AND LOWER(u.username) = LOWER($2) AND u.active = TRUE AND t.status <> 'Suspended'
		`, slug, username).Scan(&id.TenantID, &id.TenantSlug, &id.TenantName, &id.Username, &id.FullName, &id.Role, &id.SubRole, &id.Department, &hash)
	} else {
		err = s.pool.QueryRow(r.Context(), `
			SELECT u.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.role, COALESCE(u.sub_role,''), u.department, u.password_hash
			FROM user_accounts u
			JOIN tenants t ON t.id = u.tenant_id
			WHERE LOWER(u.username) = LOWER($1) AND u.active = TRUE AND t.status <> 'Suspended'
			ORDER BY (t.slug = 'platform') DESC, u.id ASC LIMIT 1
		`, username).Scan(&id.TenantID, &id.TenantSlug, &id.TenantName, &id.Username, &id.FullName, &id.Role, &id.SubRole, &id.Department, &hash)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		platform.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err != nil {
		platform.DatabaseError(s.logger, w, "login lookup", err)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		platform.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	resp, err := s.issueSession(r.Context(), w, id)
	if err != nil {
		platform.DatabaseError(s.logger, w, "issue session", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, resp)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if token := extractBearerOrCookie(r); token != "" {
		_, _ = s.pool.Exec(r.Context(), `DELETE FROM auth_sessions WHERE token_hash = $1`, hashToken(token))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) refresh(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.RefreshToken) == "" {
		platform.WriteError(w, http.StatusBadRequest, "refresh_token required")
		return
	}
	oldHash := hashToken(strings.TrimSpace(in.RefreshToken))
	var id Identity
	err := s.pool.QueryRow(r.Context(), `
		SELECT r.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.role, u.department
		FROM refresh_tokens r
		JOIN tenants t ON t.id = r.tenant_id
		JOIN user_accounts u ON u.tenant_id = r.tenant_id AND u.username = r.username
		WHERE r.token_hash = $1 AND r.revoked = FALSE AND r.expires_at > NOW() AND u.active = TRUE
	`, oldHash).Scan(&id.TenantID, &id.TenantSlug, &id.TenantName, &id.Username, &id.FullName, &id.Role, &id.Department)
	if err != nil {
		platform.WriteError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE refresh_tokens SET revoked = TRUE WHERE token_hash = $1`, oldHash)
	resp, err := s.issueSession(r.Context(), w, id)
	if err != nil {
		platform.DatabaseError(s.logger, w, "rotate refresh session", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, resp)
}

func (s *Service) requestOTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TenantSlug string `json:"tenant_slug"`
		Phone      string `json:"phone"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	phone := strings.TrimSpace(in.Phone)
	if len(phone) < 10 {
		platform.WriteError(w, http.StatusBadRequest, "valid phone number required")
		return
	}
	// Resolve tenant (defaults to endoworld demo if slug omitted).
	slug := strings.TrimSpace(in.TenantSlug)
	if slug == "" {
		slug = "endoworld"
	}
	var tenantID string
	if err := s.pool.QueryRow(r.Context(), `SELECT id::text FROM tenants WHERE LOWER(slug) = LOWER($1)`, slug).Scan(&tenantID); err != nil {
		platform.WriteError(w, http.StatusNotFound, "hospital tenant not found")
		return
	}
	code := "123456"
	devMsg := " (use 123456 in dev mode)"
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		n, err := rand.Int(rand.Reader, big.NewInt(900000))
		if err != nil {
			platform.WriteError(w, http.StatusInternalServerError, "could not generate OTP")
			return
		}
		code = fmt.Sprintf("%06d", n.Int64()+100000)
		devMsg = ""
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	_, _ = s.pool.Exec(r.Context(), `
		INSERT INTO otp_challenges (tenant_id, phone, code_hash, expires_at)
		VALUES ($1::uuid, $2, $3, NOW() + INTERVAL '10 minutes')
	`, tenantID, phone, string(hash))
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"message": "OTP queued for delivery via SMS/WhatsApp" + devMsg + ".",
	})
}

func (s *Service) verifyOTP(w http.ResponseWriter, r *http.Request) {
	var in struct {
		TenantSlug string `json:"tenant_slug"`
		Phone      string `json:"phone"`
		Code       string `json:"code"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	slug := strings.TrimSpace(in.TenantSlug)
	if slug == "" {
		slug = "endoworld"
	}
	var challengeID int64
	var attempts int
	var codeHash string
	var tenantID, tenantSlug, tenantName string
	err := s.pool.QueryRow(r.Context(), `
		SELECT o.id, o.attempts, o.code_hash, t.id::text, t.slug, t.name
		FROM otp_challenges o
		JOIN tenants t ON t.id = o.tenant_id
		WHERE LOWER(t.slug) = LOWER($1) AND o.phone = $2 AND o.consumed = FALSE AND o.expires_at > NOW()
		ORDER BY o.created_at DESC LIMIT 1
	`, slug, strings.TrimSpace(in.Phone)).Scan(&challengeID, &attempts, &codeHash, &tenantID, &tenantSlug, &tenantName)
	if err != nil {
		platform.WriteError(w, http.StatusUnauthorized, "invalid or expired OTP")
		return
	}
	if attempts >= 5 {
		_, _ = s.pool.Exec(r.Context(), `UPDATE otp_challenges SET consumed = TRUE WHERE id = $1`, challengeID)
		platform.WriteError(w, http.StatusTooManyRequests, "OTP locked after 5 failed attempts; request a new OTP")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(codeHash), []byte(strings.TrimSpace(in.Code))) != nil {
		_, _ = s.pool.Exec(r.Context(), `UPDATE otp_challenges SET attempts = attempts + 1 WHERE id = $1`, challengeID)
		platform.WriteError(w, http.StatusUnauthorized, "invalid or expired OTP")
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE otp_challenges SET consumed = TRUE WHERE id = $1`, challengeID)
	var id Identity
	err = s.pool.QueryRow(r.Context(), `
		SELECT tenant_id::text, username, full_name, role, department
		FROM user_accounts WHERE tenant_id = $1::uuid AND phone = $2 AND active = TRUE LIMIT 1
	`, tenantID, strings.TrimSpace(in.Phone)).Scan(&id.TenantID, &id.Username, &id.FullName, &id.Role, &id.Department)
	if errors.Is(err, pgx.ErrNoRows) {
		id = Identity{
			TenantID:   tenantID,
			TenantSlug: tenantSlug,
			TenantName: tenantName,
			Username:   "patient." + strings.TrimSpace(in.Phone),
			FullName:   "Patient " + strings.TrimSpace(in.Phone),
			Role:       "Patient",
			Phone:      strings.TrimSpace(in.Phone),
		}
	} else if err != nil {
		platform.DatabaseError(s.logger, w, "otp user lookup", err)
		return
	} else {
		id.TenantSlug = tenantSlug
		id.TenantName = tenantName
	}
	resp, err := s.issueSession(r.Context(), w, id)
	if err != nil {
		platform.DatabaseError(s.logger, w, "issue otp session", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, resp)
}

func (s *Service) session(w http.ResponseWriter, r *http.Request) {
	id := IdentityFromContext(r.Context())
	if id.Username == "" {
		platform.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var planName, licenseType string
	_ = s.pool.QueryRow(r.Context(), `
		SELECT COALESCE(s.plan_name, t.plan, 'Starter'), COALESCE(s.license_type, 'Subscription')
		FROM tenants t LEFT JOIN saas_subscriptions s ON s.tenant_id = t.id
		WHERE t.id = $1::uuid
	`, id.TenantID).Scan(&planName, &licenseType)
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"tenant_id":         id.TenantID,
		"tenant_slug":       id.TenantSlug,
		"tenant_name":       id.TenantName,
		"username":          id.Username,
		"full_name":         id.FullName,
		"role":              id.Role,
		"sub_role":          id.SubRole,
		"department":        id.Department,
		"phone":             id.Phone,
		"impersonated_by":   id.ImpersonatedBy,
		"impersonated_role": id.ImpersonatedRole,
		"plan_name":         planName,
		"license_type":      licenseType,
	})
}

func (s *Service) changePassword(w http.ResponseWriter, r *http.Request) {
	id := IdentityFromContext(r.Context())
	var in struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if len(in.NewPassword) < 8 {
		platform.WriteError(w, http.StatusBadRequest, "new password must be at least 8 characters")
		return
	}
	var currentHash string
	if err := s.pool.QueryRow(r.Context(), `SELECT password_hash FROM user_accounts WHERE tenant_id=$1::uuid AND username=$2`, id.TenantID, id.Username).Scan(&currentHash); err != nil {
		platform.WriteError(w, http.StatusNotFound, "account not found")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(in.CurrentPassword)) != nil {
		platform.WriteError(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), 10)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "could not update password")
		return
	}
	_, _ = s.pool.Exec(r.Context(), `UPDATE user_accounts SET password_hash=$3, updated_at=NOW() WHERE tenant_id=$1::uuid AND username=$2`, id.TenantID, id.Username, string(newHash))
	platform.WriteJSON(w, http.StatusOK, map[string]any{"updated": true})
}

func deptManagerAllowedRoles(actorRole string) []string {
	switch actorRole {
	case "Pharmacist", "StoreManager":
		return []string{"Pharmacist", "StoreManager"}
	case "CanteenStaff":
		return []string{"CanteenStaff", "Dietitian"}
	case "LabTech", "Radiologist":
		return []string{"LabTech", "Radiologist", "Phlebotomist"}
	default:
		return nil
	}
}

func canManageTargetRole(actorRole, targetRole string) bool {
	if actorRole == "SuperAdmin" {
		return targetRole != ""
	}
	if actorRole == "HospitalAdmin" || actorRole == "MedicalSuperintendent" {
		return targetRole != "" && targetRole != "SuperAdmin"
	}
	if actorRole == "HR" {
		return targetRole != "" && targetRole != "SuperAdmin" && targetRole != "HospitalAdmin" && targetRole != "MedicalSuperintendent"
	}
	for _, r := range deptManagerAllowedRoles(actorRole) {
		if r == targetRole {
			return true
		}
	}
	return false
}

func (s *Service) impersonateUser(w http.ResponseWriter, r *http.Request) {
	actor := IdentityFromContext(r.Context())
	if actor.Role != "SuperAdmin" && actor.Role != "HospitalAdmin" && actor.Role != "MedicalSuperintendent" {
		platform.WriteError(w, http.StatusForbidden, "only SuperAdmin, HospitalAdmin, or MedicalSuperintendent can use Login As")
		return
	}
	uid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var targetTenantID, targetSlug, targetName, targetUsername, targetFull, targetRole, targetSub, targetDept string
	var active bool
	err = s.pool.QueryRow(r.Context(), `
		SELECT u.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.role, COALESCE(u.sub_role,''), COALESCE(u.department,''), u.active
		FROM user_accounts u JOIN tenants t ON t.id = u.tenant_id
		WHERE u.id = $1
	`, uid).Scan(&targetTenantID, &targetSlug, &targetName, &targetUsername, &targetFull, &targetRole, &targetSub, &targetDept, &active)
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "user not found")
		return
	}
	if !active {
		platform.WriteError(w, http.StatusBadRequest, "cannot login as an inactive user")
		return
	}
	if actor.Role != "SuperAdmin" {
		if targetTenantID != actor.TenantID || targetRole == "SuperAdmin" {
			platform.WriteError(w, http.StatusForbidden, "not allowed to login as this user")
			return
		}
	}
	token := extractBearerOrCookie(r)
	if token == "" {
		platform.WriteError(w, http.StatusUnauthorized, "session token required")
		return
	}
	// Preserve original admin identity if not already impersonating
	_, err = s.pool.Exec(r.Context(), `
		UPDATE auth_sessions
		SET orig_tenant_id = COALESCE(orig_tenant_id, $2::uuid),
		    orig_username  = CASE WHEN orig_username = '' THEN $3 ELSE orig_username END,
		    orig_role      = CASE WHEN orig_role = '' THEN $4 ELSE orig_role END,
		    orig_full_name = CASE WHEN orig_full_name = '' THEN $5 ELSE orig_full_name END,
		    tenant_id = $6::uuid,
		    username  = $7,
		    full_name = $8,
		    role      = $9
		WHERE token_hash = $1
	`, hashToken(token), actor.TenantID, actor.Username, actor.Role, actor.FullName,
		targetTenantID, targetUsername, targetFull, targetRole)
	if err != nil {
		platform.DatabaseError(s.logger, w, "impersonate user", err)
		return
	}
	// Audit trail
	_, _ = s.pool.Exec(r.Context(), `
		INSERT INTO audit_logs (tenant_id, actor_username, actor_role, action, entity_type, entity_id, details)
		VALUES ($1::uuid, $2, $3, 'IMPERSONATE_LOGIN', 'user_accounts', $4, $5)
	`, targetTenantID, actor.Username, actor.Role, fmt.Sprintf("%d", uid), fmt.Sprintf("Direct login as %s (%s)", targetUsername, targetRole))

	platform.WriteJSON(w, http.StatusOK, Identity{
		TenantID: targetTenantID, TenantSlug: targetSlug, TenantName: targetName,
		Username: targetUsername, FullName: targetFull, Role: targetRole,
		SubRole: targetSub, Department: targetDept,
		ImpersonatedBy: actor.Username, ImpersonatedRole: actor.Role,
	})
}

func (s *Service) stopImpersonation(w http.ResponseWriter, r *http.Request) {
	token := extractBearerOrCookie(r)
	if token == "" {
		platform.WriteError(w, http.StatusUnauthorized, "session required")
		return
	}
	var origTID, origUser, origRole, origFull string
	err := s.pool.QueryRow(r.Context(), `
		SELECT COALESCE(orig_tenant_id::text,''), COALESCE(orig_username,''), COALESCE(orig_role,''), COALESCE(orig_full_name,'')
		FROM auth_sessions WHERE token_hash = $1
	`, hashToken(token)).Scan(&origTID, &origUser, &origRole, &origFull)
	if err != nil || origTID == "" || origUser == "" {
		platform.WriteError(w, http.StatusBadRequest, "no active impersonation session")
		return
	}
	_, err = s.pool.Exec(r.Context(), `
		UPDATE auth_sessions
		SET tenant_id = orig_tenant_id,
		    username  = orig_username,
		    full_name = orig_full_name,
		    role      = orig_role,
		    orig_tenant_id = NULL,
		    orig_username  = '',
		    orig_role      = '',
		    orig_full_name = ''
		WHERE token_hash = $1
	`, hashToken(token))
	if err != nil {
		platform.DatabaseError(s.logger, w, "stop impersonation", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"restored": true, "username": origUser, "role": origRole})
}

func (s *Service) listUsers(w http.ResponseWriter, r *http.Request) {
	id := IdentityFromContext(r.Context())
	tenantFilter := strings.TrimSpace(r.URL.Query().Get("tenant_id"))
	deptRoles := deptManagerAllowedRoles(id.Role)

	var (
		rows pgx.Rows
		err  error
	)
	if id.Role == "SuperAdmin" && (tenantFilter == "" || tenantFilter == "all") {
		rows, err = s.pool.Query(r.Context(), `
			SELECT u.id, u.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.email, u.phone, u.role, COALESCE(u.sub_role,''), u.department, u.specialization, u.active, u.created_at
			FROM user_accounts u JOIN tenants t ON t.id = u.tenant_id
			ORDER BY t.name, u.role, u.full_name
		`)
	} else if id.Role == "SuperAdmin" && tenantFilter != "" {
		rows, err = s.pool.Query(r.Context(), `
			SELECT u.id, u.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.email, u.phone, u.role, COALESCE(u.sub_role,''), u.department, u.specialization, u.active, u.created_at
			FROM user_accounts u JOIN tenants t ON t.id = u.tenant_id
			WHERE u.tenant_id = $1::uuid
			ORDER BY u.role, u.full_name
		`, tenantFilter)
	} else if len(deptRoles) > 0 {
		rows, err = s.pool.Query(r.Context(), `
			SELECT u.id, u.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.email, u.phone, u.role, COALESCE(u.sub_role,''), u.department, u.specialization, u.active, u.created_at
			FROM user_accounts u JOIN tenants t ON t.id = u.tenant_id
			WHERE u.tenant_id = $1::uuid AND u.role = ANY($2)
			ORDER BY u.role, u.full_name
		`, id.TenantID, deptRoles)
	} else {
		rows, err = s.pool.Query(r.Context(), `
			SELECT u.id, u.tenant_id::text, t.slug, t.name, u.username, u.full_name, u.email, u.phone, u.role, COALESCE(u.sub_role,''), u.department, u.specialization, u.active, u.created_at
			FROM user_accounts u JOIN tenants t ON t.id = u.tenant_id
			WHERE u.tenant_id = $1::uuid ORDER BY u.role, u.full_name
		`, id.TenantID)
	}
	if err != nil {
		platform.DatabaseError(s.logger, w, "list users", err)
		return
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var uid int64
		var tid, tslug, tname, u, fn, em, ph, role, srole, dept, spec string
		var active bool
		var ca time.Time
		if err := rows.Scan(&uid, &tid, &tslug, &tname, &u, &fn, &em, &ph, &role, &srole, &dept, &spec, &active, &ca); err != nil {
			continue
		}
		out = append(out, map[string]any{
			"id": uid, "tenant_id": tid, "tenant_slug": tslug, "tenant_name": tname,
			"username": u, "full_name": fn, "email": em, "phone": ph,
			"role": role, "sub_role": srole, "department": dept, "specialization": spec, "active": active, "created_at": ca,
		})
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (s *Service) createUser(w http.ResponseWriter, r *http.Request) {
	actor := IdentityFromContext(r.Context())
	var in struct {
		Username       string `json:"username"`
		FullName       string `json:"full_name"`
		Email          string `json:"email"`
		Phone          string `json:"phone"`
		Password       string `json:"password"`
		Role           string `json:"role"`
		SubRole        string `json:"sub_role"`
		Department     string `json:"department"`
		Specialization string `json:"specialization"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if strings.TrimSpace(in.Username) == "" || len(in.Password) < 8 || strings.TrimSpace(in.FullName) == "" {
		platform.WriteError(w, http.StatusBadRequest, "username, full_name, and password (min 8 chars) are required")
		return
	}
	targetRole := strings.TrimSpace(in.Role)
	// Server-side privilege escalation guard (includes dept-scoped managers)
	if !canManageTargetRole(actor.Role, targetRole) {
		platform.WriteError(w, http.StatusForbidden, "not permitted to assign role "+targetRole)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), 10)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	var uid int64
	err = s.pool.QueryRow(r.Context(), `
		INSERT INTO user_accounts (tenant_id, username, full_name, email, phone, password_hash, role, sub_role, department, specialization, created_by)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`, actor.TenantID, strings.TrimSpace(in.Username), strings.TrimSpace(in.FullName),
		strings.TrimSpace(in.Email), strings.TrimSpace(in.Phone), string(hash),
		targetRole, strings.TrimSpace(in.SubRole), strings.TrimSpace(in.Department), strings.TrimSpace(in.Specialization), actor.Username).Scan(&uid)
	if err != nil {
		platform.WriteError(w, http.StatusConflict, "username already exists or invalid role")
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": uid, "username": in.Username, "role": in.Role})
}

func (s *Service) exportUsersCSV(w http.ResponseWriter, r *http.Request) {
	actor := IdentityFromContext(r.Context())
	out := make([][]string, 0)
	rows, err := s.pool.Query(r.Context(), `
		SELECT username, full_name, role, department, specialization, phone, email, active
		FROM user_accounts WHERE tenant_id = $1::uuid ORDER BY role, full_name
	`, actor.TenantID)
	if err != nil {
		platform.DatabaseError(s.logger, w, "export users csv", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var u, fn, role, dept, spec, ph, em string
		var act bool
		if rows.Scan(&u, &fn, &role, &dept, &spec, &ph, &em, &act) == nil {
			status := "Active"
			if !act {
				status = "Inactive"
			}
			out = append(out, []string{u, fn, role, dept, spec, ph, em, status})
		}
	}
	platform.WriteCSV(w, "users.csv", []string{"Username", "FullName", "Role", "Department", "Specialization", "Phone", "Email", "Status"}, out)
}

func (s *Service) updateUser(w http.ResponseWriter, r *http.Request) {
	actor := IdentityFromContext(r.Context())
	uid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var in struct {
		FullName       *string `json:"full_name"`
		Email          *string `json:"email"`
		Phone          *string `json:"phone"`
		Role           *string `json:"role"`
		SubRole        *string `json:"sub_role"`
		Department     *string `json:"department"`
		Specialization *string `json:"specialization"`
		Active         *bool   `json:"active"`
		NewPassword    string  `json:"new_password"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	var targetUsername, currentRole string
	targetTenant := actor.TenantID
	if actor.Role == "SuperAdmin" {
		err = s.pool.QueryRow(r.Context(), `SELECT tenant_id::text, username, role FROM user_accounts WHERE id = $1`, uid).Scan(&targetTenant, &targetUsername, &currentRole)
	} else {
		err = s.pool.QueryRow(r.Context(), `SELECT username, role FROM user_accounts WHERE tenant_id = $1::uuid AND id = $2`, actor.TenantID, uid).Scan(&targetUsername, &currentRole)
	}
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "user not found")
		return
	}
	// Server-side privilege escalation guard on target & requested role
	if !canManageTargetRole(actor.Role, currentRole) {
		platform.WriteError(w, http.StatusForbidden, "not permitted to modify a "+currentRole+" account")
		return
	}
	if in.Role != nil && !canManageTargetRole(actor.Role, strings.TrimSpace(*in.Role)) {
		platform.WriteError(w, http.StatusForbidden, "not permitted to assign role "+strings.TrimSpace(*in.Role))
		return
	}
	if in.NewPassword != "" {
		if len(in.NewPassword) < 8 {
			platform.WriteError(w, http.StatusBadRequest, "new_password must be at least 8 characters")
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), 10)
		if err != nil {
			platform.WriteError(w, http.StatusInternalServerError, "could not hash password")
			return
		}
		_, _ = s.pool.Exec(r.Context(), `UPDATE user_accounts SET password_hash = $3, updated_at = NOW() WHERE tenant_id = $1::uuid AND id = $2`, targetTenant, uid, string(hash))
		_, _ = s.pool.Exec(r.Context(), `DELETE FROM auth_sessions WHERE tenant_id = $1::uuid AND username = $2`, targetTenant, targetUsername)
	}
	_, err = s.pool.Exec(r.Context(), `
		UPDATE user_accounts
		SET full_name      = COALESCE($3, full_name),
		    email          = COALESCE($4, email),
		    phone          = COALESCE($5, phone),
		    role           = COALESCE($6, role),
		    sub_role       = COALESCE($10, sub_role),
		    department     = COALESCE($7, department),
		    specialization = COALESCE($8, specialization),
		    active         = COALESCE($9, active),
		    updated_at     = NOW()
		WHERE tenant_id = $1::uuid AND id = $2
	`, targetTenant, uid, in.FullName, in.Email, in.Phone, in.Role, in.Department, in.Specialization, in.Active, in.SubRole)
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid role or update failed")
		return
	}
	if in.Active != nil && !*in.Active {
		_, _ = s.pool.Exec(r.Context(), `DELETE FROM auth_sessions WHERE tenant_id = $1::uuid AND username = $2`, targetTenant, targetUsername)
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": uid, "username": targetUsername, "updated": true})
}
