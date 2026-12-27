import { useState } from "react";
import { request } from "../../../lib/api.js";
import { Field } from "../../../components/ui.jsx";

export function AyurvedaPack({ onSave, notify }) {
  const [prakriti, setPrakriti] = useState("Vata-Pitta");
  const [therapy, setTherapy] = useState({ name: "Shirodhara", room: "Therapy Room 2", therapist: "Vaidya Meera", days: 7, start_date: "2026-12-28" });
  const [herb, setHerb] = useState("Ashwagandha Churna 200g + Brahmi Taila");

  async function orderHerbalPharmacy() {
    try {
      await request("/api/pharmacy/indents", {
        method: "POST",
        body: JSON.stringify({ ward_name: "Ayurveda Therapy", items: [{ drug: herb, qty: 1 }] }),
      });
      notify("Herbal pharmacy indent sent to Central Store");
    } catch (err) {
      notify(err.message);
    }
  }

  return (
    <div className="grid" style={{ gap: 12 }}>
      <div className="grid grid-3" style={{ gap: 10 }}>
        <Field label="Prakriti Assessment"><select className="input" value={prakriti} onChange={(e) => setPrakriti(e.target.value)}><option>Vata</option><option>Pitta</option><option>Kapha</option><option>Vata-Pitta</option><option>Pitta-Kapha</option><option>Tridosha</option></select></Field>
        <Field label="Panchakarma Therapy"><select className="input" value={therapy.name} onChange={(e) => setTherapy({ ...therapy, name: e.target.value })}><option>Shirodhara</option><option>Abhyanga</option><option>Virechana</option><option>Basti</option><option>Nasya</option></select></Field>
        <Field label="Therapy Room"><input className="input" value={therapy.room} onChange={(e) => setTherapy({ ...therapy, room: e.target.value })} /></Field>
        <Field label="Therapist"><input className="input" value={therapy.therapist} onChange={(e) => setTherapy({ ...therapy, therapist: e.target.value })} /></Field>
        <Field label="Start Date"><input className="input" type="date" value={therapy.start_date} onChange={(e) => setTherapy({ ...therapy, start_date: e.target.value })} /></Field>
        <Field label="Duration (Days)"><input className="input" type="number" value={therapy.days} onChange={(e) => setTherapy({ ...therapy, days: e.target.value })} /></Field>
      </div>
      <div className="row">
        <input className="input" style={{ flex: 1 }} value={herb} onChange={(e) => setHerb(e.target.value)} placeholder="Herbal formulation..." />
        <button className="btn" onClick={orderHerbalPharmacy}>🌿 Indent Herbal Pharmacy</button>
        <button className="btn btn-primary" onClick={() => onSave(`${therapy.name} (${therapy.days}d · ${prakriti})`, { type: "ayurveda_plan", prakriti, ...therapy, herb })}>Save Therapy Schedule</button>
      </div>
    </div>
  );
}
