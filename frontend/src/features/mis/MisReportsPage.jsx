import { useEffect, useRef, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";

export function MisReportsPage({ session, notify }) {
  const [tab, setTab] = useState("mis");
  const [mis, setMis] = useState({});
  const [leaves, setLeaves] = useState([]);
  const [payroll, setPayroll] = useState([]);
  const [shifts, setShifts] = useState([]);
  const [deposits, setDeposits] = useState([]);
  const [consents, setConsents] = useState([]);
  const [rollup, setRollup] = useState([]);

  const [payOpen, setPayOpen] = useState(false);
  const [leaveOpen, setLeaveOpen] = useState(false);
  const [depOpen, setDepOpen] = useState(false);
  const [consentOpen, setConsentOpen] = useState(false);
  const canvasRef = useRef(null);
  const drawing = useRef(false);

  const [pForm, setPForm] = useState({ payroll_month: "2026-12", employee_name: "", role_name: "Nurse", gross_inr: 28000, canteen_deduct_inr: 500 });
  const [lForm, setLForm] = useState({ employee_name: session?.full_name || "", leave_type: "Casual", from_date: "2026-12-29", to_date: "2026-12-30", reason: "" });
  const [dForm, setDForm] = useState({ patient_name: "", kind: "Deposit", mode: "UPI", amount_inr: 10000, notes: "IPD Advance" });
  const [cForm, setCForm] = useState({ patient_name: "", consent_type: "Admission", signed_by_name: "" });

  async function load() {
    const safe = (u, fb) => request(u).catch(() => fb);
    const [m, lv, pr, sh, dp, cn] = await Promise.all([
      safe("/api/reports/mis", {}),
      safe("/api/ops/leaves", []),
      safe("/api/ops/payroll", []),
      safe("/api/finance/cash-shifts", []),
      safe("/api/finance/deposits", []),
      safe("/api/clinical/consents", []),
    ]);
    setMis(m); setLeaves(lv); setPayroll(pr); setShifts(sh); setDeposits(dp); setConsents(cn);
    if (session?.role === "SuperAdmin") {
      setRollup(await safe("/api/tenants/group-rollup", []));
    }
  }
  useEffect(() => { load(); }, []);

  async function savePayroll(e) {
    e.preventDefault();
    try {
      const r = await request("/api/ops/payroll", { method: "POST", body: JSON.stringify({ ...pForm, gross_inr: Number(pForm.gross_inr), canteen_deduct_inr: Number(pForm.canteen_deduct_inr) }) });
      notify(`Salary calculated · Net ₹${r.net_inr}`);
      setPayOpen(false);
      load();
    } catch (err) { notify(err.message); }
  }

  async function saveLeave(e) {
    e.preventDefault();
    try {
      await request("/api/ops/leaves", { method: "POST", body: JSON.stringify(lForm) });
      notify("Leave request submitted");
      setLeaveOpen(false);
      load();
    } catch (err) { notify(err.message); }
  }

  async function decideLeave(id, status) {
    await request(`/api/ops/leaves/${id}`, { method: "PATCH", body: JSON.stringify({ status }) });
    notify(`Leave ${status}`);
    load();
  }

  async function openShift() {
    await request("/api/finance/cash-shifts", { method: "POST", body: JSON.stringify({ shift_name: "Morning", opening_float_inr: 2000 }) });
    notify("Cash drawer shift opened (₹2,000 float)");
    load();
  }

  async function closeShift(id) {
    await request(`/api/finance/cash-shifts/${id}/close`, { method: "POST", body: JSON.stringify({ cash_inr: 5000, upi_inr: 8000, card_inr: 2000, closing_cash_inr: 7000 }) });
    notify("Cash drawer handed over");
    load();
  }

  async function saveDeposit(e) {
    e.preventDefault();
    try {
      const r = await request("/api/finance/deposits", { method: "POST", body: JSON.stringify({ ...dForm, amount_inr: Number(dForm.amount_inr) }) });
      notify(`Deposit receipt ${r.receipt_no} saved`);
      setDepOpen(false);
      load();
    } catch (err) { notify(err.message); }
  }

  async function saveConsent(e) {
    e.preventDefault();
    try {
      const sig = canvasRef.current ? canvasRef.current.toDataURL("image/png") : "";
      await request("/api/clinical/consents", { method: "POST", body: JSON.stringify({ ...cForm, signature_data: sig }) });
      notify("Digital consent signed & stored");
      setConsentOpen(false);
      load();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-4">
        <KPI label="Bed Occupancy" value={`${mis.occupancy_pct ?? 0}%`} sub={`${mis.occupied_beds ?? 0} / ${mis.total_beds ?? 0} beds`} />
        <KPI label="NABH Readiness" value={`${mis.nabh_readiness_score ?? 0}%`} sub={`CSSD Pass Rate ${mis.cssd_pass_rate_pct ?? 100}%`} />
        <KPI label="Avg Stay (ALOS)" value={`${mis.alos_days ?? 0} days`} sub={`${mis.discharged ?? 0} discharged`} />
        <KPI label="Canteen Profit" value={`₹${Number(mis.canteen_profit_inr || 0).toLocaleString("en-IN")}`} sub={`Pending Claims ₹${Number(mis.pending_tpa_amount_inr || 0).toLocaleString("en-IN")}`} />
      </div>

      <div className="card">
        <div className="between">
          <Tabs active={tab} onChange={setTab} items={[
            { id: "mis", label: "Summary Report" },
            { id: "payroll", label: `Payroll & Leaves (${payroll.length})` },
            { id: "shifts", label: `Cash Shifts & Advances (${shifts.length})` },
            { id: "consents", label: `Digital Consents (${consents.length})` },
            ...(session?.role === "SuperAdmin" ? [{ id: "group", label: "All Hospitals Rollup" }] : []),
          ]} />
          <div className="row">
            {tab === "payroll" && <><button className="btn" onClick={() => setLeaveOpen(true)}>+ Leave</button><button className="btn btn-primary" onClick={() => setPayOpen(true)}>+ Generate Salary</button></>}
            {tab === "shifts" && <><button className="btn" onClick={openShift}>+ Open Shift</button><button className="btn btn-primary" onClick={() => setDepOpen(true)}>+ Advance Deposit</button></>}
            {tab === "consents" && <button className="btn btn-primary" onClick={() => setConsentOpen(true)}>+ Sign Consent</button>}
          </div>
        </div>

        {tab === "mis" && (
          <div className="grid grid-3 mt-2" style={{ gap: 12 }}>
            <div className="card" style={{ background: "var(--surface-subtle)" }}><h4>Total Collected Revenue</h4><div style={{ fontSize: 24, fontWeight: 700 }}>₹{Number(mis.collected_revenue_inr || 0).toLocaleString("en-IN")}</div></div>
            <div className="card" style={{ background: "var(--surface-subtle)" }}><h4>Pharmacy 90-Day Expiry Risk</h4><div style={{ fontSize: 24, fontWeight: 700 }}>₹{Number(mis.pharmacy_expiry_risk || 0).toLocaleString("en-IN")}</div></div>
            <div className="card" style={{ background: "var(--surface-subtle)" }}><h4>Emergency / MLC Open</h4><div style={{ fontSize: 24, fontWeight: 700 }}>{mis.open_emergency_cases ?? 0} / {mis.mlc_cases ?? 0}</div></div>
          </div>
        )}

        {tab === "payroll" && (
          <div className="grid mt-2" style={{ gap: 12 }}>
            <table>
              <thead><tr><th>Month</th><th>Employee</th><th>Gross</th><th>PF</th><th>ESIC</th><th>PT</th><th>Canteen</th><th>Net Pay</th></tr></thead>
              <tbody>
                {payroll.map((p) => <tr key={p.id}><td>{p.payroll_month}</td><td><strong>{p.employee_name}</strong></td><td>₹{p.gross_inr}</td><td>₹{p.pf_inr}</td><td>₹{p.esic_inr}</td><td>₹{p.pt_inr}</td><td>₹{p.canteen_deduct_inr}</td><td><strong>₹{p.net_inr}</strong></td></tr>)}
                {payroll.length === 0 && <tr><td colSpan={8} className="muted">No salary slips generated yet.</td></tr>}
              </tbody>
            </table>
            <h4>Leave Requests ({leaves.length})</h4>
            <table>
              <thead><tr><th>Employee</th><th>Type</th><th>Dates</th><th>Reason</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {leaves.map((l) => <tr key={l.id}><td>{l.employee_name}</td><td>{l.leave_type}</td><td>{l.from_date} → {l.to_date}</td><td>{l.reason}</td><td><StatusBadge status={l.status} /></td><td>{l.status === "Pending" && <div className="row"><button className="btn btn-primary" onClick={() => decideLeave(l.id, "Approved")}>Approve</button><button className="btn btn-danger" onClick={() => decideLeave(l.id, "Rejected")}>Reject</button></div>}</td></tr>)}
                {leaves.length === 0 && <tr><td colSpan={6} className="muted">No leave requests.</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "shifts" && (
          <div className="grid mt-2" style={{ gap: 12 }}>
            <table>
              <thead><tr><th>Cashier</th><th>Shift</th><th>Float</th><th>Cash</th><th>UPI</th><th>Card</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {shifts.map((s) => <tr key={s.id}><td>{s.cashier_username}</td><td>{s.shift_name}</td><td>₹{s.opening_float_inr}</td><td>₹{s.cash_inr}</td><td>₹{s.upi_inr}</td><td>₹{s.card_inr}</td><td><StatusBadge status={s.status} /></td><td>{s.status === "Open" && <button className="btn btn-primary" onClick={() => closeShift(s.id)}>Hand Over</button>}</td></tr>)}
              </tbody>
            </table>
            <h4>Advance Deposits ({deposits.length})</h4>
            <table>
              <thead><tr><th>Receipt #</th><th>Patient</th><th>Type</th><th>Mode</th><th>Amount</th></tr></thead>
              <tbody>{deposits.map((d) => <tr key={d.id}><td>{d.receipt_no}</td><td>{d.patient_name}</td><td>{d.kind}</td><td>{d.mode}</td><td><strong>₹{d.amount_inr}</strong></td></tr>)}</tbody>
            </table>
          </div>
        )}

        {tab === "consents" && (
          <table className="mt-2">
            <thead><tr><th>Patient</th><th>Consent Type</th><th>Signed By</th><th>Recorded By</th><th>Date</th></tr></thead>
            <tbody>{consents.map((c) => <tr key={c.id}><td><strong>{c.patient_name}</strong></td><td>{c.consent_type}</td><td>{c.signed_by_name}</td><td>{c.recorded_by}</td><td>{String(c.created_at).slice(0, 10)}</td></tr>)}</tbody>
          </table>
        )}

        {tab === "group" && (
          <table className="mt-2">
            <thead><tr><th>Hospital</th><th>Type</th><th>Patients</th><th>Occupied Beds</th><th>Revenue</th><th>Status</th></tr></thead>
            <tbody>{rollup.map((r) => <tr key={r.slug}><td><strong>{r.name}</strong></td><td>{r.tenant_type}</td><td>{r.patients}</td><td>{r.occupied_beds}</td><td>₹{Number(r.revenue_inr).toLocaleString("en-IN")}</td><td><StatusBadge status={r.status} /></td></tr>)}</tbody>
          </table>
        )}
      </div>

      <Modal open={payOpen} title="Generate Salary Slip (Auto PF/ESIC/PT/Canteen)" onClose={() => setPayOpen(false)}>
        <form onSubmit={savePayroll} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Month"><input className="input" required value={pForm.payroll_month} onChange={(e) => setPForm({ ...pForm, payroll_month: e.target.value })} /></Field>
            <Field label="Employee Name"><input className="input" required value={pForm.employee_name} onChange={(e) => setPForm({ ...pForm, employee_name: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Gross Salary (₹)"><input className="input" type="number" required value={pForm.gross_inr} onChange={(e) => setPForm({ ...pForm, gross_inr: e.target.value })} /></Field>
            <Field label="Canteen Coupon Deduct (₹)"><input className="input" type="number" value={pForm.canteen_deduct_inr} onChange={(e) => setPForm({ ...pForm, canteen_deduct_inr: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Calculate & Save Slip</button>
        </form>
      </Modal>

      <Modal open={leaveOpen} title="Apply Staff Leave" onClose={() => setLeaveOpen(false)}>
        <form onSubmit={saveLeave} className="grid" style={{ gap: 10 }}>
          <Field label="Employee"><input className="input" required value={lForm.employee_name} onChange={(e) => setLForm({ ...lForm, employee_name: e.target.value })} /></Field>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Type"><select className="input" value={lForm.leave_type} onChange={(e) => setLForm({ ...lForm, leave_type: e.target.value })}><option>Casual</option><option>Sick</option><option>Earned</option><option>Unpaid</option></select></Field>
            <Field label="From"><input className="input" type="date" value={lForm.from_date} onChange={(e) => setLForm({ ...lForm, from_date: e.target.value })} /></Field>
            <Field label="To"><input className="input" type="date" value={lForm.to_date} onChange={(e) => setLForm({ ...lForm, to_date: e.target.value })} /></Field>
          </div>
          <Field label="Reason"><input className="input" value={lForm.reason} onChange={(e) => setLForm({ ...lForm, reason: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Submit Leave</button>
        </form>
      </Modal>

      <Modal open={depOpen} title="Collect Patient Advance Deposit" onClose={() => setDepOpen(false)}>
        <form onSubmit={saveDeposit} className="grid" style={{ gap: 10 }}>
          <Field label="Patient Name"><input className="input" required value={dForm.patient_name} onChange={(e) => setDForm({ ...dForm, patient_name: e.target.value })} /></Field>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Type"><select className="input" value={dForm.kind} onChange={(e) => setDForm({ ...dForm, kind: e.target.value })}><option>Deposit</option><option>Refund</option><option>Adjusted</option></select></Field>
            <Field label="Mode"><select className="input" value={dForm.mode} onChange={(e) => setDForm({ ...dForm, mode: e.target.value })}><option>UPI</option><option>Cash</option><option>Card</option></select></Field>
            <Field label="Amount (₹)"><input className="input" type="number" value={dForm.amount_inr} onChange={(e) => setDForm({ ...dForm, amount_inr: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save Receipt</button>
        </form>
      </Modal>

      <Modal open={consentOpen} title="Digital Patient Consent Signature" onClose={() => setConsentOpen(false)}>
        <form onSubmit={saveConsent} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Patient Name"><input className="input" required value={cForm.patient_name} onChange={(e) => setCForm({ ...cForm, patient_name: e.target.value })} /></Field>
            <Field label="Consent Type"><select className="input" value={cForm.consent_type} onChange={(e) => setCForm({ ...cForm, consent_type: e.target.value })}><option>Admission</option><option>Surgery / OT</option><option>Anesthesia</option><option>High-Risk</option><option>Blood Transfusion</option></select></Field>
          </div>
          <Field label="Signed By (Patient / Relative)"><input className="input" required value={cForm.signed_by_name} onChange={(e) => setCForm({ ...cForm, signed_by_name: e.target.value })} /></Field>
          <div>
            <div className="field-label">Sign Below</div>
            <canvas
              ref={canvasRef}
              width={420}
              height={120}
              style={{ border: "1px solid var(--border)", borderRadius: 8, background: "#fff", width: "100%", touchAction: "none" }}
              onPointerDown={(e) => { drawing.current = true; const ctx = canvasRef.current.getContext("2d"); const r = canvasRef.current.getBoundingClientRect(); ctx.beginPath(); ctx.moveTo(e.clientX - r.left, e.clientY - r.top); }}
              onPointerMove={(e) => { if (!drawing.current) return; const ctx = canvasRef.current.getContext("2d"); const r = canvasRef.current.getBoundingClientRect(); ctx.lineWidth = 2; ctx.lineTo(e.clientX - r.left, e.clientY - r.top); ctx.stroke(); }}
              onPointerUp={() => { drawing.current = false; }}
            />
          </div>
          <button className="btn btn-primary" type="submit">Save Signed Consent</button>
        </form>
      </Modal>
    </div>
  );
}
