package notifications

import "testing"

func TestParseWhatsAppCommand(t *testing.T) {
	cases := map[string]string{
		"BOOK Dr Deshmukh": "book",
		"token status":     "token",
		"REPORT":           "report",
		"bill pdf":         "bill",
		"CANTEEN tea":      "canteen",
		"VACCINE":          "vaccine",
		"IVF cycle":        "ivf",
		"namaskar":         "help",
	}
	for input, want := range cases {
		got := ParseWhatsAppCommand(input).Action
		if got != want {
			t.Errorf("ParseWhatsAppCommand(%q) = %q, want %q", input, got, want)
		}
	}
}
