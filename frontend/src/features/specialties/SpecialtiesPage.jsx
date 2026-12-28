import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { DentalPack } from "./packs/DentalPack.jsx";
import { CardiologyPack } from "./packs/CardiologyPack.jsx";
import { PathologyPack } from "./packs/PathologyPack.jsx";
import { PsychiatryPack } from "./packs/PsychiatryPack.jsx";
import { PediatricsPack } from "./packs/PediatricsPack.jsx";
import { IvfPack } from "./packs/IvfPack.jsx";
import { OrthoPack } from "./packs/OrthoPack.jsx";
import { OphthalPack } from "./packs/OphthalPack.jsx";
import { OncologyPack } from "./packs/OncologyPack.jsx";
import { AyurvedaPack } from "./packs/AyurvedaPack.jsx";
import {
  DermaPack, EndocrinePack, EntPack, GastroPack,
  MaternityPack, NeurologyPack, PulmoPack, UrologyPack,
} from "./packs/NewSpecialtyPacks.jsx";

export function SpecialtiesPage({ packs, session, onRefresh, notify }) {
  const [activePack, setActivePack] = useState("dental");
  const [records, setRecords] = useState([]);

  async function togglePack(pack) {
    try {
      await request(`/api/tenants/${session.tenant_id}/specialties`, {
        method: "PUT",
        body: JSON.stringify({ pack_key: pack.key, enabled: !pack.enabled }),
      });
      notify(`${pack.name} ${!pack.enabled ? "enabled" : "disabled"}`);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function loadRecords(packKey) {
    try {
      const data = await request(`/api/specialties/${packKey}/records`);
      setRecords(Array.isArray(data) ? data : []);
    } catch {
      setRecords([]);
    }
  }

  useEffect(() => { loadRecords(activePack); }, [activePack]);

  async function saveRecord(packKey, title, data) {
    try {
      await request(`/api/specialties/${packKey}/records`, {
        method: "POST",
        body: JSON.stringify({ title, data }),
      });
      notify(`Saved ${title} to ${packKey}`);
      loadRecords(packKey);
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-3">
        {packs.map((p) => (
          <div className="card" key={p.key} style={{ borderColor: activePack === p.key ? "var(--brand)" : "var(--border)" }}>
            <div className="between">
              <span className="badge badge-brand">{p.category}</span>
              <button className={`btn ${p.enabled ? "btn-primary" : ""}`} onClick={() => togglePack(p)}>
                {p.enabled ? "Enabled ✓" : "Enable"}
              </button>
            </div>
            <h4 className="mt-2">{p.name}</h4>
            <p className="muted mt-1" style={{ fontSize: 12 }}>{p.description}</p>
            <button className="btn mt-2" style={{ width: "100%" }} onClick={() => setActivePack(p.key)}>
              {activePack === p.key ? "Workspace Open ↓" : "Open Deep Workspace"}
            </button>
          </div>
        ))}
      </div>

      <div className="card">
        <h3>Interactive Workspace: <span style={{ color: "var(--brand)" }}>{packs.find((p) => p.key === activePack)?.name || activePack}</span></h3>
        <div className="mt-2">
          {activePack === "dental" && <DentalPack onSave={(t, d) => saveRecord("dental", t, d)} />}
          {activePack === "cardiology" && <CardiologyPack onSave={(t, d) => saveRecord("cardiology", t, d)} />}
          {activePack === "pathology" && <PathologyPack onSave={(t, d) => saveRecord("pathology", t, d)} />}
          {activePack === "psychiatry" && <PsychiatryPack onSave={(t, d) => saveRecord("psychiatry", t, d)} />}
          {activePack === "pediatrics_nicu" && <PediatricsPack onSave={(t, d) => saveRecord("pediatrics_nicu", t, d)} notify={notify} />}
          {activePack === "ivf_gynec" && <IvfPack onSave={(t, d) => saveRecord("ivf_gynec", t, d)} />}
          {activePack === "orthopedics" && <OrthoPack onSave={(t, d) => saveRecord("orthopedics", t, d)} />}
          {activePack === "ophthalmology" && <OphthalPack onSave={(t, d) => saveRecord("ophthalmology", t, d)} />}
          {activePack === "oncology_dialysis" && <OncologyPack onSave={(t, d) => saveRecord("oncology_dialysis", t, d)} />}
          {activePack === "ayurveda" && <AyurvedaPack onSave={(t, d) => saveRecord("ayurveda", t, d)} notify={notify} />}
          {activePack === "neurology" && <NeurologyPack onSave={(t, d) => saveRecord("neurology", t, d)} />}
          {activePack === "maternity_labor" && <MaternityPack onSave={(t, d) => saveRecord("maternity_labor", t, d)} />}
          {activePack === "endocrinology" && <EndocrinePack onSave={(t, d) => saveRecord("endocrinology", t, d)} />}
          {activePack === "dermatology" && <DermaPack onSave={(t, d) => saveRecord("dermatology", t, d)} />}
          {activePack === "ent" && <EntPack onSave={(t, d) => saveRecord("ent", t, d)} />}
          {activePack === "gastroenterology" && <GastroPack onSave={(t, d) => saveRecord("gastroenterology", t, d)} />}
          {activePack === "pulmonology" && <PulmoPack onSave={(t, d) => saveRecord("pulmonology", t, d)} />}
          {activePack === "urology_nephrology" && <UrologyPack onSave={(t, d) => saveRecord("urology_nephrology", t, d)} />}
        </div>

        <div className="mt-3">
          <h4>Saved Records ({records.length})</h4>
          <div className="mt-1" style={{ display: "grid", gap: 6 }}>
            {records.length === 0 && <div className="muted" style={{ fontSize: 12 }}>No records saved yet for this specialty pack.</div>}
            {records.map((r) => (
              <div key={r.id} className="between" style={{ padding: "8px 10px", background: "var(--surface-subtle)", borderRadius: 8, fontSize: 12.5 }}>
                <div><strong>{r.title}</strong><div className="muted" style={{ fontSize: 11 }}>{JSON.stringify(r.data)}</div></div>
                <span className="muted" style={{ fontSize: 11 }}>{String(r.created_at).slice(0, 10)}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
