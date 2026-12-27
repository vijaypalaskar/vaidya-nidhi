import { useState } from "react";
import { request } from "../../../lib/api.js";
import { Field, Tabs } from "../../../components/ui.jsx";

export function PediatricsPack({ onSave, notify }) {
  const [tab, setTab] = useState("growth");
  const [ageMo, setAgeMo] = useState(24);
  const [weightKg, setWeightKg] = useState(12.2);
  const [heightCm, setHeightCm] = useState(87);
  const [nicu, setNicu] = useState({ incubator_temp: 36.6, phototherapy: "Single Surface Blue", hours: 12, bilirubin: 14.2 });
  const [vax, setVax] = useState({ child_name: "Aarav Kulkarni", phone: "9822011103", vaccine: "MMR Booster", due_date: "2027-01-15" });

  const paracetamolMg = Math.round(Number(weightKg) * 15);
  const p50 = [[0,3.3],[12,9.6],[24,12.2],[36,14.3],[48,16.3],[60,18.3]];
  const x = (m) => 30 + (Math.min(60, Math.max(0, m)) / 60) * 340;
  const y = (kg) => 150 - (Math.min(24, Math.max(0, kg)) / 24) * 130;
  const path50 = p50.map(([m, kg], i) => `${i === 0 ? "M" : "L"}${x(m)},${y(kg)}`).join(" ");

  async function sendVaccineReminder() {
    try {
      const r = await request("/api/specialties/pediatrics/vaccine-remind", { method: "POST", body: JSON.stringify(vax) });
      notify(r.live_sent ? "WhatsApp vaccine reminder sent!" : `Queued (dummy WA key): ${r.message.slice(0, 50)}...`);
    } catch (err) {
      notify(err.message);
    }
  }

  return (
    <div>
      <Tabs active={tab} onChange={setTab} items={[
        { id: "growth", label: "IAP Growth Curve & Micro-Dose" },
        { id: "nicu", label: "NICU Incubator / Phototherapy" },
        { id: "vax", label: "WhatsApp Vaccine Reminders" },
      ]} />

      {tab === "growth" && (
        <div className="grid grid-2" style={{ gap: 14 }}>
          <div className="grid" style={{ gap: 8 }}>
            <div className="grid grid-3" style={{ gap: 8 }}>
              <Field label="Age (mo)"><input className="input" type="number" value={ageMo} onChange={(e) => setAgeMo(e.target.value)} /></Field>
              <Field label="Weight (kg)"><input className="input" type="number" step="0.1" value={weightKg} onChange={(e) => setWeightKg(e.target.value)} /></Field>
              <Field label="Height (cm)"><input className="input" type="number" value={heightCm} onChange={(e) => setHeightCm(e.target.value)} /></Field>
            </div>
            <div className="card" style={{ background: "var(--brand-soft)" }}>
              <strong>Micro-Dosage Calc (15 mg/kg):</strong> Paracetamol = <strong>{paracetamolMg} mg</strong> ({(paracetamolMg / 25).toFixed(1)} ml of 125mg/5ml syrup)
            </div>
            <button className="btn btn-primary" onClick={() => onSave(`Growth Plot ${ageMo}mo`, { type: "growth", ageMo, weightKg, heightCm, paracetamolMg })}>Save Growth Chart</button>
          </div>
          <svg viewBox="0 0 400 170" style={{ width: "100%", background: "var(--surface-subtle)", borderRadius: 10 }}>
            <path d={path50} fill="none" stroke="#0f766e" strokeWidth="2.5" />
            <text x="320" y="34" fontSize="10" fill="#0f766e">IAP 50th pct</text>
            <circle cx={x(Number(ageMo))} cy={y(Number(weightKg))} r="6" fill="#e11d48" />
            <text x={x(Number(ageMo)) + 8} y={y(Number(weightKg)) + 4} fontSize="10" fill="currentColor">Patient ({weightKg}kg)</text>
          </svg>
        </div>
      )}

      {tab === "nicu" && (
        <div className="grid grid-4" style={{ gap: 10 }}>
          <Field label="Incubator Temp (°C)"><input className="input" type="number" step="0.1" value={nicu.incubator_temp} onChange={(e) => setNicu({ ...nicu, incubator_temp: e.target.value })} /></Field>
          <Field label="Phototherapy Mode"><select className="input" value={nicu.phototherapy} onChange={(e) => setNicu({ ...nicu, phototherapy: e.target.value })}><option>Off</option><option>Single Surface Blue</option><option>Double Surface LED</option><option>Biliblanket</option></select></Field>
          <Field label="Exposure Hours"><input className="input" type="number" value={nicu.hours} onChange={(e) => setNicu({ ...nicu, hours: e.target.value })} /></Field>
          <Field label="Serum Bilirubin (mg/dL)"><input className="input" type="number" step="0.1" value={nicu.bilirubin} onChange={(e) => setNicu({ ...nicu, bilirubin: e.target.value })} /></Field>
          <button className="btn btn-primary" onClick={() => onSave(`NICU Flowsheet (Bili ${nicu.bilirubin})`, { type: "nicu_flowsheet", ...nicu })}>Save Flowsheet</button>
        </div>
      )}

      {tab === "vax" && (
        <div className="grid grid-4" style={{ gap: 10 }}>
          <Field label="Child Name"><input className="input" value={vax.child_name} onChange={(e) => setVax({ ...vax, child_name: e.target.value })} /></Field>
          <Field label="Parent WhatsApp"><input className="input" value={vax.phone} onChange={(e) => setVax({ ...vax, phone: e.target.value })} /></Field>
          <Field label="Vaccine Due"><input className="input" value={vax.vaccine} onChange={(e) => setVax({ ...vax, vaccine: e.target.value })} /></Field>
          <Field label="Due Date"><input className="input" type="date" value={vax.due_date} onChange={(e) => setVax({ ...vax, due_date: e.target.value })} /></Field>
          <button className="btn btn-primary" onClick={sendVaccineReminder}>📲 Trigger WhatsApp Reminder</button>
        </div>
      )}
    </div>
  );
}
