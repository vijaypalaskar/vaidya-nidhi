import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";
import { downloadFile } from "../../lib/download.js";

export function HrExtrasPages({ section = "history", session, notify }) {
  const [year, setYear] = useState(new Date().getFullYear().toString());
  const [history, setHistory] = useState([]);
  const [employees, setEmployees] = useState([]);
  const [roster, setRoster] = useState([]);
  const [holidays, setHolidays] = useState([]);
  const [revisions, setRevisions] = useState([]);
  const [audits, setAudits] = useState([]);

  const [rForm, setRForm] = useState({ employee_id: "", roster_date: new Date().toISOString().slice(0, 10), shift_name: "Morning", notes: "" });
  const [hForm, setHForm] = useState({ holiday_date: "", name: "", holiday_type: "Festival" });
  const [revForm, setRevForm] = useState({ employee_id: "", effective_date: new Date().toISOString().slice(0, 10), new_base_inr: 20000, new_hra_inr: 5000, new_allowance_inr: 3000, reason: "Annual Increment" });
  const [revOpen, setRevOpen] = useState(false);

  async function load() {
    const safe = (u, fb) => request(u).catch(() => fb);
    if (section === "history") setHistory(await safe(`/api/hr/payroll/history?year=${year === "All" ? "" : year}`, []));
    if (section === "roster") {
      setEmployees(await safe("/api/hr/employees", []));
      setRoster(await safe("/api/hr/roster", []));
    }
    if (section === "holidays") setHolidays(await safe("/api/hr/holidays", []));
    if (section === "revisions") {
      setEmployees(await safe("/api/hr/employees", []));
      setRevisions(await safe("/api/hr/revisions", []));
    }
    if (section === "badge") setEmployees(await safe("/api/hr/employees", []));
    if (section === "audit") setAudits(await safe("/api/admin/audit-logs", []));
  }

  useEffect(() => { load(); }, [section, year]);

  if (section === "history") {
    const totalPaid = history.reduce((s, h) => s + Number(h.net_inr || 0), 0);
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>Previous Salary History</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>Compare monthly gross, PF/ESIC/PT/TDS deductions & net payroll across months and years</div>
          </div>
          <div className="row">
            <select className="input" style={{ width: "auto" }} value={year} onChange={(e) => setYear(e.target.value)}>
              <option value="2026">2026</option><option value="2025">2025</option><option value="All">All Years</option>
            </select>
            <button type="button" className="btn btn-primary" onClick={() => downloadFile(`/api/hr/excel/payroll.xlsx?month=${history[0]?.month || "2026-12"}`, `payroll-${history[0]?.month || "2026-12"}.xlsx`)}>⬇ Export Latest Excel (.xlsx)</button>
          </div>
        </div>
        <div className="grid grid-3">
          <KPI label="Months Archived" value={history.length} sub={`Filter: ${year}`} />
          <KPI label="Cumulative Net Payout" value={`₹${totalPaid.toLocaleString("en-IN")}`} sub="Total disbursed / drafted" />
          <KPI label="Latest Month Net" value={`₹${Number(history[0]?.net_inr || 0).toLocaleString("en-IN")}`} sub={history[0]?.month || "—"} />
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Month</th><th>Slips</th><th>Gross</th><th>PF</th><th>ESIC</th><th>PT</th><th>TDS 194J</th><th>Net Payout</th><th>Excel</th></tr></thead>
            <tbody>
              {history.map((m, i) => {
                const prev = history[i + 1];
                const diff = prev ? m.net_inr - prev.net_inr : 0;
                return (
                  <tr key={m.month}>
                    <td><strong>{m.month}</strong></td>
                    <td>{m.slips} ({m.locked} locked)</td>
                    <td>₹{Number(m.gross_inr).toLocaleString("en-IN")}</td>
                    <td>₹{Number(m.pf_inr).toLocaleString("en-IN")}</td>
                    <td>₹{Number(m.esic_inr).toLocaleString("en-IN")}</td>
                    <td>₹{Number(m.pt_inr).toLocaleString("en-IN")}</td>
                    <td>₹{Number(m.tds_inr).toLocaleString("en-IN")}</td>
                    <td>
                      <strong>₹{Number(m.net_inr).toLocaleString("en-IN")}</strong>
                      {prev && <div style={{ fontSize: 11, color: diff >= 0 ? "#0f766e" : "#dc2626" }}>{diff >= 0 ? "▲" : "▼"} ₹{Math.abs(Math.round(diff)).toLocaleString("en-IN")}</div>}
                    </td>
                    <td><button type="button" className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={() => downloadFile(`/api/hr/excel/payroll.xlsx?month=${m.month}`, `payroll-${m.month}.xlsx`)}>⬇ .xlsx</button></td>
                  </tr>
                );
              })}
              {history.length === 0 && <tr><td colSpan={9} className="muted">No previous salary runs found for {year}.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "roster") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="card">
          <h3>Plan Weekly Duty / Shift Roster</h3>
          <form onSubmit={async (e) => { e.preventDefault(); await request("/api/hr/roster", { method: "POST", body: JSON.stringify({ ...rForm, employee_id: Number(rForm.employee_id) }) }); notify("Shift planned"); load(); }} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <select className="input" style={{ width: 220 }} required value={rForm.employee_id} onChange={(e) => setRForm({ ...rForm, employee_id: e.target.value })}>
              <option value="">Select staff...</option>
              {employees.map((em) => <option key={em.id} value={em.id}>{em.full_name} ({em.payroll_unit})</option>)}
            </select>
            <input className="input" type="date" style={{ width: "auto" }} value={rForm.roster_date} onChange={(e) => setRForm({ ...rForm, roster_date: e.target.value })} />
            <select className="input" style={{ width: "auto" }} value={rForm.shift_name} onChange={(e) => setRForm({ ...rForm, shift_name: e.target.value })}>
              <option>Morning</option><option>Evening</option><option>Night</option><option>WeekOff</option><option>Holiday</option>
            </select>
            <input className="input" style={{ width: 180 }} placeholder="Ward / Note" value={rForm.notes} onChange={(e) => setRForm({ ...rForm, notes: e.target.value })} />
            <button className="btn btn-primary" type="submit">Assign Shift</button>
          </form>
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Date</th><th>Staff</th><th>Unit / Sub-Role</th><th>Shift</th><th>Note</th></tr></thead>
            <tbody>
              {roster.map((r) => <tr key={r.id}><td>{r.roster_date}</td><td><strong>{r.employee_name}</strong></td><td>{r.payroll_unit} · {r.sub_role}</td><td><StatusBadge status={r.shift_name} /></td><td>{r.notes || "—"}</td></tr>)}
              {roster.length === 0 && <tr><td colSpan={5} className="muted">No shifts planned yet. Assign a shift above.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "holidays") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="card">
          <h3>Holiday & Festival Calendar</h3>
          <form onSubmit={async (e) => { e.preventDefault(); await request("/api/hr/holidays", { method: "POST", body: JSON.stringify(hForm) }); notify("Holiday added"); setHForm({ holiday_date: "", name: "", holiday_type: "Festival" }); load(); }} className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
            <input className="input" type="date" required style={{ width: "auto" }} value={hForm.holiday_date} onChange={(e) => setHForm({ ...hForm, holiday_date: e.target.value })} />
            <input className="input" required style={{ width: 220 }} placeholder="Holiday Name (e.g. Gudi Padwa)" value={hForm.name} onChange={(e) => setHForm({ ...hForm, name: e.target.value })} />
            <select className="input" style={{ width: "auto" }} value={hForm.holiday_type} onChange={(e) => setHForm({ ...hForm, holiday_type: e.target.value })}><option>Public</option><option>Festival</option><option>Hospital</option></select>
            <button className="btn btn-primary" type="submit">+ Add Holiday</button>
          </form>
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Date</th><th>Holiday</th><th>Type</th><th>Action</th></tr></thead>
            <tbody>
              {holidays.map((h) => <tr key={h.id}><td><strong>{h.holiday_date}</strong></td><td>{h.name}</td><td><StatusBadge status={h.holiday_type} /></td><td><button className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={async () => { await request(`/api/hr/holidays/${h.id}`, { method: "DELETE" }); load(); }}>Remove</button></td></tr>)}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "revisions") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div><h3>Salary Revisions & Increments</h3><div className="muted" style={{ fontSize: 12.5 }}>Updating an employee's structure logs the increment history and audit trail</div></div>
          <button className="btn btn-primary" onClick={() => setRevOpen(true)}>+ Record Increment</button>
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Date</th><th>Staff</th><th>Unit</th><th>Old Gross</th><th>New Gross</th><th>Reason</th><th>By</th></tr></thead>
            <tbody>
              {revisions.map((r) => <tr key={r.id}><td>{r.effective_date}</td><td><strong>{r.employee_name}</strong></td><td>{r.payroll_unit}</td><td>₹{r.old_gross_inr}</td><td><strong>₹{r.new_gross_inr}</strong></td><td>{r.reason}</td><td>{r.changed_by}</td></tr>)}
              {revisions.length === 0 && <tr><td colSpan={7} className="muted">No salary revisions recorded yet.</td></tr>}
            </tbody>
          </table>
        </div>
        <Modal open={revOpen} title="Record Salary Revision / Increment" onClose={() => setRevOpen(false)}>
          <form onSubmit={async (e) => { e.preventDefault(); await request("/api/hr/revisions", { method: "POST", body: JSON.stringify({ ...revForm, employee_id: Number(revForm.employee_id), new_base_inr: Number(revForm.new_base_inr), new_hra_inr: Number(revForm.new_hra_inr), new_allowance_inr: Number(revForm.new_allowance_inr) }) }); notify("Salary revised & audited"); setRevOpen(false); load(); }} className="grid" style={{ gap: 10 }}>
            <Field label="Employee"><select className="input" required value={revForm.employee_id} onChange={(e) => setRevForm({ ...revForm, employee_id: e.target.value })}><option value="">Select...</option>{employees.map((em) => <option key={em.id} value={em.id}>{em.full_name} (Current ₹{em.gross_inr})</option>)}</select></Field>
            <div className="grid grid-3">
              <Field label="New Basic ₹"><input className="input" type="number" value={revForm.new_base_inr} onChange={(e) => setRevForm({ ...revForm, new_base_inr: e.target.value })} /></Field>
              <Field label="New HRA ₹"><input className="input" type="number" value={revForm.new_hra_inr} onChange={(e) => setRevForm({ ...revForm, new_hra_inr: e.target.value })} /></Field>
              <Field label="Allowance ₹"><input className="input" type="number" value={revForm.new_allowance_inr} onChange={(e) => setRevForm({ ...revForm, new_allowance_inr: e.target.value })} /></Field>
            </div>
            <Field label="Reason"><input className="input" value={revForm.reason} onChange={(e) => setRevForm({ ...revForm, reason: e.target.value })} /></Field>
            <button className="btn btn-primary" type="submit">Apply Revision</button>
          </form>
        </Modal>
      </div>
    );
  }

  if (section === "badge") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div><h3>Staff ID Cards & Duty Badges</h3><div className="muted" style={{ fontSize: 12.5 }}>Print-ready hospital ID badges with code, sub-role, unit & shift</div></div>
          <button className="btn btn-primary" onClick={() => window.print()}>🖨 Print Badges</button>
        </div>
        <div className="grid grid-3" style={{ gap: 12 }}>
          {employees.slice(0, 12).map((em) => (
            <div key={em.id} className="card" style={{ borderTop: "4px solid var(--brand)", padding: 14 }}>
              <div className="between"><strong>{session.tenant_name}</strong><span className="badge badge-brand">{em.employee_code}</span></div>
              <div style={{ fontSize: 16, fontWeight: 700, marginTop: 8 }}>{em.full_name}</div>
              <div className="muted" style={{ fontSize: 12.5 }}>{em.sub_role || em.designation}</div>
              <div className="muted mt-1" style={{ fontSize: 11.5 }}>{em.payroll_unit} · {em.department} · {em.shift_name} Shift</div>
            </div>
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div><h3>Admin Activity & Audit Logs</h3><div className="muted" style={{ fontSize: 12.5 }}>Tracks payroll unlocks, salary revisions, and critical admin changes</div></div>
      <div className="card table-wrap">
        <table className="table">
          <thead><tr><th>Time</th><th>Actor</th><th>Action</th><th>Entity</th><th>Details</th></tr></thead>
          <tbody>
            {audits.map((a) => <tr key={a.id}><td style={{ fontSize: 12 }}>{String(a.created_at).slice(0, 16).replace("T", " ")}</td><td><strong>{a.actor_username}</strong> ({a.actor_role})</td><td><StatusBadge status={a.action} /></td><td>{a.entity_type} #{a.entity_id}</td><td>{a.details}</td></tr>)}
            {audits.length === 0 && <tr><td colSpan={5} className="muted">No audit events recorded yet.</td></tr>}
          </tbody>
        </table>
      </div>
    </div>
  );
}
