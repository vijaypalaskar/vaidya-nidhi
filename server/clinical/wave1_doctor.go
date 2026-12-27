package clinical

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

// RegisterWave1Routes mounts Doctor Desk Pro & Wave 2 Blood Bank/Emergency/CSSD endpoints.
func RegisterWave1Routes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	// Doctor Desk Pro
	mux.HandleFunc("GET /api/clinical/doctor-schedules", h.listDoctorSchedules)
	mux.HandleFunc("POST /api/clinical/doctor-schedules", h.createDoctorSchedule)
	mux.HandleFunc("DELETE /api/clinical/doctor-schedules/{id}", h.deleteDoctorSchedule)
	mux.HandleFunc("GET /api/clinical/rx-templates", h.listRxTemplates)
	mux.HandleFunc("POST /api/clinical/rx-templates", h.createRxTemplate)
	mux.HandleFunc("DELETE /api/clinical/rx-templates/{id}", h.deleteRxTemplate)
	mux.HandleFunc("GET /api/clinical/cross-consults", h.listCrossConsults)
	mux.HandleFunc("POST /api/clinical/cross-consults", h.createCrossConsult)
	mux.HandleFunc("PATCH /api/clinical/cross-consults/{id}", h.updateCrossConsult)
	mux.HandleFunc("GET /api/clinical/admissions/{id}/progress-notes", h.listProgressNotes)
	mux.HandleFunc("POST /api/clinical/admissions/{id}/progress-notes", h.createProgressNote)
	mux.HandleFunc("GET /api/clinical/icd10", h.searchICD10)
	mux.HandleFunc("POST /api/clinical/opd/{id}/push-orders", h.pushOPDOrders)
	// Wave 2 Clinical Safety: Blood Bank, Emergency/MLC, CSSD
	h.registerWave2Routes(mux)
}

var commonICD10 = []map[string]string{
	{"code": "I20.9", "label": "Angina pectoris (Cardiology)"},
	{"code": "I21.9", "label": "Acute myocardial infarction"},
	{"code": "I10", "label": "Essential hypertension"},
	{"code": "I50.9", "label": "Heart failure"},
	{"code": "E11.9", "label": "Type 2 diabetes mellitus"},
	{"code": "J06.9", "label": "Acute upper respiratory infection"},
	{"code": "J18.9", "label": "Pneumonia, unspecified"},
	{"code": "A09", "label": "Acute gastroenteritis"},
	{"code": "A90", "label": "Dengue fever"},
	{"code": "B54", "label": "Malaria, unspecified"},
	{"code": "O80", "label": "Normal single delivery (Maternity)"},
	{"code": "O82", "label": "Caesarean delivery"},
	{"code": "O14.9", "label": "Pre-eclampsia (Maternity)"},
	{"code": "N97.9", "label": "Female infertility (IVF/Gynec)"},
	{"code": "N80.9", "label": "Endometriosis"},
	{"code": "P59.9", "label": "Neonatal jaundice (NICU)"},
	{"code": "M17.9", "label": "Knee osteoarthritis (Ortho)"},
	{"code": "S72.0", "label": "Fracture of neck of femur"},
	{"code": "N18.9", "label": "Chronic kidney disease (Dialysis)"},
	{"code": "K80.2", "label": "Cholelithiasis / Gallstones"},
	{"code": "K35.8", "label": "Acute appendicitis"},
	{"code": "R50.9", "label": "Fever, unspecified"},
}

func (h *handler) searchICD10(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	out := make([]map[string]string, 0)
	for _, it := range commonICD10 {
		if q == "" || strings.Contains(strings.ToLower(it["code"]), q) || strings.Contains(strings.ToLower(it["label"]), q) {
			out = append(out, it)
		}
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) listDoctorSchedules(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, doctor_username, day_of_week, start_time, end_time, slot_minutes, opd_fee_paise, is_leave, leave_note
			FROM doctor_schedules WHERE tenant_id = $1::uuid ORDER BY doctor_username, id
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid, fee int64
			var slot int
			var doc, dow, st, et, ln string
			var leave bool
			if rows.Scan(&sid, &doc, &dow, &st, &et, &slot, &fee, &leave, &ln) == nil {
				out = append(out, map[string]any{"id": sid, "doctor_username": doc, "day_of_week": dow, "start_time": st, "end_time": et, "slot_minutes": slot, "opd_fee_inr": float64(fee) / 100.0, "is_leave": leave, "leave_note": ln})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createDoctorSchedule(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		DoctorUsername string  `json:"doctor_username"`
		DayOfWeek      string  `json:"day_of_week"`
		StartTime      string  `json:"start_time"`
		EndTime        string  `json:"end_time"`
		SlotMinutes    int     `json:"slot_minutes"`
		OPDFeeINR      float64 `json:"opd_fee_inr"`
		IsLeave        bool    `json:"is_leave"`
		LeaveNote      string  `json:"leave_note"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.DoctorUsername == "" {
		in.DoctorUsername = id.Username
	}
	if in.DayOfWeek == "" {
		in.DayOfWeek = "Mon"
	}
	if in.SlotMinutes <= 0 {
		in.SlotMinutes = 15
	}
	var sid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO doctor_schedules (tenant_id, doctor_username, day_of_week, start_time, end_time, slot_minutes, opd_fee_paise, is_leave, leave_note)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id
		`, id.TenantID, in.DoctorUsername, in.DayOfWeek, in.StartTime, in.EndTime, in.SlotMinutes, int64(math.Round(in.OPDFeeINR*100)), in.IsLeave, in.LeaveNote).Scan(&sid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create doctor schedule", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": sid})
}

func (h *handler) deleteDoctorSchedule(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	sid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM doctor_schedules WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, sid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (h *handler) listRxTemplates(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, name, diagnosis, icd10_code, medicines, lab_tests, created_by FROM rx_templates WHERE tenant_id = $1::uuid ORDER BY name`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var tid int64
			var name, diag, icd, cb string
			var meds, labs json.RawMessage
			if rows.Scan(&tid, &name, &diag, &icd, &meds, &labs, &cb) == nil {
				out = append(out, map[string]any{"id": tid, "name": name, "diagnosis": diag, "icd10_code": icd, "medicines": meds, "lab_tests": labs, "created_by": cb})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createRxTemplate(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Name      string          `json:"name"`
		Diagnosis string          `json:"diagnosis"`
		ICD10Code string          `json:"icd10_code"`
		Medicines json.RawMessage `json:"medicines"`
		LabTests  json.RawMessage `json:"lab_tests"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	var tid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO rx_templates (tenant_id, name, diagnosis, icd10_code, medicines, lab_tests, created_by)
			VALUES ($1::uuid, $2, $3, $4, COALESCE($5,'[]'::jsonb), COALESCE($6,'[]'::jsonb), $7) RETURNING id
		`, id.TenantID, in.Name, in.Diagnosis, in.ICD10Code, in.Medicines, in.LabTests, id.Username).Scan(&tid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create rx template", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": tid})
}

func (h *handler) deleteRxTemplate(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	tid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM rx_templates WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, tid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

func (h *handler) listCrossConsults(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT c.id, COALESCE(p.full_name,'-'), c.from_doctor, c.to_doctor, c.department, c.reason, c.response, c.status, c.created_at
			FROM cross_consult_requests c LEFT JOIN patients p ON p.id = c.patient_id
			WHERE c.tenant_id = $1::uuid ORDER BY c.created_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int64
			var pname, fd, td, dept, reason, resp, st string
			var ca time.Time
			if rows.Scan(&cid, &pname, &fd, &td, &dept, &reason, &resp, &st, &ca) == nil {
				out = append(out, map[string]any{"id": cid, "patient_name": pname, "from_doctor": fd, "to_doctor": td, "department": dept, "reason": reason, "response": resp, "status": st, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCrossConsult(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientID  int64  `json:"patient_id"`
		ToDoctor   string `json:"to_doctor"`
		Department string `json:"department"`
		Reason     string `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	var cid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO cross_consult_requests (tenant_id, patient_id, from_doctor, to_doctor, department, reason)
			VALUES ($1::uuid, NULLIF($2,0), $3, $4, $5, $6) RETURNING id
		`, id.TenantID, in.PatientID, id.Username, in.ToDoctor, in.Department, in.Reason).Scan(&cid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create cross consult", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid})
}

func (h *handler) updateCrossConsult(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Response string `json:"response"`
		Status   string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE cross_consult_requests SET response = COALESCE(NULLIF($3,''), response), status = COALESCE(NULLIF($4,''), status), updated_at = NOW() WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, cid, in.Response, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": cid, "updated": true})
}

func (h *handler) listProgressNotes(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid admission id")
		return
	}
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, author_username, note_text, plan_text, created_at FROM ipd_progress_notes WHERE tenant_id = $1::uuid AND admission_id = $2 ORDER BY created_at DESC LIMIT 100`, id.TenantID, aid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var nid int64
			var au, nt, pt string
			var ca time.Time
			if rows.Scan(&nid, &au, &nt, &pt, &ca) == nil {
				out = append(out, map[string]any{"id": nid, "author_username": au, "note_text": nt, "plan_text": pt, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createProgressNote(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid admission id")
		return
	}
	var in struct {
		NoteText string `json:"note_text"`
		PlanText string `json:"plan_text"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	var nid int64
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO ipd_progress_notes (tenant_id, admission_id, author_username, note_text, plan_text)
			VALUES ($1::uuid, $2, $3, $4, $5) RETURNING id
		`, id.TenantID, aid, id.Username, in.NoteText, in.PlanText).Scan(&nid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create progress note", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": nid})
}

// pushOPDOrders sends a doctor's signed e-Rx straight to Pharmacy Orders & lab tests straight to Lab Orders (zero retyping!).
func (h *handler) pushOPDOrders(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	vid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var in struct {
		ICD10Code string          `json:"icd10_code"`
		Medicines json.RawMessage `json:"medicines"`
		LabTests  []string        `json:"lab_tests"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	var pharmacyOrderID int64
	labsCreated := 0
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var pid int64
		var pname, pphone string
		if err := tx.QueryRow(r.Context(), `
			SELECT p.id, p.full_name, p.phone FROM opd_visits v JOIN patients p ON p.id = v.patient_id
			WHERE v.tenant_id = $1::uuid AND v.id = $2
		`, id.TenantID, vid).Scan(&pid, &pname, &pphone); err != nil {
			return err
		}
		if len(in.Medicines) > 2 {
			ono := fmt.Sprintf("ERX-%s", time.Now().Format("060102150405"))
			_ = tx.QueryRow(r.Context(), `
				INSERT INTO pharmacy_orders (tenant_id, order_no, patient_name, patient_phone, doctor_name, items, status, notes, created_by)
				VALUES ($1::uuid, $2, $3, $4, $5, $6, 'Pending', 'Sent from Doctor Desk', $7) RETURNING id
			`, id.TenantID, ono, pname, pphone, id.FullName, in.Medicines, id.Username).Scan(&pharmacyOrderID)
		}
		for i, test := range in.LabTests {
			t := strings.TrimSpace(test)
			if t == "" {
				continue
			}
			bc := fmt.Sprintf("SMP-%s-%d", time.Now().Format("0601021504"), i+1)
			if _, err := tx.Exec(r.Context(), `
				INSERT INTO diagnostic_orders (tenant_id, patient_id, ordered_by, order_kind, test_name, sample_barcode)
				VALUES ($1::uuid, $2, $3, 'LIS', $4, $5)
			`, id.TenantID, pid, id.Username, t, bc); err == nil {
				labsCreated++
			}
		}
		_, _ = tx.Exec(r.Context(), `
			UPDATE opd_visits SET icd10_code = COALESCE(NULLIF($3,''), icd10_code), sent_to_pharmacy = TRUE
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, vid, in.ICD10Code)
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "push opd orders", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"pharmacy_order_id": pharmacyOrderID, "labs_created": labsCreated})
}
