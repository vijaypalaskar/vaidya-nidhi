package operations

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/pdf"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerHRPayrollRunRoutes(mux *http.ServeMux) {
	// Payroll generation, status, lock/unlock, slip PDF, WhatsApp/Email share & NEFT CSV
	mux.HandleFunc("POST /api/hr/payroll/generate-bulk", h.generateBulkPayroll)
	mux.HandleFunc("GET /api/hr/payroll", h.listHRPayroll)
	mux.HandleFunc("PATCH /api/hr/payroll/{id}/status", h.updatePayrollStatus)
	mux.HandleFunc("POST /api/hr/payroll/{id}/unlock", h.unlockPayroll)
	mux.HandleFunc("POST /api/hr/payroll/{id}/send-slip", h.sendPayrollSlip)
	mux.HandleFunc("GET /api/hr/payroll/{id}/slip-pdf", h.payrollSlipPDF)
	mux.HandleFunc("GET /api/hr/payroll/export.csv", h.exportPayrollNEFTCSV)

	// Statutory compliance exports
	mux.HandleFunc("GET /api/hr/statutory/pf-ecr.txt", h.exportPFECR)
	mux.HandleFunc("GET /api/hr/statutory/esic.csv", h.exportESICCSV)
	mux.HandleFunc("GET /api/hr/statutory/pt-form3.csv", h.exportPTForm3CSV)
	mux.HandleFunc("GET /api/hr/statutory/form16.csv", h.exportForm16CSV)

	// Advances & Loans EMI
	mux.HandleFunc("GET /api/hr/advances", h.listAdvances)
	mux.HandleFunc("POST /api/hr/advances", h.createAdvance)
	mux.HandleFunc("PATCH /api/hr/advances/{id}", h.updateAdvance)

	// Employee Documents & Expiries
	mux.HandleFunc("GET /api/hr/documents", h.listEmployeeDocs)
	mux.HandleFunc("POST /api/hr/documents", h.createEmployeeDoc)
	mux.HandleFunc("PATCH /api/hr/documents/{id}", h.verifyEmployeeDoc)

	// Bonus, Diwali Bonus, Gratuity, Leave Encashment & Full-and-Final Settlements
	mux.HandleFunc("GET /api/hr/ff-settlements", h.listFFSettlements)
	mux.HandleFunc("POST /api/hr/ff-settlements", h.createFFSettlement)
	mux.HandleFunc("PATCH /api/hr/ff-settlements/{id}", h.updateFFSettlement)

	// Self-Service "My Space" (available to EVERY logged-in staff role!)
	mux.HandleFunc("GET /api/hr/me/attendance", h.myAttendance)
	mux.HandleFunc("GET /api/hr/me/slips", h.mySlips)
	mux.HandleFunc("GET /api/hr/me/documents", h.myDocuments)
	mux.HandleFunc("GET /api/hr/me/leaves", h.myLeaves)
}

func (h *handler) generateBulkPayroll(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Month string `json:"month"`
		Unit  string `json:"unit"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Month == "" {
		in.Month = time.Now().Format("2006-01")
	}
	tStart, err := time.Parse("2006-01", in.Month)
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid month (YYYY-MM)")
		return
	}
	daysInMonth := float64(tStart.AddDate(0, 1, -1).Day())
	unit, ok := hrScopedUnit(id.Role, in.Unit)
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}

	generated, skippedLocked := 0, 0
	var totalNetPaise int64
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		cfg := loadPayrollSettingsTx(r.Context(), tx, id.TenantID)
		type empRow struct {
			id                             int64
			username, name, punit, dpt, ds string
			in                             EmployeeFormulaInput
		}
		emps := make([]empRow, 0)
		rows, err := tx.Query(r.Context(), `
			SELECT id, username, full_name, payroll_unit, department, designation,
			       base_salary_paise, hra_paise, allowance_paise,
			       pf_applicable, esic_applicable, pt_applicable, tds_applicable,
			       pf_rate_override::float8, esic_rate_override::float8, pt_amount_override_paise, ot_multiplier_override::float8
			FROM staff_employees
			WHERE tenant_id = $1::uuid AND active = TRUE AND ($2 = '' OR payroll_unit = $2)
			ORDER BY payroll_unit, employee_code
		`, id.TenantID, unit)
		if err != nil {
			return err
		}
		for rows.Next() {
			var er empRow
			if rows.Scan(&er.id, &er.username, &er.name, &er.punit, &er.dpt, &er.ds,
				&er.in.BaseSalaryPaise, &er.in.HRAPaise, &er.in.AllowancePaise,
				&er.in.PFApplicable, &er.in.ESICApplicable, &er.in.PTApplicable, &er.in.TDSApplicable,
				&er.in.PFRateOverride, &er.in.ESICRateOverride, &er.in.PTAmountOverridePaise, &er.in.OTMultiplierOverride) == nil {
				emps = append(emps, er)
			}
		}
		rows.Close()

		for _, e := range emps {
			var locked bool
			_ = tx.QueryRow(r.Context(), `SELECT COALESCE(locked, FALSE) FROM payroll_runs WHERE tenant_id = $1::uuid AND employee_id = $2 AND payroll_month = $3`, id.TenantID, e.id, in.Month).Scan(&locked)
			if locked {
				skippedLocked++
				continue
			}

			var recCount int
			var paidDays, absentDays, otHours float64
			var lateCnt, nightCnt int
			_ = tx.QueryRow(r.Context(), `
				SELECT COUNT(*),
				       COALESCE(SUM(CASE WHEN status IN ('Present','Leave','WeekOff') THEN 1.0 WHEN status = 'HalfDay' THEN 0.5 ELSE 0 END), 0),
				       COALESCE(SUM(CASE WHEN status = 'Absent' THEN 1.0 WHEN status = 'HalfDay' THEN 0.5 ELSE 0 END), 0),
				       COUNT(*) FILTER (WHERE is_late = TRUE),
				       COUNT(*) FILTER (WHERE is_night_shift = TRUE),
				       COALESCE(SUM(overtime_hours::float8), 0)
				FROM staff_attendance
				WHERE tenant_id = $1::uuid AND employee_id = $2 AND to_char(attendance_date, 'YYYY-MM') = $3
			`, id.TenantID, e.id, in.Month).Scan(&recCount, &paidDays, &absentDays, &lateCnt, &nightCnt, &otHours)
			// If no attendance entries were marked yet for the month, default to full month paid
			if recCount == 0 {
				paidDays = daysInMonth
				absentDays = 0
			}

			var docSharePaise int64
			if e.username != "" {
				_ = tx.QueryRow(r.Context(), `
					SELECT COALESCE(SUM(doctor_share_paise), 0) FROM invoices
					WHERE tenant_id = $1::uuid AND doctor_username = $2 AND to_char(created_at, 'YYYY-MM') = $3 AND status <> 'Void'
				`, id.TenantID, e.username, in.Month).Scan(&docSharePaise)
			}

			var advDeduct int64
			_ = tx.QueryRow(r.Context(), `
				SELECT COALESCE(SUM(LEAST(monthly_emi_paise, remaining_paise)), 0)
				FROM staff_advances_loans
				WHERE tenant_id = $1::uuid AND employee_id = $2 AND status = 'Active' AND remaining_paise > 0
			`, id.TenantID, e.id).Scan(&advDeduct)

			var bonusPaise int64
			_ = tx.QueryRow(r.Context(), `
				SELECT COALESCE(SUM(net_paise), 0)
				FROM ff_settlements
				WHERE tenant_id = $1::uuid AND employee_id = $2 AND kind IN ('Bonus','DiwaliBonus') AND status = 'Approved'
				  AND to_char(created_at, 'YYYY-MM') = $3
			`, id.TenantID, e.id, in.Month).Scan(&bonusPaise)

			slip := ComputePayrollSlip(cfg, e.in, AttendanceSummary{
				TotalDays:     daysInMonth,
				PaidDays:      paidDays,
				AbsentDays:    absentDays,
				LateCount:     lateCnt,
				NightShifts:   nightCnt,
				OvertimeHours: otHours,
			}, docSharePaise, 0, advDeduct, bonusPaise)

			_, err := tx.Exec(r.Context(), `
				INSERT INTO payroll_runs (
					tenant_id, employee_id, payroll_month, payroll_unit, department, employee_name, role_name,
					total_days, days_present, days_absent, late_deduct_days,
					night_shifts, night_allowance_paise, overtime_hours, overtime_paise,
					doctor_share_paise, bonus_paise,
					gross_paise, pf_paise, pf_applied_pct, esic_paise, esic_applied_pct, pt_paise, tds_paise,
					canteen_deduct_paise, advance_deduct_paise, net_paise, status, created_by
				) VALUES (
					$1::uuid, $2, $3, $4, $5, $6, $7,
					$8, $9, $10, $11,
					$12, $13, $14, $15,
					$16, $17,
					$18, $19, $20, $21, $22, $23, $24,
					$25, $26, $27, 'Draft', $28
				)
				ON CONFLICT (tenant_id, employee_id, payroll_month) WHERE employee_id IS NOT NULL DO UPDATE SET
					payroll_unit = EXCLUDED.payroll_unit,
					department = EXCLUDED.department,
					employee_name = EXCLUDED.employee_name,
					role_name = EXCLUDED.role_name,
					total_days = EXCLUDED.total_days,
					days_present = EXCLUDED.days_present,
					days_absent = EXCLUDED.days_absent,
					late_deduct_days = EXCLUDED.late_deduct_days,
					night_shifts = EXCLUDED.night_shifts,
					night_allowance_paise = EXCLUDED.night_allowance_paise,
					overtime_hours = EXCLUDED.overtime_hours,
					overtime_paise = EXCLUDED.overtime_paise,
					doctor_share_paise = EXCLUDED.doctor_share_paise,
					bonus_paise = EXCLUDED.bonus_paise,
					gross_paise = EXCLUDED.gross_paise,
					pf_paise = EXCLUDED.pf_paise,
					pf_applied_pct = EXCLUDED.pf_applied_pct,
					esic_paise = EXCLUDED.esic_paise,
					esic_applied_pct = EXCLUDED.esic_applied_pct,
					pt_paise = EXCLUDED.pt_paise,
					tds_paise = EXCLUDED.tds_paise,
					canteen_deduct_paise = EXCLUDED.canteen_deduct_paise,
					advance_deduct_paise = EXCLUDED.advance_deduct_paise,
					net_paise = EXCLUDED.net_paise,
					created_by = EXCLUDED.created_by
				WHERE payroll_runs.locked = FALSE
			`, id.TenantID, e.id, in.Month, e.punit, e.dpt, e.name, e.ds,
				daysInMonth, slip.EffectivePaidDays, absentDays, slip.LateDeductDays,
				nightCnt, slip.NightAllowancePaise, otHours, slip.OvertimePaise,
				slip.DoctorSharePaise, slip.BonusPaise,
				slip.TotalGrossPaise, slip.PFPaise, slip.PFAppliedPct, slip.ESICPaise, slip.ESICAppliedPct, slip.PTPaise, slip.TDSPaise,
				slip.CanteenDeductPaise, slip.AdvanceDeductPaise, slip.NetPaise, id.Username)
			if err == nil {
				generated++
				totalNetPaise += slip.NetPaise
			}
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "generate bulk payroll", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"month": in.Month, "generated": generated, "skipped_locked": skippedLocked, "total_net_inr": float64(totalNetPaise) / 100.0})
}

func (h *handler) listHRPayroll(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT p.id, COALESCE(p.employee_id, 0), COALESCE(e.employee_code, ''), p.payroll_month, p.payroll_unit, p.department,
			       p.employee_name, p.role_name, p.total_days::float8, p.days_present::float8, p.days_absent::float8, p.late_deduct_days::float8,
			       p.night_shifts, p.night_allowance_paise, p.overtime_hours::float8, p.overtime_paise,
			       p.doctor_share_paise, p.bonus_paise, p.gross_paise,
			       p.pf_paise, p.pf_applied_pct::float8, p.esic_paise, p.esic_applied_pct::float8,
			       p.pt_paise, p.tds_paise, p.canteen_deduct_paise, p.advance_deduct_paise, p.net_paise,
			       p.status, p.locked, p.unlock_reason, p.slip_sent_at
			FROM payroll_runs p
			LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id = $1::uuid
			  AND ($2 = '' OR p.payroll_month = $2)
			  AND ($3 = '' OR p.payroll_unit = $3)
			ORDER BY p.payroll_month DESC, p.payroll_unit, p.employee_name
		`, id.TenantID, month, unit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid, eid, nightP, otP, docP, bonusP, g, pf, esic, pt, tds, cd, adv, net int64
			var ecode, mo, punit, dpt, en, rn, st, ureason string
			var totD, presD, absD, lateD, otH, pfPct, esicPct float64
			var nightC int
			var locked bool
			var sentAt *time.Time
			if rows.Scan(&pid, &eid, &ecode, &mo, &punit, &dpt, &en, &rn, &totD, &presD, &absD, &lateD,
				&nightC, &nightP, &otH, &otP, &docP, &bonusP, &g,
				&pf, &pfPct, &esic, &esicPct, &pt, &tds, &cd, &adv, &net,
				&st, &locked, &ureason, &sentAt) == nil {
				out = append(out, map[string]any{
					"id": pid, "employee_id": eid, "employee_code": ecode, "payroll_month": mo,
					"payroll_unit": punit, "department": dpt, "employee_name": en, "role_name": rn,
					"total_days": totD, "days_present": presD, "days_absent": absD, "late_deduct_days": lateD,
					"night_shifts": nightC, "night_allowance_inr": float64(nightP) / 100.0,
					"overtime_hours": otH, "overtime_inr": float64(otP) / 100.0,
					"doctor_share_inr": float64(docP) / 100.0, "bonus_inr": float64(bonusP) / 100.0,
					"gross_inr": float64(g) / 100.0, "pf_inr": float64(pf) / 100.0, "pf_applied_pct": pfPct,
					"esic_inr": float64(esic) / 100.0, "esic_applied_pct": esicPct,
					"pt_inr": float64(pt) / 100.0, "tds_inr": float64(tds) / 100.0,
					"canteen_deduct_inr": float64(cd) / 100.0, "advance_deduct_inr": float64(adv) / 100.0,
					"net_inr": float64(net) / 100.0, "status": st, "locked": locked,
					"unlock_reason": ureason, "slip_sent_at": sentAt,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) updatePayrollStatus(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid payroll id")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	if in.Status != "Draft" && in.Status != "Approved" && in.Status != "Paid" {
		platform.WriteError(w, http.StatusBadRequest, "status must be Draft, Approved, or Paid")
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var prevStatus, month, punit string
		var empID *int64
		var advDeduct int64
		if err := tx.QueryRow(r.Context(), `
			SELECT status, payroll_month, payroll_unit, employee_id, advance_deduct_paise
			FROM payroll_runs WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, pid).Scan(&prevStatus, &month, &punit, &empID, &advDeduct); err != nil {
			return err
		}
		scoped, ok := hrScopedUnit(id.Role, punit)
		if !ok || (scoped != "" && scoped != punit) {
			return fmt.Errorf("forbidden unit")
		}
		shouldLock := in.Status == "Approved" || in.Status == "Paid"
		_, err := tx.Exec(r.Context(), `UPDATE payroll_runs SET status = $3, locked = $4 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, pid, in.Status, shouldLock)
		if err != nil {
			return err
		}
		if empID != nil && *empID > 0 {
			if shouldLock {
				_, _ = tx.Exec(r.Context(), `UPDATE staff_attendance SET locked = TRUE WHERE tenant_id = $1::uuid AND employee_id = $2 AND to_char(attendance_date, 'YYYY-MM') = $3`, id.TenantID, *empID, month)
			}
			// Decrement active advance/loan balance once when transitioning to Paid
			if in.Status == "Paid" && prevStatus != "Paid" && advDeduct > 0 {
				left := advDeduct
				rows, _ := tx.Query(r.Context(), `SELECT id, remaining_paise, monthly_emi_paise FROM staff_advances_loans WHERE tenant_id = $1::uuid AND employee_id = $2 AND status = 'Active' AND remaining_paise > 0 ORDER BY id`, id.TenantID, *empID)
				type adv struct{ id, rem, emi int64 }
				list := make([]adv, 0)
				for rows.Next() {
					var a adv
					if rows.Scan(&a.id, &a.rem, &a.emi) == nil {
						list = append(list, a)
					}
				}
				rows.Close()
				for _, a := range list {
					if left <= 0 {
						break
					}
					take := a.emi
					if take > a.rem {
						take = a.rem
					}
					if take > left {
						take = left
					}
					newRem := a.rem - take
					newSt := "Active"
					if newRem <= 0 {
						newRem = 0
						newSt = "Closed"
					}
					_, _ = tx.Exec(r.Context(), `UPDATE staff_advances_loans SET remaining_paise = $3, status = $4 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, a.id, newRem, newSt)
					left -= take
				}
			}
		}
		return nil
	})
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": pid, "status": in.Status, "locked": in.Status != "Draft"})
}

func (h *handler) unlockPayroll(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !hrIsAdmin(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "only Hospital Admin or SuperAdmin can unlock finalized payroll")
		return
	}
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid payroll id")
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if strings.TrimSpace(in.Reason) == "" {
		platform.WriteError(w, http.StatusBadRequest, "unlock reason is required for audit trail")
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var empID *int64
		var month string
		if err := tx.QueryRow(r.Context(), `UPDATE payroll_runs SET locked = FALSE, status = 'Draft', unlock_reason = $3 WHERE tenant_id = $1::uuid AND id = $2 RETURNING employee_id, payroll_month`, id.TenantID, pid, in.Reason+" (by "+id.Username+")").Scan(&empID, &month); err != nil {
			return err
		}
		if empID != nil && *empID > 0 {
			_, _ = tx.Exec(r.Context(), `UPDATE staff_attendance SET locked = FALSE WHERE tenant_id = $1::uuid AND employee_id = $2 AND to_char(attendance_date, 'YYYY-MM') = $3`, id.TenantID, *empID, month)
		}
		return nil
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "payroll slip not found")
		return
	}
	h.logAudit(r, "PayrollUnlock", "payroll_runs", strconv.FormatInt(pid, 10), in.Reason)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": pid, "locked": false, "status": "Draft"})
}

func (h *handler) sendPayrollSlip(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid payroll id")
		return
	}
	var sentAt time.Time
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `UPDATE payroll_runs SET slip_sent_at = NOW() WHERE tenant_id = $1::uuid AND id = $2 RETURNING slip_sent_at`, id.TenantID, pid).Scan(&sentAt)
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "payroll slip not found")
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": pid, "slip_sent_at": sentAt, "channel": "WhatsApp/Email queued"})
}

func (h *handler) payrollSlipPDF(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid payroll id")
		return
	}
	var en, rn, mo, punit, dpt, st, ecode, bank, ifsc, ownerUser string
	var g, pf, esic, pt, tds, cd, adv, net, nightP, otP, docP, bonusP int64
	var totD, presD, lateD, otH, pfPct, esicPct float64
	var nightC int
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			SELECT p.employee_name, p.role_name, p.payroll_month, p.payroll_unit, p.department, p.status,
			       COALESCE(e.employee_code,''), COALESCE(e.bank_account_no,''), COALESCE(e.ifsc_code,''), COALESCE(e.username,''),
			       p.total_days::float8, p.days_present::float8, p.late_deduct_days::float8,
			       p.night_shifts, p.night_allowance_paise, p.overtime_hours::float8, p.overtime_paise,
			       p.doctor_share_paise, p.bonus_paise,
			       p.gross_paise, p.pf_paise, p.pf_applied_pct::float8, p.esic_paise, p.esic_applied_pct::float8,
			       p.pt_paise, p.tds_paise, p.canteen_deduct_paise, p.advance_deduct_paise, p.net_paise
			FROM payroll_runs p LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id = $1::uuid AND p.id = $2
		`, id.TenantID, pid).Scan(&en, &rn, &mo, &punit, &dpt, &st, &ecode, &bank, &ifsc, &ownerUser,
			&totD, &presD, &lateD, &nightC, &nightP, &otH, &otP, &docP, &bonusP,
			&g, &pf, &pfPct, &esic, &esicPct, &pt, &tds, &cd, &adv, &net)
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "salary slip not found")
		return
	}
	// Self-service callers may only view their own salary slip PDF
	if !hrIsHRManager(id.Role) && ownerUser != id.Username && !strings.EqualFold(en, id.FullName) {
		scoped, ok := hrScopedUnit(id.Role, punit)
		if !ok || (scoped != "" && scoped != punit) {
			platform.WriteError(w, http.StatusForbidden, "cannot view another staff member's salary slip")
			return
		}
	}
	lines := []string{
		fmt.Sprintf("Employee: %s (%s)   Unit: %s / %s", en, ecode, punit, dpt),
		fmt.Sprintf("Designation: %s   Month: %s   Status: %s", rn, mo, st),
		fmt.Sprintf("Bank A/C: %s   IFSC: %s", bank, ifsc),
		fmt.Sprintf("Paid Days: %.1f / %.1f   Late Deduct: %.1f d   Night Shifts: %d   OT: %.2f h", presD, totD, lateD, nightC, otH),
		"------------------------------------------------------------",
		fmt.Sprintf("EARNINGS - Total Gross: Rs. %.2f", float64(g)/100.0),
		fmt.Sprintf("  Night Allowance: Rs. %.2f   Overtime Pay: Rs. %.2f", float64(nightP)/100.0, float64(otP)/100.0),
		fmt.Sprintf("  Doctor Share: Rs. %.2f   Bonus: Rs. %.2f", float64(docP)/100.0, float64(bonusP)/100.0),
		"------------------------------------------------------------",
		fmt.Sprintf("DEDUCTIONS - PF (%.2f%%): Rs. %.2f", pfPct, float64(pf)/100.0),
		fmt.Sprintf("  ESIC (%.2f%%): Rs. %.2f   Professional Tax: Rs. %.2f", esicPct, float64(esic)/100.0, float64(pt)/100.0),
		fmt.Sprintf("  TDS (194J): Rs. %.2f   Advance/Loan EMI: Rs. %.2f   Canteen: Rs. %.2f", float64(tds)/100.0, float64(adv)/100.0, float64(cd)/100.0),
		"------------------------------------------------------------",
		fmt.Sprintf("NET PAYABLE: Rs. %.2f", float64(net)/100.0),
	}
	data := pdf.RenderSimpleDocument(id.TenantName, "SALARY SLIP · "+mo, lines)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="slip-%s-%s.pdf"`, ecode, mo))
	_, _ = w.Write(data)
}

func (h *handler) exportPayrollNEFTCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT COALESCE(e.employee_code,''), p.employee_name, p.payroll_unit, COALESCE(e.bank_account_no,''), COALESCE(e.ifsc_code,''), p.net_paise, p.status
			FROM payroll_runs p LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id = $1::uuid AND p.payroll_month = $2 AND ($3 = '' OR p.payroll_unit = $3)
			ORDER BY p.payroll_unit, p.employee_name
		`, id.TenantID, month, unit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code, name, punit, bank, ifsc, st string
			var net int64
			if rows.Scan(&code, &name, &punit, &bank, &ifsc, &net, &st) == nil {
				out = append(out, []string{code, name, punit, bank, ifsc, fmt.Sprintf("%.2f", float64(net)/100.0), "SALARY " + month, st})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "bank-neft-"+month+".csv", []string{"EmployeeCode", "BeneficiaryName", "Unit", "BankAccountNo", "IFSC", "AmountINR", "Remarks", "Status"}, out)
}

func (h *handler) exportPFECR(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	var sb strings.Builder
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT COALESCE(e.uan_no,''), p.employee_name, p.gross_paise/100, p.pf_paise/100, (p.total_days - p.days_present)::int
			FROM payroll_runs p LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id = $1::uuid AND p.payroll_month = $2 AND p.pf_paise > 0
			ORDER BY p.employee_name
		`, id.TenantID, month)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var uan, name string
			var gross, pf int64
			var ncp int
			if rows.Scan(&uan, &name, &gross, &pf, &ncp) == nil {
				if uan == "" {
					uan = "PENDING_UAN"
				}
				fmt.Fprintf(&sb, "%s#~#%s#~#%d#~#%d#~#%d#~#%d#~#%d#~#%d#~#%d#~#%d#~#0\n",
					uan, name, gross, gross, gross, gross, pf, pf, pf, ncp)
			}
		}
		return nil
	})
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="pf-ecr-`+month+`.txt"`)
	_, _ = w.Write([]byte(sb.String()))
}

func (h *handler) exportESICCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT COALESCE(e.employee_code,''), p.employee_name, p.days_present::float8, p.gross_paise, p.esic_paise
			FROM payroll_runs p LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id = $1::uuid AND p.payroll_month = $2 AND p.esic_paise > 0
			ORDER BY p.employee_name
		`, id.TenantID, month)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code, name string
			var days float64
			var g, esic int64
			if rows.Scan(&code, &name, &days, &g, &esic) == nil {
				out = append(out, []string{code, name, fmt.Sprintf("%.1f", days), fmt.Sprintf("%.2f", float64(g)/100.0), fmt.Sprintf("%.2f", float64(esic)/100.0)})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "esic-"+month+".csv", []string{"EmployeeCode", "Name", "DaysWorked", "TotalWagesINR", "EmployeeESICINR"}, out)
}

func (h *handler) exportPTForm3CSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT COALESCE(e.employee_code,''), p.employee_name, p.payroll_unit, p.gross_paise, p.pt_paise
			FROM payroll_runs p LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id = $1::uuid AND p.payroll_month = $2 AND p.pt_paise > 0
			ORDER BY p.employee_name
		`, id.TenantID, month)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code, name, unit string
			var g, pt int64
			if rows.Scan(&code, &name, &unit, &g, &pt) == nil {
				out = append(out, []string{code, name, unit, fmt.Sprintf("%.2f", float64(g)/100.0), fmt.Sprintf("%.2f", float64(pt)/100.0)})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "maharashtra-pt-form3-"+month+".csv", []string{"EmployeeCode", "Name", "Unit", "GrossSalaryINR", "PTDeductedINR"}, out)
}

func (h *handler) exportForm16CSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	year := r.URL.Query().Get("year")
	if year == "" {
		year = time.Now().Format("2006")
	}
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT COALESCE(e.employee_code,''), p.employee_name, COALESCE(e.pan_no,''),
			       SUM(p.gross_paise), SUM(p.doctor_share_paise), SUM(p.pf_paise), SUM(p.pt_paise), SUM(p.tds_paise), SUM(p.net_paise)
			FROM payroll_runs p LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id = $1::uuid AND p.payroll_month LIKE $2 || '-%'
			GROUP BY e.employee_code, p.employee_name, e.pan_no
			ORDER BY p.employee_name
		`, id.TenantID, year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code, name, pan string
			var g, ds, pf, pt, tds, net int64
			if rows.Scan(&code, &name, &pan, &g, &ds, &pf, &pt, &tds, &net) == nil {
				out = append(out, []string{code, name, pan, fmt.Sprintf("%.2f", float64(g)/100.0), fmt.Sprintf("%.2f", float64(ds)/100.0), fmt.Sprintf("%.2f", float64(pf)/100.0), fmt.Sprintf("%.2f", float64(pt)/100.0), fmt.Sprintf("%.2f", float64(tds)/100.0), fmt.Sprintf("%.2f", float64(net)/100.0)})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "form16-summary-"+year+".csv", []string{"EmployeeCode", "Name", "PAN", "AnnualGrossINR", "DoctorShareINR", "AnnualPFINR", "AnnualPTINR", "TotalTDS194JINR", "AnnualNetINR"}, out)
}

func (h *handler) listAdvances(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT a.id, a.employee_id, e.full_name, e.payroll_unit, a.kind, a.principal_paise, a.monthly_emi_paise, a.remaining_paise, a.reason, a.status, a.created_at
			FROM staff_advances_loans a JOIN staff_employees e ON e.id = a.employee_id
			WHERE a.tenant_id = $1::uuid ORDER BY a.created_at DESC LIMIT 150
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var aid, eid, prin, emi, rem int64
			var name, unit, kind, reason, st string
			var ca time.Time
			if rows.Scan(&aid, &eid, &name, &unit, &kind, &prin, &emi, &rem, &reason, &st, &ca) == nil {
				out = append(out, map[string]any{
					"id": aid, "employee_id": eid, "employee_name": name, "payroll_unit": unit,
					"kind": kind, "principal_inr": float64(prin) / 100.0, "monthly_emi_inr": float64(emi) / 100.0,
					"remaining_inr": float64(rem) / 100.0, "reason": reason, "status": st, "created_at": ca,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createAdvance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		EmployeeID    int64   `json:"employee_id"`
		Kind          string  `json:"kind"`
		PrincipalINR  float64 `json:"principal_inr"`
		MonthlyEMIINR float64 `json:"monthly_emi_inr"`
		Reason        string  `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Kind == "" {
		in.Kind = "Advance"
	}
	prin := int64(math.Round(in.PrincipalINR * 100))
	emi := int64(math.Round(in.MonthlyEMIINR * 100))
	if emi <= 0 {
		emi = prin
	}
	var aid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO staff_advances_loans (tenant_id, employee_id, kind, principal_paise, monthly_emi_paise, remaining_paise, reason, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $4, $6, $7) RETURNING id
		`, id.TenantID, in.EmployeeID, in.Kind, prin, emi, in.Reason, id.Username).Scan(&aid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create advance", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": aid})
}

func (h *handler) updateAdvance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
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
		_, err := tx.Exec(r.Context(), `UPDATE staff_advances_loans SET status = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, aid, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": aid, "status": in.Status})
}

func (h *handler) listEmployeeDocs(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT d.id, d.employee_id, e.full_name, e.payroll_unit, d.doc_type, d.doc_number,
			       COALESCE(d.expiry_date::text,''), COALESCE(d.expiry_date <= CURRENT_DATE + 30, FALSE),
			       COALESCE(d.file_id, 0), d.verified, d.notes
			FROM employee_documents d JOIN staff_employees e ON e.id = d.employee_id
			WHERE d.tenant_id = $1::uuid ORDER BY d.expiry_date ASC NULLS LAST, d.created_at DESC LIMIT 200
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var did, eid, fid int64
			var name, unit, dtype, dno, exp, notes string
			var soon, ver bool
			if rows.Scan(&did, &eid, &name, &unit, &dtype, &dno, &exp, &soon, &fid, &ver, &notes) == nil {
				out = append(out, map[string]any{
					"id": did, "employee_id": eid, "employee_name": name, "payroll_unit": unit,
					"doc_type": dtype, "doc_number": dno, "expiry_date": exp, "expiring_soon": soon,
					"file_id": fid, "verified": ver, "notes": notes,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createEmployeeDoc(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		EmployeeID int64  `json:"employee_id"`
		DocType    string `json:"doc_type"`
		DocNumber  string `json:"doc_number"`
		ExpiryDate string `json:"expiry_date"`
		FileID     int64  `json:"file_id"`
		Notes      string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var did int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO employee_documents (tenant_id, employee_id, doc_type, doc_number, expiry_date, file_id, notes)
			VALUES ($1::uuid, $2, $3, $4, NULLIF($5,'')::date, NULLIF($6,0), $7) RETURNING id
		`, id.TenantID, in.EmployeeID, in.DocType, in.DocNumber, in.ExpiryDate, in.FileID, in.Notes).Scan(&did)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create employee doc", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": did})
}

func (h *handler) verifyEmployeeDoc(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	did, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Verified bool `json:"verified"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE employee_documents SET verified = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, did, in.Verified)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": did, "verified": in.Verified})
}

func (h *handler) listFFSettlements(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT f.id, f.employee_id, e.full_name, e.payroll_unit, f.kind, f.gross_paise, f.recovery_paise, f.net_paise, f.notes, f.status, f.created_at
			FROM ff_settlements f JOIN staff_employees e ON e.id = f.employee_id
			WHERE f.tenant_id = $1::uuid ORDER BY f.created_at DESC LIMIT 150
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var fid, eid, g, rec, net int64
			var name, unit, kind, notes, st string
			var ca time.Time
			if rows.Scan(&fid, &eid, &name, &unit, &kind, &g, &rec, &net, &notes, &st, &ca) == nil {
				out = append(out, map[string]any{
					"id": fid, "employee_id": eid, "employee_name": name, "payroll_unit": unit,
					"kind": kind, "gross_inr": float64(g) / 100.0, "recovery_inr": float64(rec) / 100.0,
					"net_inr": float64(net) / 100.0, "notes": notes, "status": st, "created_at": ca,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createFFSettlement(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		EmployeeID  int64   `json:"employee_id"`
		Kind        string  `json:"kind"`
		GrossINR    float64 `json:"gross_inr"`
		RecoveryINR float64 `json:"recovery_inr"`
		Notes       string  `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Kind == "" {
		in.Kind = "Bonus"
	}
	g := int64(math.Round(in.GrossINR * 100))
	rec := int64(math.Round(in.RecoveryINR * 100))
	net := g - rec
	if net < 0 {
		net = 0
	}
	var fid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO ff_settlements (tenant_id, employee_id, kind, gross_paise, recovery_paise, net_paise, notes, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8) RETURNING id
		`, id.TenantID, in.EmployeeID, in.Kind, g, rec, net, in.Notes, id.Username).Scan(&fid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create ff settlement", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": fid, "net_inr": float64(net) / 100.0})
}

func (h *handler) updateFFSettlement(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fid, err := platform.ParseID(r.PathValue("id"))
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
		_, err := tx.Exec(r.Context(), `UPDATE ff_settlements SET status = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, fid, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": fid, "status": in.Status})
}

// Self-service "My Space" endpoints (work for every logged-in staff member).
func findMyEmployeeID(r *http.Request, tx pgx.Tx, id auth.Identity) int64 {
	var eid int64
	_ = tx.QueryRow(r.Context(), `
		SELECT id FROM staff_employees
		WHERE tenant_id = $1::uuid AND (LOWER(username) = LOWER($2) OR LOWER(full_name) = LOWER($3))
		ORDER BY (LOWER(username) = LOWER($2)) DESC LIMIT 1
	`, id.TenantID, id.Username, id.FullName).Scan(&eid)
	return eid
}

func (h *handler) myAttendance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		eid := findMyEmployeeID(r, tx, id)
		if eid == 0 {
			return nil
		}
		rows, err := tx.Query(r.Context(), `
			SELECT attendance_date::text, shift_name, status, check_in_time, check_out_time, late_minutes, is_late, is_night_shift, is_double_shift, overtime_hours::float8, source
			FROM staff_attendance
			WHERE tenant_id = $1::uuid AND employee_id = $2 AND to_char(attendance_date, 'YYYY-MM') = $3
			ORDER BY attendance_date DESC
		`, id.TenantID, eid, month)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var dt, sh, st, cin, cout, src string
			var lateMin int
			var isLate, night, dbl bool
			var ot float64
			if rows.Scan(&dt, &sh, &st, &cin, &cout, &lateMin, &isLate, &night, &dbl, &ot, &src) == nil {
				out = append(out, map[string]any{"date": dt, "shift_name": sh, "status": st, "check_in_time": cin, "check_out_time": cout, "late_minutes": lateMin, "is_late": isLate, "is_night_shift": night, "is_double_shift": dbl, "overtime_hours": ot, "source": src})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) mySlips(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	year := strings.TrimSpace(r.URL.Query().Get("year"))
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		eid := findMyEmployeeID(r, tx, id)
		rows, err := tx.Query(r.Context(), `
			SELECT id, payroll_month, payroll_unit, days_present::float8, gross_paise, pf_paise, esic_paise, pt_paise, tds_paise, doctor_share_paise, advance_deduct_paise, net_paise, status
			FROM payroll_runs
			WHERE tenant_id = $1::uuid AND (($2 > 0 AND employee_id = $2) OR LOWER(employee_name) = LOWER($3))
			  AND ($4 = '' OR payroll_month LIKE $4 || '-%')
			ORDER BY payroll_month DESC LIMIT 48
		`, id.TenantID, eid, id.FullName, year)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid, g, pf, esic, pt, tds, ds, adv, net int64
			var mo, unit, st string
			var days float64
			if rows.Scan(&pid, &mo, &unit, &days, &g, &pf, &esic, &pt, &tds, &ds, &adv, &net, &st) == nil {
				out = append(out, map[string]any{
					"id": pid, "payroll_month": mo, "payroll_unit": unit, "days_present": days,
					"gross_inr": float64(g) / 100.0, "pf_inr": float64(pf) / 100.0, "esic_inr": float64(esic) / 100.0,
					"pt_inr": float64(pt) / 100.0, "tds_inr": float64(tds) / 100.0, "doctor_share_inr": float64(ds) / 100.0,
					"advance_deduct_inr": float64(adv) / 100.0, "net_inr": float64(net) / 100.0, "status": st,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) myDocuments(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		eid := findMyEmployeeID(r, tx, id)
		if eid == 0 {
			return nil
		}
		rows, err := tx.Query(r.Context(), `
			SELECT id, doc_type, doc_number, COALESCE(expiry_date::text,''), verified, notes
			FROM employee_documents WHERE tenant_id = $1::uuid AND employee_id = $2
			ORDER BY expiry_date ASC NULLS LAST
		`, id.TenantID, eid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var did int64
			var dt, dn, exp, notes string
			var ver bool
			if rows.Scan(&did, &dt, &dn, &exp, &ver, &notes) == nil {
				out = append(out, map[string]any{"id": did, "doc_type": dt, "doc_number": dn, "expiry_date": exp, "verified": ver, "notes": notes})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) myLeaves(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, leave_type, from_date::text, to_date::text, reason, status, decided_by
			FROM staff_leaves WHERE tenant_id = $1::uuid AND LOWER(employee_username) = LOWER($2)
			ORDER BY created_at DESC LIMIT 50
		`, id.TenantID, id.Username)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lid int64
			var lt, fd, td, rs, st, db string
			if rows.Scan(&lid, &lt, &fd, &td, &rs, &st, &db) == nil {
				out = append(out, map[string]any{"id": lid, "leave_type": lt, "from_date": fd, "to_date": td, "reason": rs, "status": st, "decided_by": db})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

var _ = strconv.Itoa
