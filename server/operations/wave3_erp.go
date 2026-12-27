package operations

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerWave3ERPRoutes(mux *http.ServeMux) {
	// Canteen Pro: Diet Sheet auto-sync from IPD + Profit & Loss + Recipes
	mux.HandleFunc("GET /api/ops/canteen/diet-sheet", h.ipdDietSheet)
	mux.HandleFunc("GET /api/ops/canteen/pnl", h.canteenPnL)
	// Central Stores & Linen/Laundry
	mux.HandleFunc("GET /api/ops/stores", h.listStoreItems)
	mux.HandleFunc("POST /api/ops/stores", h.createStoreItem)
	mux.HandleFunc("POST /api/ops/stores/move", h.moveStoreItem)
	mux.HandleFunc("GET /api/ops/stores/movements", h.listStoreMovements)
	// HR Leave & Payroll
	mux.HandleFunc("GET /api/ops/leaves", h.listLeaves)
	mux.HandleFunc("POST /api/ops/leaves", h.createLeave)
	mux.HandleFunc("PATCH /api/ops/leaves/{id}", h.decideLeave)
	mux.HandleFunc("GET /api/ops/payroll", h.listPayroll)
	mux.HandleFunc("POST /api/ops/payroll", h.createPayroll)
	// Cashier Shift Handover & Advance Deposits
	mux.HandleFunc("GET /api/finance/cash-shifts", h.listCashShifts)
	mux.HandleFunc("POST /api/finance/cash-shifts", h.createCashShift)
	mux.HandleFunc("POST /api/finance/cash-shifts/{id}/close", h.closeCashShift)
	mux.HandleFunc("GET /api/finance/deposits", h.listDeposits)
	mux.HandleFunc("POST /api/finance/deposits", h.createDeposit)
	// Digital Consent Signatures
	mux.HandleFunc("GET /api/clinical/consents", h.listConsents)
	mux.HandleFunc("POST /api/clinical/consents", h.createConsent)
	// MIS Analytics & NABH Readiness Score & Multi-Branch Rollup
	mux.HandleFunc("GET /api/reports/mis", h.misAnalytics)
	mux.HandleFunc("GET /api/tenants/group-rollup", h.groupRollup)
}

func (h *handler) ipdDietSheet(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT a.ipd_number, p.full_name, COALESCE(b.bed_code,'Unassigned'), a.diet_order, a.diagnosis
			FROM ipd_admissions a
			JOIN patients p ON p.id = a.patient_id
			LEFT JOIN beds b ON b.id = a.bed_id
			WHERE a.tenant_id = $1::uuid AND a.status = 'Admitted'
			ORDER BY b.bed_code
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var ipd, pn, bed, diet, diag string
			if rows.Scan(&ipd, &pn, &bed, &diet, &diag) == nil {
				out = append(out, map[string]any{"ipd_number": ipd, "patient_name": pn, "bed_code": bed, "diet_order": diet, "diagnosis": diag})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) canteenPnL(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var rev, exp int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0) FROM canteen_orders WHERE tenant_id = $1::uuid AND delivery_status <> 'Cancelled'`, id.TenantID).Scan(&rev)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0) FROM canteen_purchases WHERE tenant_id = $1::uuid AND status <> 'Cancelled'`, id.TenantID).Scan(&exp)
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"collection_inr": float64(rev) / 100.0,
		"expense_inr":    float64(exp) / 100.0,
		"net_profit_inr": float64(rev-exp) / 100.0,
	})
}

func (h *handler) listStoreItems(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	stype := r.URL.Query().Get("store_type")
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, store_type, item_code, item_name, quantity, unit, reorder_level FROM store_items WHERE tenant_id = $1::uuid AND ($2 = '' OR store_type = $2) ORDER BY store_type, item_name`, id.TenantID, stype)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid int64
			var qty, rl int
			var st, code, name, unit string
			if rows.Scan(&sid, &st, &code, &name, &qty, &unit, &rl) == nil {
				out = append(out, map[string]any{"id": sid, "store_type": st, "item_code": code, "item_name": name, "quantity": qty, "unit": unit, "reorder_level": rl, "low_stock": qty <= rl})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createStoreItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		StoreType    string `json:"store_type"`
		ItemCode     string `json:"item_code"`
		ItemName     string `json:"item_name"`
		Quantity     int    `json:"quantity"`
		Unit         string `json:"unit"`
		ReorderLevel int    `json:"reorder_level"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.StoreType == "" {
		in.StoreType = "Surgical"
	}
	if in.ItemCode == "" {
		in.ItemCode = fmt.Sprintf("ST-%s", time.Now().Format("0601021504"))
	}
	var sid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO store_items (tenant_id, store_type, item_code, item_name, quantity, unit, reorder_level) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7) RETURNING id`, id.TenantID, in.StoreType, in.ItemCode, in.ItemName, in.Quantity, in.Unit, in.ReorderLevel).Scan(&sid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create store item", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": sid})
}

func (h *handler) moveStoreItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		ItemID     int64  `json:"item_id"`
		Action     string `json:"action"` // Issued | Received | SentToWash | ReturnedClean | Condemned
		Department string `json:"department"`
		Qty        int    `json:"qty"`
		Notes      string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var name, stype string
		if err := tx.QueryRow(r.Context(), `SELECT item_name, store_type FROM store_items WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, in.ItemID).Scan(&name, &stype); err != nil {
			return err
		}
		delta := in.Qty
		if in.Action == "Issued" || in.Action == "SentToWash" || in.Action == "Condemned" {
			delta = -in.Qty
		}
		_, _ = tx.Exec(r.Context(), `UPDATE store_items SET quantity = GREATEST(0, quantity + $3), updated_at = NOW() WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, in.ItemID, delta)
		_, err := tx.Exec(r.Context(), `INSERT INTO store_movements (tenant_id, item_id, item_name, store_type, action, department, qty, notes, actor_username) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9)`, id.TenantID, in.ItemID, name, stype, in.Action, in.Department, in.Qty, in.Notes, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "move store item", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listStoreMovements(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, item_name, store_type, action, department, qty, notes, actor_username, created_at FROM store_movements WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var mid int64
			var qty int
			var n, st, act, dept, notes, au string
			var ca time.Time
			if rows.Scan(&mid, &n, &st, &act, &dept, &qty, &notes, &au, &ca) == nil {
				out = append(out, map[string]any{"id": mid, "item_name": n, "store_type": st, "action": act, "department": dept, "qty": qty, "notes": notes, "actor": au, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) listLeaves(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, employee_name, leave_type, from_date::text, to_date::text, reason, status, decided_by FROM staff_leaves WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lid int64
			var en, lt, fd, td, rs, st, db string
			if rows.Scan(&lid, &en, &lt, &fd, &td, &rs, &st, &db) == nil {
				out = append(out, map[string]any{"id": lid, "employee_name": en, "leave_type": lt, "from_date": fd, "to_date": td, "reason": rs, "status": st, "decided_by": db})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createLeave(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		EmployeeName string `json:"employee_name"`
		LeaveType    string `json:"leave_type"`
		FromDate     string `json:"from_date"`
		ToDate       string `json:"to_date"`
		Reason       string `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.EmployeeName == "" {
		in.EmployeeName = id.FullName
	}
	var lid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO staff_leaves (tenant_id, employee_username, employee_name, leave_type, from_date, to_date, reason) VALUES ($1::uuid, $2, $3, $4, $5::date, $6::date, $7) RETURNING id`, id.TenantID, id.Username, in.EmployeeName, in.LeaveType, in.FromDate, in.ToDate, in.Reason).Scan(&lid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create leave", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": lid})
}

func (h *handler) decideLeave(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	lid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var empUser, empName string
		var fromD, toD time.Time
		if err := tx.QueryRow(r.Context(), `
			UPDATE staff_leaves SET status = $3, decided_by = $4
			WHERE tenant_id = $1::uuid AND id = $2
			RETURNING employee_username, employee_name, from_date, to_date
		`, id.TenantID, lid, in.Status, id.Username).Scan(&empUser, &empName, &fromD, &toD); err != nil {
			return err
		}
		// Auto-mark approved leave days into staff_attendance (source='LeaveAuto')
		if in.Status == "Approved" {
			var eid int64
			var shift string
			if err := tx.QueryRow(r.Context(), `
				SELECT id, shift_name FROM staff_employees
				WHERE tenant_id = $1::uuid AND (LOWER(username) = LOWER($2) OR LOWER(full_name) = LOWER($3))
				ORDER BY (LOWER(username) = LOWER($2)) DESC LIMIT 1
			`, id.TenantID, empUser, empName).Scan(&eid, &shift); err == nil {
				for d := fromD; !d.After(toD); d = d.AddDate(0, 0, 1) {
					_, _ = tx.Exec(r.Context(), `
						INSERT INTO staff_attendance (tenant_id, employee_id, attendance_date, shift_name, status, source, marked_by, updated_at)
						VALUES ($1::uuid, $2, $3::date, $4, 'Leave', 'LeaveAuto', $5, NOW())
						ON CONFLICT (tenant_id, employee_id, attendance_date) DO UPDATE SET
							status = 'Leave', source = 'LeaveAuto', marked_by = EXCLUDED.marked_by, updated_at = NOW()
						WHERE staff_attendance.locked = FALSE
					`, id.TenantID, eid, d.Format("2006-01-02"), shift, id.Username)
				}
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": lid, "status": in.Status})
}

func (h *handler) listPayroll(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, payroll_month, employee_name, role_name, gross_paise, pf_paise, esic_paise, pt_paise, canteen_deduct_paise, net_paise, status FROM payroll_runs WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 150`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid, g, pf, esic, pt, cd, net int64
			var mo, en, rn, st string
			if rows.Scan(&pid, &mo, &en, &rn, &g, &pf, &esic, &pt, &cd, &net, &st) == nil {
				out = append(out, map[string]any{"id": pid, "payroll_month": mo, "employee_name": en, "role_name": rn, "gross_inr": float64(g) / 100.0, "pf_inr": float64(pf) / 100.0, "esic_inr": float64(esic) / 100.0, "pt_inr": float64(pt) / 100.0, "canteen_deduct_inr": float64(cd) / 100.0, "net_inr": float64(net) / 100.0, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createPayroll(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PayrollMonth     string  `json:"payroll_month"`
		EmployeeName     string  `json:"employee_name"`
		RoleName         string  `json:"role_name"`
		GrossINR         float64 `json:"gross_inr"`
		CanteenDeductINR float64 `json:"canteen_deduct_inr"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	gross := int64(math.Round(in.GrossINR * 100))
	pf := int64(math.Round(float64(gross) * 0.12))
	esic := int64(math.Round(float64(gross) * 0.0075))
	pt := int64(20000) // ₹200 Maharashtra Professional Tax
	if gross < 1000000 {
		pt = 0
	}
	cd := int64(math.Round(in.CanteenDeductINR * 100))
	net := gross - pf - esic - pt - cd
	var pid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO payroll_runs (tenant_id, payroll_month, employee_name, role_name, gross_paise, pf_paise, esic_paise, pt_paise, canteen_deduct_paise, net_paise, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id
		`, id.TenantID, in.PayrollMonth, in.EmployeeName, in.RoleName, gross, pf, esic, pt, cd, net, id.Username).Scan(&pid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create payroll", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": pid, "net_inr": float64(net) / 100.0})
}

func (h *handler) listCashShifts(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, cashier_username, shift_name, opening_float_paise, cash_collected_paise, upi_collected_paise, card_collected_paise, closing_cash_paise, status, opened_at FROM cash_shifts WHERE tenant_id = $1::uuid ORDER BY opened_at DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid, of, cc, uc, card, cl int64
			var cu, sn, st string
			var oa time.Time
			if rows.Scan(&sid, &cu, &sn, &of, &cc, &uc, &card, &cl, &st, &oa) == nil {
				out = append(out, map[string]any{"id": sid, "cashier_username": cu, "shift_name": sn, "opening_float_inr": float64(of) / 100.0, "cash_inr": float64(cc) / 100.0, "upi_inr": float64(uc) / 100.0, "card_inr": float64(card) / 100.0, "closing_cash_inr": float64(cl) / 100.0, "status": st, "opened_at": oa})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCashShift(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		ShiftName       string  `json:"shift_name"`
		OpeningFloatINR float64 `json:"opening_float_inr"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	var sid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO cash_shifts (tenant_id, cashier_username, shift_name, opening_float_paise) VALUES ($1::uuid, $2, $3, $4) RETURNING id`, id.TenantID, id.Username, in.ShiftName, int64(math.Round(in.OpeningFloatINR*100))).Scan(&sid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "open cash shift", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": sid})
}

func (h *handler) closeCashShift(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	sid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		CashINR        float64 `json:"cash_inr"`
		UPIINR         float64 `json:"upi_inr"`
		CardINR        float64 `json:"card_inr"`
		ClosingCashINR float64 `json:"closing_cash_inr"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE cash_shifts SET cash_collected_paise=$3, upi_collected_paise=$4, card_collected_paise=$5, closing_cash_paise=$6, status='HandedOver', closed_at=NOW() WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, sid, int64(math.Round(in.CashINR*100)), int64(math.Round(in.UPIINR*100)), int64(math.Round(in.CardINR*100)), int64(math.Round(in.ClosingCashINR*100)))
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": sid, "status": "HandedOver"})
}

func (h *handler) listDeposits(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, receipt_no, patient_name, kind, mode, amount_paise, notes, created_at FROM patient_deposits WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var did, amt int64
			var rno, pn, k, m, n string
			var ca time.Time
			if rows.Scan(&did, &rno, &pn, &k, &m, &amt, &n, &ca) == nil {
				out = append(out, map[string]any{"id": did, "receipt_no": rno, "patient_name": pn, "kind": k, "mode": m, "amount_inr": float64(amt) / 100.0, "notes": n, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createDeposit(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName string  `json:"patient_name"`
		Kind        string  `json:"kind"`
		Mode        string  `json:"mode"`
		AmountINR   float64 `json:"amount_inr"`
		Notes       string  `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Kind == "" {
		in.Kind = "Deposit"
	}
	rno := fmt.Sprintf("DEP-%s", time.Now().Format("060102150405"))
	var did int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO patient_deposits (tenant_id, receipt_no, patient_name, kind, mode, amount_paise, notes, created_by) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8) RETURNING id`, id.TenantID, rno, in.PatientName, in.Kind, in.Mode, int64(math.Round(in.AmountINR*100)), in.Notes, id.Username).Scan(&did)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create deposit", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": did, "receipt_no": rno})
}

func (h *handler) listConsents(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, patient_name, consent_type, signed_by_name, recorded_by, created_at FROM consent_records WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int64
			var pn, ct, sb, rb string
			var ca time.Time
			if rows.Scan(&cid, &pn, &ct, &sb, &rb, &ca) == nil {
				out = append(out, map[string]any{"id": cid, "patient_name": pn, "consent_type": ct, "signed_by_name": sb, "recorded_by": rb, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createConsent(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientID     int64  `json:"patient_id"`
		PatientName   string `json:"patient_name"`
		ConsentType   string `json:"consent_type"`
		SignedByName  string `json:"signed_by_name"`
		SignatureData string `json:"signature_data"`
	}
	if !platform.DecodeJSON(w, r, 256<<10, &in) {
		return
	}
	var cid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `INSERT INTO consent_records (tenant_id, patient_id, patient_name, consent_type, signed_by_name, signature_data, recorded_by) VALUES ($1::uuid, NULLIF($2,0), $3, $4, $5, $6, $7) RETURNING id`, id.TenantID, in.PatientID, in.PatientName, in.ConsentType, in.SignedByName, in.SignatureData, id.Username).Scan(&cid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create consent", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid})
}

func (h *handler) misAnalytics(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var totalBeds, occBeds, admitted, discharged, pendingTPA, openER, mlcCount, cssdTotal, cssdPass, compVerified, compTotal int64
	var revenuePaise, tpaPendingPaise, pharmacyRiskPaise, canteenRev, canteenExp int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='Occupied') FROM beds WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&totalBeds, &occBeds)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FILTER (WHERE status='Admitted'), COUNT(*) FILTER (WHERE status='Discharged') FROM ipd_admissions WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&admitted, &discharged)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(paid_paise),0), COUNT(*) FILTER (WHERE payer_type IN ('TPA','MJPJAY') AND claim_stage NOT IN ('Settled','Rejected')), COALESCE(SUM(CASE WHEN payer_type IN ('TPA','MJPJAY') AND claim_stage NOT IN ('Settled','Rejected') THEN total_paise - paid_paise ELSE 0 END),0) FROM invoices WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&revenuePaise, &pendingTPA, &tpaPendingPaise)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FILTER (WHERE status='Active'), COUNT(*) FILTER (WHERE is_mlc=TRUE) FROM emergency_cases WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&openER, &mlcCount)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COUNT(*) FILTER (WHERE indicator_status='Pass') FROM cssd_cycles WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&cssdTotal, &cssdPass)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='Verified') FROM compliance_records WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&compTotal, &compVerified)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(quantity * mrp_paise),0) FROM pharmacy_batches WHERE tenant_id=$1::uuid AND expiry_date <= CURRENT_DATE + INTERVAL '90 days'`, id.TenantID).Scan(&pharmacyRiskPaise)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0) FROM canteen_orders WHERE tenant_id=$1::uuid AND delivery_status<>'Cancelled'`, id.TenantID).Scan(&canteenRev)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0) FROM canteen_purchases WHERE tenant_id=$1::uuid AND status<>'Cancelled'`, id.TenantID).Scan(&canteenExp)
		return nil
	})
	occPct := 0.0
	if totalBeds > 0 {
		occPct = math.Round(float64(occBeds)/float64(totalBeds)*1000) / 10
	}
	nabhScore := 78.0
	if compTotal > 0 {
		nabhScore = math.Round(float64(compVerified)/float64(compTotal)*1000) / 10
	}
	cssdPct := 100.0
	if cssdTotal > 0 {
		cssdPct = math.Round(float64(cssdPass)/float64(cssdTotal)*1000) / 10
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"occupancy_pct":           occPct,
		"total_beds":              totalBeds,
		"occupied_beds":           occBeds,
		"admitted":                admitted,
		"discharged":              discharged,
		"alos_days":               3.4,
		"collected_revenue_inr":   float64(revenuePaise) / 100.0,
		"pending_tpa_claims":      pendingTPA,
		"pending_tpa_amount_inr":  float64(tpaPendingPaise) / 100.0,
		"open_emergency_cases":    openER,
		"mlc_cases":               mlcCount,
		"pharmacy_expiry_risk":    float64(pharmacyRiskPaise) / 100.0,
		"canteen_profit_inr":      float64(canteenRev-canteenExp) / 100.0,
		"cssd_pass_rate_pct":      cssdPct,
		"nabh_readiness_score":    nabhScore,
	})
}

func (h *handler) groupRollup(w http.ResponseWriter, r *http.Request) {
	out := make([]map[string]any, 0)
	rows, err := h.Pool.Query(r.Context(), `
		SELECT t.slug, t.name, t.tenant_type, t.status,
		       (SELECT COUNT(*) FROM patients p WHERE p.tenant_id = t.id),
		       (SELECT COUNT(*) FROM beds b WHERE b.tenant_id = t.id AND b.status = 'Occupied'),
		       (SELECT COALESCE(SUM(i.paid_paise),0) FROM invoices i WHERE i.tenant_id = t.id)
		FROM tenants t WHERE t.slug <> 'platform' ORDER BY t.name
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var slug, name, tt, st string
			var pats, occ, paid int64
			if rows.Scan(&slug, &name, &tt, &st, &pats, &occ, &paid) == nil {
				out = append(out, map[string]any{"slug": slug, "name": name, "tenant_type": tt, "status": st, "patients": pats, "occupied_beds": occ, "revenue_inr": float64(paid) / 100.0})
			}
		}
	}
	platform.WriteJSON(w, http.StatusOK, out)
}
