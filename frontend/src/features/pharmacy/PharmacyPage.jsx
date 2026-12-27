import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";
import { CsvExportButton, CsvImportButton } from "../../components/CsvTools.jsx";

export function PharmacyPage({ batches, indents, narcotics, pos, onRefresh, notify }) {
  const [tab, setTab] = useState("stock");
  const [addOpen, setAddOpen] = useState(false);
  const [narcOpen, setNarcOpen] = useState(false);
  const [posOpen, setPosOpen] = useState(false);
  const [posForm, setPosForm] = useState({ drug_name: "", quantity: 1, patient_name: "" });
  const [form, setForm] = useState({ sku: "", drug_name: "", generic_name: "", batch_number: "", expiry_date: "2027-12-31", quantity: 100, reorder_level: 25, mrp_inr: 120, schedule_class: "H", supplier_name: "" });

  async function dispensePOS(e) {
    e.preventDefault();
    try {
      const r = await request("/api/pharmacy/dispense", {
        method: "POST",
        body: JSON.stringify({ ...posForm, quantity: Number(posForm.quantity) }),
      });
      notify(`Dispensed ${r.quantity}x from batch ${r.batch_number} · ₹${r.total_inr}`);
      setPosOpen(false);
      setPosForm({ drug_name: "", quantity: 1, patient_name: "" });
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function issueIndent(id) {
    try {
      await request(`/api/pharmacy/indents/${id}/issue`, { method: "POST" });
      notify("Ward indent issued");
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function updatePO(id, status) {
    try {
      await request(`/api/pharmacy/purchase-orders/${id}/status`, { method: "POST", body: JSON.stringify({ status }) });
      notify(`PO marked ${status}`);
      onRefresh();
    } catch (err) { notify(err.message); }
  }
  const [nForm, setNForm] = useState({ drug_name: "Fentanyl 50mcg Inj", prescribing_doctor: "dr.deshmukh", quantity_dispensed: 1, notes: "OT anesthesia use" });

  async function saveBatch(e) {
    e.preventDefault();
    try {
      await request("/api/pharmacy/batches", {
        method: "POST",
        body: JSON.stringify({ ...form, quantity: Number(form.quantity), reorder_level: Number(form.reorder_level), mrp_inr: Number(form.mrp_inr) }),
      });
      notify("Batch added to FIFO inventory");
      setAddOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function saveNarcotic(e) {
    e.preventDefault();
    try {
      await request("/api/pharmacy/narcotics", { method: "POST", body: JSON.stringify({ ...nForm, quantity_dispensed: Number(nForm.quantity_dispensed) }) });
      notify("Narcotics register entry signed & logged");
      setNarcOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="card">
      <div className="between">
        <Tabs active={tab} onChange={setTab} items={[
          { id: "stock", label: `Medicine Stock (${batches.length})` },
          { id: "indents", label: `Ward Requests (${indents.length})` },
          { id: "narcotics", label: `Controlled Drugs (${narcotics.length})` },
          { id: "pos", label: `Supplier Orders (${pos.length})` },
        ]} />
        <div className="row">
          {tab === "stock" && (
            <>
              <CsvImportButton
                label="Import Stock CSV"
                title="Bulk Import Pharmacy Batches (CSV)"
                endpoint="/api/pharmacy/batches/import"
                templateHeaders="SKU,DrugName,BatchNumber,ExpiryDate,Quantity,MRPINR,ScheduleClass"
                sampleRow="DRG-PARA650,Dolo 650mg,B-27A1,2027-12-31,500,32.50,OTC"
                templateFilename="pharmacy-stock-template.csv"
                onDone={onRefresh}
                notify={notify}
              />
              <CsvExportButton href="/api/pharmacy/batches/export.csv" label="Export CSV" />
              <button className="btn" onClick={() => setPosOpen(true)}>Sell Medicine</button>
              <button className="btn btn-primary" onClick={() => setAddOpen(true)}>+ Add Stock</button>
            </>
          )}
          {tab === "narcotics" && <button className="btn btn-danger" onClick={() => setNarcOpen(true)}>+ Log Schedule X</button>}
        </div>
      </div>

      {tab === "stock" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>SKU</th><th>Drug</th><th>Batch</th><th>Expiry</th><th>Qty</th><th>MRP</th><th>Class</th></tr></thead>
            <tbody>
              {batches.map((b) => (
                <tr key={b.id}>
                  <td>{b.sku}</td><td><strong>{b.drug_name}</strong><div className="muted" style={{ fontSize: 11 }}>{b.generic_name}</div></td>
                  <td>{b.batch_number}</td><td>{b.expiry_date}</td>
                  <td>{b.quantity} {b.low_stock ? <span className="badge badge-warn">Low</span> : null}</td>
                  <td>₹{b.mrp_inr}</td><td><StatusBadge status={b.schedule_class} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {tab === "indents" && (
        <table><thead><tr><th>Ward</th><th>Requested By</th><th>Status</th><th>Created</th><th>Action</th></tr></thead>
        <tbody>{indents.map((i) => <tr key={i.id}><td>{i.ward_name}</td><td>{i.requested_by}</td><td><StatusBadge status={i.status} /></td><td>{String(i.created_at).slice(0, 10)}</td><td>{i.status === "Requested" && <button className="btn btn-primary" onClick={() => issueIndent(i.id)}>Issue</button>}</td></tr>)}</tbody></table>
      )}

      {tab === "narcotics" && (
        <table><thead><tr><th>Drug</th><th>Doctor</th><th>Qty</th><th>Dispensed By</th><th>Notes</th></tr></thead>
        <tbody>{narcotics.map((n) => <tr key={n.id}><td><strong>{n.drug_name}</strong></td><td>{n.prescribing_doctor}</td><td>{n.quantity_dispensed}</td><td>{n.dispensed_by}</td><td>{n.notes}</td></tr>)}</tbody></table>
      )}

      {tab === "pos" && (
        <table><thead><tr><th>PO #</th><th>Vendor</th><th>Total</th><th>Status</th><th>Action</th></tr></thead>
        <tbody>{pos.map((p) => <tr key={p.id}><td>{p.po_number}</td><td>{p.vendor_name}</td><td>₹{p.total_inr}</td><td><StatusBadge status={p.status} /></td><td><div className="row">{p.status === "Draft" && <button className="btn" onClick={() => updatePO(p.id, "Approved")}>Approve</button>}{p.status === "Approved" && <button className="btn btn-primary" onClick={() => updatePO(p.id, "Received")}>Receive GRN</button>}</div></td></tr>)}</tbody></table>
      )}

      <Modal open={addOpen} title="Add Pharmacy Batch (FIFO)" onClose={() => setAddOpen(false)}>
        <form onSubmit={saveBatch} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="SKU"><input className="input" required value={form.sku} onChange={(e) => setForm({ ...form, sku: e.target.value })} /></Field>
            <Field label="Batch Number"><input className="input" required value={form.batch_number} onChange={(e) => setForm({ ...form, batch_number: e.target.value })} /></Field>
          </div>
          <Field label="Drug Name"><input className="input" required value={form.drug_name} onChange={(e) => setForm({ ...form, drug_name: e.target.value })} /></Field>
          <div className="grid grid-3" style={{ gap: 10 }}>
            <Field label="Expiry Date"><input className="input" type="date" value={form.expiry_date} onChange={(e) => setForm({ ...form, expiry_date: e.target.value })} /></Field>
            <Field label="Qty"><input className="input" type="number" value={form.quantity} onChange={(e) => setForm({ ...form, quantity: e.target.value })} /></Field>
            <Field label="MRP (₹)"><input className="input" type="number" value={form.mrp_inr} onChange={(e) => setForm({ ...form, mrp_inr: e.target.value })} /></Field>
          </div>
          <Field label="Schedule Class"><select className="input" value={form.schedule_class} onChange={(e) => setForm({ ...form, schedule_class: e.target.value })}><option>OTC</option><option>H</option><option>H1</option><option>X_Narcotic</option></select></Field>
          <button className="btn btn-primary" type="submit">Add Batch</button>
        </form>
      </Modal>

      <Modal open={narcOpen} title="Log Schedule X / Narcotic Dispense" onClose={() => setNarcOpen(false)}>
        <form onSubmit={saveNarcotic} className="grid" style={{ gap: 10 }}>
          <Field label="Drug Name"><input className="input" required value={nForm.drug_name} onChange={(e) => setNForm({ ...nForm, drug_name: e.target.value })} /></Field>
          <Field label="Prescribing Doctor"><input className="input" required value={nForm.prescribing_doctor} onChange={(e) => setNForm({ ...nForm, prescribing_doctor: e.target.value })} /></Field>
          <Field label="Qty Dispensed"><input className="input" type="number" value={nForm.quantity_dispensed} onChange={(e) => setNForm({ ...nForm, quantity_dispensed: e.target.value })} /></Field>
          <Field label="Clinical Notes"><input className="input" value={nForm.notes} onChange={(e) => setNForm({ ...nForm, notes: e.target.value })} /></Field>
          <button className="btn btn-danger" type="submit">Sign & Record Dispense</button>
        </form>
      </Modal>

      <Modal open={posOpen} title="Quick Medicine Sale (Oldest Expiry First)" onClose={() => setPosOpen(false)}>
        <form onSubmit={dispensePOS} className="grid" style={{ gap: 10 }}>
          <Field label="Drug Name (auto-picks oldest expiry batch)"><input className="input" required value={posForm.drug_name} onChange={(e) => setPosForm({ ...posForm, drug_name: e.target.value })} placeholder="Paracetamol" /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Quantity"><input className="input" type="number" min="1" required value={posForm.quantity} onChange={(e) => setPosForm({ ...posForm, quantity: e.target.value })} /></Field>
            <Field label="Patient Name"><input className="input" value={posForm.patient_name} onChange={(e) => setPosForm({ ...posForm, patient_name: e.target.value })} placeholder="Walk-in / OPD" /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Deduct Oldest Batch & Bill</button>
        </form>
      </Modal>
    </div>
  );
}
