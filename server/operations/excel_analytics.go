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
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerAnalyticsAndExtrasRoutes(mux *http.ServeMux) {
	// Role-aware Analytics Dashboard & Notification Bell
	mux.HandleFunc("GET /api/analytics/dashboard", h.analyticsDashboard)
	mux.HandleFunc("GET /api/notifications/summary", h.notificationsSummary)

	// Previous Salary History & MoM/YoY Comparison
	mux.HandleFunc("GET /api/hr/payroll/history", h.payrollHistory)

	// Shift Roster, Holidays & Salary Revisions
	mux.HandleFunc("GET /api/hr/roster", h.listRoster)
	mux.HandleFunc("POST /api/hr/roster", h.saveRoster)
	mux.HandleFunc("GET /api/hr/holidays", h.listHolidays)
	mux.HandleFunc("POST /api/hr/holidays", h.createHoliday)
	mux.HandleFunc("DELETE /api/hr/holidays/{id}", h.deleteHoliday)
	mux.HandleFunc("GET /api/hr/revisions", h.listRevisions)
	mux.HandleFunc("POST /api/hr/revisions", h.createRevision)

	// Canteen Wastage & Pharmacy Short-Book
	mux.HandleFunc("GET /api/ops/canteen/wastage", h.listWastage)
	mux.HandleFunc("POST /api/ops/canteen/wastage", h.createWastage)
	mux.HandleFunc("GET /api/pharmacy/short-book", h.listShortBook)
	mux.HandleFunc("POST /api/pharmacy/short-book", h.createShortBook)
	mux.HandleFunc("PATCH /api/pharmacy/short-book/{id}", h.updateShortBook)

	// Admin Activity & Audit Logs
	mux.HandleFunc("GET /api/admin/audit-logs", h.listAuditLogs)

	// Multi-Sheet Styled Excel (.xlsx) Exports & Imports
	mux.HandleFunc("GET /api/hr/excel/employees.xlsx", h.exportEmployeesXLSX)
	mux.HandleFunc("POST /api/hr/excel/employees/import", h.importEmployeesXLSX)
	mux.HandleFunc("GET /api/hr/excel/payroll.xlsx", h.exportPayrollXLSX)
	mux.HandleFunc("GET /api/hr/excel/attendance.xlsx", h.exportAttendanceXLSX)
	mux.HandleFunc("POST /api/hr/excel/attendance/import", h.importAttendanceXLSX)
	mux.HandleFunc("GET /api/ops/canteen/excel.xlsx", h.exportCanteenXLSX)
	mux.HandleFunc("GET /api/pharmacy/excel.xlsx", h.exportPharmacyXLSX)
	mux.HandleFunc("GET /api/finance/excel.xlsx", h.exportFinanceXLSX)
	mux.HandleFunc("GET /api/clinical/patients/excel.xlsx", h.exportPatientsXLSX)
}

func (h *handler) logAudit(r *http.Request, action, entityType, entityID, details string) {
	id := auth.IdentityFromContext(r.Context())
	if id.TenantID == "" {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO audit_logs (tenant_id, actor_username, actor_role, action, entity_type, entity_id, details)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		`, id.TenantID, id.Username, id.Role, action, entityType, entityID, details)
		return err
	})
}

func (h *handler) analyticsDashboard(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fromD, toD := platform.ParseDateRange(r)
	out := map[string]any{"period": r.URL.Query().Get("period"), "from": fromD, "to": toD}

	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		// 1. HR monthly payroll trend (12 mo)
		hrTrend := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT payroll_month, COALESCE(SUM(gross_paise),0)/100.0, COALESCE(SUM(net_paise),0)/100.0, COUNT(*)
			FROM payroll_runs WHERE tenant_id = $1::uuid
			GROUP BY payroll_month ORDER BY payroll_month ASC LIMIT 12
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var mo string
				var g, n float64
				var cnt int64
				if rows.Scan(&mo, &g, &n, &cnt) == nil {
					hrTrend = append(hrTrend, map[string]any{"month": mo, "gross": math.Round(g), "net": math.Round(n), "count": cnt})
				}
			}
		}
		out["hr_monthly_payroll"] = hrTrend

		// 2. HR unit split pie
		unitSplit := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT payroll_unit, COUNT(*) FROM staff_employees WHERE tenant_id = $1::uuid AND active = TRUE GROUP BY payroll_unit ORDER BY payroll_unit
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var u string
				var c int64
				if rows.Scan(&u, &c) == nil {
					unitSplit = append(unitSplit, map[string]any{"name": u, "value": c})
				}
			}
		}
		out["hr_unit_split"] = unitSplit

		// 3. Today's attendance breakdown bar
		var pres, late, abs, lvs int64
		_ = tx.QueryRow(r.Context(), `
			SELECT COUNT(*) FILTER (WHERE status = 'Present' AND is_late = FALSE),
			       COUNT(*) FILTER (WHERE is_late = TRUE),
			       COUNT(*) FILTER (WHERE status = 'Absent'),
			       COUNT(*) FILTER (WHERE status IN ('Leave','HalfDay'))
			FROM staff_attendance WHERE tenant_id = $1::uuid AND attendance_date = CURRENT_DATE
		`, id.TenantID).Scan(&pres, &late, &abs, &lvs)
		out["hr_attendance_today"] = []map[string]any{
			{"name": "Present", "value": pres},
			{"name": "Late", "value": late},
			{"name": "Leave/Half", "value": lvs},
			{"name": "Absent", "value": abs},
		}

		// 4. Canteen channel donut (date-filtered)
		cChannel := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT order_channel, COALESCE(SUM(total_paise),0)/100.0, COUNT(*)
			FROM canteen_orders WHERE tenant_id = $1::uuid AND delivery_status <> 'Cancelled'
			  AND ($2 = '' OR created_at::date >= $2::date)
			  AND ($3 = '' OR created_at::date <= $3::date)
			GROUP BY order_channel ORDER BY 2 DESC
		`, id.TenantID, fromD, toD); err == nil {
			defer rows.Close()
			for rows.Next() {
				var ch string
				var amt float64
				var cnt int64
				if rows.Scan(&ch, &amt, &cnt) == nil {
					cChannel = append(cChannel, map[string]any{"name": ch, "value": math.Round(amt), "orders": cnt})
				}
			}
		}
		out["canteen_by_channel"] = cChannel

		// 5. Canteen monthly collection vs expense
		cMonth := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT to_char(created_at, 'YYYY-MM') AS mo, COALESCE(SUM(total_paise),0)/100.0
			FROM canteen_orders WHERE tenant_id = $1::uuid AND delivery_status <> 'Cancelled'
			GROUP BY 1 ORDER BY 1 ASC LIMIT 12
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var mo string
				var rev float64
				if rows.Scan(&mo, &rev) == nil {
					var exp float64
					_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0)/100.0 FROM canteen_purchases WHERE tenant_id = $1::uuid AND to_char(created_at,'YYYY-MM') = $2 AND status <> 'Cancelled'`, id.TenantID, mo).Scan(&exp)
					cMonth = append(cMonth, map[string]any{"month": mo, "sales": math.Round(rev), "expense": math.Round(exp)})
				}
			}
		}
		out["canteen_by_month"] = cMonth

		// 6. Pharmacy stock health donut
		var pHealthy, pLow, pNearExp, pExp int64
		_ = tx.QueryRow(r.Context(), `
			SELECT COUNT(*) FILTER (WHERE expiry_date > CURRENT_DATE + 90 AND quantity > reorder_level),
			       COUNT(*) FILTER (WHERE expiry_date > CURRENT_DATE AND quantity <= reorder_level),
			       COUNT(*) FILTER (WHERE expiry_date > CURRENT_DATE AND expiry_date <= CURRENT_DATE + 90),
			       COUNT(*) FILTER (WHERE expiry_date <= CURRENT_DATE)
			FROM pharmacy_batches WHERE tenant_id = $1::uuid
		`, id.TenantID).Scan(&pHealthy, &pLow, &pNearExp, &pExp)
		out["pharmacy_stock_health"] = []map[string]any{
			{"name": "Healthy", "value": pHealthy},
			{"name": "Low Stock", "value": pLow},
			{"name": "Near Expiry", "value": pNearExp},
			{"name": "Expired", "value": pExp},
		}

		// 7. Pharmacy sales by month
		pSales := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT to_char(created_at,'YYYY-MM'), COALESCE(SUM(total_paise),0)/100.0, COUNT(*)
			FROM pharmacy_orders WHERE tenant_id = $1::uuid AND status <> 'Cancelled'
			GROUP BY 1 ORDER BY 1 ASC LIMIT 12
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var mo string
				var amt float64
				var cnt int64
				if rows.Scan(&mo, &amt, &cnt) == nil {
					pSales = append(pSales, map[string]any{"month": mo, "sales": math.Round(amt), "orders": cnt})
				}
			}
		}
		out["pharmacy_sales_by_month"] = pSales

		// 8. Billing mix by payer donut + monthly revenue
		bMode := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT payer_type, COALESCE(SUM(total_paise),0)/100.0 FROM invoices
			WHERE tenant_id = $1::uuid AND status <> 'Void'
			  AND ($2 = '' OR created_at::date >= $2::date)
			  AND ($3 = '' OR created_at::date <= $3::date)
			GROUP BY payer_type ORDER BY 2 DESC
		`, id.TenantID, fromD, toD); err == nil {
			defer rows.Close()
			for rows.Next() {
				var pt string
				var amt float64
				if rows.Scan(&pt, &amt) == nil {
					bMode = append(bMode, map[string]any{"name": pt, "value": math.Round(amt)})
				}
			}
		}
		out["billing_by_payer"] = bMode

		bMonth := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT to_char(created_at,'YYYY-MM'), COALESCE(SUM(total_paise),0)/100.0, COALESCE(SUM(paid_paise),0)/100.0
			FROM invoices WHERE tenant_id = $1::uuid AND status <> 'Void'
			GROUP BY 1 ORDER BY 1 ASC LIMIT 12
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var mo string
				var billed, collected float64
				if rows.Scan(&mo, &billed, &collected) == nil {
					bMonth = append(bMonth, map[string]any{"month": mo, "billed": math.Round(billed), "collected": math.Round(collected)})
				}
			}
		}
		out["billing_by_month"] = bMonth

		// 9. Beds by Ward bar
		wards := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT w.name,
			       COUNT(*) FILTER (WHERE b.status = 'Occupied'),
			       COUNT(*) FILTER (WHERE b.status = 'Available'),
			       COUNT(*) FILTER (WHERE b.status = 'Cleaning')
			FROM beds b JOIN wards w ON w.id = b.ward_id
			WHERE b.tenant_id = $1::uuid GROUP BY w.name ORDER BY w.name
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var wn string
				var occ, av, cl int64
				if rows.Scan(&wn, &occ, &av, &cl) == nil {
					wards = append(wards, map[string]any{"ward": wn, "occupied": occ, "available": av, "cleaning": cl})
				}
			}
		}
		out["beds_by_ward"] = wards

		// 10. Diagnostics by kind donut
		diags := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT order_kind, COUNT(*) FROM diagnostic_orders WHERE tenant_id = $1::uuid GROUP BY order_kind ORDER BY 2 DESC
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var k string
				var c int64
				if rows.Scan(&k, &c) == nil {
					diags = append(diags, map[string]any{"name": k, "value": c})
				}
			}
		}
		out["diagnostics_by_kind"] = diags

		// 11. Period Revenue Mix Pie (for Admin overview)
		var opdRev, canRev, phRev float64
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(paid_paise),0)/100.0 FROM invoices WHERE tenant_id=$1::uuid AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date)`, id.TenantID, fromD, toD).Scan(&opdRev)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0)/100.0 FROM canteen_orders WHERE tenant_id=$1::uuid AND delivery_status<>'Cancelled' AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date)`, id.TenantID, fromD, toD).Scan(&canRev)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0)/100.0 FROM pharmacy_orders WHERE tenant_id=$1::uuid AND status<>'Cancelled' AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date)`, id.TenantID, fromD, toD).Scan(&phRev)
		out["revenue_mix"] = []map[string]any{
			{"name": "Hospital Bills", "value": math.Round(opdRev)},
			{"name": "Medical Store", "value": math.Round(phRev)},
			{"name": "Canteen", "value": math.Round(canRev)},
		}

		// 12. Period summary KPIs
		var pOrders, cOrders, opdCount int64
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM pharmacy_orders WHERE tenant_id=$1::uuid AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date)`, id.TenantID, fromD, toD).Scan(&pOrders)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM canteen_orders WHERE tenant_id=$1::uuid AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date)`, id.TenantID, fromD, toD).Scan(&cOrders)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id=$1::uuid AND ($2='' OR visit_date >= $2::date) AND ($3='' OR visit_date <= $3::date)`, id.TenantID, fromD, toD).Scan(&opdCount)
		out["summary"] = map[string]any{
			"hospital_revenue": math.Round(opdRev),
			"pharmacy_sales":   math.Round(phRev),
			"pharmacy_orders":  pOrders,
			"canteen_sales":    math.Round(canRev),
			"canteen_orders":   cOrders,
			"opd_visits":       opdCount,
		}

		// 13. v19 Extended Role-Specific Analytics (NO hospital revenue leaked to non-finance roles!)
		opdTrend := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `
			SELECT visit_date::text, COUNT(*) FROM opd_visits
			WHERE tenant_id=$1::uuid AND visit_date >= CURRENT_DATE - 6
			GROUP BY visit_date ORDER BY visit_date ASC
		`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var dt string
				var cnt int64
				if rows.Scan(&dt, &cnt) == nil {
					opdTrend = append(opdTrend, map[string]any{"day": dt[5:], "visits": cnt})
				}
			}
		}
		out["opd_daily_trend"] = opdTrend

		opdStatus := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `SELECT status, COUNT(*) FROM opd_visits WHERE tenant_id=$1::uuid GROUP BY status ORDER BY 2 DESC`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var st string
				var cnt int64
				if rows.Scan(&st, &cnt) == nil {
					opdStatus = append(opdStatus, map[string]any{"name": st, "value": cnt})
				}
			}
		}
		out["opd_by_status"] = opdStatus

		fieldCats := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `SELECT category, COUNT(*) FROM field_ops_events WHERE tenant_id=$1::uuid GROUP BY category ORDER BY 2 DESC LIMIT 8`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var cat string
				var cnt int64
				if rows.Scan(&cat, &cnt) == nil {
					fieldCats = append(fieldCats, map[string]any{"name": cat, "value": cnt})
				}
			}
		}
		out["field_events_by_category"] = fieldCats

		diagStatus := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `SELECT status, COUNT(*) FROM diagnostic_orders WHERE tenant_id=$1::uuid GROUP BY status ORDER BY 2 DESC`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var st string
				var cnt int64
				if rows.Scan(&st, &cnt) == nil {
					diagStatus = append(diagStatus, map[string]any{"name": st, "value": cnt})
				}
			}
		}
		out["diagnostics_by_status"] = diagStatus

		licStatus := make([]map[string]any, 0)
		if rows, err := tx.Query(r.Context(), `SELECT status, COUNT(*) FROM hospital_licenses WHERE tenant_id=$1::uuid GROUP BY status`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var st string
				var cnt int64
				if rows.Scan(&st, &cnt) == nil {
					licStatus = append(licStatus, map[string]any{"name": st, "value": cnt})
				}
			}
		}
		out["licenses_by_status"] = licStatus

		var pendingLeaves, openIncidents, shortBookPending, activePorters, activeSOS, wastageLoss, pendingSpecReq, specialDiets int64
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM staff_leaves WHERE tenant_id=$1::uuid AND status='Pending'`, id.TenantID).Scan(&pendingLeaves)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM quality_incidents WHERE tenant_id=$1::uuid AND status <> 'Closed'`, id.TenantID).Scan(&openIncidents)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM pharmacy_short_book WHERE tenant_id=$1::uuid AND status='Open'`, id.TenantID).Scan(&shortBookPending)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM porter_tasks WHERE tenant_id=$1::uuid AND status <> 'Completed'`, id.TenantID).Scan(&activePorters)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM field_ops_events WHERE tenant_id=$1::uuid AND category='CodeVioletSOS' AND status='Active'`, id.TenantID).Scan(&activeSOS)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(est_loss_inr),0)::bigint FROM canteen_wastage WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&wastageLoss)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM specialty_pack_requests WHERE tenant_id=$1::uuid AND status='Pending'`, id.TenantID).Scan(&pendingSpecReq)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM canteen_orders WHERE tenant_id=$1::uuid AND diet_type <> '' AND diet_type <> 'Normal'`, id.TenantID).Scan(&specialDiets)
		out["ops_counts"] = map[string]any{
			"pending_leaves":        pendingLeaves,
			"open_incidents":        openIncidents,
			"shortbook_pending":     shortBookPending,
			"active_porters":        activePorters,
			"active_sos":            activeSOS,
			"wastage_loss_inr":      wastageLoss,
			"pending_spec_requests": pendingSpecReq,
			"special_diets":         specialDiets,
		}

		// Referring GP personal referral summary
		if id.Role == "ReferringGP" {
			var gpTotal, gpWaiting, gpDone int64
			_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&gpTotal)
			_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id=$1::uuid AND status='Waiting'`, id.TenantID).Scan(&gpWaiting)
			_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id=$1::uuid AND status='Completed'`, id.TenantID).Scan(&gpDone)
			out["gp_summary"] = map[string]any{
				"total_referred": gpTotal,
				"waiting":        gpWaiting,
				"completed":      gpDone,
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) notificationsSummary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var expDocs, lowCan, lowPh, openLeaves, sos int64
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM employee_documents WHERE tenant_id=$1::uuid AND expiry_date IS NOT NULL AND expiry_date <= CURRENT_DATE + 30`, id.TenantID).Scan(&expDocs)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM canteen_inventory WHERE tenant_id=$1::uuid AND quantity <= reorder_level`, id.TenantID).Scan(&lowCan)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM pharmacy_batches WHERE tenant_id=$1::uuid AND quantity <= reorder_level`, id.TenantID).Scan(&lowPh)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM staff_leaves WHERE tenant_id=$1::uuid AND status='Pending'`, id.TenantID).Scan(&openLeaves)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM field_ops_events WHERE tenant_id=$1::uuid AND category='CodeVioletSOS' AND status='Active'`, id.TenantID).Scan(&sos)

		if sos > 0 {
			items = append(items, map[string]any{"kind": "critical", "title": fmt.Sprintf("%d Active Code Violet Alert(s)", sos), "route": "sec/home"})
		}
		if expDocs > 0 {
			items = append(items, map[string]any{"kind": "warn", "title": fmt.Sprintf("%d Staff License / Doc(s) Expiring Soon", expDocs), "route": "hr/documents"})
		}
		if openLeaves > 0 {
			items = append(items, map[string]any{"kind": "info", "title": fmt.Sprintf("%d Leave Request(s) Pending Approval", openLeaves), "route": "hr/leaves"})
		}
		if lowPh > 0 {
			items = append(items, map[string]any{"kind": "warn", "title": fmt.Sprintf("%d Low-Stock Medicine Batch(es)", lowPh), "route": "pharmacy/stock"})
		}
		if lowCan > 0 {
			items = append(items, map[string]any{"kind": "warn", "title": fmt.Sprintf("%d Low Kitchen Grocery Item(s)", lowCan), "route": "canteen/inventory"})
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"count": len(items), "items": items})
}

func (h *handler) payrollHistory(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	year := strings.TrimSpace(r.URL.Query().Get("year"))
	unit, ok := hrScopedUnit(id.Role, r.URL.Query().Get("unit"))
	if !ok {
		platform.WriteError(w, http.StatusForbidden, "not allowed")
		return
	}
	months := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT payroll_month, COUNT(*), COALESCE(SUM(gross_paise),0), COALESCE(SUM(pf_paise),0),
			       COALESCE(SUM(esic_paise),0), COALESCE(SUM(pt_paise),0), COALESCE(SUM(tds_paise),0),
			       COALESCE(SUM(net_paise),0), COUNT(*) FILTER (WHERE locked = TRUE)
			FROM payroll_runs
			WHERE tenant_id = $1::uuid
			  AND ($2 = '' OR payroll_month LIKE $2 || '-%')
			  AND ($3 = '' OR payroll_unit = $3)
			GROUP BY payroll_month ORDER BY payroll_month DESC
		`, id.TenantID, year, unit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var mo string
			var cnt, g, pf, esic, pt, tds, net, lkd int64
			if rows.Scan(&mo, &cnt, &g, &pf, &esic, &pt, &tds, &net, &lkd) == nil {
				months = append(months, map[string]any{
					"month": mo, "slips": cnt, "locked": lkd,
					"gross_inr": float64(g) / 100.0, "pf_inr": float64(pf) / 100.0,
					"esic_inr": float64(esic) / 100.0, "pt_inr": float64(pt) / 100.0,
					"tds_inr": float64(tds) / 100.0, "net_inr": float64(net) / 100.0,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, months)
}

func (h *handler) listRoster(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT r.id, r.employee_id, e.full_name, e.payroll_unit, COALESCE(e.sub_role, e.designation),
			       r.roster_date::text, r.shift_name, r.notes, r.planned_by
			FROM shift_roster r JOIN staff_employees e ON e.id = r.employee_id
			WHERE r.tenant_id = $1::uuid ORDER BY r.roster_date DESC, e.payroll_unit, e.full_name LIMIT 200
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rid, eid int64
			var name, unit, srole, dt, sh, notes, pb string
			if rows.Scan(&rid, &eid, &name, &unit, &srole, &dt, &sh, &notes, &pb) == nil {
				out = append(out, map[string]any{"id": rid, "employee_id": eid, "employee_name": name, "payroll_unit": unit, "sub_role": srole, "roster_date": dt, "shift_name": sh, "notes": notes, "planned_by": pb})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) saveRoster(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		EmployeeID int64  `json:"employee_id"`
		RosterDate string `json:"roster_date"`
		ShiftName  string `json:"shift_name"`
		Notes      string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.ShiftName == "" {
		in.ShiftName = "Morning"
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO shift_roster (tenant_id, employee_id, roster_date, shift_name, notes, planned_by)
			VALUES ($1::uuid, $2, $3::date, $4, $5, $6)
			ON CONFLICT (tenant_id, employee_id, roster_date) DO UPDATE SET
				shift_name = EXCLUDED.shift_name, notes = EXCLUDED.notes, planned_by = EXCLUDED.planned_by
		`, id.TenantID, in.EmployeeID, in.RosterDate, in.ShiftName, in.Notes, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "save roster", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) listHolidays(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, holiday_date::text, name, holiday_type FROM hospital_holidays WHERE tenant_id=$1::uuid ORDER BY holiday_date`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var hid int64
			var dt, name, ht string
			if rows.Scan(&hid, &dt, &name, &ht) == nil {
				out = append(out, map[string]any{"id": hid, "holiday_date": dt, "name": name, "holiday_type": ht})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createHoliday(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		HolidayDate string `json:"holiday_date"`
		Name        string `json:"name"`
		HolidayType string `json:"holiday_type"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	if in.HolidayType == "" {
		in.HolidayType = "Festival"
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO hospital_holidays (tenant_id, holiday_date, name, holiday_type)
			VALUES ($1::uuid, $2::date, $3, $4)
			ON CONFLICT (tenant_id, holiday_date) DO UPDATE SET name=EXCLUDED.name, holiday_type=EXCLUDED.holiday_type
		`, id.TenantID, in.HolidayDate, in.Name, in.HolidayType)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create holiday", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) deleteHoliday(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	hid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM hospital_holidays WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, hid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (h *handler) listRevisions(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT s.id, s.employee_id, e.full_name, e.payroll_unit, s.effective_date::text,
			       s.old_gross_paise, s.new_gross_paise, s.reason, s.changed_by
			FROM salary_revisions s JOIN staff_employees e ON e.id = s.employee_id
			WHERE s.tenant_id = $1::uuid ORDER BY s.created_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid, eid, oldG, newG int64
			var name, unit, eff, rs, cb string
			if rows.Scan(&sid, &eid, &name, &unit, &eff, &oldG, &newG, &rs, &cb) == nil {
				out = append(out, map[string]any{"id": sid, "employee_id": eid, "employee_name": name, "payroll_unit": unit, "effective_date": eff, "old_gross_inr": float64(oldG) / 100.0, "new_gross_inr": float64(newG) / 100.0, "reason": rs, "changed_by": cb})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createRevision(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		EmployeeID    int64   `json:"employee_id"`
		EffectiveDate string  `json:"effective_date"`
		NewBaseINR    float64 `json:"new_base_inr"`
		NewHRAINR     float64 `json:"new_hra_inr"`
		NewAllowINR   float64 `json:"new_allowance_inr"`
		Reason        string  `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	nb := int64(math.Round(in.NewBaseINR * 100))
	nh := int64(math.Round(in.NewHRAINR * 100))
	na := int64(math.Round(in.NewAllowINR * 100))
	newG := nb + nh + na
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var oldG int64
		if err := tx.QueryRow(r.Context(), `SELECT base_salary_paise+hra_paise+allowance_paise FROM staff_employees WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, in.EmployeeID).Scan(&oldG); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `
			INSERT INTO salary_revisions (tenant_id, employee_id, effective_date, old_gross_paise, new_gross_paise, new_base_paise, new_hra_paise, new_allowance_paise, reason, changed_by)
			VALUES ($1::uuid, $2, COALESCE(NULLIF($3,'')::date, CURRENT_DATE), $4, $5, $6, $7, $8, $9, $10)
		`, id.TenantID, in.EmployeeID, in.EffectiveDate, oldG, newG, nb, nh, na, in.Reason, id.Username)
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `UPDATE staff_employees SET base_salary_paise=$3, hra_paise=$4, allowance_paise=$5 WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, in.EmployeeID, nb, nh, na)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create revision", err)
		return
	}
	h.logAudit(r, "SalaryRevision", "staff_employees", strconv.FormatInt(in.EmployeeID, 10), fmt.Sprintf("Revised to INR %.2f (%s)", float64(newG)/100.0, in.Reason))
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) listWastage(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, waste_date::text, item_name, quantity::float8, unit, est_loss_paise, reason, recorded_by FROM canteen_wastage WHERE tenant_id=$1::uuid ORDER BY waste_date DESC, id DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var wid, loss int64
			var dt, item, unit, rs, rb string
			var qty float64
			if rows.Scan(&wid, &dt, &item, &qty, &unit, &loss, &rs, &rb) == nil {
				out = append(out, map[string]any{"id": wid, "waste_date": dt, "item_name": item, "quantity": qty, "unit": unit, "est_loss_inr": float64(loss) / 100.0, "reason": rs, "recorded_by": rb})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createWastage(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		WasteDate  string  `json:"waste_date"`
		ItemName   string  `json:"item_name"`
		Quantity   float64 `json:"quantity"`
		Unit       string  `json:"unit"`
		EstLossINR float64 `json:"est_loss_inr"`
		Reason     string  `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO canteen_wastage (tenant_id, waste_date, item_name, quantity, unit, est_loss_paise, reason, recorded_by) VALUES ($1::uuid, COALESCE(NULLIF($2,'')::date, CURRENT_DATE), $3, $4, COALESCE(NULLIF($5,''),'kg'), $6, COALESCE(NULLIF($7,''),'Leftover'), $8)`, id.TenantID, in.WasteDate, in.ItemName, in.Quantity, in.Unit, int64(math.Round(in.EstLossINR*100)), in.Reason, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create wastage", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) listShortBook(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, drug_name, generic_name, requested_qty, requested_by, priority, status, notes, created_at FROM pharmacy_short_book WHERE tenant_id=$1::uuid ORDER BY created_at DESC LIMIT 150`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid int64
			var qty int
			var dn, gn, rb, pri, st, notes string
			var ca time.Time
			if rows.Scan(&sid, &dn, &gn, &qty, &rb, &pri, &st, &notes, &ca) == nil {
				out = append(out, map[string]any{"id": sid, "drug_name": dn, "generic_name": gn, "requested_qty": qty, "requested_by": rb, "priority": pri, "status": st, "notes": notes, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createShortBook(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		DrugName     string `json:"drug_name"`
		GenericName  string `json:"generic_name"`
		RequestedQty int    `json:"requested_qty"`
		Priority     string `json:"priority"`
		Notes        string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Priority == "" {
		in.Priority = "Normal"
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO pharmacy_short_book (tenant_id, drug_name, generic_name, requested_qty, requested_by, priority, notes) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)`, id.TenantID, in.DrugName, in.GenericName, in.RequestedQty, id.Username, in.Priority, in.Notes)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create short book", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) updateShortBook(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	sid, err := platform.ParseID(r.PathValue("id"))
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
		_, err := tx.Exec(r.Context(), `UPDATE pharmacy_short_book SET status=$3 WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, sid, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listAuditLogs(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, actor_username, actor_role, action, entity_type, entity_id, details, created_at FROM audit_logs WHERE tenant_id=$1::uuid ORDER BY created_at DESC LIMIT 200`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var aid int64
			var au, ar, act, et, eid, det string
			var ca time.Time
			if rows.Scan(&aid, &au, &ar, &act, &et, &eid, &det, &ca) == nil {
				out = append(out, map[string]any{"id": aid, "actor_username": au, "actor_role": ar, "action": act, "entity_type": et, "entity_id": eid, "details": det, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

// ---- MULTI-SHEET STYLED EXCEL (.XLSX) EXPORTS & IMPORTS ----

func (h *handler) exportEmployeesXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	rows := make([][]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		qrows, err := tx.Query(r.Context(), `
			SELECT employee_code, biometric_id, full_name, payroll_unit, department, designation, sub_role, shift_name,
			       phone, bank_account_no, ifsc_code, base_salary_paise/100.0, hra_paise/100.0, allowance_paise/100.0,
			       pf_applicable, esic_applicable, pt_applicable, tds_applicable
			FROM staff_employees WHERE tenant_id=$1::uuid AND active=TRUE ORDER BY payroll_unit, employee_code
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer qrows.Close()
		for qrows.Next() {
			var code, bio, name, unit, dept, desig, srole, shift, ph, bank, ifsc string
			var base, hra, allow float64
			var pf, esic, pt, tds bool
			if qrows.Scan(&code, &bio, &name, &unit, &dept, &desig, &srole, &shift, &ph, &bank, &ifsc, &base, &hra, &allow, &pf, &esic, &pt, &tds) == nil {
				rows = append(rows, []any{code, bio, name, unit, dept, desig, srole, shift, ph, bank, ifsc, base, hra, allow, base + hra + allow, pf, esic, pt, tds})
			}
		}
		return nil
	})
	_ = platform.WriteExcel(w, "staff-directory.xlsx", []platform.ExcelSheet{{
		Name:    "Staff Directory",
		Headers: []string{"Code", "BiometricID", "FullName", "Unit", "Department", "Designation", "SubRole", "Shift", "Phone", "BankAccount", "IFSC", "BasicINR", "HRAINR", "AllowanceINR", "GrossINR", "PF", "ESIC", "PT", "TDS194J"},
		Rows:    rows,
	}})
}

func (h *handler) importEmployeesXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	recs, err := platform.ParseExcelUpload(r)
	if err != nil || len(recs) < 2 {
		platform.WriteError(w, http.StatusBadRequest, "upload valid .xlsx with header row (Code,BiometricID,FullName,Unit,Department,Designation,Shift,Phone,BasicINR)")
		return
	}
	imported := 0
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		for i, rec := range recs {
			if i == 0 || len(rec) < 3 {
				continue
			}
			get := func(idx int) string {
				if idx < len(rec) {
					return strings.TrimSpace(rec[idx])
				}
				return ""
			}
			code, bio, name := get(0), get(1), get(2)
			if name == "" {
				continue
			}
			if code == "" {
				code = fmt.Sprintf("IMP-%d", i)
			}
			unit := get(3)
			if unit == "" {
				unit = "Hospital"
			}
			dept := get(4)
			desig := get(5)
			shift := get(6)
			if shift == "" {
				shift = "Morning"
			}
			ph := get(7)
			base, _ := strconv.ParseFloat(get(8), 64)
			if _, err := tx.Exec(r.Context(), `
				INSERT INTO staff_employees (tenant_id, employee_code, biometric_id, full_name, payroll_unit, department, designation, sub_role, shift_name, phone, base_salary_paise)
				VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $7, $8, $9, $10)
				ON CONFLICT (tenant_id, employee_code) DO UPDATE SET
					full_name=EXCLUDED.full_name, biometric_id=EXCLUDED.biometric_id, base_salary_paise=EXCLUDED.base_salary_paise
			`, id.TenantID, code, bio, name, unit, dept, desig, shift, ph, int64(math.Round(base*100))); err == nil {
				imported++
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"imported": imported})
}

func (h *handler) exportPayrollXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	slipRows := make([][]any, 0)
	neftRows := make([][]any, 0)
	unitTotals := map[string][3]float64{}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		qrows, err := tx.Query(r.Context(), `
			SELECT COALESCE(e.employee_code,''), p.employee_name, p.payroll_unit, p.department, p.role_name,
			       p.days_present::float8, p.gross_paise/100.0, p.night_allowance_paise/100.0, p.overtime_paise/100.0,
			       p.doctor_share_paise/100.0, p.pf_paise/100.0, p.esic_paise/100.0, p.pt_paise/100.0,
			       p.tds_paise/100.0, p.advance_deduct_paise/100.0, p.net_paise/100.0, p.status,
			       COALESCE(e.bank_account_no,''), COALESCE(e.ifsc_code,'')
			FROM payroll_runs p LEFT JOIN staff_employees e ON e.id = p.employee_id
			WHERE p.tenant_id=$1::uuid AND p.payroll_month=$2 ORDER BY p.payroll_unit, p.employee_name
		`, id.TenantID, month)
		if err != nil {
			return err
		}
		defer qrows.Close()
		for qrows.Next() {
			var code, name, unit, dept, role, st, bank, ifsc string
			var days, g, night, ot, ds, pf, esic, pt, tds, adv, net float64
			if qrows.Scan(&code, &name, &unit, &dept, &role, &days, &g, &night, &ot, &ds, &pf, &esic, &pt, &tds, &adv, &net, &st, &bank, &ifsc) == nil {
				slipRows = append(slipRows, []any{code, name, unit, dept, role, days, g, night, ot, ds, pf, esic, pt, tds, adv, net, st})
				neftRows = append(neftRows, []any{code, name, bank, ifsc, net, "SALARY " + month})
				t := unitTotals[unit]
				t[0]++
				t[1] += g
				t[2] += net
				unitTotals[unit] = t
			}
		}
		return nil
	})
	sumRows := make([][]any, 0, len(unitTotals))
	for u, t := range unitTotals {
		sumRows = append(sumRows, []any{u, int(t[0]), math.Round(t[1]*100) / 100, math.Round(t[2]*100) / 100})
	}
	_ = platform.WriteExcel(w, "payroll-"+month+".xlsx", []platform.ExcelSheet{
		{Name: "Summary by Unit", Headers: []string{"Unit", "StaffCount", "TotalGrossINR", "TotalNetINR"}, Rows: sumRows},
		{Name: "Salary Slips", Headers: []string{"Code", "Name", "Unit", "Dept", "Role", "PaidDays", "GrossINR", "NightINR", "OTINR", "DoctorShareINR", "PFINR", "ESICINR", "PTINR", "TDS194JINR", "AdvanceINR", "NetINR", "Status"}, Rows: slipRows},
		{Name: "Bank NEFT", Headers: []string{"Code", "BeneficiaryName", "AccountNo", "IFSC", "AmountINR", "Remarks"}, Rows: neftRows},
	})
}

func (h *handler) exportAttendanceXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	rows := make([][]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		qrows, err := tx.Query(r.Context(), `
			SELECT e.employee_code, e.biometric_id, e.full_name, e.payroll_unit, a.attendance_date::text,
			       a.shift_name, a.status, a.check_in_time, a.check_out_time, a.is_late, a.is_night_shift,
			       a.is_double_shift, a.overtime_hours::float8, a.source
			FROM staff_attendance a JOIN staff_employees e ON e.id = a.employee_id
			WHERE a.tenant_id=$1::uuid AND to_char(a.attendance_date,'YYYY-MM')=$2
			ORDER BY a.attendance_date DESC, e.employee_code
		`, id.TenantID, month)
		if err != nil {
			return err
		}
		defer qrows.Close()
		for qrows.Next() {
			var code, bio, name, unit, dt, sh, st, cin, cout, src string
			var late, night, dbl bool
			var ot float64
			if qrows.Scan(&code, &bio, &name, &unit, &dt, &sh, &st, &cin, &cout, &late, &night, &dbl, &ot, &src) == nil {
				rows = append(rows, []any{code, bio, name, unit, dt, sh, st, cin, cout, late, night, dbl, ot, src})
			}
		}
		return nil
	})
	_ = platform.WriteExcel(w, "attendance-"+month+".xlsx", []platform.ExcelSheet{{
		Name:    "Attendance " + month,
		Headers: []string{"Code", "BiometricID", "Name", "Unit", "Date", "Shift", "Status", "CheckIn", "CheckOut", "Late", "NightShift", "DoubleShift", "OTHours", "Source"},
		Rows:    rows,
	}})
}

func (h *handler) importAttendanceXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	recs, err := platform.ParseExcelUpload(r)
	if err != nil || len(recs) < 2 {
		platform.WriteError(w, http.StatusBadRequest, "upload valid .xlsx (BiometricID,Date,CheckIn,CheckOut,Shift)")
		return
	}
	imported := 0
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		cfg := loadPayrollSettingsTx(r.Context(), tx, id.TenantID)
		for i, rec := range recs {
			if i == 0 || len(rec) < 2 {
				continue
			}
			bio := strings.TrimSpace(rec[0])
			dt := strings.TrimSpace(rec[1])
			cin, cout, shift := "", "", "Morning"
			if len(rec) > 2 {
				cin = strings.TrimSpace(rec[2])
			}
			if len(rec) > 3 {
				cout = strings.TrimSpace(rec[3])
			}
			if len(rec) > 4 && strings.TrimSpace(rec[4]) != "" {
				shift = strings.TrimSpace(rec[4])
			}
			var eid int64
			if err := tx.QueryRow(r.Context(), `SELECT id FROM staff_employees WHERE tenant_id=$1::uuid AND (biometric_id=$2 OR employee_code=$2) LIMIT 1`, id.TenantID, bio).Scan(&eid); err != nil {
				continue
			}
			hrs := computeWorkHours(cin, cout)
			st, ot, dbl := "Present", 0.0, false
			if hrs > 0 && hrs < 5 {
				st = "HalfDay"
			} else if hrs > cfg.StandardWorkHours {
				ot = math.Round((hrs-cfg.StandardWorkHours)*100) / 100
				dbl = hrs >= cfg.StandardWorkHours*1.9
			}
			lateMin := computeLateMinutes(shift, cin)
			if _, err := tx.Exec(r.Context(), `
				INSERT INTO staff_attendance (tenant_id, employee_id, attendance_date, shift_name, status, check_in_time, check_out_time, late_minutes, is_late, is_night_shift, is_double_shift, overtime_hours, source, marked_by)
				VALUES ($1::uuid, $2, $3::date, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'Biometric', $13)
				ON CONFLICT (tenant_id, employee_id, attendance_date) DO UPDATE SET status=EXCLUDED.status, check_in_time=EXCLUDED.check_in_time, check_out_time=EXCLUDED.check_out_time, overtime_hours=EXCLUDED.overtime_hours, source='Biometric'
				WHERE staff_attendance.locked = FALSE
			`, id.TenantID, eid, dt, shift, st, cin, cout, lateMin, lateMin > cfg.GraceMinutes, shift == "Night", dbl, ot, id.Username); err == nil {
				imported++
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"imported": imported})
}

func (h *handler) exportCanteenXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fromD, toD := platform.ParseDateRange(r)
	oRows := make([][]any, 0)
	mRows := make([][]any, 0)
	wRows := make([][]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if rows, err := tx.Query(r.Context(), `SELECT id, created_at::date::text, order_channel, bed_code, diet_type, total_paise/100.0, delivery_status FROM canteen_orders WHERE tenant_id=$1::uuid AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date) ORDER BY created_at DESC`, id.TenantID, fromD, toD); err == nil {
			defer rows.Close()
			for rows.Next() {
				var oid int64
				var dt, ch, bed, diet, st string
				var amt float64
				if rows.Scan(&oid, &dt, &ch, &bed, &diet, &amt, &st) == nil {
					oRows = append(oRows, []any{oid, dt, ch, bed, diet, amt, st})
				}
			}
		}
		if rows, err := tx.Query(r.Context(), `SELECT name, category, diet_tag, price_paise/100.0, available FROM canteen_menu_items WHERE tenant_id=$1::uuid ORDER BY category, name`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var name, cat, tag string
				var price float64
				var avail bool
				if rows.Scan(&name, &cat, &tag, &price, &avail) == nil {
					mRows = append(mRows, []any{name, cat, tag, price, avail})
				}
			}
		}
		if rows, err := tx.Query(r.Context(), `SELECT waste_date::text, item_name, quantity::float8, unit, est_loss_paise/100.0, reason FROM canteen_wastage WHERE tenant_id=$1::uuid ORDER BY waste_date DESC`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var dt, item, unit, rs string
				var qty, loss float64
				if rows.Scan(&dt, &item, &qty, &unit, &loss, &rs) == nil {
					wRows = append(wRows, []any{dt, item, qty, unit, loss, rs})
				}
			}
		}
		return nil
	})
	_ = platform.WriteExcel(w, "canteen-report.xlsx", []platform.ExcelSheet{
		{Name: "Orders", Headers: []string{"ID", "Date", "Channel", "Bed", "Diet", "AmountINR", "Status"}, Rows: oRows},
		{Name: "Menu", Headers: []string{"Dish", "Category", "DietTag", "PriceINR", "Available"}, Rows: mRows},
		{Name: "Wastage", Headers: []string{"Date", "Item", "Qty", "Unit", "EstLossINR", "Reason"}, Rows: wRows},
	})
}

func (h *handler) exportPharmacyXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fromD, toD := platform.ParseDateRange(r)
	oRows := make([][]any, 0)
	bRows := make([][]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if rows, err := tx.Query(r.Context(), `SELECT order_no, created_at::date::text, patient_name, doctor_name, total_paise/100.0, status FROM pharmacy_orders WHERE tenant_id=$1::uuid AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date) ORDER BY created_at DESC`, id.TenantID, fromD, toD); err == nil {
			defer rows.Close()
			for rows.Next() {
				var ono, dt, pn, dn, st string
				var amt float64
				if rows.Scan(&ono, &dt, &pn, &dn, &amt, &st) == nil {
					oRows = append(oRows, []any{ono, dt, pn, dn, amt, st})
				}
			}
		}
		if rows, err := tx.Query(r.Context(), `SELECT sku, drug_name, batch_number, expiry_date::text, quantity, mrp_paise/100.0, schedule_class FROM pharmacy_batches WHERE tenant_id=$1::uuid ORDER BY expiry_date`, id.TenantID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var sku, dn, bn, exp, sc string
				var qty int
				var mrp float64
				if rows.Scan(&sku, &dn, &bn, &exp, &qty, &mrp, &sc) == nil {
					bRows = append(bRows, []any{sku, dn, bn, exp, qty, mrp, sc})
				}
			}
		}
		return nil
	})
	_ = platform.WriteExcel(w, "pharmacy-report.xlsx", []platform.ExcelSheet{
		{Name: "Orders", Headers: []string{"OrderNo", "Date", "Patient", "Doctor", "AmountINR", "Status"}, Rows: oRows},
		{Name: "Stock Batches", Headers: []string{"SKU", "DrugName", "BatchNo", "ExpiryDate", "Qty", "MRPINR", "Schedule"}, Rows: bRows},
	})
}

func (h *handler) exportFinanceXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fromD, toD := platform.ParseDateRange(r)
	rows := make([][]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if qrows, err := tx.Query(r.Context(), `SELECT invoice_number, created_at::date::text, department, payer_type, tpa_name, claim_stage, total_paise/100.0, paid_paise/100.0, status FROM invoices WHERE tenant_id=$1::uuid AND ($2='' OR created_at::date >= $2::date) AND ($3='' OR created_at::date <= $3::date) ORDER BY created_at DESC`, id.TenantID, fromD, toD); err == nil {
			defer qrows.Close()
			for qrows.Next() {
				var no, dt, dept, py, tpa, cs, st string
				var tot, paid float64
				if qrows.Scan(&no, &dt, &dept, &py, &tpa, &cs, &tot, &paid, &st) == nil {
					rows = append(rows, []any{no, dt, dept, py, tpa, cs, tot, paid, st})
				}
			}
		}
		return nil
	})
	_ = platform.WriteExcel(w, "billing-report.xlsx", []platform.ExcelSheet{{
		Name:    "Invoices & Claims",
		Headers: []string{"InvoiceNo", "Date", "Department", "PayerType", "TPA", "ClaimStage", "TotalINR", "PaidINR", "Status"},
		Rows:    rows,
	}})
}

func (h *handler) exportPatientsXLSX(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	rows := make([][]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if qrows, err := tx.Query(r.Context(), `SELECT uhid, full_name, phone, age_years, gender, blood_group, abha_number FROM patients WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 2000`, id.TenantID); err == nil {
			defer qrows.Close()
			for qrows.Next() {
				var uhid, name, ph, gen, bg, abha string
				var age int
				if qrows.Scan(&uhid, &name, &ph, &age, &gen, &bg, &abha) == nil {
					rows = append(rows, []any{uhid, name, ph, age, gen, bg, abha})
				}
			}
		}
		return nil
	})
	_ = platform.WriteExcel(w, "patients.xlsx", []platform.ExcelSheet{{
		Name:    "Patients",
		Headers: []string{"UHID", "FullName", "Phone", "Age", "Gender", "BloodGroup", "ABHA"},
		Rows:    rows,
	}})
}
