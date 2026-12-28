package operations

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerV15ParityRoutes(mux *http.ServeMux) {
	// Tariff & Surgery Package Rate Master
	mux.HandleFunc("GET /api/ops/tariffs", h.listTariffs)
	mux.HandleFunc("POST /api/ops/tariffs", h.createTariff)
	mux.HandleFunc("PATCH /api/ops/tariffs/{id}", h.updateTariff)
	mux.HandleFunc("DELETE /api/ops/tariffs/{id}", h.deleteTariff)

	// NABH / NABL Quality Incident Register
	mux.HandleFunc("GET /api/ops/incidents", h.listIncidents)
	mux.HandleFunc("POST /api/ops/incidents", h.createIncident)
	mux.HandleFunc("PATCH /api/ops/incidents/{id}", h.updateIncident)

	// Hospital Branding & Printable Letterhead
	mux.HandleFunc("GET /api/settings/branding", h.getBranding)
	mux.HandleFunc("PUT /api/settings/branding", h.putBranding)

	// SaaS SuperAdmin Console (Subscriptions, MRR, Quotas, Feature Flags)
	mux.HandleFunc("GET /api/superadmin/overview", h.superAdminOverview)
	mux.HandleFunc("PUT /api/superadmin/subscriptions/{tenant_id}", h.updateSubscription)

	// FHIR R4 Bundle JSON Export (matches Akhil Miracle HIS HL7/FHIR/CDA)
	mux.HandleFunc("GET /api/clinical/patients/{id}/fhir-bundle", h.exportFHIRBundle)

	// CDSS Drug-Drug Interaction Checker
	mux.HandleFunc("POST /api/clinical/cdss/check", h.checkCDSS)

	// Public Tablet Lobby Kiosk Check-In
	mux.HandleFunc("POST /api/public/hospitals/{slug}/kiosk-checkin", h.kioskCheckIn)
}

func (h *handler) listTariffs(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cat := strings.TrimSpace(r.URL.Query().Get("category"))
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, item_code, category, name, self_rate_paise, tpa_rate_paise, mjpjay_rate_paise, ward_category, active
			FROM hospital_tariffs WHERE tenant_id = $1::uuid AND ($2 = '' OR category = $2)
			ORDER BY category, name
		`, id.TenantID, cat)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var tid, sr, tr, mr int64
			var code, ct, name, wc string
			var active bool
			if rows.Scan(&tid, &code, &ct, &name, &sr, &tr, &mr, &wc, &active) == nil {
				out = append(out, map[string]any{
					"id": tid, "item_code": code, "category": ct, "name": name,
					"self_rate_inr": float64(sr) / 100.0, "tpa_rate_inr": float64(tr) / 100.0,
					"mjpjay_rate_inr": float64(mr) / 100.0, "ward_category": wc, "active": active,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createTariff(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		ItemCode      string  `json:"item_code"`
		Category      string  `json:"category"`
		Name          string  `json:"name"`
		SelfRateINR   float64 `json:"self_rate_inr"`
		TPARateINR    float64 `json:"tpa_rate_inr"`
		MJPJAYRateINR float64 `json:"mjpjay_rate_inr"`
		WardCategory  string  `json:"ward_category"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.ItemCode == "" {
		in.ItemCode = fmt.Sprintf("TRF-%s", time.Now().Format("0601021504"))
	}
	if in.Category == "" {
		in.Category = "OPD"
	}
	if in.WardCategory == "" {
		in.WardCategory = "All"
	}
	var tid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO hospital_tariffs (tenant_id, item_code, category, name, self_rate_paise, tpa_rate_paise, mjpjay_rate_paise, ward_category)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8) RETURNING id
		`, id.TenantID, in.ItemCode, in.Category, in.Name, int64(math.Round(in.SelfRateINR*100)), int64(math.Round(in.TPARateINR*100)), int64(math.Round(in.MJPJAYRateINR*100)), in.WardCategory).Scan(&tid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create tariff", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": tid})
}

func (h *handler) updateTariff(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	tid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		SelfRateINR   *float64 `json:"self_rate_inr"`
		TPARateINR    *float64 `json:"tpa_rate_inr"`
		MJPJAYRateINR *float64 `json:"mjpjay_rate_inr"`
		Active        *bool    `json:"active"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	toP := func(p *float64) *int64 {
		if p == nil {
			return nil
		}
		v := int64(math.Round(*p * 100))
		return &v
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE hospital_tariffs SET
				self_rate_paise = COALESCE($3, self_rate_paise),
				tpa_rate_paise = COALESCE($4, tpa_rate_paise),
				mjpjay_rate_paise = COALESCE($5, mjpjay_rate_paise),
				active = COALESCE($6, active)
			WHERE tenant_id=$1::uuid AND id=$2
		`, id.TenantID, tid, toP(in.SelfRateINR), toP(in.TPARateINR), toP(in.MJPJAYRateINR), in.Active)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": tid, "updated": true})
}

func (h *handler) deleteTariff(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	tid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM hospital_tariffs WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, tid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (h *handler) listIncidents(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, incident_no, incident_date::text, category, severity, department, description, capa_notes, status, reported_by
			FROM quality_incidents WHERE tenant_id=$1::uuid ORDER BY created_at DESC LIMIT 150
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var iid int64
			var no, dt, cat, sev, dept, desc, capa, st, rb string
			if rows.Scan(&iid, &no, &dt, &cat, &sev, &dept, &desc, &capa, &st, &rb) == nil {
				out = append(out, map[string]any{"id": iid, "incident_no": no, "incident_date": dt, "category": cat, "severity": sev, "department": dept, "description": desc, "capa_notes": capa, "status": st, "reported_by": rb})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createIncident(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Category    string `json:"category"`
		Severity    string `json:"severity"`
		Department  string `json:"department"`
		Description string `json:"description"`
		CAPANotes   string `json:"capa_notes"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.Category == "" {
		in.Category = "NearMiss"
	}
	if in.Severity == "" {
		in.Severity = "Low"
	}
	no := fmt.Sprintf("INC-%s", time.Now().Format("0601021504"))
	var iid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO quality_incidents (tenant_id, incident_no, category, severity, department, description, capa_notes, reported_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8) RETURNING id
		`, id.TenantID, no, in.Category, in.Severity, in.Department, in.Description, in.CAPANotes, id.Username).Scan(&iid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create incident", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": iid, "incident_no": no})
}

func (h *handler) updateIncident(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	iid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Status    string `json:"status"`
		CAPANotes string `json:"capa_notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE quality_incidents SET status=COALESCE(NULLIF($3,''),status), capa_notes=COALESCE(NULLIF($4,''),capa_notes) WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, iid, in.Status, in.CAPANotes)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": iid, "updated": true})
}

func (h *handler) getBranding(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := map[string]any{
		"tenant_name": id.TenantName, "tagline": "Compassionate Multispecialty Care",
		"address": "", "phone": "", "email": "", "gstin": "", "nabh_number": "",
		"brand_color": "#0f766e", "logo_data_url": "", "footer_note": "Get well soon",
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var tl, addr, ph, em, gst, nabh, col, logo, ft string
		if err := tx.QueryRow(r.Context(), `
			SELECT tagline, address, phone, email, gstin, nabh_number, brand_color, logo_data_url, footer_note
			FROM hospital_branding WHERE tenant_id=$1::uuid
		`, id.TenantID).Scan(&tl, &addr, &ph, &em, &gst, &nabh, &col, &logo, &ft); err == nil {
			out["tagline"] = tl
			out["address"] = addr
			out["phone"] = ph
			out["email"] = em
			out["gstin"] = gst
			out["nabh_number"] = nabh
			out["brand_color"] = col
			out["logo_data_url"] = logo
			out["footer_note"] = ft
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) putBranding(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Tagline     string `json:"tagline"`
		Address     string `json:"address"`
		Phone       string `json:"phone"`
		Email       string `json:"email"`
		GSTIN       string `json:"gstin"`
		NABHNumber  string `json:"nabh_number"`
		BrandColor  string `json:"brand_color"`
		LogoDataURL string `json:"logo_data_url"`
		FooterNote  string `json:"footer_note"`
	}
	if !platform.DecodeJSON(w, r, 512<<10, &in) {
		return
	}
	if in.BrandColor == "" {
		in.BrandColor = "#0f766e"
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO hospital_branding (tenant_id, tagline, address, phone, email, gstin, nabh_number, brand_color, logo_data_url, footer_note, updated_by, updated_at)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
			ON CONFLICT (tenant_id) DO UPDATE SET
				tagline=EXCLUDED.tagline, address=EXCLUDED.address, phone=EXCLUDED.phone, email=EXCLUDED.email,
				gstin=EXCLUDED.gstin, nabh_number=EXCLUDED.nabh_number, brand_color=EXCLUDED.brand_color,
				logo_data_url=EXCLUDED.logo_data_url, footer_note=EXCLUDED.footer_note, updated_by=EXCLUDED.updated_by, updated_at=NOW()
		`, id.TenantID, in.Tagline, in.Address, in.Phone, in.Email, in.GSTIN, in.NABHNumber, in.BrandColor, in.LogoDataURL, in.FooterNote, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save branding", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (h *handler) superAdminOverview(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "SuperAdmin only")
		return
	}
	var totalHospitals, totalPatients, totalUsers, oneTimeTenants, leaseTenants int64
	var totalMRRPaise, totalOneTimePaise, totalAMCPaise, totalLeaseMRRPaise, totalDepositsPaise int64
	subs := make([]map[string]any, 0)
	rows, err := h.Pool.Query(r.Context(), `
		SELECT t.id::text, t.slug, t.name, t.status, t.plan,
		       COALESCE(t.tenant_type, 'hospital'),
		       COALESCE(s.plan_name, t.plan), COALESCE(s.mrr_paise, 0),
		       COALESCE(s.max_beds, 150), COALESCE(s.max_users, 200),
		       COALESCE(s.ai_monthly_quota, 5000), COALESCE(s.renewal_date::text, ''),
		       COALESCE(s.feature_flags, '{}'::jsonb),
		       COALESCE(s.license_type, 'Subscription'),
		       COALESCE(s.one_time_fee_paise, 0),
		       COALESCE(s.amc_annual_paise, 0),
		       COALESCE(s.amc_valid_until::text, ''),
		       COALESCE(s.lease_monthly_paise, 0),
		       COALESCE(s.lease_deposit_paise, 0),
		       COALESCE(s.lease_start_date::text, ''),
		       COALESCE(s.lease_end_date::text, ''),
		       COALESCE(s.lease_lockin_months, 12),
		       COALESCE(s.lease_note, ''),
		       (SELECT COUNT(*) FROM patients p WHERE p.tenant_id = t.id),
		       (SELECT COUNT(*) FROM user_accounts u WHERE u.tenant_id = t.id)
		FROM tenants t
		LEFT JOIN saas_subscriptions s ON s.tenant_id = t.id
		WHERE t.slug <> 'platform'
		ORDER BY t.name
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var tid, slug, name, st, tplan, ttype, splan, ren, licType, amcValid, leaseStart, leaseEnd, leaseNote string
			var mrr, otFee, amcFee, leaseFee, leaseDep, pats, users int64
			var maxB, maxU, aiQ, leaseLockin int
			var flags json.RawMessage
			if rows.Scan(&tid, &slug, &name, &st, &tplan, &ttype, &splan, &mrr, &maxB, &maxU, &aiQ, &ren, &flags, &licType, &otFee, &amcFee, &amcValid, &leaseFee, &leaseDep, &leaseStart, &leaseEnd, &leaseLockin, &leaseNote, &pats, &users) == nil {
				totalHospitals++
				totalPatients += pats
				totalUsers += users
				switch licType {
				case "OneTime":
					oneTimeTenants++
					totalOneTimePaise += otFee
					totalAMCPaise += amcFee
				case "Lease":
					leaseTenants++
					totalLeaseMRRPaise += leaseFee
					totalDepositsPaise += leaseDep
				default:
					totalMRRPaise += mrr
				}
				subs = append(subs, map[string]any{
					"tenant_id": tid, "slug": slug, "name": name, "status": st,
					"tenant_type": ttype,
					"plan_name": splan, "mrr_inr": float64(mrr) / 100.0,
					"license_type": licType,
					"one_time_fee_inr": float64(otFee) / 100.0,
					"amc_annual_inr": float64(amcFee) / 100.0,
					"amc_valid_until": amcValid,
					"lease_monthly_inr": float64(leaseFee) / 100.0,
					"lease_deposit_inr": float64(leaseDep) / 100.0,
					"lease_start_date": leaseStart,
					"lease_end_date": leaseEnd,
					"lease_lockin_months": leaseLockin,
					"lease_note": leaseNote,
					"max_beds": maxB, "max_users": maxU, "ai_monthly_quota": aiQ,
					"renewal_date": ren, "feature_flags": flags,
					"patients": pats, "users": users,
				})
			}
		}
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"total_hospitals":     totalHospitals,
		"total_patients":      totalPatients,
		"total_users":         totalUsers,
		"total_mrr_inr":       float64(totalMRRPaise) / 100.0,
		"onetime_tenants":     oneTimeTenants,
		"total_onetime_inr":   float64(totalOneTimePaise) / 100.0,
		"total_amc_inr":       float64(totalAMCPaise) / 100.0,
		"lease_tenants":       leaseTenants,
		"total_lease_mrr_inr": float64(totalLeaseMRRPaise) / 100.0,
		"total_deposits_inr":  float64(totalDepositsPaise) / 100.0,
		"subscriptions":       subs,
	})
}

func (h *handler) updateSubscription(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "SuperAdmin only")
		return
	}
	tid := r.PathValue("tenant_id")
	var in struct {
		PlanName          string          `json:"plan_name"`
		LicenseType       string          `json:"license_type"`
		MRRINR            float64         `json:"mrr_inr"`
		OneTimeFeeINR     float64         `json:"one_time_fee_inr"`
		AMCAnnualINR      float64         `json:"amc_annual_inr"`
		AMCValidUntil     string          `json:"amc_valid_until"`
		LeaseMonthlyINR   float64         `json:"lease_monthly_inr"`
		LeaseDepositINR   float64         `json:"lease_deposit_inr"`
		LeaseStartDate    string          `json:"lease_start_date"`
		LeaseEndDate      string          `json:"lease_end_date"`
		LeaseLockinMonths int             `json:"lease_lockin_months"`
		LeaseNote         string          `json:"lease_note"`
		MaxBeds           int             `json:"max_beds"`
		MaxUsers          int             `json:"max_users"`
		AIMonthlyQuota    int             `json:"ai_monthly_quota"`
		FeatureFlags      json.RawMessage `json:"feature_flags"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.PlanName == "" {
		in.PlanName = "Pro"
	}
	if in.LicenseType != "OneTime" && in.LicenseType != "Lease" {
		in.LicenseType = "Subscription"
	}
	if in.LeaseLockinMonths <= 0 {
		in.LeaseLockinMonths = 12
	}
	var amcDate, lStart, lEnd any
	if strings.TrimSpace(in.AMCValidUntil) != "" {
		amcDate = strings.TrimSpace(in.AMCValidUntil)
	}
	if strings.TrimSpace(in.LeaseStartDate) != "" {
		lStart = strings.TrimSpace(in.LeaseStartDate)
	}
	if strings.TrimSpace(in.LeaseEndDate) != "" {
		lEnd = strings.TrimSpace(in.LeaseEndDate)
	}
	_, err := h.Pool.Exec(r.Context(), `
		INSERT INTO saas_subscriptions (
			tenant_id, plan_name, license_type, mrr_paise, one_time_fee_paise, amc_annual_paise, amc_valid_until,
			lease_monthly_paise, lease_deposit_paise, lease_start_date, lease_end_date, lease_lockin_months, lease_note,
			max_beds, max_users, ai_monthly_quota, feature_flags, updated_at
		)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7::date, $8, $9, $10::date, $11::date, $12, $13, $14, $15, $16, COALESCE($17,'{}'::jsonb), NOW())
		ON CONFLICT (tenant_id) DO UPDATE SET
			plan_name=EXCLUDED.plan_name,
			license_type=EXCLUDED.license_type,
			mrr_paise=EXCLUDED.mrr_paise,
			one_time_fee_paise=EXCLUDED.one_time_fee_paise,
			amc_annual_paise=EXCLUDED.amc_annual_paise,
			amc_valid_until=EXCLUDED.amc_valid_until,
			lease_monthly_paise=EXCLUDED.lease_monthly_paise,
			lease_deposit_paise=EXCLUDED.lease_deposit_paise,
			lease_start_date=EXCLUDED.lease_start_date,
			lease_end_date=EXCLUDED.lease_end_date,
			lease_lockin_months=EXCLUDED.lease_lockin_months,
			lease_note=EXCLUDED.lease_note,
			max_beds=EXCLUDED.max_beds, max_users=EXCLUDED.max_users,
			ai_monthly_quota=EXCLUDED.ai_monthly_quota, feature_flags=EXCLUDED.feature_flags, updated_at=NOW()
	`, tid, in.PlanName, in.LicenseType,
		int64(math.Round(in.MRRINR*100)),
		int64(math.Round(in.OneTimeFeeINR*100)),
		int64(math.Round(in.AMCAnnualINR*100)),
		amcDate,
		int64(math.Round(in.LeaseMonthlyINR*100)),
		int64(math.Round(in.LeaseDepositINR*100)),
		lStart, lEnd, in.LeaseLockinMonths, strings.TrimSpace(in.LeaseNote),
		in.MaxBeds, in.MaxUsers, in.AIMonthlyQuota, in.FeatureFlags)
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update subscription", err)
		return
	}
	_, _ = h.Pool.Exec(r.Context(), `UPDATE tenants SET plan=$2 WHERE id=$1::uuid`, tid, in.PlanName)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"updated": true, "license_type": in.LicenseType})
}

// exportFHIRBundle returns an HL7 FHIR R4 Bundle JSON matching Akhil Miracle HIS interoperability.
func (h *handler) exportFHIRBundle(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid patient id")
		return
	}
	entries := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var uhid, name, phone, gender, bg, abha string
		var age int
		if err := tx.QueryRow(r.Context(), `SELECT uhid, full_name, phone, gender, blood_group, abha_number, age_years FROM patients WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, pid).Scan(&uhid, &name, &phone, &gender, &bg, &abha, &age); err != nil {
			return err
		}
		entries = append(entries, map[string]any{
			"resource": map[string]any{
				"resourceType": "Patient",
				"id":           uhid,
				"identifier":   []map[string]any{{"system": "urn:vaidya-nidhi:uhid", "value": uhid}, {"system": "https://healthid.abdm.gov.in", "value": abha}},
				"name":         []map[string]any{{"text": name}},
				"telecom":      []map[string]any{{"system": "phone", "value": phone}},
				"gender":       strings.ToLower(gender),
			},
		})
		if rows, err := tx.Query(r.Context(), `SELECT id, visit_date::text, chief_complaint, status FROM opd_visits WHERE tenant_id=$1::uuid AND patient_id=$2 ORDER BY visit_date DESC LIMIT 20`, id.TenantID, pid); err == nil {
			defer rows.Close()
			for rows.Next() {
				var vid int64
				var vd, cc, st string
				if rows.Scan(&vid, &vd, &cc, &st) == nil {
					entries = append(entries, map[string]any{
						"resource": map[string]any{
							"resourceType": "Encounter",
							"id":           fmt.Sprintf("ENC-%d", vid),
							"status":       strings.ToLower(st),
							"period":       map[string]any{"start": vd},
							"reasonCode":   []map[string]any{{"text": cc}},
						},
					})
				}
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"resourceType": "Bundle",
		"type":         "collection",
		"timestamp":    time.Now().UTC().Format(time.RFC3339),
		"entry":        entries,
	})
}

// checkCDSS detects common drug-drug interactions before e-Rx sign-off.
func (h *handler) checkCDSS(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Drugs []string `json:"drugs"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	joined := strings.ToLower(strings.Join(in.Drugs, " | "))
	warnings := make([]map[string]string, 0)
	rules := [][4]string{
		{"warfarin", "aspirin", "High", "Major bleeding risk: Warfarin + Aspirin co-administration."},
		{"warfarin", "ibuprofen", "High", "Increased GI bleed risk: Warfarin + NSAID."},
		{"warfarin", "clopidogrel", "High", "Dual antithrombotic + anticoagulant hemorrhage risk."},
		{"metformin", "contrast", "High", "Hold Metformin 48h around IV iodinated contrast (lactic acidosis risk)."},
		{"atorvastatin", "clarithromycin", "Moderate", "Elevated statin toxicity/myopathy risk."},
		{"enalapril", "ibuprofen", "Moderate", "NSAID may reduce ACE inhibitor effect and impair renal function."},
		{"enalapril", "spironolactone", "High", "Severe hyperkalemia risk: ACEi + potassium-sparing diuretic."},
		{"tramadol", "sertraline", "High", "Serotonin syndrome risk: Tramadol + SSRI."},
		{"sildenafil", "nitroglycerin", "Critical", "CONTRAINDICATED: Severe fatal hypotension (PDE5i + Nitrate)."},
		{"methotrexate", "ibuprofen", "High", "Reduced renal clearance causing methotrexate toxicity."},
		{"digoxin", "amiodarone", "High", "Digoxin toxicity risk — reduce digoxin dose by 50%."},
		{"ciprofloxacin", "theophylline", "High", "Theophylline toxicity / seizure risk."},
		{"clopidogrel", "omeprazole", "Moderate", "Omeprazole inhibits CYP2C19; consider Pantoprazole instead."},
		{"lithium", "ibuprofen", "High", "Elevated lithium levels — toxicity risk."},
		{"ceftriaxone", "calcium", "High", "Do not mix IV ceftriaxone with calcium solutions in neonates."},
		{"linezolid", "fluoxetine", "High", "Serotonin syndrome risk: Linezolid + SSRI."},
	}
	for _, rl := range rules {
		if strings.Contains(joined, rl[0]) && strings.Contains(joined, rl[1]) {
			warnings = append(warnings, map[string]string{"pair": rl[0] + " + " + rl[1], "severity": rl[2], "message": rl[3]})
		}
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"warnings": warnings, "safe": len(warnings) == 0})
}

// kioskCheckIn allows patients at a hospital lobby tablet to self-check-in by phone.
func (h *handler) kioskCheckIn(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var in struct {
		Phone          string `json:"phone"`
		FullName       string `json:"full_name"`
		ChiefComplaint string `json:"chief_complaint"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var tenantID, hospitalName string
	if err := h.Pool.QueryRow(r.Context(), `SELECT id::text, name FROM tenants WHERE LOWER(slug)=LOWER($1)`, slug).Scan(&tenantID, &hospitalName); err != nil {
		platform.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	var token int
	var uhid, pname string
	err := platform.WithTenantTx(r.Context(), h.Pool, tenantID, func(tx pgx.Tx) error {
		var pid int64
		if err := tx.QueryRow(r.Context(), `SELECT id, uhid, full_name FROM patients WHERE tenant_id=$1::uuid AND phone=$2 LIMIT 1`, tenantID, strings.TrimSpace(in.Phone)).Scan(&pid, &uhid, &pname); err != nil {
			if in.FullName == "" {
				in.FullName = "Walk-in " + in.Phone
			}
			uhid = fmt.Sprintf("UH-%s", time.Now().Format("0601021504"))
			if err := tx.QueryRow(r.Context(), `INSERT INTO patients (tenant_id, uhid, full_name, phone) VALUES ($1::uuid, $2, $3, $4) RETURNING id, full_name`, tenantID, uhid, in.FullName, in.Phone).Scan(&pid, &pname); err != nil {
				return err
			}
		}
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(token_number),0)+1 FROM opd_visits WHERE tenant_id=$1::uuid AND visit_date=CURRENT_DATE`, tenantID).Scan(&token)
		_, err := tx.Exec(r.Context(), `INSERT INTO opd_visits (tenant_id, patient_id, doctor_username, department, visit_date, token_number, channel, status, chief_complaint) VALUES ($1::uuid, $2, 'dr.deshmukh', 'OPD', CURRENT_DATE, $3, 'WalkIn', 'Waiting', $4)`, tenantID, pid, token, in.ChiefComplaint)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "kiosk checkin", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"hospital": hospitalName, "patient_name": pname, "uhid": uhid, "token_number": token})
}
