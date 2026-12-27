package platform

import "testing"

func TestCSVSafe(t *testing.T) {
	if got := CSVSafe("=SUM(A1:A2)"); got != "'=SUM(A1:A2)" {
		t.Fatalf("expected formula neutralization, got %q", got)
	}
	if got := CSVSafe("Normal Name"); got != "Normal Name" {
		t.Fatalf("unexpected change to safe string: %q", got)
	}
}
