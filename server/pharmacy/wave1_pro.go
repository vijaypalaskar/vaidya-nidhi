package pharmacy

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func (h *handler) registerWave1ProRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/pharmacy/grn", h.listGRN)
	mux.HandleFunc("POST /api/pharmacy/grn", h.createGRN)
	mux.HandleFunc("GET /api/pharmacy/returns", h.listReturns)
	mux.HandleFunc("POST /api/pharmacy/returns", h.createReturn)
	mux.HandleFunc("GET /api/pharmacy/transfers", h.listTransfers)
	mux.HandleFunc("POST /api/pharmacy/transfers", h.createTransfer)
	mux.HandleFunc("GET /api/pharmacy/gst-summary", h.gstSummary)
	mux.HandleFunc("GET /api/pharmacy/substitutes", h.findSubstitutes)
	mux.HandleFunc("GET /api/pharmacy/near-expiry", h.nearExpiry)
}

func (h *handler) listGRN(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, grn_no, vendor_name, invoice_no, drug_name, generic_name, batch_number, expiry_date::text, qty, free_qty, ptr_paise, mrp_paise, gst_percent::float8, total_paise FROM pharmacy_grn WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 150`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var gid, ptr, mrp, tot int64
			var qty, fq int
			var gst float64
			var gno, vn, ino, dn, gn, bn, exp string
			if rows.Scan(&gid, &gno, &vn, &ino, &dn, &gn, &bn, &exp, &qty, &fq, &ptr, &mrp, &gst, &tot) == nil {
				out = append(out, map[string]any{"id": gid, "grn_no": gno, "vendor_name": vn, "invoice_no": ino, "drug_name": dn, "generic_name": gn, "batch_number": bn, "expiry_date": exp, "qty": qty, "free_qty": fq, "ptr_inr": float64(ptr) / 100.0, "mrp_inr": float64(mrp) / 100.0, "gst_percent": gst, "total_inr": float64(tot) / 100.0})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createGRN(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		VendorName  string  `json:"vendor_name"`
		InvoiceNo   string  `json:"invoice_no"`
		DrugName    string  `json:"drug_name"`
		GenericName string  `json:"generic_name"`
		BatchNumber string  `json:"batch_number"`
		ExpiryDate  string  `json:"expiry_date"`
		Qty         int     `json:"qty"`
		FreeQty     int     `json:"free_qty"`
		PTRINR      float64 `json:"ptr_inr"`
		MRPINR      float64 `json:"mrp_inr"`
		GSTPercent  float64 `json:"gst_percent"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	if in.GSTPercent == 0 {
		in.GSTPercent = 12
	}
	base := float64(in.Qty) * in.PTRINR
	tot := base + (base * in.GSTPercent / 100.0)
	gno := fmt.Sprintf("GRN-%d", len(in.BatchNumber)+in.Qty*7)
	var gid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO pharmacy_grn (tenant_id, grn_no, vendor_name, invoice_no, drug_name, generic_name, batch_number, expiry_date, qty, free_qty, ptr_paise, mrp_paise, gst_percent, total_paise, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8::date, $9, $10, $11, $12, $13, $14, $15) RETURNING id
		`, id.TenantID, gno, in.VendorName, in.InvoiceNo, in.DrugName, in.GenericName, in.BatchNumber, in.ExpiryDate, in.Qty, in.FreeQty, int64(math.Round(in.PTRINR*100)), int64(math.Round(in.MRPINR*100)), in.GSTPercent, int64(math.Round(tot*100)), id.Username).Scan(&gid); err != nil {
			return err
		}
		sku := "GRN-" + strings.ToUpper(strings.ReplaceAll(in.DrugName, " ", ""))
		if len(sku) > 16 {
			sku = sku[:16]
		}
		_, _ = tx.Exec(r.Context(), `
			INSERT INTO pharmacy_batches (tenant_id, sku, drug_name, generic_name, batch_number, expiry_date, quantity, mrp_paise, gst_percent, supplier_name)
			VALUES ($1::uuid, $2, $3, $4, $5, $6::date, $7, $8, $9, $10)
			ON CONFLICT (tenant_id, sku, batch_number) DO UPDATE SET quantity = pharmacy_batches.quantity + EXCLUDED.quantity
		`, id.TenantID, sku, in.DrugName, in.GenericName, in.BatchNumber, in.ExpiryDate, in.Qty+in.FreeQty, int64(math.Round(in.MRPINR*100)), in.GSTPercent, in.VendorName)
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create grn", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": gid, "grn_no": gno, "added_stock": in.Qty + in.FreeQty})
}

func (h *handler) listReturns(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, return_no, patient_name, drug_name, batch_number, qty, refund_paise, restocked, reason FROM pharmacy_returns WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rid, ref int64
			var qty int
			var rest bool
			var rno, pn, dn, bn, rs string
			if rows.Scan(&rid, &rno, &pn, &dn, &bn, &qty, &ref, &rest, &rs) == nil {
				out = append(out, map[string]any{"id": rid, "return_no": rno, "patient_name": pn, "drug_name": dn, "batch_number": bn, "qty": qty, "refund_inr": float64(ref) / 100.0, "restocked": rest, "reason": rs})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createReturn(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName string  `json:"patient_name"`
		DrugName    string  `json:"drug_name"`
		BatchNumber string  `json:"batch_number"`
		Qty         int     `json:"qty"`
		RefundINR   float64 `json:"refund_inr"`
		Restock     bool    `json:"restock"`
		Reason      string  `json:"reason"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	rno := fmt.Sprintf("CN-%s-%d", strings.ToUpper(in.PatientName[:min(3, len(in.PatientName))]), in.Qty)
	var rid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO pharmacy_returns (tenant_id, return_no, patient_name, drug_name, batch_number, qty, refund_paise, restocked, reason, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id
		`, id.TenantID, rno, in.PatientName, in.DrugName, in.BatchNumber, in.Qty, int64(math.Round(in.RefundINR*100)), in.Restock, in.Reason, id.Username).Scan(&rid); err != nil {
			return err
		}
		if in.Restock && in.BatchNumber != "" {
			_, _ = tx.Exec(r.Context(), `UPDATE pharmacy_batches SET quantity = quantity + $3 WHERE tenant_id = $1::uuid AND batch_number = $2`, id.TenantID, in.BatchNumber, in.Qty)
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create return", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": rid, "return_no": rno})
}

func (h *handler) listTransfers(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT id, transfer_no, from_store, to_store, drug_name, batch_number, qty, status FROM pharmacy_stock_transfers WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 100`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var tid int64
			var qty int
			var tno, fs, ts, dn, bn, st string
			if rows.Scan(&tid, &tno, &fs, &ts, &dn, &bn, &qty, &st) == nil {
				out = append(out, map[string]any{"id": tid, "transfer_no": tno, "from_store": fs, "to_store": ts, "drug_name": dn, "batch_number": bn, "qty": qty, "status": st})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) createTransfer(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		FromStore   string `json:"from_store"`
		ToStore     string `json:"to_store"`
		DrugName    string `json:"drug_name"`
		BatchNumber string `json:"batch_number"`
		Qty         int    `json:"qty"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	tno := fmt.Sprintf("TRF-%d", in.Qty*13)
	var tid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO pharmacy_stock_transfers (tenant_id, transfer_no, from_store, to_store, drug_name, batch_number, qty, created_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8) RETURNING id
		`, id.TenantID, tno, in.FromStore, in.ToStore, in.DrugName, in.BatchNumber, in.Qty, id.Username).Scan(&tid)
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create transfer", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": tid, "transfer_no": tno})
}

func (h *handler) gstSummary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var salesPaise, returnsPaise, purchasePaise int64
	var purchaseGST float64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0) FROM pharmacy_orders WHERE tenant_id = $1::uuid AND status = 'Dispensed'`, id.TenantID).Scan(&salesPaise)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(refund_paise),0) FROM pharmacy_returns WHERE tenant_id = $1::uuid`, id.TenantID).Scan(&returnsPaise)
		_ = tx.QueryRow(r.Context(), `SELECT COALESCE(SUM(total_paise),0), COALESCE(SUM((qty * ptr_paise) * gst_percent / 100.0),0) FROM pharmacy_grn WHERE tenant_id = $1::uuid`, id.TenantID).Scan(&purchasePaise, &purchaseGST)
		return nil
	})
	salesGST := float64(salesPaise-returnsPaise) / 100.0 * 0.12
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"sales_inr":        float64(salesPaise) / 100.0,
		"returns_inr":      float64(returnsPaise) / 100.0,
		"est_output_gst":   math.Round(salesGST*100) / 100,
		"purchases_inr":    float64(purchasePaise) / 100.0,
		"input_gst_credit": math.Round(purchaseGST) / 100,
	})
}

func (h *handler) findSubstitutes(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT drug_name, generic_name, batch_number, quantity, mrp_paise, expiry_date::text
			FROM pharmacy_batches
			WHERE tenant_id = $1::uuid AND quantity > 0 AND (LOWER(drug_name) LIKE '%' || LOWER($2) || '%' OR LOWER(generic_name) LIKE '%' || LOWER($2) || '%')
			ORDER BY mrp_paise ASC LIMIT 25
		`, id.TenantID, q)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var dn, gn, bn, exp string
			var qty int
			var mrp int64
			if rows.Scan(&dn, &gn, &bn, &qty, &mrp, &exp) == nil {
				out = append(out, map[string]any{"drug_name": dn, "generic_name": gn, "batch_number": bn, "quantity": qty, "mrp_inr": float64(mrp) / 100.0, "expiry_date": exp})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) nearExpiry(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	if days <= 0 {
		days = 90
	}
	out := make([]map[string]any, 0)
	var riskPaise int64
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, drug_name, batch_number, expiry_date::text, quantity, mrp_paise
			FROM pharmacy_batches
			WHERE tenant_id = $1::uuid AND quantity > 0 AND expiry_date <= CURRENT_DATE + ($2 * INTERVAL '1 day')
			ORDER BY expiry_date ASC LIMIT 100
		`, id.TenantID, days)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var bid, mrp int64
			var qty int
			var dn, bn, exp string
			if rows.Scan(&bid, &dn, &bn, &exp, &qty, &mrp) == nil {
				riskPaise += int64(qty) * mrp
				out = append(out, map[string]any{"id": bid, "drug_name": dn, "batch_number": bn, "expiry_date": exp, "quantity": qty, "value_at_risk_inr": float64(int64(qty)*mrp) / 100.0})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, map[string]any{"days": days, "total_value_at_risk_inr": float64(riskPaise) / 100.0, "batches": out})
}
