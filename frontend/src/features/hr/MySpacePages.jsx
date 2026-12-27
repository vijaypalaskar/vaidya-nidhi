import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, StatusBadge } from "../../components/ui.jsx";

export function MySpacePages({ section = "my_attendance", session, notify }) {
  const [month, setMonth] = useState(new Date().toISOString().slice(0, 7));
  const [year, setYear] = useState("All");
  const [att, setAtt] = useState([]);
  const [slips, setSlips] = useState([]);
  const [leaves, setLeaves] = useState([]);
  const [docs, setDocs] = useState([]);
  const [notices, setNotices] = useState([]);
  const [leaveForm, setLeaveForm] = useState({ leave_type: "Casual", from_date: new Date().toISOString().slice(0, 10), to_date: new Date().toISOString().slice(0, 10), reason: "" });

  async function load() {
    const safe = (u) => request(u).catch(() => []);
    if (section === "my_attendance") setAtt(await safe(`/api/hr/me/attendance?month=${month}`));
    if (section === "my_slips") setSlips(await safe(`/api/hr/me/slips${year !== "All" ? "?year=" + year : ""}`));
    if (section === "my_leave") setLeaves(await safe("/api/hr/me/leaves"));
    if (section === "my_docs") {
      setDocs(await safe("/api/hr/me/documents"));
      setNotices(await safe("/api/ops/notices"));
    }
  }

  useEffect(() => { load(); }, [section, month, year]);

  async function applyLeave(e) {
    e.preventDefault();
    try {
      await request("/api/ops/leaves", {
        method: "POST",
        body: JSON.stringify({ ...leaveForm, employee_name: session.full_name }),
      });
      notify("Leave request submitted to HR");
      setLeaveForm({ ...leaveForm, reason: "" });
      load();
    } catch (err) { notify(err.message); }
  }

  if (section === "my_attendance") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div><h3>My Attendance</h3><div className="muted" style={{ fontSize: 12.5 }}>Signed in as {session.full_name} ({session.role})</div></div>
          <input className="input" type="month" style={{ width: "auto" }} value={month} onChange={(e) => setMonth(e.target.value)} />
        </div>
        <div className="grid grid-3">
          <KPI label="Present Days" value={att.filter((a) => a.status === "Present").length} sub={month} />
          <KPI label="Night / Double Shifts" value={att.filter((a) => a.is_night_shift || a.is_double_shift).length} sub="Special allowance" />
          <KPI label="Overtime Hours" value={att.reduce((s, a) => s + Number(a.overtime_hours || 0), 0).toFixed(1)} sub="Logged extra hours" />
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Date</th><th>Shift</th><th>Status</th><th>In / Out</th><th>Flags</th><th>OT</th></tr></thead>
            <tbody>
              {att.map((a) => (
                <tr key={a.date}>
                  <td><strong>{a.date}</strong></td><td>{a.shift_name}</td><td><StatusBadge status={a.status} /></td>
                  <td>{a.check_in_time || "—"} / {a.check_out_time || "—"}</td>
                  <td>{a.is_late ? "Late " : ""}{a.is_night_shift ? "Night " : ""}{a.is_double_shift ? "Double" : ""}</td>
                  <td>{a.overtime_hours}h</td>
                </tr>
              ))}
              {att.length === 0 && <tr><td colSpan={6} className="muted">No attendance records marked for {month} yet.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "my_leave") {
    return (
      <div className="grid grid-2" style={{ gap: 16 }}>
        <div className="card">
          <h3>Apply for Leave</h3>
          <form onSubmit={applyLeave} className="grid mt-2" style={{ gap: 10 }}>
            <Field label="Leave Type"><select className="input" value={leaveForm.leave_type} onChange={(e) => setLeaveForm({ ...leaveForm, leave_type: e.target.value })}><option>Casual</option><option>Sick</option><option>Earned</option><option>Unpaid</option></select></Field>
            <div className="grid grid-2">
              <Field label="From"><input className="input" type="date" required value={leaveForm.from_date} onChange={(e) => setLeaveForm({ ...leaveForm, from_date: e.target.value })} /></Field>
              <Field label="To"><input className="input" type="date" required value={leaveForm.to_date} onChange={(e) => setLeaveForm({ ...leaveForm, to_date: e.target.value })} /></Field>
            </div>
            <Field label="Reason"><textarea className="input" rows={3} required value={leaveForm.reason} onChange={(e) => setLeaveForm({ ...leaveForm, reason: e.target.value })} /></Field>
            <button className="btn btn-primary" type="submit">Submit Leave Request</button>
          </form>
        </div>
        <div className="card table-wrap">
          <h3>My Leave History</h3>
          <table className="table mt-2">
            <thead><tr><th>Type</th><th>Dates</th><th>Status</th></tr></thead>
            <tbody>
              {leaves.map((l) => <tr key={l.id}><td>{l.leave_type}</td><td>{l.from_date} → {l.to_date}</td><td><StatusBadge status={l.status} /></td></tr>)}
              {leaves.length === 0 && <tr><td colSpan={3} className="muted">No leave requests yet.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "my_slips") {
    const totalEarned = slips.reduce((sum, s) => sum + Number(s.net_inr || 0), 0);
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div><h3>My Salary Slips & Previous History</h3><div className="muted" style={{ fontSize: 12.5 }}>View current & previous monthly payouts, PF/ESIC/PT/TDS deductions, and download PDF slips</div></div>
          <select className="input" style={{ width: "auto" }} value={year} onChange={(e) => setYear(e.target.value)}>
            <option value="All">All Years</option><option value="2026">2026</option><option value="2025">2025</option>
          </select>
        </div>
        <div className="grid grid-3">
          <KPI label="Slips Available" value={slips.length} sub={`Filter: ${year}`} />
          <KPI label="Total Net Earned" value={`₹${totalEarned.toLocaleString("en-IN")}`} sub="Across listed months" />
          <KPI label="Latest Net Pay" value={`₹${Number(slips[0]?.net_inr || 0).toLocaleString("en-IN")}`} sub={slips[0]?.payroll_month || "—"} />
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Month</th><th>Days</th><th>Gross</th><th>Share</th><th>PF / PT / TDS</th><th>Net Pay</th><th>Status</th><th>PDF</th></tr></thead>
            <tbody>
              {slips.map((s) => (
                <tr key={s.id}>
                  <td><strong>{s.payroll_month}</strong></td><td>{s.days_present}</td><td>₹{Number(s.gross_inr).toLocaleString("en-IN")}</td>
                  <td>₹{Number(s.doctor_share_inr || 0).toLocaleString("en-IN")}</td>
                  <td>₹{s.pf_inr} / ₹{s.pt_inr} / ₹{s.tds_inr}</td>
                  <td><strong>₹{Number(s.net_inr).toLocaleString("en-IN")}</strong></td>
                  <td><StatusBadge status={s.status} /></td>
                  <td><a className="btn" style={{ padding: "3px 8px", fontSize: 12 }} href={`/api/hr/payroll/${s.id}/slip-pdf`} target="_blank" rel="noreferrer">Download PDF</a></td>
                </tr>
              ))}
              {slips.length === 0 && <tr><td colSpan={8} className="muted">No salary slips generated for your account yet.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  return (
    <div className="grid grid-2" style={{ gap: 16 }}>
      <div className="card table-wrap">
        <h3>My Documents & Registrations</h3>
        <table className="table mt-2">
          <thead><tr><th>Type</th><th>Number</th><th>Expiry</th><th>Status</th></tr></thead>
          <tbody>
            {docs.map((d) => <tr key={d.id}><td>{d.doc_type}</td><td>{d.doc_number}</td><td>{d.expiry_date || "—"}</td><td><StatusBadge status={d.verified ? "Verified" : "Pending"} /></td></tr>)}
            {docs.length === 0 && <tr><td colSpan={4} className="muted">No documents linked yet.</td></tr>}
          </tbody>
        </table>
      </div>
      <div className="card">
        <h3>Hospital Notices & Circulars</h3>
        <div className="grid mt-2" style={{ gap: 10 }}>
          {notices.map((n) => (
            <div key={n.id} style={{ borderBottom: "1px solid var(--border)", paddingBottom: 8 }}>
              <div className="between"><strong>{n.title}</strong><StatusBadge status={n.priority} /></div>
              <div className="muted" style={{ fontSize: 12.5, marginTop: 4 }}>{n.body}</div>
            </div>
          ))}
          {notices.length === 0 && <div className="muted">No active notices right now.</div>}
        </div>
      </div>
    </div>
  );
}
