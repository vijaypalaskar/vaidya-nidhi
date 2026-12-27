import { useState } from "react";
import { Field, StatusBadge, Tabs } from "../../../components/ui.jsx";

const UPPER_TEETH = [18,17,16,15,14,13,12,11,21,22,23,24,25,26,27,28];
const LOWER_TEETH = [48,47,46,45,44,43,42,41,31,32,33,34,35,36,37,38];
const TOOTH_STATES = ["Healthy", "Caries", "RCT", "Crown", "Missing"];

export function DentalPack({ onSave }) {
  const [tab, setTab] = useState("odontogram");
  const [teeth, setTeeth] = useState({});
  const [plan, setPlan] = useState({ procedure: "RCT + Zirconia Crown", tooth: "36", sittings: 3, completed: 1, total_inr: 12000, paid_inr: 4000 });
  const [lab, setLab] = useState({ lab_name: "Aurangabad Dental Craft", item: "Zirconia Crown #36", shade: "A2", due_date: "2027-01-05", status: "Sent" });

  const cycle = (num) => {
    const cur = teeth[num] || "Healthy";
    setTeeth({ ...teeth, [num]: TOOTH_STATES[(TOOTH_STATES.indexOf(cur) + 1) % TOOTH_STATES.length] });
  };
  const affected = Object.entries(teeth).filter(([, s]) => s !== "Healthy");
  const balance = Math.max(0, Number(plan.total_inr) - Number(plan.paid_inr));

  return (
    <div>
      <Tabs active={tab} onChange={setTab} items={[
        { id: "odontogram", label: "32-Tooth Odontogram" },
        { id: "plans", label: "Multi-Sitting RCT / Ortho & Installments" },
        { id: "lab", label: "Dental Lab Orders" },
      ]} />

      {tab === "odontogram" && (
        <div>
          <div className="muted" style={{ fontSize: 12 }}>Click any tooth (FDI) to cycle: Healthy → Caries → RCT → Crown → Missing</div>
          <div className="odontogram-row mt-2">
            {UPPER_TEETH.map((n) => <button type="button" key={n} className={`tooth tooth-${teeth[n] || "Healthy"}`} onClick={() => cycle(n)}>{n}</button>)}
          </div>
          <div className="odontogram-row">
            {LOWER_TEETH.map((n) => <button type="button" key={n} className={`tooth tooth-${teeth[n] || "Healthy"}`} onClick={() => cycle(n)}>{n}</button>)}
          </div>
          <div className="between mt-2">
            <div className="row">{TOOTH_STATES.map((s) => <span key={s} className={`tooth tooth-${s}`} style={{ padding: "3px 8px" }}>{s}</span>)}</div>
            <button className="btn btn-primary" onClick={() => onSave(`Odontogram (${affected.length} marked)`, { type: "odontogram", findings: Object.fromEntries(affected) })}>Save Chart</button>
          </div>
        </div>
      )}

      {tab === "plans" && (
        <div className="grid grid-3" style={{ gap: 10 }}>
          <Field label="Treatment Plan"><select className="input" value={plan.procedure} onChange={(e) => setPlan({ ...plan, procedure: e.target.value })}><option>RCT + Zirconia Crown</option><option>Metal Braces (Ortho)</option><option>Clear Aligners</option><option>Dental Implant</option></select></Field>
          <Field label="Tooth #"><input className="input" value={plan.tooth} onChange={(e) => setPlan({ ...plan, tooth: e.target.value })} /></Field>
          <Field label="Sitting Progress (Done / Total)"><div className="row"><input className="input" style={{ flex: 1 }} type="number" value={plan.completed} onChange={(e) => setPlan({ ...plan, completed: e.target.value })} /><input className="input" style={{ flex: 1 }} type="number" value={plan.sittings} onChange={(e) => setPlan({ ...plan, sittings: e.target.value })} /></div></Field>
          <Field label="Package Total (₹)"><input className="input" type="number" value={plan.total_inr} onChange={(e) => setPlan({ ...plan, total_inr: e.target.value })} /></Field>
          <Field label="Paid Installments (₹)"><input className="input" type="number" value={plan.paid_inr} onChange={(e) => setPlan({ ...plan, paid_inr: e.target.value })} /></Field>
          <div style={{ alignSelf: "end" }}>
            <div className="badge badge-warn">Balance Due: ₹{balance.toLocaleString("en-IN")}</div>
            <button className="btn btn-primary mt-1" style={{ width: "100%" }} onClick={() => onSave(`Dental Plan: ${plan.procedure} #${plan.tooth}`, { type: "treatment_plan", ...plan, balance_inr: balance })}>Save Plan & Schedule</button>
          </div>
        </div>
      )}

      {tab === "lab" && (
        <div className="grid grid-3" style={{ gap: 10 }}>
          <Field label="Dental Lab"><input className="input" value={lab.lab_name} onChange={(e) => setLab({ ...lab, lab_name: e.target.value })} /></Field>
          <Field label="Prosthesis / Item"><input className="input" value={lab.item} onChange={(e) => setLab({ ...lab, item: e.target.value })} /></Field>
          <Field label="Vita Shade"><input className="input" value={lab.shade} onChange={(e) => setLab({ ...lab, shade: e.target.value })} /></Field>
          <Field label="Expected Delivery"><input className="input" type="date" value={lab.due_date} onChange={(e) => setLab({ ...lab, due_date: e.target.value })} /></Field>
          <Field label="Order Status"><select className="input" value={lab.status} onChange={(e) => setLab({ ...lab, status: e.target.value })}><option>Sent</option><option>Try-In</option><option>Received</option><option>Fitted</option></select></Field>
          <div style={{ alignSelf: "end" }}>
            <StatusBadge status={lab.status} />
            <button className="btn btn-primary mt-1" style={{ width: "100%" }} onClick={() => onSave(`Dental Lab: ${lab.item}`, { type: "lab_order", ...lab })}>Save Lab Order</button>
          </div>
        </div>
      )}
    </div>
  );
}
