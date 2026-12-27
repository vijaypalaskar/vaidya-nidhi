import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";

const CHANNEL_LABELS = {
  IPDDiet: "Patient Diet",
  VisitorPOS: "Visitor Counter",
  StaffCoupon: "Staff Meal",
  WhatsAppRoom: "Room Order",
};

export function CanteenPage({ canteen, onRefresh, notify }) {
  const [tab, setTab] = useState("all");
  const [open, setOpen] = useState(false);
  const [form, setForm] = useState({ order_channel: "IPDDiet", bed_code: "ICU-1", diet_type: "Diabetic", total_inr: 150, item_name: "" });

  const preparing = canteen.filter((c) => c.delivery_status !== "Delivered" && c.delivery_status !== "Cancelled");
  const delivered = canteen.filter((c) => c.delivery_status === "Delivered");
  const sales = canteen.reduce((sum, c) => sum + Number(c.total_inr || 0), 0);

  const visible = tab === "all"
    ? canteen
    : canteen.filter((c) => c.order_channel === tab);

  async function createOrder(e) {
    e.preventDefault();
    try {
      const label = form.item_name.trim() || `${form.diet_type} Meal Tray`;
      await request("/api/ops/canteen", {
        method: "POST",
        body: JSON.stringify({
          order_channel: form.order_channel,
          bed_code: form.order_channel === "IPDDiet" || form.order_channel === "WhatsAppRoom" ? form.bed_code : "",
          diet_type: form.diet_type,
          total_inr: Number(form.total_inr || 0),
          items: [{ name: label, qty: 1 }],
        }),
      });
      notify("Order sent to kitchen");
      setOpen(false);
      setForm({ order_channel: "IPDDiet", bed_code: "ICU-1", diet_type: "Diabetic", total_inr: 150, item_name: "" });
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function markDelivered(id) {
    try {
      await request(`/api/ops/canteen/${id}/deliver`, { method: "POST" });
      notify("Meal marked as delivered");
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-3">
        <KPI label="Preparing Now" value={preparing.length} sub="Orders waiting for delivery" />
        <KPI label="Delivered" value={delivered.length} sub="Completed meal trays & bills" />
        <KPI label="Today's Total" value={`₹${sales.toLocaleString("en-IN")}`} sub="Counter & diet orders" />
      </div>

      <div className="card">
        <div className="between">
          <Tabs active={tab} onChange={setTab} items={[
            { id: "all", label: `All Orders (${canteen.length})` },
            { id: "IPDDiet", label: `Patient Diet (${canteen.filter((c) => c.order_channel === "IPDDiet").length})` },
            { id: "VisitorPOS", label: `Visitor Counter (${canteen.filter((c) => c.order_channel === "VisitorPOS").length})` },
            { id: "StaffCoupon", label: `Staff Meals (${canteen.filter((c) => c.order_channel === "StaffCoupon").length})` },
            { id: "WhatsAppRoom", label: `Room Orders (${canteen.filter((c) => c.order_channel === "WhatsAppRoom").length})` },
          ]} />
          <button className="btn btn-primary" onClick={() => setOpen(true)}>+ New Meal Order</button>
        </div>

        <div className="table-wrap mt-2">
          <table>
            <thead>
              <tr><th>Order Type</th><th>Bed / Room</th><th>Diet Plan</th><th>Amount</th><th>Status</th><th>Action</th></tr>
            </thead>
            <tbody>
              {visible.map((c) => (
                <tr key={c.id}>
                  <td><strong>{CHANNEL_LABELS[c.order_channel] || c.order_channel}</strong></td>
                  <td>{c.bed_code || "Counter"}</td>
                  <td><span className="badge badge-brand">{c.diet_type}</span></td>
                  <td><strong>₹{Number(c.total_inr || 0).toLocaleString("en-IN")}</strong></td>
                  <td><StatusBadge status={c.delivery_status} /></td>
                  <td>
                    {c.delivery_status !== "Delivered" ? (
                      <button className="btn btn-primary" onClick={() => markDelivered(c.id)}>✓ Mark Delivered</button>
                    ) : (
                      <span className="muted" style={{ fontSize: 12 }}>Done</span>
                    )}
                  </td>
                </tr>
              ))}
              {visible.length === 0 && (
                <tr><td colSpan={6} className="muted">No orders in this list yet. Click "+ New Meal Order" to add one.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      <Modal open={open} title="New Meal Order" onClose={() => setOpen(false)}>
        <form onSubmit={createOrder} className="grid" style={{ gap: 10 }}>
          <Field label="Order Type">
            <select className="input" value={form.order_channel} onChange={(e) => setForm({ ...form, order_channel: e.target.value })}>
              <option value="IPDDiet">Patient Diet (Room / Ward)</option>
              <option value="VisitorPOS">Visitor Counter Bill</option>
              <option value="StaffCoupon">Staff Meal Coupon</option>
              <option value="WhatsAppRoom">Room Order</option>
            </select>
          </Field>
          {(form.order_channel === "IPDDiet" || form.order_channel === "WhatsAppRoom") && (
            <Field label="Bed or Room Number">
              <input className="input" value={form.bed_code} onChange={(e) => setForm({ ...form, bed_code: e.target.value })} placeholder="e.g. ICU-1, Private-301" />
            </Field>
          )}
          <Field label="Diet Plan">
            <select className="input" value={form.diet_type} onChange={(e) => setForm({ ...form, diet_type: e.target.value })}>
              <option>Normal</option>
              <option>Diabetic</option>
              <option>Renal</option>
              <option>Soft</option>
              <option>Liquid</option>
              <option>NPO</option>
            </select>
          </Field>
          <Field label="Item / Meal Description (optional)">
            <input className="input" value={form.item_name} onChange={(e) => setForm({ ...form, item_name: e.target.value })} placeholder="e.g. Moong Dal Khichdi, Tea & Poha" />
          </Field>
          <Field label="Amount (₹)">
            <input className="input" type="number" min="0" value={form.total_inr} onChange={(e) => setForm({ ...form, total_inr: e.target.value })} />
          </Field>
          <button className="btn btn-primary" type="submit">Send Order to Kitchen</button>
        </form>
      </Modal>
    </div>
  );
}
