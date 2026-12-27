export function KPI({ label, value, sub }) {
  return (
    <div className="card">
      <div className="kpi-label">{label}</div>
      <div className="kpi-value">{value}</div>
      {sub && <div className="muted" style={{ fontSize: 12, marginTop: 4 }}>{sub}</div>}
    </div>
  );
}

export function StatusBadge({ status }) {
  const s = String(status || "");
  let cls = "badge-brand";
  if (["Paid", "Available", "Verified", "Completed", "Delivered", "Approved", "Active"].includes(s)) cls = "badge-ok";
  else if (["Cleaning", "Pending", "PendingApproval", "Waiting", "Preparing", "Open", "PartiallyPaid", "Scheduled"].includes(s)) cls = "badge-warn";
  else if (["Occupied", "Overdue", "Cancelled", "Suspended", "X_Narcotic"].includes(s)) cls = "badge-danger";
  return <span className={`badge ${cls}`}>{s}</span>;
}

export function Modal({ open, title, onClose, children }) {
  if (!open) return null;
  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-panel" onClick={(e) => e.stopPropagation()}>
        <div className="between" style={{ marginBottom: 14 }}>
          <h3>{title}</h3>
          <button className="btn" onClick={onClose} type="button">✕</button>
        </div>
        {children}
      </div>
    </div>
  );
}

export function Tabs({ items, active, onChange }) {
  return (
    <div className="tabs">
      {items.map((item) => (
        <button
          key={item.id}
          type="button"
          className={`tab-btn ${active === item.id ? "active" : ""}`}
          onClick={() => onChange(item.id)}
        >
          {item.label}
        </button>
      ))}
    </div>
  );
}

export function Field({ label, children }) {
  return (
    <div>
      <label className="field-label">{label}</label>
      {children}
    </div>
  );
}
