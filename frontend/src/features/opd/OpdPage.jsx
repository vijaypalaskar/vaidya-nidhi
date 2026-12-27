import { useState } from "react";
import { request } from "../../lib/api.js";
import { enqueueMutation } from "../../lib/offlineSync.js";
import { Field, StatusBadge } from "../../components/ui.jsx";
import { CsvExportButton, CsvImportButton } from "../../components/CsvTools.jsx";

export function OpdPage({ opd, patients, online, onRefresh, onOfflineAdded, notify }) {
  const [form, setForm] = useState({ full_name: "", phone: "", age_years: 32, gender: "Male", blood_group: "B+", abha_number: "", chief_complaint: "", fee_inr: 600 });
  const [tvMode, setTvMode] = useState(false);

  async function registerPatient(e) {
    e.preventDefault();
    if (!online) {
      await enqueueMutation("patient_opd", "create", form);
      onOfflineAdded();
      notify("Saved offline in IndexedDB — will auto-sync on reconnect");
      return;
    }
    try {
      const p = await request("/api/clinical/patients", {
        method: "POST",
        body: JSON.stringify({
          full_name: form.full_name, phone: form.phone, age_years: Number(form.age_years),
          gender: form.gender, blood_group: form.blood_group, abha_number: form.abha_number,
        }),
      });
      const v = await request("/api/clinical/opd", {
        method: "POST",
        body: JSON.stringify({
          patient_id: p.id, department: "OPD", chief_complaint: form.chief_complaint, fee_inr: Number(form.fee_inr),
        }),
      });
      notify(`UHID ${p.uhid} registered · Token #${v.token_number} issued`);
      setForm({ full_name: "", phone: "", age_years: 32, gender: "Male", blood_group: "B+", abha_number: "", chief_complaint: "", fee_inr: 600 });
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  async function advanceStatus(visit, next) {
    try {
      await request(`/api/clinical/opd/${visit.id}`, { method: "PATCH", body: JSON.stringify({ status: next }) });
      notify(`Token #${visit.token_number} → ${next}`);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  const waiting = opd.filter((v) => v.status === "Waiting" || v.status === "InConsult");

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="between">
        <div className="muted">1-screen registration, instant UHID, ABDM Scan & Share & Live TV Queue</div>
        <div className="row">
          <CsvImportButton
            label="Import Patients CSV"
            title="Bulk Import Patients (CSV / Palash Migration)"
            endpoint="/api/clinical/patients/import"
            templateHeaders="FullName,Phone,Age,Gender,BloodGroup,ABHA"
            sampleRow="Suresh Kulkarni,9822019999,42,Male,B+,91-1234-5678-9012"
            templateFilename="patients-import-template.csv"
            onDone={onRefresh}
            notify={notify}
          />
          <CsvExportButton href="/api/clinical/patients/export.csv" label="Patients CSV" />
          <CsvExportButton href="/api/clinical/opd/export.csv" label="OPD CSV" />
          <button className={`btn ${tvMode ? "btn-primary" : ""}`} onClick={() => setTvMode(!tvMode)}>
            {tvMode ? "Exit TV Queue Mode" : "📺 Waiting-Room TV Mode"}
          </button>
        </div>
      </div>

      {tvMode && (
        <div className="tv-board">
          {waiting.length === 0 && <div>No patients currently in queue.</div>}
          {waiting.map((v) => (
            <div className="tv-token" key={v.id}>
              <div style={{ fontSize: 12, color: "#94a3b8" }}>{v.status === "InConsult" ? "NOW SERVING" : "WAITING"}</div>
              <div className="tv-token-num">#{v.token_number}</div>
              <div style={{ fontWeight: 700 }}>{v.patient_name}</div>
              <div style={{ fontSize: 12, color: "#64748b" }}>{v.doctor_username} · {v.department}</div>
            </div>
          ))}
        </div>
      )}

      <div className="grid grid-2">
        <div className="card">
          <h3>Quick Registration & Token</h3>
          <form onSubmit={registerPatient} className="grid mt-2" style={{ gap: 10 }}>
            <Field label="Patient Full Name"><input className="input" required value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} placeholder="e.g. Mahesh Deshmukh" /></Field>
            <div className="grid grid-2" style={{ gap: 10 }}>
              <Field label="WhatsApp Mobile"><input className="input" required value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} placeholder="98XXXXXXXX" /></Field>
              <Field label="ABHA Number (optional)"><input className="input" value={form.abha_number} onChange={(e) => setForm({ ...form, abha_number: e.target.value })} placeholder="91-XXXX-XXXX-XXXX" /></Field>
            </div>
            <div className="grid grid-3" style={{ gap: 10 }}>
              <Field label="Age"><input className="input" type="number" value={form.age_years} onChange={(e) => setForm({ ...form, age_years: e.target.value })} /></Field>
              <Field label="Gender"><select className="input" value={form.gender} onChange={(e) => setForm({ ...form, gender: e.target.value })}><option>Male</option><option>Female</option><option>Other</option></select></Field>
              <Field label="Consult Fee (₹)"><input className="input" type="number" value={form.fee_inr} onChange={(e) => setForm({ ...form, fee_inr: e.target.value })} /></Field>
            </div>
            <Field label="Chief Complaint"><input className="input" value={form.chief_complaint} onChange={(e) => setForm({ ...form, chief_complaint: e.target.value })} placeholder="Fever, chest pain, follow-up..." /></Field>
            <button className="btn btn-primary" type="submit">{online ? "Register & Issue Token" : "Queue Offline (IndexedDB)"}</button>
          </form>
        </div>

        <div className="card">
          <h3>Live OPD Queue ({opd.length})</h3>
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>#</th><th>Patient</th><th>Channel</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {opd.map((v) => (
                  <tr key={v.id}>
                    <td><strong>#{v.token_number}</strong></td>
                    <td>{v.patient_name}<div className="muted" style={{ fontSize: 11 }}>{v.uhid}</div></td>
                    <td><span className="badge badge-brand">{v.channel}</span></td>
                    <td><StatusBadge status={v.status} /></td>
                    <td>
                      {v.status === "Waiting" && <button className="btn" onClick={() => advanceStatus(v, "InConsult")}>Call</button>}
                      {v.status === "InConsult" && <button className="btn btn-primary" onClick={() => advanceStatus(v, "Completed")}>Done</button>}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="muted mt-2" style={{ fontSize: 12 }}>Total registered UHID records: {patients.length}</div>
        </div>
      </div>
    </div>
  );
}
