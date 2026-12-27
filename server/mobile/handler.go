// Package mobile implements role-scoped APIs for the 3 Flutter mobile apps:
// Consumer Platform App, Doctor Companion App, and Hospital Field Ops App.
package mobile

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts all /api/mobile/* endpoints.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	// 1. Consumer Platform App (Health Locker, QR Hospital Mode, ABHA PHR, Live Trackers)
	mux.HandleFunc("GET /api/mobile/consumer/locker", h.consumerLocker)
	mux.HandleFunc("GET /api/mobile/consumer/hospital/{slug}", h.consumerQRHospital)
	mux.HandleFunc("GET /api/mobile/consumer/care-items", h.listCareItems)
	mux.HandleFunc("POST /api/mobile/consumer/care-items", h.createCareItem)
	mux.HandleFunc("PATCH /api/mobile/consumer/care-items/{id}", h.updateCareItem)
	mux.HandleFunc("DELETE /api/mobile/consumer/care-items/{id}", h.deleteCareItem)
	// 2. Doctor Companion App
	mux.HandleFunc("GET /api/mobile/doctor/summary", h.doctorSummary)
	// 3. Hospital Field Ops App (Role-adaptive: Security, Housekeeping, Canteen, Phlebotomist)
	mux.HandleFunc("GET /api/mobile/field/tasks", h.fieldTasks)
	mux.HandleFunc("POST /api/mobile/field/events", h.createFieldEvent)
	mux.HandleFunc("POST /api/mobile/field/sos", h.triggerCodeVioletSOS)
}

func (h *handler) consumerLocker(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, hospital_name, record_type, title, summary, file_url, recorded_at
			FROM health_locker_items WHERE tenant_id = $1::uuid ORDER BY recorded_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lid int64
			var hname, rtype, title, sum, furl string
			var ra time.Time
			if rows.Scan(&lid, &hname, &rtype, &title, &sum, &furl, &ra) == nil {
				items = append(items, map[string]any{"id": lid, "hospital_name": hname, "record_type": rtype, "title": title, "summary": sum, "file_url": furl, "recorded_at": ra})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) consumerQRHospital(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var name, city, primary string
	var tid string
	err := h.Pool.QueryRow(r.Context(), `SELECT id::text, name, city, theme_primary FROM tenants WHERE LOWER(slug) = LOWER($1)`, slug).Scan(&tid, &name, &city, &primary)
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "hospital not found")
		return
	}
	var waiting int
	_ = h.Pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE AND status = 'Waiting'`, tid).Scan(&waiting)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"slug": slug, "name": name, "city": city, "theme_primary": primary, "live_waiting": waiting})
}

func (h *handler) doctorSummary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var queueCount, wardCount, surgeryCount, pendingApprovals int64
	var payoutPaise int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE AND status = 'Waiting'`, id.TenantID).Scan(&queueCount)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM ipd_admissions WHERE tenant_id = $1::uuid AND status = 'Admitted'`, id.TenantID).Scan(&wardCount)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM ot_schedules WHERE tenant_id = $1::uuid AND status IN ('Scheduled','PreOp')`, id.TenantID).Scan(&surgeryCount)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM diagnostic_orders WHERE tenant_id = $1::uuid AND status = 'PendingApproval'`, id.TenantID).Scan(&pendingApprovals)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(doctor_share_paise), 0) FROM invoices WHERE tenant_id = $1::uuid AND doctor_username = $2`, id.TenantID, id.Username).Scan(&payoutPaise)
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"doctor":            id.FullName,
		"opd_waiting":       queueCount,
		"ipd_rounds":        wardCount,
		"scheduled_ot":      surgeryCount,
		"pending_approvals": pendingApprovals,
		"payout_inr":        float64(payoutPaise) / 100.0,
	})
}

func (h *handler) fieldTasks(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, category, actor_username, actor_role, reference_code, location, notes, status, created_at
			FROM field_ops_events WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 80
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var eid int64
			var cat, au, ar, ref, loc, notes, st string
			var ca time.Time
			if rows.Scan(&eid, &cat, &au, &ar, &ref, &loc, &notes, &st, &ca) == nil {
				items = append(items, map[string]any{"id": eid, "category": cat, "actor": au, "role": ar, "reference_code": ref, "location": loc, "notes": notes, "status": st, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"role": id.Role, "events": items})
}

func (h *handler) createFieldEvent(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Category      string          `json:"category"`
		ReferenceCode string          `json:"reference_code"`
		Location      string          `json:"location"`
		Notes         string          `json:"notes"`
		Payload       json.RawMessage `json:"payload"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	var eid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO field_ops_events (tenant_id, category, actor_username, actor_role, reference_code, location, notes, payload)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, COALESCE($8,'{}'::jsonb)) RETURNING id
		`, id.TenantID, in.Category, id.Username, id.Role, in.ReferenceCode, in.Location, in.Notes, in.Payload).Scan(&eid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create field event", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": eid, "category": in.Category})
}

func (h *handler) triggerCodeVioletSOS(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Location string `json:"location"`
		Notes    string `json:"notes"`
	}
	_ = platform.DecodeJSON(w, r, 8<<10, &in)
	var eid int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO field_ops_events (tenant_id, category, actor_username, actor_role, location, notes, status)
			VALUES ($1::uuid, 'CodeVioletSOS', $2, $3, $4, $5, 'Active') RETURNING id
		`, id.TenantID, id.Username, id.Role, in.Location, in.Notes).Scan(&eid)
	})
	if h.Notifications != nil {
		_ = h.Notifications.SendToRole(r.Context(), id.TenantID, "HospitalAdmin", "CODE VIOLET SOS", "Emergency alert at "+in.Location)
		_ = h.Notifications.SendToRole(r.Context(), id.TenantID, "Security", "CODE VIOLET SOS", "Respond immediately to "+in.Location)
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": eid, "alert": "CodeVioletSOS", "status": "Active"})
}

func (h *handler) listCareItems(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	kindFilter := r.URL.Query().Get("kind")
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		q := `SELECT id, kind, member_name, title, schedule_info, status, meta, created_at
		      FROM consumer_care_items
		      WHERE tenant_id = $1::uuid AND owner_username = $2 AND ($3 = '' OR kind = $3)
		      ORDER BY created_at DESC LIMIT 100`
		rows, err := tx.Query(r.Context(), q, id.TenantID, id.Username, kindFilter)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int64
			var kind, mem, title, sched, st string
			var meta json.RawMessage
			var ca time.Time
			if rows.Scan(&cid, &kind, &mem, &title, &sched, &st, &meta, &ca) == nil {
				items = append(items, map[string]any{"id": cid, "kind": kind, "member_name": mem, "title": title, "schedule_info": sched, "status": st, "meta": meta, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createCareItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Kind         string          `json:"kind"` // Vaccine | PillReminder | ABHACard
		MemberName   string          `json:"member_name"`
		Title        string          `json:"title"`
		ScheduleInfo string          `json:"schedule_info"`
		Status       string          `json:"status"`
		Meta         json.RawMessage `json:"meta"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.Kind != "Vaccine" && in.Kind != "PillReminder" && in.Kind != "ABHACard" {
		platform.WriteError(w, http.StatusBadRequest, "kind must be Vaccine, PillReminder, or ABHACard")
		return
	}
	if in.MemberName == "" {
		in.MemberName = "Self"
	}
	if in.Status == "" {
		in.Status = "Active"
	}
	var cid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO consumer_care_items (tenant_id, owner_username, kind, member_name, title, schedule_info, status, meta)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, COALESCE($8,'{}'::jsonb)) RETURNING id
		`, id.TenantID, id.Username, in.Kind, in.MemberName, in.Title, in.ScheduleInfo, in.Status, in.Meta).Scan(&cid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create care item", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid, "kind": in.Kind, "title": in.Title, "status": in.Status})
}

func (h *handler) updateCareItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid care item id")
		return
	}
	var in struct {
		Status       string `json:"status"`
		ScheduleInfo string `json:"schedule_info"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE consumer_care_items
			SET status = COALESCE(NULLIF($4,''), status),
			    schedule_info = COALESCE(NULLIF($5,''), schedule_info),
			    updated_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2 AND owner_username = $3
		`, id.TenantID, cid, id.Username, in.Status, in.ScheduleInfo)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update care item", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": cid, "updated": true})
}

func (h *handler) deleteCareItem(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid care item id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM consumer_care_items WHERE tenant_id = $1::uuid AND id = $2 AND owner_username = $3`, id.TenantID, cid, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": cid})
}
