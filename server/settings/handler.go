// Package settings manages per-tenant encrypted provider_settings (AI Gemini/OpenAI, WhatsApp, ABDM, Razorpay).
package settings

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/notifications/providers"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts tenant provider configuration endpoints.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/settings/providers", h.listProviders)
	mux.HandleFunc("PUT /api/settings/providers/{provider}", h.saveProvider)
}

func (h *handler) listProviders(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT provider, enabled, config, (secrets_encrypted IS NOT NULL) AS has_secrets, updated_by, updated_at
			FROM provider_settings WHERE tenant_id = $1::uuid ORDER BY provider
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p, ub string
			var en, hs bool
			var cfg json.RawMessage
			var ua time.Time
			if rows.Scan(&p, &en, &cfg, &hs, &ub, &ua) == nil {
				items = append(items, map[string]any{
					"provider": p, "enabled": en, "config": cfg,
					"has_secrets": hs, "updated_by": ub, "updated_at": ua,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) saveProvider(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	prov := r.PathValue("provider")
	var in struct {
		Enabled bool              `json:"enabled"`
		Config  map[string]any    `json:"config"`
		Secrets map[string]string `json:"secrets"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	enc, err := providers.EncryptSecrets(in.Secrets)
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	cfgRaw, _ := json.Marshal(in.Config)
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO provider_settings (tenant_id, provider, enabled, config, secrets_encrypted, updated_by, updated_at)
			VALUES ($1::uuid, $2, $3, COALESCE($4,'{}'::jsonb), $5, $6, NOW())
			ON CONFLICT (tenant_id, provider) DO UPDATE
			SET enabled = EXCLUDED.enabled,
			    config = EXCLUDED.config,
			    secrets_encrypted = COALESCE(EXCLUDED.secrets_encrypted, provider_settings.secrets_encrypted),
			    updated_by = EXCLUDED.updated_by,
			    updated_at = NOW()
		`, id.TenantID, prov, in.Enabled, cfgRaw, enc, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save provider settings", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"provider": prov, "enabled": in.Enabled, "encrypted": len(enc) > 0})
}
