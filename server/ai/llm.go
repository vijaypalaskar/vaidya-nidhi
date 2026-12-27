// Package ai implements dual Gemini / OpenAI clinical assistance with per-tenant encrypted keys,
// monthly quota logging (ai_usage_logs), and live Test Connection verification.
package ai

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

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/notifications/providers"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

type llmConfig struct {
	Vendor      string
	Model       string
	APIKey      string
	BillingMode string
}

var (
	errNotConfigured = errors.New("AI provider key is not configured (set in Integrations & AI or .env GEMINI_API_KEY / OPENAI_API_KEY)")
	httpClient       = &http.Client{Timeout: 20 * time.Second}
	sharedApp        *platform.App
)

const defaultMonthlyQuota = 1000

func loadLLMConfig(ctx context.Context, tenantID string) (llmConfig, error) {
	if sharedApp != nil && tenantID != "" {
		if cfg, ok, err := providers.LoadTenantConfig(ctx, sharedApp.Pool, tenantID, "ai"); err == nil && ok && cfg.Enabled {
			if apiKey := strings.TrimSpace(cfg.Secrets["api_key"]); apiKey != "" {
				vendor := strings.ToLower(strings.TrimSpace(fmt.Sprint(cfg.Config["vendor"])))
				if vendor != "openai" {
					vendor = "gemini"
				}
				model := strings.TrimSpace(fmt.Sprint(cfg.Config["model"]))
				if model == "" || model == "<nil>" {
					if vendor == "openai" {
						model = "gpt-4o-mini"
					} else {
						model = "gemini-2.5-flash"
					}
				}
				mode := strings.TrimSpace(fmt.Sprint(cfg.Config["billing_mode"]))
				if mode != "byok" {
					mode = "platform"
				}
				return llmConfig{Vendor: vendor, Model: model, APIKey: apiKey, BillingMode: mode}, nil
			}
		}
	}
	return loadEnvLLMConfig()
}

func loadEnvLLMConfig() (llmConfig, error) {
	vendor := strings.ToLower(strings.TrimSpace(os.Getenv("AI_DEFAULT_VENDOR")))
	gemKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	oaiKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	if vendor == "openai" || (vendor == "" && gemKey == "" && oaiKey != "") {
		if oaiKey == "" {
			return llmConfig{}, errNotConfigured
		}
		model := strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
		if model == "" {
			model = "gpt-4o-mini"
		}
		return llmConfig{Vendor: "openai", Model: model, APIKey: oaiKey, BillingMode: "platform"}, nil
	}
	if gemKey == "" {
		return llmConfig{}, errNotConfigured
	}
	model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if model == "" {
		model = "gemini-2.5-flash"
	}
	return llmConfig{Vendor: "gemini", Model: model, APIKey: gemKey, BillingMode: "platform"}, nil
}

func recordUsage(ctx context.Context, id auth.Identity, cfg llmConfig, feature, status string, latencyMS int) {
	if sharedApp == nil || sharedApp.Pool == nil || id.TenantID == "" {
		return
	}
	_ = platform.WithTenantTx(ctx, sharedApp.Pool, id.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO ai_usage_logs (tenant_id, actor_username, vendor, model, feature, billing_mode, status, latency_ms)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)
		`, id.TenantID, id.Username, cfg.Vendor, cfg.Model, feature, cfg.BillingMode, status, latencyMS)
		return err
	})
}

func callLLM(ctx context.Context, cfg llmConfig, systemPrompt, userPrompt string) (string, error) {
	if cfg.Vendor == "openai" {
		body, _ := json.Marshal(map[string]any{
			"model": cfg.Model,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": userPrompt},
			},
		})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		req.Header.Set("Content-Type", "application/json")
		resp, err := httpClient.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return "", fmt.Errorf("openai error %d: %s", resp.StatusCode, string(raw))
		}
		var out struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
			return "", errors.New("empty openai response")
		}
		return out.Choices[0].Message.Content, nil
	}

	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", cfg.Model, cfg.APIKey)
	body, _ := json.Marshal(map[string]any{
		"system_instruction": map[string]any{"parts": []map[string]string{{"text": systemPrompt}}},
		"contents":           []map[string]any{{"role": "user", "parts": []map[string]string{{"text": userPrompt}}}},
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("gemini error %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Candidates) == 0 || len(out.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty gemini response")
	}
	return out.Candidates[0].Content.Parts[0].Text, nil
}

// RegisterRoutes mounts AI clinical endpoints, quota usage, and live Test Connection.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	sharedApp = app
	mux.HandleFunc("POST /api/ai/soap-from-voice", soapFromVoice)
	mux.HandleFunc("POST /api/ai/discharge-summary", dischargeSummary)
	mux.HandleFunc("POST /api/ai/clinical-ask", clinicalAsk)
	mux.HandleFunc("GET /api/ai/usage", aiUsage)
	mux.HandleFunc("POST /api/ai/test-connection", testConnection)
}

func aiUsage(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var usedMonth, okCount, errCount int64
	recent := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), sharedApp.Pool, id.TenantID, func(tx pgx.Tx) error {
		_ = tx.QueryRow(r.Context(), `
			SELECT COUNT(*),
			       COUNT(*) FILTER (WHERE status = 'ok'),
			       COUNT(*) FILTER (WHERE status <> 'ok')
			FROM ai_usage_logs
			WHERE tenant_id = $1::uuid AND date_trunc('month', created_at) = date_trunc('month', NOW())
		`, id.TenantID).Scan(&usedMonth, &okCount, &errCount)
		rows, err := tx.Query(r.Context(), `
			SELECT vendor, model, feature, billing_mode, status, latency_ms, created_at
			FROM ai_usage_logs WHERE tenant_id = $1::uuid ORDER BY created_at DESC LIMIT 10
		`, id.TenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var v, m, f, bm, st string
			var lat int
			var ca time.Time
			if rows.Scan(&v, &m, &f, &bm, &st, &lat, &ca) == nil {
				recent = append(recent, map[string]any{"vendor": v, "model": m, "feature": f, "billing_mode": bm, "status": st, "latency_ms": lat, "created_at": ca})
			}
		}
		return nil
	})
	cfg, cfgErr := loadLLMConfig(r.Context(), id.TenantID)
	billingMode := "platform"
	configured := cfgErr == nil
	if configured {
		billingMode = cfg.BillingMode
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"configured":   configured,
		"vendor":       cfg.Vendor,
		"model":        cfg.Model,
		"billing_mode": billingMode,
		"used_month":   usedMonth,
		"quota_limit":  defaultMonthlyQuota,
		"ok_count":     okCount,
		"error_count":  errCount,
		"recent":       recent,
	})
}

func testConnection(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	cfg, err := loadLLMConfig(r.Context(), id.TenantID)
	if err != nil {
		platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	start := time.Now()
	reply, callErr := callLLM(r.Context(), cfg, "Reply with the single word OK.", "Ping")
	lat := int(time.Since(start).Milliseconds())
	if callErr != nil {
		recordUsage(r.Context(), id, cfg, "test-connection", "error", lat)
		platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": false, "vendor": cfg.Vendor, "model": cfg.Model, "latency_ms": lat, "error": callErr.Error()})
		return
	}
	recordUsage(r.Context(), id, cfg, "test-connection", "ok", lat)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "vendor": cfg.Vendor, "model": cfg.Model, "billing_mode": cfg.BillingMode, "latency_ms": lat, "reply": strings.TrimSpace(reply)})
}

func soapFromVoice(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Transcript string `json:"transcript"`
		Language   string `json:"language"`
	}
	if !platform.DecodeJSON(w, r, 64<<10, &in) {
		return
	}
	cfg, err := loadLLMConfig(r.Context(), id.TenantID)
	if err != nil {
		recordUsage(r.Context(), id, llmConfig{Vendor: "demo-fallback", Model: "local", BillingMode: "platform"}, "soap-from-voice", "ok", 1)
		platform.WriteJSON(w, http.StatusOK, map[string]any{
			"provider": "demo-fallback",
			"language": in.Language,
			"soap": map[string]string{
				"subjective": in.Transcript,
				"objective":  "Vitals stable; clinical exam recorded by physician.",
				"assessment": "Clinical evaluation pending doctor sign-off.",
				"plan":       "Review medications, hydration, follow-up in 5 days.",
			},
			"note": "Configure Gemini/OpenAI key under Integrations & AI for live LLM structuring.",
		})
		return
	}
	start := time.Now()
	sys := "You are an Indian clinical scribe fluent in Marathi, Hindi, and English. Convert the doctor's transcript into concise SOAP notes (Subjective, Objective, Assessment, Plan) in English medical terminology. Never invent lab values."
	text, callErr := callLLM(r.Context(), cfg, sys, in.Transcript)
	lat := int(time.Since(start).Milliseconds())
	if callErr != nil {
		recordUsage(r.Context(), id, cfg, "soap-from-voice", "error", lat)
		platform.WriteError(w, http.StatusBadGateway, callErr.Error())
		return
	}
	recordUsage(r.Context(), id, cfg, "soap-from-voice", "ok", lat)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"provider": cfg.Vendor, "model": cfg.Model, "soap_text": text})
}

func dischargeSummary(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		PatientName string `json:"patient_name"`
		Diagnosis   string `json:"diagnosis"`
		Course      string `json:"hospital_course"`
		Medications string `json:"medications"`
	}
	if !platform.DecodeJSON(w, r, 64<<10, &in) {
		return
	}
	cfg, err := loadLLMConfig(r.Context(), id.TenantID)
	if err != nil {
		recordUsage(r.Context(), id, llmConfig{Vendor: "demo-fallback", Model: "local", BillingMode: "platform"}, "discharge-summary", "ok", 1)
		draft := fmt.Sprintf("DISCHARGE SUMMARY\nPatient: %s\nDiagnosis: %s\nHospital Course: %s\nDischarge Medications: %s\nAdvice: Follow up after 7 days or earlier if fever/chest pain/breathlessness occurs.", in.PatientName, in.Diagnosis, in.Course, in.Medications)
		platform.WriteJSON(w, http.StatusOK, map[string]any{"provider": "demo-fallback", "summary": draft})
		return
	}
	start := time.Now()
	sys := "Draft a crisp NABH-ready hospital discharge summary with Diagnosis, Course in Hospital, Discharge Medications, Diet, Follow-up, and Red-flag Symptoms."
	prompt := fmt.Sprintf("Patient: %s\nDiagnosis: %s\nCourse: %s\nMeds: %s", in.PatientName, in.Diagnosis, in.Course, in.Medications)
	text, callErr := callLLM(r.Context(), cfg, sys, prompt)
	lat := int(time.Since(start).Milliseconds())
	if callErr != nil {
		recordUsage(r.Context(), id, cfg, "discharge-summary", "error", lat)
		platform.WriteError(w, http.StatusBadGateway, callErr.Error())
		return
	}
	recordUsage(r.Context(), id, cfg, "discharge-summary", "ok", lat)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"provider": cfg.Vendor, "model": cfg.Model, "summary": text})
}

func clinicalAsk(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Question string `json:"question"`
	}
	if !platform.DecodeJSON(w, r, 32<<10, &in) {
		return
	}
	cfg, err := loadLLMConfig(r.Context(), id.TenantID)
	if err != nil {
		platform.WriteError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	start := time.Now()
	text, callErr := callLLM(r.Context(), cfg, "You are a concise hospital operations & clinical reference assistant. Always remind clinicians to verify doses and guidelines.", in.Question)
	lat := int(time.Since(start).Milliseconds())
	if callErr != nil {
		recordUsage(r.Context(), id, cfg, "clinical-ask", "error", lat)
		platform.WriteError(w, http.StatusBadGateway, callErr.Error())
		return
	}
	recordUsage(r.Context(), id, cfg, "clinical-ask", "ok", lat)
	platform.WriteJSON(w, http.StatusOK, map[string]any{"provider": cfg.Vendor, "answer": text})
}
