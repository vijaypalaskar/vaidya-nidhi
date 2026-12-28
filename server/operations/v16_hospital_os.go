package operations

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/pdf"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerV16HospitalOSRoutes(mux *http.ServeMux) {
	// ICD-10 / ICD-11 / SNOMED-CT terminology lookup + Formal NABH Audit Dossier PDF
	mux.HandleFunc("GET /api/clinical/terminology", h.searchTerminology)
	mux.HandleFunc("GET /api/ops/compliance/nabh-dossier-pdf", h.nabhDossierPDF)

	// 12 Enterprise Hospital Ops Plus Modules
	mux.HandleFunc("GET /api/ops/mgps", h.listMGPS)
	mux.HandleFunc("POST /api/ops/mgps", h.createMGPS)
	mux.HandleFunc("GET /api/ops/mortuary", h.listMortuary)
	mux.HandleFunc("POST /api/ops/mortuary", h.createMortuary)
	mux.HandleFunc("PATCH /api/ops/mortuary/{id}", h.updateMortuary)
	mux.HandleFunc("GET /api/ops/hai", h.listHAI)
	mux.HandleFunc("POST /api/ops/hai", h.createHAI)
	mux.HandleFunc("GET /api/ops/oncall", h.listOnCall)
	mux.HandleFunc("POST /api/ops/oncall", h.createOnCall)
	mux.HandleFunc("GET /api/ops/porters", h.listPorters)
	mux.HandleFunc("POST /api/ops/porters", h.createPorter)
	mux.HandleFunc("PATCH /api/ops/porters/{id}", h.updatePorter)
	mux.HandleFunc("GET /api/ops/rfqs", h.listRFQs)
	mux.HandleFunc("POST /api/ops/rfqs", h.createRFQ)
	mux.HandleFunc("PATCH /api/ops/rfqs/{id}", h.awardRFQ)
	mux.HandleFunc("GET /api/ops/licenses", h.listLicenses)
	mux.HandleFunc("POST /api/ops/licenses", h.createLicense)
	mux.HandleFunc("GET /api/ops/sbar", h.listSBAR)
	mux.HandleFunc("POST /api/ops/sbar", h.createSBAR)
	mux.HandleFunc("PATCH /api/ops/sbar/{id}", h.ackSBAR)
	mux.HandleFunc("GET /api/ops/crm", h.listCRM)
	mux.HandleFunc("POST /api/ops/crm", h.createCRM)
	mux.HandleFunc("GET /api/ops/feedback", h.listFeedback)
	mux.HandleFunc("POST /api/ops/feedback", h.createFeedback)
	mux.HandleFunc("PATCH /api/ops/feedback/{id}", h.updateFeedback)
	mux.HandleFunc("GET /api/ops/charity", h.listCharity)
	mux.HandleFunc("POST /api/ops/charity", h.createCharity)
	mux.HandleFunc("PATCH /api/ops/charity/{id}", h.decideCharity)
	mux.HandleFunc("GET /api/ops/fleet", h.listFleet)
	mux.HandleFunc("POST /api/ops/fleet", h.createFleet)
}

func (h *handler) searchTerminology(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	catalog := []map[string]string{
		{"icd10": "I10", "icd11": "BA00", "snomed": "38341003", "label": "Essential (primary) hypertension"},
		{"icd10": "E11", "icd11": "5A11", "snomed": "44054006", "label": "Type 2 diabetes mellitus"},
		{"icd10": "I21.9", "icd11": "BA41", "snomed": "22298006", "label": "Acute myocardial infarction"},
		{"icd10": "I63.9", "icd11": "8B11", "snomed": "422504002", "label": "Acute ischemic stroke"},
		{"icd10": "J18.9", "icd11": "CA40", "snomed": "233604007", "label": "Pneumonia, unspecified"},
		{"icd10": "J45.9", "icd11": "CA23", "snomed": "195967001", "label": "Asthma"},
		{"icd10": "A15.0", "icd11": "1B10", "snomed": "154283005", "label": "Pulmonary tuberculosis"},
		{"icd10": "N18.9", "icd11": "GB61", "snomed": "709044004", "label": "Chronic kidney disease"},
		{"icd10": "N20.0", "icd11": "GB70", "snomed": "95570007", "label": "Calculus of kidney (Renal stone)"},
		{"icd10": "O80", "icd11": "JB00", "snomed": "177184002", "label": "Normal spontaneous delivery"},
		{"icd10": "H25.9", "icd11": "9B10", "snomed": "193570009", "label": "Age-related cataract"},
		{"icd10": "K29.7", "icd11": "DA42", "snomed": "4556007", "label": "Gastritis, unspecified"},
		{"icd10": "G40.9", "icd11": "8A60", "snomed": "84757009", "label": "Epilepsy / Seizure disorder"},
		{"icd10": "L20.9", "icd11": "EA80", "snomed": "24079001", "label": "Atopic dermatitis"},
		{"icd10": "F32.9", "icd11": "6A70", "snomed": "35489007", "label": "Major depressive episode"},
	}
	out := make([]map[string]string, 0)
	for _, it := range catalog {
		if q == "" || strings.Contains(strings.ToLower(it["label"]), q) || strings.Contains(strings.ToLower(it["icd10"]), q) || strings.Contains(strings.ToLower(it["snomed"]), q) {
			out = append(out, it)
		}
	}
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) nabhDossierPDF(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var beds, occ, compTot, compVer, cssdTot, cssdPass, incOpen, incClosed, licTot, licExp, mgpsLow int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='Occupied') FROM beds WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&beds, &occ)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COUNT(*) FILTER (WHERE status='Verified') FROM compliance_records WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&compTot, &compVer)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COUNT(*) FILTER (WHERE indicator_status='Pass') FROM cssd_cycles WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&cssdTot, &cssdPass)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FILTER (WHERE status<>'Closed'), COUNT(*) FILTER (WHERE status='Closed') FROM quality_incidents WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&incOpen, &incClosed)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*), COUNT(*) FILTER (WHERE valid_until <= CURRENT_DATE + 60) FROM hospital_licenses WHERE tenant_id=$1::uuid`, id.TenantID).Scan(&licTot, &licExp)
		_ = tx.QueryRow(r.Context(), `SELECT COUNT(*) FROM mgps_logs WHERE tenant_id=$1::uuid AND status IN ('Low','Critical')`, id.TenantID).Scan(&mgpsLow)
		return nil
	})
	compPct := 0.0
	if compTot > 0 {
		compPct = math.Round(float64(compVer)/float64(compTot)*1000) / 10
	}
	cssdPct := 100.0
	if cssdTot > 0 {
		cssdPct = math.Round(float64(cssdPass)/float64(cssdTot)*1000) / 10
	}
	lines := []string{
		fmt.Sprintf("Facility: %s   Generated: %s", id.TenantName, time.Now().Format("02 Jan 2006")),
		"------------------------------------------------------------",
		fmt.Sprintf("1. Bed Occupancy: %d / %d active beds", occ, beds),
		fmt.Sprintf("2. Compliance Verification Score: %.1f%% (%d / %d verified)", compPct, compVer, compTot),
		fmt.Sprintf("3. CSSD Sterilization Pass Rate: %.1f%% (%d / %d cycles)", cssdPct, cssdPass, cssdTot),
		fmt.Sprintf("4. Quality & Safety Incidents: %d Closed w/ CAPA, %d Open/Investigating", incClosed, incOpen),
		fmt.Sprintf("5. Statutory License Vault: %d Total, %d Expiring within 60 days", licTot, licExp),
		fmt.Sprintf("6. Medical Gas (MGPS) Low/Critical Alerts: %d", mgpsLow),
		"------------------------------------------------------------",
		"Certified for internal NABH / NABL / JCI quality review.",
	}
	data := pdf.RenderSimpleDocument(id.TenantName, "NABH / NABL QUALITY AUDIT DOSSIER", lines)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="nabh-audit-dossier.pdf"`)
	_, _ = w.Write(data)
}

func (h *handler) listMGPS(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, log_date::text, gas_type, manifold_psi::float8, jumbo_full, jumbo_empty, d_type_full, status, notes, logged_by FROM mgps_logs WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var mid int64
			var dt, gt, st, n, lb string
			var psi float64
			var jf, je, df int
			if rows.Scan(&mid, &dt, &gt, &psi, &jf, &je, &df, &st, &n, &lb) == nil {
				out = append(out, map[string]any{"id": mid, "log_date": dt, "gas_type": gt, "manifold_psi": psi, "jumbo_full": jf, "jumbo_empty": je, "d_type_full": df, "status": st, "notes": n, "logged_by": lb})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createMGPS(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		GasType     string  `json:"gas_type"`
		ManifoldPSI float64 `json:"manifold_psi"`
		JumboFull   int     `json:"jumbo_full"`
		JumboEmpty  int     `json:"jumbo_empty"`
		DTypeFull   int     `json:"d_type_full"`
		Notes       string  `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	st := "Normal"
	if in.JumboFull < 4 || in.ManifoldPSI < 45 {
		st = "Low"
	}
	if in.JumboFull <= 1 {
		st = "Critical"
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO mgps_logs (tenant_id, gas_type, manifold_psi, jumbo_full, jumbo_empty, d_type_full, status, notes, logged_by) VALUES ($1::uuid, COALESCE(NULLIF($2,''),'O2'), $3, $4, $5, $6, $7, $8, $9)`, id.TenantID, in.GasType, in.ManifoldPSI, in.JumboFull, in.JumboEmpty, in.DTypeFull, st, in.Notes, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"status": st})
}

func (h *handler) listMortuary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, reg_no, patient_name, death_time::text, cause_icd10, mccd_issued, is_mlc, police_noc_received, freezer_slot, released_to, status FROM mortuary_register WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var mid int64
			var rn, pn, dt, icd, fs, rt, st string
			var mccd, mlc, noc bool
			if rows.Scan(&mid, &rn, &pn, &dt, &icd, &mccd, &mlc, &noc, &fs, &rt, &st) == nil {
				out = append(out, map[string]any{"id": mid, "reg_no": rn, "patient_name": pn, "death_time": dt, "cause_icd10": icd, "mccd_issued": mccd, "is_mlc": mlc, "police_noc_received": noc, "freezer_slot": fs, "released_to": rt, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createMortuary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName string `json:"patient_name"`
		CauseICD10  string `json:"cause_icd10"`
		IsMLC       bool   `json:"is_mlc"`
		FreezerSlot string `json:"freezer_slot"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	rn := "MRT-" + time.Now().Format("0601021504")
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO mortuary_register (tenant_id, reg_no, patient_name, cause_icd10, is_mlc, freezer_slot, recorded_by) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)`, id.TenantID, rn, in.PatientName, in.CauseICD10, in.IsMLC, in.FreezerSlot, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"reg_no": rn})
}

func (h *handler) updateMortuary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	mid, _ := platform.ParseID(r.PathValue("id"))
	var in struct {
		MCCDIssued bool   `json:"mccd_issued"`
		PoliceNOC  bool   `json:"police_noc_received"`
		ReleasedTo string `json:"released_to"`
		Status     string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE mortuary_register SET mccd_issued=$3, police_noc_received=$4, released_to=COALESCE(NULLIF($5,''),released_to), status=COALESCE(NULLIF($6,''),status) WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, mid, in.MCCDIssued, in.PoliceNOC, in.ReleasedTo, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listHAI(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, report_month, ward_name, indicator, events_count, device_days, rate_value::float8, notes FROM hai_surveillance WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var hid int64
			var mo, wn, ind, n string
			var ev, dd int
			var rv float64
			if rows.Scan(&hid, &mo, &wn, &ind, &ev, &dd, &rv, &n) == nil {
				out = append(out, map[string]any{"id": hid, "report_month": mo, "ward_name": wn, "indicator": ind, "events_count": ev, "device_days": dd, "rate_value": rv, "notes": n})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createHAI(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		ReportMonth string `json:"report_month"`
		WardName    string `json:"ward_name"`
		Indicator   string `json:"indicator"`
		EventsCount int    `json:"events_count"`
		DeviceDays  int    `json:"device_days"`
		Notes       string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	if in.ReportMonth == "" {
		in.ReportMonth = time.Now().Format("2006-01")
	}
	rate := 0.0
	if in.DeviceDays > 0 {
		rate = math.Round(float64(in.EventsCount)/float64(in.DeviceDays)*100000) / 100
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO hai_surveillance (tenant_id, report_month, ward_name, indicator, events_count, device_days, rate_value, notes, recorded_by) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9)`, id.TenantID, in.ReportMonth, in.WardName, in.Indicator, in.EventsCount, in.DeviceDays, rate, in.Notes, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"rate_per_1000": rate})
}

func (h *handler) listOnCall(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, duty_date::text, department, doctor_name, phone, shift_label, status FROM oncall_roster WHERE tenant_id=$1::uuid ORDER BY duty_date DESC, department LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var oid int64
			var dt, dpt, dn, ph, sl, st string
			if rows.Scan(&oid, &dt, &dpt, &dn, &ph, &sl, &st) == nil {
				out = append(out, map[string]any{"id": oid, "duty_date": dt, "department": dpt, "doctor_name": dn, "phone": ph, "shift_label": sl, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createOnCall(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		DutyDate   string `json:"duty_date"`
		Department string `json:"department"`
		DoctorName string `json:"doctor_name"`
		Phone      string `json:"phone"`
		ShiftLabel string `json:"shift_label"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO oncall_roster (tenant_id, duty_date, department, doctor_name, phone, shift_label) VALUES ($1::uuid, COALESCE(NULLIF($2,'')::date, CURRENT_DATE), $3, $4, $5, COALESCE(NULLIF($6,''),'Night On-Call'))`, id.TenantID, in.DutyDate, in.Department, in.DoctorName, in.Phone, in.ShiftLabel)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) listPorters(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, patient_name, from_location, to_location, transport_mode, assigned_to, status, requested_by FROM porter_tasks WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid int64
			var pn, fl, tl, tm, at, st, rb string
			if rows.Scan(&pid, &pn, &fl, &tl, &tm, &at, &st, &rb) == nil {
				out = append(out, map[string]any{"id": pid, "patient_name": pn, "from_location": fl, "to_location": tl, "transport_mode": tm, "assigned_to": at, "status": st, "requested_by": rb})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createPorter(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName   string `json:"patient_name"`
		FromLocation  string `json:"from_location"`
		ToLocation    string `json:"to_location"`
		TransportMode string `json:"transport_mode"`
		AssignedTo    string `json:"assigned_to"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO porter_tasks (tenant_id, patient_name, from_location, to_location, transport_mode, assigned_to, requested_by) VALUES ($1::uuid, $2, $3, $4, COALESCE(NULLIF($5,''),'Wheelchair'), $6, $7)`, id.TenantID, in.PatientName, in.FromLocation, in.ToLocation, in.TransportMode, in.AssignedTo, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) updatePorter(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, _ := platform.ParseID(r.PathValue("id"))
	var in struct {
		Status string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 2<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE porter_tasks SET status=$3 WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, pid, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listRFQs(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, rfq_no, item_summary, vendor_1, quote_1_paise/100.0, vendor_2, quote_2_paise/100.0, vendor_3, quote_3_paise/100.0, selected_vendor, status FROM purchase_rfqs WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rid int64
			var rn, isum, v1, v2, v3, sv, st string
			var q1, q2, q3 float64
			if rows.Scan(&rid, &rn, &isum, &v1, &q1, &v2, &q2, &v3, &q3, &sv, &st) == nil {
				out = append(out, map[string]any{"id": rid, "rfq_no": rn, "item_summary": isum, "vendor_1": v1, "quote_1_inr": q1, "vendor_2": v2, "quote_2_inr": q2, "vendor_3": v3, "quote_3_inr": q3, "selected_vendor": sv, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createRFQ(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		ItemSummary string  `json:"item_summary"`
		Vendor1     string  `json:"vendor_1"`
		Quote1INR   float64 `json:"quote_1_inr"`
		Vendor2     string  `json:"vendor_2"`
		Quote2INR   float64 `json:"quote_2_inr"`
		Vendor3     string  `json:"vendor_3"`
		Quote3INR   float64 `json:"quote_3_inr"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	rn := "RFQ-" + time.Now().Format("0601021504")
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO purchase_rfqs (tenant_id, rfq_no, item_summary, vendor_1, quote_1_paise, vendor_2, quote_2_paise, vendor_3, quote_3_paise, created_by) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, id.TenantID, rn, in.ItemSummary, in.Vendor1, int64(math.Round(in.Quote1INR*100)), in.Vendor2, int64(math.Round(in.Quote2INR*100)), in.Vendor3, int64(math.Round(in.Quote3INR*100)), id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"rfq_no": rn})
}

func (h *handler) awardRFQ(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	rid, _ := platform.ParseID(r.PathValue("id"))
	var in struct {
		SelectedVendor string `json:"selected_vendor"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE purchase_rfqs SET selected_vendor=$3, status='Awarded' WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, rid, in.SelectedVendor)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listLicenses(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, license_name, authority, license_no, COALESCE(valid_until::text,''), status, notes FROM hospital_licenses WHERE tenant_id=$1::uuid ORDER BY valid_until ASC NULLS LAST`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lid int64
			var ln, au, no, vu, st, n string
			if rows.Scan(&lid, &ln, &au, &no, &vu, &st, &n) == nil {
				out = append(out, map[string]any{"id": lid, "license_name": ln, "authority": au, "license_no": no, "valid_until": vu, "status": st, "notes": n})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createLicense(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		LicenseName string `json:"license_name"`
		Authority   string `json:"authority"`
		LicenseNo   string `json:"license_no"`
		ValidUntil  string `json:"valid_until"`
		Notes       string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO hospital_licenses (tenant_id, license_name, authority, license_no, valid_until, notes) VALUES ($1::uuid, $2, $3, $4, NULLIF($5,'')::date, $6)`, id.TenantID, in.LicenseName, in.Authority, in.LicenseNo, in.ValidUntil, in.Notes)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) listSBAR(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, ward_name, patient_name, situation, background, assessment, recommendation, from_staff, acknowledged_by, status FROM sbar_handovers WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid int64
			var wn, pn, s, b, a, rc, fs, ab, st string
			if rows.Scan(&sid, &wn, &pn, &s, &b, &a, &rc, &fs, &ab, &st) == nil {
				out = append(out, map[string]any{"id": sid, "ward_name": wn, "patient_name": pn, "situation": s, "background": b, "assessment": a, "recommendation": rc, "from_staff": fs, "acknowledged_by": ab, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createSBAR(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		WardName       string `json:"ward_name"`
		PatientName    string `json:"patient_name"`
		Situation      string `json:"situation"`
		Background     string `json:"background"`
		Assessment     string `json:"assessment"`
		Recommendation string `json:"recommendation"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO sbar_handovers (tenant_id, ward_name, patient_name, situation, background, assessment, recommendation, from_staff) VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)`, id.TenantID, in.WardName, in.PatientName, in.Situation, in.Background, in.Assessment, in.Recommendation, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) ackSBAR(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	sid, _ := platform.ParseID(r.PathValue("id"))
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE sbar_handovers SET status='Acknowledged', acknowledged_by=$3 WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, sid, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listCRM(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, kind, title, partner_name, COALESCE(campaign_date::text,''), leads_count, converted_opd, status FROM crm_campaigns WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int64
			var k, t, p, cd, st string
			var lc, co int
			if rows.Scan(&cid, &k, &t, &p, &cd, &lc, &co, &st) == nil {
				out = append(out, map[string]any{"id": cid, "kind": k, "title": t, "partner_name": p, "campaign_date": cd, "leads_count": lc, "converted_opd": co, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCRM(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Kind         string `json:"kind"`
		Title        string `json:"title"`
		PartnerName  string `json:"partner_name"`
		LeadsCount   int    `json:"leads_count"`
		ConvertedOPD int    `json:"converted_opd"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO crm_campaigns (tenant_id, kind, title, partner_name, leads_count, converted_opd) VALUES ($1::uuid, COALESCE(NULLIF($2,''),'HealthCamp'), $3, $4, $5, $6)`, id.TenantID, in.Kind, in.Title, in.PartnerName, in.LeadsCount, in.ConvertedOPD)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) listFeedback(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, patient_name, department, rating, comments, pro_followup_status, created_at FROM patient_feedback WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var fid int64
			var pn, dpt, cm, ps string
			var rt int
			var ca time.Time
			if rows.Scan(&fid, &pn, &dpt, &rt, &cm, &ps, &ca) == nil {
				out = append(out, map[string]any{"id": fid, "patient_name": pn, "department": dpt, "rating": rt, "comments": cm, "pro_followup_status": ps, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createFeedback(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName string `json:"patient_name"`
		Department  string `json:"department"`
		Rating      int    `json:"rating"`
		Comments    string `json:"comments"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	ps := "GoogleReviewSent"
	if in.Rating <= 3 {
		ps = "Escalated"
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO patient_feedback (tenant_id, patient_name, department, rating, comments, pro_followup_status) VALUES ($1::uuid, $2, $3, $4, $5, $6)`, id.TenantID, in.PatientName, in.Department, in.Rating, in.Comments, ps)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"pro_followup_status": ps})
}

func (h *handler) updateFeedback(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fid, _ := platform.ParseID(r.PathValue("id"))
	var in struct {
		ProFollowupStatus string `json:"pro_followup_status"`
	}
	if !platform.DecodeJSON(w, r, 2<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE patient_feedback SET pro_followup_status=$3 WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, fid, in.ProFollowupStatus)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listCharity(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, patient_name, scheme, bill_amount_paise/100.0, concession_paise/100.0, approved_by, status, notes FROM charity_cases WHERE tenant_id=$1::uuid ORDER BY id DESC LIMIT 60`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int64
			var pn, sc, ab, st, n string
			var ba, ca float64
			if rows.Scan(&cid, &pn, &sc, &ba, &ca, &ab, &st, &n) == nil {
				out = append(out, map[string]any{"id": cid, "patient_name": pn, "scheme": sc, "bill_amount_inr": ba, "concession_inr": ca, "approved_by": ab, "status": st, "notes": n})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createCharity(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName   string  `json:"patient_name"`
		Scheme        string  `json:"scheme"`
		BillAmountINR float64 `json:"bill_amount_inr"`
		ConcessionINR float64 `json:"concession_inr"`
		Notes         string  `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO charity_cases (tenant_id, patient_name, scheme, bill_amount_paise, concession_paise, notes) VALUES ($1::uuid, $2, COALESCE(NULLIF($3,''),'PMJAY'), $4, $5, $6)`, id.TenantID, in.PatientName, in.Scheme, int64(math.Round(in.BillAmountINR*100)), int64(math.Round(in.ConcessionINR*100)), in.Notes)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

func (h *handler) decideCharity(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cid, _ := platform.ParseID(r.PathValue("id"))
	var in struct {
		Status string `json:"status"`
	}
	if !platform.DecodeJSON(w, r, 2<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE charity_cases SET status=$3, approved_by=$4 WHERE tenant_id=$1::uuid AND id=$2`, id.TenantID, cid, in.Status, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handler) listFleet(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, vehicle_no, vehicle_type, COALESCE(insurance_expiry::text,''), COALESCE(puc_expiry::text,''), COALESCE(fitness_expiry::text,''), oxygen_ready, aed_ready, status FROM fleet_vehicles WHERE tenant_id=$1::uuid ORDER BY id`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var vid int64
			var vn, vt, ie, pe, fe, st string
			var ox, aed bool
			if rows.Scan(&vid, &vn, &vt, &ie, &pe, &fe, &ox, &aed, &st) == nil {
				out = append(out, map[string]any{"id": vid, "vehicle_no": vn, "vehicle_type": vt, "insurance_expiry": ie, "puc_expiry": pe, "fitness_expiry": fe, "oxygen_ready": ox, "aed_ready": aed, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createFleet(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		VehicleNo       string `json:"vehicle_no"`
		VehicleType     string `json:"vehicle_type"`
		InsuranceExpiry string `json:"insurance_expiry"`
		PUCExpiry       string `json:"puc_expiry"`
		FitnessExpiry   string `json:"fitness_expiry"`
		OxygenReady     bool   `json:"oxygen_ready"`
		AEDReady        bool   `json:"aed_ready"`
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO fleet_vehicles (tenant_id, vehicle_no, vehicle_type, insurance_expiry, puc_expiry, fitness_expiry, oxygen_ready, aed_ready) VALUES ($1::uuid, $2, COALESCE(NULLIF($3,''),'ALS Ambulance'), NULLIF($4,'')::date, NULLIF($5,'')::date, NULLIF($6,'')::date, $7, $8)`, id.TenantID, in.VehicleNo, in.VehicleType, in.InsuranceExpiry, in.PUCExpiry, in.FitnessExpiry, in.OxygenReady, in.AEDReady)
		return err
	})
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"ok": true})
}
