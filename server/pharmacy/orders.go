package pharmacy

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerOrderRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/pharmacy/orders", h.listOrders)
	mux.HandleFunc("POST /api/pharmacy/orders", h.createOrder)
	mux.HandleFunc("PATCH /api/pharmacy/orders/{id}", h.updateOrder)
	mux.HandleFunc("DELETE /api/pharmacy/orders/{id}", h.deleteOrder)
}

func (h *handler) listOrders(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fromD, toD := platform.ParseDateRange(r)
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT o.id, o.order_no, o.patient_name, o.patient_phone, o.doctor_name, o.items, o.total_paise,
			       o.status, COALESCE(o.prescription_file_id, 0), COALESCE(f.original_name, ''), o.notes, o.created_by, o.created_at
			FROM pharmacy_orders o
			LEFT JOIN uploaded_documents f ON f.id = o.prescription_file_id
			WHERE o.tenant_id = $1::uuid
			  AND ($2 = '' OR o.created_at::date >= $2::date)
			  AND ($3 = '' OR o.created_at::date <= $3::date)
			ORDER BY o.created_at DESC LIMIT 300
		`, id.TenantID, fromD, toD)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var oid, tot, fid int64
			var ono, pn, ph, dn, st, fname, notes, cb string
			var its json.RawMessage
			var ca time.Time
			if rows.Scan(&oid, &ono, &pn, &ph, &dn, &its, &tot, &st, &fid, &fname, &notes, &cb, &ca) == nil {
				out = append(out, map[string]any{
					"id": oid, "order_no": ono, "patient_name": pn, "patient_phone": ph, "doctor_name": dn,
					"items": its, "total_inr": float64(tot) / 100.0, "status": st,
					"prescription_file_id": fid, "prescription_name": fname, "notes": notes,
					"created_by": cb, "created_at": ca,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createOrder(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName        string          `json:"patient_name"`
		PatientPhone       string          `json:"patient_phone"`
		DoctorName         string          `json:"doctor_name"`
		Items              json.RawMessage `json:"items"`
		TotalINR           float64         `json:"total_inr"`
		Status             string          `json:"status"`
		PrescriptionFileID int64           `json:"prescription_file_id"`
		Notes              string          `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	if in.PatientName == "" {
		platform.WriteError(w, http.StatusBadRequest, "patient_name is required")
		return
	}
	if in.Status == "" {
		in.Status = "Pending"
	}
	ono := fmt.Sprintf("RX-%s", time.Now().Format("060102150405"))
	var oid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO pharmacy_orders (tenant_id, order_no, patient_name, patient_phone, doctor_name, items, total_paise, status, prescription_file_id, notes, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, COALESCE($6,'[]'::jsonb), $7, $8, NULLIF($9,0), $10, $11) RETURNING id
		`, id.TenantID, ono, in.PatientName, in.PatientPhone, in.DoctorName, in.Items, int64(math.Round(in.TotalINR*100)), in.Status, in.PrescriptionFileID, in.Notes, id.Username).Scan(&oid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create pharmacy order", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": oid, "order_no": ono})
}

func (h *handler) updateOrder(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	oid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid order id")
		return
	}
	var in struct {
		PatientName        string   `json:"patient_name"`
		PatientPhone       string   `json:"patient_phone"`
		DoctorName         string   `json:"doctor_name"`
		TotalINR           *float64 `json:"total_inr"`
		Status             string   `json:"status"`
		PrescriptionFileID *int64   `json:"prescription_file_id"`
		Notes              string   `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var tot int64
		hasTot := false
		if in.TotalINR != nil {
			tot = int64(math.Round(*in.TotalINR * 100))
			hasTot = true
		}
		var fid int64
		hasFid := false
		if in.PrescriptionFileID != nil {
			fid = *in.PrescriptionFileID
			hasFid = true
		}
		_, err := tx.Exec(r.Context(), `
			UPDATE pharmacy_orders
			SET patient_name = COALESCE(NULLIF($3,''), patient_name),
			    patient_phone = COALESCE(NULLIF($4,''), patient_phone),
			    doctor_name = COALESCE(NULLIF($5,''), doctor_name),
			    total_paise = CASE WHEN $6 THEN $7 ELSE total_paise END,
			    status = COALESCE(NULLIF($8,''), status),
			    prescription_file_id = CASE WHEN $9 THEN NULLIF($10,0) ELSE prescription_file_id END,
			    notes = COALESCE(NULLIF($11,''), notes),
			    updated_at = NOW()
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, oid, in.PatientName, in.PatientPhone, in.DoctorName, hasTot, tot, in.Status, hasFid, fid, in.Notes)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update pharmacy order", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": oid, "updated": true})
}

func (h *handler) deleteOrder(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	oid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid order id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM pharmacy_orders WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, oid)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": oid})
}
