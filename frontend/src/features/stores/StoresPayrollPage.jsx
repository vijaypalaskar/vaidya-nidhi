import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";

export function StoresPage({ notify, forcedTab = "" }) {
  const [tab, setTab] = useState(forcedTab || "Surgical");
  useEffect(() => { if (forcedTab) setTab(forcedTab); }, [forcedTab]);
  const [items, setItems] = useState([]);
  const [moves, setMoves] = useState([]);
  const [addOpen, setAddOpen] = useState(false);
  const [moveTarget, setMoveTarget] = useState(null);
  const [form, setForm] = useState({ store_type: "Surgical", item_name: "", quantity: 20, unit: "pcs", reorder_level: 10 });
  const [mForm, setMForm] = useState({ action: "Issued", department: "OT-1", qty: 1, notes: "" });

  async function load() {
    const [it, mv] = await Promise.all([request("/api/ops/stores").catch(() => []), request("/api/ops/stores/movements").catch(() => [])]);
    setItems(it); setMoves(mv);
  }
  useEffect(() => { load(); }, []);

  async function saveItem(e) {
    e.preventDefault();
    try {
      await request("/api/ops/stores", { method: "POST", body: JSON.stringify({ ...form, store_type: tab === "movements" ? form.store_type : tab, quantity: Number(form.quantity), reorder_level: Number(form.reorder_level) }) });
      notify("Item added to store");
      setAddOpen(false);
      setForm({ store_type: tab, item_name: "", quantity: 20, unit: "pcs", reorder_level: 10 });
      load();
    } catch (err) { notify(err.message); }
  }

  async function saveMove(e) {
    e.preventDefault();
    if (!moveTarget) return;
    try {
      await request("/api/ops/stores/move", { method: "POST", body: JSON.stringify({ item_id: moveTarget.id, ...mForm, qty: Number(mForm.qty) }) });
      notify(`${mForm.action}: ${mForm.qty} ${moveTarget.item_name}`);
      setMoveTarget(null);
      load();
    } catch (err) { notify(err.message); }
  }

  const shown = items.filter((i) => i.store_type === tab);

  return (
    <div className="card">
      <div className="between">
        {!forcedTab ? (
        <Tabs active={tab} onChange={setTab} items={[
          { id: "Surgical", label: "Surgical Store" },
          { id: "General", label: "General Store" },
          { id: "Linen", label: "Linen & Laundry" },
          { id: "Engineering", label: "Maintenance Spares" },
          { id: "movements", label: `Movement Log (${moves.length})` },
        ]} />
        ) : <div className="muted" style={{ fontSize: 13 }}>Central Stores & Linen</div>}
        {tab !== "movements" && <button className="btn btn-primary" onClick={() => setAddOpen(true)}>+ Add {tab} Item</button>}
      </div>

      {tab !== "movements" ? (
        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>Code</th><th>Item Name</th><th>Stock</th><th>Unit</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {shown.map((i) => (
                <tr key={i.id}>
                  <td>{i.item_code}</td><td><strong>{i.item_name}</strong></td><td>{i.quantity}</td><td>{i.unit}</td>
                  <td>{i.low_stock ? <span className="badge badge-warn">Low Stock</span> : <span className="badge badge-ok">OK</span>}</td>
                  <td><button className="btn" onClick={() => { setMoveTarget(i); setMForm({ action: tab === "Linen" ? "SentToWash" : "Issued", department: "Ward A", qty: 1, notes: "" }); }}>Issue / Wash / Receive</button></td>
                </tr>
              ))}
              {shown.length === 0 && <tr><td colSpan={6} className="muted">No items in {tab} yet.</td></tr>}
            </tbody>
          </table>
        </div>
      ) : (
        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>Item</th><th>Store</th><th>Action</th><th>Dept</th><th>Qty</th><th>By</th></tr></thead>
            <tbody>
              {moves.map((m) => <tr key={m.id}><td><strong>{m.item_name}</strong></td><td>{m.store_type}</td><td><StatusBadge status={m.action} /></td><td>{m.department}</td><td>{m.qty}</td><td>{m.actor}</td></tr>)}
              {moves.length === 0 && <tr><td colSpan={6} className="muted">No store movements yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      <Modal open={addOpen} title={`Add Item to ${tab} Store`} onClose={() => setAddOpen(false)}>
        <form onSubmit={saveItem} className="grid" style={{ gap: 10 }}>
          <Field label="Item Name"><input className="input" required value={form.item_name} onChange={(e) => setForm({ ...form, item_name: e.target.value })} placeholder={tab === "Linen" ? "Bed Sheet White" : "Surgical Gloves 7.5"} /></Field>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Qty"><input className="input" type="number" value={form.quantity} onChange={(e) => setForm({ ...form, quantity: e.target.value })} /></Field>
            <Field label="Unit"><input className="input" value={form.unit} onChange={(e) => setForm({ ...form, unit: e.target.value })} /></Field>
            <Field label="Reorder At"><input className="input" type="number" value={form.reorder_level} onChange={(e) => setForm({ ...form, reorder_level: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save Item</button>
        </form>
      </Modal>

      <Modal open={Boolean(moveTarget)} title={`Update Stock: ${moveTarget?.item_name || ""}`} onClose={() => setMoveTarget(null)}>
        <form onSubmit={saveMove} className="grid" style={{ gap: 10 }}>
          <Field label="Action">
            <select className="input" value={mForm.action} onChange={(e) => setMForm({ ...mForm, action: e.target.value })}>
              <option>Issued</option><option>Received</option><option>SentToWash</option><option>ReturnedClean</option><option>Condemned</option>
            </select>
          </Field>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Department / Ward"><input className="input" value={mForm.department} onChange={(e) => setMForm({ ...mForm, department: e.target.value })} /></Field>
            <Field label="Qty"><input className="input" type="number" min="1" value={mForm.qty} onChange={(e) => setMForm({ ...mForm, qty: e.target.value })} /></Field>
          </div>
          <Field label="Notes"><input className="input" value={mForm.notes} onChange={(e) => setMForm({ ...mForm, notes: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Confirm</button>
        </form>
      </Modal>
    </div>
  );
}
