// Package operations implements Canteen/Dietary POS, Outsourced Vendor/HR Contracts, and NABH/ABDM/PCPNDT Compliance.
package operations

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts canteen, outsourced contract/HR, and compliance endpoints.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/ops/canteen", h.listCanteen)
	mux.HandleFunc("POST /api/ops/canteen", h.createCanteenOrder)
	mux.HandleFunc("POST /api/ops/canteen/{id}/deliver", h.confirmMealQR)
	h.registerCanteenSuiteRoutes(mux)
	h.registerWave3ERPRoutes(mux)
	h.registerHRPayrollRoutes(mux)
	h.registerAnalyticsAndExtrasRoutes(mux)
	h.registerV15ParityRoutes(mux)
	h.registerV16HospitalOSRoutes(mux)
	h.registerV19PlansRequestsRoutes(mux)
	h.registerV20FireAndOnboardingRoutes(mux)
	mux.HandleFunc("GET /api/ops/contracts", h.listContracts)
	mux.HandleFunc("GET /api/ops/contracts/export.csv", h.exportContractsCSV)
	mux.HandleFunc("POST /api/ops/contracts", h.createContract)
	mux.HandleFunc("POST /api/ops/contracts/{id}/attendance", h.recordAttendance)
	mux.HandleFunc("GET /api/ops/compliance", h.listCompliance)
	mux.HandleFunc("GET /api/ops/compliance/export.csv", h.exportComplianceCSV)
	mux.HandleFunc("POST /api/ops/compliance", h.createCompliance)
}

func (h *handler) listCanteen(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fromD, toD := platform.ParseDateRange(r)
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, order_channel, bed_code, diet_type, items, total_paise, delivery_status, delivered_by, created_at
			FROM canteen_orders WHERE tenant_id = $1::uuid
			  AND ($2 = '' OR created_at::date >= $2::date)
			  AND ($3 = '' OR created_at::date <= $3::date)
			ORDER BY created_at DESC LIMIT 300
		`, id.TenantID, fromD, toD)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var oid, tot int64
			var ch, bed, diet, st, db string
			var its json.RawMessage
			var ca time.Time
			if rows.Scan(&oid, &ch, &bed, &diet, &its, &tot, &st, &db, &ca) == nil {
				items = append(items, map[string]any{
					"id": oid, "order_channel": ch, "bed_code": bed, "diet_type": diet,
					"items": its, "total_inr": float64(tot) / 100.0, "delivery_status": st, "delivered_by": db, "created_at": ca,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createCanteenOrder(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		OrderChannel string          `json:"order_channel"`
		BedCode      string          `json:"bed_code"`
		DietType     string          `json:"diet_type"`
		Items        json.RawMessage `json:"items"`
		TotalINR     float64         `json:"total_inr"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	if in.OrderChannel == "" {
		in.OrderChannel = "VisitorPOS"
	}
	if in.DietType == "" {
		in.DietType = "Normal"
	}
	var oid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO canteen_orders (tenant_id, order_channel, bed_code, diet_type, items, total_paise)
			VALUES ($1::uuid, $2, $3, $4, COALESCE($5,'[]'::jsonb), $6) RETURNING id
		`, id.TenantID, in.OrderChannel, in.BedCode, in.DietType, in.Items, int64(in.TotalINR*100)).Scan(&oid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create canteen order", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": oid})
}

func (h *handler) confirmMealQR(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	oid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid order id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE canteen_orders SET delivery_status = 'Delivered', delivered_by = $3, qr_confirmed_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, oid, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": oid, "delivery_status": "Delivered"})
}

func (h *handler) listContracts(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, service_type, vendor_name, contact_phone, contract_monthly_paise, headcount_required,
			       penalty_per_shortfall_paise, pf_esic_verified, police_verified_count, COALESCE(valid_until::text,''), status
			FROM outsourced_contracts WHERE tenant_id = $1::uuid ORDER BY service_type, vendor_name
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid, monthly, pen int64
			var reqHC, pol int
			var pf bool
			var stype, vname, phone, vu, st string
			if rows.Scan(&cid, &stype, &vname, &phone, &monthly, &reqHC, &pen, &pf, &pol, &vu, &st) == nil {
				items = append(items, map[string]any{
					"id": cid, "service_type": stype, "vendor_name": vname, "contact_phone": phone,
					"contract_monthly_inr": float64(monthly) / 100.0, "headcount_required": reqHC,
					"penalty_per_shortfall_inr": float64(pen) / 100.0, "pf_esic_verified": pf,
					"police_verified_count": pol, "valid_until": vu, "status": st,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createContract(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		ServiceType            string  `json:"service_type"`
		VendorName             string  `json:"vendor_name"`
		ContactPhone           string  `json:"contact_phone"`
		ContractMonthlyINR     float64 `json:"contract_monthly_inr"`
		HeadcountRequired      int     `json:"headcount_required"`
		PenaltyPerShortfallINR float64 `json:"penalty_per_shortfall_inr"`
		PFESICVerified         bool    `json:"pf_esic_verified"`
		PoliceVerifiedCount    int     `json:"police_verified_count"`
		ValidUntil             string  `json:"valid_until"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	var cid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO outsourced_contracts (tenant_id, service_type, vendor_name, contact_phone, contract_monthly_paise, headcount_required, penalty_per_shortfall_paise, pf_esic_verified, police_verified_count, valid_until)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10,'')::date) RETURNING id
		`, id.TenantID, in.ServiceType, in.VendorName, in.ContactPhone, int64(in.ContractMonthlyINR*100), in.HeadcountRequired, int64(in.PenaltyPerShortfallINR*100), in.PFESICVerified, in.PoliceVerifiedCount, in.ValidUntil).Scan(&cid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create contract", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid})
}

func (h *handler) recordAttendance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid contract id")
		return
	}
	var in struct {
		ShiftName    string `json:"shift_name"`
		PresentCount int    `json:"present_count"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var shortfall int
	var penaltyPaise int64
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var reqHC int
		var penPer int64
		if err := tx.QueryRow(r.Context(), `SELECT headcount_required, penalty_per_shortfall_paise FROM outsourced_contracts WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, cid).Scan(&reqHC, &penPer); err != nil {
			return err
		}
		if reqHC > in.PresentCount {
			shortfall = reqHC - in.PresentCount
			penaltyPaise = int64(shortfall) * penPer
		}
		_, err := tx.Exec(r.Context(), `
			INSERT INTO contractor_attendance (tenant_id, contract_id, shift_name, present_count, shortfall_count, penalty_paise, verified_by)
			VALUES ($1::uuid, $2, COALESCE(NULLIF($3,''),'Morning'), $4, $5, $6, $7)
		`, id.TenantID, cid, in.ShiftName, in.PresentCount, shortfall, penaltyPaise, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "record attendance", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"contract_id": cid, "shortfall_count": shortfall, "penalty_inr": float64(penaltyPaise) / 100.0})
}

func (h *handler) listCompliance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, record_kind, reference_no, title, COALESCE(due_date::text,''), status, created_by, created_at
			FROM compliance_records WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 150
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var cid int64
			var rk, ref, title, due, st, cb string
			var ca time.Time
			if rows.Scan(&cid, &rk, &ref, &title, &due, &st, &cb, &ca) == nil {
				items = append(items, map[string]any{
					"id": cid, "record_kind": rk, "reference_no": ref, "title": title,
					"due_date": due, "status": st, "created_by": cb, "created_at": ca,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createCompliance(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		RecordKind  string          `json:"record_kind"`
		ReferenceNo string          `json:"reference_no"`
		Title       string          `json:"title"`
		DueDate     string          `json:"due_date"`
		Payload     json.RawMessage `json:"payload"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	var cid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO compliance_records (tenant_id, record_kind, reference_no, title, payload, due_date, created_by)
			VALUES ($1::uuid, $2, $3, $4, COALESCE($5,'{}'::jsonb), NULLIF($6,'')::date, $7) RETURNING id
		`, id.TenantID, in.RecordKind, in.ReferenceNo, in.Title, in.Payload, in.DueDate, id.Username).Scan(&cid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create compliance", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": cid})
}

func (h *handler) exportContractsCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT service_type, vendor_name, contact_phone, contract_monthly_paise, headcount_required,
			       penalty_per_shortfall_paise, pf_esic_verified, police_verified_count, COALESCE(valid_until::text,''), status
			FROM outsourced_contracts WHERE tenant_id = $1::uuid ORDER BY service_type, vendor_name
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var stype, vname, ph, vu, st string
			var mo, pen int64
			var hc, pol int
			var pf bool
			if rows.Scan(&stype, &vname, &ph, &mo, &hc, &pen, &pf, &pol, &vu, &st) == nil {
				out = append(out, []string{stype, vname, ph, fmt.Sprintf("%.2f", float64(mo)/100.0), strconv.Itoa(hc), fmt.Sprintf("%.2f", float64(pen)/100.0), strconv.FormatBool(pf), strconv.Itoa(pol), vu, st})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "outsourced-contracts.csv", []string{"ServiceType", "Vendor", "Phone", "MonthlyINR", "HeadcountReq", "PenaltyPerHeadINR", "PF_ESIC_Verified", "PoliceVerifiedCount", "ValidUntil", "Status"}, out)
}

func (h *handler) exportComplianceCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT record_kind, reference_no, title, COALESCE(due_date::text,''), status, created_by
			FROM compliance_records WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 2000
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rk, ref, title, due, st, cb string
			if rows.Scan(&rk, &ref, &title, &due, &st, &cb) == nil {
				out = append(out, []string{rk, ref, title, due, st, cb})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "compliance-records.csv", []string{"RecordKind", "ReferenceNo", "Title", "DueDate", "Status", "CreatedBy"}, out)
}
