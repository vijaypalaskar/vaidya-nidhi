// Package providers manages AES-256-GCM encrypted per-tenant provider_settings
// (AI Gemini/OpenAI, WhatsApp Cloud API, SMS, Email, ABDM, Razorpay) mirrored from kasliwal-poorva.
package providers

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

// ProviderConfig holds the decrypted configuration and secrets for one tenant provider row.
type ProviderConfig struct {
	Provider string            `json:"provider"`
	Enabled  bool              `json:"enabled"`
	Config   map[string]any    `json:"config"`
	Secrets  map[string]string `json:"-"`
}

// DeriveKey derives a 32-byte AES-256 key from PROVIDER_SECRETS_KEY in .env.
func DeriveKey() ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("PROVIDER_SECRETS_KEY"))
	if len(raw) < 16 {
		return nil, errors.New("PROVIDER_SECRETS_KEY must be at least 16 characters")
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:], nil
}

// EncryptSecrets seals a secret map using AES-256-GCM with a random nonce prefix.
func EncryptSecrets(secrets map[string]string) ([]byte, error) {
	if len(secrets) == 0 {
		return nil, nil
	}
	key, err := DeriveKey()
	if err != nil {
		return nil, err
	}
	plain, err := json.Marshal(secrets)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

// DecryptSecrets opens an AES-256-GCM encrypted secrets blob.
func DecryptSecrets(blob []byte) (map[string]string, error) {
	if len(blob) == 0 {
		return map[string]string{}, nil
	}
	key, err := DeriveKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(blob) < ns {
		return nil, errors.New("ciphertext too short")
	}
	plain, err := gcm.Open(nil, blob[:ns], blob[ns:], nil)
	if err != nil {
		return nil, err
	}
	var out map[string]string
	if err := json.Unmarshal(plain, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// LoadTenantConfig loads and decrypts a tenant's provider_settings row.
func LoadTenantConfig(ctx context.Context, pool *pgxpool.Pool, tenantID, provider string) (ProviderConfig, bool, error) {
	var cfg ProviderConfig
	var cfgRaw []byte
	var enc []byte
	err := platform.WithTenantTx(ctx, pool, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT provider, enabled, config, secrets_encrypted
			FROM provider_settings WHERE tenant_id = $1::uuid AND provider = $2
		`, tenantID, provider).Scan(&cfg.Provider, &cfg.Enabled, &cfgRaw, &enc)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderConfig{}, false, nil
	}
	if err != nil {
		return ProviderConfig{}, false, err
	}
	_ = json.Unmarshal(cfgRaw, &cfg.Config)
	if len(enc) > 0 {
		sec, err := DecryptSecrets(enc)
		if err != nil {
			return cfg, true, err
		}
		cfg.Secrets = sec
	}
	return cfg, true, nil
}
