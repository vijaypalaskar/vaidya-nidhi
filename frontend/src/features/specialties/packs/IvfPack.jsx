import { useState } from "react";
import { Field, Tabs } from "../../../components/ui.jsx";

export function IvfPack({ onSave }) {
  const [tab, setTab] = useState("cycle");
  const [cycle, setCycle] = useState({ type: "IVF-ICSI", lmp: "2026-12-10", protocol: "GnRH Antagonist", trigger_date: "2026-12-22", opu_date: "2026-12-24" });
  const [scans, setScans] = useState([
    { day: "Day 2", et_mm: 4.1, right_ovary: "6 AFC", left_ovary: "5 AFC", e2: 42 },
    { day: "Day 8", et_mm: 7.8, right_ovary: "14,15,16mm", left_ovary: "13,15mm", e2: 1120 },
    { day: "Day 11", et_mm: 9.6, right_ovary: "18,19,20mm", left_ovary: "17,19mm", e2: 2480 },
  ]);
  const [embryos] = useState([
    { id: "E-1", day: "Day 5", grade: "5AA", status: "Transferred" },
    { id: "E-2", day: "Day 5", grade: "4AA", status: "Vitrified" },
    { id: "E-3", day: "Day 5", grade: "4AB", status: "Vitrified" },
  ]);
  const [selectedSlot, setSelectedSlot] = useState("TankA-C2-G4");
  const slots = ["TankA-C1-G1","TankA-C1-G2","TankA-C2-G3","TankA-C2-G4","TankB-C1-G1","TankB-C1-G2"];

  return (
    <div>
      <Tabs active={tab} onChange={setTab} items={[
        { id: "cycle", label: "Cycle Calendar" },
        { id: "scans", label: "Follicular Scans" },
        { id: "embryo", label: "Embryology Grid" },
        { id: "cryo", label: "Cryo-Tank & ART Act PDF" },
      ]} />

      {tab === "cycle" && (
        <div className="grid grid-3" style={{ gap: 10 }}>
          <Field label="Cycle Type"><select className="input" value={cycle.type} onChange={(e) => setCycle({ ...cycle, type: e.target.value })}><option>IUI</option><option>IVF</option><option>IVF-ICSI</option><option>FET</option></select></Field>
          <Field label="Protocol"><input className="input" value={cycle.protocol} onChange={(e) => setCycle({ ...cycle, protocol: e.target.value })} /></Field>
          <Field label="LMP Date"><input className="input" type="date" value={cycle.lmp} onChange={(e) => setCycle({ ...cycle, lmp: e.target.value })} /></Field>
          <Field label="Trigger Date"><input className="input" type="date" value={cycle.trigger_date} onChange={(e) => setCycle({ ...cycle, trigger_date: e.target.value })} /></Field>
          <Field label="OPU / IUI Date"><input className="input" type="date" value={cycle.opu_date} onChange={(e) => setCycle({ ...cycle, opu_date: e.target.value })} /></Field>
          <div style={{ alignSelf: "end" }}><button className="btn btn-primary" style={{ width: "100%" }} onClick={() => onSave(`${cycle.type} Cycle (${cycle.lmp})`, { type: "ivf_cycle", ...cycle })}>Save Cycle</button></div>
        </div>
      )}

      {tab === "scans" && (
        <div>
          <table><thead><tr><th>Cycle Day</th><th>ET (mm)</th><th>Right Ovary</th><th>Left Ovary</th><th>E2 (pg/mL)</th></tr></thead>
          <tbody>{scans.map((s, i) => <tr key={i}><td><strong>{s.day}</strong></td><td>{s.et_mm}</td><td>{s.right_ovary}</td><td>{s.left_ovary}</td><td>{s.e2}</td></tr>)}</tbody></table>
          <button className="btn mt-2" onClick={() => setScans([...scans, { day: `Day ${12 + scans.length}`, et_mm: 10.1, right_ovary: "20mm", left_ovary: "18mm", e2: 2650 }])}>+ Add Scan Row</button>
        </div>
      )}

      {tab === "embryo" && (
        <table><thead><tr><th>Embryo ID</th><th>Day</th><th>Gardner Grade</th><th>Disposition</th></tr></thead>
        <tbody>{embryos.map((e) => <tr key={e.id}><td><strong>{e.id}</strong></td><td>{e.day}</td><td><span className="badge badge-brand">{e.grade}</span></td><td>{e.status}</td></tr>)}</tbody></table>
      )}

      {tab === "cryo" && (
        <div>
          <div className="row">
            {slots.map((sl) => (
              <button key={sl} type="button" className={`btn ${selectedSlot === sl ? "btn-primary" : ""}`} onClick={() => setSelectedSlot(sl)}>
                🧊 {sl}
              </button>
            ))}
          </div>
          <div className="row mt-2">
            <button className="btn btn-primary" onClick={() => onSave(`Cryo Map ${selectedSlot}`, { type: "cryo_tank", slot: selectedSlot, embryos: 2 })}>Save Cryo Slot Mapping</button>
            <a className="btn" href="/api/specialties/ivf/art-form-pdf" target="_blank" rel="noreferrer">📄 Generate ART Act 2021 PDF Form</a>
          </div>
        </div>
      )}
    </div>
  );
}
