import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";
import { DateRangeBar, buildDateQuery } from "../../components/DateRangeBar.jsx";
import { downloadFile } from "../../lib/download.js";

const CHANNEL_LABELS = {
  IPDDiet: "Patient Diet",
  VisitorPOS: "Visitor Counter",
  StaffCoupon: "Staff Meal",
  WhatsAppRoom: "Room Order",
};

export function CanteenPage({ canteen, onRefresh, notify, forcedTab = "" }) {
  const [tab, setTab] = useState(forcedTab || "orders");
  useEffect(() => { if (forcedTab) setTab(forcedTab); }, [forcedTab]);
  const [orderFilter, setOrderFilter] = useState("all");
  const [dateRange, setDateRange] = useState({ period: "all", from: "", to: "" });
  const [filteredOrders, setFilteredOrders] = useState(null);
  const [summary, setSummary] = useState({ today_inr: 0, today_orders: 0, monthly_inr: 0, monthly_orders: 0, yearly_inr: 0, yearly_orders: 0, low_stock_items: 0, staff_present: 0 });
  const [menu, setMenu] = useState([]);
  const [inventory, setInventory] = useState([]);
  const [purchases, setPurchases] = useState([]);
  const [staff, setStaff] = useState([]);
  const [dietSheet, setDietSheet] = useState([]);
  const [pnl, setPnl] = useState({ collection_inr: 0, expense_inr: 0, net_profit_inr: 0 });

  const [orderOpen, setOrderOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [invOpen, setInvOpen] = useState(false);
  const [poOpen, setPoOpen] = useState(false);
  const [staffOpen, setStaffOpen] = useState(false);

  const [oForm, setOForm] = useState({ order_channel: "IPDDiet", bed_code: "ICU-1", diet_type: "Diabetic", total_inr: 150, item_name: "" });
  const [mForm, setMForm] = useState({ name: "", category: "Lunch", diet_tag: "Normal", price_inr: 80 });
  const [iForm, setIForm] = useState({ item_name: "", category: "Vegetables", quantity: 10, unit: "kg", reorder_level: 5 });
  const [pForm, setPForm] = useState({ vendor_name: "", category: "Vegetables", item_summary: "", total_inr: 1200 });
  const [sForm, setSForm] = useState({ full_name: "", role_title: "Cook", shift_name: "Morning", phone: "" });

  async function loadSuite() {
    const safe = (url, fb) => request(url).catch(() => fb);
    const [sum, m, inv, po, st, ds, pn] = await Promise.all([
      safe("/api/ops/canteen/summary", summary),
      safe("/api/ops/canteen/menu", []),
      safe("/api/ops/canteen/inventory", []),
      safe("/api/ops/canteen/purchases", []),
      safe("/api/ops/canteen/staff", []),
      safe("/api/ops/canteen/diet-sheet", []),
      safe("/api/ops/canteen/pnl", { collection_inr: 0, expense_inr: 0, net_profit_inr: 0 }),
    ]);
    setSummary(sum);
    setMenu(m);
    setInventory(inv);
    setPurchases(po);
    setStaff(st);
    setDietSheet(ds);
    setPnl(pn);
  }

  useEffect(() => { loadSuite(); }, [canteen.length]);
  useEffect(() => {
    const qs = buildDateQuery(dateRange);
    if (!qs) { setFilteredOrders(null); return; }
    request(`/api/ops/canteen?${qs}`).then(setFilteredOrders).catch(() => setFilteredOrders([]));
  }, [dateRange.period, dateRange.from, dateRange.to]);

  const baseOrders = filteredOrders !== null ? filteredOrders : canteen;
  const visibleOrders = orderFilter === "all" ? baseOrders : baseOrders.filter((c) => c.order_channel === orderFilter);

  async function createOrder(e) {
    e.preventDefault();
    try {
      await request("/api/ops/canteen", {
        method: "POST",
        body: JSON.stringify({
          order_channel: oForm.order_channel,
          bed_code: oForm.order_channel === "IPDDiet" || oForm.order_channel === "WhatsAppRoom" ? oForm.bed_code : "",
          diet_type: oForm.diet_type,
          total_inr: Number(oForm.total_inr || 0),
          items: [{ name: oForm.item_name.trim() || `${oForm.diet_type} Meal Tray`, qty: 1 }],
        }),
      });
      notify("Order sent to kitchen");
      setOrderOpen(false);
      setOForm({ order_channel: "IPDDiet", bed_code: "ICU-1", diet_type: "Diabetic", total_inr: 150, item_name: "" });
      onRefresh();
      loadSuite();
    } catch (err) { notify(err.message); }
  }

  async function markDelivered(id) {
    try {
      await request(`/api/ops/canteen/${id}/deliver`, { method: "POST" });
      notify("Meal marked as delivered");
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function saveMenu(e) {
    e.preventDefault();
    try {
      await request("/api/ops/canteen/menu", { method: "POST", body: JSON.stringify({ ...mForm, price_inr: Number(mForm.price_inr) }) });
      notify(`Added "${mForm.name}" to menu`);
      setMenuOpen(false);
      setMForm({ name: "", category: "Lunch", diet_tag: "Normal", price_inr: 80 });
      loadSuite();
    } catch (err) { notify(err.message); }
  }

  async function toggleMenuAvail(item) {
    await request(`/api/ops/canteen/menu/${item.id}`, { method: "PATCH", body: JSON.stringify({ available: !item.available }) });
    loadSuite();
  }

  async function deleteMenuItem(id) {
    await request(`/api/ops/canteen/menu/${id}`, { method: "DELETE" });
    loadSuite();
  }

  async function saveInv(e) {
    e.preventDefault();
    try {
      await request("/api/ops/canteen/inventory", {
        method: "POST",
        body: JSON.stringify({ ...iForm, quantity: Number(iForm.quantity), reorder_level: Number(iForm.reorder_level) }),
      });
      notify(`Added ${iForm.item_name} to kitchen stock`);
      setInvOpen(false);
      setIForm({ item_name: "", category: "Vegetables", quantity: 10, unit: "kg", reorder_level: 5 });
      loadSuite();
    } catch (err) { notify(err.message); }
  }

  async function savePO(e) {
    e.preventDefault();
    try {
      await request("/api/ops/canteen/purchases", { method: "POST", body: JSON.stringify({ ...pForm, total_inr: Number(pForm.total_inr) }) });
      notify("Grocery / vegetable order created");
      setPoOpen(false);
      setPForm({ vendor_name: "", category: "Vegetables", item_summary: "", total_inr: 1200 });
      loadSuite();
    } catch (err) { notify(err.message); }
  }

  async function updatePO(id, status) {
    await request(`/api/ops/canteen/purchases/${id}`, { method: "PATCH", body: JSON.stringify({ status }) });
    notify(`Supplier order marked ${status}`);
    loadSuite();
  }

  async function saveStaff(e) {
    e.preventDefault();
    try {
      await request("/api/ops/canteen/staff", { method: "POST", body: JSON.stringify(sForm) });
      notify(`Added ${sForm.full_name} to canteen team`);
      setStaffOpen(false);
      setSForm({ full_name: "", role_title: "Cook", shift_name: "Morning", phone: "" });
      loadSuite();
    } catch (err) { notify(err.message); }
  }

  async function setStaffStatus(id, attendance_status) {
    await request(`/api/ops/canteen/staff/${id}`, { method: "PATCH", body: JSON.stringify({ attendance_status }) });
    loadSuite();
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-4">
        <KPI label="Today's Collection" value={`₹${Number(summary.today_inr || 0).toLocaleString("en-IN")}`} sub={`${summary.today_orders || 0} orders today`} />
        <KPI label="This Month" value={`₹${Number(summary.monthly_inr || 0).toLocaleString("en-IN")}`} sub={`${summary.monthly_orders || 0} orders this month`} />
        <KPI label="This Year" value={`₹${Number(summary.yearly_inr || 0).toLocaleString("en-IN")}`} sub={`${summary.yearly_orders || 0} orders this year`} />
        <KPI label="Staff Present / Low Stock" value={`${summary.staff_present || 0} / ${summary.low_stock_items || 0}`} sub="On duty today / need reorder" />
      </div>

      <div className="card">
        <div className="between">
          {!forcedTab ? (
          <Tabs active={tab} onChange={setTab} items={[
            { id: "orders", label: `Orders (${canteen.length})` },
            { id: "menu", label: `Menu & Rates (${menu.length})` },
            { id: "inventory", label: `Groceries & Veg Stock (${inventory.length})` },
            { id: "purchases", label: `Supplier Orders (${purchases.length})` },
            { id: "staff", label: `Canteen Staff (${staff.length})` },
            { id: "diet_sheet", label: `Ward Diet Sheet (${dietSheet.length})` },
            { id: "collections", label: "Collections & Profit" },
          ]} />
          ) : <div className="muted" style={{ fontSize: 13 }}>Canteen Operations</div>}
          <div className="row">
            {tab === "orders" && <button className="btn btn-primary" onClick={() => setOrderOpen(true)}>+ New Meal Order</button>}
            {tab === "menu" && <button className="btn btn-primary" onClick={() => setMenuOpen(true)}>+ Add Dish</button>}
            {tab === "inventory" && <button className="btn btn-primary" onClick={() => setInvOpen(true)}>+ Add Stock Item</button>}
            {tab === "purchases" && <button className="btn btn-primary" onClick={() => setPoOpen(true)}>+ Order Groceries / Veg</button>}
            {tab === "staff" && <button className="btn btn-primary" onClick={() => setStaffOpen(true)}>+ Add Staff</button>}
          </div>
        </div>

        {tab === "orders" && (
          <>
            <div className="between mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
              <DateRangeBar period={dateRange.period} from={dateRange.from} to={dateRange.to} onChange={setDateRange} />
              <button type="button" className="btn" style={{ padding: "4px 10px", fontSize: 12 }} onClick={() => downloadFile(`/api/ops/canteen/excel.xlsx${buildDateQuery(dateRange) ? "?" + buildDateQuery(dateRange) : ""}`, "canteen-report.xlsx")}>⬇ Excel (.xlsx)</button>
            </div>
            <div className="row mt-2" style={{ gap: 6, flexWrap: "wrap" }}>
              {[["all", "All"], ["IPDDiet", "Patient Diet"], ["VisitorPOS", "Visitor Counter"], ["StaffCoupon", "Staff Meals"], ["WhatsAppRoom", "Room Orders"]].map(([id, lbl]) => (
                <button key={id} className={`btn ${orderFilter === id ? "btn-primary" : ""}`} style={{ padding: "5px 10px", fontSize: 12 }} onClick={() => setOrderFilter(id)}>{lbl}</button>
              ))}
            </div>
            <div className="table-wrap mt-2">
              <table>
                <thead><tr><th>Order Type</th><th>Bed / Room</th><th>Diet Plan</th><th>Amount</th><th>Status</th><th>Action</th></tr></thead>
                <tbody>
                  {visibleOrders.map((c) => (
                    <tr key={c.id}>
                      <td><strong>{CHANNEL_LABELS[c.order_channel] || c.order_channel}</strong></td>
                      <td>{c.bed_code || "Counter"}</td>
                      <td><span className="badge badge-brand">{c.diet_type}</span></td>
                      <td><strong>₹{Number(c.total_inr || 0).toLocaleString("en-IN")}</strong></td>
                      <td><StatusBadge status={c.delivery_status} /></td>
                      <td>{c.delivery_status !== "Delivered" ? <button className="btn btn-primary" onClick={() => markDelivered(c.id)}>✓ Mark Delivered</button> : <span className="muted" style={{ fontSize: 12 }}>Done</span>}</td>
                    </tr>
                  ))}
                  {visibleOrders.length === 0 && <tr><td colSpan={6} className="muted">No orders yet.</td></tr>}
                </tbody>
              </table>
            </div>
          </>
        )}

        {tab === "menu" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Dish Name</th><th>Meal Time</th><th>Diet Tag</th><th>Rate</th><th>Availability</th><th>Actions</th></tr></thead>
              <tbody>
                {menu.map((m) => (
                  <tr key={m.id}>
                    <td><strong>{m.name}</strong></td>
                    <td>{m.category}</td>
                    <td><span className="badge badge-brand">{m.diet_tag}</span></td>
                    <td><strong>₹{m.price_inr}</strong></td>
                    <td><StatusBadge status={m.available ? "Active" : "Suspended"} /></td>
                    <td>
                      <div className="row">
                        <button className="btn" onClick={() => { setOForm({ ...oForm, item_name: m.name, diet_type: m.diet_tag, total_inr: m.price_inr }); setOrderOpen(true); }}>Order</button>
                        <button className="btn" onClick={() => toggleMenuAvail(m)}>{m.available ? "Mark Out" : "Available"}</button>
                        <button className="btn btn-danger" onClick={() => deleteMenuItem(m.id)}>Remove</button>
                      </div>
                    </td>
                  </tr>
                ))}
                {menu.length === 0 && <tr><td colSpan={6} className="muted">No menu items yet. Add dishes like Idli, Poha, Veg Thali, Diabetic Khichdi.</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "inventory" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Item</th><th>Category</th><th>In Stock</th><th>Reorder Level</th><th>Alert</th></tr></thead>
              <tbody>
                {inventory.map((it) => (
                  <tr key={it.id}>
                    <td><strong>{it.item_name}</strong></td>
                    <td>{it.category}</td>
                    <td>{it.quantity} {it.unit}</td>
                    <td>{it.reorder_level} {it.unit}</td>
                    <td>{it.low_stock ? <span className="badge badge-warn">Low Stock — Reorder</span> : <span className="badge badge-ok">OK</span>}</td>
                  </tr>
                ))}
                {inventory.length === 0 && <tr><td colSpan={5} className="muted">No kitchen stock added yet (rice, dal, vegetables, milk, LPG cylinders, meal trays).</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "purchases" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Supplier</th><th>Category</th><th>Items Ordered</th><th>Amount</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {purchases.map((p) => (
                  <tr key={p.id}>
                    <td><strong>{p.vendor_name}</strong></td>
                    <td>{p.category}</td>
                    <td>{p.item_summary}</td>
                    <td>₹{Number(p.total_inr || 0).toLocaleString("en-IN")}</td>
                    <td><StatusBadge status={p.status} /></td>
                    <td>
                      <div className="row">
                        {p.status === "Pending" && <button className="btn" onClick={() => updatePO(p.id, "Ordered")}>Mark Ordered</button>}
                        {p.status !== "Received" && p.status !== "Cancelled" && <button className="btn btn-primary" onClick={() => updatePO(p.id, "Received")}>Mark Received</button>}
                      </div>
                    </td>
                  </tr>
                ))}
                {purchases.length === 0 && <tr><td colSpan={6} className="muted">No grocery or vegetable supplier orders yet.</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "staff" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Name</th><th>Role</th><th>Shift</th><th>Phone</th><th>Today's Attendance</th><th>Action</th></tr></thead>
              <tbody>
                {staff.map((s) => (
                  <tr key={s.id}>
                    <td><strong>{s.full_name}</strong></td>
                    <td>{s.role_title}</td>
                    <td>{s.shift_name}</td>
                    <td>{s.phone || "-"}</td>
                    <td><StatusBadge status={s.attendance_status} /></td>
                    <td>
                      <div className="row">
                        {["Present", "Absent", "Off"].map((st) => (
                          <button key={st} className={`btn ${s.attendance_status === st ? "btn-primary" : ""}`} style={{ padding: "4px 8px", fontSize: 12 }} onClick={() => setStaffStatus(s.id, st)}>{st}</button>
                        ))}
                      </div>
                    </td>
                  </tr>
                ))}
                {staff.length === 0 && <tr><td colSpan={6} className="muted">No canteen staff added yet.</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "diet_sheet" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Bed</th><th>Patient</th><th>IPD #</th><th>Diet Plan</th><th>Diagnosis</th></tr></thead>
              <tbody>
                {dietSheet.map((d) => <tr key={d.ipd_number}><td><strong>{d.bed_code}</strong></td><td>{d.patient_name}</td><td>{d.ipd_number}</td><td><span className="badge badge-brand">{d.diet_order}</span></td><td>{d.diagnosis}</td></tr>)}
                {dietSheet.length === 0 && <tr><td colSpan={5} className="muted">No admitted patients right now.</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "collections" && (
          <div className="grid grid-3 mt-2" style={{ gap: 12 }}>
            <div className="card" style={{ background: "var(--surface-subtle)" }}>
              <h4>Today</h4>
              <div style={{ fontSize: 28, fontWeight: 700, marginTop: 6 }}>₹{Number(summary.today_inr || 0).toLocaleString("en-IN")}</div>
              <div className="muted">{summary.today_orders || 0} orders</div>
            </div>
            <div className="card" style={{ background: "var(--surface-subtle)" }}>
              <h4>Monthly Collection</h4>
              <div style={{ fontSize: 28, fontWeight: 700, marginTop: 6 }}>₹{Number(summary.monthly_inr || 0).toLocaleString("en-IN")}</div>
              <div className="muted">{summary.monthly_orders || 0} orders this month</div>
            </div>
            <div className="card" style={{ background: "var(--surface-subtle)" }}>
              <h4>Yearly Collection</h4>
              <div style={{ fontSize: 28, fontWeight: 700, marginTop: 6 }}>₹{Number(summary.yearly_inr || 0).toLocaleString("en-IN")}</div>
              <div className="muted">{summary.yearly_orders || 0} orders this year</div>
            </div>
            <div className="card" style={{ background: "var(--surface-subtle)" }}>
              <h4>Net Profit (Collection − Purchases)</h4>
              <div style={{ fontSize: 26, fontWeight: 700, marginTop: 6, color: pnl.net_profit_inr >= 0 ? "var(--brand)" : "#B91C1C" }}>₹{Number(pnl.net_profit_inr || 0).toLocaleString("en-IN")}</div>
              <div className="muted">Purchases: ₹{Number(pnl.expense_inr || 0).toLocaleString("en-IN")}</div>
            </div>
          </div>
        )}
      </div>

      <Modal open={orderOpen} title="New Meal Order" onClose={() => setOrderOpen(false)}>
        <form onSubmit={createOrder} className="grid" style={{ gap: 10 }}>
          <Field label="Order Type">
            <select className="input" value={oForm.order_channel} onChange={(e) => setOForm({ ...oForm, order_channel: e.target.value })}>
              <option value="IPDDiet">Patient Diet</option><option value="VisitorPOS">Visitor Counter</option><option value="StaffCoupon">Staff Meal</option><option value="WhatsAppRoom">Room Order</option>
            </select>
          </Field>
          {(oForm.order_channel === "IPDDiet" || oForm.order_channel === "WhatsAppRoom") && (
            <Field label="Bed / Room Number"><input className="input" value={oForm.bed_code} onChange={(e) => setOForm({ ...oForm, bed_code: e.target.value })} /></Field>
          )}
          <Field label="Dish / Meal Description"><input className="input" value={oForm.item_name} onChange={(e) => setOForm({ ...oForm, item_name: e.target.value })} placeholder="e.g. Veg Thali, Khichdi" /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Diet Plan"><select className="input" value={oForm.diet_type} onChange={(e) => setOForm({ ...oForm, diet_type: e.target.value })}><option>Normal</option><option>Diabetic</option><option>Renal</option><option>Soft</option><option>Liquid</option><option>NPO</option></select></Field>
            <Field label="Amount (₹)"><input className="input" type="number" min="0" value={oForm.total_inr} onChange={(e) => setOForm({ ...oForm, total_inr: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Send Order to Kitchen</button>
        </form>
      </Modal>

      <Modal open={menuOpen} title="Add Menu Dish" onClose={() => setMenuOpen(false)}>
        <form onSubmit={saveMenu} className="grid" style={{ gap: 10 }}>
          <Field label="Dish Name"><input className="input" required value={mForm.name} onChange={(e) => setMForm({ ...mForm, name: e.target.value })} placeholder="e.g. Moong Dal Khichdi" /></Field>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Meal"><select className="input" value={mForm.category} onChange={(e) => setMForm({ ...mForm, category: e.target.value })}><option>Breakfast</option><option>Lunch</option><option>Dinner</option><option>Diet</option><option>Beverage</option><option>Snack</option></select></Field>
            <Field label="Diet Tag"><select className="input" value={mForm.diet_tag} onChange={(e) => setMForm({ ...mForm, diet_tag: e.target.value })}><option>Normal</option><option>Diabetic</option><option>Renal</option><option>Soft</option><option>Liquid</option></select></Field>
            <Field label="Price (₹)"><input className="input" type="number" min="0" required value={mForm.price_inr} onChange={(e) => setMForm({ ...mForm, price_inr: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save to Menu</button>
        </form>
      </Modal>

      <Modal open={invOpen} title="Add Kitchen Stock (Groceries / Veg)" onClose={() => setInvOpen(false)}>
        <form onSubmit={saveInv} className="grid" style={{ gap: 10 }}>
          <Field label="Item Name"><input className="input" required value={iForm.item_name} onChange={(e) => setIForm({ ...iForm, item_name: e.target.value })} placeholder="e.g. Tomatoes, Basmati Rice, Milk" /></Field>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Category"><select className="input" value={iForm.category} onChange={(e) => setIForm({ ...iForm, category: e.target.value })}><option>Vegetables</option><option>Groceries</option><option>Dairy</option><option>Gas</option><option>Packaging</option><option>Other</option></select></Field>
            <Field label="Unit"><input className="input" value={iForm.unit} onChange={(e) => setIForm({ ...iForm, unit: e.target.value })} placeholder="kg / litre / cyl" /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Current Quantity"><input className="input" type="number" step="0.1" value={iForm.quantity} onChange={(e) => setIForm({ ...iForm, quantity: e.target.value })} /></Field>
            <Field label="Low Stock Alert At"><input className="input" type="number" step="0.1" value={iForm.reorder_level} onChange={(e) => setIForm({ ...iForm, reorder_level: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save Stock Item</button>
        </form>
      </Modal>

      <Modal open={poOpen} title="Order Groceries / Vegetables" onClose={() => setPoOpen(false)}>
        <form onSubmit={savePO} className="grid" style={{ gap: 10 }}>
          <Field label="Supplier / Vendor Name"><input className="input" required value={pForm.vendor_name} onChange={(e) => setPForm({ ...pForm, vendor_name: e.target.value })} placeholder="e.g. Krishi Fresh Mart" /></Field>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Category"><select className="input" value={pForm.category} onChange={(e) => setPForm({ ...pForm, category: e.target.value })}><option>Vegetables</option><option>Groceries</option><option>Dairy</option><option>Gas</option><option>Packaging</option></select></Field>
            <Field label="Estimated Bill (₹)"><input className="input" type="number" min="0" value={pForm.total_inr} onChange={(e) => setPForm({ ...pForm, total_inr: e.target.value })} /></Field>
          </div>
          <Field label="Items Needed"><textarea className="input" rows={3} required value={pForm.item_summary} onChange={(e) => setPForm({ ...pForm, item_summary: e.target.value })} placeholder="20kg potato, 10kg onion, 5L milk, 2 gas cylinders" /></Field>
          <button className="btn btn-primary" type="submit">Create Supplier Order</button>
        </form>
      </Modal>

      <Modal open={staffOpen} title="Add Canteen Staff Member" onClose={() => setStaffOpen(false)}>
        <form onSubmit={saveStaff} className="grid" style={{ gap: 10 }}>
          <Field label="Full Name"><input className="input" required value={sForm.full_name} onChange={(e) => setSForm({ ...sForm, full_name: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Role"><select className="input" value={sForm.role_title} onChange={(e) => setSForm({ ...sForm, role_title: e.target.value })}><option>Cook</option><option>Helper</option><option>Cashier</option><option>Server</option><option>Diet Runner</option></select></Field>
            <Field label="Shift"><select className="input" value={sForm.shift_name} onChange={(e) => setSForm({ ...sForm, shift_name: e.target.value })}><option>Morning</option><option>Evening</option><option>Night</option></select></Field>
          </div>
          <Field label="Phone"><input className="input" value={sForm.phone} onChange={(e) => setSForm({ ...sForm, phone: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Add Staff</button>
        </form>
      </Modal>
    </div>
  );
}
