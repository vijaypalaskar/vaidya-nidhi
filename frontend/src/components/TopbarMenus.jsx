import { useEffect, useState } from "react";
import { request } from "../lib/api.js";
import { Field, Modal } from "./ui.jsx";

export function NotificationBell({ onNavigate }) {
  const [open, setOpen] = useState(false);
  const [data, setData] = useState({ count: 0, items: [] });

  useEffect(() => {
    const load = () => request("/api/notifications/summary").then(setData).catch(() => {});
    load();
    const id = setInterval(load, 45000);
    return () => clearInterval(id);
  }, []);

  return (
    <div style={{ position: "relative" }}>
      <button type="button" className="btn" onClick={() => setOpen((o) => !o)} title="Alerts & Notifications" style={{ position: "relative" }}>
        🔔
        {data.count > 0 && (
          <span style={{
            position: "absolute", top: -5, right: -5, background: "#dc2626", color: "#fff",
            borderRadius: 999, fontSize: 10, fontWeight: 700, padding: "1px 6px",
          }}>{data.count}</span>
        )}
      </button>
      {open && (
        <div
          className="card"
          style={{
            position: "absolute", right: 0, top: "calc(100% + 8px)", width: 310, zIndex: 70,
            boxShadow: "0 18px 40px rgba(0,0,0,0.22)", padding: 14,
          }}
        >
          <div className="between" style={{ marginBottom: 8 }}>
            <strong>Alerts & Reminders ({data.count})</strong>
            <button type="button" className="btn" style={{ padding: "2px 6px", fontSize: 11 }} onClick={() => setOpen(false)}>✕</button>
          </div>
          {data.items.length === 0 ? (
            <div className="muted" style={{ fontSize: 12.5 }}>All clear! No pending alerts.</div>
          ) : (
            <div className="grid" style={{ gap: 8 }}>
              {data.items.map((it, idx) => (
                <button
                  key={idx}
                  type="button"
                  className="btn"
                  style={{
                    justifyContent: "flex-start", textAlign: "left", padding: "8px 10px", fontSize: 12.5,
                    borderLeft: `3px solid ${it.kind === "critical" ? "#dc2626" : it.kind === "warn" ? "#d97706" : "#0f766e"}`,
                  }}
                  onClick={() => { setOpen(false); if (it.route && onNavigate) onNavigate(it.route); }}
                >
                  {it.title}
                </button>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export function ProfileMenu({ session, onLogout, notify }) {
  const [open, setOpen] = useState(false);
  const [pwdOpen, setPwdOpen] = useState(false);
  const [form, setForm] = useState({ current_password: "", new_password: "" });
  const initials = String(session.full_name || session.username || "VN")
    .split(" ")
    .map((w) => w[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();

  async function savePwd(e) {
    e.preventDefault();
    try {
      await request("/api/auth/change-password", { method: "POST", body: JSON.stringify(form) });
      notify("Password updated successfully");
      setPwdOpen(false);
      setForm({ current_password: "", new_password: "" });
    } catch (err) { notify(err.message); }
  }

  return (
    <div style={{ position: "relative" }}>
      <button type="button" className="btn" onClick={() => setOpen((o) => !o)} style={{ gap: 6 }}>
        <span style={{
          width: 24, height: 24, borderRadius: 999, background: "var(--brand)", color: "#fff",
          display: "inline-grid", placeItems: "center", fontSize: 11, fontWeight: 700,
        }}>{initials}</span>
        <span style={{ fontSize: 12.5 }}>{session.full_name?.split(" ")[0] || session.username}</span>
      </button>
      {open && (
        <div
          className="card"
          style={{
            position: "absolute", right: 0, top: "calc(100% + 8px)", width: 240, zIndex: 70,
            boxShadow: "0 18px 40px rgba(0,0,0,0.22)", padding: 14,
          }}
        >
          <div><strong>{session.full_name}</strong></div>
          <div className="muted" style={{ fontSize: 12 }}>{session.sub_role || session.role}{session.department ? ` · ${session.department}` : ""}</div>
          <div className="grid mt-2" style={{ gap: 6 }}>
            <button type="button" className="btn" onClick={() => { setOpen(false); setPwdOpen(true); }}>🔑 Change Password</button>
            <button type="button" className="btn btn-danger" onClick={() => { setOpen(false); onLogout(); }}>Sign Out</button>
          </div>
        </div>
      )}
      <Modal open={pwdOpen} title="Change Account Password" onClose={() => setPwdOpen(false)}>
        <form onSubmit={savePwd} className="grid" style={{ gap: 10 }}>
          <Field label="Current Password"><input className="input" type="password" required value={form.current_password} onChange={(e) => setForm({ ...form, current_password: e.target.value })} /></Field>
          <Field label="New Password (min 8 chars)"><input className="input" type="password" minLength={8} required value={form.new_password} onChange={(e) => setForm({ ...form, new_password: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Update Password</button>
        </form>
      </Modal>
    </div>
  );
}
