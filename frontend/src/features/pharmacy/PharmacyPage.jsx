import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";
import { DateRangeBar, buildDateQuery } from "../../components/DateRangeBar.jsx";
import { downloadFile } from "../../lib/download.js";
import { CsvExportButton, CsvImportButton } from "../../components/CsvTools.jsx";
import { PharmacyProTabs } from "./PharmacyProTabs.jsx";

export function PharmacyPage({ batches, indents, narcotics, pos, onRefresh, notify, forcedTab = "" }) {
  const [tab, setTab] = useState(forcedTab || "orders");
  useEffect(() => { if (forcedTab) setTab(forcedTab); }, [forcedTab]);
  const [orders, setOrders] = useState([]);
  const [dateRange, setDateRange] = useState({ period: "all", from: "", to: "" });
  const [orderOpen, setOrderOpen] = useState(false);
  const [editOrder, setEditOrder] = useState(null);
  const [rxFile, setRxFile] = useState(null);
  const [ordForm, setOrdForm] = useState({ patient_name: "", patient_phone: "", doctor_name: "", items_text: "", total_inr: 0, status: "Pending", notes: "" });
  const [addOpen, setAddOpen] = useState(false);

  async function loadOrders(range = dateRange) {
    try {
      const qs = buildDateQuery(range);
      const data = await request(`/api/pharmacy/orders${qs ? "?" + qs : ""}`);
      setOrders(data);
    } catch { setOrders([]); }
  }

  useEffect(() => { loadOrders(dateRange); }, [dateRange.period, dateRange.from, dateRange.to]);

  async function saveOrder(e) {
    e.preventDefault();
    try {
      let rxFileId = editOrder?.prescription_file_id || 0;
      if (rxFile) {
        const fd = new FormData();
        fd.append("category", "clinical");
        fd.append("file", rxFile);
        const uploaded = await request("/api/files", { method: "POST", body: fd });
        rxFileId = uploaded.id || 0;
      }
      const items = ordForm.items_text
        ? ordForm.items_text.split(",").map((s) => ({ name: s.trim() })).filter((i) => i.name)
        : [];
      if (editOrder) {
        await request(`/api/pharmacy/orders/${editOrder.id}`, {
          method: "PATCH",
          body: JSON.stringify({
            patient_name: ordForm.patient_name,
            patient_phone: ordForm.patient_phone,
            doctor_name: ordForm.doctor_name,
            total_inr: Number(ordForm.total_inr || 0),
            status: ordForm.status,
            prescription_file_id: rxFileId,
            notes: ordForm.notes,
          }),
        });
        notify(`Order ${editOrder.order_no} updated`);
      } else {
        const created = await request("/api/pharmacy/orders", {
          method: "POST",
          body: JSON.stringify({
            patient_name: ordForm.patient_name,
            patient_phone: ordForm.patient_phone,
            doctor_name: ordForm.doctor_name,
            items,
            total_inr: Number(ordForm.total_inr || 0),
            status: ordForm.status,
            prescription_file_id: rxFileId,
            notes: ordForm.notes,
          }),
        });
        notify(`Order ${created.order_no} saved`);
      }
      setOrderOpen(false);
      setEditOrder(null);
      setRxFile(null);
      setOrdForm({ patient_name: "", patient_phone: "", doctor_name: "", items_text: "", total_inr: 0, status: "Pending", notes: "" });
      loadOrders();
    } catch (err) { notify(err.message); }
  }

  async function setOrderStatus(id, status) {
    try {
      await request(`/api/pharmacy/orders/${id}`, { method: "PATCH", body: JSON.stringify({ status }) });
      notify(`Order marked ${status}`);
      loadOrders();
    } catch (err) { notify(err.message); }
  }

  async function deleteOrder(id) {
    try {
      await request(`/api/pharmacy/orders/${id}`, { method: "DELETE" });
      notify("Order deleted");
      loadOrders();
    } catch (err) { notify(err.message); }
  }

  function openEditOrder(o) {
    setEditOrder(o);
    setRxFile(null);
    const itemsList = Array.isArray(o.items) ? o.items.map((i) => i.name || i).join(", ") : "";
    setOrdForm({
      patient_name: o.patient_name || "",
      patient_phone: o.patient_phone || "",
      doctor_name: o.doctor_name || "",
      items_text: itemsList,
      total_inr: o.total_inr || 0,
      status: o.status || "Pending",
      notes: o.notes || "",
    });
    setOrderOpen(true);
  }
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
        {!forcedTab ? (
        <Tabs active={tab} onChange={setTab} items={[
          { id: "orders", label: `Orders & Rx (${orders.length})` },
          { id: "stock", label: `Medicine Stock (${batches.length})` },
          { id: "indents", label: `Ward Requests (${indents.length})` },
          { id: "narcotics", label: `Controlled Drugs (${narcotics.length})` },
          { id: "pos", label: `Supplier Orders (${pos.length})` },
          { id: "grn", label: "Receive Bill (GRN)" },
          { id: "returns", label: "Returns" },
          { id: "transfers", label: "Sub-Store Transfer" },
          { id: "gst", label: "GST & Expiry" },
        ]} />
        ) : <div className="muted" style={{ fontSize: 13 }}>Medical Store & Pharmacy</div>}
        <div className="row">
          {tab === "orders" && (
            <button className="btn btn-primary" onClick={() => { setEditOrder(null); setRxFile(null); setOrdForm({ patient_name: "", patient_phone: "", doctor_name: "", items_text: "", total_inr: 0, status: "Pending", notes: "" }); setOrderOpen(true); }}>+ New Order / Upload Rx</button>
          )}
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

      {tab === "orders" && (
        <div className="table-wrap mt-2">
          <div className="between" style={{ gap: 8, flexWrap: "wrap", marginBottom: 10 }}>
            <DateRangeBar period={dateRange.period} from={dateRange.from} to={dateRange.to} onChange={setDateRange} />
            <button type="button" className="btn" style={{ padding: "4px 10px", fontSize: 12 }} onClick={() => downloadFile(`/api/pharmacy/excel.xlsx${buildDateQuery(dateRange) ? "?" + buildDateQuery(dateRange) : ""}`, "pharmacy-report.xlsx")}>⬇ Excel (.xlsx)</button>
          </div>
          <table>
            <thead><tr><th>Order #</th><th>Patient</th><th>Doctor</th><th>Prescription</th><th>Amount</th><th>Status</th><th>Actions</th></tr></thead>
            <tbody>
              {orders.map((o) => (
                <tr key={o.id}>
                  <td><strong>{o.order_no}</strong><div className="muted" style={{ fontSize: 11 }}>{String(o.created_at).slice(0, 10)}</div></td>
                  <td><strong>{o.patient_name}</strong><div className="muted" style={{ fontSize: 11 }}>{o.patient_phone || "-"}</div></td>
                  <td>{o.doctor_name || "-"}</td>
                  <td>
                    {o.prescription_file_id > 0 ? (
                      <a className="btn" href={`/api/files/${o.prescription_file_id}/download`} target="_blank" rel="noreferrer">📄 {o.prescription_name || "View Rx"}</a>
                    ) : <span className="muted" style={{ fontSize: 12 }}>None</span>}
                  </td>
                  <td><strong>₹{Number(o.total_inr || 0).toLocaleString("en-IN")}</strong></td>
                  <td><StatusBadge status={o.status} /></td>
                  <td>
                    <div className="row">
                      {o.status !== "Dispensed" && o.status !== "Cancelled" && (
                        <button className="btn btn-primary" onClick={() => setOrderStatus(o.id, "Dispensed")}>Dispense</button>
                      )}
                      <button className="btn" onClick={() => openEditOrder(o)}>Edit</button>
                      <button className="btn btn-danger" onClick={() => deleteOrder(o.id)}>Delete</button>
                    </div>
                  </td>
                </tr>
              ))}
              {orders.length === 0 && (
                <tr><td colSpan={7} className="muted">No patient medicine orders yet. Click "+ New Order / Upload Rx" to create one.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      )}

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

      {["grn", "returns", "transfers", "gst"].includes(tab) && (
        <PharmacyProTabs mode={tab} onRefresh={onRefresh} notify={notify} />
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

      <Modal open={orderOpen} title={editOrder ? `Edit Order: ${editOrder.order_no}` : "New Medicine Order & Prescription Upload"} onClose={() => setOrderOpen(false)}>
        <form onSubmit={saveOrder} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Patient Name"><input className="input" required value={ordForm.patient_name} onChange={(e) => setOrdForm({ ...ordForm, patient_name: e.target.value })} /></Field>
            <Field label="Mobile Number"><input className="input" value={ordForm.patient_phone} onChange={(e) => setOrdForm({ ...ordForm, patient_phone: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Doctor Name"><input className="input" value={ordForm.doctor_name} onChange={(e) => setOrdForm({ ...ordForm, doctor_name: e.target.value })} placeholder="Dr. Deshmukh" /></Field>
            <Field label="Order Amount (₹)"><input className="input" type="number" step="0.01" min="0" value={ordForm.total_inr} onChange={(e) => setOrdForm({ ...ordForm, total_inr: e.target.value })} /></Field>
          </div>
          <Field label="Medicines (comma separated)"><input className="input" value={ordForm.items_text} onChange={(e) => setOrdForm({ ...ordForm, items_text: e.target.value })} placeholder="Tab Paracetamol 650, Tab Azithromycin 500" /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Order Status">
              <select className="input" value={ordForm.status} onChange={(e) => setOrdForm({ ...ordForm, status: e.target.value })}>
                <option>Draft</option><option>Pending</option><option>Dispensed</option><option>Cancelled</option>
              </select>
            </Field>
            <Field label="Upload Patient Prescription (PDF/JPG/PNG)">
              <input className="input" type="file" accept=".pdf,.jpg,.jpeg,.png" onChange={(e) => setRxFile(e.target.files?.[0] || null)} />
            </Field>
          </div>
          <Field label="Notes"><input className="input" value={ordForm.notes} onChange={(e) => setOrdForm({ ...ordForm, notes: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">{editOrder ? "Save Changes" : "Create Order"}</button>
        </form>
      </Modal>
    </div>
  );
}
