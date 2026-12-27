import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, StatusBadge } from "../../components/ui.jsx";

export function DoctorEmrPage({ opd, onRefresh, notify }) {
  const [selected, setSelected] = useState(opd[0] || null);
  const activeVisit = selected || opd[0] || null;
  const [voiceLang, setVoiceLang] = useState("mr-IN");
  const [transcript, setTranscript] = useState("रुग्णाला ३ दिवसांपासून ताप आणि खोकला आहे. बीपी १२०/८०, SpO2 98%.");
  const [soapResult, setSoapResult] = useState("");
  const [dischargeDraft, setDischargeDraft] = useState("");
  const [timeline, setTimeline] = useState([]);
  const [timelineOpen, setTimelineOpen] = useState(false);

  async function loadTimeline() {
    if (!activeVisit?.patient_id) return notify("Select a patient first");
    try {
      const items = await request(`/api/clinical/patients/${activeVisit.patient_id}/timeline`);
      setTimeline(items);
      setTimelineOpen(true);
    } catch (err) { notify(err.message); }
  }
  const [rxList, setRxList] = useState([
    { drug: "Tab Paracetamol 650mg", dose: "1-0-1", days: "3 days", timing: "After food" },
  ]);
  const [rxDraft, setRxDraft] = useState({ drug: "", dose: "1-0-1", days: "5 days", timing: "After food" });

  function startDictation() {
    const SR = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!SR) {
      notify("Browser SpeechRecognition unavailable — edit transcript manually");
      return;
    }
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
      notify(`SOAP note generated via ${res.provider}`);
    } catch (err) {
      notify(err.message);
    }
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
      notify(`Discharge summary drafted (${res.provider})`);
    } catch (err) {
      notify(err.message);
    }
  }

  function addRx(e) {
    e.preventDefault();
    if (!rxDraft.drug.trim()) return;
    setRxList([...rxList, rxDraft]);
    setRxDraft({ drug: "", dose: "1-0-1", days: "5 days", timing: "After food" });
  }

  async function saveConsultation() {
    if (!activeVisit) return notify("Select a patient from the queue first");
    try {
      await request(`/api/clinical/opd/${activeVisit.id}`, {
        method: "PATCH",
        body: JSON.stringify({
          status: "Completed",
          soap_notes: { transcript, structured: soapResult },
          prescriptions: rxList,
        }),
      });
      notify(`Saved EMR & e-Prescription for ${activeVisit.patient_name}`);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  return (
    <div className="emr-3col">
      <div className="card">
        <h3>Queue & History</h3>
        <div className="mt-2" style={{ display: "grid", gap: 8 }}>
          {opd.map((v) => (
            <button
              key={v.id}
              type="button"
              onClick={() => setSelected(v)}
              className="card"
              style={{
                padding: 10, textAlign: "left", cursor: "pointer",
                borderColor: activeVisit?.id === v.id ? "var(--brand)" : "var(--border)",
                background: activeVisit?.id === v.id ? "var(--brand-soft)" : "var(--surface)",
              }}
            >
              <div className="between">
                <strong>#{v.token_number} {v.patient_name}</strong>
                <StatusBadge status={v.status} />
              </div>
              <div className="muted" style={{ fontSize: 11.5 }}>{v.uhid} · {v.age_years}y/{v.gender}</div>
              <div className="muted" style={{ fontSize: 11.5 }}>{v.chief_complaint || "General consultation"}</div>
            </button>
          ))}
        </div>
      </div>

      <div className="card">
        <div className="between">
          <div>
            <h3>{activeVisit ? activeVisit.patient_name : "Select Patient"}</h3>
            <div className="muted" style={{ fontSize: 12 }}>AI Clinical Scribe (Marathi / Hindi / English)</div>
          </div>
          <select className="input" style={{ width: 130 }} value={voiceLang} onChange={(e) => setVoiceLang(e.target.value)}>
            <option value="mr-IN">Marathi</option>
            <option value="hi-IN">Hindi</option>
            <option value="en-IN">English</option>
          </select>
        </div>
        <div className="mt-2">
          <Field label="Voice Dictation / Clinical Notes">
            <textarea className="input" rows={4} value={transcript} onChange={(e) => setTranscript(e.target.value)} />
          </Field>
        </div>
        <div className="row mt-2">
          <button className="btn" type="button" onClick={startDictation}>🎙️ Dictate</button>
          <button className="btn btn-primary" type="button" onClick={generateSOAP}>✨ AI SOAP Note</button>
          <button className="btn" type="button" onClick={generateDischarge}>📝 1-Click Discharge</button>
          <button className="btn" type="button" onClick={loadTimeline}>🕒 Patient Timeline</button>
        </div>
        {timelineOpen && (
          <div className="card mt-2" style={{ padding: 10, background: "var(--surface-subtle)", maxHeight: 190, overflowY: "auto" }}>
            <div className="between">
              <strong style={{ fontSize: 12.5 }}>Past History Timeline ({timeline.length})</strong>
              <button className="btn" style={{ padding: "2px 6px", fontSize: 11 }} type="button" onClick={() => setTimelineOpen(false)}>Close</button>
            </div>
            <div className="grid mt-1" style={{ gap: 6 }}>
              {timeline.map((ev, i) => (
                <div key={i} style={{ fontSize: 12, padding: "4px 6px", borderLeft: "3px solid var(--brand)" }}>
                  <span className="badge badge-brand" style={{ marginRight: 6 }}>{ev.kind}</span>
                  <strong>{ev.title}</strong> · <span className="muted">{ev.status}</span>
                </div>
              ))}
              {timeline.length === 0 && <div className="muted" style={{ fontSize: 12 }}>No prior visits found.</div>}
            </div>
          </div>
        )}
        {soapResult && <pre className="card mt-2" style={{ whiteSpace: "pre-wrap", fontSize: 12, background: "var(--surface-subtle)" }}>{soapResult}</pre>}
        {dischargeDraft && <pre className="card mt-2" style={{ whiteSpace: "pre-wrap", fontSize: 12, background: "var(--surface-subtle)" }}>{dischargeDraft}</pre>}
      </div>

      <div className="card">
        <h3>Keyboard e-Prescription</h3>
        <form onSubmit={addRx} className="grid mt-2" style={{ gap: 8 }}>
          <input className="input" placeholder="Drug name (e.g. Tab Amoxicillin 500)" value={rxDraft.drug} onChange={(e) => setRxDraft({ ...rxDraft, drug: e.target.value })} />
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
        <div className="row mt-3">
          <button className="btn btn-primary" style={{ flex: 1 }} onClick={saveConsultation}>Save EMR & Sign Rx</button>
          <a className="btn" href={activeVisit ? `/api/pdf/prescription/${activeVisit.id}` : "/api/pdf/sample/prescription"} target="_blank" rel="noreferrer">PDF</a>
        </div>
      </div>
    </div>
  );
}
