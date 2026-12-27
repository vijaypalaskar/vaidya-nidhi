// Package hospitalops implements Biomedical Assets & AMC, Helpdesk/Grievance Tickets,
// Hospital Circulars & Notices, Alert Policies, Expense Vouchers (dual approval),
// Role Permissions Matrix, and Reminder Schedules.
package hospitalops

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts all hospital operations & governance routes.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	// Biomedical Assets & AMC
	mux.HandleFunc("GET /api/ops/assets", h.listAssets)
	mux.HandleFunc("POST /api/ops/assets", h.createAsset)
	// Helpdesk & Patient Grievances
	mux.HandleFunc("GET /api/ops/helpdesk", h.listTickets)
	mux.HandleFunc("POST /api/ops/helpdesk", h.createTicket)
	mux.HandleFunc("PATCH /api/ops/helpdesk/{id}", h.updateTicket)
	// Circulars & Notices
	mux.HandleFunc("GET /api/ops/notices", h.listNotices)
	mux.HandleFunc("POST /api/ops/notices", h.createNotice)
	// Alert & Channel Policies
	mux.HandleFunc("GET /api/ops/alert-policies", h.listPolicies)
	mux.HandleFunc("PUT /api/ops/alert-policies/{event_key}", h.savePolicy)
	// Petty Cash & Purchase Approval Expense Vouchers
	mux.HandleFunc("GET /api/ops/vouchers", h.listVouchers)
	mux.HandleFunc("POST /api/ops/vouchers", h.createVoucher)
	mux.HandleFunc("POST /api/ops/vouchers/{id}/decide", h.decideVoucher)
	// Role Permissions Matrix
	mux.HandleFunc("GET /api/roles/permissions", h.listRolePerms)
	mux.HandleFunc("PUT /api/roles/permissions/{role}", h.saveRolePerm)
	// Automated Reminders Queue
	mux.HandleFunc("GET /api/reminders", h.listReminders)
	mux.HandleFunc("POST /api/reminders", h.createReminder)
}

func (h *handler) listAssets(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, asset_code, name, department, manufacturer, serial_no, amc_vendor,
			       COALESCE(amc_expiry::text,''), COALESCE(next_calibration::text,''), status
			FROM biomedical_assets WHERE tenant_id = $1::uuid ORDER BY id DESC LIMIT 200
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var aid int64
			var code, name, dept, mfg, sn, av, ae, nc, st string
			if rows.Scan(&aid, &code, &name, &dept, &mfg, &sn, &av, &ae, &nc, &st) == nil {
				out = append(out, map[string]any{"id": aid, "asset_code": code, "name": name, "department": dept, "manufacturer": mfg, "serial_no": sn, "amc_vendor": av, "amc_expiry": ae, "next_calibration": nc, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createAsset(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		AssetCode       string `json:"asset_code"`
		Name            string `json:"name"`
		Department      string `json:"department"`
		Manufacturer    string `json:"manufacturer"`
		SerialNo        string `json:"serial_no"`
		AMCVendor       string `json:"amc_vendor"`
		AMCExpiry       string `json:"amc_expiry"`
		NextCalibration string `json:"next_calibration"`
		Status          string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.Status == "" {
		in.Status = "Operational"
	}
	var aid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO biomedical_assets (tenant_id, asset_code, name, department, manufacturer, serial_no, amc_vendor, amc_expiry, next_calibration, status, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, NULLIF($8,'')::date, NULLIF($9,'')::date, $10, $11) RETURNING id
		`, id.TenantID, in.AssetCode, in.Name, in.Department, in.Manufacturer, in.SerialNo, in.AMCVendor, in.AMCExpiry, in.NextCalibration, in.Status, id.Username).Scan(&aid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create asset", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": aid, "asset_code": in.AssetCode})
}

func (h *handler) listTickets(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, ticket_no, category, priority, location, subject, description, assigned_to, status, created_by, created_at
			FROM helpdesk_tickets WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 200
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var tid int64
			var no, cat, pri, loc, subj, desc, asg, st, cb string
			var ca time.Time
			if rows.Scan(&tid, &no, &cat, &pri, &loc, &subj, &desc, &asg, &st, &cb, &ca) == nil {
				out = append(out, map[string]any{"id": tid, "ticket_no": no, "category": cat, "priority": pri, "location": loc, "subject": subj, "description": desc, "assigned_to": asg, "status": st, "created_by": cb, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createTicket(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Category    string `json:"category"`
		Priority    string `json:"priority"`
		Location    string `json:"location"`
		Subject     string `json:"subject"`
		Description string `json:"description"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.Category == "" {
		in.Category = "Maintenance"
	}
	if in.Priority == "" {
		in.Priority = "Medium"
	}
	no := fmt.Sprintf("TKT-%s", time.Now().Format("060102150405"))
	var tid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO helpdesk_tickets (tenant_id, ticket_no, category, priority, location, subject, description, sla_due_at, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, NOW() + INTERVAL '4 hours', $8) RETURNING id
		`, id.TenantID, no, in.Category, in.Priority, in.Location, in.Subject, in.Description, id.Username).Scan(&tid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create ticket", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": tid, "ticket_no": no})
}

func (h *handler) updateTicket(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	tid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}
	var in struct {
		Status     string `json:"status"`
		AssignedTo string `json:"assigned_to"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE helpdesk_tickets
			SET status = COALESCE(NULLIF($3,''), status),
			    assigned_to = COALESCE(NULLIF($4,''), assigned_to),
			    updated_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, tid, in.Status, in.AssignedTo)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": tid, "updated": true})
}

func (h *handler) listNotices(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, title, body, audience, priority, published_by, created_at
			FROM hospital_notices WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var nid int64
			var title, body, aud, pri, pb string
			var ca time.Time
			if rows.Scan(&nid, &title, &body, &aud, &pri, &pb, &ca) == nil {
				out = append(out, map[string]any{"id": nid, "title": title, "body": body, "audience": aud, "priority": pri, "published_by": pb, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createNotice(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Title    string `json:"title"`
		Body     string `json:"body"`
		Audience string `json:"audience"`
		Priority string `json:"priority"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.Audience == "" {
		in.Audience = "AllStaff"
	}
	if in.Priority == "" {
		in.Priority = "Normal"
	}
	var nid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO hospital_notices (tenant_id, title, body, audience, priority, published_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
		`, id.TenantID, in.Title, in.Body, in.Audience, in.Priority, id.Username).Scan(&nid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create notice", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": nid})
}

func (h *handler) listPolicies(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT event_key, channels, quiet_hours_bypass, monthly_cap, updated_by, updated_at FROM alert_policies WHERE tenant_id = $1::uuid ORDER BY event_key`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var ek, ub string
			var ch json.RawMessage
			var qb bool
			var capVal int
			var ua time.Time
			if rows.Scan(&ek, &ch, &qb, &capVal, &ub, &ua) == nil {
				out = append(out, map[string]any{"event_key": ek, "channels": ch, "quiet_hours_bypass": qb, "monthly_cap": capVal, "updated_by": ub, "updated_at": ua})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) savePolicy(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	ek := r.PathValue("event_key")
	var in struct {
		Channels         json.RawMessage `json:"channels"`
		QuietHoursBypass bool            `json:"quiet_hours_bypass"`
		MonthlyCap       int             `json:"monthly_cap"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO alert_policies (tenant_id, event_key, channels, quiet_hours_bypass, monthly_cap, updated_by, updated_at)
			VALUES ($1::uuid, $2, COALESCE($3,'{"fcm":true}'::jsonb), $4, $5, $6, NOW())
			ON CONFLICT (tenant_id, event_key) DO UPDATE
			SET channels = EXCLUDED.channels, quiet_hours_bypass = EXCLUDED.quiet_hours_bypass,
			    monthly_cap = EXCLUDED.monthly_cap, updated_by = EXCLUDED.updated_by, updated_at = NOW()
		`, id.TenantID, ek, in.Channels, in.QuietHoursBypass, in.MonthlyCap, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save alert policy", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"event_key": ek, "saved": true})
}

func (h *handler) listVouchers(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, voucher_no, vendor_name, category, amount_paise, description, status, requested_by, approved_by, created_at
			FROM expense_vouchers WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 150
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var vid, amt int64
			var no, vn, cat, desc, st, rb, ab string
			var ca time.Time
			if rows.Scan(&vid, &no, &vn, &cat, &amt, &desc, &st, &rb, &ab, &ca) == nil {
				out = append(out, map[string]any{"id": vid, "voucher_no": no, "vendor_name": vn, "category": cat, "amount_inr": float64(amt) / 100.0, "description": desc, "status": st, "requested_by": rb, "approved_by": ab, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createVoucher(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		VendorName  string  `json:"vendor_name"`
		Category    string  `json:"category"`
		AmountINR   float64 `json:"amount_inr"`
		Description string  `json:"description"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.AmountINR <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "amount_inr must be positive")
		return
	}
	no := fmt.Sprintf("VCH-%s", time.Now().Format("060102150405"))
	var vid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO expense_vouchers (tenant_id, voucher_no, vendor_name, category, amount_paise, description, requested_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7) RETURNING id
		`, id.TenantID, no, in.VendorName, in.Category, int64(math.Round(in.AmountINR*100)), in.Description, id.Username).Scan(&vid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create voucher", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": vid, "voucher_no": no})
}

func (h *handler) decideVoucher(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	vid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid voucher id")
		return
	}
	var in struct {
		Decision string `json:"decision"` // Approved | Rejected | Paid
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Decision != "Approved" && in.Decision != "Rejected" && in.Decision != "Paid" {
		platform.WriteError(w, http.StatusBadRequest, "decision must be Approved, Rejected, or Paid")
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE expense_vouchers SET status = $3, approved_by = $4, updated_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, vid, in.Decision, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "decide voucher", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": vid, "status": in.Decision})
}

func (h *handler) listRolePerms(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	overrides := make(map[string]map[string]any)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT role, permissions, updated_by, updated_at FROM role_permissions WHERE tenant_id = $1::uuid ORDER BY role`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var role, ub string
			var perms json.RawMessage
			var ua time.Time
			if rows.Scan(&role, &perms, &ub, &ua) == nil {
				overrides[role] = map[string]any{"permissions": perms, "updated_by": ub, "updated_at": ua}
			}
		}
		return nil
	})
	allRoles := []string{
		"HospitalAdmin", "MedicalSuperintendent", "Doctor", "AssistantDoctor", "Anesthetist",
		"Nurse", "NursingHead", "Dietitian", "Physiotherapist", "Reception", "Pharmacist",
		"StoreManager", "LabTech", "Radiologist", "Billing", "Cashier", "TPADesk", "Accountant",
		"MRD", "BiomedicalEngineer", "HR", "ReferringGP", "Security", "Housekeeping",
		"CanteenStaff", "Phlebotomist", "AmbulanceDriver", "Patient", "Family",
	}
	out := make([]map[string]any, 0, len(allRoles))
	for _, role := range allRoles {
		entry := map[string]any{"role": role, "permissions": json.RawMessage(`{}`), "defaults": auth.EffectiveDefaults(role)}
		if ov, ok := overrides[role]; ok {
			entry["permissions"] = ov["permissions"]
			entry["updated_by"] = ov["updated_by"]
			entry["updated_at"] = ov["updated_at"]
		}
		out = append(out, entry)
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) saveRolePerm(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	role := r.PathValue("role")
	var in struct {
		Permissions json.RawMessage `json:"permissions"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO role_permissions (tenant_id, role, permissions, updated_by, updated_at)
			VALUES ($1::uuid, $2, COALESCE($3,'{}'::jsonb), $4, NOW())
			ON CONFLICT (tenant_id, role) DO UPDATE
			SET permissions = EXCLUDED.permissions, updated_by = EXCLUDED.updated_by, updated_at = NOW()
		`, id.TenantID, role, in.Permissions, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save role permissions", err)
		return
	}
	auth.InvalidateRolePermCache(id.TenantID, role)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"role": role, "saved": true})
}

func (h *handler) listReminders(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, kind, recipient_name, recipient_phone, message, due_at, status, last_error FROM reminder_schedules WHERE tenant_id = $1::uuid ORDER BY due_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rid int64
			var k, rn, rp, msg, st, le string
			var da time.Time
			if rows.Scan(&rid, &k, &rn, &rp, &msg, &da, &st, &le) == nil {
				out = append(out, map[string]any{"id": rid, "kind": k, "recipient_name": rn, "recipient_phone": rp, "message": msg, "due_at": da, "status": st, "last_error": le})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createReminder(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Kind           string `json:"kind"`
		RecipientName  string `json:"recipient_name"`
		RecipientPhone string `json:"recipient_phone"`
		Message        string `json:"message"`
		DueAt          string `json:"due_at"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var rid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO reminder_schedules (tenant_id, kind, recipient_name, recipient_phone, message, due_at)
			VALUES ($1::uuid, $2, $3, $4, $5, COALESCE(NULLIF($6,'')::timestamptz, NOW() + INTERVAL '24 hours')) RETURNING id
		`, id.TenantID, in.Kind, in.RecipientName, in.RecipientPhone, in.Message, in.DueAt).Scan(&rid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create reminder", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": rid})
}
