package operations

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerHRPayrollRoutes(mux *http.ServeMux) {
	// Settings & Dashboard
	mux.HandleFunc("GET /api/hr/settings", h.getHRSettings)
	mux.HandleFunc("PUT /api/hr/settings", h.putHRSettings)
	mux.HandleFunc("GET /api/hr/dashboard", h.hrDashboard)

	// Staff Directory (with always-on Canteen sync)
	mux.HandleFunc("GET /api/hr/employees", h.listEmployees)
	mux.HandleFunc("POST /api/hr/employees", h.createEmployee)
	mux.HandleFunc("PATCH /api/hr/employees/{id}", h.updateEmployee)
	mux.HandleFunc("DELETE /api/hr/employees/{id}", h.deleteEmployee)

	// Daily & Monthly Attendance + Biometric Import/Export
	mux.HandleFunc("GET /api/hr/attendance", h.getDailyAttendance)
	mux.HandleFunc("POST /api/hr/attendance/bulk", h.bulkSaveAttendance)
	mux.HandleFunc("GET /api/hr/attendance/monthly", h.getMonthlyAttendance)
	mux.HandleFunc("POST /api/hr/attendance/import-biometric", h.importBiometricCSV)
	mux.HandleFunc("GET /api/hr/attendance/export.csv", h.exportAttendanceCSV)
	mux.HandleFunc("GET /api/hr/biometric/punches", h.listBiometricPunches)

	// Public ADMS Push Listener (eSSL / ZKTeco / BioMax)
	mux.HandleFunc("POST /api/webhooks/biometric", h.webhookBiometricADMS)

	// Mount payroll run, statutory, advances, docs, F&F & self-service routes
	h.registerHRPayrollRunRoutes(mux)
}

func hrScopedUnit(role, requested string) (string, bool) {
	req := strings.TrimSpace(requested)
	switch role {
	case "SuperAdmin", "HospitalAdmin", "MedicalSuperintendent", "HR", "Accountant":
		if req == "All" {
			return "", true
		}
		return req, true
	case "CanteenStaff", "Dietitian":
		return "Canteen", true
	case "LabTech", "Radiologist":
		return "Pathology", true
	case "Pharmacist", "StoreManager":
		return "Pharmacy", true
	default:
		return "", false
	}
}

func hrIsAdmin(role string) bool {
	return role == "SuperAdmin" || role == "HospitalAdmin" || role == "MedicalSuperintendent"
}

func hrIsHRManager(role string) bool {
	return hrIsAdmin(role) || role == "HR" || role == "Accountant"
}

func loadPayrollSettingsTx(ctx context.Context, tx pgx.Tx, tenantID string) PayrollSettings {
	cfg := DefaultPayrollSettings()
	_ = tx.QueryRow(ctx, `
		SELECT canteen_mode, pathology_mode, pharmacy_mode,
		       pf_rate_pct::float8, esic_rate_pct::float8, esic_gross_ceiling_paise,
		       pt_amount_paise, pt_min_gross_paise, ot_multiplier::float8,
		       standard_work_hours::float8, grace_minutes, late_marks_per_half_day,
		       night_allowance_paise, tds_doctor_pct::float8
		FROM hr_payroll_settings WHERE tenant_id = $1::uuid
	`, tenantID).Scan(
		&cfg.CanteenMode, &cfg.PathologyMode, &cfg.PharmacyMode,
		&cfg.PFRatePct, &cfg.ESICRatePct, &cfg.ESICGrossCeilingPaise,
		&cfg.PTAmountPaise, &cfg.PTMinGrossPaise, &cfg.OTMultiplier,
		&cfg.StandardWorkHours, &cfg.GraceMinutes, &cfg.LateMarksPerHalfDay,
		&cfg.NightAllowancePaise, &cfg.TDSDoctorPct,
	)
	return cfg
}

func (h *handler) getHRSettings(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var cfg PayrollSettings
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		cfg = loadPayrollSettingsTx(r.Context(), tx, id.TenantID)
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, cfg)
}

func (h *handler) putHRSettings(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	if !hrIsHRManager(id.Role) {
		platform.WriteError(w, http.StatusForbidden, "only HR or Hospital Admin can change payroll settings")
		return
	}
	var in PayrollSettings
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	def := DefaultPayrollSettings()
	normMode := func(m string) string {
		if m == "combined" {
			return "combined"
		}
		return "separate"
	}
	in.CanteenMode = normMode(in.CanteenMode)
	in.PathologyMode = normMode(in.PathologyMode)
	in.PharmacyMode = normMode(in.PharmacyMode)
	if in.StandardWorkHours <= 0 {
		in.StandardWorkHours = def.StandardWorkHours
	}
	if in.OTMultiplier <= 0 {
		in.OTMultiplier = def.OTMultiplier
	}
	if in.LateMarksPerHalfDay <= 0 {
		in.LateMarksPerHalfDay = def.LateMarksPerHalfDay
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO hr_payroll_settings (
				tenant_id, canteen_mode, pathology_mode, pharmacy_mode,
				pf_rate_pct, esic_rate_pct, esic_gross_ceiling_paise,
				pt_amount_paise, pt_min_gross_paise, ot_multiplier,
				standard_work_hours, grace_minutes, late_marks_per_half_day,
				night_allowance_paise, tds_doctor_pct, updated_by, updated_at
			) VALUES (
				$1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, NOW()
			)
			ON CONFLICT (tenant_id) DO UPDATE SET
				canteen_mode = EXCLUDED.canteen_mode,
				pathology_mode = EXCLUDED.pathology_mode,
				pharmacy_mode = EXCLUDED.pharmacy_mode,
				pf_rate_pct = EXCLUDED.pf_rate_pct,
				esic_rate_pct = EXCLUDED.esic_rate_pct,
				esic_gross_ceiling_paise = EXCLUDED.esic_gross_ceiling_paise,
				pt_amount_paise = EXCLUDED.pt_amount_paise,
				pt_min_gross_paise = EXCLUDED.pt_min_gross_paise,
				ot_multiplier = EXCLUDED.ot_multiplier,
				standard_work_hours = EXCLUDED.standard_work_hours,
				grace_minutes = EXCLUDED.grace_minutes,
				late_marks_per_half_day = EXCLUDED.late_marks_per_half_day,
				night_allowance_paise = EXCLUDED.night_allowance_paise,
				tds_doctor_pct = EXCLUDED.tds_doctor_pct,
				updated_by = EXCLUDED.updated_by,
				updated_at = NOW()
		`, id.TenantID, in.CanteenMode, in.PathologyMode, in.PharmacyMode,
			in.PFRatePct, in.ESICRatePct, in.ESICGrossCeilingPaise,
			in.PTAmountPaise, in.PTMinGrossPaise, in.OTMultiplier,
			in.StandardWorkHours, in.GraceMinutes, in.LateMarksPerHalfDay,
			in.NightAllowancePaise, in.TDSDoctorPct, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save hr settings", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, in)
}

func (h *handler) hrDashboard(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	var headcount, presentToday, absentToday, lateToday, openLeaves, expiringDocs, activeAdvances, payrollGenerated, payrollLocked int64
	var payrollNetPaise int64
	byUnit := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `
			SELECT COUNT(*) FROM staff_employees WHERE tenant_id = $1::uuid AND active = TRUE AND ($2 = '' OR payroll_unit = $2)
		`, id.TenantID, unit).Scan(&headcount)
		_ = tx.QueryRow(r.Context(), `
			SELECT COUNT(*) FILTER (WHERE a.status IN ('Present','HalfDay')),
			       COUNT(*) FILTER (WHERE a.status = 'Absent'),
			       COUNT(*) FILTER (WHERE a.is_late = TRUE)
			FROM staff_attendance a
			JOIN staff_employees e ON e.id = a.employee_id
			WHERE a.tenant_id = $1::uuid AND a.attendance_date = CURRENT_DATE AND ($2 = '' OR e.payroll_unit = $2)
		`, id.TenantID, unit).Scan(&presentToday, &absentToday, &lateToday)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM staff_leaves WHERE tenant_id = $1::uuid AND status = 'Pending'`, id.TenantID).Scan(&openLeaves)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM employee_documents WHERE tenant_id = $1::uuid AND expiry_date IS NOT NULL AND expiry_date <= CURRENT_DATE + 30`, id.TenantID).Scan(&expiringDocs)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM staff_advances_loans WHERE tenant_id = $1::uuid AND status = 'Active' AND remaining_paise > 0`, id.TenantID).Scan(&activeAdvances)
		_ = tx.QueryRow(r.Context(), `
			SELECT COUNT(*), COUNT(*) FILTER (WHERE locked = TRUE), COALESCE(SUM(net_paise), 0)
			FROM payroll_runs WHERE tenant_id = $1::uuid AND payroll_month = $2 AND ($3 = '' OR payroll_unit = $3)
		`, id.TenantID, month, unit).Scan(&payrollGenerated, &payrollLocked, &payrollNetPaise)
		rows, err := tx.Query(r.Context(), `
			SELECT payroll_unit, COUNT(*), COALESCE(SUM(base_salary_paise + hra_paise + allowance_paise), 0)
			FROM staff_employees WHERE tenant_id = $1::uuid AND active = TRUE AND ($2 = '' OR payroll_unit = $2)
			GROUP BY payroll_unit ORDER BY payroll_unit
		`, id.TenantID, unit)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var u string
				var cnt, gross int64
				if rows.Scan(&u, &cnt, &gross) == nil {
					byUnit = append(byUnit, map[string]any{"unit": u, "count": cnt, "monthly_gross_inr": float64(gross) / 100.0})
				}
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"month":             month,
		"headcount":         headcount,
		"present_today":     presentToday,
		"absent_today":      absentToday,
		"late_today":        lateToday,
		"open_leaves":       openLeaves,
		"expiring_docs":     expiringDocs,
		"active_advances":   activeAdvances,
		"payroll_generated": payrollGenerated,
		"payroll_locked":    payrollLocked,
		"payroll_net_inr":   float64(payrollNetPaise) / 100.0,
		"by_unit":           byUnit,
	})
}

func (h *handler) listEmployees(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	dept := strings.TrimSpace(r.URL.Query().Get("department"))
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	includeInactive := r.URL.Query().Get("include_inactive") == "true"

	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, employee_code, biometric_id, username, full_name, payroll_unit, department, designation, COALESCE(sub_role, designation),
			       shift_name, phone, email, bank_account_no, ifsc_code, pan_no, uan_no,
			       base_salary_paise, hra_paise, allowance_paise,
			       pf_applicable, esic_applicable, pt_applicable, tds_applicable,
			       pf_rate_override::float8, esic_rate_override::float8, pt_amount_override_paise, ot_multiplier_override::float8,
			       COALESCE(canteen_staff_id, 0), active, COALESCE(joined_on::text,'')
			FROM staff_employees
			WHERE tenant_id = $1::uuid
			  AND ($2 = '' OR payroll_unit = $2)
			  AND ($3 = '' OR department = $3)
			  AND ($4 OR active = TRUE)
			  AND ($5 = '' OR LOWER(full_name) LIKE '%' || $5 || '%' OR LOWER(employee_code) LIKE '%' || $5 || '%' OR LOWER(designation) LIKE '%' || $5 || '%' OR LOWER(sub_role) LIKE '%' || $5 || '%')
			ORDER BY payroll_unit, employee_code
		`, id.TenantID, unit, dept, includeInactive, q)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var eid, baseP, hraP, allowP, csid int64
			var code, bio, uname, fn, punit, dpt, desig, srole, shift, ph, em, bank, ifsc, pan, uan, joined string
			var pfApp, esicApp, ptApp, tdsApp, active bool
			var pfOv, esicOv, otOv *float64
			var ptOv *int64
			if err := rows.Scan(&eid, &code, &bio, &uname, &fn, &punit, &dpt, &desig, &srole,
				&shift, &ph, &em, &bank, &ifsc, &pan, &uan,
				&baseP, &hraP, &allowP,
				&pfApp, &esicApp, &ptApp, &tdsApp,
				&pfOv, &esicOv, &ptOv, &otOv,
				&csid, &active, &joined); err != nil {
				continue
			}
			var ptOvINR any
			if ptOv != nil {
				ptOvINR = float64(*ptOv) / 100.0
			}
			items = append(items, map[string]any{
				"id": eid, "employee_code": code, "biometric_id": bio, "username": uname,
				"full_name": fn, "payroll_unit": punit, "department": dpt, "designation": desig, "sub_role": srole,
				"shift_name": shift, "phone": ph, "email": em, "bank_account_no": bank,
				"ifsc_code": ifsc, "pan_no": pan, "uan_no": uan,
				"base_salary_inr": float64(baseP) / 100.0, "hra_inr": float64(hraP) / 100.0,
				"allowance_inr": float64(allowP) / 100.0,
				"gross_inr":     float64(baseP+hraP+allowP) / 100.0,
				"pf_applicable": pfApp, "esic_applicable": esicApp, "pt_applicable": ptApp, "tds_applicable": tdsApp,
				"pf_rate_override": pfOv, "esic_rate_override": esicOv, "pt_amount_override_inr": ptOvINR, "ot_multiplier_override": otOv,
				"canteen_staff_id": csid, "active": active, "joined_on": joined,
			})
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createEmployee(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		EmployeeCode        string   `json:"employee_code"`
		BiometricID         string   `json:"biometric_id"`
		Username            string   `json:"username"`
		FullName            string   `json:"full_name"`
		PayrollUnit         string   `json:"payroll_unit"`
		Department          string   `json:"department"`
		Designation         string   `json:"designation"`
		ShiftName           string   `json:"shift_name"`
		Phone               string   `json:"phone"`
		Email               string   `json:"email"`
		BankAccountNo       string   `json:"bank_account_no"`
		IFSCCode            string   `json:"ifsc_code"`
		PANNo               string   `json:"pan_no"`
		UANNo               string   `json:"uan_no"`
		BaseSalaryINR       float64  `json:"base_salary_inr"`
		HRAINR              float64  `json:"hra_inr"`
		AllowanceINR        float64  `json:"allowance_inr"`
		PFApplicable        *bool    `json:"pf_applicable"`
		ESICApplicable      *bool    `json:"esic_applicable"`
		PTApplicable        *bool    `json:"pt_applicable"`
		TDSApplicable       *bool    `json:"tds_applicable"`
		PFRateOverride      *float64 `json:"pf_rate_override"`
		ESICRateOverride    *float64 `json:"esic_rate_override"`
		PTAmountOverrideINR *float64 `json:"pt_amount_override_inr"`
		OTMultiplierOv      *float64 `json:"ot_multiplier_override"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	if strings.TrimSpace(in.FullName) == "" {
		platform.WriteError(w, http.StatusBadRequest, "full_name is required")
		return
	}
	if in.PayrollUnit == "" {
		in.PayrollUnit = "Hospital"
	}
	scoped, ok := hrScopedUnit(id.Role, in.PayrollUnit)
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	if scoped != "" {
		in.PayrollUnit = scoped
	}
	if in.ShiftName == "" {
		in.ShiftName = "Morning"
	}
	if in.Department == "" {
		in.Department = in.PayrollUnit
	}
	if in.EmployeeCode == "" {
		prefix := "EWH"
		switch in.PayrollUnit {
		case "Canteen":
			prefix = "CAN"
		case "Pathology":
			prefix = "PAT"
		case "Pharmacy":
			prefix = "MED"
		}
		in.EmployeeCode = fmt.Sprintf("%s-%s", prefix, time.Now().Format("01021504"))
	}
	pfApp, esicApp, ptApp, tdsApp := true, true, true, false
	if in.PFApplicable != nil {
		pfApp = *in.PFApplicable
	}
	if in.ESICApplicable != nil {
		esicApp = *in.ESICApplicable
	}
	if in.PTApplicable != nil {
		ptApp = *in.PTApplicable
	}
	if in.TDSApplicable != nil {
		tdsApp = *in.TDSApplicable
	}
	var ptOv *int64
	if in.PTAmountOverrideINR != nil {
		v := int64(math.Round(*in.PTAmountOverrideINR * 100))
		ptOv = &v
	}

	var eid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var canteenStaffID *int64
		// Always-on auto-sync: Canteen employees also appear in canteen_staff regardless of payroll mode
		if in.PayrollUnit == "Canteen" {
			var csid int64
			if err := tx.QueryRow(r.Context(), `
				INSERT INTO canteen_staff (tenant_id, full_name, role_title, shift_name, phone, attendance_status, active)
				VALUES ($1::uuid, $2, COALESCE(NULLIF($3,''),'Kitchen Staff'), $4, $5, 'Present', TRUE)
				RETURNING id
			`, id.TenantID, in.FullName, in.Designation, in.ShiftName, in.Phone).Scan(&csid); err == nil {
				canteenStaffID = &csid
			}
		}
		return tx.QueryRow(r.Context(), `
			INSERT INTO staff_employees (
				tenant_id, employee_code, biometric_id, username, full_name, payroll_unit, department, designation,
				shift_name, phone, email, bank_account_no, ifsc_code, pan_no, uan_no,
				base_salary_paise, hra_paise, allowance_paise,
				pf_applicable, esic_applicable, pt_applicable, tds_applicable,
				pf_rate_override, esic_rate_override, pt_amount_override_paise, ot_multiplier_override,
				canteen_staff_id
			) VALUES (
				$1::uuid, $2, $3, $4, $5, $6, $7, $8,
				$9, $10, $11, $12, $13, $14, $15,
				$16, $17, $18,
				$19, $20, $21, $22,
				$23, $24, $25, $26,
				$27
			) RETURNING id
		`, id.TenantID, in.EmployeeCode, in.BiometricID, in.Username, in.FullName, in.PayrollUnit, in.Department, in.Designation,
			in.ShiftName, in.Phone, in.Email, in.BankAccountNo, in.IFSCCode, in.PANNo, in.UANNo,
			int64(math.Round(in.BaseSalaryINR*100)), int64(math.Round(in.HRAINR*100)), int64(math.Round(in.AllowanceINR*100)),
			pfApp, esicApp, ptApp, tdsApp,
			in.PFRateOverride, in.ESICRateOverride, ptOv, in.OTMultiplierOv, canteenStaffID).Scan(&eid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create employee", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": eid, "employee_code": in.EmployeeCode})
}

func (h *handler) updateEmployee(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	eid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid employee id")
		return
	}
	var in struct {
		BiometricID         *string  `json:"biometric_id"`
		FullName            *string  `json:"full_name"`
		Department          *string  `json:"department"`
		Designation         *string  `json:"designation"`
		ShiftName           *string  `json:"shift_name"`
		Phone               *string  `json:"phone"`
		Email               *string  `json:"email"`
		BankAccountNo       *string  `json:"bank_account_no"`
		IFSCCode            *string  `json:"ifsc_code"`
		PANNo               *string  `json:"pan_no"`
		UANNo               *string  `json:"uan_no"`
		BaseSalaryINR       *float64 `json:"base_salary_inr"`
		HRAINR              *float64 `json:"hra_inr"`
		AllowanceINR        *float64 `json:"allowance_inr"`
		PFApplicable        *bool    `json:"pf_applicable"`
		ESICApplicable      *bool    `json:"esic_applicable"`
		PTApplicable        *bool    `json:"pt_applicable"`
		TDSApplicable       *bool    `json:"tds_applicable"`
		PFRateOverride      *float64 `json:"pf_rate_override"`
		ESICRateOverride    *float64 `json:"esic_rate_override"`
		PTAmountOverrideINR *float64 `json:"pt_amount_override_inr"`
		OTMultiplierOv      *float64 `json:"ot_multiplier_override"`
		Active              *bool    `json:"active"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	toPaisePtr := func(p *float64) *int64 {
		if p == nil {
			return nil
		}
		v := int64(math.Round(*p * 100))
		return &v
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var unit string
		var csid *int64
		if err := tx.QueryRow(r.Context(), `SELECT payroll_unit, canteen_staff_id FROM staff_employees WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, eid).Scan(&unit, &csid); err != nil {
			return err
		}
		scoped, ok := hrScopedUnit(id.Role, unit)
		if !ok || (scoped != "" && scoped != unit) {
			return fmt.Errorf("forbidden unit")
		}
		_, err := tx.Exec(r.Context(), `
			UPDATE staff_employees SET
				biometric_id = COALESCE($3, biometric_id),
				full_name = COALESCE($4, full_name),
				department = COALESCE($5, department),
				designation = COALESCE($6, designation),
				shift_name = COALESCE($7, shift_name),
				phone = COALESCE($8, phone),
				email = COALESCE($9, email),
				bank_account_no = COALESCE($10, bank_account_no),
				ifsc_code = COALESCE($11, ifsc_code),
				pan_no = COALESCE($12, pan_no),
				uan_no = COALESCE($13, uan_no),
				base_salary_paise = COALESCE($14, base_salary_paise),
				hra_paise = COALESCE($15, hra_paise),
				allowance_paise = COALESCE($16, allowance_paise),
				pf_applicable = COALESCE($17, pf_applicable),
				esic_applicable = COALESCE($18, esic_applicable),
				pt_applicable = COALESCE($19, pt_applicable),
				tds_applicable = COALESCE($20, tds_applicable),
				pf_rate_override = COALESCE($21, pf_rate_override),
				esic_rate_override = COALESCE($22, esic_rate_override),
				pt_amount_override_paise = COALESCE($23, pt_amount_override_paise),
				ot_multiplier_override = COALESCE($24, ot_multiplier_override),
				active = COALESCE($25, active)
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, eid, in.BiometricID, in.FullName, in.Department, in.Designation, in.ShiftName,
			in.Phone, in.Email, in.BankAccountNo, in.IFSCCode, in.PANNo, in.UANNo,
			toPaisePtr(in.BaseSalaryINR), toPaisePtr(in.HRAINR), toPaisePtr(in.AllowanceINR),
			in.PFApplicable, in.ESICApplicable, in.PTApplicable, in.TDSApplicable,
			in.PFRateOverride, in.ESICRateOverride, toPaisePtr(in.PTAmountOverrideINR), in.OTMultiplierOv, in.Active)
		if err != nil {
			return err
		}
		if csid != nil && *csid > 0 {
			_, _ = tx.Exec(r.Context(), `
				UPDATE canteen_staff SET
					full_name = COALESCE($3, full_name),
					role_title = COALESCE($4, role_title),
					shift_name = COALESCE($5, shift_name),
					phone = COALESCE($6, phone),
					active = COALESCE($7, active)
				WHERE tenant_id = $1::uuid AND id = $2
			`, id.TenantID, *csid, in.FullName, in.Designation, in.ShiftName, in.Phone, in.Active)
		}
		return nil
	})
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": eid, "updated": true})
}

func (h *handler) deleteEmployee(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	eid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid employee id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var csid *int64
		_ = tx.QueryRow(r.Context(), `UPDATE staff_employees SET active = FALSE WHERE tenant_id = $1::uuid AND id = $2 RETURNING canteen_staff_id`, id.TenantID, eid).Scan(&csid)
		if csid != nil && *csid > 0 {
			_, _ = tx.Exec(r.Context(), `UPDATE canteen_staff SET active = FALSE WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, *csid)
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": eid, "active": false})
}

func (h *handler) getDailyAttendance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}
	dept := strings.TrimSpace(r.URL.Query().Get("department"))
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT e.id, e.employee_code, e.biometric_id, e.full_name, e.payroll_unit, e.department, e.designation,
			       COALESCE(a.shift_name, e.shift_name), COALESCE(a.status, 'Present'),
			       COALESCE(a.check_in_time, ''), COALESCE(a.check_out_time, ''),
			       COALESCE(a.late_minutes, 0), COALESCE(a.is_late, FALSE),
			       COALESCE(a.is_night_shift, e.shift_name = 'Night'),
			       COALESCE(a.is_double_shift, FALSE),
			       COALESCE(a.overtime_hours::float8, 0),
			       COALESCE(a.source, 'Unmarked'),
			       COALESCE(a.locked, FALSE),
			       a.id IS NOT NULL
			FROM staff_employees e
			LEFT JOIN staff_attendance a ON a.employee_id = e.id AND a.attendance_date = $2::date
			WHERE e.tenant_id = $1::uuid AND e.active = TRUE
			  AND ($3 = '' OR e.payroll_unit = $3)
			  AND ($4 = '' OR e.department = $4)
			ORDER BY e.payroll_unit, e.employee_code
		`, id.TenantID, dateStr, unit, dept)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var eid int64
			var code, bio, fn, punit, dpt, desig, shift, st, cin, cout, src string
			var lateMin int
			var isLate, isNight, isDouble, locked, saved bool
			var ot float64
			if rows.Scan(&eid, &code, &bio, &fn, &punit, &dpt, &desig, &shift, &st, &cin, &cout, &lateMin, &isLate, &isNight, &isDouble, &ot, &src, &locked, &saved) == nil {
				items = append(items, map[string]any{
					"employee_id": eid, "employee_code": code, "biometric_id": bio, "full_name": fn,
					"payroll_unit": punit, "department": dpt, "designation": desig,
					"attendance_date": dateStr, "shift_name": shift, "status": st,
					"check_in_time": cin, "check_out_time": cout,
					"late_minutes": lateMin, "is_late": isLate,
					"is_night_shift": isNight, "is_double_shift": isDouble,
					"overtime_hours": ot, "source": src, "locked": locked, "saved": saved,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) bulkSaveAttendance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Date    string `json:"date"`
		Entries []struct {
			EmployeeID    int64   `json:"employee_id"`
			ShiftName     string  `json:"shift_name"`
			Status        string  `json:"status"`
			CheckInTime   string  `json:"check_in_time"`
			CheckOutTime  string  `json:"check_out_time"`
			LateMinutes   int     `json:"late_minutes"`
			IsLate        *bool   `json:"is_late"`
			IsNightShift  bool    `json:"is_night_shift"`
			IsDoubleShift bool    `json:"is_double_shift"`
			OvertimeHours float64 `json:"overtime_hours"`
		} `json:"entries"`
	}
	if !platform.DecodeJSON(w, r, 128<<10, &in) {
		return
	}
	if in.Date == "" {
		in.Date = time.Now().Format("2006-01-02")
	}
	saved, skippedLocked := 0, 0
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		cfg := loadPayrollSettingsTx(r.Context(), tx, id.TenantID)
		for _, e := range in.Entries {
			var unit string
			var csid *int64
			if err := tx.QueryRow(r.Context(), `SELECT payroll_unit, canteen_staff_id FROM staff_employees WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, e.EmployeeID).Scan(&unit, &csid); err != nil {
				continue
			}
			scoped, ok := hrScopedUnit(id.Role, unit)
			if !ok || (scoped != "" && scoped != unit) {
				continue
			}
			var locked bool
			_ = tx.QueryRow(r.Context(), `SELECT COALESCE(locked, FALSE) FROM staff_attendance WHERE tenant_id = $1::uuid AND employee_id = $2 AND attendance_date = $3::date`, id.TenantID, e.EmployeeID, in.Date).Scan(&locked)
			if locked {
				skippedLocked++
				continue
			}
			shift := e.ShiftName
			if shift == "" {
				shift = "Morning"
			}
			st := e.Status
			if st == "" {
				st = "Present"
			}
			lateMin := e.LateMinutes
			if lateMin == 0 && e.CheckInTime != "" && st == "Present" {
				lateMin = computeLateMinutes(shift, e.CheckInTime)
			}
			isLate := lateMin > cfg.GraceMinutes
			if e.IsLate != nil {
				isLate = *e.IsLate
			}
			ot := e.OvertimeHours
			if e.IsDoubleShift && ot < cfg.StandardWorkHours {
				ot = cfg.StandardWorkHours
			}
			_, err := tx.Exec(r.Context(), `
				INSERT INTO staff_attendance (
					tenant_id, employee_id, attendance_date, shift_name, status,
					check_in_time, check_out_time, late_minutes, is_late,
					is_night_shift, is_double_shift, overtime_hours, source, marked_by, updated_at
				) VALUES (
					$1::uuid, $2, $3::date, $4, $5,
					$6, $7, $8, $9,
					$10, $11, $12, 'Manual', $13, NOW()
				)
				ON CONFLICT (tenant_id, employee_id, attendance_date) DO UPDATE SET
					shift_name = EXCLUDED.shift_name,
					status = EXCLUDED.status,
					check_in_time = EXCLUDED.check_in_time,
					check_out_time = EXCLUDED.check_out_time,
					late_minutes = EXCLUDED.late_minutes,
					is_late = EXCLUDED.is_late,
					is_night_shift = EXCLUDED.is_night_shift,
					is_double_shift = EXCLUDED.is_double_shift,
					overtime_hours = EXCLUDED.overtime_hours,
					source = 'Manual',
					marked_by = EXCLUDED.marked_by,
					updated_at = NOW()
				WHERE staff_attendance.locked = FALSE
			`, id.TenantID, e.EmployeeID, in.Date, shift, st, e.CheckInTime, e.CheckOutTime, lateMin, isLate, e.IsNightShift, e.IsDoubleShift, ot, id.Username)
			if err == nil {
				saved++
				// Mirror today's Canteen attendance back to canteen_staff
				if csid != nil && *csid > 0 && in.Date == time.Now().Format("2006-01-02") {
					csStatus := "Present"
					if st == "Absent" {
						csStatus = "Absent"
					} else if st == "WeekOff" || st == "Leave" {
						csStatus = "Off"
					}
					_, _ = tx.Exec(r.Context(), `UPDATE canteen_staff SET attendance_status = $3, shift_name = $4 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, *csid, csStatus, shift)
				}
			}
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "bulk save attendance", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"date": in.Date, "saved": saved, "skipped_locked": skippedLocked})
}

func computeLateMinutes(shift, hhmm string) int {
	t, err := time.Parse("15:04", strings.TrimSpace(hhmm))
	if err != nil {
		return 0
	}
	startH := 9
	switch shift {
	case "Evening":
		startH = 14
	case "Night":
		startH = 22
	}
	actual := t.Hour()*60 + t.Minute()
	expected := startH * 60
	if actual > expected {
		return actual - expected
	}
	return 0
}

func computeWorkHours(cin, cout string) float64 {
	t1, err1 := time.Parse("15:04", strings.TrimSpace(cin))
	t2, err2 := time.Parse("15:04", strings.TrimSpace(cout))
	if err1 != nil || err2 != nil {
		return 0
	}
	diff := t2.Sub(t1).Hours()
	if diff < 0 {
		diff += 24
	}
	return math.Round(diff*100) / 100
}

func (h *handler) getMonthlyAttendance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	tStart, err := time.Parse("2006-01", month)
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid month (use YYYY-MM)")
		return
	}
	daysInMonth := tStart.AddDate(0, 1, -1).Day()
	type empGrid struct {
		ID           int64             `json:"employee_id"`
		Code         string            `json:"employee_code"`
		Name         string            `json:"full_name"`
		Unit         string            `json:"payroll_unit"`
		Department   string            `json:"department"`
		Days         map[string]string `json:"days"`
		Present      float64           `json:"present"`
		Absent       float64           `json:"absent"`
		LateCount    int               `json:"late_count"`
		NightShifts  int               `json:"night_shifts"`
		DoubleShifts int               `json:"double_shifts"`
		OTHours      float64           `json:"overtime_hours"`
	}
	byEmp := make(map[int64]*empGrid)
	order := make([]int64, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		erows, err := tx.Query(r.Context(), `
			SELECT id, employee_code, full_name, payroll_unit, department
			FROM staff_employees WHERE tenant_id = $1::uuid AND active = TRUE AND ($2 = '' OR payroll_unit = $2)
			ORDER BY payroll_unit, employee_code
		`, id.TenantID, unit)
		if err != nil {
			return err
		}
		for erows.Next() {
			g := &empGrid{Days: map[string]string{}}
			if erows.Scan(&g.ID, &g.Code, &g.Name, &g.Unit, &g.Department) == nil {
				byEmp[g.ID] = g
				order = append(order, g.ID)
			}
		}
		erows.Close()

		arows, err := tx.Query(r.Context(), `
			SELECT employee_id, EXTRACT(DAY FROM attendance_date)::int, status, is_late, is_night_shift, is_double_shift, overtime_hours::float8
			FROM staff_attendance
			WHERE tenant_id = $1::uuid AND to_char(attendance_date, 'YYYY-MM') = $2
		`, id.TenantID, month)
		if err != nil {
			return err
		}
		defer arows.Close()
		for arows.Next() {
			var eid int64
			var day int
			var st string
			var late, night, dbl bool
			var ot float64
			if arows.Scan(&eid, &day, &st, &late, &night, &dbl, &ot) == nil {
				g, exists := byEmp[eid]
				if !exists {
					continue
				}
				code := "P"
				switch st {
				case "Absent":
					code = "A"
					g.Absent++
				case "HalfDay":
					code = "H"
					g.Present += 0.5
					g.Absent += 0.5
				case "Leave":
					code = "L"
					g.Present++
				case "WeekOff":
					code = "WO"
					g.Present++
				default:
					g.Present++
				}
				if dbl {
					code = "DS"
					g.DoubleShifts++
				} else if night {
					code = "NS"
					g.NightShifts++
				} else if late {
					code += "*"
				}
				if late {
					g.LateCount++
				}
				g.OTHours += ot
				g.Days[strconv.Itoa(day)] = code
			}
		}
		return nil
	})
	rows := make([]*empGrid, 0, len(order))
	for _, eid := range order {
		rows = append(rows, byEmp[eid])
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"month": month, "days_in_month": daysInMonth, "employees": rows})
}

func (h *handler) importBiometricCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var rawCSV string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		f, _, err := r.FormFile("file")
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "missing CSV file field 'file'")
			return
		}
		defer f.Close()
		b, _ := io.ReadAll(io.LimitReader(f, 4<<20))
		rawCSV = string(b)
	} else {
		var in struct {
			CSV string `json:"csv"`
		}
		if !platform.DecodeJSON(w, r, 4<<20, &in) {
			return
		}
		rawCSV = in.CSV
	}
	reader := csv.NewReader(bytes.NewBufferString(rawCSV))
	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		platform.WriteError(w, http.StatusBadRequest, "CSV must include header and at least one row (biometric_id,date,check_in,check_out,shift)")
		return
	}
	imported, unmatched := 0, 0
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		cfg := loadPayrollSettingsTx(r.Context(), tx, id.TenantID)
		for i, rec := range records {
			if i == 0 || len(rec) < 2 {
				continue
			}
			bio := strings.TrimSpace(rec[0])
			dateStr := strings.TrimSpace(rec[1])
			cin := ""
			cout := ""
			shift := "Morning"
			if len(rec) > 2 {
				cin = strings.TrimSpace(rec[2])
			}
			if len(rec) > 3 {
				cout = strings.TrimSpace(rec[3])
			}
			if len(rec) > 4 && strings.TrimSpace(rec[4]) != "" {
				shift = strings.TrimSpace(rec[4])
			}
			if bio == "" || dateStr == "" {
				continue
			}
			var eid int64
			if err := tx.QueryRow(r.Context(), `
				SELECT id FROM staff_employees
				WHERE tenant_id = $1::uuid AND (biometric_id = $2 OR employee_code = $2) LIMIT 1
			`, id.TenantID, bio).Scan(&eid); err != nil {
				unmatched++
				continue
			}
			hours := computeWorkHours(cin, cout)
			st := "Present"
			ot := 0.0
			isDouble := false
			if hours > 0 && hours < 5.0 {
				st = "HalfDay"
			} else if hours > cfg.StandardWorkHours {
				ot = math.Round((hours-cfg.StandardWorkHours)*100) / 100
				if hours >= cfg.StandardWorkHours*1.9 {
					isDouble = true
				}
			}
			lateMin := computeLateMinutes(shift, cin)
			isLate := lateMin > cfg.GraceMinutes
			isNight := shift == "Night"
			_, _ = tx.Exec(r.Context(), `
				INSERT INTO biometric_punches (tenant_id, biometric_id, device_sn, punch_type, raw_payload)
				VALUES ($1::uuid, $2, 'CSV-IMPORT', 'IN_OUT', $3)
			`, id.TenantID, bio, strings.Join(rec, ","))
			_, err := tx.Exec(r.Context(), `
				INSERT INTO staff_attendance (
					tenant_id, employee_id, attendance_date, shift_name, status,
					check_in_time, check_out_time, late_minutes, is_late,
					is_night_shift, is_double_shift, overtime_hours, source, marked_by, updated_at
				) VALUES (
					$1::uuid, $2, $3::date, $4, $5,
					$6, $7, $8, $9,
					$10, $11, $12, 'Biometric', $13, NOW()
				)
				ON CONFLICT (tenant_id, employee_id, attendance_date) DO UPDATE SET
					shift_name = EXCLUDED.shift_name,
					status = EXCLUDED.status,
					check_in_time = EXCLUDED.check_in_time,
					check_out_time = EXCLUDED.check_out_time,
					late_minutes = EXCLUDED.late_minutes,
					is_late = EXCLUDED.is_late,
					is_night_shift = EXCLUDED.is_night_shift,
					is_double_shift = EXCLUDED.is_double_shift,
					overtime_hours = EXCLUDED.overtime_hours,
					source = 'Biometric',
					marked_by = EXCLUDED.marked_by,
					updated_at = NOW()
				WHERE staff_attendance.locked = FALSE
			`, id.TenantID, eid, dateStr, shift, st, cin, cout, lateMin, isLate, isNight, isDouble, ot, id.Username)
			if err == nil {
				imported++
			}
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "import biometric csv", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"imported": imported, "unmatched": unmatched})
}

func (h *handler) exportAttendanceCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT e.employee_code, e.biometric_id, e.full_name, e.payroll_unit, e.department,
			       a.attendance_date::text, a.shift_name, a.status, a.check_in_time, a.check_out_time,
			       a.late_minutes, a.is_night_shift, a.is_double_shift, a.overtime_hours::float8, a.source
			FROM staff_attendance a
			JOIN staff_employees e ON e.id = a.employee_id
			WHERE a.tenant_id = $1::uuid AND to_char(a.attendance_date, 'YYYY-MM') = $2 AND ($3 = '' OR e.payroll_unit = $3)
			ORDER BY a.attendance_date, e.employee_code
		`, id.TenantID, month, unit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code, bio, fn, punit, dpt, dt, sh, st, cin, cout, src string
			var lateMin int
			var night, dbl bool
			var ot float64
			if rows.Scan(&code, &bio, &fn, &punit, &dpt, &dt, &sh, &st, &cin, &cout, &lateMin, &night, &dbl, &ot, &src) == nil {
				out = append(out, []string{code, bio, fn, punit, dpt, dt, sh, st, cin, cout, strconv.Itoa(lateMin), strconv.FormatBool(night), strconv.FormatBool(dbl), fmt.Sprintf("%.2f", ot), src})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "attendance-"+month+".csv", []string{"EmployeeCode", "BiometricID", "Name", "Unit", "Department", "Date", "Shift", "Status", "CheckIn", "CheckOut", "LateMin", "NightShift", "DoubleShift", "OTHours", "Source"}, out)
}

func (h *handler) listBiometricPunches(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT p.id, p.biometric_id, COALESCE(e.full_name, 'Unmapped ID'), p.device_sn, p.punch_time, p.punch_type, p.raw_payload
			FROM biometric_punches p
			LEFT JOIN staff_employees e ON e.tenant_id = p.tenant_id AND e.biometric_id = p.biometric_id
			WHERE p.tenant_id = $1::uuid
			ORDER BY p.punch_time DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid int64
			var bio, ename, sn, ptype, raw string
			var pt time.Time
			if rows.Scan(&pid, &bio, &ename, &sn, &pt, &ptype, &raw) == nil {
				out = append(out, map[string]any{"id": pid, "biometric_id": bio, "employee_name": ename, "device_sn": sn, "punch_time": pt, "punch_type": ptype, "raw_payload": raw})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

// webhookBiometricADMS receives live punches from eSSL / ZKTeco / BioMax ADMS push devices.
func (h *handler) webhookBiometricADMS(w http.ResponseWriter, r *http.Request) {
	secret := strings.TrimSpace(os.Getenv("BIOMETRIC_WEBHOOK_SECRET"))
	if secret != "" {
		provided := strings.TrimSpace(r.Header.Get("X-Biometric-Key"))
		if provided == "" {
			provided = strings.TrimSpace(r.URL.Query().Get("key"))
		}
		if provided != secret {
			platform.WriteError(w, http.StatusUnauthorized, "invalid biometric device key")
			return
		}
	}
	var in struct {
		TenantSlug  string `json:"tenant_slug"`
		DeviceSN    string `json:"device_sn"`
		BiometricID string `json:"biometric_id"`
		PunchTime   string `json:"punch_time"`
		PunchType   string `json:"punch_type"`
		ShiftName   string `json:"shift_name"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	slug := strings.TrimSpace(in.TenantSlug)
	if slug == "" {
		slug = strings.TrimSpace(r.Header.Get("X-Tenant-Slug"))
	}
	if slug == "" {
		slug = "endoworld"
	}
	if strings.TrimSpace(in.BiometricID) == "" {
		platform.WriteError(w, http.StatusBadRequest, "biometric_id is required")
		return
	}
	if in.DeviceSN == "" {
		in.DeviceSN = "ADMS-1"
	}
	if in.PunchType == "" {
		in.PunchType = "IN"
	}
	punchAt := time.Now()
	if in.PunchTime != "" {
		if parsed, err := time.Parse(time.RFC3339, in.PunchTime); err == nil {
			punchAt = parsed
		} else if parsed, err := time.Parse("2006-01-02 15:04:05", in.PunchTime); err == nil {
			punchAt = parsed
		}
	}
	var tenantID string
	if err := h.Pool.QueryRow(r.Context(), `SELECT id::text FROM tenants WHERE LOWER(slug) = LOWER($1)`, slug).Scan(&tenantID); err != nil {
		platform.WriteError(w, http.StatusNotFound, "tenant not found")
		return
	}
	var matched bool
	err := platform.WithTenantTx(r.Context(), h.Pool, tenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO biometric_punches (tenant_id, biometric_id, device_sn, punch_time, punch_type, raw_payload)
			VALUES ($1::uuid, $2, $3, $4, $5, $6)
		`, tenantID, in.BiometricID, in.DeviceSN, punchAt, in.PunchType, fmt.Sprintf("%s|%s|%s", in.DeviceSN, in.BiometricID, in.PunchType))
		if err != nil {
			return err
		}
		var eid int64
		var empShift string
		if err := tx.QueryRow(r.Context(), `SELECT id, shift_name FROM staff_employees WHERE tenant_id = $1::uuid AND biometric_id = $2 LIMIT 1`, tenantID, in.BiometricID).Scan(&eid, &empShift); err != nil {
			return nil
		}
		matched = true
		cfg := loadPayrollSettingsTx(r.Context(), tx, tenantID)
		shift := in.ShiftName
		if shift == "" {
			shift = empShift
		}
		dateStr := punchAt.Format("2006-01-02")
		hhmm := punchAt.Format("15:04")
		if strings.ToUpper(in.PunchType) == "OUT" {
			var cin string
			_ = tx.QueryRow(r.Context(), `SELECT COALESCE(check_in_time,'') FROM staff_attendance WHERE tenant_id=$1::uuid AND employee_id=$2 AND attendance_date=$3::date`, tenantID, eid, dateStr).Scan(&cin)
			hrs := computeWorkHours(cin, hhmm)
			ot := 0.0
			dbl := false
			if hrs > cfg.StandardWorkHours {
				ot = math.Round((hrs-cfg.StandardWorkHours)*100) / 100
				if hrs >= cfg.StandardWorkHours*1.9 {
					dbl = true
				}
			}
			_, _ = tx.Exec(r.Context(), `
				UPDATE staff_attendance SET check_out_time = $4, overtime_hours = $5, is_double_shift = $6, updated_at = NOW()
				WHERE tenant_id = $1::uuid AND employee_id = $2 AND attendance_date = $3::date AND locked = FALSE
			`, tenantID, eid, dateStr, hhmm, ot, dbl)
		} else {
			lateMin := computeLateMinutes(shift, hhmm)
			isLate := lateMin > cfg.GraceMinutes
			_, _ = tx.Exec(r.Context(), `
				INSERT INTO staff_attendance (tenant_id, employee_id, attendance_date, shift_name, status, check_in_time, late_minutes, is_late, is_night_shift, source, marked_by, updated_at)
				VALUES ($1::uuid, $2, $3::date, $4, 'Present', $5, $6, $7, $8, 'ADMS', $9, NOW())
				ON CONFLICT (tenant_id, employee_id, attendance_date) DO UPDATE SET
					check_in_time = CASE WHEN staff_attendance.check_in_time = '' THEN EXCLUDED.check_in_time ELSE staff_attendance.check_in_time END,
					late_minutes = CASE WHEN staff_attendance.check_in_time = '' THEN EXCLUDED.late_minutes ELSE staff_attendance.late_minutes END,
					is_late = CASE WHEN staff_attendance.check_in_time = '' THEN EXCLUDED.is_late ELSE staff_attendance.is_late END,
					updated_at = NOW()
				WHERE staff_attendance.locked = FALSE
			`, tenantID, eid, dateStr, shift, hhmm, lateMin, isLate, shift == "Night", in.DeviceSN)
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "biometric webhook", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"accepted": true, "tenant_slug": slug, "device_sn": in.DeviceSN, "biometric_id": in.BiometricID, "employee_matched": matched})
}
