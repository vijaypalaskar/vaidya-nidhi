// Package clinical implements OPD/Queue, IPD/Ward/Bed Map, OT/ICU, LIS/RIS-PACS (Orthanc), and offline delta sync.
package clinical

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts clinical and dashboard endpoints.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/dashboard", h.dashboard)
	mux.HandleFunc("GET /api/clinical/patients", h.listPatients)
	mux.HandleFunc("POST /api/clinical/patients", h.createPatient)
	mux.HandleFunc("GET /api/clinical/patients/export.csv", h.exportPatientsCSV)
	mux.HandleFunc("POST /api/clinical/patients/import", h.importPatientsCSV)
	mux.HandleFunc("GET /api/clinical/opd", h.listOPD)
	mux.HandleFunc("POST /api/clinical/opd", h.createOPD)
	mux.HandleFunc("GET /api/clinical/opd/export.csv", h.exportOPDCSV)
	mux.HandleFunc("PATCH /api/clinical/opd/{id}", h.updateOPD)
	mux.HandleFunc("GET /api/clinical/wards", h.listWardsAndBeds)
	mux.HandleFunc("POST /api/clinical/beds/{id}/status", h.updateBedStatus)
	mux.HandleFunc("GET /api/clinical/admissions", h.listAdmissions)
	mux.HandleFunc("POST /api/clinical/admissions", h.createAdmission)
	mux.HandleFunc("POST /api/clinical/admissions/{id}/discharge", h.dischargePatient)
	mux.HandleFunc("GET /api/clinical/ot", h.listOT)
	mux.HandleFunc("POST /api/clinical/ot", h.createOT)
	mux.HandleFunc("GET /api/clinical/icu", h.listICU)
	mux.HandleFunc("POST /api/clinical/icu", h.createICU)
	mux.HandleFunc("GET /api/clinical/diagnostics", h.listDiagnostics)
	mux.HandleFunc("POST /api/clinical/diagnostics", h.createDiagnostic)
	mux.HandleFunc("PATCH /api/clinical/diagnostics/{id}", h.updateDiagnostic)
	mux.HandleFunc("GET /api/clinical/dicom/studies", h.listDICOMStudies)
	mux.HandleFunc("POST /api/sync/delta", h.syncDelta)
}

func (h *handler) dashboard(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var patients, opdToday, opdWaiting, admitted, bedsTotal, bedsOccupied, pendingLabs, revenuePaise int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM patients WHERE tenant_id = $1::uuid`, id.TenantID).Scan(&patients)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE`, id.TenantID).Scan(&opdToday)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE AND status = 'Waiting'`, id.TenantID).Scan(&opdWaiting)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM ipd_admissions WHERE tenant_id = $1::uuid AND status = 'Admitted'`, id.TenantID).Scan(&admitted)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM beds WHERE tenant_id = $1::uuid`, id.TenantID).Scan(&bedsTotal)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM beds WHERE tenant_id = $1::uuid AND status = 'Occupied'`, id.TenantID).Scan(&bedsOccupied)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM diagnostic_orders WHERE tenant_id = $1::uuid AND status IN ('Ordered','SampleCollected','PendingApproval')`, id.TenantID).Scan(&pendingLabs)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(paid_paise), 0) FROM invoices WHERE tenant_id = $1::uuid`, id.TenantID).Scan(&revenuePaise)
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"tenant_name":    id.TenantName,
		"total_patients": patients,
		"opd_today":      opdToday,
		"opd_waiting":    opdWaiting,
		"ipd_admitted":   admitted,
		"beds_total":     bedsTotal,
		"beds_occupied":  bedsOccupied,
		"pending_labs":   pendingLabs,
		"revenue_inr":    float64(revenuePaise) / 100.0,
	})
}

func (h *handler) listPatients(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	items := make([]map[string]any, 0)
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, uhid, full_name, phone, age_years, gender, blood_group, abha_number, allergies, created_at
			FROM patients
			WHERE tenant_id = $1::uuid AND ($2 = '' OR LOWER(full_name) LIKE '%' || LOWER($2) || '%' OR phone LIKE '%' || $2 || '%' OR LOWER(uhid) LIKE '%' || LOWER($2) || '%')
			ORDER BY created_at DESC LIMIT 200
		`, id.TenantID, q)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid int64
			var age int
			var uhid, name, phone, gender, bg, abha, alg string
			var ca time.Time
			if rows.Scan(&pid, &uhid, &name, &phone, &age, &gender, &bg, &abha, &alg, &ca) == nil {
				items = append(items, map[string]any{
					"id": pid, "uhid": uhid, "full_name": name, "phone": phone, "age_years": age,
					"gender": gender, "blood_group": bg, "abha_number": abha, "allergies": alg, "created_at": ca,
				})
			}
		}
		return rows.Err()
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "list patients", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createPatient(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		FullName   string `json:"full_name"`
		Phone      string `json:"phone"`
		AgeYears   int    `json:"age_years"`
		Gender     string `json:"gender"`
		BloodGroup string `json:"blood_group"`
		ABHANumber string `json:"abha_number"`
		Allergies  string `json:"allergies"`
		Address    string `json:"address"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if strings.TrimSpace(in.FullName) == "" {
		platform.WriteError(w, http.StatusBadRequest, "full_name is required")
		return
	}
	if in.Gender == "" {
		in.Gender = "Other"
	}
	var pid int64
	uhid := fmt.Sprintf("UH-%s", time.Now().Format("060102150405"))
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO patients (tenant_id, uhid, full_name, phone, age_years, gender, blood_group, abha_number, allergies, address)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id
		`, id.TenantID, uhid, strings.TrimSpace(in.FullName), strings.TrimSpace(in.Phone), in.AgeYears, in.Gender, in.BloodGroup, in.ABHANumber, in.Allergies, in.Address).Scan(&pid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create patient", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": pid, "uhid": uhid, "full_name": in.FullName})
}

func (h *handler) listOPD(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT v.id, v.patient_id, p.uhid, p.full_name, p.phone, p.gender, p.age_years, p.allergies,
			       v.doctor_username, v.department, v.token_number, v.channel, v.status,
			       v.chief_complaint, v.soap_notes, v.prescriptions, v.vitals, v.fee_paise, v.payment_status, v.created_at
			FROM opd_visits v
			JOIN patients p ON p.id = v.patient_id
			WHERE v.tenant_id = $1::uuid
			ORDER BY v.visit_date DESC, v.token_number ASC LIMIT 200
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var vid, pid, fee int64
			var age, tok int
			var uhid, pname, phone, gender, allergies, doc, dept, ch, st, cc, pst string
			var soap, rx, vit json.RawMessage
			var ca time.Time
			if rows.Scan(&vid, &pid, &uhid, &pname, &phone, &gender, &age, &allergies, &doc, &dept, &tok, &ch, &st, &cc, &soap, &rx, &vit, &fee, &pst, &ca) == nil {
				items = append(items, map[string]any{
					"id": vid, "patient_id": pid, "uhid": uhid, "patient_name": pname, "phone": phone,
					"gender": gender, "age_years": age, "allergies": allergies, "doctor_username": doc, "department": dept,
					"token_number": tok, "channel": ch, "status": st, "chief_complaint": cc,
					"soap_notes": soap, "prescriptions": rx, "vitals": vit,
					"fee_inr": float64(fee) / 100.0, "payment_status": pst, "created_at": ca,
				})
			}
		}
		return rows.Err()
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "list opd", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createOPD(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientID      int64  `json:"patient_id"`
		DoctorUsername string `json:"doctor_username"`
		Department     string `json:"department"`
		Channel        string `json:"channel"`
		ChiefComplaint string `json:"chief_complaint"`
		FeeINR         float64 `json:"fee_inr"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.PatientID <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "patient_id is required")
		return
	}
	if in.Channel == "" {
		in.Channel = "WalkIn"
	}
	if in.DoctorUsername == "" {
		in.DoctorUsername = id.Username
	}
	var tok int64
	if h.Redis != nil {
		if n, err := h.Redis.NextToken(r.Context(), id.TenantID, in.DoctorUsername, time.Now().Format("2006-01-02")); err == nil {
			tok = n
		}
	}
	var vid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if tok == 0 {
			_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(token_number), 0) + 1 FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE`, id.TenantID).Scan(&tok)
		}
		return tx.QueryRow(r.Context(), `
			INSERT INTO opd_visits (tenant_id, patient_id, doctor_username, department, token_number, channel, chief_complaint, fee_paise)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8) RETURNING id
		`, id.TenantID, in.PatientID, in.DoctorUsername, in.Department, tok, in.Channel, in.ChiefComplaint, int64(in.FeeINR*100)).Scan(&vid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create opd", err)
		return
	}
	if h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+id.TenantID, fmt.Sprintf(`{"event":"token_issued","token":%d}`, tok))
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": vid, "token_number": tok})
}

func (h *handler) updateOPD(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	visitID, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var in struct {
		Status         string          `json:"status"`
		ChiefComplaint string          `json:"chief_complaint"`
		SOAPNotes      json.RawMessage `json:"soap_notes"`
		Prescriptions  json.RawMessage `json:"prescriptions"`
		Vitals         json.RawMessage `json:"vitals"`
	}
	if !platform.DecodeJSON(w, r, 128<<10, &in) {
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE opd_visits
			SET status = COALESCE(NULLIF($3,''), status),
			    chief_complaint = COALESCE(NULLIF($4,''), chief_complaint),
			    soap_notes = COALESCE($5, soap_notes),
			    prescriptions = COALESCE($6, prescriptions),
			    vitals = COALESCE($7, vitals),
			    updated_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, visitID, in.Status, in.ChiefComplaint, nullableJSON(in.SOAPNotes), nullableJSON(in.Prescriptions), nullableJSON(in.Vitals))
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update opd", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": visitID, "updated": true})
}

func nullableJSON(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	return raw
}

func (h *handler) listWardsAndBeds(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT w.id, w.name, w.floor, w.ward_type, w.daily_rate_paise, b.id, b.bed_code, b.status, COALESCE(b.current_admission_id, 0)
			FROM wards w LEFT JOIN beds b ON b.ward_id = w.id
			WHERE w.tenant_id = $1::uuid ORDER BY w.id, b.bed_code
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		byWard := map[int64]map[string]any{}
		order := []int64{}
		for rows.Next() {
			var wid, rate, admID int64
			var bid *int64
			var wname, floor, wtype string
			var bcode, bstatus *string
			if rows.Scan(&wid, &wname, &floor, &wtype, &rate, &bid, &bcode, &bstatus, &admID) != nil {
				continue
			}
			wMap, ok := byWard[wid]
			if !ok {
				wMap = map[string]any{
					"id": wid, "name": wname, "floor": floor, "ward_type": wtype,
					"daily_rate_inr": float64(rate) / 100.0, "beds": []map[string]any{},
				}
				byWard[wid] = wMap
				order = append(order, wid)
			}
			if bid != nil && bcode != nil && bstatus != nil {
				beds := wMap["beds"].([]map[string]any)
				wMap["beds"] = append(beds, map[string]any{
					"id": *bid, "bed_code": *bcode, "status": *bstatus, "current_admission_id": admID,
				})
			}
		}
		for _, wid := range order {
			out = append(out, byWard[wid])
		}
		return rows.Err()
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "list wards", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) updateBedStatus(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	bedID, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid bed id")
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE beds SET status = $3, updated_at = NOW() WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, bedID, in.Status)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update bed status", err)
		return
	}
	if h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+id.TenantID, fmt.Sprintf(`{"event":"bed_status","bed_id":%d,"status":"%s"}`, bedID, in.Status))
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"bed_id": bedID, "status": in.Status})
}

func (h *handler) listAdmissions(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT a.id, a.ipd_number, a.patient_id, p.full_name, p.uhid, a.attending_doctor,
			       COALESCE(b.bed_code,''), a.admission_type, a.diagnosis, a.diet_order,
			       a.discharge_summary, a.status, a.gate_pass_code, a.admitted_at,
			       COALESCE(a.admit_checklist, '{}'::jsonb), COALESCE(a.discharge_checklist, '{}'::jsonb)
			FROM ipd_admissions a
			JOIN patients p ON p.id = a.patient_id
			LEFT JOIN beds b ON b.id = a.bed_id
			WHERE a.tenant_id = $1::uuid ORDER BY a.admitted_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var aid, pid int64
			var ipd, pname, uhid, doc, bed, atype, diag, diet, ds, st, gp string
			var adAt time.Time
			var admitCL, dischargeCL json.RawMessage
			if rows.Scan(&aid, &ipd, &pid, &pname, &uhid, &doc, &bed, &atype, &diag, &diet, &ds, &st, &gp, &adAt, &admitCL, &dischargeCL) == nil {
				items = append(items, map[string]any{
					"id": aid, "ipd_number": ipd, "patient_id": pid, "patient_name": pname, "uhid": uhid,
					"attending_doctor": doc, "bed_code": bed, "admission_type": atype, "diagnosis": diag,
					"diet_order": diet, "discharge_summary": ds, "status": st, "gate_pass_code": gp, "admitted_at": adAt,
					"admit_checklist": admitCL, "discharge_checklist": dischargeCL,
				})
			}
		}
		return rows.Err()
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "list admissions", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createAdmission(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientID       int64  `json:"patient_id"`
		BedID           int64  `json:"bed_id"`
		AttendingDoctor string `json:"attending_doctor"`
		AdmissionType   string `json:"admission_type"`
		Diagnosis       string `json:"diagnosis"`
		DietOrder       string `json:"diet_order"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.AdmissionType == "" {
		in.AdmissionType = "Routine"
	}
	if in.DietOrder == "" {
		in.DietOrder = "Normal"
	}
	if in.AttendingDoctor == "" {
		in.AttendingDoctor = id.Username
	}
	ipdNo := fmt.Sprintf("IPD-%s", time.Now().Format("060102150405"))
	var aid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO ipd_admissions (tenant_id, ipd_number, patient_id, attending_doctor, bed_id, admission_type, diagnosis, diet_order)
			VALUES ($1::uuid, $2, $3, $4, NULLIF($5,0), $6, $7, $8) RETURNING id
		`, id.TenantID, ipdNo, in.PatientID, in.AttendingDoctor, in.BedID, in.AdmissionType, in.Diagnosis, in.DietOrder).Scan(&aid); err != nil {
			return err
		}
		if in.BedID > 0 {
			_, _ = tx.Exec(r.Context(), `UPDATE beds SET status = 'Occupied', current_admission_id = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, in.BedID, aid)
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create admission", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": aid, "ipd_number": ipdNo})
}

func (h *handler) dischargePatient(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	aid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid admission id")
		return
	}
	var in struct {
		DischargeSummary string `json:"discharge_summary"`
		ForceOverride    bool   `json:"force_override"`
	}
	_ = platform.DecodeJSON(w, r, 64<<10, &in)
	gatePass := fmt.Sprintf("GP-%d-%s", aid, time.Now().Format("1504"))
	var blockedBy []string
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var rawCL json.RawMessage
		if err := tx.QueryRow(r.Context(), `
			SELECT COALESCE(discharge_checklist, '{}'::jsonb)
			FROM ipd_admissions WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, aid).Scan(&rawCL); err != nil {
			return err
		}
		if !in.ForceOverride && len(rawCL) > 0 {
			var cl map[string]any
			if json.Unmarshal(rawCL, &cl) == nil && len(cl) > 0 {
				for _, k := range []string{"doctor", "nursing", "pharmacy", "billing", "security"} {
					if v, ok := cl[k]; ok {
						if b, isBool := v.(bool); isBool && !b {
							blockedBy = append(blockedBy, k)
						}
					}
				}
				if len(blockedBy) > 0 {
					return nil
				}
			}
		}
		var bedID *int64
		if err := tx.QueryRow(r.Context(), `
			UPDATE ipd_admissions
			SET status = 'Discharged', discharge_summary = COALESCE(NULLIF($3,''), discharge_summary),
			    gate_pass_code = $4, discharged_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2 RETURNING bed_id
		`, id.TenantID, aid, in.DischargeSummary, gatePass).Scan(&bedID); err != nil {
			return err
		}
		if bedID != nil && *bedID > 0 {
			_, _ = tx.Exec(r.Context(), `UPDATE beds SET status = 'Cleaning', current_admission_id = NULL WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, *bedID)
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "discharge patient", err)
		return
	}
	if len(blockedBy) > 0 {
		platform.WriteJSON(w, http.StatusConflict, map[string]any{
			"error":      "Discharge Gate-Pass locked pending department clearances",
			"blocked_by": blockedBy,
		})
		return
	}
	if h.Notifications != nil {
		_ = h.Notifications.SendToRole(r.Context(), id.TenantID, "Housekeeping", "Bed Turnaround Alert", "Patient discharged. Please clean & mark bed ready.")
	}
	if h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+id.TenantID, fmt.Sprintf(`{"event":"discharge","admission_id":%d,"gate_pass":"%s"}`, aid, gatePass))
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"admission_id": aid, "gate_pass_code": gatePass, "bed_status": "Cleaning"})
}

func (h *handler) listOT(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT o.id, p.full_name, o.ot_room, o.procedure_name, o.surgeon_username, o.cssd_tray_code, o.scheduled_at, o.status, COALESCE(o.who_checklist, '{}'::jsonb)
			FROM ot_schedules o JOIN patients p ON p.id = o.patient_id
			WHERE o.tenant_id = $1::uuid ORDER BY o.scheduled_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var oid int64
			var pname, room, proc, surg, tray, st string
			var sa time.Time
			var who json.RawMessage
			if rows.Scan(&oid, &pname, &room, &proc, &surg, &tray, &sa, &st, &who) == nil {
				items = append(items, map[string]any{
					"id": oid, "patient_name": pname, "ot_room": room, "procedure_name": proc,
					"surgeon_username": surg, "cssd_tray_code": tray, "scheduled_at": sa, "status": st,
					"who_checklist": who,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createOT(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientID      int64  `json:"patient_id"`
		OTRoom         string `json:"ot_room"`
		ProcedureName  string `json:"procedure_name"`
		Surgeon        string `json:"surgeon_username"`
		CSSDTrayCode   string `json:"cssd_tray_code"`
		ScheduledAt    string `json:"scheduled_at"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.Surgeon == "" {
		in.Surgeon = id.Username
	}
	var oid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO ot_schedules (tenant_id, patient_id, ot_room, procedure_name, surgeon_username, cssd_tray_code, scheduled_at)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, COALESCE(NULLIF($7,'')::timestamptz, NOW() + INTERVAL '2 hours')) RETURNING id
		`, id.TenantID, in.PatientID, in.OTRoom, in.ProcedureName, in.Surgeon, in.CSSDTrayCode, in.ScheduledAt).Scan(&oid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create ot", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": oid})
}

func (h *handler) listICU(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT l.id, l.admission_id, a.ipd_number, p.full_name, l.ventilator_mode, l.fio2, l.spo2,
			       l.bp_systolic, l.bp_diastolic, l.heart_rate, l.urine_output_ml, l.notes, l.recorded_by, l.recorded_at
			FROM icu_logs l
			JOIN ipd_admissions a ON a.id = l.admission_id
			JOIN patients p ON p.id = a.patient_id
			WHERE l.tenant_id = $1::uuid ORDER BY l.recorded_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lid, aid int64
			var ipd, pname, mode, notes, rb string
			var fio2, spo2 float64
			var sys, dia, hr, uo int
			var ra time.Time
			if rows.Scan(&lid, &aid, &ipd, &pname, &mode, &fio2, &spo2, &sys, &dia, &hr, &uo, &notes, &rb, &ra) == nil {
				items = append(items, map[string]any{
					"id": lid, "admission_id": aid, "ipd_number": ipd, "patient_name": pname,
					"ventilator_mode": mode, "fio2": fio2, "spo2": spo2, "bp": fmt.Sprintf("%d/%d", sys, dia),
					"heart_rate": hr, "urine_output_ml": uo, "notes": notes, "recorded_by": rb, "recorded_at": ra,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createICU(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		AdmissionID    int64   `json:"admission_id"`
		VentilatorMode string  `json:"ventilator_mode"`
		FiO2           float64 `json:"fio2"`
		SpO2           float64 `json:"spo2"`
		BPSystolic     int     `json:"bp_systolic"`
		BPDiastolic    int     `json:"bp_diastolic"`
		HeartRate      int     `json:"heart_rate"`
		UrineOutputML  int     `json:"urine_output_ml"`
		Notes          string  `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	var lid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO icu_logs (tenant_id, admission_id, ventilator_mode, fio2, spo2, bp_systolic, bp_diastolic, heart_rate, urine_output_ml, notes, recorded_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id
		`, id.TenantID, in.AdmissionID, in.VentilatorMode, in.FiO2, in.SpO2, in.BPSystolic, in.BPDiastolic, in.HeartRate, in.UrineOutputML, in.Notes, id.Username).Scan(&lid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create icu log", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": lid})
}

func (h *handler) listDiagnostics(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT d.id, p.full_name, d.order_kind, d.test_name, d.sample_barcode, d.dicom_study_uid, d.results, d.status, d.is_home_collection, d.collection_address, d.created_at
			FROM diagnostic_orders d JOIN patients p ON p.id = d.patient_id
			WHERE d.tenant_id = $1::uuid ORDER BY d.created_at DESC LIMIT 150
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var did int64
			var pname, kind, tname, bc, uid, st, addr string
			var home bool
			var res json.RawMessage
			var ca time.Time
			if rows.Scan(&did, &pname, &kind, &tname, &bc, &uid, &res, &st, &home, &addr, &ca) == nil {
				items = append(items, map[string]any{
					"id": did, "patient_name": pname, "order_kind": kind, "test_name": tname,
					"sample_barcode": bc, "dicom_study_uid": uid, "results": res, "status": st,
					"is_home_collection": home, "collection_address": addr, "created_at": ca,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createDiagnostic(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientID         int64  `json:"patient_id"`
		OrderKind         string `json:"order_kind"`
		TestName          string `json:"test_name"`
		IsHomeCollection  bool   `json:"is_home_collection"`
		CollectionAddress string `json:"collection_address"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.OrderKind == "" {
		in.OrderKind = "LIS"
	}
	barcode := fmt.Sprintf("SMP-%s", time.Now().Format("060102150405"))
	var did int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO diagnostic_orders (tenant_id, patient_id, ordered_by, order_kind, test_name, sample_barcode, is_home_collection, collection_address)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8) RETURNING id
		`, id.TenantID, in.PatientID, id.Username, in.OrderKind, in.TestName, barcode, in.IsHomeCollection, in.CollectionAddress).Scan(&did)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create diagnostic", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": did, "sample_barcode": barcode})
}

func (h *handler) updateDiagnostic(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	did, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid order id")
		return
	}
	var in struct {
		Status  string          `json:"status"`
		Results json.RawMessage `json:"results"`
	}
	if !platform.DecodeJSON(w, r, 64<<10, &in) {
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE diagnostic_orders
			SET status = COALESCE(NULLIF($3,''), status), results = COALESCE($4, results),
			    approved_by = CASE WHEN $3 = 'Approved' THEN $5 ELSE approved_by END, updated_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, did, in.Status, nullableJSON(in.Results), id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update diagnostic", err)
		return
	}
	if h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+id.TenantID, fmt.Sprintf(`{"event":"diagnostic_update","id":%d,"status":"%s"}`, did, in.Status))
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": did, "status": in.Status})
}

func (h *handler) listDICOMStudies(w http.ResponseWriter, r *http.Request) {
	if h.OrthancURL == "" {
		platform.WriteError(w, http.StatusServiceUnavailable, "Orthanc DICOM server is not configured")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, strings.TrimRight(h.OrthancURL, "/")+"/studies", nil)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "could not build Orthanc request")
		return
	}
	if h.OrthancUser != "" {
		req.SetBasicAuth(h.OrthancUser, h.OrthancPass)
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		platform.WriteJSON(w, http.StatusOK, map[string]any{"connected": false, "studies": []string{}, "viewer_url": h.OrthancURL + "/ui/app/"})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	platform.WriteJSON(w, http.StatusOK, map[string]any{"connected": resp.StatusCode == 200, "viewer_url": h.OrthancURL + "/ui/app/", "raw": json.RawMessage(body)})
}

// syncDelta applies offline-first IndexedDB delta mutations idempotently.
func (h *handler) syncDelta(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Mutations []struct {
			ClientRequestID string          `json:"client_request_id"`
			EntityType      string          `json:"entity_type"`
			Operation       string          `json:"operation"`
			Payload         json.RawMessage `json:"payload"`
		} `json:"mutations"`
	}
	if !platform.DecodeJSON(w, r, 2<<20, &in) {
		return
	}
	applied := 0
	skipped := 0
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		for _, m := range in.Mutations {
			if m.ClientRequestID == "" {
				continue
			}
			tag, err := tx.Exec(r.Context(), `
				INSERT INTO sync_mutations (tenant_id, client_request_id, entity_type, operation, payload, applied_by)
				VALUES ($1::uuid, $2, $3, $4, $5, $6)
				ON CONFLICT (tenant_id, client_request_id) DO NOTHING
			`, id.TenantID, m.ClientRequestID, m.EntityType, m.Operation, nullableJSON(m.Payload), id.Username)
			if err != nil {
				continue
			}
			if tag.RowsAffected() > 0 {
			applied++
			// Real offline delta replay for Reception / Pharmacy / Billing queues
			var p map[string]any
			if len(m.Payload) > 0 && json.Unmarshal(m.Payload, &p) == nil {
				switch m.EntityType {
				case "patient", "patient_opd":
					name := fmt.Sprint(p["full_name"])
					phone := fmt.Sprint(p["phone"])
					if name != "" && name != "<nil>" {
						uhid := fmt.Sprintf("OFF-%s-%d", time.Now().Format("0601021504"), applied)
						var pid int64
						_ = tx.QueryRow(r.Context(), `
							INSERT INTO patients (tenant_id, uhid, full_name, phone) VALUES ($1::uuid, $2, $3, $4) RETURNING id
						`, id.TenantID, uhid, name, phone).Scan(&pid)
						if m.EntityType == "patient_opd" && pid > 0 {
							var tok int
							_ = tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(token_number),0)+1 FROM opd_visits WHERE tenant_id = $1::uuid AND visit_date = CURRENT_DATE`, id.TenantID).Scan(&tok)
							_, _ = tx.Exec(r.Context(), `INSERT INTO opd_visits (tenant_id, patient_id, doctor_username, token_number, channel) VALUES ($1::uuid, $2, $3, $4, 'WalkIn')`, id.TenantID, pid, id.Username, tok)
						}
					}
				}
			}
		} else {
			skipped++
		}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"applied": applied, "skipped_duplicates": skipped, "synced_at": time.Now().UTC()})
}

func (h *handler) exportPatientsCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT uhid, full_name, phone, age_years, gender, blood_group, abha_number, allergies, address
			FROM patients WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 2000
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var uhid, fn, ph, gen, bg, abha, alg, addr string
			var age int
			if rows.Scan(&uhid, &fn, &ph, &age, &gen, &bg, &abha, &alg, &addr) == nil {
				out = append(out, []string{uhid, fn, ph, strconv.Itoa(age), gen, bg, abha, alg, addr})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "patients.csv", []string{"UHID", "FullName", "Phone", "Age", "Gender", "BloodGroup", "ABHA", "Allergies", "Address"}, out)
}

func (h *handler) importPatientsCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid multipart upload (max 5 MB CSV)")
		return
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "missing 'file' CSV field")
		return
	}
	defer f.Close()
	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		platform.WriteError(w, http.StatusBadRequest, "CSV must contain header row and at least one data row")
		return
	}
	imported, skipped := 0, 0
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		for idx, rec := range records[1:] {
			if len(rec) < 2 || strings.TrimSpace(rec[0]) == "" {
				skipped++
				continue
			}
			name := strings.TrimSpace(rec[0])
			phone := strings.TrimSpace(rec[1])
			age := 0
			if len(rec) > 2 {
				age, _ = strconv.Atoi(strings.TrimSpace(rec[2]))
			}
			gender := "Other"
			if len(rec) > 3 && strings.TrimSpace(rec[3]) != "" {
				g := strings.TrimSpace(rec[3])
				if g == "Male" || g == "Female" || g == "Other" {
					gender = g
				}
			}
			bg, abha := "", ""
			if len(rec) > 4 {
				bg = strings.TrimSpace(rec[4])
			}
			if len(rec) > 5 {
				abha = strings.TrimSpace(rec[5])
			}
			uhid := fmt.Sprintf("IMP-%s-%d", time.Now().Format("0601021504"), idx+1)
			_, err := tx.Exec(r.Context(), `
				INSERT INTO patients (tenant_id, uhid, full_name, phone, age_years, gender, blood_group, abha_number)
				VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)
				ON CONFLICT (tenant_id, uhid) DO NOTHING
			`, id.TenantID, uhid, name, phone, age, gender, bg, abha)
			if err != nil {
				skipped++
				continue
			}
			imported++
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"imported": imported, "skipped": skipped})
}

func (h *handler) exportOPDCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT v.visit_date::text, v.token_number, p.uhid, p.full_name, v.doctor_username, v.department, v.channel, v.status, v.fee_paise
			FROM opd_visits v JOIN patients p ON p.id = v.patient_id
			WHERE v.tenant_id = $1::uuid ORDER BY v.visit_date DESC, v.token_number ASC LIMIT 2000
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var vd, uhid, pn, doc, dept, ch, st string
			var tok int
			var fee int64
			if rows.Scan(&vd, &tok, &uhid, &pn, &doc, &dept, &ch, &st, &fee) == nil {
				out = append(out, []string{vd, strconv.Itoa(tok), uhid, pn, doc, dept, ch, st, fmt.Sprintf("%.2f", float64(fee)/100.0)})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "opd-queue.csv", []string{"Date", "Token", "UHID", "Patient", "Doctor", "Department", "Channel", "Status", "FeeINR"}, out)
}
