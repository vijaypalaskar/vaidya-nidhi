import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";
import { CsvExportButton } from "../../components/CsvTools.jsx";

export function BillingPage({ invoices, ledger, payouts, patients, onRefresh, notify }) {
  const [tab, setTab] = useState("invoices");
  const [invOpen, setInvOpen] = useState(false);
  const [payTarget, setPayTarget] = useState(null);
  const [payAmount, setPayAmount] = useState("");
  const [payMode, setPayMode] = useState("UPI");
  const [form, setForm] = useState({
    patient_id: "", department: "OPD", subtotal_inr: 1500, gst_inr: 75,
    discount_inr: 0, payer_type: "Self", tpa_name: "", doctor_username: "dr.deshmukh", doctor_share_pct: 30,
  });

  async function createInvoice(e) {
    e.preventDefault();
    try {
      const res = await request("/api/finance/invoices", {
        method: "POST",
        body: JSON.stringify({
          ...form,
          patient_id: Number(form.patient_id || 0),
          subtotal_inr: Number(form.subtotal_inr),
          gst_inr: Number(form.gst_inr),
          discount_inr: Number(form.discount_inr),
          doctor_share_pct: Number(form.doctor_share_pct),
          line_items: [{ label: `${form.department} Consultation / Package`, amount: Number(form.subtotal_inr) }],
        }),
      });
      notify(`Invoice ${res.invoice_number} created (₹${res.total_inr}) & posted to double-entry ledger`);
      setInvOpen(false);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function submitManualPay(e) {
    e.preventDefault();
    if (!payTarget) return;
    try {
      const res = await request(`/api/finance/invoices/${payTarget.id}/pay-manual`, {
        method: "POST",
        body: JSON.stringify({ amount_inr: Number(payAmount), mode: payMode }),
      });
      notify(`Receipt ${res.receipt_no} recorded via ${res.mode}`);
      setPayTarget(null);
      onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function payWithRazorpay(inv) {
    try {
      const order = await request("/api/finance/razorpay/create-order", {
        method: "POST",
        body: JSON.stringify({ invoice_id: inv.id }),
      });
      if (!window.Razorpay) {
        notify("Razorpay Checkout script failed to load — verify internet/CSP");
        return;
      }
      const rzp = new window.Razorpay({
        key: order.key_id,
        amount: order.amount_paise,
        currency: order.currency,
        name: "Vaidya Nidhi Hospital",
        description: `Invoice ${inv.invoice_number} (Razorpay Route)`,
        order_id: order.order_id,
        handler: async (resp) => {
          try {
            await request("/api/finance/razorpay/verify", { method: "POST", body: JSON.stringify(resp) });
            notify(`Razorpay payment verified: ${resp.razorpay_payment_id}`);
            onRefresh();
          } catch (err) { notify(err.message); }
        },
        theme: { color: "#0F766E" },
      });
      rzp.open();
    } catch (err) {
      notify(err.message);
    }
  }

  return (
    <div className="card">
      <div className="between">
        <Tabs active={tab} onChange={setTab} items={[
          { id: "invoices", label: `Invoices & TPA (${invoices.length})` },
          { id: "ledger", label: `Immutable Ledger (${ledger.length})` },
          { id: "payouts", label: `Doctor Payouts (${payouts.length})` },
        ]} />
        <div className="row">
          <CsvExportButton href="/api/finance/invoices/export.csv" label="Invoices CSV" />
          <a className="btn" href="/api/finance/tally.xml">⬇ Tally XML</a>
          <a className="btn" href="/api/finance/zoho.csv">⬇ Zoho CSV</a>
          <a className="btn" href="/api/pdf/sample/gst-invoice" target="_blank" rel="noreferrer">📄 Sample PDF</a>
          <button className="btn btn-primary" onClick={() => setInvOpen(true)}>+ Create Invoice</button>
        </div>
      </div>

      {tab === "invoices" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Invoice</th><th>Patient</th><th>Payer / TPA</th><th>Total</th><th>Paid</th><th>Balance</th><th>Status</th><th>Actions</th></tr></thead>
            <tbody>
              {invoices.map((i) => (
                <tr key={i.id}>
                  <td><strong>{i.invoice_number}</strong><div className="muted" style={{ fontSize: 11 }}>{i.department}</div></td>
                  <td>{i.patient_name}</td>
                  <td>{i.payer_type}{i.tpa_name ? ` · ${i.tpa_name}` : ""}</td>
                  <td>₹{Number(i.total_inr).toLocaleString("en-IN")}</td>
                  <td>₹{Number(i.paid_inr).toLocaleString("en-IN")}</td>
                  <td><strong>₹{Number(i.balance_inr).toLocaleString("en-IN")}</strong></td>
                  <td><StatusBadge status={i.status} /></td>
                  <td>
                    <div className="row">
                      <a className="btn" href={`/api/pdf/invoice/${i.id}`} target="_blank" rel="noreferrer">PDF</a>
                      {i.balance_inr > 0 && (
                        <>
                          <button className="btn" onClick={() => { setPayTarget(i); setPayAmount(String(i.balance_inr)); }}>Collect</button>
                          <button className="btn btn-primary" onClick={() => payWithRazorpay(i)}>Razorpay</button>
                        </>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {tab === "ledger" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Voucher</th><th>Code</th><th>Account</th><th>Type</th><th>Amount</th><th>Narration</th><th>By</th></tr></thead>
            <tbody>
              {ledger.map((l) => (
                <tr key={l.id}>
                  <td>{l.voucher_no}</td><td>{l.account_code}</td><td><strong>{l.account_name}</strong></td>
                  <td><span className={`badge ${l.entry_type === "DEBIT" ? "badge-warn" : "badge-ok"}`}>{l.entry_type}</span></td>
                  <td>₹{Number(l.amount_inr).toLocaleString("en-IN")}</td><td>{l.narration}</td><td>{l.posted_by}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {tab === "payouts" && (
        <div className="table-wrap">
          <table>
            <thead><tr><th>Doctor Username</th><th>Invoices</th><th>Total Billed</th><th>Calculated Doctor Payout</th></tr></thead>
            <tbody>
              {payouts.map((p) => (
                <tr key={p.doctor_username}>
                  <td><strong>{p.doctor_username}</strong></td><td>{p.invoice_count}</td>
                  <td>₹{Number(p.billed_inr).toLocaleString("en-IN")}</td>
                  <td><strong style={{ color: "var(--brand)" }}>₹{Number(p.payout_inr).toLocaleString("en-IN")}</strong></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <Modal open={invOpen} title="Create Hospital Invoice (Double-Entry)" onClose={() => setInvOpen(false)}>
        <form onSubmit={createInvoice} className="grid" style={{ gap: 10 }}>
          <Field label="Patient">
            <select className="input" value={form.patient_id} onChange={(e) => setForm({ ...form, patient_id: e.target.value })}>
              <option value="">Walk-in Customer</option>
              {patients.map((p) => <option key={p.id} value={p.id}>{p.full_name} ({p.uhid})</option>)}
            </select>
          </Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Department"><select className="input" value={form.department} onChange={(e) => setForm({ ...form, department: e.target.value })}><option>OPD</option><option>IPD</option><option>Cardiology</option><option>Lab</option><option>Pharmacy</option></select></Field>
            <Field label="Payer Type"><select className="input" value={form.payer_type} onChange={(e) => setForm({ ...form, payer_type: e.target.value })}><option>Self</option><option>TPA</option><option>MJPJAY</option><option>Corporate</option><option>Split</option></select></Field>
          </div>
          <div className="grid grid-3" style={{ gap: 10 }}>
            <Field label="Subtotal (₹)"><input className="input" type="number" value={form.subtotal_inr} onChange={(e) => setForm({ ...form, subtotal_inr: e.target.value })} /></Field>
            <Field label="GST (₹)"><input className="input" type="number" value={form.gst_inr} onChange={(e) => setForm({ ...form, gst_inr: e.target.value })} /></Field>
            <Field label="Discount (₹)"><input className="input" type="number" value={form.discount_inr} onChange={(e) => setForm({ ...form, discount_inr: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Doctor Username"><input className="input" value={form.doctor_username} onChange={(e) => setForm({ ...form, doctor_username: e.target.value })} /></Field>
            <Field label="Doctor Share %"><input className="input" type="number" value={form.doctor_share_pct} onChange={(e) => setForm({ ...form, doctor_share_pct: e.target.value })} /></Field>
          </div>
          {form.payer_type === "TPA" && <Field label="TPA / Insurer Name"><input className="input" value={form.tpa_name} onChange={(e) => setForm({ ...form, tpa_name: e.target.value })} /></Field>}
          <button className="btn btn-primary" type="submit">Post Invoice & Ledger Entry</button>
        </form>
      </Modal>

      <Modal open={Boolean(payTarget)} title={`Collect Payment: ${payTarget?.invoice_number || ""}`} onClose={() => setPayTarget(null)}>
        <form onSubmit={submitManualPay} className="grid" style={{ gap: 10 }}>
          <Field label="Amount (₹)"><input className="input" type="number" step="0.01" required value={payAmount} onChange={(e) => setPayAmount(e.target.value)} /></Field>
          <Field label="Payment Mode"><select className="input" value={payMode} onChange={(e) => setPayMode(e.target.value)}><option>UPI</option><option>Cash</option><option>Card</option><option>TPA</option></select></Field>
          <button className="btn btn-primary" type="submit">Record Receipt</button>
        </form>
      </Modal>
    </div>
  );
}
