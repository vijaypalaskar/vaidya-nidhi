import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { StatusBadge } from "../../components/ui.jsx";
import { downloadFile } from "../../lib/download.js";

export function ModuleExtrasPages({ mode = "wastage", notify }) {
  const [wastage, setWastage] = useState([]);
  const [shortBook, setShortBook] = useState([]);
  const [wForm, setWForm] = useState({ item_name: "", quantity: 1, unit: "kg", est_loss_inr: 100, reason: "Leftover" });
  const [sForm, setSForm] = useState({ drug_name: "", generic_name: "", requested_qty: 20, priority: "Normal", notes: "" });

  async function load() {
    if (mode === "wastage") setWastage(await request("/api/ops/canteen/wastage").catch(() => []));
    else setShortBook(await request("/api/pharmacy/short-book").catch(() => []));
  }
  useEffect(() => { load(); }, [mode]);

  if (mode === "wastage") {
    const loss = wastage.reduce((s, r) => s + Number(r.est_loss_inr || 0), 0);
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="card">
          <div className="between">
            <div><h3>Daily Wastage & Spoilage Log</h3><div className="muted" style={{ fontSize: 12.5 }}>Track leftover food or spoiled groceries (Total logged loss: ₹{loss.toLocaleString("en-IN")})</div></div>
            <button type="button" className="btn" onClick={() => downloadFile("/api/ops/canteen/excel.xlsx", "canteen-report.xlsx")}>⬇ Export Excel (.xlsx)</button>
          </div>
          <form onSubmit={async (e) => { e.preventDefault(); await request("/api/ops/canteen/wastage", { method: "POST", body: JSON.stringify({ ...wForm, quantity: Number(wForm.quantity), est_loss_inr: Number(wForm.est_loss_inr) }) }); notify("Wastage logged"); setWForm({ ...wForm, item_name: "" }); load(); }} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <input className="input" required style={{ width: 200 }} placeholder="Item (e.g. Dal / Tomatoes)" value={wForm.item_name} onChange={(e) => setWForm({ ...wForm, item_name: e.target.value })} />
            <input className="input" type="number" step="0.5" style={{ width: 80 }} value={wForm.quantity} onChange={(e) => setWForm({ ...wForm, quantity: e.target.value })} />
            <select className="input" style={{ width: "auto" }} value={wForm.unit} onChange={(e) => setWForm({ ...wForm, unit: e.target.value })}><option>kg</option><option>ltr</option><option>plates</option></select>
            <input className="input" type="number" style={{ width: 110 }} placeholder="Est. Loss ₹" value={wForm.est_loss_inr} onChange={(e) => setWForm({ ...wForm, est_loss_inr: e.target.value })} />
            <select className="input" style={{ width: "auto" }} value={wForm.reason} onChange={(e) => setWForm({ ...wForm, reason: e.target.value })}><option>Leftover</option><option>Spoilage</option><option>Expired</option></select>
            <button className="btn btn-primary" type="submit">+ Log Wastage</button>
          </form>
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Date</th><th>Item</th><th>Qty</th><th>Est. Loss</th><th>Reason</th><th>By</th></tr></thead>
            <tbody>
              {wastage.map((w) => <tr key={w.id}><td>{w.waste_date}</td><td><strong>{w.item_name}</strong></td><td>{w.quantity} {w.unit}</td><td>₹{w.est_loss_inr}</td><td>{w.reason}</td><td>{w.recorded_by}</td></tr>)}
              {wastage.length === 0 && <tr><td colSpan={6} className="muted">No wastage entries logged yet.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="card">
        <h3>Pharmacy Short-Book (Reorder Wish-List)</h3>
        <form onSubmit={async (e) => { e.preventDefault(); await request("/api/pharmacy/short-book", { method: "POST", body: JSON.stringify({ ...sForm, requested_qty: Number(sForm.requested_qty) }) }); notify("Added to Short-Book"); setSForm({ drug_name: "", generic_name: "", requested_qty: 20, priority: "Normal", notes: "" }); load(); }} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
          <input className="input" required style={{ width: 220 }} placeholder="Medicine Name" value={sForm.drug_name} onChange={(e) => setSForm({ ...sForm, drug_name: e.target.value })} />
          <input className="input" style={{ width: 160 }} placeholder="Generic / Salt" value={sForm.generic_name} onChange={(e) => setSForm({ ...sForm, generic_name: e.target.value })} />
          <input className="input" type="number" style={{ width: 80 }} value={sForm.requested_qty} onChange={(e) => setSForm({ ...sForm, requested_qty: e.target.value })} />
          <select className="input" style={{ width: "auto" }} value={sForm.priority} onChange={(e) => setSForm({ ...sForm, priority: e.target.value })}><option>Low</option><option>Normal</option><option>Urgent</option></select>
          <button className="btn btn-primary" type="submit">+ Add to Short-Book</button>
        </form>
      </div>
      <div className="card table-wrap">
        <table className="table">
          <thead><tr><th>Medicine</th><th>Generic</th><th>Qty</th><th>Priority</th><th>Requested By</th><th>Status</th><th>Action</th></tr></thead>
          <tbody>
            {shortBook.map((s) => (
              <tr key={s.id}>
                <td><strong>{s.drug_name}</strong></td><td>{s.generic_name || "—"}</td><td>{s.requested_qty}</td>
                <td><StatusBadge status={s.priority} /></td><td>{s.requested_by}</td><td><StatusBadge status={s.status} /></td>
                <td>{s.status === "Pending" && <button className="btn btn-primary" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={async () => { await request(`/api/pharmacy/short-book/${s.id}`, { method: "PATCH", body: JSON.stringify({ status: "Ordered" }) }); load(); }}>Mark Ordered</button>}</td>
              </tr>
            ))}
            {shortBook.length === 0 && <tr><td colSpan={7} className="muted">Short-book is empty!</td></tr>}
          </tbody>
        </table>
      </div>
    </div>
  );
}
