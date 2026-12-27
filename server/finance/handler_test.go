package finance

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func TestRazorpayWebhookSignatureGuard(t *testing.T) {
	h := &handler{App: &platform.App{}}

	// Missing secret must fail closed (503).
	t.Setenv("RAZORPAY_WEBHOOK_SECRET", "")
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/razorpay", bytes.NewBufferString(`{"event":"payment.captured"}`))
	rec := httptest.NewRecorder()
	h.razorpayWebhook(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when secret missing, got %d", rec.Code)
	}

	// Invalid signature must return 401.
	t.Setenv("RAZORPAY_WEBHOOK_SECRET", "test_secret_123")
	body := []byte(`{"event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_1","order_id":"","amount":1000}}}}`)
	req = httptest.NewRequest(http.MethodPost, "/api/webhooks/razorpay", bytes.NewReader(body))
	req.Header.Set("X-Razorpay-Signature", "deadbeef")
	rec = httptest.NewRecorder()
	h.razorpayWebhook(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad signature, got %d", rec.Code)
	}

	// Valid HMAC signature must succeed (200).
	mac := hmac.New(sha256.New, []byte("test_secret_123"))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))
	req = httptest.NewRequest(http.MethodPost, "/api/webhooks/razorpay", bytes.NewReader(body))
	req.Header.Set("X-Razorpay-Signature", sig)
	rec = httptest.NewRecorder()
	h.razorpayWebhook(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid signature, got %d", rec.Code)
	}
}
