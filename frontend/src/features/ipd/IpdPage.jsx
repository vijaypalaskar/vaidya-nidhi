import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge } from "../../components/ui.jsx";

export function IpdPage({ wards, admissions, patients, onRefresh, notify }) {
  const [admitOpen, setAdmitOpen] = useState(false);
  const [dischargeTarget, setDischargeTarget] = useState(null);
  const [summary, setSummary] = useState("");
  const [form, setForm] = useState({ patient_id: "", bed_id: "", admission_type: "Routine", diagnosis: "", diet_order: "Normal" });

  const allBeds = wards.flatMap((w) => (w.beds || []).map((b) => ({ ...b, ward_name: w.name })));
  const availableBeds = allBeds.filter((b) => b.status === "Available");

  async function cycleBed(bed) {
    const next = bed.status === "Available" ? "Occupied" : bed.status === "Occupied" ? "Cleaning" : "Available";
    try {
      await request(`/api/clinical/beds/${bed.id}/status`, { method: "POST", body: JSON.stringify({ status: next }) });
      notify(`${bed.bed_code} → ${next}`);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  async function admitPatient(e) {
    e.preventDefault();
    try {
      await request("/api/clinical/admissions", {
        method: "POST",
        body: JSON.stringify({ ...form, patient_id: Number(form.patient_id), bed_id: Number(form.bed_id || 0) }),
      });
      notify("Patient admitted & bed marked Occupied");
      setAdmitOpen(false);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  async function aiSummary() {
    if (!dischargeTarget) return;
    try {
      const res = await request("/api/ai/discharge-summary", {
        method: "POST",
        body: JSON.stringify({ patient_name: dischargeTarget.patient_name, diagnosis: dischargeTarget.diagnosis, hospital_course: "Recovered smoothly under ward care.", medications: "Continue oral medications as advised." }),
      });
      setSummary(res.summary);
    } catch (err) {
      notify(err.message);
    }
  }

  async function confirmDischarge() {
    if (!dischargeTarget) return;
    try {
      const res = await request(`/api/clinical/admissions/${dischargeTarget.id}/discharge`, {
        method: "POST",
        body: JSON.stringify({ discharge_summary: summary }),
      });
      notify(`Discharged! Gate-Pass: ${res.gate_pass_code} · Housekeeping alerted`);
      setDischargeTarget(null);
      setSummary("");
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="between">
        <div className="muted">Click any bed tile to cycle status (Available → Occupied → Cleaning)</div>
        <button className="btn btn-primary" onClick={() => setAdmitOpen(true)}>+ Admit Patient</button>
      </div>

      <div className="grid grid-2">
        {wards.map((w) => (
          <div className="card" key={w.id}>
            <div className="between">
              <h3>{w.name}</h3>
              <span className="badge badge-brand">{w.ward_type} · ₹{w.daily_rate_inr}/day</span>
            </div>
            <div className="grid grid-4 mt-2" style={{ gap: 10 }}>
              {(w.beds || []).map((b) => (
                <div key={b.id} className={`bed-tile bed-${b.status}`} onClick={() => cycleBed(b)}>
                  <span>{b.bed_code}</span>
                  <span style={{ fontSize: 11 }}>{b.status}</span>
                </div>
              ))}
            </div>
          </div>
        ))}
      </div>

      <div className="card">
        <h3>Active & Recent Admissions</h3>
        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>IPD #</th><th>Patient</th><th>Bed</th><th>Type</th><th>Diet</th><th>Diagnosis</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {admissions.map((a) => (
                <tr key={a.id}>
                  <td><strong>{a.ipd_number}</strong></td>
                  <td>{a.patient_name}<div className="muted" style={{ fontSize: 11 }}>{a.uhid}</div></td>
                  <td>{a.bed_code || "-"}</td>
                  <td>{a.admission_type}</td>
                  <td><span className="badge badge-brand">{a.diet_order}</span></td>
                  <td>{a.diagnosis}</td>
                  <td><StatusBadge status={a.status} /></td>
                  <td>
                    {a.status === "Admitted" ? (
                      <button className="btn" onClick={() => { setDischargeTarget(a); setSummary(a.discharge_summary || ""); }}>Discharge</button>
                    ) : (
                      <a className="btn" href={`/api/pdf/discharge/${a.id}`} target="_blank" rel="noreferrer">{a.gate_pass_code || "PDF"}</a>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <Modal open={admitOpen} title="Admit Patient to IPD" onClose={() => setAdmitOpen(false)}>
        <form onSubmit={admitPatient} className="grid" style={{ gap: 10 }}>
          <Field label="Patient">
            <select className="input" required value={form.patient_id} onChange={(e) => setForm({ ...form, patient_id: e.target.value })}>
              <option value="">Select patient...</option>
              {patients.map((p) => <option key={p.id} value={p.id}>{p.full_name} ({p.uhid})</option>)}
            </select>
          </Field>
          <Field label="Available Bed">
            <select className="input" value={form.bed_id} onChange={(e) => setForm({ ...form, bed_id: e.target.value })}>
              <option value="">Assign later</option>
              {availableBeds.map((b) => <option key={b.id} value={b.id}>{b.bed_code} — {b.ward_name}</option>)}
            </select>
          </Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Admission Type"><select className="input" value={form.admission_type} onChange={(e) => setForm({ ...form, admission_type: e.target.value })}><option>Routine</option><option>Emergency</option><option>TPA</option><option>MJPJAY</option></select></Field>
            <Field label="Diet Order"><select className="input" value={form.diet_order} onChange={(e) => setForm({ ...form, diet_order: e.target.value })}><option>Normal</option><option>Diabetic</option><option>Renal</option><option>Soft</option><option>Liquid</option><option>NPO</option></select></Field>
          </div>
          <Field label="Provisional Diagnosis"><input className="input" required value={form.diagnosis} onChange={(e) => setForm({ ...form, diagnosis: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Confirm Admission</button>
        </form>
      </Modal>

      <Modal open={Boolean(dischargeTarget)} title={`Discharge: ${dischargeTarget?.patient_name || ""}`} onClose={() => setDischargeTarget(null)}>
        <div className="grid" style={{ gap: 10 }}>
          <button className="btn" onClick={aiSummary}>✨ Generate AI Discharge Summary</button>
          <textarea className="input" rows={8} value={summary} onChange={(e) => setSummary(e.target.value)} placeholder="Enter or auto-generate discharge summary..." />
          <button className="btn btn-primary" onClick={confirmDischarge}>Confirm Discharge & Generate Gate-Pass</button>
        </div>
      </Modal>
    </div>
  );
}
