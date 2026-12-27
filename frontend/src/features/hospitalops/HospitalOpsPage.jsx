import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";

export function HospitalOpsPage({ session, notify, forcedTab = "" }) {
  const [tab, setTab] = useState(forcedTab || "assets");
  useEffect(() => { if (forcedTab) setTab(forcedTab); }, [forcedTab]);
  const [assets, setAssets] = useState([]);
  const [tickets, setTickets] = useState([]);
  const [notices, setNotices] = useState([]);
  const [policies, setPolicies] = useState([]);
  const [vouchers, setVouchers] = useState([]);
  const [reminders, setReminders] = useState([]);

  const [assetOpen, setAssetOpen] = useState(false);
  const [ticketOpen, setTicketOpen] = useState(false);
  const [noticeOpen, setNoticeOpen] = useState(false);
  const [voucherOpen, setVoucherOpen] = useState(false);
  const [reminderOpen, setReminderOpen] = useState(false);

  const [aForm, setAForm] = useState({ asset_code: "", name: "", department: "ICU", manufacturer: "", serial_no: "", amc_vendor: "", amc_expiry: "", next_calibration: "", status: "Operational" });
  const [tForm, setTForm] = useState({ category: "Maintenance", priority: "Medium", location: "", subject: "", description: "" });
  const [nForm, setNForm] = useState({ title: "", body: "", audience: "AllStaff", priority: "Normal" });
  const [vForm, setVForm] = useState({ vendor_name: "", category: "Supplies", amount_inr: "", description: "" });
  const [rForm, setRForm] = useState({ kind: "FollowUp", recipient_name: "", recipient_phone: "", message: "", due_at: "" });

  const canAdmin = ["SuperAdmin", "HospitalAdmin", "MedicalSuperintendent"].includes(session.role);
  const canAssets = canAdmin || session.role === "BiomedicalEngineer";
  const canHelpdesk = canAdmin || ["BiomedicalEngineer", "Doctor", "AssistantDoctor", "Anesthetist", "Nurse", "NursingHead", "Reception", "Security", "Housekeeping", "CanteenStaff", "Phlebotomist", "AmbulanceDriver"].includes(session.role);
  const canVouchers = canAdmin || ["Billing", "Cashier", "TPADesk", "Accountant", "Pharmacist", "StoreManager"].includes(session.role);
  const canPolicies = canAdmin;
  const canNotices = true;

  async function loadAll() {
    const safe = (cond, path) => (cond ? request(path).catch(() => []) : Promise.resolve([]));
    const [a, t, n, p, v, r] = await Promise.all([
      safe(canAssets, "/api/ops/assets"),
      safe(canHelpdesk, "/api/ops/helpdesk"),
      safe(canNotices, "/api/ops/notices"),
      safe(canPolicies, "/api/ops/alert-policies"),
      safe(canVouchers, "/api/ops/vouchers"),
      safe(canAdmin, "/api/reminders"),
    ]);
    setAssets(a);
    setTickets(t);
    setNotices(n);
    setPolicies(p);
    setVouchers(v);
    setReminders(r);
  }

  useEffect(() => {
    if (!canAssets && canHelpdesk) setTab("helpdesk");
    else if (!canAssets && canVouchers) setTab("vouchers");
    else if (!canAssets) setTab("notices");
    loadAll();
  }, []);

  async function saveAsset(e) {
    e.preventDefault();
    try {
      await request("/api/ops/assets", { method: "POST", body: JSON.stringify(aForm) });
      notify(`Asset ${aForm.asset_code} registered`);
      setAssetOpen(false);
      setAForm({ asset_code: "", name: "", department: "ICU", manufacturer: "", serial_no: "", amc_vendor: "", amc_expiry: "", next_calibration: "", status: "Operational" });
      loadAll();
    } catch (err) { notify(err.message); }
  }

  async function saveTicket(e) {
    e.preventDefault();
    try {
      const res = await request("/api/ops/helpdesk", { method: "POST", body: JSON.stringify(tForm) });
      notify(`Ticket ${res.ticket_no} logged`);
      setTicketOpen(false);
      setTForm({ category: "Maintenance", priority: "Medium", location: "", subject: "", description: "" });
      loadAll();
    } catch (err) { notify(err.message); }
  }

  async function updateTicketStatus(id, status) {
    try {
      await request(`/api/ops/helpdesk/${id}`, { method: "PATCH", body: JSON.stringify({ status }) });
      notify(`Ticket updated → ${status}`);
      loadAll();
    } catch (err) { notify(err.message); }
  }

  async function saveNotice(e) {
    e.preventDefault();
    try {
      await request("/api/ops/notices", { method: "POST", body: JSON.stringify(nForm) });
      notify("Circular published");
      setNoticeOpen(false);
      setNForm({ title: "", body: "", audience: "AllStaff", priority: "Normal" });
      loadAll();
    } catch (err) { notify(err.message); }
  }

  async function saveVoucher(e) {
    e.preventDefault();
    try {
      const res = await request("/api/ops/vouchers", {
        method: "POST",
        body: JSON.stringify({ ...vForm, amount_inr: Number(vForm.amount_inr) }),
      });
      notify(`Voucher ${res.voucher_no} submitted for approval`);
      setVoucherOpen(false);
      setVForm({ vendor_name: "", category: "Supplies", amount_inr: "", description: "" });
      loadAll();
    } catch (err) { notify(err.message); }
  }

  async function decideVoucher(id, decision) {
    try {
      await request(`/api/ops/vouchers/${id}/decide`, { method: "POST", body: JSON.stringify({ decision }) });
      notify(`Voucher marked ${decision}`);
      loadAll();
    } catch (err) { notify(err.message); }
  }

  async function savePolicy(eventKey, next) {
    try {
      await request(`/api/ops/alert-policies/${eventKey}`, { method: "PUT", body: JSON.stringify(next) });
      notify(`Policy ${eventKey} saved`);
      loadAll();
    } catch (err) { notify(err.message); }
  }

  async function saveReminder(e) {
    e.preventDefault();
    try {
      await request("/api/reminders", { method: "POST", body: JSON.stringify(rForm) });
      notify("Reminder scheduled");
      setReminderOpen(false);
      setRForm({ kind: "FollowUp", recipient_name: "", recipient_phone: "", message: "", due_at: "" });
      loadAll();
    } catch (err) { notify(err.message); }
  }

  const tabs = [
    canAssets && { id: "assets", label: `Equipment & AMC (${assets.length})` },
    canHelpdesk && { id: "helpdesk", label: `Complaints & Helpdesk (${tickets.length})` },
    canNotices && { id: "notices", label: `Staff Notices (${notices.length})` },
    canVouchers && { id: "vouchers", label: `Petty Cash (${vouchers.length})` },
    canPolicies && { id: "policies", label: `Notification Rules (${policies.length})` },
    canAdmin && { id: "reminders", label: `Patient Reminders (${reminders.length})` },
  ].filter(Boolean);

  return (
    <div className="card">
      <div className="between">
        {!forcedTab ? <Tabs active={tab} onChange={setTab} items={tabs} /> : <div className="muted" style={{ fontSize: 13 }}>Operations & Support</div>}
        <div className="row">
          {tab === "assets" && canAssets && <button className="btn btn-primary" onClick={() => setAssetOpen(true)}>+ Register Asset</button>}
          {tab === "helpdesk" && canHelpdesk && <button className="btn btn-primary" onClick={() => setTicketOpen(true)}>+ Raise Ticket</button>}
          {tab === "notices" && (canAdmin || session.role === "HR") && <button className="btn btn-primary" onClick={() => setNoticeOpen(true)}>+ Publish Notice</button>}
          {tab === "vouchers" && canVouchers && <button className="btn btn-primary" onClick={() => setVoucherOpen(true)}>+ New Voucher</button>}
          {tab === "reminders" && canAdmin && <button className="btn btn-primary" onClick={() => setReminderOpen(true)}>+ Schedule Reminder</button>}
        </div>
      </div>

      {tab === "assets" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Code</th><th>Equipment</th><th>Dept</th><th>Serial</th><th>AMC Vendor</th><th>AMC Expiry</th><th>Next Calib.</th><th>Status</th></tr></thead>
            <tbody>
              {assets.map((a) => (
                <tr key={a.id}>
                  <td><strong>{a.asset_code}</strong></td>
                  <td>{a.name}<div className="muted" style={{ fontSize: 11 }}>{a.manufacturer}</div></td>
                  <td>{a.department}</td>
                  <td>{a.serial_no || "-"}</td>
                  <td>{a.amc_vendor || "-"}</td>
                  <td>{a.amc_expiry || "-"}</td>
                  <td>{a.next_calibration || "-"}</td>
                  <td><StatusBadge status={a.status} /></td>
                </tr>
              ))}
              {assets.length === 0 && <tr><td colSpan={8} className="muted">No biomedical assets registered yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "helpdesk" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Ticket #</th><th>Category</th><th>Priority</th><th>Subject</th><th>Location</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {tickets.map((t) => (
                <tr key={t.id}>
                  <td><strong>{t.ticket_no}</strong></td>
                  <td>{t.category}</td>
                  <td><StatusBadge status={t.priority} /></td>
                  <td><strong>{t.subject}</strong><div className="muted" style={{ fontSize: 11 }}>{t.description}</div></td>
                  <td>{t.location || "-"}</td>
                  <td><StatusBadge status={t.status} /></td>
                  <td>
                    {t.status !== "Closed" && (
                      <div className="row">
                        {t.status === "Open" && <button className="btn" onClick={() => updateTicketStatus(t.id, "InProgress")}>Start</button>}
                        {t.status !== "Resolved" && <button className="btn btn-primary" onClick={() => updateTicketStatus(t.id, "Resolved")}>Resolve</button>}
                      </div>
                    )}
                  </td>
                </tr>
              ))}
              {tickets.length === 0 && <tr><td colSpan={7} className="muted">No helpdesk or grievance tickets yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "notices" && (
        <div className="grid" style={{ gap: 10 }}>
          {notices.map((n) => (
            <div key={n.id} className="card" style={{ padding: 14, background: "var(--surface-subtle)" }}>
              <div className="between">
                <strong>{n.title}</strong>
                <div className="row">
                  <span className="badge badge-brand">{n.audience}</span>
                  <StatusBadge status={n.priority} />
                </div>
              </div>
              <p className="mt-1" style={{ fontSize: 13 }}>{n.body}</p>
              <div className="muted mt-1" style={{ fontSize: 11 }}>Published by {n.published_by} · {String(n.created_at).slice(0, 16).replace("T", " ")}</div>
            </div>
          ))}
          {notices.length === 0 && <div className="muted">No hospital circulars published yet.</div>}
        </div>
      )}

      {tab === "vouchers" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Voucher #</th><th>Vendor</th><th>Category</th><th>Amount</th><th>Requested By</th><th>Approved By</th><th>Status</th><th>Decision</th></tr></thead>
            <tbody>
              {vouchers.map((v) => (
                <tr key={v.id}>
                  <td><strong>{v.voucher_no}</strong></td>
                  <td>{v.vendor_name}<div className="muted" style={{ fontSize: 11 }}>{v.description}</div></td>
                  <td>{v.category}</td>
                  <td><strong>₹{Number(v.amount_inr || 0).toLocaleString("en-IN")}</strong></td>
                  <td>{v.requested_by}</td>
                  <td>{v.approved_by || "-"}</td>
                  <td><StatusBadge status={v.status} /></td>
                  <td>
                    <div className="row">
                      {v.status === "Pending" && canAdmin && (
                        <>
                          <button className="btn btn-primary" onClick={() => decideVoucher(v.id, "Approved")}>Approve</button>
                          <button className="btn btn-danger" onClick={() => decideVoucher(v.id, "Rejected")}>Reject</button>
                        </>
                      )}
                      {v.status === "Approved" && (
                        <button className="btn" onClick={() => decideVoucher(v.id, "Paid")}>Mark Paid</button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
              {vouchers.length === 0 && <tr><td colSpan={8} className="muted">No petty cash expense vouchers yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "policies" && (
        <div className="grid" style={{ gap: 10 }}>
          {["opd_token_alert", "discharge_ready", "critical_lab", "amc_expiry_warning"].map((ek) => {
            const cur = policies.find((p) => p.event_key === ek) || {
              event_key: ek,
              channels: { fcm: true, whatsapp: false, sms: false },
              quiet_hours_bypass: false,
              monthly_cap: 5000,
            };
            const ch = typeof cur.channels === "string" ? JSON.parse(cur.channels || "{}") : (cur.channels || {});
            return (
              <div key={ek} className="card between" style={{ padding: 14, background: "var(--surface-subtle)" }}>
                <div>
                  <strong>{ek}</strong>
                  <div className="muted" style={{ fontSize: 11.5 }}>Monthly Cap: {cur.monthly_cap} · Quiet-hours bypass: {cur.quiet_hours_bypass ? "Yes" : "No"}</div>
                </div>
                <div className="row">
                  {["fcm", "whatsapp", "sms"].map((c) => (
                    <label key={c} className="row" style={{ gap: 4, fontSize: 12 }}>
                      <input
                        type="checkbox"
                        checked={Boolean(ch[c])}
                        onChange={(e) => savePolicy(ek, {
                          channels: { ...ch, [c]: e.target.checked },
                          quiet_hours_bypass: cur.quiet_hours_bypass,
                          monthly_cap: cur.monthly_cap || 5000,
                        })}
                      />
                      {c.toUpperCase()}
                    </label>
                  ))}
                  <button
                    className="btn"
                    onClick={() => savePolicy(ek, { channels: ch, quiet_hours_bypass: !cur.quiet_hours_bypass, monthly_cap: cur.monthly_cap || 5000 })}
                  >
                    {cur.quiet_hours_bypass ? "Bypass On" : "Bypass Off"}
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {tab === "reminders" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Kind</th><th>Recipient</th><th>Phone</th><th>Message</th><th>Due At</th><th>Status</th></tr></thead>
            <tbody>
              {reminders.map((r) => (
                <tr key={r.id}>
                  <td><span className="badge badge-brand">{r.kind}</span></td>
                  <td>{r.recipient_name}</td>
                  <td>{r.recipient_phone}</td>
                  <td>{r.message}</td>
                  <td>{String(r.due_at).slice(0, 16).replace("T", " ")}</td>
                  <td><StatusBadge status={r.status} /></td>
                </tr>
              ))}
              {reminders.length === 0 && <tr><td colSpan={6} className="muted">No scheduled reminders queued.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      <Modal open={assetOpen} title="Register Biomedical Asset & AMC" onClose={() => setAssetOpen(false)}>
        <form onSubmit={saveAsset} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Asset Code"><input className="input" required value={aForm.asset_code} onChange={(e) => setAForm({ ...aForm, asset_code: e.target.value })} placeholder="BM-VENT-01" /></Field>
            <Field label="Department"><input className="input" required value={aForm.department} onChange={(e) => setAForm({ ...aForm, department: e.target.value })} /></Field>
          </div>
          <Field label="Equipment Name"><input className="input" required value={aForm.name} onChange={(e) => setAForm({ ...aForm, name: e.target.value })} placeholder="Drager Evita V300 Ventilator" /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Manufacturer"><input className="input" value={aForm.manufacturer} onChange={(e) => setAForm({ ...aForm, manufacturer: e.target.value })} /></Field>
            <Field label="Serial No"><input className="input" value={aForm.serial_no} onChange={(e) => setAForm({ ...aForm, serial_no: e.target.value })} /></Field>
          </div>
          <div className="grid grid-3" style={{ gap: 10 }}>
            <Field label="AMC Vendor"><input className="input" value={aForm.amc_vendor} onChange={(e) => setAForm({ ...aForm, amc_vendor: e.target.value })} /></Field>
            <Field label="AMC Expiry"><input className="input" type="date" value={aForm.amc_expiry} onChange={(e) => setAForm({ ...aForm, amc_expiry: e.target.value })} /></Field>
            <Field label="Next Calibration"><input className="input" type="date" value={aForm.next_calibration} onChange={(e) => setAForm({ ...aForm, next_calibration: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save Asset</button>
        </form>
      </Modal>

      <Modal open={ticketOpen} title="Raise Helpdesk / Grievance Ticket" onClose={() => setTicketOpen(false)}>
        <form onSubmit={saveTicket} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Category"><select className="input" value={tForm.category} onChange={(e) => setTForm({ ...tForm, category: e.target.value })}><option>PatientFeedback</option><option>Maintenance</option><option>IT</option><option>Biomedical</option><option>BillingQuery</option><option>Safety</option></select></Field>
            <Field label="Priority"><select className="input" value={tForm.priority} onChange={(e) => setTForm({ ...tForm, priority: e.target.value })}><option>Low</option><option>Medium</option><option>High</option><option>Critical</option></select></Field>
          </div>
          <Field label="Location"><input className="input" value={tForm.location} onChange={(e) => setTForm({ ...tForm, location: e.target.value })} placeholder="ICU Bed 3 / Ward A" /></Field>
          <Field label="Subject"><input className="input" required value={tForm.subject} onChange={(e) => setTForm({ ...tForm, subject: e.target.value })} /></Field>
          <Field label="Description"><textarea className="input" rows={3} value={tForm.description} onChange={(e) => setTForm({ ...tForm, description: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Submit Ticket</button>
        </form>
      </Modal>

      <Modal open={noticeOpen} title="Publish Hospital Circular / Notice" onClose={() => setNoticeOpen(false)}>
        <form onSubmit={saveNotice} className="grid" style={{ gap: 10 }}>
          <Field label="Title"><input className="input" required value={nForm.title} onChange={(e) => setNForm({ ...nForm, title: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Audience"><select className="input" value={nForm.audience} onChange={(e) => setNForm({ ...nForm, audience: e.target.value })}><option>AllStaff</option><option>Doctors</option><option>Nursing</option><option>FrontDesk</option><option>FieldOps</option></select></Field>
            <Field label="Priority"><select className="input" value={nForm.priority} onChange={(e) => setNForm({ ...nForm, priority: e.target.value })}><option>Normal</option><option>Urgent</option><option>Critical</option></select></Field>
          </div>
          <Field label="Message Body"><textarea className="input" rows={4} required value={nForm.body} onChange={(e) => setNForm({ ...nForm, body: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Publish Notice</button>
        </form>
      </Modal>

      <Modal open={voucherOpen} title="Create Petty Cash Expense Voucher" onClose={() => setVoucherOpen(false)}>
        <form onSubmit={saveVoucher} className="grid" style={{ gap: 10 }}>
          <Field label="Vendor / Payee"><input className="input" required value={vForm.vendor_name} onChange={(e) => setVForm({ ...vForm, vendor_name: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Category"><input className="input" value={vForm.category} onChange={(e) => setVForm({ ...vForm, category: e.target.value })} /></Field>
            <Field label="Amount (₹)"><input className="input" type="number" step="0.01" required min="1" value={vForm.amount_inr} onChange={(e) => setVForm({ ...vForm, amount_inr: e.target.value })} /></Field>
          </div>
          <Field label="Description"><input className="input" required value={vForm.description} onChange={(e) => setVForm({ ...vForm, description: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Submit for Approval</button>
        </form>
      </Modal>

      <Modal open={reminderOpen} title="Schedule Automated WhatsApp / Follow-Up Reminder" onClose={() => setReminderOpen(false)}>
        <form onSubmit={saveReminder} className="grid" style={{ gap: 10 }}>
          <Field label="Kind"><select className="input" value={rForm.kind} onChange={(e) => setRForm({ ...rForm, kind: e.target.value })}><option>FollowUp</option><option>Vaccine</option><option>IVFScan</option><option>AMCExpiry</option></select></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Recipient Name"><input className="input" required value={rForm.recipient_name} onChange={(e) => setRForm({ ...rForm, recipient_name: e.target.value })} /></Field>
            <Field label="Phone"><input className="input" required value={rForm.recipient_phone} onChange={(e) => setRForm({ ...rForm, recipient_phone: e.target.value })} placeholder="9822000000" /></Field>
          </div>
          <Field label="Message"><textarea className="input" rows={3} required value={rForm.message} onChange={(e) => setRForm({ ...rForm, message: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Queue Reminder</button>
        </form>
      </Modal>
    </div>
  );
}
