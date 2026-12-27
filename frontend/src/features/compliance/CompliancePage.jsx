import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge } from "../../components/ui.jsx";
import { CsvExportButton } from "../../components/CsvTools.jsx";

export function CompliancePage({ compliance, onRefresh, notify }) {
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState({ record_kind: "PCPNDT_FormF", reference_no: "", title: "", due_date: "" });

  async function save(e) {
    e.preventDefault();
    try {
      await request("/api/ops/compliance", { method: "POST", body: JSON.stringify(form) });
      notify("Compliance record saved");
      setOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="card">
      <div className="between">
        <div>
          <h3>NABH, ABDM (M1/M2/M3 & NHCX), PCPNDT Form F & MTP</h3>
          <div className="muted" style={{ fontSize: 12 }}>Includes biomedical equipment AMC & municipal birth/death registers</div>
        </div>
        <div className="row">
          <CsvExportButton href="/api/ops/compliance/export.csv" label="Export CSV" />
          <button className="btn btn-primary" onClick={() => setOpen(true)}>+ Log Compliance Record</button>
        </div>
      </div>
      <div className="table-wrap mt-2">
        <table>
          <thead><tr><th>Kind</th><th>Reference</th><th>Title</th><th>Due Date</th><th>Status</th></tr></thead>
          <tbody>
            {compliance.map((c) => (
              <tr key={c.id}>
                <td><span className="badge badge-brand">{c.record_kind}</span></td>
                <td>{c.reference_no}</td><td><strong>{c.title}</strong></td><td>{c.due_date || "-"}</td><td><StatusBadge status={c.status} /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <Modal open={open} title="Add Compliance / Statutory Record" onClose={() => setOpen(false)}>
        <form onSubmit={save} className="grid" style={{ gap: 10 }}>
          <Field label="Category"><select className="input" value={form.record_kind} onChange={(e) => setForm({ ...form, record_kind: e.target.value })}>
            <option>ABDM_M1</option><option>ABDM_M2</option><option>ABDM_M3</option><option>NHCX</option>
            <option>BiomedicalAMC</option><option>PCPNDT_FormF</option><option>MTP_Register</option>
            <option>BirthExport</option><option>DeathExport</option><option>NABH_Audit</option>
          </select></Field>
          <Field label="Reference No."><input className="input" required value={form.reference_no} onChange={(e) => setForm({ ...form, reference_no: e.target.value })} /></Field>
          <Field label="Title"><input className="input" required value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} /></Field>
          <Field label="Due Date"><input className="input" type="date" value={form.due_date} onChange={(e) => setForm({ ...form, due_date: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Save Record</button>
        </form>
      </Modal>
    </div>
  );
}
