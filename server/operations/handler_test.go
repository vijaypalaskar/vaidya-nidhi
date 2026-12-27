package operations

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stratedge/vaidya-nidhi-server/platform"
)

func TestInvalidIDsRejected(t *testing.T) {
	h := &handler{App: &platform.App{}}

	req := httptest.NewRequest(http.MethodPost, "/api/ops/canteen/abc/deliver", nil)
	req.SetPathValue("id", "abc")
	rec := httptest.NewRecorder()
	h.confirmMealQR(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid canteen order id, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/ops/contracts/xyz/attendance", nil)
	req.SetPathValue("id", "xyz")
	rec = httptest.NewRecorder()
	h.recordAttendance(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid contract id, got %d", rec.Code)
	}
}
