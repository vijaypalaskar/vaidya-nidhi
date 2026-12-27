// Package pharmacy implements batch/expiry FIFO inventory, ward indents, narcotics register, and purchase orders.
package pharmacy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts pharmacy & central store routes.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/pharmacy/batches", h.listBatches)
	mux.HandleFunc("POST /api/pharmacy/batches", h.createBatch)
	mux.HandleFunc("GET /api/pharmacy/indents", h.listIndents)
	mux.HandleFunc("POST /api/pharmacy/indents", h.createIndent)
	mux.HandleFunc("GET /api/pharmacy/narcotics", h.listNarcotics)
	mux.HandleFunc("POST /api/pharmacy/narcotics", h.recordNarcotic)
	mux.HandleFunc("GET /api/pharmacy/purchase-orders", h.listPOs)
	mux.HandleFunc("POST /api/pharmacy/purchase-orders", h.createPO)
}

func (h *handler) listBatches(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, sku, drug_name, generic_name, batch_number, expiry_date::text, quantity, reorder_level, mrp_paise, schedule_class, gst_percent, supplier_name
			FROM pharmacy_batches WHERE tenant_id = $1::uuid ORDER BY expiry_date ASC LIMIT 300
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var bid, mrp int64
			var qty, reorder int
			var gst float64
			var sku, name, gen, batch, exp, sched, sup string
			if rows.Scan(&bid, &sku, &name, &gen, &batch, &exp, &qty, &reorder, &mrp, &sched, &gst, &sup) == nil {
				items = append(items, map[string]any{
					"id": bid, "sku": sku, "drug_name": name, "generic_name": gen, "batch_number": batch,
					"expiry_date": exp, "quantity": qty, "reorder_level": reorder, "mrp_inr": float64(mrp) / 100.0,
					"schedule_class": sched, "gst_percent": gst, "supplier_name": sup, "low_stock": qty <= reorder,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createBatch(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		SKU           string  `json:"sku"`
		DrugName      string  `json:"drug_name"`
		GenericName   string  `json:"generic_name"`
		BatchNumber   string  `json:"batch_number"`
		ExpiryDate    string  `json:"expiry_date"`
		Quantity      int     `json:"quantity"`
		ReorderLevel  int     `json:"reorder_level"`
		MRPINR        float64 `json:"mrp_inr"`
		ScheduleClass string  `json:"schedule_class"`
		SupplierName  string  `json:"supplier_name"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.ScheduleClass == "" {
		in.ScheduleClass = "OTC"
	}
	if in.ReorderLevel == 0 {
		in.ReorderLevel = 20
	}
	var bid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO pharmacy_batches (tenant_id, sku, drug_name, generic_name, batch_number, expiry_date, quantity, reorder_level, mrp_paise, schedule_class, supplier_name)
			VALUES ($1::uuid, $2, $3, $4, $5, $6::date, $7, $8, $9, $10, $11) RETURNING id
		`, id.TenantID, in.SKU, in.DrugName, in.GenericName, in.BatchNumber, in.ExpiryDate, in.Quantity, in.ReorderLevel, int64(in.MRPINR*100), in.ScheduleClass, in.SupplierName).Scan(&bid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create batch", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": bid})
}

func (h *handler) listIndents(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, ward_name, items, status, requested_by, created_at
			FROM pharmacy_indents WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var iid int64
			var ward, st, rb string
			var its json.RawMessage
			var ca time.Time
			if rows.Scan(&iid, &ward, &its, &st, &rb, &ca) == nil {
				items = append(items, map[string]any{"id": iid, "ward_name": ward, "items": its, "status": st, "requested_by": rb, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createIndent(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		WardName string          `json:"ward_name"`
		Items    json.RawMessage `json:"items"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	var iid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO pharmacy_indents (tenant_id, ward_name, items, requested_by)
			VALUES ($1::uuid, $2, $3, $4) RETURNING id
		`, id.TenantID, in.WardName, in.Items, id.Username).Scan(&iid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create indent", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": iid})
}

func (h *handler) listNarcotics(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, drug_name, prescribing_doctor, quantity_dispensed, dispensed_by, notes, dispensed_at
			FROM narcotics_register WHERE tenant_id = $1::uuid ORDER BY dispensed_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var nid int64
			var qty int
			var drug, doc, db, notes string
			var da time.Time
			if rows.Scan(&nid, &drug, &doc, &qty, &db, &notes, &da) == nil {
				items = append(items, map[string]any{"id": nid, "drug_name": drug, "prescribing_doctor": doc, "quantity_dispensed": qty, "dispensed_by": db, "notes": notes, "dispensed_at": da})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) recordNarcotic(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		DrugName          string `json:"drug_name"`
		PrescribingDoctor string `json:"prescribing_doctor"`
		QuantityDispensed int    `json:"quantity_dispensed"`
		Notes             string `json:"notes"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	var nid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO narcotics_register (tenant_id, drug_name, prescribing_doctor, quantity_dispensed, dispensed_by, notes)
			VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
		`, id.TenantID, in.DrugName, in.PrescribingDoctor, in.QuantityDispensed, id.Username, in.Notes).Scan(&nid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "record narcotic", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": nid})
}

func (h *handler) listPOs(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, po_number, vendor_name, total_paise, status, created_by, created_at
			FROM purchase_orders WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid, tot int64
			var pno, vname, st, cb string
			var ca time.Time
			if rows.Scan(&pid, &pno, &vname, &tot, &st, &cb, &ca) == nil {
				items = append(items, map[string]any{"id": pid, "po_number": pno, "vendor_name": vname, "total_inr": float64(tot) / 100.0, "status": st, "created_by": cb, "created_at": ca})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createPO(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		VendorName string          `json:"vendor_name"`
		Items      json.RawMessage `json:"items"`
		TotalINR   float64         `json:"total_inr"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	poNo := fmt.Sprintf("PO-%s", time.Now().Format("060102150405"))
	var pid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO purchase_orders (tenant_id, po_number, vendor_name, items, total_paise, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6) RETURNING id
		`, id.TenantID, poNo, in.VendorName, in.Items, int64(in.TotalINR*100), id.Username).Scan(&pid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create PO", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": pid, "po_number": poNo})
}
