package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// SendWhatsAppText delivers a WhatsApp message using Meta Cloud API (tenant config or .env fallback).
func SendWhatsAppText(ctx context.Context, toPhone, body string) error {
	phoneID := strings.TrimSpace(os.Getenv("WHATSAPP_PHONE_NUMBER_ID"))
	token := strings.TrimSpace(os.Getenv("WHATSAPP_ACCESS_TOKEN"))
	version := strings.TrimSpace(os.Getenv("WHATSAPP_API_VERSION"))
	if version == "" {
		version = "v21.0"
	}
	if phoneID == "" || token == "" || strings.Contains(token, "DUMMY") {
		return errors.New("WhatsApp Cloud API is using placeholder/dummy credentials")
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, toPhone)
	if len(digits) == 10 {
		digits = "91" + digits
	}
	endpoint := fmt.Sprintf("https://graph.facebook.com/%s/%s/messages", version, phoneID)
	payload, _ := json.Marshal(map[string]any{
		"messaging_product": "whatsapp",
		"to":                digits,
		"type":              "text",
		"text":              map[string]string{"body": body},
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("whatsapp cloud error %d: %s", resp.StatusCode, string(b))
	}
	return nil
}
