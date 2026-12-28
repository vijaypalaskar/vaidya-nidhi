import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { downloadFile } from "../../lib/download.js";
import { StatusBadge, Tabs } from "../../components/ui.jsx";

const MODULES = [
  { id: "mgps", label: "MGPS / O₂ Gas" },
  { id: "licenses", label: "Statutory Licenses" },
  { id: "oncall", label: "On-Call Doctors" },
  { id: "hai", label: "HICC / HAI" },
  { id: "sbar", label: "SBAR Handover" },
  { id: "porters", label: "Porter Dispatch" },
  { id: "rfqs", label: "RFQ 3-Quote" },
  { id: "mortuary", label: "Mortuary / MCCD" },
  { id: "crm", label: "Camp / CRM" },
  { id: "feedback", label: "Feedback / NPS" },
  { id: "charity", label: "PMJAY / Charity" },
  { id: "fleet", label: "Ambulance Fleet" },
];

export function OpsPlusPages({ notify }) {
  const [tab, setTab] = useState("mgps");
  const [rows, setRows] = useState([]);
  const [form, setForm] = useState({});

  async function load(t = tab) {
    setRows(await request(`/api/ops/${t}`).catch(() => []));
  }
  useEffect(() => { load(tab); setForm({}); }, [tab]);

  async function submit(e) {
    e.preventDefault();
    try {
      await request(`/api/ops/${tab}`, { method: "POST", body: JSON.stringify(form) });
      notify(`Saved to ${tab.toUpperCase()}`);
      setForm({});
      load(tab);
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="between">
        <div>
          <h3>Hospital Command Center Plus</h3>
          <div className="muted">MGPS Oxygen, Statutory Licenses, HICC/HAI, On-Call Board, Mortuary, RFQ 3-Quote, SBAR, Porter, CRM, NPS, Charity & Fleet</div>
        </div>
        <button type="button" className="btn btn-primary" onClick={() => downloadFile("/api/ops/compliance/nabh-dossier-pdf", "nabh-audit-dossier.pdf")}>
          Download NABH Audit Dossier PDF
        </button>
      </div>

      <div className="card">
        <Tabs active={tab} onChange={setTab} items={MODULES} />

        {/* Quick add bar per module */}
        {tab === "mgps" && (
          <form onSubmit={submit} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <select className="input" style={{ width: 90 }} value={form.gas_type || "O2"} onChange={(e) => setForm({ ...form, gas_type: e.target.value })}><option>O2</option><option>N2O</option><option>Air</option><option>Vacuum</option></select>
            <input className="input" style={{ width: 110 }} type="number" step="0.5" placeholder="PSI" value={form.manifold_psi || ""} onChange={(e) => setForm({ ...form, manifold_psi: Number(e.target.value) })} />
            <input className="input" style={{ width: 110 }} type="number" placeholder="Jumbo Full" value={form.jumbo_full || ""} onChange={(e) => setForm({ ...form, jumbo_full: Number(e.target.value) })} />
            <input className="input" style={{ width: 110 }} type="number" placeholder="D-Type Full" value={form.d_type_full || ""} onChange={(e) => setForm({ ...form, d_type_full: Number(e.target.value) })} />
            <input className="input" style={{ width: 180 }} placeholder="Notes" value={form.notes || ""} onChange={(e) => setForm({ ...form, notes: e.target.value })} />
            <button className="btn btn-primary" type="submit">+ Log Gas</button>
          </form>
        )}
        {tab === "licenses" && (
          <form onSubmit={submit} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <input className="input" required style={{ width: 200 }} placeholder="License (Fire NOC / AERB)" value={form.license_name || ""} onChange={(e) => setForm({ ...form, license_name: e.target.value })} />
            <input className="input" style={{ width: 160 }} placeholder="Authority" value={form.authority || ""} onChange={(e) => setForm({ ...form, authority: e.target.value })} />
            <input className="input" style={{ width: 150 }} placeholder="License No" value={form.license_no || ""} onChange={(e) => setForm({ ...form, license_no: e.target.value })} />
            <input className="input" style={{ width: "auto" }} type="date" value={form.valid_until || ""} onChange={(e) => setForm({ ...form, valid_until: e.target.value })} />
            <button className="btn btn-primary" type="submit">+ Add License</button>
          </form>
        )}
        {tab === "oncall" && (
          <form onSubmit={submit} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <input className="input" required style={{ width: 150 }} placeholder="Department" value={form.department || ""} onChange={(e) => setForm({ ...form, department: e.target.value })} />
            <input className="input" required style={{ width: 190 }} placeholder="Doctor Name" value={form.doctor_name || ""} onChange={(e) => setForm({ ...form, doctor_name: e.target.value })} />
            <input className="input" style={{ width: 130 }} placeholder="Phone" value={form.phone || ""} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
            <button className="btn btn-primary" type="submit">+ Assign On-Call</button>
          </form>
        )}
        {tab === "porters" && (
          <form onSubmit={submit} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <input className="input" required style={{ width: 160 }} placeholder="Patient Name" value={form.patient_name || ""} onChange={(e) => setForm({ ...form, patient_name: e.target.value })} />
            <input className="input" required style={{ width: 130 }} placeholder="From Ward" value={form.from_location || ""} onChange={(e) => setForm({ ...form, from_location: e.target.value })} />
            <input className="input" required style={{ width: 130 }} placeholder="To (OT/CT)" value={form.to_location || ""} onChange={(e) => setForm({ ...form, to_location: e.target.value })} />
            <select className="input" style={{ width: "auto" }} value={form.transport_mode || "Wheelchair"} onChange={(e) => setForm({ ...form, transport_mode: e.target.value })}><option>Wheelchair</option><option>Stretcher</option><option>Bed</option><option>OxygenTrolley</option></select>
            <button className="btn btn-primary" type="submit">+ Request Porter</button>
          </form>
        )}
        {tab === "sbar" && (
          <form onSubmit={submit} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <input className="input" required style={{ width: 120 }} placeholder="Ward" value={form.ward_name || ""} onChange={(e) => setForm({ ...form, ward_name: e.target.value })} />
            <input className="input" required style={{ width: 150 }} placeholder="Patient" value={form.patient_name || ""} onChange={(e) => setForm({ ...form, patient_name: e.target.value })} />
            <input className="input" required style={{ width: 220 }} placeholder="Situation" value={form.situation || ""} onChange={(e) => setForm({ ...form, situation: e.target.value })} />
            <input className="input" style={{ width: 200 }} placeholder="Recommendation" value={form.recommendation || ""} onChange={(e) => setForm({ ...form, recommendation: e.target.value })} />
            <button className="btn btn-primary" type="submit">+ Log SBAR</button>
          </form>
        )}
        {tab === "feedback" && (
          <form onSubmit={submit} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <input className="input" required style={{ width: 160 }} placeholder="Patient Name" value={form.patient_name || ""} onChange={(e) => setForm({ ...form, patient_name: e.target.value })} />
            <input className="input" style={{ width: 130 }} placeholder="Department" value={form.department || "IPD"} onChange={(e) => setForm({ ...form, department: e.target.value })} />
            <select className="input" style={{ width: "auto" }} value={form.rating || 5} onChange={(e) => setForm({ ...form, rating: Number(e.target.value) })}><option value={5}>5 Stars</option><option value={4}>4 Stars</option><option value={3}>3 Stars</option><option value={2}>2 Stars</option><option value={1}>1 Star</option></select>
            <input className="input" style={{ width: 220 }} placeholder="Feedback" value={form.comments || ""} onChange={(e) => setForm({ ...form, comments: e.target.value })} />
            <button className="btn btn-primary" type="submit">+ Save NPS</button>
          </form>
        )}

        <div className="table-wrap mt-3">
          <table>
            <thead>
              <tr>
                {rows.length > 0 ? Object.keys(rows[0]).filter((k) => k !== "id").map((k) => <th key={k}>{k.replaceAll("_", " ")}</th>) : <th>Records</th>}
                {(tab === "porters" || tab === "sbar") && <th>Action</th>}
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.id}>
                  {Object.keys(r).filter((k) => k !== "id").map((k) => (
                    <td key={k}>{k === "status" || k === "pro_followup_status" ? <StatusBadge status={String(r[k])} /> : String(r[k] ?? "—")}</td>
                  ))}
                  {tab === "porters" && <td>{r.status !== "Completed" && <button className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={async () => { await request(`/api/ops/porters/${r.id}`, { method: "PATCH", body: JSON.stringify({ status: "Completed" }) }); load(tab); }}>Complete</button>}</td>}
                  {tab === "sbar" && <td>{r.status === "Pending" && <button className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={async () => { await request(`/api/ops/sbar/${r.id}`, { method: "PATCH" }); load(tab); }}>Acknowledge</button>}</td>}
                </tr>
              ))}
              {rows.length === 0 && <tr><td className="muted">No records in {tab.toUpperCase()} yet.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
