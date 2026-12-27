import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";

export function OtLisPage({ otList, icuLogs, diagnostics, admissions, patients, onRefresh, notify, forcedTab = "" }) {
  const [tab, setTab] = useState(forcedTab || "ot");
  useEffect(() => { if (forcedTab) { setTab(forcedTab); if (forcedTab === "cssd") loadCSSD(); } }, [forcedTab]);
  const [cssdList, setCssdList] = useState([]);
  const [cssdOpen, setCssdOpen] = useState(false);
  const [cssdForm, setCssdForm] = useState({ tray_code: "CSSD-GEN-101", autoclave_no: "AC-1", temp_celsius: 134, duration_min: 30, indicator_status: "Pass", tray_status: "Autoclaved" });
  const [otOpen, setOtOpen] = useState(false);

  async function loadCSSD() {
    try { setCssdList(await request("/api/clinical/cssd")); } catch { setCssdList([]); }
  }
  async function saveCSSD(e) {
    e.preventDefault();
    await request("/api/clinical/cssd", { method: "POST", body: JSON.stringify({ ...cssdForm, temp_celsius: Number(cssdForm.temp_celsius), duration_min: Number(cssdForm.duration_min) }) });
    notify("Sterilization cycle logged"); setCssdOpen(false); loadCSSD();
  }
  async function advanceTray(id, tray_status) {
    await request(`/api/clinical/cssd/${id}`, { method: "PATCH", body: JSON.stringify({ tray_status }) });
    loadCSSD();
  }
  const [icuOpen, setIcuOpen] = useState(false);
  const [diagOpen, setDiagOpen] = useState(false);
  const [hl7Open, setHl7Open] = useState(false);
  const [hl7Form, setHl7Form] = useState({
    protocol: "HL7",
    sample_barcode: "SMP-26001",
    payload: "MSH|^~\\&|ANALYZER|LAB|VN|EWH|20261228||ORU^R01|1|P|2.5\nOBR|1|ORD1|SMP-26001|CBC\nOBX|1|NM|WBC^WBC||7.4|10^3/uL|4.0-11.0|N\nOBX|2|NM|HGB^Hemoglobin||13.2|g/dL|12.0-16.0|N",
  });
  const [whoTarget, setWhoTarget] = useState(null);

  async function ingestAnalyzer(e) {
    e.preventDefault();
    try {
      const r = await request("/api/clinical/diagnostics/analyzer-ingest", {
        method: "POST",
        body: JSON.stringify(hl7Form),
      });
      notify(`Parsed ${r.parsed_count} ${r.protocol} result(s) · ${r.matched ? "Matched order #" + r.order_id : "No matching barcode"}`);
      setHl7Open(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }
  const [whoForm, setWhoForm] = useState({ sign_in_identity: false, sign_in_consent: false, time_out_site_marked: false, time_out_antibiotic: false, sign_out_sponge_count: false, sign_out_specimen_labeled: false, status: "PreOp" });
  const [otForm, setOtForm] = useState({ patient_id: "", ot_room: "OT-1", procedure_name: "", cssd_tray_code: "CSSD-GEN-101" });

  function openWHO(o) {
    setWhoTarget(o);
    let parsed = {};
    try { parsed = typeof o.who_checklist === "string" ? JSON.parse(o.who_checklist || "{}") : (o.who_checklist || {}); } catch {}
    setWhoForm({
      sign_in_identity: Boolean(parsed.sign_in_identity),
      sign_in_consent: Boolean(parsed.sign_in_consent),
      time_out_site_marked: Boolean(parsed.time_out_site_marked),
      time_out_antibiotic: Boolean(parsed.time_out_antibiotic),
      sign_out_sponge_count: Boolean(parsed.sign_out_sponge_count),
      sign_out_specimen_labeled: Boolean(parsed.sign_out_specimen_labeled),
      status: o.status || "PreOp",
    });
  }

  async function saveWHO() {
    if (!whoTarget) return;
    try {
      const { status, ...who_checklist } = whoForm;
      await request(`/api/clinical/ot/${whoTarget.id}/who-checklist`, {
        method: "PATCH",
        body: JSON.stringify({ who_checklist, status }),
      });
      notify("WHO Surgical Safety Checklist saved");
      setWhoTarget(null);
      onRefresh();
    } catch (err) { notify(err.message); }
  }
  const [icuForm, setIcuForm] = useState({ admission_id: "", ventilator_mode: "AC/VC", fio2: 40, spo2: 98, bp_systolic: 120, bp_diastolic: 80, heart_rate: 76, urine_output_ml: 450, notes: "" });
  const [diagForm, setDiagForm] = useState({ patient_id: "", order_kind: "LIS", test_name: "CBC + CRP", is_home_collection: false, collection_address: "" });

  async function saveOT(e) {
    e.preventDefault();
    try {
      await request("/api/clinical/ot", { method: "POST", body: JSON.stringify({ ...otForm, patient_id: Number(otForm.patient_id) }) });
      notify("Surgery scheduled with CSSD tray linked");
      setOtOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function saveICU(e) {
    e.preventDefault();
    try {
      await request("/api/clinical/icu", {
        method: "POST",
        body: JSON.stringify({
          ...icuForm, admission_id: Number(icuForm.admission_id),
          fio2: Number(icuForm.fio2), spo2: Number(icuForm.spo2),
          bp_systolic: Number(icuForm.bp_systolic), bp_diastolic: Number(icuForm.bp_diastolic),
          heart_rate: Number(icuForm.heart_rate), urine_output_ml: Number(icuForm.urine_output_ml),
        }),
      });
      notify("ICU ventilator & vitals log recorded");
      setIcuOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function saveDiag(e) {
    e.preventDefault();
    try {
      const r = await request("/api/clinical/diagnostics", { method: "POST", body: JSON.stringify({ ...diagForm, patient_id: Number(diagForm.patient_id) }) });
      notify(`Order created · Barcode ${r.sample_barcode}`);
      setDiagOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function approveDiag(id) {
    try {
      await request(`/api/clinical/diagnostics/${id}`, { method: "PATCH", body: JSON.stringify({ status: "Approved" }) });
      notify("Report verified & approved");
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="card">
      <div className="between">
        {!forcedTab ? (
        <Tabs active={tab} onChange={(t) => { setTab(t); if (t === "cssd") loadCSSD(); }} items={[
          { id: "ot", label: `Surgery Schedule (${otList.length})` },
          { id: "icu", label: `ICU Monitoring (${icuLogs.length})` },
          { id: "diag", label: `Lab & Scans (${diagnostics.length})` },
          { id: "cssd", label: `CSSD Sterilization (${cssdList.length})` },
        ]} />
        ) : <div className="muted" style={{ fontSize: 13 }}>Diagnostics, OT & Sterilization</div>}
        <div className="row">
          {tab === "ot" && <button className="btn btn-primary" onClick={() => setOtOpen(true)}>+ Schedule OT</button>}
          {tab === "cssd" && <button className="btn btn-primary" onClick={() => setCssdOpen(true)}>+ Log Autoclave Cycle</button>}
          {tab === "icu" && <button className="btn btn-primary" onClick={() => setIcuOpen(true)}>+ Record ICU Log</button>}
          {tab === "diag" && (
            <>
              <button className="btn" onClick={() => setHl7Open(true)}>Import Lab Results</button>
              <a className="btn" href="http://localhost:8042/ui/app/" target="_blank" rel="noreferrer">View Scans</a>
              <button className="btn btn-primary" onClick={() => setDiagOpen(true)}>+ Order Lab / Scan</button>
            </>
          )}
        </div>
      </div>

      {tab === "cssd" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Batch</th><th>Tray Code</th><th>Autoclave</th><th>Temp / Time</th><th>Indicator</th><th>Tray Status</th><th>Action</th></tr></thead>
            <tbody>
              {cssdList.map((c) => (
                <tr key={c.id}>
                  <td><strong>{c.batch_code}</strong></td><td>{c.tray_code}</td><td>{c.autoclave_no}</td><td>{c.temp_celsius}°C / {c.duration_min}m</td>
                  <td><StatusBadge status={c.indicator_status} /></td><td><StatusBadge status={c.tray_status} /></td>
                  <td>{c.tray_status === "Autoclaved" && <button className="btn btn-primary" onClick={() => advanceTray(c.id, "Issued")}>Issue to OT</button>}</td>
                </tr>
              ))}
              {cssdList.length === 0 && <tr><td colSpan={7} className="muted">No sterilization cycles logged yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "ot" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>OT Room</th><th>Patient</th><th>Procedure</th><th>Surgeon</th><th>CSSD Tray</th><th>Status</th><th>WHO Safety</th></tr></thead>
            <tbody>{otList.map((o) => <tr key={o.id}><td><strong>{o.ot_room}</strong></td><td>{o.patient_name}</td><td>{o.procedure_name}</td><td>{o.surgeon_username}</td><td><span className="badge badge-brand">{o.cssd_tray_code}</span></td><td><StatusBadge status={o.status} /></td><td><button className="btn" onClick={() => openWHO(o)}>WHO Checklist</button></td></tr>)}</tbody>
          </table>
        </div>
      )}

      {tab === "icu" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>IPD</th><th>Patient</th><th>Vent Mode</th><th>FiO2 / SpO2</th><th>BP / HR</th><th>Urine</th><th>Notes</th></tr></thead>
            <tbody>{icuLogs.map((l) => <tr key={l.id}><td>{l.ipd_number}</td><td>{l.patient_name}</td><td>{l.ventilator_mode}</td><td>{l.fio2}% / {l.spo2}%</td><td>{l.bp} / {l.heart_rate}</td><td>{l.urine_output_ml} ml</td><td>{l.notes}</td></tr>)}</tbody>
          </table>
        </div>
      )}

      {tab === "diag" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Barcode</th><th>Kind</th><th>Patient</th><th>Test</th><th>Home?</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {diagnostics.map((d) => (
                <tr key={d.id}>
                  <td><strong>{d.sample_barcode}</strong></td><td>{d.order_kind}</td><td>{d.patient_name}</td><td>{d.test_name}</td>
                  <td>{d.is_home_collection ? "Yes" : "No"}</td><td><StatusBadge status={d.status} /></td>
                  <td>{d.status !== "Approved" && <button className="btn" onClick={() => approveDiag(d.id)}>Approve</button>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <Modal open={otOpen} title="Schedule Surgery / Cath Lab" onClose={() => setOtOpen(false)}>
        <form onSubmit={saveOT} className="grid" style={{ gap: 10 }}>
          <Field label="Patient"><select className="input" required value={otForm.patient_id} onChange={(e) => setOtForm({ ...otForm, patient_id: e.target.value })}><option value="">Select...</option>{patients.map((p) => <option key={p.id} value={p.id}>{p.full_name}</option>)}</select></Field>
          <Field label="OT / Cath Room"><input className="input" required value={otForm.ot_room} onChange={(e) => setOtForm({ ...otForm, ot_room: e.target.value })} /></Field>
          <Field label="Procedure"><input className="input" required value={otForm.procedure_name} onChange={(e) => setOtForm({ ...otForm, procedure_name: e.target.value })} /></Field>
          <Field label="CSSD Sterile Tray Code"><input className="input" value={otForm.cssd_tray_code} onChange={(e) => setOtForm({ ...otForm, cssd_tray_code: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Schedule</button>
        </form>
      </Modal>

      <Modal open={icuOpen} title="Record ICU Ventilator & Vitals Log" onClose={() => setIcuOpen(false)}>
        <form onSubmit={saveICU} className="grid" style={{ gap: 10 }}>
          <Field label="IPD Admission"><select className="input" required value={icuForm.admission_id} onChange={(e) => setIcuForm({ ...icuForm, admission_id: e.target.value })}><option value="">Select...</option>{admissions.map((a) => <option key={a.id} value={a.id}>{a.ipd_number} — {a.patient_name}</option>)}</select></Field>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Mode"><input className="input" value={icuForm.ventilator_mode} onChange={(e) => setIcuForm({ ...icuForm, ventilator_mode: e.target.value })} /></Field>
            <Field label="FiO2 %"><input className="input" type="number" value={icuForm.fio2} onChange={(e) => setIcuForm({ ...icuForm, fio2: e.target.value })} /></Field>
            <Field label="SpO2 %"><input className="input" type="number" value={icuForm.spo2} onChange={(e) => setIcuForm({ ...icuForm, spo2: e.target.value })} /></Field>
          </div>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="BP Sys"><input className="input" type="number" value={icuForm.bp_systolic} onChange={(e) => setIcuForm({ ...icuForm, bp_systolic: e.target.value })} /></Field>
            <Field label="BP Dia"><input className="input" type="number" value={icuForm.bp_diastolic} onChange={(e) => setIcuForm({ ...icuForm, bp_diastolic: e.target.value })} /></Field>
            <Field label="HR"><input className="input" type="number" value={icuForm.heart_rate} onChange={(e) => setIcuForm({ ...icuForm, heart_rate: e.target.value })} /></Field>
          </div>
          <Field label="Notes"><input className="input" value={icuForm.notes} onChange={(e) => setIcuForm({ ...icuForm, notes: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Save ICU Log</button>
        </form>
      </Modal>

      <Modal open={diagOpen} title="Create LIS / RIS Diagnostic Order" onClose={() => setDiagOpen(false)}>
        <form onSubmit={saveDiag} className="grid" style={{ gap: 10 }}>
          <Field label="Patient"><select className="input" required value={diagForm.patient_id} onChange={(e) => setDiagForm({ ...diagForm, patient_id: e.target.value })}><option value="">Select...</option>{patients.map((p) => <option key={p.id} value={p.id}>{p.full_name}</option>)}</select></Field>
          <Field label="Kind"><select className="input" value={diagForm.order_kind} onChange={(e) => setDiagForm({ ...diagForm, order_kind: e.target.value })}><option value="LIS">LIS (Pathology / Lab)</option><option value="RIS">RIS (X-Ray / CT / MRI)</option></select></Field>
          <Field label="Test Name"><input className="input" required value={diagForm.test_name} onChange={(e) => setDiagForm({ ...diagForm, test_name: e.target.value })} /></Field>
          <label className="row"><input type="checkbox" checked={diagForm.is_home_collection} onChange={(e) => setDiagForm({ ...diagForm, is_home_collection: e.target.checked })} /> Assign Home Collection (Phlebotomist App)</label>
          <button className="btn btn-primary" type="submit">Generate Barcode & Order</button>
        </form>
      </Modal>

      <Modal open={Boolean(whoTarget)} title={`WHO Surgical Safety Checklist — ${whoTarget?.procedure_name || ""}`} onClose={() => setWhoTarget(null)}>
        <div className="grid" style={{ gap: 8 }}>
          <strong>Sign In</strong>
          <label className="row"><input type="checkbox" checked={whoForm.sign_in_identity} onChange={(e) => setWhoForm({ ...whoForm, sign_in_identity: e.target.checked })} /> Patient identity & site verified</label>
          <label className="row"><input type="checkbox" checked={whoForm.sign_in_consent} onChange={(e) => setWhoForm({ ...whoForm, sign_in_consent: e.target.checked })} /> Surgical & anesthesia consent signed</label>
          <strong className="mt-1">Time Out</strong>
          <label className="row"><input type="checkbox" checked={whoForm.time_out_site_marked} onChange={(e) => setWhoForm({ ...whoForm, time_out_site_marked: e.target.checked })} /> Surgical site marked</label>
          <label className="row"><input type="checkbox" checked={whoForm.time_out_antibiotic} onChange={(e) => setWhoForm({ ...whoForm, time_out_antibiotic: e.target.checked })} /> Prophylactic antibiotic given</label>
          <strong className="mt-1">Sign Out</strong>
          <label className="row"><input type="checkbox" checked={whoForm.sign_out_sponge_count} onChange={(e) => setWhoForm({ ...whoForm, sign_out_sponge_count: e.target.checked })} /> Instrument / sponge count correct</label>
          <label className="row"><input type="checkbox" checked={whoForm.sign_out_specimen_labeled} onChange={(e) => setWhoForm({ ...whoForm, sign_out_specimen_labeled: e.target.checked })} /> Specimen labeled & logged</label>
          <Field label="OT Status">
            <select className="input" value={whoForm.status} onChange={(e) => setWhoForm({ ...whoForm, status: e.target.value })}>
              <option>Scheduled</option><option>PreOp</option><option>InSurgery</option><option>Completed</option>
            </select>
          </Field>
          <button className="btn btn-primary" onClick={saveWHO}>Save WHO Checklist</button>
        </div>
      </Modal>

      <Modal open={hl7Open} title="Import Results from Lab Machine" onClose={() => setHl7Open(false)}>
        <form onSubmit={ingestAnalyzer} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Protocol">
              <select className="input" value={hl7Form.protocol} onChange={(e) => setHl7Form({ ...hl7Form, protocol: e.target.value })}>
                <option value="HL7">HL7 v2 (ORU^R01 / OBX)</option>
                <option value="ASTM">ASTM E1394 (R| frames)</option>
              </select>
            </Field>
            <Field label="Sample Barcode (optional override)">
              <input className="input" value={hl7Form.sample_barcode} onChange={(e) => setHl7Form({ ...hl7Form, sample_barcode: e.target.value })} />
            </Field>
          </div>
          <Field label="Raw Analyzer Frame">
            <textarea className="input" rows={6} required value={hl7Form.payload} onChange={(e) => setHl7Form({ ...hl7Form, payload: e.target.value })} />
          </Field>
          <button className="btn btn-primary" type="submit">Parse & Post Results to LIS</button>
        </form>
      </Modal>

      <Modal open={cssdOpen} title="Log CSSD Autoclave Sterilization Cycle" onClose={() => setCssdOpen(false)}>
        <form onSubmit={saveCSSD} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Tray Code"><input className="input" required value={cssdForm.tray_code} onChange={(e) => setCssdForm({ ...cssdForm, tray_code: e.target.value })} /></Field>
            <Field label="Autoclave #"><input className="input" value={cssdForm.autoclave_no} onChange={(e) => setCssdForm({ ...cssdForm, autoclave_no: e.target.value })} /></Field>
          </div>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Temp °C"><input className="input" type="number" value={cssdForm.temp_celsius} onChange={(e) => setCssdForm({ ...cssdForm, temp_celsius: e.target.value })} /></Field>
            <Field label="Duration (min)"><input className="input" type="number" value={cssdForm.duration_min} onChange={(e) => setCssdForm({ ...cssdForm, duration_min: e.target.value })} /></Field>
            <Field label="Indicator"><select className="input" value={cssdForm.indicator_status} onChange={(e) => setCssdForm({ ...cssdForm, indicator_status: e.target.value })}><option>Pass</option><option>Fail</option><option>Pending</option></select></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save Cycle</button>
        </form>
      </Modal>
    </div>
  );
}
