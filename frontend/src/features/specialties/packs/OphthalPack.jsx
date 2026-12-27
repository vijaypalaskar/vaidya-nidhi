import { useState } from "react";
import { Field } from "../../../components/ui.jsx";

export function OphthalPack({ onSave }) {
  const [rx, setRx] = useState({ od_sph: "-1.50", od_cyl: "-0.50", od_axis: "90", od_va: "6/6", os_sph: "-1.25", os_cyl: "-0.25", os_axis: "85", os_va: "6/6" });
  const [al, setAl] = useState(23.5);
  const [k, setK] = useState(43.5);
  const [lensOrder, setLensOrder] = useState("Blue-cut Progressive Frame #A12");
  const iol = (118.4 - 2.5 * Number(al) - 0.9 * Number(k)).toFixed(2);

  return (
    <div className="grid" style={{ gap: 14 }}>
      <div className="table-wrap">
        <table>
          <thead><tr><th>Eye</th><th>SPH</th><th>CYL</th><th>AXIS</th><th>Visual Acuity</th></tr></thead>
          <tbody>
            <tr><td><strong>OD (Right)</strong></td><td><input className="input" value={rx.od_sph} onChange={(e) => setRx({ ...rx, od_sph: e.target.value })} /></td><td><input className="input" value={rx.od_cyl} onChange={(e) => setRx({ ...rx, od_cyl: e.target.value })} /></td><td><input className="input" value={rx.od_axis} onChange={(e) => setRx({ ...rx, od_axis: e.target.value })} /></td><td><input className="input" value={rx.od_va} onChange={(e) => setRx({ ...rx, od_va: e.target.value })} /></td></tr>
            <tr><td><strong>OS (Left)</strong></td><td><input className="input" value={rx.os_sph} onChange={(e) => setRx({ ...rx, os_sph: e.target.value })} /></td><td><input className="input" value={rx.os_cyl} onChange={(e) => setRx({ ...rx, os_cyl: e.target.value })} /></td><td><input className="input" value={rx.os_axis} onChange={(e) => setRx({ ...rx, os_axis: e.target.value })} /></td><td><input className="input" value={rx.os_va} onChange={(e) => setRx({ ...rx, os_va: e.target.value })} /></td></tr>
          </tbody>
        </table>
      </div>
      <div className="grid grid-3" style={{ gap: 10 }}>
        <Field label="Axial Length (mm)"><input className="input" type="number" step="0.1" value={al} onChange={(e) => setAl(e.target.value)} /></Field>
        <Field label="Avg K (Diopters)"><input className="input" type="number" step="0.25" value={k} onChange={(e) => setK(e.target.value)} /></Field>
        <Field label="Optical Shop Order"><input className="input" value={lensOrder} onChange={(e) => setLensOrder(e.target.value)} /></Field>
      </div>
      <div className="between">
        <span className="badge badge-brand">SRK/T IOL Power: {iol} D</span>
        <button className="btn btn-primary" onClick={() => onSave(`Ophthal Rx + IOL ${iol}D`, { type: "ophthal", rx, iolPower: iol, opticalOrder: lensOrder })}>Save Refraction & Optical Order</button>
      </div>
    </div>
  );
}
