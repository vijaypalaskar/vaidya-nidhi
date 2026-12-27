package clinical

import (
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerWave2Routes(mux *http.ServeMux) {
	// Blood Bank
	mux.HandleFunc("GET /api/clinical/blood/inventory", h.listBloodInventory)
	mux.HandleFunc("POST /api/clinical/blood/inventory", h.createBloodBag)
	mux.HandleFunc("GET /api/clinical/blood/donors", h.listBloodDonors)
	mux.HandleFunc("POST /api/clinical/blood/donors", h.createBloodDonor)
	mux.HandleFunc("GET /api/clinical/blood/issues", h.listBloodIssues)
	mux.HandleFunc("POST /api/clinical/blood/issue", h.issueBloodBag)
	// Emergency / Casualty & MLC
	mux.HandleFunc("GET /api/clinical/emergency", h.listEmergency)
	mux.HandleFunc("POST /api/clinical/emergency", h.createEmergency)
	mux.HandleFunc("PATCH /api/clinical/emergency/{id}", h.updateEmergency)
	// Dedicated CSSD Autoclave Tracker
	mux.HandleFunc("GET /api/clinical/cssd", h.listCSSD)
	mux.HandleFunc("POST /api/clinical/cssd", h.createCSSD)
	mux.HandleFunc("PATCH /api/clinical/cssd/{id}", h.updateCSSD)
}

func (h *handler) listBloodInventory(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, bag_code, blood_group, component, units, expiry_date::text, screened_safe, status FROM blood_inventory WHERE tenant_id = $1::uuid ORDER BY expiry_date ASC LIMIT 200`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var bid int64
			var units int
			var safe bool
			var code, bg, comp, exp, st string
			if rows.Scan(&bid, &code, &bg, &comp, &units, &exp, &safe, &st) == nil {
				out = append(out, map[string]any{"id": bid, "bag_code": code, "blood_group": bg, "component": comp, "units": units, "expiry_date": exp, "screened_safe": safe, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createBloodBag(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		BagCode      string `json:"bag_code"`
		BloodGroup   string `json:"blood_group"`
		Component    string `json:"component"`
		Units        int    `json:"units"`
		ExpiryDate   string `json:"expiry_date"`
		ScreenedSafe bool   `json:"screened_safe"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Component == "" {
		in.Component = "PRBC"
	}
	if in.Units <= 0 {
		in.Units = 1
	}
	if in.BagCode == "" {
		in.BagCode = fmt.Sprintf("BLD-%s", time.Now().Format("060102150405"))
	}
	var bid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO blood_inventory (tenant_id, bag_code, blood_group, component, units, expiry_date, screened_safe)
			VALUES ($1::uuid, $2, $3, $4, $5, $6::date, $7) RETURNING id
		`, id.TenantID, in.BagCode, in.BloodGroup, in.Component, in.Units, in.ExpiryDate, in.ScreenedSafe).Scan(&bid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create blood bag", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": bid, "bag_code": in.BagCode})
}

func (h *handler) listBloodDonors(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, donor_name, phone, blood_group, age, screening_status FROM blood_donors WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 150`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var did int64
			var age int
			var name, ph, bg, st string
			if rows.Scan(&did, &name, &ph, &bg, &age, &st) == nil {
				out = append(out, map[string]any{"id": did, "donor_name": name, "phone": ph, "blood_group": bg, "age": age, "screening_status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createBloodDonor(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		DonorName       string `json:"donor_name"`
		Phone           string `json:"phone"`
		BloodGroup      string `json:"blood_group"`
		Age             int    `json:"age"`
		ScreeningStatus string `json:"screening_status"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.ScreeningStatus == "" {
		in.ScreeningStatus = "Cleared"
	}
	var did int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO blood_donors (tenant_id, donor_name, phone, blood_group, age, screening_status, last_donated)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, CURRENT_DATE) RETURNING id
		`, id.TenantID, in.DonorName, in.Phone, in.BloodGroup, in.Age, in.ScreeningStatus).Scan(&did)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create blood donor", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": did})
}

func (h *handler) listBloodIssues(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, bag_code, blood_group, patient_name, cross_match_status, issued_by, issued_at FROM blood_issues WHERE tenant_id = $1::uuid ORDER BY issued_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var iid int64
			var bc, bg, pn, cm, ib string
			var ia time.Time
			if rows.Scan(&iid, &bc, &bg, &pn, &cm, &ib, &ia) == nil {
				out = append(out, map[string]any{"id": iid, "bag_code": bc, "blood_group": bg, "patient_name": pn, "cross_match_status": cm, "issued_by": ib, "issued_at": ia})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) issueBloodBag(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		BagID       int64  `json:"bag_id"`
		PatientName string `json:"patient_name"`
		CrossMatch  string `json:"cross_match_status"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.CrossMatch == "" {
		in.CrossMatch = "Compatible"
	}
	var issueID int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var code, bg string
		if err := tx.QueryRow(r.Context(), `UPDATE blood_inventory SET status = 'Issued' WHERE tenant_id = $1::uuid AND id = $2 RETURNING bag_code, blood_group`, id.TenantID, in.BagID).Scan(&code, &bg); err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `
			INSERT INTO blood_issues (tenant_id, bag_id, bag_code, blood_group, patient_name, cross_match_status, issued_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7) RETURNING id
		`, id.TenantID, in.BagID, code, bg, in.PatientName, in.CrossMatch, id.Username).Scan(&issueID)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "issue blood bag", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": issueID, "status": "Issued"})
}

func (h *handler) listEmergency(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, case_no, patient_name, age_gender, phone, triage_level, chief_complaint, is_mlc, police_station, mlc_number, brought_by, status, attending_doctor, created_at FROM emergency_cases WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 150`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var eid int64
			var cno, pn, ag, ph, tr, cc, ps, mno, bb, st, doc string
			var mlc bool
			var ca time.Time
			if rows.Scan(&eid, &cno, &pn, &ag, &ph, &tr, &cc, &mlc, &ps, &mno, &bb, &st, &doc, &ca) == nil {
				out = append(out, map[string]any{"id": eid, "case_no": cno, "patient_name": pn, "age_gender": ag, "phone": ph, "triage_level": tr, "chief_complaint": cc, "is_mlc": mlc, "police_station": ps, "mlc_number": mno, "brought_by": bb, "status": st, "attending_doctor": doc, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createEmergency(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName    string `json:"patient_name"`
		AgeGender      string `json:"age_gender"`
		Phone          string `json:"phone"`
		TriageLevel    string `json:"triage_level"`
		ChiefComplaint string `json:"chief_complaint"`
		IsMLC          bool   `json:"is_mlc"`
		PoliceStation  string `json:"police_station"`
		MLCNumber      string `json:"mlc_number"`
		BroughtBy      string `json:"brought_by"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.PatientName == "" {
		in.PatientName = "Unknown Patient"
	}
	if in.TriageLevel == "" {
		in.TriageLevel = "Yellow"
	}
	cno := fmt.Sprintf("ER-%s", time.Now().Format("060102150405"))
	var eid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO emergency_cases (tenant_id, case_no, patient_name, age_gender, phone, triage_level, chief_complaint, is_mlc, police_station, mlc_number, brought_by, attending_doctor)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id
		`, id.TenantID, cno, in.PatientName, in.AgeGender, in.Phone, in.TriageLevel, in.ChiefComplaint, in.IsMLC, in.PoliceStation, in.MLCNumber, in.BroughtBy, id.Username).Scan(&eid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create emergency case", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": eid, "case_no": cno})
}

func (h *handler) updateEmergency(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	eid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		Status      string `json:"status"`
		TriageLevel string `json:"triage_level"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE emergency_cases SET status = COALESCE(NULLIF($3,''), status), triage_level = COALESCE(NULLIF($4,''), triage_level) WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, eid, in.Status, in.TriageLevel)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": eid, "updated": true})
}

func (h *handler) listCSSD(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, batch_code, tray_code, autoclave_no, temp_celsius, duration_min, indicator_status, tray_status, issued_to_ot, operator_name, created_at FROM cssd_cycles WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int64
			var temp, dur int
			var bc, tc, ac, ind, ts, ot, op string
			var ca time.Time
			if rows.Scan(&cid, &bc, &tc, &ac, &temp, &dur, &ind, &ts, &ot, &op, &ca) == nil {
				out = append(out, map[string]any{"id": cid, "batch_code": bc, "tray_code": tc, "autoclave_no": ac, "temp_celsius": temp, "duration_min": dur, "indicator_status": ind, "tray_status": ts, "issued_to_ot": ot, "operator_name": op, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCSSD(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		TrayCode        string `json:"tray_code"`
		AutoclaveNo     string `json:"autoclave_no"`
		TempCelsius     int    `json:"temp_celsius"`
		DurationMin     int    `json:"duration_min"`
		IndicatorStatus string `json:"indicator_status"`
		TrayStatus      string `json:"tray_status"`
		IssuedToOT      string `json:"issued_to_ot"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.TempCelsius == 0 {
		in.TempCelsius = 134
	}
	if in.DurationMin == 0 {
		in.DurationMin = 30
	}
	if in.IndicatorStatus == "" {
		in.IndicatorStatus = "Pass"
	}
	if in.TrayStatus == "" {
		in.TrayStatus = "Autoclaved"
	}
	bc := fmt.Sprintf("AC-%s", time.Now().Format("0601021504"))
	var cid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO cssd_cycles (tenant_id, batch_code, tray_code, autoclave_no, temp_celsius, duration_min, indicator_status, tray_status, issued_to_ot, operator_name)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id
		`, id.TenantID, bc, in.TrayCode, in.AutoclaveNo, in.TempCelsius, in.DurationMin, in.IndicatorStatus, in.TrayStatus, in.IssuedToOT, id.Username).Scan(&cid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create cssd cycle", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid, "batch_code": bc})
}

func (h *handler) updateCSSD(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in struct {
		TrayStatus      string `json:"tray_status"`
		IndicatorStatus string `json:"indicator_status"`
		IssuedToOT      string `json:"issued_to_ot"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE cssd_cycles SET tray_status = COALESCE(NULLIF($3,''), tray_status), indicator_status = COALESCE(NULLIF($4,''), indicator_status), issued_to_ot = COALESCE(NULLIF($5,''), issued_to_ot) WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, cid, in.TrayStatus, in.IndicatorStatus, in.IssuedToOT)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": cid, "updated": true})
}
