package notifications

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"github.com/stratedge/vaidya-nidhi-server/platform"
)

// ParsedCommand represents a hospital WhatsApp bot command.
type ParsedCommand struct {
	Action string `json:"action"` // book | token | report | bill | canteen | vaccine | ivf | help
	Raw    string `json:"raw"`
}

// ParseWhatsAppCommand parses Marathi/Hindi/English WhatsApp keywords.
func ParseWhatsAppCommand(text string) ParsedCommand {
	t := strings.ToUpper(strings.TrimSpace(text))
	switch {
	case strings.HasPrefix(t, "BOOK") || strings.Contains(t, "APPOINT") || strings.Contains(t, "OPD"):
		return ParsedCommand{Action: "book", Raw: text}
	case strings.HasPrefix(t, "TOKEN") || strings.HasPrefix(t, "QUEUE") || strings.HasPrefix(t, "STATUS"):
		return ParsedCommand{Action: "token", Raw: text}
	case strings.HasPrefix(t, "REPORT") || strings.HasPrefix(t, "LAB") || strings.HasPrefix(t, "RX"):
		return ParsedCommand{Action: "report", Raw: text}
	case strings.HasPrefix(t, "BILL") || strings.HasPrefix(t, "INVOICE") || strings.HasPrefix(t, "GST"):
		return ParsedCommand{Action: "bill", Raw: text}
	case strings.HasPrefix(t, "FOOD") || strings.HasPrefix(t, "CANTEEN") || strings.HasPrefix(t, "DIET"):
		return ParsedCommand{Action: "canteen", Raw: text}
	case strings.HasPrefix(t, "VACCINE") || strings.HasPrefix(t, "TICK"):
		return ParsedCommand{Action: "vaccine", Raw: text}
	case strings.HasPrefix(t, "IVF") || strings.HasPrefix(t, "CYCLE"):
		return ParsedCommand{Action: "ivf", Raw: text}
	default:
		return ParsedCommand{Action: "help", Raw: text}
	}
}

func (s *Service) whatsappVerify(w http.ResponseWriter, r *http.Request) {
	expected := strings.TrimSpace(os.Getenv("WHATSAPP_VERIFY_TOKEN"))
	mode := r.URL.Query().Get("hub.mode")
	token := r.URL.Query().Get("hub.verify_token")
	challenge := r.URL.Query().Get("hub.challenge")
	if mode == "subscribe" && expected != "" && subtle.ConstantTimeCompare([]byte(token), []byte(expected)) == 1 {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(challenge))
		return
	}
	platform.WriteError(w, http.StatusForbidden, "invalid WhatsApp verify token")
}

func (s *Service) whatsappBotWebhook(w http.ResponseWriter, r *http.Request) {
	secret := strings.TrimSpace(os.Getenv("WHATSAPP_WEBHOOK_SECRET"))
	if secret != "" {
		provided := strings.TrimSpace(r.Header.Get("X-WA-Secret"))
		if subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) != 1 {
			platform.WriteError(w, http.StatusUnauthorized, "invalid WhatsApp webhook signature")
			return
		}
	}
	var in struct {
		From       string `json:"from"`
		Text       string `json:"text"`
		TenantSlug string `json:"tenant_slug"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	cmd := ParseWhatsAppCommand(in.Text)
	replies := map[string]string{
		"book":    "Reply with Doctor Name & preferred slot to book your OPD token instantly.",
		"token":   "Checking your live OPD queue turn alert...",
		"report":  "Your latest verified Prescription / Lab PDF is ready to download from the Health Locker.",
		"bill":    "Your GST Invoice PDF link has been queued.",
		"canteen": "Reply with your Bed No. and meal choice (Diabetic / Soft / Normal / Tea) for bedside delivery.",
		"vaccine": "Upcoming pediatric vaccination reminder schedule fetched.",
		"ivf":     "Your IVF/IUI cycle schedule & next follicular scan date is ready.",
		"help":    "Welcome to Vaidya Nidhi Hospital Bot! Send: BOOK, TOKEN, REPORT, BILL, CANTEEN, VACCINE, or IVF.",
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"from":    in.From,
		"command": cmd,
		"reply":   replies[cmd.Action],
	})
}
