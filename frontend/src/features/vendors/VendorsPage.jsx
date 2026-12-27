import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge } from "../../components/ui.jsx";
import { CsvExportButton } from "../../components/CsvTools.jsx";

export function VendorsPage({ contracts, onRefresh, notify }) {
  const [open, setOpen] = useState(false);
  const [attTarget, setAttTarget] = useState(null);
  const [present, setPresent] = useState(10);
  const [form, setForm] = useState({ service_type: "Security", vendor_name: "", contact_phone: "", contract_monthly_inr: 150000, headcount_required: 10, penalty_per_shortfall_inr: 700, pf_esic_verified: true, police_verified_count: 10 });

  async function saveContract(e) {
    e.preventDefault();
    try {
      await request("/api/ops/contracts", {
        method: "POST",
        body: JSON.stringify({
          ...form, contract_monthly_inr: Number(form.contract_monthly_inr),
          headcount_required: Number(form.headcount_required),
          penalty_per_shortfall_inr: Number(form.penalty_per_shortfall_inr),
          police_verified_count: Number(form.police_verified_count),
        }),
      });
      notify("Outsourced contract created");
      setOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function logAttendance() {
    if (!attTarget) return;
    try {
      const res = await request(`/api/ops/contracts/${attTarget.id}/attendance`, {
        method: "POST",
        body: JSON.stringify({ shift_name: "Morning", present_count: Number(present) }),
      });
      notify(`Attendance logged · Shortfall: ${res.shortfall_count} · Penalty: ₹${res.penalty_inr}`);
      setAttTarget(null);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="card">
      <div className="between">
        <div>
          <h3>Outsourced Contractors & HR Engine</h3>
          <div className="muted" style={{ fontSize: 12 }}>Security, Housekeeping, Canteen, Laundry & BMW — shift shortfalls compute penalties automatically</div>
        </div>
        <div className="row">
          <CsvExportButton href="/api/ops/contracts/export.csv" label="Export CSV" />
          <button className="btn btn-primary" onClick={() => setOpen(true)}>+ Add Contract</button>
        </div>
      </div>
      <div className="table-wrap mt-2">
        <table>
          <thead><tr><th>Service</th><th>Vendor</th><th>Headcount</th><th>Monthly</th><th>Shortfall Penalty</th><th>PF/ESIC</th><th>Status</th><th>Action</th></tr></thead>
          <tbody>
            {contracts.map((c) => (
              <tr key={c.id}>
                <td><span className="badge badge-brand">{c.service_type}</span></td>
                <td><strong>{c.vendor_name}</strong><div className="muted" style={{ fontSize: 11 }}>{c.contact_phone}</div></td>
                <td>{c.headcount_required} (Pol: {c.police_verified_count})</td>
                <td>₹{Number(c.contract_monthly_inr).toLocaleString("en-IN")}</td>
                <td>₹{c.penalty_per_shortfall_inr}/head</td>
                <td>{c.pf_esic_verified ? "✅ Verified" : "⏳ Pending"}</td>
                <td><StatusBadge status={c.status} /></td>
                <td><button className="btn" onClick={() => { setAttTarget(c); setPresent(c.headcount_required); }}>Shift Punch</button></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal open={open} title="Add Outsourced Service Contract" onClose={() => setOpen(false)}>
        <form onSubmit={saveContract} className="grid" style={{ gap: 10 }}>
          <Field label="Service"><select className="input" value={form.service_type} onChange={(e) => setForm({ ...form, service_type: e.target.value })}><option>Security</option><option>Housekeeping</option><option>Canteen</option><option>Laundry</option><option>BMW</option></select></Field>
          <Field label="Vendor Name"><input className="input" required value={form.vendor_name} onChange={(e) => setForm({ ...form, vendor_name: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Monthly Contract (₹)"><input className="input" type="number" value={form.contract_monthly_inr} onChange={(e) => setForm({ ...form, contract_monthly_inr: e.target.value })} /></Field>
            <Field label="Required Headcount"><input className="input" type="number" value={form.headcount_required} onChange={(e) => setForm({ ...form, headcount_required: e.target.value })} /></Field>
          </div>
          <Field label="Penalty / Shortfall Head (₹)"><input className="input" type="number" value={form.penalty_per_shortfall_inr} onChange={(e) => setForm({ ...form, penalty_per_shortfall_inr: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Save Contract</button>
        </form>
      </Modal>

      <Modal open={Boolean(attTarget)} title={`Shift Attendance: ${attTarget?.vendor_name || ""}`} onClose={() => setAttTarget(null)}>
        <div className="grid" style={{ gap: 10 }}>
          <div className="muted">Required headcount: {attTarget?.headcount_required} · Penalty: ₹{attTarget?.penalty_per_shortfall_inr}/missing staff</div>
          <Field label="Present Count"><input className="input" type="number" value={present} onChange={(e) => setPresent(e.target.value)} /></Field>
          <button className="btn btn-primary" onClick={logAttendance}>Submit Attendance & Calculate Penalty</button>
        </div>
      </Modal>
    </div>
  );
}
