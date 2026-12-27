package clinical

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

// AnalyzerResult holds a single parsed lab observation from HL7 v2 OBX or ASTM R frames.
type AnalyzerResult struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Value string `json:"value"`
	Unit  string `json:"unit"`
	Range string `json:"range"`
	Flag  string `json:"flag"`
}

// ParseAnalyzerPayload parses HL7 v2 (ORU^R01 / OBX) or ASTM E1394 (R|) analyzer messages.
func ParseAnalyzerPayload(protocol, raw string) (sampleBarcode string, results []AnalyzerResult) {
	proto := strings.ToUpper(strings.TrimSpace(protocol))
	normalized := strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(normalized, "\n")
	results = make([]AnalyzerResult, 0)

	if proto == "" {
		if strings.Contains(normalized, "MSH|") || strings.Contains(normalized, "OBX|") {
			proto = "HL7"
		} else {
			proto = "ASTM"
		}
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "|")
		if proto == "HL7" {
			switch fields[0] {
			case "OBR":
				if sampleBarcode == "" && len(fields) > 3 && strings.TrimSpace(fields[3]) != "" {
					sampleBarcode = strings.TrimSpace(strings.Split(fields[3], "^")[0])
				} else if sampleBarcode == "" && len(fields) > 2 && strings.TrimSpace(fields[2]) != "" {
					sampleBarcode = strings.TrimSpace(strings.Split(fields[2], "^")[0])
				}
			case "OBX":
				if len(fields) >= 6 {
					idParts := strings.Split(fields[3], "^")
					code := strings.TrimSpace(idParts[0])
					name := code
					if len(idParts) > 1 && strings.TrimSpace(idParts[1]) != "" {
						name = strings.TrimSpace(idParts[1])
					}
					unit, ref, flag := "", "", ""
					if len(fields) > 6 {
						unit = strings.TrimSpace(fields[6])
					}
					if len(fields) > 7 {
						ref = strings.TrimSpace(fields[7])
					}
					if len(fields) > 8 {
						flag = strings.TrimSpace(fields[8])
					}
					results = append(results, AnalyzerResult{
						Code: code, Name: name, Value: strings.TrimSpace(fields[5]),
						Unit: unit, Range: ref, Flag: flag,
					})
				}
			}
		} else {
			switch fields[0] {
			case "O":
				if sampleBarcode == "" && len(fields) > 2 {
					sampleBarcode = strings.TrimSpace(strings.Split(fields[2], "^")[0])
				}
			case "R":
				if len(fields) >= 4 {
					testParts := strings.Split(fields[2], "^")
					code := strings.TrimSpace(testParts[len(testParts)-1])
					if code == "" {
						code = strings.TrimSpace(fields[2])
					}
					unit, ref, flag := "", "", ""
					if len(fields) > 4 {
						unit = strings.TrimSpace(fields[4])
					}
					if len(fields) > 5 {
						ref = strings.TrimSpace(fields[5])
					}
					if len(fields) > 6 {
						flag = strings.TrimSpace(fields[6])
					}
					results = append(results, AnalyzerResult{
						Code: code, Name: code, Value: strings.TrimSpace(fields[3]),
						Unit: unit, Range: ref, Flag: flag,
					})
				}
			}
		}
	}
	return sampleBarcode, results
}

func (h *handler) analyzerIngest(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	var in struct {
		Protocol      string `json:"protocol"` // HL7 | ASTM
		SampleBarcode string `json:"sample_barcode"`
		Payload       string `json:"payload"`
	}
	if !platform.DecodeJSON(w, r, 128<<10, &in) {
		return
	}
	if strings.TrimSpace(in.Payload) == "" {
		platform.WriteError(w, http.StatusBadRequest, "analyzer payload is required")
		return
	}
	barcode, obs := ParseAnalyzerPayload(in.Protocol, in.Payload)
	if strings.TrimSpace(in.SampleBarcode) != "" {
		barcode = strings.TrimSpace(in.SampleBarcode)
	}
	if len(obs) == 0 {
		platform.WriteError(w, http.StatusBadRequest, "no OBX (HL7) or R (ASTM) result frames found")
		return
	}
	proto := strings.ToUpper(strings.TrimSpace(in.Protocol))
	if proto == "" {
		if strings.Contains(in.Payload, "OBX|") {
			proto = "HL7"
		} else {
			proto = "ASTM"
		}
	}
	resultsJSON, _ := json.Marshal(map[string]any{
		"protocol":    proto,
		"observations": obs,
	})

	var updatedID int64
	if barcode != "" {
		_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
			return tx.QueryRow(r.Context(), `
				UPDATE diagnostic_orders
				SET results = $3, analyzer_ref = $4, status = 'PendingApproval', updated_at = NOW()
				WHERE tenant_id = $1::uuid AND LOWER(sample_barcode) = LOWER($2)
				RETURNING id
			`, id.TenantID, barcode, resultsJSON, proto).Scan(&updatedID)
		})
	}
	if updatedID > 0 && h.Redis != nil {
		_ = h.Redis.Publish(r.Context(), "queue:"+id.TenantID, fmt.Sprintf(`{"event":"diagnostic_update","id":%d,"barcode":"%s"}`, updatedID, barcode))
	}
	platform.WriteJSON(w, http.StatusOK, map[string]any{
		"protocol":       proto,
		"sample_barcode": barcode,
		"parsed_count":   len(obs),
		"observations":   obs,
		"order_id":       updatedID,
		"matched":        updatedID > 0,
	})
}
