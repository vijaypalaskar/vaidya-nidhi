import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge } from "../../components/ui.jsx";

export function IpdPage({ wards, admissions, patients, onRefresh, notify }) {
  const [admitOpen, setAdmitOpen] = useState(false);
  const [dischargeTarget, setDischargeTarget] = useState(null);
  const [checkTarget, setCheckTarget] = useState(null);
  const [nursingTarget, setNursingTarget] = useState(null);
  const [nursingData, setNursingData] = useState({ vitals: [], mar: [] });
  const [vitalForm, setVitalForm] = useState({ temp_f: 98.6, bp_systolic: 120, bp_diastolic: 80, pulse: 76, spo2: 98, fluid_in_ml: 200, fluid_out_ml: 150, notes: "" });
  const [marForm, setMarForm] = useState({ drug_name: "", dose: "500mg", route: "Oral", status: "Given" });
  const [admitCL, setAdmitCL] = useState({ id_verified: true, consent_signed: true, allergies_recorded: true, vitals_baseline: true, deposit_collected: true });
  const [dischargeCL, setDischargeCL] = useState({ doctor: false, nursing: false, pharmacy: false, billing: false, security: false });
  const [forceOverride, setForceOverride] = useState(false);
  const [summary, setSummary] = useState("");
  const [wristband, setWristband] = useState(null);
  const [form, setForm] = useState({ patient_id: "", bed_id: "", admission_type: "Routine", diagnosis: "", diet_order: "Normal" });

  function parseCL(val, fallback) {
    if (!val) return fallback;
    try {
      const obj = typeof val === "string" ? JSON.parse(val) : val;
      return { ...fallback, ...obj };
    } catch {
      return fallback;
    }
  }

  function openChecklists(a) {
    setCheckTarget(a);
    setAdmitCL(parseCL(a.admit_checklist, { id_verified: false, consent_signed: false, allergies_recorded: false, vitals_baseline: false, deposit_collected: false }));
    setDischargeCL(parseCL(a.discharge_checklist, { doctor: false, nursing: false, pharmacy: false, billing: false, security: false }));
  }

  async function saveChecklists() {
    if (!checkTarget) return;
    try {
      await request(`/api/clinical/admissions/${checkTarget.id}/checklists`, {
        method: "PUT",
        body: JSON.stringify({ admit_checklist: admitCL, discharge_checklist: dischargeCL }),
      });
      notify(`Checklists saved for ${checkTarget.ipd_number}`);
      setCheckTarget(null);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  async function openNursing(a) {
    setNursingTarget(a);
    try {
      const d = await request(`/api/clinical/admissions/${a.id}/nursing`);
      setNursingData(d);
    } catch {
      setNursingData({ vitals: [], mar: [] });
    }
  }

  async function saveVitals(e) {
    e.preventDefault();
    if (!nursingTarget) return;
    try {
      await request(`/api/clinical/admissions/${nursingTarget.id}/vitals`, {
        method: "POST",
        body: JSON.stringify({
          ...vitalForm,
          temp_f: Number(vitalForm.temp_f), bp_systolic: Number(vitalForm.bp_systolic),
          bp_diastolic: Number(vitalForm.bp_diastolic), pulse: Number(vitalForm.pulse),
          spo2: Number(vitalForm.spo2), fluid_in_ml: Number(vitalForm.fluid_in_ml),
          fluid_out_ml: Number(vitalForm.fluid_out_ml),
        }),
      });
      notify("Nursing vitals & fluid I/O recorded");
      openNursing(nursingTarget);
    } catch (err) { notify(err.message); }
  }

  async function saveMAR(e) {
    e.preventDefault();
    if (!nursingTarget) return;
    try {
      await request(`/api/clinical/admissions/${nursingTarget.id}/mar`, { method: "POST", body: JSON.stringify(marForm) });
      notify("MAR medication dose signed");
      setMarForm({ drug_name: "", dose: "500mg", route: "Oral", status: "Given" });
      openNursing(nursingTarget);
    } catch (err) { notify(err.message); }
  }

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
        body: JSON.stringify({ discharge_summary: summary, force_override: forceOverride }),
      });
      notify(`Discharged! Gate-Pass: ${res.gate_pass_code} · Housekeeping alerted`);
      setDischargeTarget(null);
      setSummary("");
      setForceOverride(false);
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
                    <div className="row">
                      <button className="btn" onClick={() => openChecklists(a)}>Checklists</button>
                      <button className="btn" onClick={() => openNursing(a)}>Vitals/MAR</button>
                      <button className="btn" onClick={() => setWristband(a)}>Wristband</button>
                      {a.status === "Admitted" ? (
                        <button className="btn btn-primary" onClick={() => { setDischargeTarget(a); setSummary(a.discharge_summary || ""); }}>Discharge</button>
                      ) : (
                        <a className="btn" href={`/api/pdf/discharge/${a.id}`} target="_blank" rel="noreferrer">{a.gate_pass_code || "PDF"}</a>
                      )}
                    </div>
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
          <label className="row" style={{ fontSize: 12.5 }}>
            <input type="checkbox" checked={forceOverride} onChange={(e) => setForceOverride(e.target.checked)} />
            Admin override (bypass pending 5-dept checklist lock)
          </label>
          <button className="btn btn-primary" onClick={confirmDischarge}>Confirm Discharge & Generate Gate-Pass</button>
        </div>
      </Modal>

      <Modal open={Boolean(checkTarget)} title={`Admission & Discharge Checklist — ${checkTarget?.ipd_number || ""}`} onClose={() => setCheckTarget(null)}>
        <div className="grid grid-2" style={{ gap: 16 }}>
          <div>
            <h4>Admit Checklist</h4>
            <div className="grid mt-1" style={{ gap: 8 }}>
              {Object.entries(admitCL).map(([k, v]) => (
                <label key={k} className="row" style={{ fontSize: 13 }}>
                  <input type="checkbox" checked={Boolean(v)} onChange={(e) => setAdmitCL({ ...admitCL, [k]: e.target.checked })} />
                  {k.replaceAll("_", " ")}
                </label>
              ))}
            </div>
          </div>
          <div>
            <h4>Discharge Clearance</h4>
            <div className="grid mt-1" style={{ gap: 8 }}>
              {["doctor", "nursing", "pharmacy", "billing", "security"].map((dept) => (
                <label key={dept} className="row" style={{ fontSize: 13 }}>
                  <input type="checkbox" checked={Boolean(dischargeCL[dept])} onChange={(e) => setDischargeCL({ ...dischargeCL, [dept]: e.target.checked })} />
                  {dept.toUpperCase()} cleared
                </label>
              ))}
            </div>
          </div>
        </div>
        <button className="btn btn-primary mt-3" onClick={saveChecklists}>Save Checklists</button>
      </Modal>

      <Modal open={Boolean(nursingTarget)} title={`Nursing Chart — ${nursingTarget?.patient_name || ""}`} onClose={() => setNursingTarget(null)}>
        <div className="grid grid-2" style={{ gap: 14 }}>
          <form onSubmit={saveVitals} className="grid" style={{ gap: 8 }}>
            <h4>Record Vitals / Fluid I/O</h4>
            <div className="grid grid-3" style={{ gap: 6 }}>
              <Field label="Temp °F"><input className="input" type="number" step="0.1" value={vitalForm.temp_f} onChange={(e) => setVitalForm({ ...vitalForm, temp_f: e.target.value })} /></Field>
              <Field label="BP Sys"><input className="input" type="number" value={vitalForm.bp_systolic} onChange={(e) => setVitalForm({ ...vitalForm, bp_systolic: e.target.value })} /></Field>
              <Field label="BP Dia"><input className="input" type="number" value={vitalForm.bp_diastolic} onChange={(e) => setVitalForm({ ...vitalForm, bp_diastolic: e.target.value })} /></Field>
            </div>
            <div className="grid grid-2" style={{ gap: 6 }}>
              <Field label="Pulse"><input className="input" type="number" value={vitalForm.pulse} onChange={(e) => setVitalForm({ ...vitalForm, pulse: e.target.value })} /></Field>
              <Field label="SpO2 %"><input className="input" type="number" value={vitalForm.spo2} onChange={(e) => setVitalForm({ ...vitalForm, spo2: e.target.value })} /></Field>
            </div>
            <div className="grid grid-2" style={{ gap: 6 }}>
              <Field label="Fluid In (ml)"><input className="input" type="number" value={vitalForm.fluid_in_ml} onChange={(e) => setVitalForm({ ...vitalForm, fluid_in_ml: e.target.value })} /></Field>
              <Field label="Fluid Out (ml)"><input className="input" type="number" value={vitalForm.fluid_out_ml} onChange={(e) => setVitalForm({ ...vitalForm, fluid_out_ml: e.target.value })} /></Field>
            </div>
            <Field label="Notes"><input className="input" value={vitalForm.notes} onChange={(e) => setVitalForm({ ...vitalForm, notes: e.target.value })} /></Field>
            <button className="btn btn-primary" type="submit">Log Vitals</button>
          </form>
          <form onSubmit={saveMAR} className="grid" style={{ gap: 8 }}>
            <h4>Medication Administration (MAR)</h4>
            <Field label="Drug Name"><input className="input" required value={marForm.drug_name} onChange={(e) => setMarForm({ ...marForm, drug_name: e.target.value })} placeholder="Inj Ceftriaxone 1g" /></Field>
            <div className="grid grid-2" style={{ gap: 6 }}>
              <Field label="Dose"><input className="input" value={marForm.dose} onChange={(e) => setMarForm({ ...marForm, dose: e.target.value })} /></Field>
              <Field label="Route"><select className="input" value={marForm.route} onChange={(e) => setMarForm({ ...marForm, route: e.target.value })}><option>Oral</option><option>IV</option><option>IM</option><option>SC</option></select></Field>
            </div>
            <Field label="Status"><select className="input" value={marForm.status} onChange={(e) => setMarForm({ ...marForm, status: e.target.value })}><option>Given</option><option>Scheduled</option><option>Held</option><option>Refused</option></select></Field>
            <button className="btn btn-primary" type="submit">Sign MAR Dose</button>
          </form>
        </div>
        <div className="mt-3 muted" style={{ fontSize: 12 }}>
          Recent Vitals ({nursingData.vitals.length}): {nursingData.vitals.slice(0, 3).map((v) => `${v.bp}, SpO2 ${v.spo2}%`).join(" · ") || "None"}
          <br />
          Recent MAR ({nursingData.mar.length}): {nursingData.mar.slice(0, 3).map((m) => `${m.drug_name} (${m.status})`).join(" · ") || "None"}
        </div>
      </Modal>

      <Modal open={Boolean(wristband)} title="Patient QR Wristband (Thermal Print)" onClose={() => setWristband(null)}>
        {wristband && (
          <div className="thermal-slip" style={{ border: "2px dashed var(--border)", padding: 14, borderRadius: 10, textAlign: "center" }}>
            <div style={{ fontWeight: 700, fontSize: 16 }}>{wristband.patient_name}</div>
            <div className="muted" style={{ fontSize: 12 }}>UHID: <strong>{wristband.uhid}</strong> · IPD: <strong>{wristband.ipd_number}</strong></div>
            <div className="mt-1">Bed: <strong>{wristband.bed_code || "Unassigned"}</strong> · Diet: <strong>{wristband.diet_order}</strong></div>
            <div className="mt-2" style={{ display: "inline-block", padding: "10px 14px", border: "2px solid #0f172a", borderRadius: 8, fontFamily: "monospace", letterSpacing: 1 }}>
              QR | {wristband.ipd_number} | {wristband.uhid}
            </div>
            <div className="mt-2">
              <button className="btn btn-primary" onClick={() => window.print()}>🖨 Print 80mm Wristband</button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
