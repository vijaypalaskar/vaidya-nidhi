// Package finance implements double-entry immutable ledger, invoices, Razorpay Route split settlements, TPA/MJPJAY, and Tally/Zoho exports.
package finance

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type handler struct{ *platform.App }

// RegisterRoutes mounts finance, Razorpay Route, and Tally/Zoho export endpoints.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/finance/invoices", h.listInvoices)
	mux.HandleFunc("GET /api/finance/invoices/export.csv", h.exportInvoicesCSV)
	mux.HandleFunc("POST /api/finance/invoices", h.createInvoice)
	mux.HandleFunc("POST /api/finance/invoices/{id}/pay-manual", h.payManual)
	mux.HandleFunc("PATCH /api/finance/invoices/{id}/claim-stage", h.updateClaimStage)
	mux.HandleFunc("GET /api/finance/ledger", h.listLedger)
	mux.HandleFunc("POST /api/finance/razorpay/create-order", h.createRazorpayOrder)
	mux.HandleFunc("POST /api/finance/razorpay/verify", h.verifyRazorpayPayment)
	mux.HandleFunc("POST /api/webhooks/razorpay", h.razorpayWebhook)
	mux.HandleFunc("GET /api/finance/doctor-payouts", h.doctorPayouts)
	mux.HandleFunc("GET /api/finance/tally.xml", h.tallyXML)
	mux.HandleFunc("GET /api/finance/zoho.csv", h.zohoCSV)
}

func (h *handler) listInvoices(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT i.id, i.invoice_number, COALESCE(p.full_name,'Walk-in'), i.department, i.total_paise, i.paid_paise,
			       i.payer_type, i.tpa_name, i.tpa_status, i.doctor_username, i.doctor_share_paise, i.status, i.created_at,
			       i.patient_share_paise, i.payer_share_paise, i.claim_stage, i.preauth_no, i.claim_notes
			FROM invoices i LEFT JOIN patients p ON p.id = i.patient_id
			WHERE i.tenant_id = $1::uuid ORDER BY i.created_at DESC LIMIT 200
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var iid, tot, paid, dshare, patShare, payerShare int64
			var invNo, pname, dept, payer, tpa, tpaSt, doc, st, cStage, preAuth, cNotes string
			var ca time.Time
			if rows.Scan(&iid, &invNo, &pname, &dept, &tot, &paid, &payer, &tpa, &tpaSt, &doc, &dshare, &st, &ca, &patShare, &payerShare, &cStage, &preAuth, &cNotes) == nil {
				items = append(items, map[string]any{
					"id": iid, "invoice_number": invNo, "patient_name": pname, "department": dept,
					"total_inr": float64(tot) / 100.0, "paid_inr": float64(paid) / 100.0,
					"balance_inr": float64(tot-paid) / 100.0, "payer_type": payer, "tpa_name": tpa,
					"tpa_status": tpaSt, "doctor_username": doc, "doctor_share_inr": float64(dshare) / 100.0,
					"patient_share_inr": float64(patShare) / 100.0, "payer_share_inr": float64(payerShare) / 100.0,
					"claim_stage": cStage, "preauth_no": preAuth, "claim_notes": cNotes,
					"status": st, "created_at": ca,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createInvoice(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientID       int64           `json:"patient_id"`
		Department      string          `json:"department"`
		LineItems       json.RawMessage `json:"line_items"`
		SubtotalINR     float64         `json:"subtotal_inr"`
		GSTINR          float64         `json:"gst_inr"`
		DiscountINR     float64         `json:"discount_inr"`
		PayerType       string          `json:"payer_type"`
		TPAName         string          `json:"tpa_name"`
		PatientShareINR float64         `json:"patient_share_inr"`
		PayerShareINR   float64         `json:"payer_share_inr"`
		DoctorUsername  string          `json:"doctor_username"`
		DoctorSharePct  float64         `json:"doctor_share_pct"`
	}
	if !platform.DecodeJSON(w, r, 64<<10, &in) {
		return
	}
	if in.Department == "" {
		in.Department = "OPD"
	}
	if in.PayerType == "" {
		in.PayerType = "Self"
	}
	sub := int64(math.Round(in.SubtotalINR * 100))
	gst := int64(math.Round(in.GSTINR * 100))
	disc := int64(math.Round(in.DiscountINR * 100))
	tot := sub + gst - disc
	if tot < 0 {
		tot = 0
	}
	patShare := int64(math.Round(in.PatientShareINR * 100))
	payerShare := int64(math.Round(in.PayerShareINR * 100))
	if patShare == 0 && payerShare == 0 {
		if in.PayerType == "TPA" || in.PayerType == "MJPJAY" {
			payerShare = tot
		} else {
			patShare = tot
		}
	}
	claimStage := "None"
	if in.PayerType == "TPA" || in.PayerType == "MJPJAY" || in.PayerType == "Split" {
		claimStage = "PreAuth"
	}
	docShare := int64(math.Round(float64(sub) * (in.DoctorSharePct / 100.0)))
	invNo := fmt.Sprintf("INV-%s", time.Now().Format("060102150405"))
	var iid int64
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO invoices (tenant_id, invoice_number, patient_id, department, line_items, subtotal_paise, gst_paise, discount_paise, total_paise, payer_type, tpa_name, doctor_username, doctor_share_paise, patient_share_paise, payer_share_paise, claim_stage, created_by)
			VALUES ($1::uuid, $2, NULLIF($3,0), $4, COALESCE($5,'[]'::jsonb), $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
			RETURNING id
		`, id.TenantID, invNo, in.PatientID, in.Department, in.LineItems, sub, gst, disc, tot, in.PayerType, in.TPAName, in.DoctorUsername, docShare, patShare, payerShare, claimStage, id.Username).Scan(&iid); err != nil {
			return err
		}
		// Double-entry immutable ledger posting
		_, err := tx.Exec(r.Context(), `
			INSERT INTO ledger_entries (tenant_id, voucher_no, account_code, account_name, entry_type, amount_paise, reference_type, reference_id, narration, posted_by)
			VALUES
				($1::uuid, $2, '1200', 'Accounts Receivable - Patients', 'DEBIT', $3, 'INVOICE', $4, $5, $6),
				($1::uuid, $2, '4100', 'Hospital Service Revenue', 'CREDIT', $3, 'INVOICE', $4, $5, $6)
		`, id.TenantID, invNo, tot, fmt.Sprintf("%d", iid), "Invoice "+invNo+" ("+in.Department+")", id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "create invoice", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{"id": iid, "invoice_number": invNo, "total_inr": float64(tot) / 100.0})
}

func (h *handler) payManual(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	invID, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	var in struct {
		AmountINR float64 `json:"amount_inr"`
		Mode      string  `json:"mode"` // Cash | UPI | Card | TPA
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	if in.AmountINR <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "amount_inr must be positive")
		return
	}
	if in.Mode == "" {
		in.Mode = "Cash"
	}
	amtPaise := int64(math.Round(in.AmountINR * 100))
	vno := fmt.Sprintf("RCP-%s", time.Now().Format("060102150405"))
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `
			UPDATE invoices
			SET paid_paise = LEAST(total_paise, paid_paise + $3),
			    status = CASE WHEN paid_paise + $3 >= total_paise THEN 'Paid' ELSE 'PartiallyPaid' END
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, invID, amtPaise); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `
			INSERT INTO ledger_entries (tenant_id, voucher_no, account_code, account_name, entry_type, amount_paise, reference_type, reference_id, narration, posted_by)
			VALUES
				($1::uuid, $2, '1000', $3, 'DEBIT', $4, 'RECEIPT', $5, $6, $7),
				($1::uuid, $2, '1200', 'Accounts Receivable - Patients', 'CREDIT', $4, 'RECEIPT', $5, $6, $7)
		`, id.TenantID, vno, "Collection - "+in.Mode, amtPaise, fmt.Sprintf("%d", invID), "Manual "+in.Mode+" receipt "+vno, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "manual payment", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"receipt_no": vno, "amount_inr": in.AmountINR, "mode": in.Mode})
}

func (h *handler) updateClaimStage(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	invID, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	var in struct {
		ClaimStage      string  `json:"claim_stage"` // None | PreAuth | Query | Approved | Settled | Rejected
		PreAuthNo       string  `json:"preauth_no"`
		ClaimNotes      string  `json:"claim_notes"`
		TPAName         string  `json:"tpa_name"`
		PatientShareINR float64 `json:"patient_share_inr"`
		PayerShareINR   float64 `json:"payer_share_inr"`
	}
	if !platform.DecodeJSON(w, r, 16<<10, &in) {
		return
	}
	allowed := map[string]bool{"None": true, "PreAuth": true, "Query": true, "Approved": true, "Settled": true, "Rejected": true}
	if !allowed[in.ClaimStage] {
		platform.WriteError(w, http.StatusBadRequest, "invalid claim_stage")
		return
	}
	patShare := int64(math.Round(in.PatientShareINR * 100))
	payerShare := int64(math.Round(in.PayerShareINR * 100))
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var tot, paid int64
		if err := tx.QueryRow(r.Context(), `
			UPDATE invoices
			SET claim_stage = $3,
			    tpa_status = $3,
			    preauth_no = COALESCE(NULLIF($4,''), preauth_no),
			    claim_notes = COALESCE(NULLIF($5,''), claim_notes),
			    tpa_name = COALESCE(NULLIF($6,''), tpa_name),
			    patient_share_paise = CASE WHEN $7 > 0 OR $8 > 0 THEN $7 ELSE patient_share_paise END,
			    payer_share_paise = CASE WHEN $7 > 0 OR $8 > 0 THEN $8 ELSE payer_share_paise END
			WHERE tenant_id = $1::uuid AND id = $2
			RETURNING total_paise, paid_paise
		`, id.TenantID, invID, in.ClaimStage, in.PreAuthNo, in.ClaimNotes, in.TPAName, patShare, payerShare).Scan(&tot, &paid); err != nil {
			return err
		}
		if in.ClaimStage == "Settled" && tot > paid {
			rem := tot - paid
			if payerShare > 0 && payerShare < rem {
				rem = payerShare
			}
			vno := fmt.Sprintf("TPA-%s", time.Now().Format("060102150405"))
			_, _ = tx.Exec(r.Context(), `
				UPDATE invoices SET paid_paise = LEAST(total_paise, paid_paise + $3),
				    status = CASE WHEN paid_paise + $3 >= total_paise THEN 'Paid' ELSE 'PartiallyPaid' END
				WHERE tenant_id = $1::uuid AND id = $2
			`, id.TenantID, invID, rem)
			_, _ = tx.Exec(r.Context(), `
				INSERT INTO ledger_entries (tenant_id, voucher_no, account_code, account_name, entry_type, amount_paise, reference_type, reference_id, narration, posted_by)
				VALUES
					($1::uuid, $2, '1015', 'Bank - TPA/MJPJAY Settlement', 'DEBIT', $3, 'CLAIM', $4, 'Claim settled', $5),
					($1::uuid, $2, '1200', 'Accounts Receivable - Patients', 'CREDIT', $3, 'CLAIM', $4, 'Claim settled', $5)
			`, id.TenantID, vno, rem, fmt.Sprintf("%d", invID), id.Username)
		}
		return nil
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "update claim stage", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"id": invID, "claim_stage": in.ClaimStage})
}

func (h *handler) listLedger(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, voucher_no, account_code, account_name, entry_type, amount_paise, narration, posted_by, posted_at
			FROM ledger_entries WHERE tenant_id = $1::uuid ORDER BY posted_at DESC, id DESC LIMIT 200
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lid, amt int64
			var vno, acode, aname, etype, narr, pb string
			var pa time.Time
			if rows.Scan(&lid, &vno, &acode, &aname, &etype, &amt, &narr, &pb, &pa) == nil {
				items = append(items, map[string]any{
					"id": lid, "voucher_no": vno, "account_code": acode, "account_name": aname,
					"entry_type": etype, "amount_inr": float64(amt) / 100.0, "narration": narr, "posted_by": pb, "posted_at": pa,
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) createRazorpayOrder(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	keyID := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID"))
	keySecret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
	if keyID == "" || keySecret == "" {
		platform.WriteError(w, http.StatusServiceUnavailable, "Razorpay credentials are not configured in .env")
		return
	}
	var in struct {
		InvoiceID int64 `json:"invoice_id"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	var total, paid int64
	var routeAcc string
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		if err := tx.QueryRow(r.Context(), `SELECT total_paise, paid_paise FROM invoices WHERE tenant_id = $1::uuid AND id = $2`, id.TenantID, in.InvoiceID).Scan(&total, &paid); err != nil {
			return err
		}
		_ = tx.QueryRow(r.Context(), `SELECT razorpay_account_id FROM tenants WHERE id = $1::uuid`, id.TenantID).Scan(&routeAcc)
		return nil
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "invoice not found")
		return
	}
	duePaise := total - paid
	if duePaise <= 0 {
		platform.WriteError(w, http.StatusBadRequest, "invoice is already paid")
		return
	}
	payload := map[string]any{
		"amount":   duePaise,
		"currency": "INR",
		"receipt":  fmt.Sprintf("vn_inv_%d", in.InvoiceID),
	}
	// Razorpay Route direct bank split settlement (98% to hospital linked account if configured)
	var transferPaise int64
	if strings.EqualFold(os.Getenv("RAZORPAY_ROUTE_ENABLED"), "true") && strings.HasPrefix(routeAcc, "acc_") {
		transferPaise = int64(math.Round(float64(duePaise) * 0.98))
		payload["transfers"] = []map[string]any{{
			"account":  routeAcc,
			"amount":   transferPaise,
			"currency": "INR",
			"on_hold":  0,
		}}
	}
	raw, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, "https://api.razorpay.com/v1/orders", bytes.NewReader(raw))
	req.SetBasicAuth(keyID, keySecret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		platform.WriteError(w, http.StatusBadGateway, "could not reach Razorpay API")
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		platform.WriteError(w, http.StatusBadGateway, "Razorpay order creation failed: "+string(body))
		return
	}
	var rpOrder struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(body, &rpOrder)
	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO razorpay_orders (order_id, tenant_id, invoice_id, amount_paise, route_account_id, route_transfer_paise)
		VALUES ($1, $2::uuid, $3, $4, $5, $6)
	`, rpOrder.ID, id.TenantID, in.InvoiceID, duePaise, routeAcc, transferPaise)
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"order_id": rpOrder.ID, "amount_paise": duePaise, "currency": "INR", "key_id": keyID, "route_account_id": routeAcc,
	})
}

func (h *handler) verifyRazorpayPayment(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	secret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
	if secret == "" {
		platform.WriteError(w, http.StatusServiceUnavailable, "Razorpay secret not configured")
		return
	}
	var in struct {
		OrderID   string `json:"razorpay_order_id"`
		PaymentID string `json:"razorpay_payment_id"`
		Signature string `json:"razorpay_signature"`
	}
	if !platform.DecodeJSON(w, r, 8<<10, &in) {
		return
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(in.OrderID + "|" + in.PaymentID))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(in.Signature)) {
		platform.WriteError(w, http.StatusBadRequest, "invalid Razorpay payment signature")
		return
	}
	err := platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		var invID, amt int64
		if err := tx.QueryRow(r.Context(), `
			UPDATE razorpay_orders SET status = 'Paid', payment_id = $3, updated_at = NOW()
			WHERE tenant_id = $1::uuid AND order_id = $2 RETURNING COALESCE(invoice_id, 0), amount_paise
		`, id.TenantID, in.OrderID, in.PaymentID).Scan(&invID, &amt); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `
			UPDATE invoices SET paid_paise = paid_paise + $3,
			    status = CASE WHEN paid_paise + $3 >= total_paise THEN 'Paid' ELSE 'PartiallyPaid' END
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, invID, amt)
		if err != nil {
			return err
		}
		_, err = tx.Exec(r.Context(), `
			INSERT INTO ledger_entries (tenant_id, voucher_no, account_code, account_name, entry_type, amount_paise, reference_type, reference_id, narration, posted_by)
			VALUES
				($1::uuid, $2, '1010', 'Bank - Razorpay Route', 'DEBIT', $3, 'RAZORPAY', $2, 'Online payment received', $4),
				($1::uuid, $2, '1200', 'Accounts Receivable - Patients', 'CREDIT', $3, 'RAZORPAY', $2, 'Online payment received', $4)
		`, id.TenantID, in.PaymentID, amt, id.Username)
		return err
	})
	if err != nil {
		platform.DatabaseError(h.Logger, w, "verify razorpay", err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"verified": true, "payment_id": in.PaymentID})
}

func (h *handler) razorpayWebhook(w http.ResponseWriter, r *http.Request) {
	secret := strings.TrimSpace(os.Getenv("RAZORPAY_WEBHOOK_SECRET"))
	if secret == "" {
		platform.WriteError(w, http.StatusServiceUnavailable, "RAZORPAY_WEBHOOK_SECRET is not configured")
		return
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	sig := r.Header.Get("X-Razorpay-Signature")
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	if !hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(sig)) {
		platform.WriteError(w, http.StatusUnauthorized, "invalid webhook signature")
		return
	}
	var evt struct {
		Event   string `json:"event"`
		Payload struct {
			Payment struct {
				Entity struct {
					ID      string `json:"id"`
					OrderID string `json:"order_id"`
					Amount  int64  `json:"amount"`
				} `json:"entity"`
			} `json:"payment"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(body, &evt); err == nil && evt.Payload.Payment.Entity.OrderID != "" {
		orderID := evt.Payload.Payment.Entity.OrderID
		payID := evt.Payload.Payment.Entity.ID
		amt := evt.Payload.Payment.Entity.Amount
		switch evt.Event {
		case "payment.captured":
			var tenantID string
			var invID int64
			err := h.Pool.QueryRow(r.Context(), `
				UPDATE razorpay_orders SET status = 'Paid', payment_id = $2, updated_at = NOW()
				WHERE order_id = $1 AND status <> 'Paid'
				RETURNING tenant_id::text, COALESCE(invoice_id, 0)
			`, orderID, payID).Scan(&tenantID, &invID)
			if err == nil && tenantID != "" && invID > 0 {
				_ = platform.WithTenantTx(r.Context(), h.Pool, tenantID, func(tx pgx.Tx) error {
					_, _ = tx.Exec(r.Context(), `
						UPDATE invoices SET paid_paise = LEAST(total_paise, paid_paise + $3),
						    status = CASE WHEN paid_paise + $3 >= total_paise THEN 'Paid' ELSE 'PartiallyPaid' END
						WHERE tenant_id = $1::uuid AND id = $2
					`, tenantID, invID, amt)
					_, _ = tx.Exec(r.Context(), `
						INSERT INTO ledger_entries (tenant_id, voucher_no, account_code, account_name, entry_type, amount_paise, reference_type, reference_id, narration, posted_by)
						VALUES
							($1::uuid, $2, '1010', 'Bank - Razorpay Route Webhook', 'DEBIT', $3, 'RAZORPAY_WH', $2, 'Webhook captured', 'razorpay-webhook'),
							($1::uuid, $2, '1200', 'Accounts Receivable - Patients', 'CREDIT', $3, 'RAZORPAY_WH', $2, 'Webhook captured', 'razorpay-webhook')
					`, tenantID, payID, amt)
					return nil
				})
			}
		case "payment.failed":
			_, _ = h.Pool.Exec(r.Context(), `UPDATE razorpay_orders SET status = 'Failed', updated_at = NOW() WHERE order_id = $1 AND status = 'Created'`, orderID)
		}
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{"received": true, "event": evt.Event})
}

func (h *handler) doctorPayouts(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT doctor_username, COUNT(*), COALESCE(SUM(total_paise),0), COALESCE(SUM(doctor_share_paise),0)
			FROM invoices WHERE tenant_id = $1::uuid AND doctor_username <> ''
			GROUP BY doctor_username ORDER BY SUM(doctor_share_paise) DESC
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var doc string
			var cnt, tot, share int64
			if rows.Scan(&doc, &cnt, &tot, &share) == nil {
				out = append(out, map[string]any{"doctor_username": doc, "invoice_count": cnt, "billed_inr": float64(tot) / 100.0, "payout_inr": float64(share) / 100.0})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, out)
}

func (h *handler) tallyXML(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var buf strings.Builder
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?><ENVELOPE><HEADER><TALLYREQUEST>Import Data</TALLYREQUEST></HEADER><BODY><IMPORTDATA><REQUESTDATA>`)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT voucher_no, account_name, entry_type, amount_paise, narration FROM ledger_entries WHERE tenant_id = $1::uuid ORDER BY id DESC LIMIT 500`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var vno, aname, et, narr string
			var amt int64
			if rows.Scan(&vno, &aname, &et, &amt, &narr) == nil {
				sign := "-"
				if et == "CREDIT" {
					sign = ""
				}
				fmt.Fprintf(&buf, `<TALLYMESSAGE><VOUCHER VCHTYPE="Journal"><VOUCHERNUMBER>%s</VOUCHERNUMBER><NARRATION>%s</NARRATION><ALLLEDGERENTRIES.LIST><LEDGERNAME>%s</LEDGERNAME><AMOUNT>%s%.2f</AMOUNT></ALLLEDGERENTRIES.LIST></VOUCHER></TALLYMESSAGE>`,
					vno, narr, aname, sign, float64(amt)/100.0)
			}
		}
		return nil
	})
	buf.WriteString(`</REQUESTDATA></IMPORTDATA></BODY></ENVELOPE>`)
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="vaidyanidhi-tally.xml"`)
	_, _ = w.Write([]byte(buf.String()))
}

func (h *handler) zohoCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="vaidyanidhi-zoho-books.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"VoucherNo", "AccountCode", "AccountName", "EntryType", "AmountINR", "Narration", "PostedBy"})
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `SELECT voucher_no, account_code, account_name, entry_type, amount_paise, narration, posted_by FROM ledger_entries WHERE tenant_id = $1::uuid ORDER BY id DESC LIMIT 500`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var vno, ac, an, et, narr, pb string
			var amt int64
			if rows.Scan(&vno, &ac, &an, &et, &amt, &narr, &pb) == nil {
				_ = cw.Write([]string{platform.CSVSafe(vno), platform.CSVSafe(ac), platform.CSVSafe(an), et, fmt.Sprintf("%.2f", float64(amt)/100.0), platform.CSVSafe(narr), platform.CSVSafe(pb)})
			}
		}
		return nil
	})
	cw.Flush()
}

func (h *handler) exportInvoicesCSV(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	out := make([][]string, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT i.invoice_number, COALESCE(p.full_name,'Walk-in'), i.department, i.payer_type, i.tpa_name,
			       i.total_paise, i.paid_paise, i.doctor_username, i.doctor_share_paise, i.status
			FROM invoices i LEFT JOIN patients p ON p.id = i.patient_id
			WHERE i.tenant_id = $1::uuid ORDER BY i.created_at DESC LIMIT 2000
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var invNo, pn, dept, payer, tpa, doc, st string
			var tot, paid, ds int64
			if rows.Scan(&invNo, &pn, &dept, &payer, &tpa, &tot, &paid, &doc, &ds, &st) == nil {
				out = append(out, []string{invNo, pn, dept, payer, tpa, fmt.Sprintf("%.2f", float64(tot)/100.0), fmt.Sprintf("%.2f", float64(paid)/100.0), fmt.Sprintf("%.2f", float64(tot-paid)/100.0), doc, fmt.Sprintf("%.2f", float64(ds)/100.0), st})
			}
		}
		return nil
	})
	platform.WriteCSV(w, "invoices.csv", []string{"InvoiceNo", "Patient", "Department", "Payer", "TPA", "TotalINR", "PaidINR", "BalanceINR", "Doctor", "DoctorShareINR", "Status"}, out)
}
