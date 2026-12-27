import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";

export function DoctorEmrPage({ opd, onRefresh, notify, forcedTab = "" }) {
  const [tab, setTab] = useState(forcedTab || "consult");
  useEffect(() => { if (forcedTab) setTab(forcedTab); }, [forcedTab]);
  const [selected, setSelected] = useState(opd[0] || null);
  const activeVisit = selected || opd[0] || null;
  const [voiceLang, setVoiceLang] = useState("mr-IN");
  const [transcript, setTranscript] = useState("रुग्णाला ३ दिवसांपासून ताप आणि खोकला आहे. बीपी १२०/८०, SpO2 98%.");
  const [soapResult, setSoapResult] = useState("");
  const [dischargeDraft, setDischargeDraft] = useState("");
  const [timeline, setTimeline] = useState([]);
  const [timelineOpen, setTimelineOpen] = useState(false);

  const [icdQuery, setIcdQuery] = useState("");
  const [icdList, setIcdList] = useState([]);
  const [selectedICD, setSelectedICD] = useState("");
  const [labText, setLabText] = useState("");
  const [rxList, setRxList] = useState([
    { drug: "Tab Paracetamol 650mg", dose: "1-0-1", days: "3 days", timing: "After food" },
  ]);
  const [rxDraft, setRxDraft] = useState({ drug: "", dose: "1-0-1", days: "5 days", timing: "After food" });

  // Doctor Desk Pro lists
  const [schedules, setSchedules] = useState([]);
  const [templates, setTemplates] = useState([]);
  const [consults, setConsults] = useState([]);
  const [schedOpen, setSchedOpen] = useState(false);
  const [tplOpen, setTplOpen] = useState(false);
  const [ccOpen, setCcOpen] = useState(false);
  const [sForm, setSForm] = useState({ day_of_week: "Mon", start_time: "10:00", end_time: "14:00", slot_minutes: 15, opd_fee_inr: 600, is_leave: false, leave_note: "" });
  const [tForm, setTForm] = useState({ name: "", diagnosis: "", icd10_code: "", labs_text: "" });
  const [cForm, setCForm] = useState({ to_doctor: "dr.joshi", department: "Radiology", reason: "" });

  async function loadPro() {
    const safe = (u) => request(u).catch(() => []);
    const [sc, tp, cc, ic] = await Promise.all([
      safe("/api/clinical/doctor-schedules"),
      safe("/api/clinical/rx-templates"),
      safe("/api/clinical/cross-consults"),
      safe("/api/clinical/icd10"),
    ]);
    setSchedules(sc); setTemplates(tp); setConsults(cc); setIcdList(ic);
  }

  useEffect(() => { loadPro(); }, []);

  // Drug-Allergy live check
  const patientAllergy = String(activeVisit?.allergies || "").trim();
  const hasAllergyMatch = patientAllergy && patientAllergy.toLowerCase() !== "none" &&
    rxList.some((r) => r.drug.toLowerCase().includes(patientAllergy.toLowerCase()));

  function startDictation() {
    const SR = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!SR) return notify("Voice typing not supported on this browser — type notes directly");
    const rec = new SR();
    rec.lang = voiceLang;
    rec.onresult = (ev) => setTranscript((prev) => `${prev} ${ev.results[0][0].transcript}`.trim());
    rec.start();
    notify(`Listening (${voiceLang})...`);
  }

  async function generateSOAP() {
    try {
      const res = await request("/api/ai/soap-from-voice", { method: "POST", body: JSON.stringify({ transcript, language: voiceLang }) });
      setSoapResult(res.soap_text || JSON.stringify(res.soap, null, 2));
      notify(`Clinical note drafted`);
    } catch (err) { notify(err.message); }
  }

  async function generateDischarge() {
    try {
      const res = await request("/api/ai/discharge-summary", {
        method: "POST",
        body: JSON.stringify({
          patient_name: activeVisit?.patient_name || "Patient",
          diagnosis: activeVisit?.chief_complaint || "Clinical evaluation",
          hospital_course: "Managed conservatively; vitals stable at discharge.",
          medications: rxList.map((r) => `${r.drug} (${r.dose} x ${r.days})`).join(", "),
        }),
      });
      setDischargeDraft(res.summary);
      notify(`Discharge summary drafted`);
    } catch (err) { notify(err.message); }
  }

  async function loadTimeline() {
    if (!activeVisit?.patient_id) return notify("Select a patient first");
    try {
      setTimeline(await request(`/api/clinical/patients/${activeVisit.patient_id}/timeline`));
      setTimelineOpen(true);
    } catch (err) { notify(err.message); }
  }

  function addRx(e) {
    e.preventDefault();
    if (!rxDraft.drug.trim()) return;
    setRxList([...rxList, rxDraft]);
    setRxDraft({ drug: "", dose: "1-0-1", days: "5 days", timing: "After food" });
  }

  async function saveConsultation() {
    if (!activeVisit) return notify("Select a patient first");
    try {
      await request(`/api/clinical/opd/${activeVisit.id}`, {
        method: "PATCH",
        body: JSON.stringify({ status: "Completed", soap_notes: { transcript, structured: soapResult, icd10: selectedICD }, prescriptions: rxList }),
      });
      notify(`Saved consultation & prescription for ${activeVisit.patient_name}`);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function sendToPharmacyAndLab() {
    if (!activeVisit) return notify("Select a patient first");
    try {
      const labTests = labText.split(",").map((s) => s.trim()).filter(Boolean);
      const r = await request(`/api/clinical/opd/${activeVisit.id}/push-orders`, {
        method: "POST",
        body: JSON.stringify({ icd10_code: selectedICD, medicines: rxList.map((x) => ({ name: `${x.drug} (${x.dose}, ${x.days})` })), lab_tests: labTests }),
      });
      notify(`Sent to Pharmacy (#${r.pharmacy_order_id || "-"}) & created ${r.labs_created} Lab Order(s)`);
      setLabText("");
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function saveSchedule(e) {
    e.preventDefault();
    await request("/api/clinical/doctor-schedules", { method: "POST", body: JSON.stringify({ ...sForm, slot_minutes: Number(sForm.slot_minutes), opd_fee_inr: Number(sForm.opd_fee_inr) }) });
    notify("OPD slot schedule saved"); setSchedOpen(false); loadPro();
  }

  async function saveTemplate(e) {
    e.preventDefault();
    await request("/api/clinical/rx-templates", {
      method: "POST",
      body: JSON.stringify({
        name: tForm.name, diagnosis: tForm.diagnosis, icd10_code: tForm.icd10_code,
        medicines: rxList,
        lab_tests: tForm.labs_text.split(",").map((s) => s.trim()).filter(Boolean),
      }),
    });
    notify("Favorite Rx template saved"); setTplOpen(false); loadPro();
  }

  function applyTemplate(tpl) {
    try {
      const meds = typeof tpl.medicines === "string" ? JSON.parse(tpl.medicines) : tpl.medicines;
      if (Array.isArray(meds)) setRxList(meds);
      const labs = typeof tpl.lab_tests === "string" ? JSON.parse(tpl.lab_tests) : tpl.lab_tests;
      if (Array.isArray(labs)) setLabText(labs.join(", "));
      if (tpl.icd10_code) setSelectedICD(tpl.icd10_code);
      setTab("consult");
      notify(`Applied template: ${tpl.name}`);
    } catch {}
  }

  async function saveConsult(e) {
    e.preventDefault();
    await request("/api/clinical/cross-consults", { method: "POST", body: JSON.stringify({ ...cForm, patient_id: activeVisit?.patient_id || 0 }) });
    notify("Cross-consultation sent"); setCcOpen(false); loadPro();
  }

  return (
    <div className="grid" style={{ gap: 14 }}>
      <div className="card" style={{ padding: 12 }}>
        <div className="between">
          {!forcedTab ? (
          <Tabs active={tab} onChange={setTab} items={[
            { id: "consult", label: "Consultation" },
            { id: "schedule", label: `My Schedule (${schedules.length})` },
            { id: "templates", label: `Rx Templates (${templates.length})` },
            { id: "consults", label: `Referrals (${consults.length})` },
          ]} />
          ) : <div className="muted" style={{ fontSize: 13 }}>Doctor Clinical Desk</div>}
          <div className="row">
            {tab === "schedule" && <button className="btn btn-primary" onClick={() => setSchedOpen(true)}>+ Add Slot / Leave</button>}
            {tab === "templates" && <button className="btn btn-primary" onClick={() => setTplOpen(true)}>+ Save Current Rx as Template</button>}
            {tab === "consults" && <button className="btn btn-primary" onClick={() => setCcOpen(true)}>+ Request Referral</button>}
          </div>
        </div>
      </div>

      {tab === "consult" && (
        <div className="emr-3col">
          <div className="card">
            <h3>Waiting Queue</h3>
            <div className="mt-2" style={{ display: "grid", gap: 8 }}>
              {opd.map((v) => (
                <button key={v.id} type="button" onClick={() => setSelected(v)} className="card" style={{
                  padding: 10, textAlign: "left", cursor: "pointer",
                  borderColor: activeVisit?.id === v.id ? "var(--brand)" : "var(--border)",
                  background: activeVisit?.id === v.id ? "var(--brand-soft)" : "var(--surface)",
                }}>
                  <div className="between"><strong>#{v.token_number} {v.patient_name}</strong><StatusBadge status={v.status} /></div>
                  <div className="muted" style={{ fontSize: 11.5 }}>{v.uhid} · {v.age_years}y/{v.gender}</div>
                  {v.allergies && v.allergies !== "None" && <span className="badge badge-warn mt-1">Allergy: {v.allergies}</span>}
                </button>
              ))}
            </div>
          </div>

          <div className="card">
            <div className="between">
              <div>
                <h3>{activeVisit ? activeVisit.patient_name : "Select Patient"}</h3>
                <div className="muted" style={{ fontSize: 12 }}>Voice Notes (Marathi / Hindi / English)</div>
              </div>
              <select className="input" style={{ width: 120 }} value={voiceLang} onChange={(e) => setVoiceLang(e.target.value)}>
                <option value="mr-IN">Marathi</option><option value="hi-IN">Hindi</option><option value="en-IN">English</option>
              </select>
            </div>
            {hasAllergyMatch && (
              <div className="card mt-2" style={{ background: "#FEE2E2", color: "#991B1B", borderColor: "#FCA5A5", padding: 10, fontSize: 13 }}>
                ⚠ <strong>Allergy Warning:</strong> Patient is allergic to <strong>{patientAllergy}</strong>. Review medicines before signing!
              </div>
            )}
            <div className="mt-2">
              <Field label="Diagnosis Code (ICD-10)">
                <div className="row" style={{ flexWrap: "nowrap" }}>
                  <input className="input" placeholder="Search fever, diabetes, angina..." value={icdQuery} onChange={(e) => setIcdQuery(e.target.value)} />
                  <select className="input" value={selectedICD} onChange={(e) => setSelectedICD(e.target.value)}>
                    <option value="">Select code...</option>
                    {icdList.filter((i) => !icdQuery || i.label.toLowerCase().includes(icdQuery.toLowerCase()) || i.code.toLowerCase().includes(icdQuery.toLowerCase())).map((i) => (
                      <option key={i.code} value={i.code}>{i.code} — {i.label}</option>
                    ))}
                  </select>
                </div>
              </Field>
            </div>
            <div className="mt-2">
              <Field label="Doctor Notes / Voice Dictation">
                <textarea className="input" rows={4} value={transcript} onChange={(e) => setTranscript(e.target.value)} />
              </Field>
            </div>
            <div className="row mt-2">
              <button className="btn" type="button" onClick={startDictation}>🎙 Dictate</button>
              <button className="btn btn-primary" type="button" onClick={generateSOAP}>✨ Draft Clinical Note</button>
              <button className="btn" type="button" onClick={generateDischarge}>📝 Discharge Draft</button>
              <button className="btn" type="button" onClick={loadTimeline}>🕒 Past Visits</button>
            </div>
            {timelineOpen && (
              <div className="card mt-2" style={{ padding: 10, background: "var(--surface-subtle)", maxHeight: 160, overflowY: "auto" }}>
                <div className="between"><strong style={{ fontSize: 12 }}>Past Visits ({timeline.length})</strong><button className="btn" style={{ padding: "2px 6px", fontSize: 11 }} onClick={() => setTimelineOpen(false)}>Close</button></div>
                {timeline.map((ev, i) => <div key={i} style={{ fontSize: 12, padding: "4px 6px" }}><span className="badge badge-brand">{ev.kind}</span> <strong>{ev.title}</strong> · {ev.status}</div>)}
              </div>
            )}
            {soapResult && <pre className="card mt-2" style={{ whiteSpace: "pre-wrap", fontSize: 12, background: "var(--surface-subtle)" }}>{soapResult}</pre>}
            {dischargeDraft && <pre className="card mt-2" style={{ whiteSpace: "pre-wrap", fontSize: 12, background: "var(--surface-subtle)" }}>{dischargeDraft}</pre>}
          </div>

          <div className="card">
            <h3>Prescription & Lab Orders</h3>
            <form onSubmit={addRx} className="grid mt-2" style={{ gap: 8 }}>
              <input className="input" placeholder="Medicine name (e.g. Tab Amoxicillin 500)" value={rxDraft.drug} onChange={(e) => setRxDraft({ ...rxDraft, drug: e.target.value })} />
              <div className="row">
                <input className="input" style={{ flex: 1 }} placeholder="1-0-1" value={rxDraft.dose} onChange={(e) => setRxDraft({ ...rxDraft, dose: e.target.value })} />
                <input className="input" style={{ flex: 1 }} placeholder="5 days" value={rxDraft.days} onChange={(e) => setRxDraft({ ...rxDraft, days: e.target.value })} />
              </div>
              <button className="btn" type="submit">+ Add Medicine</button>
            </form>
            <div className="mt-2" style={{ display: "grid", gap: 6 }}>
              {rxList.map((r, i) => (
                <div key={i} className="between" style={{ fontSize: 12.5, padding: "6px 8px", borderRadius: 8, background: "var(--surface-subtle)" }}>
                  <div><strong>{r.drug}</strong><div className="muted" style={{ fontSize: 11 }}>{r.dose} · {r.days} · {r.timing}</div></div>
                  <button className="btn" style={{ padding: "3px 7px" }} onClick={() => setRxList(rxList.filter((_, idx) => idx !== i))}>×</button>
                </div>
              ))}
            </div>
            <div className="mt-2">
              <Field label="Lab Tests to Order (comma separated)">
                <input className="input" placeholder="CBC, CRP, Lipid Profile" value={labText} onChange={(e) => setLabText(e.target.value)} />
              </Field>
            </div>
            <div className="grid mt-3" style={{ gap: 8 }}>
              <button className="btn btn-primary" onClick={saveConsultation}>Save Consultation & Sign Rx</button>
              <button className="btn" onClick={sendToPharmacyAndLab}>📤 Send Directly to Pharmacy & Lab</button>
              <a className="btn" style={{ textAlign: "center" }} href={activeVisit ? `/api/pdf/prescription/${activeVisit.id}` : "/api/pdf/sample/prescription"} target="_blank" rel="noreferrer">🖨 Print Prescription PDF</a>
            </div>
          </div>
        </div>
      )}

      {tab === "schedule" && (
        <div className="card">
          <table>
            <thead><tr><th>Doctor</th><th>Day</th><th>Hours</th><th>Slot</th><th>OPD Fee</th><th>Status</th></tr></thead>
            <tbody>
              {schedules.map((s) => <tr key={s.id}><td><strong>{s.doctor_username}</strong></td><td>{s.day_of_week}</td><td>{s.start_time} – {s.end_time}</td><td>{s.slot_minutes} min</td><td>₹{s.opd_fee_inr}</td><td>{s.is_leave ? <span className="badge badge-warn">Leave: {s.leave_note}</span> : <span className="badge badge-ok">Available</span>}</td></tr>)}
              {schedules.length === 0 && <tr><td colSpan={6} className="muted">No OPD schedules added yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "templates" && (
        <div className="card">
          <table>
            <thead><tr><th>Template Name</th><th>Diagnosis</th><th>ICD-10</th><th>Created By</th><th>Action</th></tr></thead>
            <tbody>
              {templates.map((t) => <tr key={t.id}><td><strong>{t.name}</strong></td><td>{t.diagnosis}</td><td>{t.icd10_code}</td><td>{t.created_by}</td><td><button className="btn btn-primary" onClick={() => applyTemplate(t)}>Use Template</button></td></tr>)}
              {templates.length === 0 && <tr><td colSpan={5} className="muted">No favorite Rx templates yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "consults" && (
        <div className="card">
          <table>
            <thead><tr><th>Patient</th><th>From</th><th>To</th><th>Dept</th><th>Reason</th><th>Status</th></tr></thead>
            <tbody>
              {consults.map((c) => <tr key={c.id}><td><strong>{c.patient_name}</strong></td><td>{c.from_doctor}</td><td>{c.to_doctor}</td><td>{c.department}</td><td>{c.reason}</td><td><StatusBadge status={c.status} /></td></tr>)}
              {consults.length === 0 && <tr><td colSpan={6} className="muted">No cross-consultation referrals yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      <Modal open={schedOpen} title="Add OPD Schedule / Leave Block" onClose={() => setSchedOpen(false)}>
        <form onSubmit={saveSchedule} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Day"><select className="input" value={sForm.day_of_week} onChange={(e) => setSForm({ ...sForm, day_of_week: e.target.value })}><option>Mon</option><option>Tue</option><option>Wed</option><option>Thu</option><option>Fri</option><option>Sat</option><option>Sun</option></select></Field>
            <Field label="From"><input className="input" type="time" value={sForm.start_time} onChange={(e) => setSForm({ ...sForm, start_time: e.target.value })} /></Field>
            <Field label="To"><input className="input" type="time" value={sForm.end_time} onChange={(e) => setSForm({ ...sForm, end_time: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Minutes / Patient"><input className="input" type="number" value={sForm.slot_minutes} onChange={(e) => setSForm({ ...sForm, slot_minutes: e.target.value })} /></Field>
            <Field label="OPD Fee (₹)"><input className="input" type="number" value={sForm.opd_fee_inr} onChange={(e) => setSForm({ ...sForm, opd_fee_inr: e.target.value })} /></Field>
          </div>
          <label className="row"><input type="checkbox" checked={sForm.is_leave} onChange={(e) => setSForm({ ...sForm, is_leave: e.target.checked })} /> Mark as Leave / Blocked</label>
          {sForm.is_leave && <Field label="Leave Note"><input className="input" value={sForm.leave_note} onChange={(e) => setSForm({ ...sForm, leave_note: e.target.value })} /></Field>}
          <button className="btn btn-primary" type="submit">Save Schedule</button>
        </form>
      </Modal>

      <Modal open={tplOpen} title="Save Favorite Rx Template" onClose={() => setTplOpen(false)}>
        <form onSubmit={saveTemplate} className="grid" style={{ gap: 10 }}>
          <Field label="Template Name"><input className="input" required value={tForm.name} onChange={(e) => setTForm({ ...tForm, name: e.target.value })} placeholder="Viral Fever Protocol" /></Field>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Diagnosis"><input className="input" value={tForm.diagnosis} onChange={(e) => setTForm({ ...tForm, diagnosis: e.target.value })} /></Field>
            <Field label="ICD-10"><input className="input" value={tForm.icd10_code} onChange={(e) => setTForm({ ...tForm, icd10_code: e.target.value })} placeholder="R50.9" /></Field>
          </div>
          <Field label="Bundled Lab Tests (comma separated)"><input className="input" value={tForm.labs_text} onChange={(e) => setTForm({ ...tForm, labs_text: e.target.value })} placeholder="CBC, Dengue NS1" /></Field>
          <button className="btn btn-primary" type="submit">Save Template</button>
        </form>
      </Modal>

      <Modal open={ccOpen} title="Request Cross-Consultation" onClose={() => setCcOpen(false)}>
        <form onSubmit={saveConsult} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Refer To Doctor"><input className="input" required value={cForm.to_doctor} onChange={(e) => setCForm({ ...cForm, to_doctor: e.target.value })} /></Field>
            <Field label="Department"><input className="input" value={cForm.department} onChange={(e) => setCForm({ ...cForm, department: e.target.value })} /></Field>
          </div>
          <Field label="Reason for Referral"><textarea className="input" rows={3} required value={cForm.reason} onChange={(e) => setCForm({ ...cForm, reason: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Send Referral</button>
        </form>
      </Modal>
    </div>
  );
}
