import { useState } from "react";
import { Field } from "../../../components/ui.jsx";

export function OrthoPack({ onSave }) {
  const [implant, setImplant] = useState("TKR-TITANIUM-SN-8821");
  const [pkg, setPkg] = useState({ therapy: "Post-TKR Rehab", completed: 4, total: 10 });
  const romSeries = [45, 60, 72, 85, 96, 108, 115];
  const poly = romSeries.map((v, i) => `${30 + i * 50},${140 - (v / 140) * 110}`).join(" ");

  return (
    <div className="grid grid-2" style={{ gap: 14 }}>
      <div className="grid" style={{ gap: 10 }}>
        <Field label="Implant / Prosthesis Serial #"><input className="input" value={implant} onChange={(e) => setImplant(e.target.value)} /></Field>
        <Field label="Physio Package"><input className="input" value={pkg.therapy} onChange={(e) => setPkg({ ...pkg, therapy: e.target.value })} /></Field>
        <div className="grid grid-2" style={{ gap: 8 }}>
          <Field label="Completed Sessions"><input className="input" type="number" value={pkg.completed} onChange={(e) => setPkg({ ...pkg, completed: e.target.value })} /></Field>
          <Field label="Total Package"><input className="input" type="number" value={pkg.total} onChange={(e) => setPkg({ ...pkg, total: e.target.value })} /></Field>
        </div>
        <button className="btn btn-primary" onClick={() => onSave(`Ortho ${implant} (${pkg.completed}/${pkg.total} physio)`, { type: "ortho_physio", implant, ...pkg, latest_rom_deg: 115 })}>Save Ortho & Physio Plan</button>
      </div>
      <div>
        <div className="muted" style={{ fontSize: 12, marginBottom: 6 }}>Joint ROM Progress (° Flexion across sessions)</div>
        <svg viewBox="0 0 380 160" style={{ width: "100%", background: "var(--surface-subtle)", borderRadius: 10 }}>
          <polyline points={poly} fill="none" stroke="#0f766e" strokeWidth="3" />
          {romSeries.map((v, i) => <circle key={i} cx={30 + i * 50} cy={140 - (v / 140) * 110} r="4" fill="#0284c7" />)}
          <text x="290" y="34" fontSize="11" fill="#0f766e">Latest: 115°</text>
        </svg>
      </div>
    </div>
  );
}
