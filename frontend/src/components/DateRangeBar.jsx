const PRESETS = [
  { id: "today", label: "Today" },
  { id: "yesterday", label: "Yesterday" },
  { id: "week", label: "7 Days" },
  { id: "month", label: "This Month" },
  { id: "last_month", label: "Last Month" },
  { id: "year", label: "This Year" },
  { id: "last_year", label: "Last Year" },
  { id: "all", label: "All Time" },
];

export function DateRangeBar({ period = "all", from = "", to = "", onChange }) {
  return (
    <div className="date-range-bar">
      <div className="date-range-presets">
        {PRESETS.map((p) => (
          <button
            key={p.id}
            type="button"
            className={`btn ${period === p.id && !from && !to ? "btn-primary" : ""}`}
            style={{ padding: "4px 10px", fontSize: 12 }}
            onClick={() => onChange({ period: p.id, from: "", to: "" })}
          >
            {p.label}
          </button>
        ))}
      </div>
      <div className="date-range-custom">
        <input
          type="date"
          className="input"
          style={{ width: "auto", minWidth: 0, padding: "4px 8px", fontSize: 12 }}
          value={from}
          onChange={(e) => onChange({ period: "custom", from: e.target.value, to })}
          title="From date"
        />
        <span className="muted" style={{ fontSize: 12 }}>to</span>
        <input
          type="date"
          className="input"
          style={{ width: "auto", minWidth: 0, padding: "4px 8px", fontSize: 12 }}
          value={to}
          onChange={(e) => onChange({ period: "custom", from, to: e.target.value })}
          title="To date"
        />
      </div>
    </div>
  );
}

export function buildDateQuery({ period, from, to }) {
  if (from || to) {
    const parts = [];
    if (from) parts.push(`from=${encodeURIComponent(from)}`);
    if (to) parts.push(`to=${encodeURIComponent(to)}`);
    return parts.join("&");
  }
  if (period && period !== "all") {
    return `period=${encodeURIComponent(period)}`;
  }
  return "";
}
