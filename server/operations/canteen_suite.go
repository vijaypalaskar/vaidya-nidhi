package operations

import (
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerCanteenSuiteRoutes(mux *http.ServeMux) {
	// Collections summary (Daily / Monthly / Yearly)
	mux.HandleFunc("GET /api/ops/canteen/summary", h.canteenSummary)
	// Menu & Rates CRUD
	mux.HandleFunc("GET /api/ops/canteen/menu", h.listMenu)
	mux.HandleFunc("POST /api/ops/canteen/menu", h.createMenuItem)
	mux.HandleFunc("PATCH /api/ops/canteen/menu/{id}", h.updateMenuItem)
	mux.HandleFunc("DELETE /api/ops/canteen/menu/{id}", h.deleteMenuItem)
	// Kitchen Stock (Vegetables, Groceries, Dairy, Gas, Packaging)
	mux.HandleFunc("GET /api/ops/canteen/inventory", h.listCanteenInventory)
	mux.HandleFunc("POST /api/ops/canteen/inventory", h.createCanteenInventory)
	mux.HandleFunc("PATCH /api/ops/canteen/inventory/{id}", h.updateCanteenInventory)
	// Supplier Purchase Orders (Groceries, Veg, etc.)
	mux.HandleFunc("GET /api/ops/canteen/purchases", h.listCanteenPurchases)
	mux.HandleFunc("POST /api/ops/canteen/purchases", h.createCanteenPurchase)
	mux.HandleFunc("PATCH /api/ops/canteen/purchases/{id}", h.updateCanteenPurchase)
	// Canteen Staff & Shifts
	mux.HandleFunc("GET /api/ops/canteen/staff", h.listCanteenStaff)
	mux.HandleFunc("POST /api/ops/canteen/staff", h.createCanteenStaff)
	mux.HandleFunc("PATCH /api/ops/canteen/staff/{id}", h.updateCanteenStaff)
	mux.HandleFunc("DELETE /api/ops/canteen/staff/{id}", h.deleteCanteenStaff)
}

func (h *handler) canteenSummary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var todayPaise, monthPaise, yearPaise int64
	var todayCount, monthCount, yearCount int64
	var lowStockCount, staffPresent int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `
			SELECT
				COALESCE(SUM(CASE WHEN created_at::date = CURRENT_DATE THEN total_paise ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN date_trunc('month', created_at) = date_trunc('month', NOW()) THEN total_paise ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN date_trunc('year', created_at) = date_trunc('year', NOW()) THEN total_paise ELSE 0 END), 0),
				COUNT(*) FILTER (WHERE created_at::date = CURRENT_DATE),
				COUNT(*) FILTER (WHERE date_trunc('month', created_at) = date_trunc('month', NOW())),
				COUNT(*) FILTER (WHERE date_trunc('year', created_at) = date_trunc('year', NOW()))
			FROM canteen_orders WHERE tenant_id = $1::uuid AND delivery_status <> 'Cancelled'
		`, id.TenantID).Scan(&todayPaise, &monthPaise, &yearPaise, &todayCount, &monthCount, &yearCount)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM canteen_inventory WHERE tenant_id = $1::uuid AND quantity <= reorder_level`, id.TenantID).Scan(&lowStockCount)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM canteen_staff WHERE tenant_id = $1::uuid AND active = TRUE AND attendance_status = 'Present'`, id.TenantID).Scan(&staffPresent)
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"today_inr":       float64(todayPaise) / 100.0,
		"today_orders":    todayCount,
		"monthly_inr":     float64(monthPaise) / 100.0,
		"monthly_orders":  monthCount,
		"yearly_inr":      float64(yearPaise) / 100.0,
		"yearly_orders":   yearCount,
		"low_stock_items": lowStockCount,
		"staff_present":   staffPresent,
	})
}

func (h *handler) listMenu(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, name, category, diet_tag, price_paise, available FROM canteen_menu_items WHERE tenant_id = $1::uuid ORDER BY category, name`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var mid, price int64
			var name, cat, tag string
			var avail bool
			if rows.Scan(&mid, &name, &cat, &tag, &price, &avail) == nil {
				out = append(out, map[string]any{"id": mid, "name": name, "category": cat, "diet_tag": tag, "price_inr": float64(price) / 100.0, "available": avail})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createMenuItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Name      string  `json:"name"`
		Category  string  `json:"category"`
		DietTag   string  `json:"diet_tag"`
		PriceINR  float64 `json:"price_inr"`
		Available *bool   `json:"available"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Category == "" {
		in.Category = "Lunch"
	}
	if in.DietTag == "" {
		in.DietTag = "Normal"
	}
	avail := true
	if in.Available != nil {
		avail = *in.Available
	}
	var mid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO canteen_menu_items (tenant_id, name, category, diet_tag, price_paise, available)
			VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
		`, id.TenantID, in.Name, in.Category, in.DietTag, int64(math.Round(in.PriceINR*100)), avail).Scan(&mid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create menu item", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": mid})
}

func (h *handler) updateMenuItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	mid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid menu id")
		return
	}
	var in struct {
		PriceINR  *float64 `json:"price_inr"`
		Available *bool    `json:"available"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if in.PriceINR != nil {
			_, _ = tx.Exec(r.Context(), `UPDATE canteen_menu_items SET price_paise = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, mid, int64(math.Round(*in.PriceINR*100)))
		}
		if in.Available != nil {
			_, _ = tx.Exec(r.Context(), `UPDATE canteen_menu_items SET available = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, mid, *in.Available)
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": mid, "updated": true})
}

func (h *handler) deleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	mid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid menu id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM canteen_menu_items WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, mid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (h *handler) listCanteenInventory(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, item_name, category, quantity::float8, unit, reorder_level::float8, updated_at FROM canteen_inventory WHERE tenant_id = $1::uuid ORDER BY category, item_name`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var iid int64
			var name, cat, unit string
			var qty, rl float64
			var ua time.Time
			if rows.Scan(&iid, &name, &cat, &qty, &unit, &rl, &ua) == nil {
				out = append(out, map[string]any{"id": iid, "item_name": name, "category": cat, "quantity": qty, "unit": unit, "reorder_level": rl, "low_stock": qty <= rl, "updated_at": ua})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCanteenInventory(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		ItemName     string  `json:"item_name"`
		Category     string  `json:"category"`
		Quantity     float64 `json:"quantity"`
		Unit         string  `json:"unit"`
		ReorderLevel float64 `json:"reorder_level"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Category == "" {
		in.Category = "Groceries"
	}
	if in.Unit == "" {
		in.Unit = "kg"
	}
	var iid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO canteen_inventory (tenant_id, item_name, category, quantity, unit, reorder_level)
			VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
		`, id.TenantID, in.ItemName, in.Category, in.Quantity, in.Unit, in.ReorderLevel).Scan(&iid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create canteen inventory", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": iid})
}

func (h *handler) updateCanteenInventory(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	iid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid inventory id")
		return
	}
	var in struct {
		Quantity float64 `json:"quantity"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE canteen_inventory SET quantity = $3, updated_at = NOW() WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, iid, in.Quantity)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": iid, "updated": true})
}

func (h *handler) listCanteenPurchases(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, vendor_name, category, item_summary, total_paise, status, ordered_by, created_at FROM canteen_purchases WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid, tot int64
			var vn, cat, sum, st, ob string
			var ca time.Time
			if rows.Scan(&pid, &vn, &cat, &sum, &tot, &st, &ob, &ca) == nil {
				out = append(out, map[string]any{"id": pid, "vendor_name": vn, "category": cat, "item_summary": sum, "total_inr": float64(tot) / 100.0, "status": st, "ordered_by": ob, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCanteenPurchase(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		VendorName  string  `json:"vendor_name"`
		Category    string  `json:"category"`
		ItemSummary string  `json:"item_summary"`
		TotalINR    float64 `json:"total_inr"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Category == "" {
		in.Category = "Vegetables"
	}
	var pid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO canteen_purchases (tenant_id, vendor_name, category, item_summary, total_paise, ordered_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
		`, id.TenantID, in.VendorName, in.Category, in.ItemSummary, int64(math.Round(in.TotalINR*100)), id.Username).Scan(&pid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create canteen purchase", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": pid})
}

func (h *handler) updateCanteenPurchase(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid purchase id")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE canteen_purchases SET status = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, pid, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": pid, "status": in.Status})
}

func (h *handler) listCanteenStaff(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, full_name, role_title, shift_name, phone, attendance_status, active FROM canteen_staff WHERE tenant_id = $1::uuid ORDER BY full_name`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid int64
			var fn, rt, sh, ph, att string
			var act bool
			if rows.Scan(&sid, &fn, &rt, &sh, &ph, &att, &act) == nil {
				out = append(out, map[string]any{"id": sid, "full_name": fn, "role_title": rt, "shift_name": sh, "phone": ph, "attendance_status": att, "active": act})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCanteenStaff(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		FullName  string `json:"full_name"`
		RoleTitle string `json:"role_title"`
		ShiftName string `json:"shift_name"`
		Phone     string `json:"phone"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.RoleTitle == "" {
		in.RoleTitle = "Cook"
	}
	if in.ShiftName == "" {
		in.ShiftName = "Morning"
	}
	var sid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO canteen_staff (tenant_id, full_name, role_title, shift_name, phone)
			VALUES ($1::uuid, $2, $3, $4, $5) RETURNING id
		`, id.TenantID, in.FullName, in.RoleTitle, in.ShiftName, in.Phone).Scan(&sid); err != nil {
			return err
		}
		// Always-on auto-sync into unified staff_employees (Canteen unit)
		ecode := "CAN-S" + time.Now().Format("01021504")
		_, _ = tx.Exec(r.Context(), `
			INSERT INTO staff_employees (tenant_id, employee_code, full_name, payroll_unit, department, designation, shift_name, phone, canteen_staff_id, active)
			VALUES ($1::uuid, $2, $3, 'Canteen', 'Canteen', $4, $5, $6, $7, TRUE)
			ON CONFLICT (tenant_id, employee_code) DO NOTHING
		`, id.TenantID, ecode, in.FullName, in.RoleTitle, in.ShiftName, in.Phone, sid)
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create canteen staff", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": sid})
}

func (h *handler) updateCanteenStaff(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	sid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid staff id")
		return
	}
	var in struct {
		AttendanceStatus string `json:"attendance_status"`
		ShiftName        string `json:"shift_name"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE canteen_staff
			SET attendance_status = COALESCE(NULLIF($3,''), attendance_status),
			    shift_name = COALESCE(NULLIF($4,''), shift_name)
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, sid, in.AttendanceStatus, in.ShiftName)
		// Always-on sync to staff_employees & today's staff_attendance
		if in.ShiftName != "" {
			_, _ = tx.Exec(r.Context(), `UPDATE staff_employees SET shift_name = $3 WHERE tenant_id = $1::uuid AND canteen_staff_id = $2`, id.TenantID, sid, in.ShiftName)
		}
		if in.AttendanceStatus != "" {
			var eid int64
			var empShift string
			if err2 := tx.QueryRow(r.Context(), `SELECT id, shift_name FROM staff_employees WHERE tenant_id = $1::uuid AND canteen_staff_id = $2 LIMIT 1`, id.TenantID, sid).Scan(&eid, &empShift); err2 == nil {
				st := "Present"
				if in.AttendanceStatus == "Absent" {
					st = "Absent"
				} else if in.AttendanceStatus == "Off" {
					st = "WeekOff"
				}
				_, _ = tx.Exec(r.Context(), `
					INSERT INTO staff_attendance (tenant_id, employee_id, attendance_date, shift_name, status, source, marked_by, updated_at)
					VALUES ($1::uuid, $2, CURRENT_DATE, $3, $4, 'CanteenSync', $5, NOW())
					ON CONFLICT (tenant_id, employee_id, attendance_date) DO UPDATE SET
						status = EXCLUDED.status, shift_name = EXCLUDED.shift_name, source = 'CanteenSync', updated_at = NOW()
					WHERE staff_attendance.locked = FALSE
				`, id.TenantID, eid, empShift, st, id.Username)
			}
		}
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": sid, "updated": true})
}

func (h *handler) deleteCanteenStaff(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	sid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid staff id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, _ = tx.Exec(r.Context(), `UPDATE staff_employees SET active = FALSE WHERE tenant_id = $1::uuid AND canteen_staff_id = $2`, id.TenantID, sid)
		_, err := tx.Exec(r.Context(), `DELETE FROM canteen_staff WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, sid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}
