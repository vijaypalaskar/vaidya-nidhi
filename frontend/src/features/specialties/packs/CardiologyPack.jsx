import { useState } from "react";
import { Field, Tabs } from "../../../components/ui.jsx";

const TEMPLATES = {
  ECG: { rhythm: "Normal Sinus Rhythm", rate: "78 bpm", st_t: "ST elevation in V1-V4", impression: "Acute anterior wall STEMI — urgent cath lab review" },
  Echo: { lvef: "45%", rwma: "Hypokinesia in LAD territory", valves: "Mild MR, no AS", impression: "Moderate LV dysfunction" },
  TMT: { protocol: "Bruce", max_hr: "152 bpm (88% MPHR)", met: "9.2 METs", impression: "Negative for inducible ischemia" },
  Holter: { duration: "24 hours", max_hr: "138 bpm", pvc: "184 isolated PVCs", impression: "No sustained VT/VF or significant pauses" },
};

export function CardiologyPack({ onSave }) {
  const [tab, setTab] = useState("cath");
  const [stent, setStent] = useState("NPPA-DES-2026-8841");
  const [doorMin, setDoorMin] = useState(52);
  const [tplKind, setTplKind] = useState("ECG");
  const [fields, setFields] = useState(TEMPLATES.ECG);

  return (
    <div>
      <Tabs active={tab} onChange={setTab} items={[
        { id: "cath", label: "NPPA Stent & Door-to-Balloon" },
        { id: "templates", label: "ECG / Echo / TMT / Holter Templates" },
      ]} />

      {tab === "cath" && (
        <div className="grid grid-3" style={{ gap: 10 }}>
          <Field label="NPPA Stent / Implant Barcode"><input className="input" value={stent} onChange={(e) => setStent(e.target.value)} /></Field>
          <Field label="CCU Door-to-Balloon (minutes)"><input className="input" type="number" value={doorMin} onChange={(e) => setDoorMin(e.target.value)} /></Field>
          <div style={{ alignSelf: "end" }}>
            <span className={`badge ${Number(doorMin) <= 90 ? "badge-ok" : "badge-danger"}`}>{Number(doorMin) <= 90 ? "Within 90-min Golden Goal" : "Breach Alert (>90 min)"}</span>
            <button className="btn btn-primary mt-1" style={{ width: "100%" }} onClick={() => onSave(`Cath Lab Stent ${stent}`, { type: "cath_lab", stent, doorToBalloonMin: Number(doorMin) })}>Save Cath Record</button>
          </div>
        </div>
      )}

      {tab === "templates" && (
        <div className="grid" style={{ gap: 10 }}>
          <div className="row">
            {Object.keys(TEMPLATES).map((k) => (
              <button key={k} type="button" className={`btn ${tplKind === k ? "btn-primary" : ""}`} onClick={() => { setTplKind(k); setFields(TEMPLATES[k]); }}>{k}</button>
            ))}
          </div>
          <div className="grid grid-2" style={{ gap: 10 }}>
            {Object.entries(fields).map(([k, v]) => (
              <Field key={k} label={k.toUpperCase().replace("_", " ")}>
                <input className="input" value={v} onChange={(e) => setFields({ ...fields, [k]: e.target.value })} />
              </Field>
            ))}
          </div>
          <button className="btn btn-primary" style={{ justifySelf: "start" }} onClick={() => onSave(`${tplKind} Report`, { type: "cardiology_report", modality: tplKind, ...fields })}>Save Structured {tplKind} Report</button>
        </div>
      )}
    </div>
  );
}
