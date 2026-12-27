import { useState } from "react";
import { Field } from "../../../components/ui.jsx";

export function OncologyPack({ onSave }) {
  const [ht, setHt] = useState(170);
  const [wt, setWt] = useState(68);
  const [reuseCount, setReuseCount] = useState(3);
  const [dial, setDial] = useState({ pre_bp: "148/92", post_bp: "126/80", pre_wt: 68.4, post_wt: 65.9, uf_ml: 2500 });
  const bsa = Math.sqrt((Number(ht) * Number(wt)) / 3600).toFixed(2);

  return (
    <div className="grid grid-2" style={{ gap: 14 }}>
      <div className="card" style={{ background: "var(--surface-subtle)" }}>
        <h4>Mosteller BSA Chemo Protocol</h4>
        <div className="grid grid-2 mt-1" style={{ gap: 8 }}>
          <Field label="Height (cm)"><input className="input" type="number" value={ht} onChange={(e) => setHt(e.target.value)} /></Field>
          <Field label="Weight (kg)"><input className="input" type="number" value={wt} onChange={(e) => setWt(e.target.value)} /></Field>
        </div>
        <div className="badge badge-brand mt-2">BSA: {bsa} m²</div>
        <button className="btn btn-primary mt-2" style={{ width: "100%" }} onClick={() => onSave(`Chemo BSA ${bsa} m²`, { type: "chemo_bsa", ht, wt, bsa })}>Save Chemo Protocol</button>
      </div>

      <div className="card" style={{ background: "var(--surface-subtle)" }}>
        <div className="between">
          <h4>Dialyzer Reuse Counter</h4>
          <span className={`badge ${reuseCount >= 6 ? "badge-danger" : "badge-ok"}`}>Use #{reuseCount} / 6</span>
        </div>
        <div className="grid grid-3 mt-1" style={{ gap: 8 }}>
          <Field label="Pre BP"><input className="input" value={dial.pre_bp} onChange={(e) => setDial({ ...dial, pre_bp: e.target.value })} /></Field>
          <Field label="Post BP"><input className="input" value={dial.post_bp} onChange={(e) => setDial({ ...dial, post_bp: e.target.value })} /></Field>
          <Field label="UF (ml)"><input className="input" type="number" value={dial.uf_ml} onChange={(e) => setDial({ ...dial, uf_ml: e.target.value })} /></Field>
        </div>
        <div className="row mt-2">
          <button className="btn" onClick={() => setReuseCount(reuseCount + 1)}>+1 Reuse</button>
          <button className="btn btn-primary" style={{ flex: 1 }} onClick={() => onSave(`Dialysis Session #${reuseCount}`, { type: "dialysis_log", reuseCount, ...dial })}>Save Dialysis Vitals</button>
        </div>
      </div>
    </div>
  );
}
