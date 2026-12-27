package platform

import (
	"net/http"
	"strings"
	"time"
)

// ParseDateRange translates ?period=today|yesterday|week|month|last_month|year|last_year|all
// or explicit ?from=YYYY-MM-DD&to=YYYY-MM-DD into inclusive date bounds ("YYYY-MM-DD").
// Empty strings mean unbounded ("all").
func ParseDateRange(r *http.Request) (fromDate, toDate string) {
	from := strings.TrimSpace(r.URL.Query().Get("from"))
	to := strings.TrimSpace(r.URL.Query().Get("to"))
	if from != "" || to != "" {
		return from, to
	}
	now := time.Now()
	period := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("period")))
	switch period {
	case "today":
		d := now.Format("2006-01-02")
		return d, d
	case "yesterday":
		d := now.AddDate(0, 0, -1).Format("2006-01-02")
		return d, d
	case "week", "7d":
		return now.AddDate(0, 0, -6).Format("2006-01-02"), now.Format("2006-01-02")
	case "month", "this_month":
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		last := first.AddDate(0, 1, -1)
		return first.Format("2006-01-02"), last.Format("2006-01-02")
	case "last_month":
		first := time.Date(now.Year(), now.Month()-1, 1, 0, 0, 0, 0, now.Location())
		last := first.AddDate(0, 1, -1)
		return first.Format("2006-01-02"), last.Format("2006-01-02")
	case "year", "this_year":
		return time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02"),
			time.Date(now.Year(), 12, 31, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	case "last_year":
		return time.Date(now.Year()-1, 1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02"),
			time.Date(now.Year()-1, 12, 31, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	default:
		return "", ""
	}
}
