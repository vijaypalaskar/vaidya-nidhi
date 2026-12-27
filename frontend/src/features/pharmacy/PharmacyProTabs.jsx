import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

export function PharmacyProTabs({ mode, onRefresh, notify }) {
  const [grn, setGrn] = useState([]);
  const [returns, setReturns] = useState([]);
  const [transfers, setTransfers] = useState([]);
  const [gst, setGst] = useState({});
  const [expiry, setExpiry] = useState({ total_value_at_risk_inr: 0, batches: [] });
  const [subQ, setSubQ] = useState("");
  const [subs, setSubs] = useState([]);

  const [grnOpen, setGrnOpen] = useState(false);
  const [retOpen, setRetOpen] = useState(false);
  const [trfOpen, setTrfOpen] = useState(false);
  const [gForm, setGForm] = useState({ vendor_name: "", invoice_no: "", drug_name: "", generic_name: "", batch_number: "", expiry_date: "2027-12-31", qty: 50, free_qty: 5, ptr_inr: 80, mrp_inr: 120, gst_percent: 12 });
  const [rForm, setRForm] = useState({ patient_name: "", drug_name: "", batch_number: "", qty: 1, refund_inr: 100, restock: true, reason: "Unused strips" });
  const [tForm, setTForm] = useState({ from_store: "MainPharmacy", to_store: "IPDPharmacy", drug_name: "", batch_number: "", qty: 10 });

  async function load() {
    const safe = (u, fb) => request(u).catch(() => fb);
    if (mode === "grn") setGrn(await safe("/api/pharmacy/grn", []));
    if (mode === "returns") setReturns(await safe("/api/pharmacy/returns", []));
    if (mode === "transfers") setTransfers(await safe("/api/pharmacy/transfers", []));
    if (mode === "gst") {
      const [g, ex] = await Promise.all([safe("/api/pharmacy/gst-summary", {}), safe("/api/pharmacy/near-expiry?days=90", { total_value_at_risk_inr: 0, batches: [] })]);
      setGst(g); setExpiry(ex);
    }
  }
  useEffect(() => { load(); }, [mode]);

  async function saveGRN(e) {
    e.preventDefault();
    try {
      const r = await request("/api/pharmacy/grn", { method: "POST", body: JSON.stringify({ ...gForm, qty: Number(gForm.qty), free_qty: Number(gForm.free_qty), ptr_inr: Number(gForm.ptr_inr), mrp_inr: Number(gForm.mrp_inr), gst_percent: Number(gForm.gst_percent) }) });
      notify(`GRN ${r.grn_no} saved · +${r.added_stock} units added to stock`);
      setGrnOpen(false); load(); onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function saveReturn(e) {
    e.preventDefault();
    try {
      const r = await request("/api/pharmacy/returns", { method: "POST", body: JSON.stringify({ ...rForm, qty: Number(rForm.qty), refund_inr: Number(rForm.refund_inr) }) });
      notify(`Credit note ${r.return_no} created`);
      setRetOpen(false); load(); onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function saveTransfer(e) {
    e.preventDefault();
    try {
      const r = await request("/api/pharmacy/transfers", { method: "POST", body: JSON.stringify({ ...tForm, qty: Number(tForm.qty) }) });
      notify(`Transfer ${r.transfer_no} recorded`);
      setTrfOpen(false); load();
    } catch (err) { notify(err.message); }
  }

  async function searchSubs(e) {
    e.preventDefault();
    setSubs(await request(`/api/pharmacy/substitutes?q=${encodeURIComponent(subQ)}`).catch(() => []));
  }

  return (
    <div className="mt-2">
      {mode === "grn" && (
        <>
          <div className="between mb-2"><span className="muted" style={{ fontSize: 12 }}>Record supplier invoices with batch, expiry, free qty & GST%.</span><button className="btn btn-primary" onClick={() => setGrnOpen(true)}>+ Receive Supplier Bill (GRN)</button></div>
          <table className="mt-2">
            <thead><tr><th>GRN #</th><th>Supplier</th><th>Drug</th><th>Batch / Exp</th><th>Qty + Free</th><th>PTR / MRP</th><th>GST</th><th>Total</th></tr></thead>
            <tbody>{grn.map((g) => <tr key={g.id}><td><strong>{g.grn_no}</strong></td><td>{g.vendor_name}</td><td>{g.drug_name}</td><td>{g.batch_number} · {g.expiry_date}</td><td>{g.qty} + {g.free_qty}</td><td>₹{g.ptr_inr} / ₹{g.mrp_inr}</td><td>{g.gst_percent}%</td><td><strong>₹{g.total_inr}</strong></td></tr>)}{grn.length === 0 && <tr><td colSpan={8} className="muted">No supplier bills received yet.</td></tr>}</tbody>
          </table>
        </>
      )}

      {mode === "returns" && (
        <>
          <div className="between"><span className="muted" style={{ fontSize: 12 }}>Process patient returns & restore stock automatically.</span><button className="btn btn-primary" onClick={() => setRetOpen(true)}>+ Sales Return</button></div>
          <table className="mt-2">
            <thead><tr><th>Credit Note</th><th>Patient</th><th>Medicine</th><th>Batch</th><th>Qty</th><th>Refund</th><th>Restocked</th></tr></thead>
            <tbody>{returns.map((r) => <tr key={r.id}><td><strong>{r.return_no}</strong></td><td>{r.patient_name}</td><td>{r.drug_name}</td><td>{r.batch_number || "-"}</td><td>{r.qty}</td><td>₹{r.refund_inr}</td><td>{r.restocked ? "Yes" : "No"}</td></tr>)}{returns.length === 0 && <tr><td colSpan={7} className="muted">No sales returns recorded yet.</td></tr>}</tbody>
          </table>
        </>
      )}

      {mode === "transfers" && (
        <>
          <div className="between"><span className="muted" style={{ fontSize: 12 }}>Move stock between Main, OPD & IPD pharmacy counters.</span><button className="btn btn-primary" onClick={() => setTrfOpen(true)}>+ Transfer Stock</button></div>
          <table className="mt-2">
            <thead><tr><th>Transfer #</th><th>From</th><th>To</th><th>Medicine</th><th>Batch</th><th>Qty</th><th>Status</th></tr></thead>
            <tbody>{transfers.map((t) => <tr key={t.id}><td><strong>{t.transfer_no}</strong></td><td>{t.from_store}</td><td>{t.to_store}</td><td>{t.drug_name}</td><td>{t.batch_number}</td><td>{t.qty}</td><td><StatusBadge status={t.status} /></td></tr>)}{transfers.length === 0 && <tr><td colSpan={7} className="muted">No transfers recorded yet.</td></tr>}</tbody>
          </table>
        </>
      )}

      {mode === "gst" && (
        <div className="grid" style={{ gap: 14 }}>
          <div className="grid grid-4">
            <KPI label="Sales (GSTR-1)" value={`₹${Number(gst.sales_inr || 0).toLocaleString("en-IN")}`} sub={`Output GST ₹${gst.est_output_gst || 0}`} />
            <KPI label="Returns" value={`₹${Number(gst.returns_inr || 0).toLocaleString("en-IN")}`} sub="Credit notes" />
            <KPI label="Purchases (GSTR-2)" value={`₹${Number(gst.purchases_inr || 0).toLocaleString("en-IN")}`} sub={`Input Credit ₹${gst.input_gst_credit || 0}`} />
            <KPI label="90-Day Expiry Risk" value={`₹${Number(expiry.total_value_at_risk_inr || 0).toLocaleString("en-IN")}`} sub={`${(expiry.batches || []).length} batch(es)`} />
          </div>
          <form onSubmit={searchSubs} className="row">
            <input className="input" style={{ maxWidth: 320 }} placeholder="Search generic / salt substitute (e.g. Aspirin)..." value={subQ} onChange={(e) => setSubQ(e.target.value)} />
            <button className="btn btn-primary" type="submit">Find Substitutes</button>
          </form>
          {subs.length > 0 && (
            <table><thead><tr><th>Brand</th><th>Generic / Salt</th><th>Batch</th><th>Qty</th><th>MRP</th><th>Expiry</th></tr></thead><tbody>{subs.map((s, i) => <tr key={i}><td><strong>{s.drug_name}</strong></td><td>{s.generic_name}</td><td>{s.batch_number}</td><td>{s.quantity}</td><td>₹{s.mrp_inr}</td><td>{s.expiry_date}</td></tr>)}</tbody></table>
          )}
        </div>
      )}

      <Modal open={grnOpen} title="Receive Supplier Bill (GRN)" onClose={() => setGrnOpen(false)}>
        <form onSubmit={saveGRN} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Vendor Name"><input className="input" required value={gForm.vendor_name} onChange={(e) => setGForm({ ...gForm, vendor_name: e.target.value })} /></Field>
            <Field label="Invoice #"><input className="input" value={gForm.invoice_no} onChange={(e) => setGForm({ ...gForm, invoice_no: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Medicine Name"><input className="input" required value={gForm.drug_name} onChange={(e) => setGForm({ ...gForm, drug_name: e.target.value })} /></Field>
            <Field label="Generic / Salt"><input className="input" value={gForm.generic_name} onChange={(e) => setGForm({ ...gForm, generic_name: e.target.value })} /></Field>
          </div>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Batch"><input className="input" required value={gForm.batch_number} onChange={(e) => setGForm({ ...gForm, batch_number: e.target.value })} /></Field>
            <Field label="Expiry"><input className="input" type="date" value={gForm.expiry_date} onChange={(e) => setGForm({ ...gForm, expiry_date: e.target.value })} /></Field>
            <Field label="GST %"><input className="input" type="number" value={gForm.gst_percent} onChange={(e) => setGForm({ ...gForm, gst_percent: e.target.value })} /></Field>
          </div>
          <div className="grid grid-4" style={{ gap: 8 }}>
            <Field label="Qty"><input className="input" type="number" value={gForm.qty} onChange={(e) => setGForm({ ...gForm, qty: e.target.value })} /></Field>
            <Field label="Free Qty"><input className="input" type="number" value={gForm.free_qty} onChange={(e) => setGForm({ ...gForm, free_qty: e.target.value })} /></Field>
            <Field label="PTR ₹"><input className="input" type="number" value={gForm.ptr_inr} onChange={(e) => setGForm({ ...gForm, ptr_inr: e.target.value })} /></Field>
            <Field label="MRP ₹"><input className="input" type="number" value={gForm.mrp_inr} onChange={(e) => setGForm({ ...gForm, mrp_inr: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save GRN & Update Stock</button>
        </form>
      </Modal>

      <Modal open={retOpen} title="Sales Return / Credit Note" onClose={() => setRetOpen(false)}>
        <form onSubmit={saveReturn} className="grid" style={{ gap: 10 }}>
          <Field label="Patient Name"><input className="input" required value={rForm.patient_name} onChange={(e) => setRForm({ ...rForm, patient_name: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Medicine"><input className="input" required value={rForm.drug_name} onChange={(e) => setRForm({ ...rForm, drug_name: e.target.value })} /></Field>
            <Field label="Batch #"><input className="input" value={rForm.batch_number} onChange={(e) => setRForm({ ...rForm, batch_number: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Qty"><input className="input" type="number" min="1" value={rForm.qty} onChange={(e) => setRForm({ ...rForm, qty: e.target.value })} /></Field>
            <Field label="Refund ₹"><input className="input" type="number" value={rForm.refund_inr} onChange={(e) => setRForm({ ...rForm, refund_inr: e.target.value })} /></Field>
          </div>
          <label className="row"><input type="checkbox" checked={rForm.restock} onChange={(e) => setRForm({ ...rForm, restock: e.target.checked })} /> Restore returned qty back to stock</label>
          <button className="btn btn-primary" type="submit">Issue Credit Note</button>
        </form>
      </Modal>

      <Modal open={trfOpen} title="Sub-Store Stock Transfer" onClose={() => setTrfOpen(false)}>
        <form onSubmit={saveTransfer} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="From Store"><select className="input" value={tForm.from_store} onChange={(e) => setTForm({ ...tForm, from_store: e.target.value })}><option>MainPharmacy</option><option>OPDPharmacy</option><option>IPDPharmacy</option></select></Field>
            <Field label="To Store"><select className="input" value={tForm.to_store} onChange={(e) => setTForm({ ...tForm, to_store: e.target.value })}><option>IPDPharmacy</option><option>OPDPharmacy</option><option>OTStore</option></select></Field>
          </div>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Medicine"><input className="input" required value={tForm.drug_name} onChange={(e) => setTForm({ ...tForm, drug_name: e.target.value })} /></Field>
            <Field label="Batch"><input className="input" value={tForm.batch_number} onChange={(e) => setTForm({ ...tForm, batch_number: e.target.value })} /></Field>
            <Field label="Qty"><input className="input" type="number" min="1" value={tForm.qty} onChange={(e) => setTForm({ ...tForm, qty: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Record Transfer</button>
        </form>
      </Modal>
    </div>
  );
}
