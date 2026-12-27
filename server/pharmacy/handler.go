// Package pharmacy implements batch/expiry FIFO inventory, ward indents, narcotics register, and purchase orders.
package pharmacy

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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
	mux.HandleFunc("POST /api/pharmacy/dispense", h.dispenseFIFO)
	mux.HandleFunc("GET /api/pharmacy/batches/export.csv", h.exportBatchesCSV)
	mux.HandleFunc("POST /api/pharmacy/batches/import", h.importBatchesCSV)
	mux.HandleFunc("GET /api/pharmacy/indents", h.listIndents)
	mux.HandleFunc("POST /api/pharmacy/indents", h.createIndent)
	mux.HandleFunc("POST /api/pharmacy/indents/{id}/issue", h.issueIndent)
	mux.HandleFunc("GET /api/pharmacy/narcotics", h.listNarcotics)
	mux.HandleFunc("POST /api/pharmacy/narcotics", h.recordNarcotic)
	mux.HandleFunc("GET /api/pharmacy/purchase-orders", h.listPOs)
	mux.HandleFunc("POST /api/pharmacy/purchase-orders", h.createPO)
	mux.HandleFunc("POST /api/pharmacy/purchase-orders/{id}/status", h.updatePOStatus)
	h.registerOrderRoutes(mux)
	h.registerWave1ProRoutes(mux)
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

func (h *handler) exportBatchesCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT sku, drug_name, generic_name, batch_number, expiry_date::text, quantity, reorder_level, mrp_paise, schedule_class, supplier_name
			FROM pharmacy_batches WHERE tenant_id = $1::uuid ORDER BY expiry_date ASC LIMIT 2000
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sku, dn, gn, bn, exp, sc, sup string
			var qty, rl int
			var mrp int64
			if rows.Scan(&sku, &dn, &gn, &bn, &exp, &qty, &rl, &mrp, &sc, &sup) == nil {
				out = append(out, []string{sku, dn, gn, bn, exp, strconv.Itoa(qty), strconv.Itoa(rl), fmt.Sprintf("%.2f", float64(mrp)/100.0), sc, sup})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "pharmacy-batches.csv", []string{"SKU", "DrugName", "GenericName", "BatchNumber", "ExpiryDate", "Quantity", "ReorderLevel", "MRPINR", "ScheduleClass", "Supplier"}, out)
}

func (h *handler) importBatchesCSV(w http.ResponseWriter, r *http.Request) {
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
	records, err := csv.NewReader(f).ReadAll()
	if err != nil || len(records) < 2 {
		platform.WriteError(w, http.StatusBadRequest, "CSV must contain header row and at least one data row")
		return
	}
	imported, skipped := 0, 0
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		for _, rec := range records[1:] {
			if len(rec) < 6 {
				skipped++
				continue
			}
			sku, dn, bn, exp := strings.TrimSpace(rec[0]), strings.TrimSpace(rec[1]), strings.TrimSpace(rec[2]), strings.TrimSpace(rec[3])
			qty, _ := strconv.Atoi(strings.TrimSpace(rec[4]))
			mrp, _ := strconv.ParseFloat(strings.TrimSpace(rec[5]), 64)
			sc := "OTC"
			if len(rec) > 6 && strings.TrimSpace(rec[6]) != "" {
				sc = strings.TrimSpace(rec[6])
			}
			_, err := tx.Exec(r.Context(), `
				INSERT INTO pharmacy_batches (tenant_id, sku, drug_name, batch_number, expiry_date, quantity, mrp_paise, schedule_class)
				VALUES ($1::uuid, $2, $3, $4, $5::date, $6, $7, $8)
				ON CONFLICT (tenant_id, sku, batch_number) DO UPDATE SET quantity = pharmacy_batches.quantity + EXCLUDED.quantity
			`, id.TenantID, sku, dn, bn, exp, qty, int64(mrp*100), sc)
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

func (h *handler) dispenseFIFO(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		DrugName    string `json:"drug_name"`
		Quantity    int    `json:"quantity"`
		PatientName string `json:"patient_name"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.Quantity <= 0 || in.DrugName == "" {
		platform.WriteError(w, http.StatusBadRequest, "drug_name and positive quantity required")
		return
	}
	var batchID, mrp int64
	var batchNo, sched string
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			SELECT id, batch_number, mrp_paise, schedule_class
			FROM pharmacy_batches
			WHERE tenant_id = $1::uuid AND LOWER(drug_name) LIKE '%' || LOWER($2) || '%' AND quantity >= $3
			ORDER BY expiry_date ASC LIMIT 1
		`, id.TenantID, in.DrugName, in.Quantity).Scan(&batchID, &batchNo, &mrp, &sched); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE pharmacy_batches SET quantity = quantity - $2 WHERE id = $1`, batchID, in.Quantity); err != nil {
			return err
		}
		if sched == "X_Narcotic" || sched == "H1" {
			_, _ = tx.Exec(r.Context(), `
				INSERT INTO narcotics_register (tenant_id, batch_id, drug_name, prescribing_doctor, quantity_dispensed, dispensed_by, notes)
				VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
			`, id.TenantID, batchID, in.DrugName, id.Username, in.Quantity, id.Username, "FIFO POS dispense for "+in.PatientName)
		}
		return nil
	})
	if err != nil {
		platform.WriteError(w, http.StatusConflict, "insufficient FIFO stock for "+in.DrugName)
		return
	}
	totalINR := float64(mrp*int64(in.Quantity)) / 100.0
	platform.WriteJSON(w, http.StatusOK, map[string]any{"batch_id": batchID, "batch_number": batchNo, "schedule_class": sched, "quantity": in.Quantity, "total_inr": totalINR})
}

func (h *handler) issueIndent(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	iid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid indent id")
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE pharmacy_indents SET status = 'Issued', issued_by = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, iid, id.Username)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": iid, "status": "Issued"})
}

func (h *handler) updatePOStatus(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	pid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid po id")
		return
	}
	var in struct {
		Status string `json:"status"` // Approved | Received | Cancelled
	}
	if !platform.DecodeJSON(w, r, 4<<10, &in) {
		return
	}
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `UPDATE purchase_orders SET status = $3 WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, pid, in.Status)
		return err
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": pid, "status": in.Status})
}
