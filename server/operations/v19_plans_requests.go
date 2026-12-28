package operations

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerV19PlansRequestsRoutes(mux *http.ServeMux) {
	// Editable SaaS Plan Catalog & My Hospital Usage
	mux.HandleFunc("GET /api/plans/catalog", h.listPlanCatalog)
	mux.HandleFunc("PUT /api/superadmin/plans/{plan_key}", h.updatePlanCatalog)
	mux.HandleFunc("GET /api/plans/my-usage", h.myPlanUsage)

	// Self-Service Plan Upgrade with Razorpay / Sandbox Checkout
	mux.HandleFunc("POST /api/billing/subscription/create-order", h.createSubscriptionOrder)
	mux.HandleFunc("POST /api/billing/subscription/verify", h.verifySubscriptionPayment)
	mux.HandleFunc("GET /api/superadmin/subscription-payments", h.listAllSubscriptionPayments)

	// Specialty Pack Enable Requests (Hospital Admin -> SuperAdmin Approval: Free or Paid Add-On)
	mux.HandleFunc("GET /api/specialties/requests", h.listSpecialtyRequests)
	mux.HandleFunc("POST /api/specialties/requests", h.createSpecialtyRequest)
	mux.HandleFunc("PATCH /api/specialties/requests/{id}", h.decideSpecialtyRequest)
	mux.HandleFunc("POST /api/specialties/requests/{id}/pay", h.paySpecialtyAddon)

	// SuperAdmin Governance: Suspend/Activate Tenant & Platform Broadcast Notice
	mux.HandleFunc("POST /api/superadmin/tenants/{tenant_id}/status", h.toggleTenantStatus)
	mux.HandleFunc("POST /api/superadmin/broadcast", h.superAdminBroadcast)

	// Per-Tenant Settings Configuration (Hospital / Medical Store / Pharmacy / Lab Partner)
	mux.HandleFunc("GET /api/settings/tenant-config", h.getTenantConfig)
	mux.HandleFunc("PUT /api/settings/tenant-config", h.putTenantConfig)
}

func (h *handler) getTenantConfig(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var tenantType, drugLic, name, slug string
	var cfg json.RawMessage
	_ = h.Pool.QueryRow(r.Context(), `
		SELECT t.tenant_type, COALESCE(t.drug_license_no,''), t.name, t.slug, COALESCE(ts.config, '{}'::jsonb)
		FROM tenants t LEFT JOIN tenant_settings ts ON ts.tenant_id = t.id
		WHERE t.id = $1::uuid
	`, id.TenantID).Scan(&tenantType, &drugLic, &name, &slug, &cfg)
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"tenant_id":       id.TenantID,
		"tenant_slug":     slug,
		"tenant_name":     name,
		"tenant_type":     tenantType,
		"drug_license_no": drugLic,
		"config":          cfg,
	})
}

func (h *handler) putTenantConfig(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "HospitalAdmin" && id.Role != "MedicalSuperintendent" && id.Role != "SuperAdmin" && id.Role != "Pharmacist" && id.Role != "StoreManager" && id.Role != "LabTech" {
		platform.WriteError(w, http.StatusForbidden, "not allowed to update tenant settings")
		return
	}
	var in struct {
		Config        map[string]any `json:"config"`
		DrugLicenseNo string         `json:"drug_license_no"`
	}
	if !platform.DecodeJSON(w, r, 64<<10, &in) {
		return
	}
	b, _ := json.Marshal(in.Config)
	_, err := h.Pool.Exec(r.Context(), `
		INSERT INTO tenant_settings (tenant_id, config, updated_by, updated_at)
		VALUES ($1::uuid, $2::jsonb, $3, NOW())
		ON CONFLICT (tenant_id) DO UPDATE SET config = EXCLUDED.config, updated_by = EXCLUDED.updated_by, updated_at = NOW()
	`, id.TenantID, b, id.Username)
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save tenant config", err)
		return
	}
	if strings.TrimSpace(in.DrugLicenseNo) != "" {
		_, _ = h.Pool.Exec(r.Context(), `UPDATE tenants SET drug_license_no=$2 WHERE id=$1::uuid`, id.TenantID, strings.TrimSpace(in.DrugLicenseNo))
	}
	h.logAudit(r, "TENANT_SETTINGS_UPDATED", "tenant_settings", id.TenantSlug, "Updated store/hospital configuration")
	platform.WriteJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (h *handler) listPlanCatalog(w http.ResponseWriter, r *http.Request) {
	out := make([]map[string]any, 0)
	rows, err := h.Pool.Query(r.Context(), `
		SELECT plan_key, display_name, tagline, monthly_inr::float8, annual_inr::float8,
		       COALESCE(one_time_inr, 0)::float8, COALESCE(amc_annual_inr, 0)::float8,
		       COALESCE(lease_monthly_inr, 0)::float8, COALESCE(lease_deposit_inr, 0)::float8,
		       max_beds, max_users, max_specialties, ai_monthly_quota, features, sort_order,
		       COALESCE(plan_category, 'hospital')
		FROM saas_plans ORDER BY sort_order ASC, plan_key ASC
	`)
	if err != nil {
		platform.DatabaseError(h.Logger, w, "list plans", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var key, name, tag, cat string
		var mo, yr, ot, amc, lm, ld float64
		var mb, mu, ms, aq, so int
		var feats json.RawMessage
		if rows.Scan(&key, &name, &tag, &mo, &yr, &ot, &amc, &lm, &ld, &mb, &mu, &ms, &aq, &feats, &so, &cat) == nil {
			out = append(out, map[string]any{
				"plan_key": key, "display_name": name, "tagline": tag,
				"monthly_inr": mo, "annual_inr": yr,
				"one_time_inr": ot, "amc_annual_inr": amc,
				"lease_monthly_inr": lm, "lease_deposit_inr": ld,
				"max_beds": mb, "max_users": mu, "max_specialties": ms,
				"ai_monthly_quota": aq, "features": feats, "sort_order": so,
				"plan_category": cat,
			})
		}
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) updatePlanCatalog(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "SuperAdmin only")
		return
	}
	key := strings.TrimSpace(r.PathValue("plan_key"))
	var in struct {
		DisplayName     string   `json:"display_name"`
		Tagline         string   `json:"tagline"`
		MonthlyINR      float64  `json:"monthly_inr"`
		AnnualINR       float64  `json:"annual_inr"`
		OneTimeINR      float64  `json:"one_time_inr"`
		AMCAnnualINR    float64  `json:"amc_annual_inr"`
		LeaseMonthlyINR float64  `json:"lease_monthly_inr"`
		LeaseDepositINR float64  `json:"lease_deposit_inr"`
		MaxBeds         int      `json:"max_beds"`
		MaxUsers        int      `json:"max_users"`
		MaxSpecialties  int      `json:"max_specialties"`
		AIMonthlyQuota  int      `json:"ai_monthly_quota"`
		Features        []string `json:"features"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	featJSON, _ := json.Marshal(in.Features)
	if len(in.Features) == 0 {
		featJSON = nil
	}
	_, err := h.Pool.Exec(r.Context(), `
		UPDATE saas_plans
		SET display_name      = COALESCE(NULLIF($2,''), display_name),
		    tagline           = COALESCE(NULLIF($3,''), tagline),
		    monthly_inr       = CASE WHEN $4 > 0 THEN $4 ELSE monthly_inr END,
		    annual_inr        = CASE WHEN $5 > 0 THEN $5 ELSE annual_inr END,
		    one_time_inr      = CASE WHEN $6 >= 0 THEN $6 ELSE one_time_inr END,
		    amc_annual_inr    = CASE WHEN $7 >= 0 THEN $7 ELSE amc_annual_inr END,
		    lease_monthly_inr = CASE WHEN $8 >= 0 THEN $8 ELSE lease_monthly_inr END,
		    lease_deposit_inr = CASE WHEN $9 >= 0 THEN $9 ELSE lease_deposit_inr END,
		    max_beds          = CASE WHEN $10 > 0 THEN $10 ELSE max_beds END,
		    max_users         = CASE WHEN $11 > 0 THEN $11 ELSE max_users END,
		    max_specialties   = CASE WHEN $12 >= 0 THEN $12 ELSE max_specialties END,
		    ai_monthly_quota  = CASE WHEN $13 > 0 THEN $13 ELSE ai_monthly_quota END,
		    features          = COALESCE($14::jsonb, features),
		    updated_at        = NOW()
		WHERE plan_key = $1
	`, key, in.DisplayName, in.Tagline, in.MonthlyINR, in.AnnualINR, in.OneTimeINR, in.AMCAnnualINR, in.LeaseMonthlyINR, in.LeaseDepositINR, in.MaxBeds, in.MaxUsers, in.MaxSpecialties, in.AIMonthlyQuota, featJSON)
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update plan", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"plan_key": key, "updated": true})
}

func (h *handler) myPlanUsage(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var planName string
	var mrrPaise, oneTimePaise, amcPaise, leaseFeePaise, leaseDepPaise int64
	var maxBeds, maxUsers, maxSpecs, aiQuota, leaseLockin int
	var renewalDate, status, licenseType, amcValid, leaseStart, leaseEnd, leaseNote string
	_ = h.Pool.QueryRow(r.Context(), `
		SELECT COALESCE(s.plan_name, t.plan, 'Starter'),
		       COALESCE(s.mrr_paise, 750000),
		       COALESCE(s.max_beds, p.max_beds, 30),
		       COALESCE(s.max_users, p.max_users, 25),
		       COALESCE(p.max_specialties, 3),
		       COALESCE(s.ai_monthly_quota, p.ai_monthly_quota, 1000),
		       COALESCE(s.renewal_date::text, ''),
		       COALESCE(t.status, 'Active'),
		       COALESCE(s.license_type, 'Subscription'),
		       COALESCE(s.one_time_fee_paise, 0),
		       COALESCE(s.amc_annual_paise, 0),
		       COALESCE(s.amc_valid_until::text, ''),
		       COALESCE(s.lease_monthly_paise, 0),
		       COALESCE(s.lease_deposit_paise, 0),
		       COALESCE(s.lease_start_date::text, ''),
		       COALESCE(s.lease_end_date::text, ''),
		       COALESCE(s.lease_lockin_months, 12),
		       COALESCE(s.lease_note, '')
		FROM tenants t
		LEFT JOIN saas_subscriptions s ON s.tenant_id = t.id
		LEFT JOIN saas_plans p ON p.plan_key = COALESCE(s.plan_name, t.plan, 'Starter')
		WHERE t.id = $1::uuid
	`, id.TenantID).Scan(&planName, &mrrPaise, &maxBeds, &maxUsers, &maxSpecs, &aiQuota, &renewalDate, &status, &licenseType, &oneTimePaise, &amcPaise, &amcValid, &leaseFeePaise, &leaseDepPaise, &leaseStart, &leaseEnd, &leaseLockin, &leaseNote)

	var bedsUsed, usersUsed, specsEnabled, aiUsed int64
	_ = h.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM beds WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&bedsUsed)
	_ = h.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM user_accounts WHERE tenant_id=$1::uuid AND active=TRUE`, id.TenantID).Scan(&usersUsed)
	_ = h.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM tenant_specialties WHERE tenant_id=$1::uuid AND enabled=TRUE`, id.TenantID).Scan(&specsEnabled)
	_ = h.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM ai_usage_logs WHERE tenant_id=$1::uuid AND created_at >= date_trunc('month', NOW())`, id.TenantID).Scan(&aiUsed)

	payments := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, plan_key, billing_cycle, amount_paise/100.0, razorpay_order_id, razorpay_payment_id, payment_mode, status, created_at
			FROM subscription_payments WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 20
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid int64
			var pk, cyc, oid, payid, mode, st string
			var amt float64
			var ca time.Time
			if rows.Scan(&pid, &pk, &cyc, &amt, &oid, &payid, &mode, &st, &ca) == nil {
				payments = append(payments, map[string]any{
					"id": pid, "plan_key": pk, "billing_cycle": cyc, "amount_inr": amt,
					"razorpay_order_id": oid, "razorpay_payment_id": payid, "payment_mode": mode, "status": st, "created_at": ca,
				})
			}
		}
		return nil
	})

	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"plan_name":           planName,
		"mrr_inr":             float64(mrrPaise) / 100.0,
		"max_beds":            maxBeds,
		"beds_used":           bedsUsed,
		"max_users":           maxUsers,
		"users_used":          usersUsed,
		"max_specialties":     maxSpecs,
		"specialties_used":    specsEnabled,
		"ai_monthly_quota":    aiQuota,
		"ai_used_month":       aiUsed,
		"renewal_date":        renewalDate,
		"status":              status,
		"license_type":        licenseType,
		"one_time_fee_inr":    float64(oneTimePaise) / 100.0,
		"amc_annual_inr":      float64(amcPaise) / 100.0,
		"amc_valid_until":     amcValid,
		"lease_monthly_inr":   float64(leaseFeePaise) / 100.0,
		"lease_deposit_inr":   float64(leaseDepPaise) / 100.0,
		"lease_start_date":    leaseStart,
		"lease_end_date":      leaseEnd,
		"lease_lockin_months": leaseLockin,
		"lease_note":          leaseNote,
		"payments":            payments,
	})
}

func (h *handler) createSubscriptionOrder(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "HospitalAdmin" && id.Role != "SuperAdmin" && id.Role != "MedicalSuperintendent" && id.Role != "Pharmacist" && id.Role != "StoreManager" {
		platform.WriteError(w, http.StatusForbidden, "only HospitalAdmin or Pharmacy Store Admin can upgrade plan")
		return
	}
	var in struct {
		PlanKey      string `json:"plan_key"`
		BillingCycle string `json:"billing_cycle"` // monthly | annual
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	if in.BillingCycle != "annual" {
		in.BillingCycle = "monthly"
	}
	var moINR, yrINR float64
	if err := h.Pool.QueryRow(r.Context(), `SELECT monthly_inr::float8, annual_inr::float8 FROM saas_plans WHERE plan_key=$1`, in.PlanKey).Scan(&moINR, &yrINR); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid plan_key")
		return
	}
	amtINR := moINR
	if in.BillingCycle == "annual" {
		amtINR = yrINR
	}
	amtPaise := int64(math.Round(amtINR * 100))
	orderID := fmt.Sprintf("order_demo_%s_%d", strings.ToLower(in.PlanKey), time.Now().Unix())
	rzpKey := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID"))
	mode := "SandboxDemo"
	if rzpKey != "" && !strings.Contains(strings.ToLower(rzpKey), "dummy") && !strings.Contains(strings.ToLower(rzpKey), "placeholder") {
		mode = "Razorpay"
	}
	var pid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO subscription_payments (tenant_id, plan_key, billing_cycle, amount_paise, razorpay_order_id, payment_mode, status, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, 'Pending', $7) RETURNING id
		`, id.TenantID, in.PlanKey, in.BillingCycle, amtPaise, orderID, mode, id.Username).Scan(&pid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create subscription order", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{
		"payment_row_id": pid,
		"plan_key":       in.PlanKey,
		"billing_cycle":  in.BillingCycle,
		"amount_inr":     amtINR,
		"amount_paise":   amtPaise,
		"order_id":       orderID,
		"key_id":         rzpKey,
		"mode":           mode,
	})
}

func (h *handler) verifySubscriptionPayment(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "HospitalAdmin" && id.Role != "SuperAdmin" && id.Role != "MedicalSuperintendent" && id.Role != "Pharmacist" && id.Role != "StoreManager" {
		platform.WriteError(w, http.StatusForbidden, "only HospitalAdmin or Pharmacy Store Admin can confirm upgrade")
		return
	}
	var in struct {
		OrderID   string `json:"order_id"`
		PaymentID string `json:"payment_id"`
		Signature string `json:"signature"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var rowID int64
	var planKey, cycle, mode string
	var amtPaise int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			SELECT id, plan_key, billing_cycle, amount_paise, payment_mode
			FROM subscription_payments WHERE tenant_id=$1::uuid AND razorpay_order_id=$2 AND status='Pending'
		`, id.TenantID, in.OrderID).Scan(&rowID, &planKey, &cycle, &amtPaise, &mode)
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "pending subscription order not found")
		return
	}
	if mode == "Razorpay" && in.Signature != "" {
		secret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
		if secret != "" {
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write([]byte(in.OrderID + "|" + in.PaymentID))
			if hex.EncodeToString(mac.Sum(nil)) != in.Signature {
				platform.WriteError(w, http.StatusBadRequest, "invalid payment signature")
				return
			}
		}
	}
	payID := strings.TrimSpace(in.PaymentID)
	if payID == "" {
		payID = fmt.Sprintf("pay_demo_%d", time.Now().Unix())
	}
	var maxBeds, maxUsers, aiQ int
	var moINR float64
	_ = h.Pool.QueryRow(r.Context(), `SELECT monthly_inr::float8, max_beds, max_users, ai_monthly_quota FROM saas_plans WHERE plan_key=$1`, planKey).Scan(&moINR, &maxBeds, &maxUsers, &aiQ)
	mrrPaise := int64(math.Round(moINR * 100))
	days := 30
	if cycle == "annual" {
		days = 365
	}
	_, _ = h.Pool.Exec(r.Context(), `UPDATE tenants SET plan=$2 WHERE id=$1::uuid`, id.TenantID, planKey)
	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO saas_subscriptions (tenant_id, plan_name, mrr_paise, max_beds, max_users, ai_monthly_quota, renewal_date, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, CURRENT_DATE + $7::int, NOW())
		ON CONFLICT (tenant_id) DO UPDATE SET
			plan_name=EXCLUDED.plan_name, mrr_paise=EXCLUDED.mrr_paise, max_beds=EXCLUDED.max_beds,
			max_users=EXCLUDED.max_users, ai_monthly_quota=EXCLUDED.ai_monthly_quota,
			renewal_date=EXCLUDED.renewal_date, updated_at=NOW()
	`, id.TenantID, planKey, mrrPaise, maxBeds, maxUsers, aiQ, days)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE subscription_payments SET status='Paid', razorpay_payment_id=$3, paid_at=NOW() WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, rowID, payID)
		return err
	})
	h.logAudit(r, "PLAN_UPGRADED", "saas_subscriptions", planKey, fmt.Sprintf("Upgraded to %s (%s) — %s", planKey, cycle, payID))
	platform.WriteJSON(w, http.StatusOK, map[string]any{"upgraded": true, "plan_key": planKey, "payment_id": payID})
}

func (h *handler) listAllSubscriptionPayments(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "SuperAdmin only")
		return
	}
	out := make([]map[string]any, 0)
	rows, err := h.Pool.Query(r.Context(), `
		SELECT sp.id, t.name, t.slug, sp.plan_key, sp.billing_cycle, sp.amount_paise/100.0, sp.razorpay_payment_id, sp.payment_mode, sp.status, sp.created_at
		FROM subscription_payments sp JOIN tenants t ON t.id = sp.tenant_id
		ORDER BY sp.id DESC LIMIT 100
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var pid int64
			var tn, ts, pk, cyc, payid, mode, st string
			var amt float64
			var ca time.Time
			if rows.Scan(&pid, &tn, &ts, &pk, &cyc, &amt, &payid, &mode, &st, &ca) == nil {
				out = append(out, map[string]any{
					"id": pid, "hospital_name": tn, "tenant_slug": ts, "plan_key": pk, "billing_cycle": cyc,
					"amount_inr": amt, "payment_id": payid, "payment_mode": mode, "status": st, "created_at": ca,
				})
			}
		}
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) listSpecialtyRequests(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	var rows pgx.Rows
	var err error
	const cols = `r.id, r.tenant_id::text, t.name, t.slug, r.pack_key, r.requested_by, r.reason, r.status, r.admin_note, r.decided_by, r.created_at, COALESCE(r.billing_mode,'Free'), COALESCE(r.amount_inr,0)::float8, COALESCE(r.payment_status,'NA'), COALESCE(r.payment_id,'')`
	if id.Role == "SuperAdmin" {
		rows, err = h.Pool.Query(r.Context(), `
			SELECT `+cols+` FROM specialty_pack_requests r JOIN tenants t ON t.id = r.tenant_id
			ORDER BY CASE WHEN r.status='Pending' THEN 0 ELSE 1 END, r.id DESC LIMIT 100
		`)
	} else {
		rows, err = h.Pool.Query(r.Context(), `
			SELECT `+cols+` FROM specialty_pack_requests r JOIN tenants t ON t.id = r.tenant_id
			WHERE r.tenant_id = $1::uuid ORDER BY r.id DESC LIMIT 100
		`, id.TenantID)
	}
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var rid int64
			var tid, tn, ts, pk, rb, rsn, st, an, db, bm, pst, payid string
			var amt float64
			var ca time.Time
			if rows.Scan(&rid, &tid, &tn, &ts, &pk, &rb, &rsn, &st, &an, &db, &ca, &bm, &amt, &pst, &payid) == nil {
				out = append(out, map[string]any{
					"id": rid, "tenant_id": tid, "hospital_name": tn, "tenant_slug": ts,
					"pack_key": pk, "requested_by": rb, "reason": rsn, "status": st,
					"admin_note": an, "decided_by": db, "created_at": ca,
					"billing_mode": bm, "amount_inr": amt, "payment_status": pst, "payment_id": payid,
				})
			}
		}
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createSpecialtyRequest(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "HospitalAdmin" && id.Role != "MedicalSuperintendent" && id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "only HospitalAdmin can request specialty packs")
		return
	}
	var in struct {
		PackKey string `json:"pack_key"`
		Reason  string `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.PackKey) == "" {
		platform.WriteError(w, http.StatusBadRequest, "pack_key is required")
		return
	}
	var rid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO specialty_pack_requests (tenant_id, pack_key, requested_by, reason, status)
			VALUES ($1::uuid, $2, $3, $4, 'Pending') RETURNING id
		`, id.TenantID, strings.TrimSpace(in.PackKey), id.Username, strings.TrimSpace(in.Reason)).Scan(&rid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create specialty request", err)
		return
	}
	h.logAudit(r, "SPECIALTY_REQUESTED", "specialty_pack_requests", in.PackKey, in.Reason)
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": rid, "status": "Pending"})
}

func (h *handler) decideSpecialtyRequest(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "SuperAdmin only")
		return
	}
	rid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid request id")
		return
	}
	var in struct {
		Status      string  `json:"status"`       // Approved | Rejected
		BillingMode string  `json:"billing_mode"` // Free | Paid
		AmountINR   float64 `json:"amount_inr"`
		AdminNote   string  `json:"admin_note"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	if in.Status != "Approved" && in.Status != "Rejected" {
		platform.WriteError(w, http.StatusBadRequest, "status must be Approved or Rejected")
		return
	}
	if in.BillingMode != "Paid" {
		in.BillingMode = "Free"
		in.AmountINR = 0
	}
	payStatus := "NA"
	if in.Status == "Approved" && in.BillingMode == "Paid" && in.AmountINR > 0 {
		payStatus = "Pending"
	}
	var tid, packKey string
	err = h.Pool.QueryRow(r.Context(), `
		UPDATE specialty_pack_requests
		SET status=$2, admin_note=$3, decided_by=$4, decided_at=NOW(),
		    billing_mode=$5, amount_inr=$6, payment_status=$7
		WHERE id=$1 RETURNING tenant_id::text, pack_key
	`, rid, in.Status, in.AdminNote, id.Username, in.BillingMode, in.AmountINR, payStatus).Scan(&tid, &packKey)
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "request not found")
		return
	}
	// Free approval unlocks immediately; Paid approval unlocks once hospital completes payment!
	enabledNow := in.Status == "Approved" && payStatus == "NA"
	if enabledNow {
		_, _ = h.Pool.Exec(r.Context(), `
			INSERT INTO tenant_specialties (tenant_id, pack_key, enabled, updated_at)
			VALUES ($1::uuid, $2, TRUE, NOW())
			ON CONFLICT (tenant_id, pack_key) DO UPDATE SET enabled = TRUE, updated_at = NOW()
		`, tid, packKey)
	}
	h.logAudit(r, "SPECIALTY_"+strings.ToUpper(in.Status), "tenant_specialties", packKey, fmt.Sprintf("%s ₹%.0f — %s", in.BillingMode, in.AmountINR, in.AdminNote))
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": rid, "status": in.Status, "pack_key": packKey, "billing_mode": in.BillingMode, "payment_status": payStatus, "enabled": enabledNow})
}

func (h *handler) paySpecialtyAddon(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	rid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid request id")
		return
	}
	var packKey string
	var amt float64
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			SELECT pack_key, COALESCE(amount_inr,0)::float8 FROM specialty_pack_requests
			WHERE tenant_id=$1::uuid AND id=$2 AND status='Approved' AND payment_status='Pending'
		`, id.TenantID, rid).Scan(&packKey, &amt)
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "pending paid specialty add-on not found")
		return
	}
	payID := fmt.Sprintf("pay_addon_%d", time.Now().Unix())
	_, _ = h.Pool.Exec(r.Context(), `UPDATE specialty_pack_requests SET payment_status='Paid', payment_id=$2 WHERE id=$1`, rid, payID)
	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO tenant_specialties (tenant_id, pack_key, enabled, updated_at)
		VALUES ($1::uuid, $2, TRUE, NOW())
		ON CONFLICT (tenant_id, pack_key) DO UPDATE SET enabled = TRUE, updated_at = NOW()
	`, id.TenantID, packKey)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO subscription_payments (tenant_id, plan_key, billing_cycle, amount_paise, razorpay_order_id, razorpay_payment_id, payment_mode, status, created_by, paid_at)
			VALUES ($1::uuid, $2, 'monthly', $3, $4, $5, 'SandboxAddon', 'Paid', $6, NOW())
		`, id.TenantID, "Addon:"+packKey, int64(math.Round(amt*100)), fmt.Sprintf("order_addon_%d", rid), payID, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"paid": true, "pack_key": packKey, "payment_id": payID})
}

func (h *handler) toggleTenantStatus(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "SuperAdmin only")
		return
	}
	tid := r.PathValue("tenant_id")
	var in struct {
		Status string `json:"status"` // Active | Suspended
	}
	if !platform.DecodeJSON(w, r, 2<<10, &in) {
		return
	}
	if in.Status != "Active" && in.Status != "Suspended" {
		platform.WriteError(w, http.StatusBadRequest, "status must be Active or Suspended")
		return
	}
	if _, err := h.Pool.Exec(r.Context(), `UPDATE tenants SET status=$2 WHERE id=$1::uuid`, tid, in.Status); err != nil {
		platform.DatabaseError(h.Logger, w, "toggle tenant status", err)
		return
	}
	h.logAudit(r, "TENANT_"+strings.ToUpper(in.Status), "tenants", tid, in.Status)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"tenant_id": tid, "status": in.Status})
}

func (h *handler) superAdminBroadcast(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if id.Role != "SuperAdmin" {
		platform.WriteError(w, http.StatusForbidden, "SuperAdmin only")
		return
	}
	var in struct {
		Title      string `json:"title"`
		Body       string `json:"body"`
		Priority   string `json:"priority"`    // Normal | Important | Urgent
		TargetSlug string `json:"target_slug"` // "all" or specific tenant slug
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Body) == "" {
		platform.WriteError(w, http.StatusBadRequest, "title and body are required")
		return
	}
	if in.Priority != "Normal" && in.Priority != "Urgent" && in.Priority != "Critical" {
		in.Priority = "Urgent"
	}
	var sent int64
	if in.TargetSlug == "" || in.TargetSlug == "all" {
		tag, err := h.Pool.Exec(r.Context(), `
			INSERT INTO hospital_notices (tenant_id, title, body, audience, priority, published_by)
			SELECT id, $1, $2, 'AllStaff', $3, $4 FROM tenants WHERE slug <> 'platform' AND status <> 'Suspended'
		`, in.Title, in.Body, in.Priority, "Platform Broadcast ("+id.Username+")")
		if err != nil {
			platform.DatabaseError(h.Logger, w, "broadcast notice", err)
			return
		}
		sent = tag.RowsAffected()
	} else {
		tag, err := h.Pool.Exec(r.Context(), `
			INSERT INTO hospital_notices (tenant_id, title, body, audience, priority, published_by)
			SELECT id, $1, $2, 'AllStaff', $3, $4 FROM tenants WHERE slug = $5
		`, in.Title, in.Body, in.Priority, "Platform Broadcast ("+id.Username+")", in.TargetSlug)
		if err != nil {
			platform.DatabaseError(h.Logger, w, "broadcast notice", err)
			return
		}
		sent = tag.RowsAffected()
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"sent_hospitals": sent})
}
