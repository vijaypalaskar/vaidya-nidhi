// Package tenants implements Super-Admin SaaS onboarding, branding, specialty toggles, and legacy migration hooks.
package tenants

import (
	"crypto/rand"
	"encoding/csv"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
	"golang.org/x/crypto/bcrypt"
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
	mux.HandleFunc("POST /api/tenants/migrate-legacy/upload", h.migrateLegacyUpload)
	mux.HandleFunc("GET /api/public/hospitals/{slug}", h.publicHospital)
	mux.HandleFunc("POST /api/public/hospitals/{slug}/book", h.publicBookOPD)
	mux.HandleFunc("POST /api/public/hospitals/{slug}/report-otp", h.publicReportOTP)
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
		LicenseType       string   `json:"license_type"`
		MRRINR            float64  `json:"mrr_inr"`
		OneTimeFeeINR     float64  `json:"one_time_fee_inr"`
		AMCAnnualINR      float64  `json:"amc_annual_inr"`
		AMCValidUntil     string   `json:"amc_valid_until"`
		LeaseMonthlyINR   float64  `json:"lease_monthly_inr"`
		LeaseDepositINR   float64  `json:"lease_deposit_inr"`
		LeaseEndDate      string   `json:"lease_end_date"`
		LeaseLockinMonths int      `json:"lease_lockin_months"`
		LeaseNote         string   `json:"lease_note"`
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
	if in.TenantType == "" {
		in.TenantType = "hospital"
	}
	if in.Plan == "" {
		if in.TenantType == "pharmacy_partner" {
			in.Plan = "PharmacyPro"
		} else {
			in.Plan = "Pro"
		}
	}
	if in.LicenseType != "OneTime" && in.LicenseType != "Lease" {
		in.LicenseType = "Subscription"
	}
	if in.LeaseLockinMonths <= 0 {
		in.LeaseLockinMonths = 12
	}

	// Pull defaults directly from saas_plans catalog so newly onboarded tenants always stay synced
	var pMonthly, pOneTime, pAMC, pLeaseMo, pLeaseDep float64
	var pBeds, pUsers, pAI = 100, 100, 2000
	_ = h.Pool.QueryRow(r.Context(), `
		SELECT monthly_inr::float8, COALESCE(one_time_inr,0)::float8, COALESCE(amc_annual_inr,0)::float8,
		       COALESCE(lease_monthly_inr,0)::float8, COALESCE(lease_deposit_inr,0)::float8,
		       max_beds, max_users, ai_monthly_quota
		FROM saas_plans WHERE plan_key = $1
	`, in.Plan).Scan(&pMonthly, &pOneTime, &pAMC, &pLeaseMo, &pLeaseDep, &pBeds, &pUsers, &pAI)

	if in.LicenseType == "Subscription" && in.MRRINR <= 0 {
		in.MRRINR = pMonthly
	}
	if in.LicenseType == "OneTime" {
		if in.OneTimeFeeINR <= 0 {
			in.OneTimeFeeINR = pOneTime
		}
		if in.AMCAnnualINR <= 0 {
			in.AMCAnnualINR = pAMC
		}
	}
	if in.LicenseType == "Lease" {
		if in.LeaseMonthlyINR <= 0 {
			in.LeaseMonthlyINR = pLeaseMo
		}
		if in.LeaseDepositINR <= 0 {
			in.LeaseDepositINR = pLeaseDep
		}
	}

	var tid string
	err := h.Pool.QueryRow(r.Context(), `
		INSERT INTO tenants (slug, name, custom_domain, city, theme_primary, theme_accent, abdm_hip_id, razorpay_account_id, receipt_prefix, plan, tenant_type, drug_license_no)
		VALUES ($1, $2, NULLIF($3,''), $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id::text
	`, slug, strings.TrimSpace(in.Name), strings.TrimSpace(in.CustomDomain), in.City, in.ThemePrimary, in.ThemeAccent, in.ABDMHipID, in.RazorpayAccountID, in.ReceiptPrefix, in.Plan, in.TenantType, strings.TrimSpace(in.DrugLicenseNo)).Scan(&tid)
	if err != nil {
		platform.WriteError(w, http.StatusConflict, "tenant slug or custom domain already exists")
		return
	}

	var amcDate, leaseEnd any
	if strings.TrimSpace(in.AMCValidUntil) != "" {
		amcDate = strings.TrimSpace(in.AMCValidUntil)
	}
	if strings.TrimSpace(in.LeaseEndDate) != "" {
		leaseEnd = strings.TrimSpace(in.LeaseEndDate)
	}
	var mrrPaise, otPaise, amcPaise, lMoPaise, lDepPaise int64
	switch in.LicenseType {
	case "OneTime":
		otPaise = int64(in.OneTimeFeeINR * 100)
		amcPaise = int64(in.AMCAnnualINR * 100)
	case "Lease":
		lMoPaise = int64(in.LeaseMonthlyINR * 100)
		lDepPaise = int64(in.LeaseDepositINR * 100)
	default:
		mrrPaise = int64(in.MRRINR * 100)
	}
	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO saas_subscriptions (
			tenant_id, plan_name, license_type, mrr_paise, one_time_fee_paise, amc_annual_paise, amc_valid_until,
			lease_monthly_paise, lease_deposit_paise, lease_start_date, lease_end_date, lease_lockin_months, lease_note,
			max_beds, max_users, ai_monthly_quota, feature_flags
		)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::date, $8, $9, CURRENT_DATE, $10::date, $11, $12, $13, $14, $15, '{"canteen":true,"blood_bank":true,"biometric":true,"whatsapp_bot":true,"kiosk":true}'::jsonb)
		ON CONFLICT (tenant_id) DO NOTHING
	`, tid, in.Plan, in.LicenseType, mrrPaise, otPaise, amcPaise, amcDate, lMoPaise, lDepPaise, leaseEnd, in.LeaseLockinMonths, strings.TrimSpace(in.LeaseNote), pBeds, pUsers, pAI)

	if in.TenantType == "pharmacy_partner" {
		_, _ = h.Pool.Exec(r.Context(), `
			INSERT INTO tenant_settings (tenant_id, config, updated_by)
			VALUES ($1::uuid, jsonb_build_object('invoice_prefix',$2,'drug_license_no',$3,'gst_percent',12,'expiry_alert_days',90,'low_stock_alert_qty',10,'require_rx_schedule_h',true,'thermal_paper','80mm','home_delivery',true), 'onboarding')
			ON CONFLICT (tenant_id) DO NOTHING
		`, tid, in.ReceiptPrefix, strings.TrimSpace(in.DrugLicenseNo))
	} else {
		_, _ = h.Pool.Exec(r.Context(), `
			INSERT INTO tenant_settings (tenant_id, config, updated_by)
			VALUES ($1::uuid, jsonb_build_object('invoice_prefix',$2,'opd_prefix','OPD','gst_percent',0,'default_consult_fee',500,'payroll_mode','Separate','thermal_paper','80mm','require_discharge_checklist',true), 'onboarding')
			ON CONFLICT (tenant_id) DO NOTHING
		`, tid, in.ReceiptPrefix)
	}

	for _, pk := range in.Specialties {
		_, _ = h.Pool.Exec(r.Context(), `
			INSERT INTO tenant_specialties (tenant_id, pack_key, enabled) VALUES ($1::uuid, $2, TRUE)
			ON CONFLICT (tenant_id, pack_key) DO UPDATE SET enabled = TRUE
		`, tid, strings.TrimSpace(pk))
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": tid, "slug": slug, "name": in.Name, "plan": in.Plan, "license_type": in.LicenseType})
}

func (h *handler) toggleSpecialty(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	tid := r.PathValue("id")
	var in struct {
		PackKey string `json:"pack_key"`
		Enabled bool   `json:"enabled"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	// Enforce plan specialty cap for non-SuperAdmin tenants when enabling a new pack
	if in.Enabled && id.Role != "SuperAdmin" {
		var maxSpecs int
		var curEnabled int64
		_ = h.Pool.QueryRow(r.Context(), `
			SELECT COALESCE(p.max_specialties, 3)
			FROM tenants t
			LEFT JOIN saas_subscriptions s ON s.tenant_id = t.id
			LEFT JOIN saas_plans p ON p.plan_key = COALESCE(s.plan_name, t.plan, 'Starter')
			WHERE t.id = $1::uuid
		`, tid).Scan(&maxSpecs)
		_ = h.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM tenant_specialties WHERE tenant_id=$1::uuid AND enabled=TRUE AND pack_key <> $2`, tid, in.PackKey).Scan(&curEnabled)
		if maxSpecs > 0 && int(curEnabled) >= maxSpecs {
			platform.WriteError(w, http.StatusPaymentRequired, fmt.Sprintf("Plan specialty limit reached (%d/%d). Request SuperAdmin approval or upgrade plan.", curEnabled, maxSpecs))
			return
		}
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

func (h *handler) migrateLegacyUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "upload CSV or SQL dump as multipart 'file' (max 5 MB)")
		return
	}
	tenantSlug := strings.TrimSpace(r.FormValue("tenant_slug"))
	sourceSys := strings.TrimSpace(r.FormValue("source_system"))
	dryRun := strings.EqualFold(r.FormValue("dry_run"), "true") || r.FormValue("dry_run") == "1"
	if tenantSlug == "" {
		tenantSlug = "endoworld"
	}
	var tid, prefix string
	if err := h.Pool.QueryRow(r.Context(), `SELECT id::text, receipt_prefix FROM tenants WHERE LOWER(slug) = LOWER($1)`, tenantSlug).Scan(&tid, &prefix); err != nil {
		platform.WriteError(w, http.StatusNotFound, "target tenant not found")
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "missing 'file' field")
		return
	}
	defer f.Close()

	type migRow struct {
		FullName string
		Phone    string
		Age      int
		Gender   string
		UHID     string
	}
	rows := make([]migRow, 0)
	skipped := 0

	if strings.HasSuffix(strings.ToLower(hdr.Filename), ".sql") {
		buf := make([]byte, 5<<20)
		n, _ := f.Read(buf)
		for _, line := range strings.Split(string(buf[:n]), "\n") {
			u := strings.ToUpper(line)
			if !strings.Contains(u, "INSERT") || !strings.Contains(u, "VALUES") {
				continue
			}
			idx := strings.Index(u, "VALUES")
			part := strings.TrimSpace(line[idx+6:])
			part = strings.Trim(part, "(); \r\t")
			cols := strings.Split(part, ",")
			if len(cols) < 2 {
				skipped++
				continue
			}
			clean := func(s string) string { return strings.Trim(strings.TrimSpace(s), "'\"") }
			mr := migRow{FullName: clean(cols[0]), Phone: clean(cols[1]), Gender: "Other"}
			if len(cols) > 2 {
				mr.Age, _ = strconv.Atoi(clean(cols[2]))
			}
			if len(cols) > 3 && clean(cols[3]) != "" {
				mr.Gender = clean(cols[3])
			}
			if mr.FullName == "" || mr.Phone == "" {
				skipped++
				continue
			}
			rows = append(rows, mr)
		}
	} else {
		recs, err := csv.NewReader(f).ReadAll()
		if err != nil || len(recs) < 2 {
			platform.WriteError(w, http.StatusBadRequest, "CSV must have header + at least 1 data row (FullName,Phone,Age,Gender,UHID)")
			return
		}
		for _, rec := range recs[1:] {
			if len(rec) < 2 {
				skipped++
				continue
			}
			mr := migRow{FullName: strings.TrimSpace(rec[0]), Phone: strings.TrimSpace(rec[1]), Gender: "Other"}
			if len(rec) > 2 {
				mr.Age, _ = strconv.Atoi(strings.TrimSpace(rec[2]))
			}
			if len(rec) > 3 && strings.TrimSpace(rec[3]) != "" {
				mr.Gender = strings.TrimSpace(rec[3])
			}
			if len(rec) > 4 {
				mr.UHID = strings.TrimSpace(rec[4])
			}
			if mr.FullName == "" || mr.Phone == "" {
				skipped++
				continue
			}
			rows = append(rows, mr)
		}
	}

	imported := 0
	if !dryRun && len(rows) > 0 {
		_ = platform.WithTenantTx(r.Context(), h.Pool, tid, func(tx pgx.Tx) error {
			for i, mr := range rows {
				uhid := mr.UHID
				if uhid == "" {
					uhid = fmt.Sprintf("%s-MIG-%s-%d", prefix, time.Now().Format("0601021504"), i+1)
				}
				tag, err := tx.Exec(r.Context(), `
					INSERT INTO patients (tenant_id, uhid, full_name, phone, age_years, gender)
					VALUES ($1::uuid, $2, $3, $4, $5, $6)
					ON CONFLICT (tenant_id, uhid) DO NOTHING
				`, tid, uhid, mr.FullName, mr.Phone, mr.Age, mr.Gender)
				if err != nil || tag.RowsAffected() == 0 {
					skipped++
					continue
				}
				imported++
			}
			return nil
		})
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"source_system": sourceSys,
		"tenant_slug":   tenantSlug,
		"dry_run":       dryRun,
		"parsed_rows":   len(rows),
		"imported":      imported,
		"skipped":       skipped,
	})
}

func (h *handler) publicReportOTP(w http.ResponseWriter, r *http.Request) {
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
	var exists bool
	_ = platform.WithTenantTx(r.Context(), h.Pool, tid, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM patients WHERE tenant_id = $1::uuid AND LOWER(uhid) = LOWER($2) AND phone = $3)
		`, tid, strings.TrimSpace(in.UHID), strings.TrimSpace(in.Phone)).Scan(&exists)
	})
	if !exists {
		platform.WriteError(w, http.StatusNotFound, "no matching UHID and mobile number found")
		return
	}
	code := "123456"
	isProd := strings.EqualFold(os.Getenv("APP_ENV"), "production")
	if isProd {
		n, err := rand.Int(rand.Reader, big.NewInt(900000))
		if err == nil {
			code = fmt.Sprintf("%06d", n.Int64()+100000)
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "could not generate OTP")
		return
	}
	_, err = h.Pool.Exec(r.Context(), `
		INSERT INTO otp_challenges (tenant_id, phone, code_hash, attempts, expires_at)
		VALUES ($1::uuid, $2, $3, 0, NOW() + INTERVAL '10 minutes')
	`, tid, strings.TrimSpace(in.Phone), string(hash))
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create report otp", err)
		return
	}
	resp := map[string]any{"sent": true, "message": "OTP sent to registered mobile number"}
	if !isProd {
		resp["dev_code"] = code
	}
	platform.WriteJSON(w, http.StatusOK, resp)
}

func (h *handler) publicReportLookup(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))
	var in struct {
		UHID    string `json:"uhid"`
		Phone   string `json:"phone"`
		OTPCode string `json:"otp_code"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.OTPCode) == "" {
		platform.WriteError(w, http.StatusUnauthorized, "OTP verification required (request via /report-otp)")
		return
	}
	var tid string
	if err := h.Pool.QueryRow(r.Context(), `SELECT id::text FROM tenants WHERE LOWER(slug) = LOWER($1)`, slug).Scan(&tid); err != nil {
		platform.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	var otpID int64
	var codeHash string
	var attempts int
	err := h.Pool.QueryRow(r.Context(), `
		SELECT id, code_hash, attempts FROM otp_challenges
		WHERE tenant_id = $1::uuid AND phone = $2 AND consumed = FALSE AND expires_at > NOW()
		ORDER BY created_at DESC LIMIT 1
	`, tid, strings.TrimSpace(in.Phone)).Scan(&otpID, &codeHash, &attempts)
	if err != nil {
		platform.WriteError(w, http.StatusUnauthorized, "OTP expired or not requested")
		return
	}
	if attempts >= 5 {
		_, _ = h.Pool.Exec(r.Context(), `UPDATE otp_challenges SET consumed = TRUE WHERE id = $1`, otpID)
		platform.WriteError(w, http.StatusTooManyRequests, "too many OTP attempts; request a new OTP")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(codeHash), []byte(strings.TrimSpace(in.OTPCode))) != nil {
		_, _ = h.Pool.Exec(r.Context(), `UPDATE otp_challenges SET attempts = attempts + 1 WHERE id = $1`, otpID)
		platform.WriteError(w, http.StatusUnauthorized, "invalid OTP code")
		return
	}
	_, _ = h.Pool.Exec(r.Context(), `UPDATE otp_challenges SET consumed = TRUE WHERE id = $1`, otpID)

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
	platform.WriteJSON(w, http.StatusOK, map[string]any{"uhid": in.UHID, "verified": true, "reports": items})
}
