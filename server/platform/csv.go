package platform

import (
	"encoding/csv"
	"net/http"
)

// WriteCSV streams a UTF-8 CSV download with spreadsheet formula-injection protection.
func WriteCSV(w http.ResponseWriter, filename string, headers []string, rows [][]string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	cw := csv.NewWriter(w)
	_ = cw.Write(headers)
	for _, row := range rows {
		safe := make([]string, len(row))
		for i, v := range row {
			safe[i] = CSVSafe(v)
		}
		_ = cw.Write(safe)
	}
	cw.Flush()
}
