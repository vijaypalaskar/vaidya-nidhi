import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

export function EmergencyPage({ notify }) {
  const [cases, setCases] = useState([]);
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState({
    patient_name: "", age_gender: "", phone: "", triage_level: "Yellow",
    chief_complaint: "", is_mlc: false, police_station: "", mlc_number: "", brought_by: "",
  });

  async function load() {
    try { setCases(await request("/api/clinical/emergency")); } catch { setCases([]); }
  }

  useEffect(() => { load(); }, []);

  async function createCase(e) {
    e.preventDefault();
    try {
      const r = await request("/api/clinical/emergency", { method: "POST", body: JSON.stringify(form) });
      notify(`Emergency case ${r.case_no} registered`);
      setOpen(false);
      setForm({ patient_name: "", age_gender: "", phone: "", triage_level: "Yellow", chief_complaint: "", is_mlc: false, police_station: "", mlc_number: "", brought_by: "" });
      load();
    } catch (err) { notify(err.message); }
  }

  async function updateStatus(id, status) {
    await request(`/api/clinical/emergency/${id}`, { method: "PATCH", body: JSON.stringify({ status }) });
    notify(`Case marked ${status}`);
    load();
  }

  const red = cases.filter((c) => c.triage_level === "Red" && c.status === "Active").length;
  const mlc = cases.filter((c) => c.is_mlc).length;
  const active = cases.filter((c) => c.status === "Active").length;

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-3">
        <KPI label="Active Cases" value={active} sub="Currently in Casualty" />
        <KPI label="Critical (Red)" value={red} sub="Immediate resuscitation" />
        <KPI label="MLC Cases" value={mlc} sub="Medico-Legal Register" />
      </div>

      <div className="card">
        <div className="between">
          <div>
            <h3>Emergency, Triage & MLC Register</h3>
            <div className="muted" style={{ fontSize: 12 }}>Fast registration — unknown trauma patients allowed.</div>
          </div>
          <button className="btn btn-danger" onClick={() => setOpen(true)}>+ Quick Emergency Entry</button>
        </div>

        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>Case #</th><th>Patient</th><th>Triage</th><th>Complaint</th><th>MLC / Police</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {cases.map((c) => (
                <tr key={c.id}>
                  <td><strong>{c.case_no}</strong></td>
                  <td><strong>{c.patient_name}</strong><div className="muted" style={{ fontSize: 11 }}>{c.age_gender} · {c.phone || "No phone"}</div></td>
                  <td>
                    <span className="badge" style={{
                      background: c.triage_level === "Red" ? "#FEE2E2" : c.triage_level === "Yellow" ? "#FEF3C7" : "#DCFCE7",
                      color: c.triage_level === "Red" ? "#991B1B" : c.triage_level === "Yellow" ? "#92400E" : "#166534",
                    }}>{c.triage_level}</span>
                  </td>
                  <td>{c.chief_complaint}</td>
                  <td>{c.is_mlc ? <span className="badge badge-warn">MLC {c.mlc_number || "Logged"} · {c.police_station}</span> : "No"}</td>
                  <td><StatusBadge status={c.status} /></td>
                  <td>
                    {c.status === "Active" && (
                      <div className="row">
                        <button className="btn btn-primary" onClick={() => updateStatus(c.id, "Admitted")}>Admit</button>
                        <button className="btn" onClick={() => updateStatus(c.id, "TransferredToOT")}>OT</button>
                        <button className="btn" onClick={() => updateStatus(c.id, "Discharged")}>Discharge</button>
                      </div>
                    )}
                  </td>
                </tr>
              ))}
              {cases.length === 0 && <tr><td colSpan={7} className="muted">No emergency cases logged yet.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>

      <Modal open={open} title="Quick Emergency / Trauma Registration" onClose={() => setOpen(false)}>
        <form onSubmit={createCase} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Patient Name (blank = Unknown)"><input className="input" value={form.patient_name} onChange={(e) => setForm({ ...form, patient_name: e.target.value })} placeholder="Unknown / Trauma" /></Field>
            <Field label="Age / Gender"><input className="input" value={form.age_gender} onChange={(e) => setForm({ ...form, age_gender: e.target.value })} placeholder="35 / M" /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Triage Priority">
              <select className="input" value={form.triage_level} onChange={(e) => setForm({ ...form, triage_level: e.target.value })}>
                <option value="Red">Red (Critical — Immediate)</option>
                <option value="Yellow">Yellow (Urgent)</option>
                <option value="Green">Green (Standard)</option>
              </select>
            </Field>
            <Field label="Phone"><input className="input" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} /></Field>
          </div>
          <Field label="Complaint / Injury"><input className="input" required value={form.chief_complaint} onChange={(e) => setForm({ ...form, chief_complaint: e.target.value })} placeholder="Chest pain / RTA / Fall" /></Field>
          <label className="row"><input type="checkbox" checked={form.is_mlc} onChange={(e) => setForm({ ...form, is_mlc: e.target.checked })} /> Mark as Medico-Legal Case (MLC)</label>
          {form.is_mlc && (
            <div className="grid grid-3" style={{ gap: 8 }}>
              <Field label="Police Station"><input className="input" value={form.police_station} onChange={(e) => setForm({ ...form, police_station: e.target.value })} /></Field>
              <Field label="MLC / FIR #"><input className="input" value={form.mlc_number} onChange={(e) => setForm({ ...form, mlc_number: e.target.value })} /></Field>
              <Field label="Brought By"><input className="input" value={form.brought_by} onChange={(e) => setForm({ ...form, brought_by: e.target.value })} /></Field>
            </div>
          )}
          <button className="btn btn-danger" type="submit">Register Emergency Case</button>
        </form>
      </Modal>
    </div>
  );
}
