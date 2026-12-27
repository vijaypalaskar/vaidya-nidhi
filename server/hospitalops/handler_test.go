package hospitalops

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func TestVoucherValidation(t *testing.T) {
	h := &handler{App: &platform.App{}}

	req := httptest.NewRequest(http.MethodPost, "/api/ops/vouchers", bytes.NewBufferString(`{"vendor_name":"ABC","amount_inr":-50}`))
	rec := httptest.NewRecorder()
	h.createVoucher(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative amount, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/ops/vouchers/12/decide", bytes.NewBufferString(`{"decision":"Invalid"}`))
	req.SetPathValue("id", "12")
	rec = httptest.NewRecorder()
	h.decideVoucher(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid decision, got %d", rec.Code)
	}
}
