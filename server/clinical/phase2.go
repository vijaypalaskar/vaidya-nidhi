package clinical

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

// RegisterPhase2Routes mounts Admit/Discharge Checklists, Nursing Vitals/MAR, OT WHO checklist,
// Patient Timeline, and real-time Server-Sent Events (SSE) queue/bed stream.
func RegisterPhase2Routes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/clinical/patients/{id}/timeline", h.patientTimeline)
	mux.HandleFunc("PUT /api/clinical/admissions/{id}/checklists", h.updateChecklists)
	mux.HandleFunc("GET /api/clinical/admissions/{id}/nursing", h.listNursing)
	mux.HandleFunc("POST /api/clinical/admissions/{id}/vitals", h.recordNursingVitals)
	mux.HandleFunc("POST /api/clinical/admissions/{id}/mar", h.recordMAR)
	mux.HandleFunc("PATCH /api/clinical/ot/{id}/who-checklist", h.updateWHOChecklist)
	mux.HandleFunc("POST /api/clinical/diagnostics/analyzer-ingest", h.analyzerIngest)
	mux.HandleFunc("GET /api/events/stream", h.sseStream)
}

func (h *handler) patientTimeline(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid patient id")
		return
	}
	events := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		// OPD visits
		rows, err := tx.Query(r.Context(), `SELECT id, visit_date::text, doctor_username, chief_complaint, status, created_at FROM opd_visits WHERE tenant_id = $1::uuid AND patient_id = $2 ORDER BY created_at DESC LIMIT 25`, id.TenantID, pid)
		if err == nil {
			for rows.Next() {
				var vid int64
				var vd, doc, cc, st string
				var ca time.Time
				if rows.Scan(&vid, &vd, &doc, &cc, &st, &ca) == nil {
					events = append(events, map[string]any{"kind": "OPD", "id": vid, "date": vd, "title": "OPD with " + doc, "detail": cc, "status": st, "at": ca})
				}
			}
			rows.Close()
		}
		// IPD admissions
		rows2, err := tx.Query(r.Context(), `SELECT id, ipd_number, diagnosis, status, admitted_at FROM ipd_admissions WHERE tenant_id = $1::uuid AND patient_id = $2 ORDER BY admitted_at DESC LIMIT 15`, id.TenantID, pid)
		if err == nil {
			for rows2.Next() {
				var aid int64
				var ipd, diag, st string
				var at time.Time
				if rows2.Scan(&aid, &ipd, &diag, &st, &at) == nil {
					events = append(events, map[string]any{"kind": "IPD", "id": aid, "title": ipd + " — " + diag, "status": st, "at": at})
				}
			}
			rows2.Close()
		}
		// Diagnostics
		rows3, err := tx.Query(r.Context(), `SELECT id, order_kind, test_name, status, created_at FROM diagnostic_orders WHERE tenant_id = $1::uuid AND patient_id = $2 ORDER BY created_at DESC LIMIT 20`, id.TenantID, pid)
		if err == nil {
			for rows3.Next() {
				var did int64
				var k, tn, st string
				var at time.Time
				if rows3.Scan(&did, &k, &tn, &st, &at) == nil {
					events = append(events, map[string]any{"kind": k, "id": did, "title": tn, "status": st, "at": at})
				}
			}
			rows3.Close()
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, events)
}

func (h *handler) updateChecklists(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid admission id")
		return
	}
	var in struct {
		AdmitChecklist     json.RawMessage `json:"admit_checklist"`
		DischargeChecklist json.RawMessage `json:"discharge_checklist"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE ipd_admissions
			SET admit_checklist     = COALESCE($3, admit_checklist),
			    discharge_checklist = COALESCE($4, discharge_checklist)
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, aid, nullableJSON(in.AdmitChecklist), nullableJSON(in.DischargeChecklist))
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update checklists", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"admission_id": aid, "saved": true})
}

func (h *handler) listNursing(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid admission id")
		return
	}
	vitals := make([]map[string]any, 0)
	mar := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		r1, err := tx.Query(r.Context(), `SELECT id, temp_f, bp_systolic, bp_diastolic, pulse, spo2, fluid_in_ml, fluid_out_ml, notes, recorded_by, recorded_at FROM nursing_vitals WHERE tenant_id = $1::uuid AND admission_id = $2 ORDER BY recorded_at DESC LIMIT 40`, id.TenantID, aid)
		if err == nil {
			for r1.Next() {
				var vid int64
				var tf float64
				var sys, dia, pulse, spo2, fi, fo int
				var notes, rb string
				var ra time.Time
				if r1.Scan(&vid, &tf, &sys, &dia, &pulse, &spo2, &fi, &fo, &notes, &rb, &ra) == nil {
					vitals = append(vitals, map[string]any{"id": vid, "temp_f": tf, "bp": fmt.Sprintf("%d/%d", sys, dia), "pulse": pulse, "spo2": spo2, "fluid_in_ml": fi, "fluid_out_ml": fo, "notes": notes, "recorded_by": rb, "recorded_at": ra})
				}
			}
			r1.Close()
		}
		r2, err := tx.Query(r.Context(), `SELECT id, drug_name, dose, route, status, given_by, given_at FROM mar_entries WHERE tenant_id = $1::uuid AND admission_id = $2 ORDER BY given_at DESC LIMIT 50`, id.TenantID, aid)
		if err == nil {
			for r2.Next() {
				var mid int64
				var dn, dose, rt, st, gb string
				var ga time.Time
				if r2.Scan(&mid, &dn, &dose, &rt, &st, &gb, &ga) == nil {
					mar = append(mar, map[string]any{"id": mid, "drug_name": dn, "dose": dose, "route": rt, "status": st, "given_by": gb, "given_at": ga})
				}
			}
			r2.Close()
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"vitals": vitals, "mar": mar})
}

func (h *handler) recordNursingVitals(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid admission id")
		return
	}
	var in struct {
		TempF      float64 `json:"temp_f"`
		BPSystolic int     `json:"bp_systolic"`
		BPDiastolic int    `json:"bp_diastolic"`
		Pulse      int     `json:"pulse"`
		SpO2       int     `json:"spo2"`
		FluidInML  int     `json:"fluid_in_ml"`
		FluidOutML int     `json:"fluid_out_ml"`
		Notes      string  `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var vid int64
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO nursing_vitals (tenant_id, admission_id, temp_f, bp_systolic, bp_diastolic, pulse, spo2, fluid_in_ml, fluid_out_ml, notes, recorded_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id
		`, id.TenantID, aid, in.TempF, in.BPSystolic, in.BPDiastolic, in.Pulse, in.SpO2, in.FluidInML, in.FluidOutML, in.Notes, id.Username).Scan(&vid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "record nursing vitals", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": vid})
}

func (h *handler) recordMAR(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid admission id")
		return
	}
	var in struct {
		DrugName string `json:"drug_name"`
		Dose     string `json:"dose"`
		Route    string `json:"route"`
		Status   string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Route == "" {
		in.Route = "Oral"
	}
	if in.Status == "" {
		in.Status = "Given"
	}
	var mid int64
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO mar_entries (tenant_id, admission_id, drug_name, dose, route, status, given_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7) RETURNING id
		`, id.TenantID, aid, in.DrugName, in.Dose, in.Route, in.Status, id.Username).Scan(&mid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "record mar", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": mid})
}

func (h *handler) updateWHOChecklist(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	oid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid ot id")
		return
	}
	var in struct {
		WHOChecklist json.RawMessage `json:"who_checklist"`
		Status       string          `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE ot_schedules
			SET who_checklist = COALESCE($3, who_checklist),
			    status = COALESCE(NULLIF($4,''), status)
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, oid, nullableJSON(in.WHOChecklist), in.Status)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update who checklist", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": oid, "saved": true})
}

// sseStream fans out live Redis Pub/Sub queue:<tenant_id> events (plus 15s keepalive ticks) to TV Queue & Bed Map screens.
func (h *handler) sseStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		platform.WriteError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	id := auth.IdentityFromContext(r.Context())
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprintf(w, "event: connected\ndata: {\"tenant\":\"%s\",\"pubsub\":%t}\n\n", id.TenantSlug, h.Redis != nil)
	flusher.Flush()

	msgs := make(chan string, 16)
	if h.Redis != nil {
		channel := "queue:" + id.TenantID
		go func() {
			_ = h.Redis.Subscribe(r.Context(), channel, func(payload string) {
				select {
				case msgs <- payload:
				default:
				}
			})
		}()
	}

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case payload := <-msgs:
			fmt.Fprintf(w, "event: update\ndata: %s\n\n", payload)
			flusher.Flush()
		case t := <-ticker.C:
			fmt.Fprintf(w, "event: tick\ndata: {\"at\":\"%s\"}\n\n", t.UTC().Format(time.RFC3339))
			flusher.Flush()
		}
	}
}
