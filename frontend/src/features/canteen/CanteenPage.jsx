import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge } from "../../components/ui.jsx";

export function CanteenPage({ canteen, onRefresh, notify }) {
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState({ order_channel: "IPDDiet", bed_code: "ICU-1", diet_type: "Diabetic", total_inr: 150 });

  async function createOrder(e) {
    e.preventDefault();
    try {
      await request("/api/ops/canteen", {
        method: "POST",
        body: JSON.stringify({ ...form, total_inr: Number(form.total_inr), items: [{ name: `${form.diet_type} Meal Tray`, qty: 1 }] }),
      });
      notify("Canteen / dietary order sent to kitchen");
      setOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function markDelivered(id) {
    try {
      await request(`/api/ops/canteen/${id}/deliver`, { method: "POST" });
      notify("Bedside meal tray QR delivery confirmed");
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="card">
      <div className="between">
        <div>
          <h3>Canteen, IPD Diet Sheet & Staff Coupons</h3>
          <div className="muted" style={{ fontSize: 12 }}>Supports Diabetic, Renal, Soft, NPO, Visitor POS & WhatsApp room orders</div>
        </div>
        <button className="btn btn-primary" onClick={() => setOpen(true)}>+ New Diet / POS Order</button>
      </div>
      <div className="table-wrap mt-2">
        <table>
          <thead><tr><th>Channel</th><th>Bed</th><th>Diet Type</th><th>Total</th><th>Status</th><th>Action</th></tr></thead>
          <tbody>
            {canteen.map((c) => (
              <tr key={c.id}>
                <td>{c.order_channel}</td><td>{c.bed_code || "Counter"}</td><td><span className="badge badge-brand">{c.diet_type}</span></td>
                <td>₹{c.total_inr}</td><td><StatusBadge status={c.delivery_status} /></td>
                <td>{c.delivery_status !== "Delivered" && <button className="btn" onClick={() => markDelivered(c.id)}>Confirm QR Delivery</button>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal open={open} title="New Canteen / IPD Diet Order" onClose={() => setOpen(false)}>
        <form onSubmit={createOrder} className="grid" style={{ gap: 10 }}>
          <Field label="Channel"><select className="input" value={form.order_channel} onChange={(e) => setForm({ ...form, order_channel: e.target.value })}><option>IPDDiet</option><option>VisitorPOS</option><option>StaffCoupon</option><option>WhatsAppRoom</option></select></Field>
          <Field label="Bed Code (if IPD)"><input className="input" value={form.bed_code} onChange={(e) => setForm({ ...form, bed_code: e.target.value })} /></Field>
          <Field label="Diet Type"><select className="input" value={form.diet_type} onChange={(e) => setForm({ ...form, diet_type: e.target.value })}><option>Normal</option><option>Diabetic</option><option>Renal</option><option>Soft</option><option>Liquid</option><option>NPO</option></select></Field>
          <Field label="Amount (₹)"><input className="input" type="number" value={form.total_inr} onChange={(e) => setForm({ ...form, total_inr: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Send to Kitchen</button>
        </form>
      </Modal>
    </div>
  );
}
