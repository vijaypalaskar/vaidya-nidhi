// Package tenants implements Super-Admin SaaS onboarding, branding, specialty toggles, and legacy migration hooks.
package tenants

import (
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts tenant & Super-Admin endpoints.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/tenants/current", h.currentTenant)
	mux.HandleFunc("GET /api/tenants", h.listTenants)
	mux.HandleFunc("POST /api/tenants", h.createTenant)
	mux.HandleFunc("PUT /api/tenants/{id}/specialties", h.toggleSpecialty)
	mux.HandleFunc("POST /api/tenants/migrate-legacy", h.migrateLegacy)
	mux.HandleFunc("GET /api/public/hospitals/{slug}", h.publicHospital)
	mux.HandleFunc("POST /api/public/hospitals/{slug}/book", h.publicBookOPD)
	mux.HandleFunc("POST /api/public/hospitals/{slug}/report-lookup", h.publicReportLookup)
}

func (h *handler) currentTenant(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var out map[string]any
	var tid, slug, name, domain, city, state, phone, addr, gstin, prefix, primary, accent, logo, hip, rpAcc, plan, status string
	err := h.Pool.QueryRow(r.Context(), `
		SELECT id::text, slug, name, COALESCE(custom_domain,''), city, state, phone, address, gstin,
		       receipt_prefix, theme_primary, theme_accent, logo_url, abdm_hip_id, razorpay_account_id, plan, status
		FROM tenants WHERE id = $1::uuid
	`, id.TenantID).Scan(&tid, &slug, &name, &domain, &city, &state, &phone, &addr, &gstin, &prefix, &primary, &accent, &logo, &hip, &rpAcc, &plan, &status)
	if err != nil {
		platform.DatabaseError(h.Logger, w, "load current tenant", err)
		return
	}
	rows, _ := h.Pool.Query(r.Context(), `SELECT pack_key FROM tenant_specialties WHERE tenant_id = $1::uuid AND enabled = TRUE ORDER BY pack_key`, id.TenantID)
	packs := make([]string, 0)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var pk string
			if rows.Scan(&pk) == nil {
				packs = append(packs, pk)
			}
		}
	}
	out = map[string]any{
		"id": tid, "slug": slug, "name": name, "custom_domain": domain, "city": city, "state": state,
		"phone": phone, "address": addr, "gstin": gstin, "receipt_prefix": prefix,
		"theme_primary": primary, "theme_accent": accent, "logo_url": logo,
		"abdm_hip_id": hip, "razorpay_account_id": rpAcc, "plan": plan, "status": status,
		"enabled_specialties": packs,
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) listTenants(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), `
		SELECT id::text, slug, name, COALESCE(custom_domain,''), city, theme_primary, abdm_hip_id, razorpay_account_id, plan, status, created_at
		FROM tenants ORDER BY created_at DESC
	`)
	if err != nil {
		platform.DatabaseError(h.Logger, w, "list tenants", err)
		return
	}
	defer rows.Close()
	items := make([]map[string]any, 0)
	for rows.Next() {
		var tid, slug, name, domain, city, primary, hip, rpAcc, plan, status string
		var ca time.Time
		if rows.Scan(&tid, &slug, &name, &domain, &city, &primary, &hip, &rpAcc, &plan, &status, &ca) == nil {
			items = append(items, map[string]any{
				"id": tid, "slug": slug, "name": name, "custom_domain": domain, "city": city,
				"theme_primary": primary, "abdm_hip_id": hip, "razorpay_account_id": rpAcc,
				"plan": plan, "status": status, "created_at": ca,
			})
		}
	}
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createTenant(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Slug              string   `json:"slug"`
		Name              string   `json:"name"`
		CustomDomain      string   `json:"custom_domain"`
		City              string   `json:"city"`
		ThemePrimary      string   `json:"theme_primary"`
		ThemeAccent       string   `json:"theme_accent"`
		ABDMHipID         string   `json:"abdm_hip_id"`
		RazorpayAccountID string   `json:"razorpay_account_id"`
		ReceiptPrefix     string   `json:"receipt_prefix"`
		Plan              string   `json:"plan"`
		TenantType        string   `json:"tenant_type"`
		DrugLicenseNo     string   `json:"drug_license_no"`
		Specialties       []string `json:"specialties"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	if slug == "" || strings.TrimSpace(in.Name) == "" {
		platform.WriteError(w, http.StatusBadRequest, "slug and name are required")
		return
	}
	if in.City == "" {
		in.City = "Chhatrapati Sambhajinagar"
	}
	if in.ThemePrimary == "" {
		in.ThemePrimary = "#0F766E"
	}
	if in.ThemeAccent == "" {
		in.ThemeAccent = "#E0A96D"
	}
	if in.ReceiptPrefix == "" {
		in.ReceiptPrefix = strings.ToUpper(slug[:min(3, len(slug))])
	}
	if in.Plan == "" {
		in.Plan = "Pro"
	}
	if in.TenantType == "" {
		in.TenantType = "hospital"
	}
	var tid string
	err := h.Pool.QueryRow(r.Context(), `
		INSERT INTO tenants (slug, name, custom_domain, city, theme_primary, theme_accent, abdm_hip_id, razorpay_account_id, receipt_prefix, plan, tenant_type, drug_license_no)
		VALUES ($1, $2, NULLIF($3,''), $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id::text
	`, slug, strings.TrimSpace(in.Name), strings.TrimSpace(in.CustomDomain), in.City, in.ThemePrimary, in.ThemeAccent, in.ABDMHipID, in.RazorpayAccountID, in.ReceiptPrefix, in.Plan, in.TenantType, in.DrugLicenseNo).Scan(&tid)
	if err != nil {
		platform.WriteError(w, http.StatusConflict, "tenant slug or custom domain already exists")
		return
	}
	for _, pk := range in.Specialties {
		_, _ = h.Pool.Exec(r.Context(), `
			INSERT INTO tenant_specialties (tenant_id, pack_key, enabled) VALUES ($1::uuid, $2, TRUE)
			ON CONFLICT (tenant_id, pack_key) DO UPDATE SET enabled = TRUE
		`, tid, strings.TrimSpace(pk))
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": tid, "slug": slug, "name": in.Name})
}

func (h *handler) toggleSpecialty(w http.ResponseWriter, r *http.Request) {
	tid := r.PathValue("id")
	var in struct {
		PackKey string `json:"pack_key"`
		Enabled bool   `json:"enabled"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if _, err := h.Pool.Exec(r.Context(), `
		INSERT INTO tenant_specialties (tenant_id, pack_key, enabled, updated_at)
		VALUES ($1::uuid, $2, $3, NOW())
		ON CONFLICT (tenant_id, pack_key) DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = NOW()
	`, tid, strings.TrimSpace(in.PackKey), in.Enabled); err != nil {
		platform.DatabaseError(h.Logger, w, "toggle specialty", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"tenant_id": tid, "pack_key": in.PackKey, "enabled": in.Enabled})
}

func (h *handler) migrateLegacy(w http.ResponseWriter, r *http.Request) {
	var in struct {
		SourceSystem string `json:"source_system"` // Palash | LegacySQL | CSV
		TenantSlug   string `json:"tenant_slug"`
		DryRun       bool   `json:"dry_run"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	platform.WriteJSON(w, http.StatusAccepted, map[string]any{
		"status":        "queued",
		"source_system": in.SourceSystem,
		"tenant_slug":   in.TenantSlug,
		"dry_run":       in.DryRun,
		"message":       "Legacy/Palash migrator job queued. Upload SQL dump or CSV export in Stage 2.",
	})
}

func (h *handler) publicHospital(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	var tid, name, city, primary, accent, phone, addr string
	err := h.Pool.QueryRow(r.Context(), `
		SELECT id::text, name, city, theme_primary, theme_accent, phone, address
		FROM tenants WHERE LOWER(slug) = LOWER($1) AND status <> 'Suspended'
	`, slug).Scan(&tid, &name, &city, &primary, &accent, &phone, &addr)
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	rows, _ := h.Pool.Query(r.Context(), `
		SELECT username, full_name, department, specialization
		FROM user_accounts WHERE tenant_id = $1::uuid AND role = 'Doctor' AND active = TRUE ORDER BY full_name
	`, tid)
	doctors := make([]map[string]any, 0)
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var u, fn, dept, spec string
			if rows.Scan(&u, &fn, &dept, &spec) == nil {
				doctors = append(doctors, map[string]any{"username": u, "full_name": fn, "department": dept, "specialization": spec})
			}
		}
	}
	var waiting int
	_ = h.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE AND status = 'Waiting'`, tid).Scan(&waiting)
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"tenant_id": tid, "slug": slug, "name": name, "city": city, "phone": phone, "address": addr,
		"theme_primary": primary, "theme_accent": accent, "doctors": doctors, "live_waiting_count": waiting,
	})
}

func (h *handler) publicBookOPD(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	var in struct {
		PatientName    string `json:"patient_name"`
		Phone          string `json:"phone"`
		Gender         string `json:"gender"`
		AgeYears       int    `json:"age_years"`
		DoctorUsername string `json:"doctor_username"`
		Complaint      string `json:"chief_complaint"`
		Channel        string `json:"channel"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if strings.TrimSpace(in.PatientName) == "" || strings.TrimSpace(in.Phone) == "" {
		platform.WriteError(w, http.StatusBadRequest, "patient_name and phone are required")
		return
	}
	if in.Gender == "" {
		in.Gender = "Other"
	}
	if in.Channel == "" {
		in.Channel = "WebWidget"
	}
	var tid, prefix string
	if err := h.Pool.QueryRow(r.Context(), `SELECT id::text, receipt_prefix FROM tenants WHERE LOWER(slug) = LOWER($1)`, slug).Scan(&tid, &prefix); err != nil {
		platform.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	if in.DoctorUsername == "" {
		_ = h.Pool.QueryRow(r.Context(), `SELECT username FROM user_accounts WHERE tenant_id = $1::uuid AND role = 'Doctor' LIMIT 1`, tid).Scan(&in.DoctorUsername)
	}
	var patientID int64
	var uhid string
	var visitID int64
	var token int
	err := platform.WithTenantTx(r.Context(), h.Pool, tid, func(tx pgx.Tx) error {
		err := tx.QueryRow(r.Context(), `SELECT id, uhid FROM patients WHERE tenant_id = $1::uuid AND phone = $2 LIMIT 1`, tid, strings.TrimSpace(in.Phone)).Scan(&patientID, &uhid)
		if err != nil {
			uhid = prefix + "-" + time.Now().Format("060102150405")
			if err := tx.QueryRow(r.Context(), `
				INSERT INTO patients (tenant_id, uhid, full_name, phone, age_years, gender)
				VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
			`, tid, uhid, strings.TrimSpace(in.PatientName), strings.TrimSpace(in.Phone), in.AgeYears, in.Gender).Scan(&patientID); err != nil {
				return err
			}
		}
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(token_number), 0) + 1 FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE`, tid).Scan(&token)
		return tx.QueryRow(r.Context(), `
			INSERT INTO opd_visits (tenant_id, patient_id, doctor_username, token_number, channel, chief_complaint)
			VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
		`, tid, patientID, in.DoctorUsername, token, in.Channel, strings.TrimSpace(in.Complaint)).Scan(&visitID)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "public book opd", err)
		return
	}
	if h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+tid, `{"event":"new_token"}`)
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{
		"visit_id": visitID, "uhid": uhid, "token_number": token, "doctor_username": in.DoctorUsername,
		"message": "Appointment confirmed! Live token alerts enabled.",
	})
}

func (h *handler) publicReportLookup(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	var in struct {
		UHID  string `json:"uhid"`
		Phone string `json:"phone"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var tid string
	if err := h.Pool.QueryRow(r.Context(), `SELECT id::text FROM tenants WHERE LOWER(slug) = LOWER($1)`, slug).Scan(&tid); err != nil {
		platform.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, tid, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT d.id, d.order_kind, d.test_name, d.status, d.created_at
			FROM diagnostic_orders d JOIN patients p ON p.id = d.patient_id
			WHERE d.tenant_id = $1::uuid AND LOWER(p.uhid) = LOWER($2) AND p.phone = $3
			ORDER BY d.created_at DESC LIMIT 20
		`, tid, strings.TrimSpace(in.UHID), strings.TrimSpace(in.Phone))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var did int64
			var k, tn, st string
			var ca time.Time
			if rows.Scan(&did, &k, &tn, &st, &ca) == nil {
				items = append(items, map[string]any{"id": did, "kind": k, "test_name": tn, "status": st, "date": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"uhid": in.UHID, "reports": items})
}
