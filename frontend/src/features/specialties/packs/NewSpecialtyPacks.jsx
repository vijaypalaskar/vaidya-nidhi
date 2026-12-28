import { useState } from "react";
import { Field } from "../../../components/ui.jsx";

export function NeurologyPack({ onSave }) {
  const [nihss, setNihss] = useState(6);
  const [gcsE, setGcsE] = useState(4);
  const [gcsV, setGcsV] = useState(5);
  const [gcsM, setGcsM] = useState(6);
  const [doorToCt, setDoorToCt] = useState(18);
  const [study, setStudy] = useState("EEG");
  const [findings, setFindings] = useState("No epileptiform discharges; normal alpha background.");
  const gcs = Number(gcsE) + Number(gcsV) + Number(gcsM);
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-4">
        <Field label="NIHSS Stroke Score (0-42)"><input className="input" type="number" min={0} max={42} value={nihss} onChange={(e) => setNihss(e.target.value)} /></Field>
        <Field label="GCS Eye (1-4)"><input className="input" type="number" min={1} max={4} value={gcsE} onChange={(e) => setGcsE(e.target.value)} /></Field>
        <Field label="GCS Verbal (1-5)"><input className="input" type="number" min={1} max={5} value={gcsV} onChange={(e) => setGcsV(e.target.value)} /></Field>
        <Field label="GCS Motor (1-6)"><input className="input" type="number" min={1} max={6} value={gcsM} onChange={(e) => setGcsM(e.target.value)} /></Field>
      </div>
      <div className="row" style={{ gap: 10 }}>
        <span className="badge badge-brand">Total GCS: {gcs}/15</span>
        <span className={`badge ${nihss >= 15 ? "badge-danger" : nihss >= 5 ? "badge-warn" : "badge-ok"}`}>NIHSS: {nihss >= 15 ? "Severe" : nihss >= 5 ? "Moderate" : "Mild"}</span>
        <span className={`badge ${doorToCt <= 25 ? "badge-ok" : "badge-warn"}`}>Door-to-CT: {doorToCt} min (Goal ≤25m)</span>
      </div>
      <div className="grid grid-3">
        <Field label="Door-to-CT (min)"><input className="input" type="number" value={doorToCt} onChange={(e) => setDoorToCt(e.target.value)} /></Field>
        <Field label="Neuro Study"><select className="input" value={study} onChange={(e) => setStudy(e.target.value)}><option>EEG</option><option>EMG</option><option>NCV</option><option>Stroke CT</option></select></Field>
        <Field label="Findings"><input className="input" value={findings} onChange={(e) => setFindings(e.target.value)} /></Field>
      </div>
      <div><button className="btn btn-primary" onClick={() => onSave(`${study} · GCS ${gcs}/15 · NIHSS ${nihss}`, { nihss, gcs, door_to_ct_min: doorToCt, study, findings })}>Save Neurology Assessment</button></div>
    </div>
  );
}

export function MaternityPack({ onSave }) {
  const [dilation, setDilation] = useState(5);
  const [hours, setHours] = useState(4);
  const [apgar1, setApgar1] = useState(8);
  const [apgar5, setApgar5] = useState(9);
  const [mode, setMode] = useState("Normal Vaginal");
  const [weight, setWeight] = useState(3.1);
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-2">
        <div className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2">
            <Field label="Cervical Dilation (cm)"><input className="input" type="number" min={0} max={10} value={dilation} onChange={(e) => setDilation(e.target.value)} /></Field>
            <Field label="Active Labor Hrs"><input className="input" type="number" min={0} max={12} value={hours} onChange={(e) => setHours(e.target.value)} /></Field>
          </div>
          <div className="grid grid-3">
            <Field label="APGAR 1m"><input className="input" type="number" min={0} max={10} value={apgar1} onChange={(e) => setApgar1(e.target.value)} /></Field>
            <Field label="APGAR 5m"><input className="input" type="number" min={0} max={10} value={apgar5} onChange={(e) => setApgar5(e.target.value)} /></Field>
            <Field label="Birth Wt (kg)"><input className="input" type="number" step="0.1" value={weight} onChange={(e) => setWeight(e.target.value)} /></Field>
          </div>
          <Field label="Delivery Mode"><select className="input" value={mode} onChange={(e) => setMode(e.target.value)}><option>Normal Vaginal</option><option>LSCS</option><option>Assisted / Forceps</option></select></Field>
        </div>
        <div className="card" style={{ background: "var(--surface-subtle)", padding: 12 }}>
          <div className="muted" style={{ fontSize: 11, fontWeight: 700, marginBottom: 6 }}>WHO PARTOGRAPH (Alert vs Action)</div>
          <svg viewBox="0 0 240 120" style={{ width: "100%", height: 120 }}>
            <line x1="25" y1="100" x2="225" y2="100" stroke="#94a3b8" strokeWidth="1" />
            <line x1="25" y1="10" x2="25" y2="100" stroke="#94a3b8" strokeWidth="1" />
            <line x1="25" y1="70" x2="145" y2="12" stroke="#d97706" strokeWidth="2" strokeDasharray="4 2" />
            <line x1="85" y1="70" x2="205" y2="12" stroke="#dc2626" strokeWidth="2" strokeDasharray="4 2" />
            <circle cx={25 + Math.min(12, Number(hours)) * 16} cy={100 - Math.min(10, Number(dilation)) * 8.5} r="5" fill="#0f766e" />
            <text x="150" y="20" fontSize="9" fill="#d97706">Alert</text>
            <text x="195" y="28" fontSize="9" fill="#dc2626">Action</text>
          </svg>
        </div>
      </div>
      <div><button className="btn btn-primary" onClick={() => onSave(`Delivery (${mode}) · APGAR ${apgar1}/${apgar5}`, { dilation_cm: dilation, labor_hours: hours, apgar_1m: apgar1, apgar_5m: apgar5, birth_wt_kg: weight, delivery_mode: mode })}>Save Labor & Birth Record</button></div>
    </div>
  );
}

export function EndocrinePack({ onSave }) {
  const [hba1c, setHba1c] = useState(7.4);
  const [fbs, setFbs] = useState(142);
  const [ppbs, setPpbs] = useState(210);
  const [wagner, setWagner] = useState("Grade 0 (Intact)");
  const [insulin, setInsulin] = useState("Glargine 12U HS");
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-4">
        <Field label="HbA1c (%)"><input className="input" type="number" step="0.1" value={hba1c} onChange={(e) => setHba1c(e.target.value)} /></Field>
        <Field label="Fasting Sugar"><input className="input" type="number" value={fbs} onChange={(e) => setFbs(e.target.value)} /></Field>
        <Field label="Post-Prandial"><input className="input" type="number" value={ppbs} onChange={(e) => setPpbs(e.target.value)} /></Field>
        <Field label="Diabetic Foot"><select className="input" value={wagner} onChange={(e) => setWagner(e.target.value)}><option>Grade 0 (Intact)</option><option>Grade 1 (Superficial)</option><option>Grade 2 (Deep)</option><option>Grade 3 (Abscess)</option></select></Field>
      </div>
      <Field label="Insulin / Titration Regimen"><input className="input" value={insulin} onChange={(e) => setInsulin(e.target.value)} /></Field>
      <div><button className="btn btn-primary" onClick={() => onSave(`HbA1c ${hba1c}% · FBS ${fbs}`, { hba1c, fbs, ppbs, wagner, insulin })}>Save Diabetes Chart</button></div>
    </div>
  );
}

export function DermaPack({ onSave }) {
  const [proc, setProc] = useState("Chemical Peel");
  const [sessionNo, setSessionNo] = useState("2 / 6");
  const [area, setArea] = useState("Face / Forehead");
  const [notes, setNotes] = useState("Good tolerance; advised SPF 50.");
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-3">
        <Field label="Procedure"><select className="input" value={proc} onChange={(e) => setProc(e.target.value)}><option>Chemical Peel</option><option>Laser Hair Reduction</option><option>PRP Hair</option><option>Hydrafacial</option><option>Biopsy</option></select></Field>
        <Field label="Session #"><input className="input" value={sessionNo} onChange={(e) => setSessionNo(e.target.value)} /></Field>
        <Field label="Body Area"><input className="input" value={area} onChange={(e) => setArea(e.target.value)} /></Field>
      </div>
      <Field label="Notes / Skin Response"><input className="input" value={notes} onChange={(e) => setNotes(e.target.value)} /></Field>
      <div><button className="btn btn-primary" onClick={() => onSave(`${proc} (${sessionNo})`, { procedure: proc, session: sessionNo, area, notes })}>Save Dermatology Session</button></div>
    </div>
  );
}

export function EntPack({ onSave }) {
  const [leftDb, setLeftDb] = useState(20);
  const [rightDb, setRightDb] = useState(25);
  const [finding, setFinding] = useState("Bilateral tympanic membrane intact.");
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-3">
        <Field label="Left Ear PTA Avg (dB)"><input className="input" type="number" value={leftDb} onChange={(e) => setLeftDb(e.target.value)} /></Field>
        <Field label="Right Ear PTA Avg (dB)"><input className="input" type="number" value={rightDb} onChange={(e) => setRightDb(e.target.value)} /></Field>
        <Field label="Endoscopy Finding"><input className="input" value={finding} onChange={(e) => setFinding(e.target.value)} /></Field>
      </div>
      <svg viewBox="0 0 260 90" style={{ width: "100%", maxWidth: 340, background: "var(--surface-subtle)", borderRadius: 8 }}>
        <line x1="20" y1="20" x2="240" y2="20" stroke="#cbd5e1" strokeDasharray="3 3" />
        <line x1="20" y1="50" x2="240" y2="50" stroke="#cbd5e1" strokeDasharray="3 3" />
        <polyline fill="none" stroke="#2563eb" strokeWidth="2" points={`30,${15 + Number(leftDb) * 0.7} 90,${18 + Number(leftDb) * 0.75} 150,${22 + Number(leftDb) * 0.7} 210,${25 + Number(leftDb) * 0.8}`} />
        <polyline fill="none" stroke="#dc2626" strokeWidth="2" points={`30,${15 + Number(rightDb) * 0.7} 90,${20 + Number(rightDb) * 0.75} 150,${18 + Number(rightDb) * 0.7} 210,${28 + Number(rightDb) * 0.8}`} />
        <text x="20" y="82" fontSize="9" fill="#2563eb">Left (Blue)</text>
        <text x="90" y="82" fontSize="9" fill="#dc2626">Right (Red)</text>
      </svg>
      <div><button className="btn btn-primary" onClick={() => onSave(`Audiogram L:${leftDb}dB R:${rightDb}dB`, { left_db: leftDb, right_db: rightDb, finding })}>Save ENT Audiogram</button></div>
    </div>
  );
}

export function GastroPack({ onSave }) {
  const [proc, setProc] = useState("Upper GI Endoscopy");
  const [scopeId, setScopeId] = useState("SCOPE-OLY-04");
  const [biopsy, setBiopsy] = useState("No");
  const [finding, setFinding] = useState("Mild antral gastritis; RUT negative.");
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-3">
        <Field label="Procedure"><select className="input" value={proc} onChange={(e) => setProc(e.target.value)}><option>Upper GI Endoscopy</option><option>Colonoscopy</option><option>ERCP</option><option>Flexible Sigmoidoscopy</option></select></Field>
        <Field label="Scope ID (HLD Log)"><input className="input" value={scopeId} onChange={(e) => setScopeId(e.target.value)} /></Field>
        <Field label="Biopsy Taken?"><select className="input" value={biopsy} onChange={(e) => setBiopsy(e.target.value)}><option>No</option><option>Yes - Sent to Histopath</option></select></Field>
      </div>
      <Field label="Findings"><input className="input" value={finding} onChange={(e) => setFinding(e.target.value)} /></Field>
      <div><button className="btn btn-primary" onClick={() => onSave(`${proc} · ${scopeId}`, { procedure: proc, scope_id: scopeId, biopsy, finding })}>Save Endoscopy Report</button></div>
    </div>
  );
}

export function PulmoPack({ onSave }) {
  const [fev1, setFev1] = useState(2.4);
  const [fvc, setFvc] = useState(3.2);
  const [tbFlag, setTbFlag] = useState("No");
  const ratio = Number(fvc) > 0 ? ((Number(fev1) / Number(fvc)) * 100).toFixed(1) : "0";
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-3">
        <Field label="FEV1 (L)"><input className="input" type="number" step="0.1" value={fev1} onChange={(e) => setFev1(e.target.value)} /></Field>
        <Field label="FVC (L)"><input className="input" type="number" step="0.1" value={fvc} onChange={(e) => setFvc(e.target.value)} /></Field>
        <Field label="TB Nikshay Notify?"><select className="input" value={tbFlag} onChange={(e) => setTbFlag(e.target.value)}><option>No</option><option>Yes - Notified</option></select></Field>
      </div>
      <div className="row"><span className={`badge ${Number(ratio) < 70 ? "badge-warn" : "badge-ok"}`}>FEV1/FVC: {ratio}% ({Number(ratio) < 70 ? "Obstructive" : "Normal"})</span></div>
      <div><button className="btn btn-primary" onClick={() => onSave(`PFT FEV1/FVC ${ratio}%`, { fev1, fvc, ratio_pct: ratio, tb_nikshay: tbFlag })}>Save Pulmonology PFT</button></div>
    </div>
  );
}

export function UrologyPack({ onSave }) {
  const [ipss, setIpss] = useState(14);
  const [stentDate, setStentDate] = useState("");
  const [stone, setStone] = useState("6mm Lower Pole Left");
  const sev = Number(ipss) >= 20 ? "Severe" : Number(ipss) >= 8 ? "Moderate" : "Mild";
  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-3">
        <Field label="IPSS Score (0-35)"><input className="input" type="number" min={0} max={35} value={ipss} onChange={(e) => setIpss(e.target.value)} /></Field>
        <Field label="DJ Stent Removal Due"><input className="input" type="date" value={stentDate} onChange={(e) => setStentDate(e.target.value)} /></Field>
        <Field label="Stone / Finding"><input className="input" value={stone} onChange={(e) => setStone(e.target.value)} /></Field>
      </div>
      <div className="row"><span className={`badge ${sev === "Severe" ? "badge-danger" : sev === "Moderate" ? "badge-warn" : "badge-ok"}`}>IPSS: {ipss}/35 ({sev})</span></div>
      <div><button className="btn btn-primary" onClick={() => onSave(`IPSS ${ipss} (${sev}) · ${stone}`, { ipss, severity: sev, dj_stent_due: stentDate, stone })}>Save Urology Record</button></div>
    </div>
  );
}
