import { useEffect, useState } from "react";

export function CommandPalette({ open, onClose, navItems, patients, onNavigate, onSelectPatient }) {
  const [query, setQuery] = useState("");

  useEffect(() => {
    if (open) setQuery("");
  }, [open]);

  if (!open) return null;

  const q = query.trim().toLowerCase();
  const matchedNav = navItems.filter((n) => !q || n.label.toLowerCase().includes(q) || n.id.toLowerCase().includes(q)).slice(0, 8);
  const matchedPatients = (patients || [])
    .filter((p) => q && (`${p.full_name} ${p.uhid} ${p.phone}`).toLowerCase().includes(q))
    .slice(0, 6);

  return (
    <div
      style={{
        position: "fixed", inset: 0, zIndex: 999,
        background: "rgba(15,23,42,0.45)", display: "grid", placeItems: "start center", paddingTop: "12vh",
      }}
      onClick={onClose}
    >
      <div
        className="card"
        style={{ width: "min(560px, 92vw)", padding: 14, boxShadow: "0 20px 50px rgba(0,0,0,0.3)" }}
        onClick={(e) => e.stopPropagation()}
      >
        <input
          className="input"
          autoFocus
          placeholder="Jump to page or search patient by name / UHID / phone... (Esc to close)"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <div className="mt-2" style={{ display: "grid", gap: 4, maxHeight: 340, overflowY: "auto" }}>
          <div className="muted" style={{ fontSize: 11, padding: "4px 6px" }}>MODULES</div>
          {matchedNav.map((n) => (
            <button
              key={n.id}
              type="button"
              className="nav-btn"
              onClick={() => { onNavigate(n.id); onClose(); }}
            >
              <span>{n.icon}</span>
              <span>{n.label}</span>
            </button>
          ))}
          {matchedPatients.length > 0 && (
            <>
              <div className="muted mt-1" style={{ fontSize: 11, padding: "4px 6px" }}>PATIENTS</div>
              {matchedPatients.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  className="nav-btn"
                  onClick={() => { onSelectPatient(p); onClose(); }}
                >
                  <span>🧑</span>
                  <span><strong>{p.full_name}</strong> · {p.uhid} · {p.phone}</span>
                </button>
              ))}
            </>
          )}
        </div>
      </div>
    </div>
  );
}
