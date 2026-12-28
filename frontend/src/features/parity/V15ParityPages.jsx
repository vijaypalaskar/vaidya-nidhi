import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

export function V15ParityPages({ section = "tariffs", session, notify }) {
  const [tariffs, setTariffs] = useState([]);
  const [incidents, setIncidents] = useState([]);
  const [branding, setBranding] = useState({ tenant_name: session.tenant_name, tagline: "", address: "", phone: "", email: "", gstin: "", nabh_number: "", brand_color: "#0f766e", logo_data_url: "", footer_note: "" });
  const [catFilter, setCatFilter] = useState("");
  const [trfOpen, setTrfOpen] = useState(false);
  const [incOpen, setIncOpen] = useState(false);
  const [tForm, setTForm] = useState({ item_code: "", category: "OPD", name: "", self_rate_inr: 500, tpa_rate_inr: 650, mjpjay_rate_inr: 400, ward_category: "All" });
  const [iForm, setIForm] = useState({ category: "NearMiss", severity: "Low", department: "ICU", description: "", capa_notes: "" });
  const [kioskPhone, setKioskPhone] = useState("");
  const [kioskName, setKioskName] = useState("");
  const [kioskComplaint, setKioskComplaint] = useState("General Checkup");
  const [kioskResult, setKioskResult] = useState(null);

  async function load() {
    if (section === "tariffs") setTariffs(await request(`/api/ops/tariffs${catFilter ? "?category=" + catFilter : ""}`).catch(() => []));
    if (section === "incidents") setIncidents(await request("/api/ops/incidents").catch(() => []));
    if (section === "branding") setBranding(await request("/api/settings/branding").catch(() => branding));
  }
  useEffect(() => { load(); }, [section, catFilter]);

  if (section === "tariffs") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>Tariff & Surgery Package Rate Master</h3>
            <div className="muted">Multi-payer rate cards across Self, TPA Cashless & MJPJAY (matches Akhil Miracle HIS & Palash)</div>
          </div>
          <div className="row">
            <select className="input" style={{ width: "auto" }} value={catFilter} onChange={(e) => setCatFilter(e.target.value)}>
              <option value="">All Categories</option>
              <option>OPD</option><option>Bed</option><option>ICU</option><option>Lab</option><option>Radiology</option><option>SurgeryPackage</option><option>Procedure</option>
            </select>
            <button className="btn btn-primary" onClick={() => setTrfOpen(true)}>+ Add Rate / Package</button>
          </div>
        </div>
        <div className="card" style={{ padding: 0, overflow: "hidden" }}>
          <div className="table-wrap">
            <table>
              <thead><tr><th>Code</th><th>Category</th><th>Service / Package</th><th>Ward</th><th>Self ₹</th><th>TPA ₹</th><th>MJPJAY ₹</th></tr></thead>
              <tbody>
                {tariffs.map((t) => (
                  <tr key={t.id}>
                    <td><strong>{t.item_code}</strong></td>
                    <td><span className="badge badge-brand">{t.category}</span></td>
                    <td><strong>{t.name}</strong></td>
                    <td>{t.ward_category}</td>
                    <td>₹{Number(t.self_rate_inr).toLocaleString("en-IN")}</td>
                    <td>₹{Number(t.tpa_rate_inr).toLocaleString("en-IN")}</td>
                    <td>₹{Number(t.mjpjay_rate_inr).toLocaleString("en-IN")}</td>
                  </tr>
                ))}
                {tariffs.length === 0 && <tr><td colSpan={7} className="muted">No tariff rates configured yet.</td></tr>}
              </tbody>
            </table>
          </div>
        </div>
        <Modal open={trfOpen} title="Add Tariff / Surgery Package" onClose={() => setTrfOpen(false)}>
          <form onSubmit={async (e) => { e.preventDefault(); await request("/api/ops/tariffs", { method: "POST", body: JSON.stringify({ ...tForm, self_rate_inr: Number(tForm.self_rate_inr), tpa_rate_inr: Number(tForm.tpa_rate_inr), mjpjay_rate_inr: Number(tForm.mjpjay_rate_inr) }) }); notify("Tariff added"); setTrfOpen(false); load(); }} className="grid" style={{ gap: 10 }}>
            <div className="grid grid-2">
              <Field label="Category"><select className="input" value={tForm.category} onChange={(e) => setTForm({ ...tForm, category: e.target.value })}><option>OPD</option><option>Bed</option><option>ICU</option><option>Lab</option><option>Radiology</option><option>SurgeryPackage</option><option>Procedure</option></select></Field>
              <Field label="Ward Category"><input className="input" value={tForm.ward_category} onChange={(e) => setTForm({ ...tForm, ward_category: e.target.value })} /></Field>
            </div>
            <Field label="Service / Package Name"><input className="input" required value={tForm.name} onChange={(e) => setTForm({ ...tForm, name: e.target.value })} /></Field>
            <div className="grid grid-3">
              <Field label="Self Rate ₹"><input className="input" type="number" value={tForm.self_rate_inr} onChange={(e) => setTForm({ ...tForm, self_rate_inr: e.target.value })} /></Field>
              <Field label="TPA Rate ₹"><input className="input" type="number" value={tForm.tpa_rate_inr} onChange={(e) => setTForm({ ...tForm, tpa_rate_inr: e.target.value })} /></Field>
              <Field label="MJPJAY ₹"><input className="input" type="number" value={tForm.mjpjay_rate_inr} onChange={(e) => setTForm({ ...tForm, mjpjay_rate_inr: e.target.value })} /></Field>
            </div>
            <button className="btn btn-primary" type="submit">Save Tariff</button>
          </form>
        </Modal>
      </div>
    );
  }

  if (section === "incidents") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>NABH / NABL Quality & Incident Register</h3>
            <div className="muted">Track needle-stick injuries, medication errors, falls, infection control & CAPA closure</div>
          </div>
          <button className="btn btn-primary" onClick={() => setIncOpen(true)}>+ Report Incident</button>
        </div>
        <div className="grid grid-3">
          <KPI label="Total Logged" value={incidents.length} sub="Quality register" />
          <KPI label="Open / Investigating" value={incidents.filter((i) => i.status !== "Closed").length} sub="Needs CAPA review" />
          <KPI label="Closed w/ CAPA" value={incidents.filter((i) => i.status === "Closed").length} sub="Audit ready" />
        </div>
        <div className="card" style={{ padding: 0, overflow: "hidden" }}>
          <div className="table-wrap">
            <table>
              <thead><tr><th>Ref #</th><th>Date</th><th>Category</th><th>Severity</th><th>Dept</th><th>Description & CAPA</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {incidents.map((i) => (
                  <tr key={i.id}>
                    <td><strong>{i.incident_no}</strong></td>
                    <td>{i.incident_date}</td>
                    <td>{i.category}</td>
                    <td><StatusBadge status={i.severity === "High" || i.severity === "Sentinel" ? "Suspended" : i.severity === "Moderate" ? "Pending" : "Active"} /> <span style={{ fontSize: 11 }}>{i.severity}</span></td>
                    <td>{i.department}</td>
                    <td><div>{i.description}</div>{i.capa_notes && <div className="muted" style={{ fontSize: 11.5 }}>CAPA: {i.capa_notes}</div>}</td>
                    <td><StatusBadge status={i.status} /></td>
                    <td>{i.status !== "Closed" && <button className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={async () => { await request(`/api/ops/incidents/${i.id}`, { method: "PATCH", body: JSON.stringify({ status: "Closed" }) }); load(); }}>Close</button>}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
        <Modal open={incOpen} title="Report NABH Quality Incident" onClose={() => setIncOpen(false)}>
          <form onSubmit={async (e) => { e.preventDefault(); await request("/api/ops/incidents", { method: "POST", body: JSON.stringify(iForm) }); notify("Incident logged"); setIncOpen(false); load(); }} className="grid" style={{ gap: 10 }}>
            <div className="grid grid-3">
              <Field label="Category"><select className="input" value={iForm.category} onChange={(e) => setIForm({ ...iForm, category: e.target.value })}><option>NearMiss</option><option>MedicationError</option><option>NeedleStick</option><option>PatientFall</option><option>Infection</option><option>EquipmentFailure</option><option>Complaint</option></select></Field>
              <Field label="Severity"><select className="input" value={iForm.severity} onChange={(e) => setIForm({ ...iForm, severity: e.target.value })}><option>Low</option><option>Moderate</option><option>High</option><option>Sentinel</option></select></Field>
              <Field label="Department"><input className="input" value={iForm.department} onChange={(e) => setIForm({ ...iForm, department: e.target.value })} /></Field>
            </div>
            <Field label="What happened?"><textarea className="input" rows={3} required value={iForm.description} onChange={(e) => setIForm({ ...iForm, description: e.target.value })} /></Field>
            <Field label="Immediate Action / CAPA"><textarea className="input" rows={2} value={iForm.capa_notes} onChange={(e) => setIForm({ ...iForm, capa_notes: e.target.value })} /></Field>
            <button className="btn btn-primary" type="submit">Submit Incident Report</button>
          </form>
        </Modal>
      </div>
    );
  }

  if (section === "branding") {
    return (
      <div className="grid grid-2" style={{ gap: 16 }}>
        <form onSubmit={async (e) => { e.preventDefault(); await request("/api/settings/branding", { method: "PUT", body: JSON.stringify(branding) }); notify("Hospital branding & letterhead saved"); }} className="card grid" style={{ gap: 10 }}>
          <h3>Hospital Branding & Letterhead</h3>
          <Field label="Tagline"><input className="input" value={branding.tagline} onChange={(e) => setBranding({ ...branding, tagline: e.target.value })} /></Field>
          <Field label="Full Address"><textarea className="input" rows={2} value={branding.address} onChange={(e) => setBranding({ ...branding, address: e.target.value })} /></Field>
          <div className="grid grid-2">
            <Field label="Phone"><input className="input" value={branding.phone} onChange={(e) => setBranding({ ...branding, phone: e.target.value })} /></Field>
            <Field label="Email"><input className="input" value={branding.email} onChange={(e) => setBranding({ ...branding, email: e.target.value })} /></Field>
          </div>
          <div className="grid grid-3">
            <Field label="GSTIN"><input className="input" value={branding.gstin} onChange={(e) => setBranding({ ...branding, gstin: e.target.value })} /></Field>
            <Field label="NABH No"><input className="input" value={branding.nabh_number} onChange={(e) => setBranding({ ...branding, nabh_number: e.target.value })} /></Field>
            <Field label="Brand Color"><input className="input" type="color" style={{ height: 36 }} value={branding.brand_color || "#0f766e"} onChange={(e) => setBranding({ ...branding, brand_color: e.target.value })} /></Field>
          </div>
          <Field label="Upload Hospital Logo (PNG/JPG)">
            <input className="input" type="file" accept="image/*" onChange={(e) => {
              const f = e.target.files?.[0];
              if (!f) return;
              const rd = new FileReader();
              rd.onload = () => setBranding((b) => ({ ...b, logo_data_url: String(rd.result || "") }));
              rd.readAsDataURL(f);
            }} />
          </Field>
          <Field label="Document Footer Note"><input className="input" value={branding.footer_note} onChange={(e) => setBranding({ ...branding, footer_note: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Save Letterhead Settings</button>
        </form>
        <div className="card">
          <h3>Live Letterhead Preview</h3>
          <div className="mt-2" style={{ border: "1px solid var(--border)", borderRadius: 10, overflow: "hidden", background: "#fff", color: "#0f172a" }}>
            <div style={{ background: branding.brand_color || "#0f766e", color: "#fff", padding: "16px 20px", display: "flex", alignItems: "center", gap: 14 }}>
              {branding.logo_data_url ? <img src={branding.logo_data_url} alt="logo" style={{ width: 48, height: 48, objectFit: "contain", background: "#fff", borderRadius: 8, padding: 4 }} /> : <div className="brand-mark">VN</div>}
              <div>
                <div style={{ fontWeight: 800, fontSize: 18 }}>{session.tenant_name}</div>
                <div style={{ fontSize: 12, opacity: 0.9 }}>{branding.tagline}</div>
              </div>
            </div>
            <div style={{ padding: 16, fontSize: 12 }}>
              <div>{branding.address || "Hospital Address"}</div>
              <div>{branding.phone} · {branding.email}</div>
              <div style={{ marginTop: 6, color: "#64748b" }}>GSTIN: {branding.gstin || "—"} · NABH: {branding.nabh_number || "—"}</div>
              <div style={{ borderTop: "1px dashed #cbd5e1", marginTop: 40, paddingTop: 10, color: "#64748b", fontSize: 11 }}>{branding.footer_note}</div>
            </div>
          </div>
        </div>
      </div>
    );
  }

  // section === "kiosk" (Self-Service Lobby Check-In Kiosk)
  return (
    <div style={{ display: "grid", placeItems: "center", minHeight: "65vh" }}>
      <div className="card" style={{ width: "min(520px, 95%)", padding: 30, textAlign: "center" }}>
        <div className="brand-mark" style={{ margin: "0 auto 12px", width: 52, height: 52, fontSize: 18 }}>VN</div>
        <h2 style={{ fontSize: 22 }}>{session.tenant_name}</h2>
        <div className="muted mt-1">Self-Service OPD Check-In Kiosk</div>
        {kioskResult ? (
          <div className="mt-3" style={{ background: "var(--brand-soft)", borderRadius: 12, padding: 20 }}>
            <div className="muted">Your OPD Token Number</div>
            <div style={{ fontSize: 54, fontWeight: 800, color: "var(--brand)" }}>#{kioskResult.token_number}</div>
            <div><strong>{kioskResult.patient_name}</strong> · {kioskResult.uhid}</div>
            <div className="row mt-2" style={{ justifyContent: "center" }}>
              <button className="btn" onClick={() => window.print()}>Print Slip</button>
              <button className="btn btn-primary" onClick={() => { setKioskResult(null); setKioskPhone(""); setKioskName(""); }}>Next Patient</button>
            </div>
          </div>
        ) : (
          <form onSubmit={async (e) => {
            e.preventDefault();
            try {
              const r = await request(`/api/public/hospitals/${session.tenant_slug}/kiosk-checkin`, {
                method: "POST",
                body: JSON.stringify({ phone: kioskPhone, full_name: kioskName, chief_complaint: kioskComplaint }),
              });
              setKioskResult(r);
            } catch (err) { notify(err.message); }
          }} className="grid mt-3" style={{ gap: 12, textAlign: "left" }}>
            <Field label="Mobile Number"><input className="input" required placeholder="98XXXXXXXX" value={kioskPhone} onChange={(e) => setKioskPhone(e.target.value)} /></Field>
            <Field label="Full Name (for new patients)"><input className="input" placeholder="e.g. Rajesh Kulkarni" value={kioskName} onChange={(e) => setKioskName(e.target.value)} /></Field>
            <Field label="Reason for Visit"><input className="input" value={kioskComplaint} onChange={(e) => setKioskComplaint(e.target.value)} /></Field>
            <button className="btn btn-primary" type="submit" style={{ padding: "12px", fontSize: 15 }}>Get OPD Token</button>
          </form>
        )}
      </div>
    </div>
  );
}
