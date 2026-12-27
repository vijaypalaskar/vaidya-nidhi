import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

const UNITS = ["All", "Hospital", "Canteen", "Pathology", "Pharmacy"];
const MONTHS_NOW = () => new Date().toISOString().slice(0, 7);
const TODAY = () => new Date().toISOString().slice(0, 10);

function downloadAuth(url, fallbackName) {
  const a = document.createElement("a");
  a.href = url;
  a.download = fallbackName || "";
  a.target = "_blank";
  a.rel = "noreferrer";
  document.body.appendChild(a);
  a.click();
  a.remove();
}

export function HrAppPages({ section = "dashboard", session, unitScope = "", notify }) {
  const [unit, setUnit] = useState(unitScope || "All");
  const [month, setMonth] = useState(MONTHS_NOW());
  const [dateStr, setDateStr] = useState(TODAY());
  const [dash, setDash] = useState({ headcount: 0, present_today: 0, absent_today: 0, late_today: 0, open_leaves: 0, expiring_docs: 0, active_advances: 0, payroll_generated: 0, payroll_locked: 0, payroll_net_inr: 0, by_unit: [] });
  const [settings, setSettings] = useState(null);
  const [employees, setEmployees] = useState([]);
  const [searchQ, setSearchQ] = useState("");
  const [attendance, setAttendance] = useState([]);
  const [grid, setGrid] = useState({ month: MONTHS_NOW(), days_in_month: 30, employees: [] });
  const [punches, setPunches] = useState([]);
  const [payroll, setPayroll] = useState([]);
  const [advances, setAdvances] = useState([]);
  const [ffList, setFfList] = useState([]);
  const [leaves, setLeaves] = useState([]);
  const [docs, setDocs] = useState([]);

  // Modals & forms
  const [empOpen, setEmpOpen] = useState(false);
  const [editEmp, setEditEmp] = useState(null);
  const [empForm, setEmpForm] = useState({
    full_name: "", employee_code: "", biometric_id: "", payroll_unit: unitScope || "Hospital",
    department: "Nursing", designation: "Staff Nurse (Sister)", shift_name: "Morning", phone: "",
    bank_account_no: "", ifsc_code: "", pan_no: "", uan_no: "",
    base_salary_inr: 15000, hra_inr: 4000, allowance_inr: 2000,
    pf_applicable: true, esic_applicable: true, pt_applicable: true, tds_applicable: false,
    pf_rate_override: "", pt_amount_override_inr: "",
  });
  const [csvText, setCsvText] = useState("biometric_id,date,check_in,check_out,shift\n1007," + TODAY() + ",09:05,17:30,Morning\n4002," + TODAY() + ",09:28,19:30,Morning");
  const [unlockTarget, setUnlockTarget] = useState(null);
  const [unlockReason, setUnlockReason] = useState("");
  const [advOpen, setAdvOpen] = useState(false);
  const [advForm, setAdvForm] = useState({ employee_id: "", kind: "Advance", principal_inr: 5000, monthly_emi_inr: 2500, reason: "" });
  const [ffOpen, setFfOpen] = useState(false);
  const [ffForm, setFfForm] = useState({ employee_id: "", kind: "DiwaliBonus", gross_inr: 10000, recovery_inr: 0, notes: "" });
  const [docOpen, setDocOpen] = useState(false);
  const [docForm, setDocForm] = useState({ employee_id: "", doc_type: "MNC_Reg", doc_number: "", expiry_date: "", notes: "" });

  const effUnit = unitScope || unit;
  const isAdmin = ["SuperAdmin", "HospitalAdmin", "MedicalSuperintendent"].includes(session.role);

  async function loadCurrent() {
    const safe = (u, fb) => request(u).catch(() => fb);
    const uq = effUnit && effUnit !== "All" ? `unit=${encodeURIComponent(effUnit)}` : "";
    if (section === "dashboard") {
      setDash(await safe(`/api/hr/dashboard?month=${month}${uq ? "&" + uq : ""}`, dash));
      setSettings(await safe("/api/hr/settings", null));
    } else if (section === "employees") {
      const qs = [uq, searchQ ? `q=${encodeURIComponent(searchQ)}` : ""].filter(Boolean).join("&");
      setEmployees(await safe(`/api/hr/employees${qs ? "?" + qs : ""}`, []));
    } else if (section === "attendance") {
      setAttendance(await safe(`/api/hr/attendance?date=${dateStr}${uq ? "&" + uq : ""}`, []));
    } else if (section === "biometric") {
      setPunches(await safe("/api/hr/biometric/punches", []));
    } else if (section === "monthly_grid") {
      setGrid(await safe(`/api/hr/attendance/monthly?month=${month}${uq ? "&" + uq : ""}`, { month, days_in_month: 30, employees: [] }));
    } else if (section === "payroll") {
      setPayroll(await safe(`/api/hr/payroll?month=${month}${uq ? "&" + uq : ""}`, []));
    } else if (section === "advances") {
      setEmployees(await safe(`/api/hr/employees${uq ? "?" + uq : ""}`, []));
      setAdvances(await safe("/api/hr/advances", []));
      setFfList(await safe("/api/hr/ff-settlements", []));
    } else if (section === "leaves") {
      setLeaves(await safe("/api/ops/leaves", []));
    } else if (section === "documents") {
      setEmployees(await safe(`/api/hr/employees${uq ? "?" + uq : ""}`, []));
      setDocs(await safe("/api/hr/documents", []));
    } else if (section === "settings") {
      setSettings(await safe("/api/hr/settings", null));
    }
  }

  useEffect(() => { loadCurrent(); }, [section, effUnit, month, dateStr]);

  const unitToolbar = !unitScope && (
    <select className="input" style={{ width: "auto" }} value={unit} onChange={(e) => setUnit(e.target.value)}>
      {UNITS.map((u) => <option key={u} value={u}>{u === "All" ? "All Units" : u}</option>)}
    </select>
  );

  // ---- ACTIONS ----
  function openNewEmp() {
    setEditEmp(null);
    setEmpForm({
      full_name: "", employee_code: "", biometric_id: "", payroll_unit: unitScope || (effUnit !== "All" ? effUnit : "Hospital"),
      department: unitScope || "Nursing", designation: "Staff Nurse (Sister)", shift_name: "Morning", phone: "",
      bank_account_no: "", ifsc_code: "", pan_no: "", uan_no: "",
      base_salary_inr: 15000, hra_inr: 4000, allowance_inr: 2000,
      pf_applicable: true, esic_applicable: true, pt_applicable: true, tds_applicable: false,
      pf_rate_override: "", pt_amount_override_inr: "",
    });
    setEmpOpen(true);
  }

  function openEditEmp(emp) {
    setEditEmp(emp);
    setEmpForm({
      full_name: emp.full_name, employee_code: emp.employee_code, biometric_id: emp.biometric_id || "",
      payroll_unit: emp.payroll_unit, department: emp.department, designation: emp.designation,
      shift_name: emp.shift_name, phone: emp.phone || "", bank_account_no: emp.bank_account_no || "",
      ifsc_code: emp.ifsc_code || "", pan_no: emp.pan_no || "", uan_no: emp.uan_no || "",
      base_salary_inr: emp.base_salary_inr, hra_inr: emp.hra_inr, allowance_inr: emp.allowance_inr,
      pf_applicable: emp.pf_applicable, esic_applicable: emp.esic_applicable, pt_applicable: emp.pt_applicable,
      tds_applicable: emp.tds_applicable,
      pf_rate_override: emp.pf_rate_override ?? "",
      pt_amount_override_inr: emp.pt_amount_override_inr ?? "",
    });
    setEmpOpen(true);
  }

  async function saveEmployee(e) {
    e.preventDefault();
    const payload = {
      ...empForm,
      base_salary_inr: Number(empForm.base_salary_inr || 0),
      hra_inr: Number(empForm.hra_inr || 0),
      allowance_inr: Number(empForm.allowance_inr || 0),
      pf_rate_override: empForm.pf_rate_override === "" ? null : Number(empForm.pf_rate_override),
      pt_amount_override_inr: empForm.pt_amount_override_inr === "" ? null : Number(empForm.pt_amount_override_inr),
    };
    try {
      if (editEmp) {
        await request(`/api/hr/employees/${editEmp.id}`, { method: "PATCH", body: JSON.stringify(payload) });
        notify(`Updated ${empForm.full_name}`);
      } else {
        await request("/api/hr/employees", { method: "POST", body: JSON.stringify(payload) });
        notify(`Added ${empForm.full_name}${payload.payroll_unit === "Canteen" ? " (synced to Canteen)" : ""}`);
      }
      setEmpOpen(false);
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  function updateAttRow(idx, patch) {
    setAttendance((prev) => prev.map((row, i) => (i === idx ? { ...row, ...patch } : row)));
  }

  async function saveDailyAttendance() {
    try {
      const entries = attendance.map((a) => ({
        employee_id: a.employee_id,
        shift_name: a.shift_name,
        status: a.status,
        check_in_time: a.check_in_time || "",
        check_out_time: a.check_out_time || "",
        is_late: Boolean(a.is_late),
        is_night_shift: Boolean(a.is_night_shift),
        is_double_shift: Boolean(a.is_double_shift),
        overtime_hours: Number(a.overtime_hours || 0),
      }));
      const r = await request("/api/hr/attendance/bulk", { method: "POST", body: JSON.stringify({ date: dateStr, entries }) });
      notify(`Saved attendance for ${r.saved} staff${r.skipped_locked ? ` (${r.skipped_locked} locked skipped)` : ""}`);
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function importBioCSV(e) {
    e.preventDefault();
    try {
      const r = await request("/api/hr/attendance/import-biometric", { method: "POST", body: JSON.stringify({ csv: csvText }) });
      notify(`Imported ${r.imported} attendance row(s)${r.unmatched ? `, ${r.unmatched} unmatched ID(s)` : ""}`);
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function sendTestPunch() {
    try {
      const r = await request("/api/webhooks/biometric", {
        method: "POST",
        body: JSON.stringify({ tenant_slug: session.tenant_slug, device_sn: "ESSL-DEMO-01", biometric_id: "1007", punch_type: "IN" }),
      });
      notify(`Test punch received · ${r.employee_matched ? "Matched Sr. Snehal More" : "Unmatched"}`);
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function generatePayroll() {
    try {
      const r = await request("/api/hr/payroll/generate-bulk", { method: "POST", body: JSON.stringify({ month, unit: effUnit }) });
      notify(`Generated ${r.generated} salary slip(s) · Total Net ₹${Number(r.total_net_inr).toLocaleString("en-IN")}${r.skipped_locked ? ` (${r.skipped_locked} locked skipped)` : ""}`);
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function setSlipStatus(id, status) {
    try {
      await request(`/api/hr/payroll/${id}/status`, { method: "PATCH", body: JSON.stringify({ status }) });
      notify(`Salary slip marked ${status}${status !== "Draft" ? " & month locked" : ""}`);
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function doUnlock(e) {
    e.preventDefault();
    try {
      await request(`/api/hr/payroll/${unlockTarget.id}/unlock`, { method: "POST", body: JSON.stringify({ reason: unlockReason }) });
      notify(`Unlocked ${unlockTarget.employee_name}'s slip for correction`);
      setUnlockTarget(null);
      setUnlockReason("");
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function sendSlip(id) {
    try {
      await request(`/api/hr/payroll/${id}/send-slip`, { method: "POST" });
      notify("Salary slip queued for WhatsApp / Email delivery");
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function saveSettings(e) {
    e.preventDefault();
    try {
      await request("/api/hr/settings", { method: "PUT", body: JSON.stringify(settings) });
      notify("Payroll settings & formula rules saved");
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  async function decideLeave(id, status) {
    try {
      await request(`/api/ops/leaves/${id}`, { method: "PATCH", body: JSON.stringify({ status }) });
      notify(`Leave ${status}${status === "Approved" ? " & marked in attendance" : ""}`);
      loadCurrent();
    } catch (err) { notify(err.message); }
  }

  // ---- RENDER 10 DEDICATED PAGES ----
  if (section === "dashboard") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>HR & Payroll Overview</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>Live roster, daily attendance, expiring licenses, and payroll run status</div>
          </div>
          <div className="row">{unitToolbar}<input className="input" type="month" style={{ width: "auto" }} value={month} onChange={(e) => setMonth(e.target.value)} /></div>
        </div>
        <div className="grid grid-4">
          <KPI label="Total Active Staff" value={dash.headcount} sub="All synced departments" />
          <KPI label="Present Today" value={dash.present_today} sub={`${dash.absent_today} absent · ${dash.late_today} late`} />
          <KPI label="Pending Leaves" value={dash.open_leaves} sub={`${dash.expiring_docs} docs expiring soon`} />
          <KPI label={`Payroll (${month})`} value={`₹${Number(dash.payroll_net_inr || 0).toLocaleString("en-IN")}`} sub={`${dash.payroll_generated} slips · ${dash.payroll_locked} locked`} />
        </div>
        <div className="grid grid-2">
          <div className="card">
            <h4>Staff & Monthly Fixed Gross by Unit</h4>
            <table className="table mt-2">
              <thead><tr><th>Unit</th><th>Staff Count</th><th>Monthly Fixed Gross</th></tr></thead>
              <tbody>
                {(dash.by_unit || []).map((u) => (
                  <tr key={u.unit}>
                    <td><strong>{u.unit}</strong></td>
                    <td>{u.count}</td>
                    <td>₹{Number(u.monthly_gross_inr).toLocaleString("en-IN")}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="card">
            <h4>Payroll Mode (Admin Policy)</h4>
            {settings ? (
              <div className="grid mt-2" style={{ gap: 8 }}>
                <div className="between"><span>Canteen Unit</span><StatusBadge status={settings.canteen_mode === "separate" ? "Separate Payroll" : "Combined w/ Hospital"} /></div>
                <div className="between"><span>Pathology / Lab Unit</span><StatusBadge status={settings.pathology_mode === "separate" ? "Separate Payroll" : "Combined w/ Hospital"} /></div>
                <div className="between"><span>Medical Store / Pharmacy</span><StatusBadge status={settings.pharmacy_mode === "separate" ? "Separate Payroll" : "Combined w/ Hospital"} /></div>
                <div className="muted mt-2" style={{ fontSize: 12 }}>
                  Global Rules: PF {settings.pf_rate_pct}% · ESIC {settings.esic_rate_pct}% (≤ ₹{(settings.esic_gross_ceiling_paise / 100).toLocaleString("en-IN")}) · PT ₹{settings.pt_amount_paise / 100} · Night ₹{settings.night_allowance_paise / 100}/shift · Grace {settings.grace_minutes} min · Doctor TDS {settings.tds_doctor_pct}%
                </div>
              </div>
            ) : <div className="muted mt-2">Loading settings...</div>}
          </div>
        </div>
      </div>
    );
  }

  if (section === "employees") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>Staff Directory</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>Doctors, RMOs, Sisters, Brothers, OT, Pathology, Pharmacy, Canteen & Support staff</div>
          </div>
          <div className="row">
            <input className="input" style={{ width: 180 }} placeholder="Search name or code..." value={searchQ} onChange={(e) => setSearchQ(e.target.value)} onKeyDown={(e) => e.key === "Enter" && loadCurrent()} />
            {unitToolbar}
            <button className="btn" onClick={loadCurrent}>Filter</button>
            <button className="btn" onClick={() => downloadAuth("/api/hr/excel/employees.xlsx", "staff-directory.xlsx")}>⬇ Excel (.xlsx)</button>
            <button className="btn btn-primary" onClick={openNewEmp}>+ Add Employee</button>
          </div>
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead>
              <tr><th>Code</th><th>Bio ID</th><th>Name & Role</th><th>Unit / Dept</th><th>Shift</th><th>Fixed Gross</th><th>Statutory Rules</th><th>Action</th></tr>
            </thead>
            <tbody>
              {employees.map((emp) => (
                <tr key={emp.id}>
                  <td><strong>{emp.employee_code}</strong></td>
                  <td>{emp.biometric_id || "—"}</td>
                  <td><div><strong>{emp.full_name}</strong></div><div className="muted" style={{ fontSize: 11.5 }}>{emp.sub_role || emp.designation}</div></td>
                  <td><span className="badge badge-brand">{emp.payroll_unit}</span><div className="muted" style={{ fontSize: 11 }}>{emp.department}</div></td>
                  <td>{emp.shift_name}</td>
                  <td>₹{Number(emp.gross_inr).toLocaleString("en-IN")}</td>
                  <td style={{ fontSize: 11.5 }}>
                    {emp.pf_applicable ? `PF ${emp.pf_rate_override ?? "std"}%` : "PF Exempt"} · {emp.esic_applicable ? "ESIC" : "No ESIC"} · {emp.pt_applicable ? "PT" : "No PT"}{emp.tds_applicable ? " · TDS 10%" : ""}
                  </td>
                  <td><button className="btn" style={{ padding: "4px 10px", fontSize: 12 }} onClick={() => openEditEmp(emp)}>Edit</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {empOpen && (
          <Modal open={empOpen} title={editEmp ? `Edit ${editEmp.full_name}` : "Add New Staff Employee"} onClose={() => setEmpOpen(false)}>
            <form onSubmit={saveEmployee} className="grid" style={{ gap: 10 }}>
              <div className="grid grid-2">
                <Field label="Full Name"><input className="input" required value={empForm.full_name} onChange={(e) => setEmpForm({ ...empForm, full_name: e.target.value })} /></Field>
                <Field label="Biometric Machine ID"><input className="input" value={empForm.biometric_id} onChange={(e) => setEmpForm({ ...empForm, biometric_id: e.target.value })} placeholder="e.g. 1025" /></Field>
              </div>
              <div className="grid grid-3">
                <Field label="Payroll Unit">
                  <select className="input" value={empForm.payroll_unit} onChange={(e) => setEmpForm({ ...empForm, payroll_unit: e.target.value })}>
                    <option>Hospital</option><option>Canteen</option><option>Pathology</option><option>Pharmacy</option>
                  </select>
                </Field>
                <Field label="Department"><input className="input" value={empForm.department} onChange={(e) => setEmpForm({ ...empForm, department: e.target.value })} /></Field>
                <Field label="Shift">
                  <select className="input" value={empForm.shift_name} onChange={(e) => setEmpForm({ ...empForm, shift_name: e.target.value })}>
                    <option>Morning</option><option>Evening</option><option>Night</option><option>Rotating</option>
                  </select>
                </Field>
              </div>
              <div className="grid grid-2">
                <Field label="Designation"><input className="input" value={empForm.designation} onChange={(e) => setEmpForm({ ...empForm, designation: e.target.value })} /></Field>
                <Field label="Phone"><input className="input" value={empForm.phone} onChange={(e) => setEmpForm({ ...empForm, phone: e.target.value })} /></Field>
              </div>
              <div className="grid grid-3">
                <Field label="Basic Salary (₹)"><input className="input" type="number" value={empForm.base_salary_inr} onChange={(e) => setEmpForm({ ...empForm, base_salary_inr: e.target.value })} /></Field>
                <Field label="HRA (₹)"><input className="input" type="number" value={empForm.hra_inr} onChange={(e) => setEmpForm({ ...empForm, hra_inr: e.target.value })} /></Field>
                <Field label="Allowance (₹)"><input className="input" type="number" value={empForm.allowance_inr} onChange={(e) => setEmpForm({ ...empForm, allowance_inr: e.target.value })} /></Field>
              </div>
              <div className="grid grid-2">
                <Field label="Bank A/C No"><input className="input" value={empForm.bank_account_no} onChange={(e) => setEmpForm({ ...empForm, bank_account_no: e.target.value })} /></Field>
                <Field label="IFSC Code"><input className="input" value={empForm.ifsc_code} onChange={(e) => setEmpForm({ ...empForm, ifsc_code: e.target.value })} /></Field>
              </div>
              <div className="grid grid-2">
                <Field label="PAN"><input className="input" value={empForm.pan_no} onChange={(e) => setEmpForm({ ...empForm, pan_no: e.target.value })} /></Field>
                <Field label="UAN (EPFO)"><input className="input" value={empForm.uan_no} onChange={(e) => setEmpForm({ ...empForm, uan_no: e.target.value })} /></Field>
              </div>
              <div className="row" style={{ gap: 14, flexWrap: "wrap", fontSize: 13 }}>
                <label><input type="checkbox" checked={empForm.pf_applicable} onChange={(e) => setEmpForm({ ...empForm, pf_applicable: e.target.checked })} /> PF Deduct</label>
                <label><input type="checkbox" checked={empForm.esic_applicable} onChange={(e) => setEmpForm({ ...empForm, esic_applicable: e.target.checked })} /> ESIC Deduct</label>
                <label><input type="checkbox" checked={empForm.pt_applicable} onChange={(e) => setEmpForm({ ...empForm, pt_applicable: e.target.checked })} /> PT Deduct</label>
                <label><input type="checkbox" checked={empForm.tds_applicable} onChange={(e) => setEmpForm({ ...empForm, tds_applicable: e.target.checked })} /> TDS 10% (Doctor 194J)</label>
              </div>
              <div className="grid grid-2">
                <Field label="Custom PF % (blank = global)"><input className="input" type="number" step="0.1" value={empForm.pf_rate_override} onChange={(e) => setEmpForm({ ...empForm, pf_rate_override: e.target.value })} /></Field>
                <Field label="Custom PT ₹ (blank = global)"><input className="input" type="number" value={empForm.pt_amount_override_inr} onChange={(e) => setEmpForm({ ...empForm, pt_amount_override_inr: e.target.value })} /></Field>
              </div>
              <button className="btn btn-primary" type="submit">Save Employee</button>
            </form>
          </Modal>
        )}
      </div>
    );
  }

  if (section === "attendance") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>Daily Attendance Register</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>Mark shifts, night duty allowance, double-shift (16h), late flags & overtime</div>
          </div>
          <div className="row">
            <input className="input" type="date" style={{ width: "auto" }} value={dateStr} onChange={(e) => setDateStr(e.target.value)} />
            {unitToolbar}
            <button className="btn" onClick={() => setAttendance((prev) => prev.map((r) => (r.locked ? r : { ...r, status: "Present" })))}>Mark All Present</button>
            <button className="btn btn-primary" onClick={saveDailyAttendance}>Save Attendance</button>
          </div>
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Staff</th><th>Unit</th><th>Shift</th><th>Status</th><th>In / Out</th><th>Flags</th><th>OT Hrs</th><th>Source</th></tr></thead>
            <tbody>
              {attendance.map((row, idx) => (
                <tr key={row.employee_id}>
                  <td><strong>{row.full_name}</strong><div className="muted" style={{ fontSize: 11 }}>{row.employee_code} · {row.designation}</div></td>
                  <td>{row.payroll_unit}</td>
                  <td>
                    <select className="input" disabled={row.locked} style={{ padding: "4px 6px", fontSize: 12 }} value={row.shift_name} onChange={(e) => updateAttRow(idx, { shift_name: e.target.value, is_night_shift: e.target.value === "Night" })}>
                      <option>Morning</option><option>Evening</option><option>Night</option>
                    </select>
                  </td>
                  <td>
                    <select className="input" disabled={row.locked} style={{ padding: "4px 6px", fontSize: 12 }} value={row.status} onChange={(e) => updateAttRow(idx, { status: e.target.value })}>
                      <option>Present</option><option>Absent</option><option>HalfDay</option><option>Leave</option><option>WeekOff</option>
                    </select>
                  </td>
                  <td style={{ whiteSpace: "nowrap" }}>
                    <input className="input" disabled={row.locked} style={{ width: 66, padding: "4px", fontSize: 12 }} value={row.check_in_time} placeholder="09:00" onChange={(e) => updateAttRow(idx, { check_in_time: e.target.value })} />{" "}
                    <input className="input" disabled={row.locked} style={{ width: 66, padding: "4px", fontSize: 12 }} value={row.check_out_time} placeholder="17:00" onChange={(e) => updateAttRow(idx, { check_out_time: e.target.value })} />
                  </td>
                  <td style={{ fontSize: 11.5, whiteSpace: "nowrap" }}>
                    <label style={{ marginRight: 6 }}><input type="checkbox" disabled={row.locked} checked={Boolean(row.is_late)} onChange={(e) => updateAttRow(idx, { is_late: e.target.checked })} /> Late</label>
                    <label style={{ marginRight: 6 }}><input type="checkbox" disabled={row.locked} checked={Boolean(row.is_night_shift)} onChange={(e) => updateAttRow(idx, { is_night_shift: e.target.checked })} /> Night</label>
                    <label><input type="checkbox" disabled={row.locked} checked={Boolean(row.is_double_shift)} onChange={(e) => updateAttRow(idx, { is_double_shift: e.target.checked, overtime_hours: e.target.checked ? Math.max(8, Number(row.overtime_hours || 0)) : row.overtime_hours })} /> 2x Shift</label>
                  </td>
                  <td><input className="input" type="number" step="0.5" disabled={row.locked} style={{ width: 60, padding: "4px", fontSize: 12 }} value={row.overtime_hours} onChange={(e) => updateAttRow(idx, { overtime_hours: e.target.value })} /></td>
                  <td><StatusBadge status={row.locked ? "Locked" : row.source} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "biometric") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>Biometric Machines & Import</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>Connect eSSL, ZKTeco or BioMax attendance machines or import/export CSV logs</div>
          </div>
          <div className="row">
            <button className="btn" onClick={() => downloadAuth(`/api/hr/attendance/export.csv?month=${month}${effUnit !== "All" ? "&unit=" + effUnit : ""}`, `attendance-${month}.csv`)}>⬇ Export Attendance CSV</button>
            <button className="btn btn-primary" onClick={sendTestPunch}>Send Demo Device Punch</button>
          </div>
        </div>
        <div className="grid grid-2">
          <div className="card">
            <h4>Upload / Paste Biometric CSV</h4>
            <p className="muted" style={{ fontSize: 12, marginTop: 4 }}>Columns: <code>biometric_id,date,check_in,check_out,shift</code>. Short shifts (&lt;5h) become Half Day; extra hours become Overtime.</p>
            <form onSubmit={importBioCSV} className="grid mt-2" style={{ gap: 10 }}>
              <textarea className="input" rows={6} value={csvText} onChange={(e) => setCsvText(e.target.value)} style={{ fontFamily: "monospace", fontSize: 12 }} />
              <button className="btn btn-primary" type="submit">Import Biometric Logs</button>
            </form>
          </div>
          <div className="card">
            <h4>Live Device Webhook (eSSL / ZKTeco / BioMax)</h4>
            <div className="code-wrap mt-2">POST {window.location.origin}/api/webhooks/biometric</div>
            <div className="muted mt-2" style={{ fontSize: 12 }}>Send JSON containing <code>tenant_slug</code>, <code>device_sn</code>, <code>biometric_id</code>, <code>punch_type</code> (<code>IN</code> / <code>OUT</code>), and optional <code>punch_time</code>.</div>
            <h4 className="mt-3">Recent Punch Feed ({punches.length})</h4>
            <table className="table mt-1">
              <thead><tr><th>Bio ID</th><th>Staff</th><th>Device</th><th>Type</th></tr></thead>
              <tbody>
                {punches.slice(0, 8).map((p) => (
                  <tr key={p.id}><td>{p.biometric_id}</td><td>{p.employee_name}</td><td>{p.device_sn}</td><td><StatusBadge status={p.punch_type} /></td></tr>
                ))}
                {punches.length === 0 && <tr><td colSpan={4} className="muted">No punches received yet. Click "Send Demo Device Punch" or import CSV.</td></tr>}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    );
  }

  if (section === "monthly_grid") {
    const dayNums = Array.from({ length: grid.days_in_month || 30 }, (_, i) => i + 1);
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>Monthly Attendance Grid ({grid.month})</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>Legend: P = Present · A = Absent · H = Half Day · L = Leave · WO = Week Off · NS = Night · DS = Double Shift · * = Late</div>
          </div>
          <div className="row">
            <input className="input" type="month" style={{ width: "auto" }} value={month} onChange={(e) => setMonth(e.target.value)} />
            {unitToolbar}
            <button className="btn" onClick={() => downloadAuth(`/api/hr/excel/attendance.xlsx?month=${month}`, `attendance-${month}.xlsx`)}>⬇ Excel (.xlsx)</button>
            <button className="btn" onClick={() => downloadAuth(`/api/hr/attendance/export.csv?month=${month}${effUnit !== "All" ? "&unit=" + effUnit : ""}`, `attendance-${month}.csv`)}>⬇ CSV</button>
          </div>
        </div>
        <div className="card table-wrap">
          <table className="table sticky-col-table" style={{ fontSize: 11 }}>
            <thead>
              <tr>
                <th>Employee</th>
                {dayNums.map((d) => <th key={d} style={{ padding: "4px 3px", textAlign: "center" }}>{d}</th>)}
                <th>P</th><th>A</th><th>Late</th><th>NS</th><th>OT</th>
              </tr>
            </thead>
            <tbody>
              {(grid.employees || []).map((e) => (
                <tr key={e.employee_id}>
                  <td style={{ whiteSpace: "nowrap" }}><strong>{e.full_name}</strong><div className="muted">{e.employee_code}</div></td>
                  {dayNums.map((d) => {
                    const code = e.days?.[String(d)] || "·";
                    return <td key={d} style={{ textAlign: "center", padding: "3px 2px", fontWeight: code !== "·" ? 700 : 400 }}>{code}</td>;
                  })}
                  <td><strong>{e.present}</strong></td><td>{e.absent}</td><td>{e.late_count}</td><td>{e.night_shifts}</td><td>{e.overtime_hours}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "payroll") {
    const totalNet = payroll.reduce((s, r) => s + Number(r.net_inr || 0), 0);
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div>
            <h3>Monthly Payroll Run ({month})</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>Formula-driven gross, PF, ESIC, PT, Doctor 10% TDS (194J), Night/OT, Advance EMI, Lock & Slip PDF</div>
          </div>
          <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
            <button className="btn" title="Previous month" onClick={() => { const d = new Date(month + "-01"); d.setMonth(d.getMonth() - 1); setMonth(d.toISOString().slice(0, 7)); }}>◀</button>
            <input className="input" type="month" style={{ width: "auto" }} value={month} onChange={(e) => setMonth(e.target.value)} />
            <button className="btn" title="Next month" onClick={() => { const d = new Date(month + "-01"); d.setMonth(d.getMonth() + 1); setMonth(d.toISOString().slice(0, 7)); }}>▶</button>
            {unitToolbar}
            <button className="btn" onClick={() => downloadAuth(`/api/hr/excel/payroll.xlsx?month=${month}`, `payroll-${month}.xlsx`)}>⬇ Excel (.xlsx)</button>
            <button className="btn" onClick={() => downloadAuth(`/api/hr/payroll/export.csv?month=${month}${effUnit !== "All" ? "&unit=" + effUnit : ""}`, `bank-neft-${month}.csv`)}>⬇ NEFT CSV</button>
            <button className="btn btn-primary" onClick={generatePayroll}>Generate Bulk Payroll</button>
          </div>
        </div>
        <div className="grid grid-3">
          <KPI label="Salary Slips" value={payroll.length} sub={`${payroll.filter((p) => p.locked).length} finalized & locked`} />
          <KPI label="Total Net Payable" value={`₹${totalNet.toLocaleString("en-IN")}`} sub={effUnit} />
          <KPI label="PF / TDS Total" value={`₹${payroll.reduce((s, r) => s + Number(r.pf_inr || 0) + Number(r.tds_inr || 0), 0).toLocaleString("en-IN")}`} sub="Statutory deductions" />
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead>
              <tr><th>Staff</th><th>Days</th><th>Gross</th><th>Night/OT</th><th>PF / ESIC / PT</th><th>TDS / Adv</th><th>Net Pay</th><th>Status</th><th>Actions</th></tr>
            </thead>
            <tbody>
              {payroll.map((p) => (
                <tr key={p.id}>
                  <td><strong>{p.employee_name}</strong><div className="muted" style={{ fontSize: 11 }}>{p.payroll_unit} · {p.role_name}</div></td>
                  <td>{p.days_present}/{p.total_days}{p.late_deduct_days > 0 ? ` (-${p.late_deduct_days}L)` : ""}</td>
                  <td>₹{Number(p.gross_inr).toLocaleString("en-IN")}{p.doctor_share_inr > 0 ? <div className="muted" style={{ fontSize: 11 }}>+₹{p.doctor_share_inr} share</div> : null}</td>
                  <td style={{ fontSize: 11.5 }}>₹{p.night_allowance_inr} / ₹{p.overtime_inr}</td>
                  <td style={{ fontSize: 11.5 }}>₹{p.pf_inr} / ₹{p.esic_inr} / ₹{p.pt_inr}</td>
                  <td style={{ fontSize: 11.5 }}>₹{p.tds_inr} / ₹{p.advance_deduct_inr}</td>
                  <td><strong>₹{Number(p.net_inr).toLocaleString("en-IN")}</strong></td>
                  <td><StatusBadge status={p.locked ? `${p.status} 🔒` : p.status} /></td>
                  <td style={{ whiteSpace: "nowrap" }}>
                    <a className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} href={`/api/hr/payroll/${p.id}/slip-pdf`} target="_blank" rel="noreferrer">PDF</a>{" "}
                    <button className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={() => sendSlip(p.id)}>{p.slip_sent_at ? "Resend" : "Send"}</button>{" "}
                    {!p.locked && <button className="btn btn-primary" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={() => setSlipStatus(p.id, "Approved")}>Lock</button>}
                    {p.status === "Approved" && <button className="btn btn-primary" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={() => setSlipStatus(p.id, "Paid")}>Mark Paid</button>}
                    {p.locked && isAdmin && <button className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={() => setUnlockTarget(p)}>Unlock</button>}
                  </td>
                </tr>
              ))}
              {payroll.length === 0 && <tr><td colSpan={9} className="muted">No slips generated for {month} yet. Click "Generate Bulk Payroll".</td></tr>}
            </tbody>
          </table>
        </div>
        {unlockTarget && (
          <Modal open={Boolean(unlockTarget)} title={`Unlock Payroll: ${unlockTarget.employee_name}`} onClose={() => setUnlockTarget(null)}>
            <form onSubmit={doUnlock} className="grid" style={{ gap: 10 }}>
              <Field label="Reason for unlocking (saved for audit)"><input className="input" required value={unlockReason} onChange={(e) => setUnlockReason(e.target.value)} placeholder="e.g. Missing overtime entry correction" /></Field>
              <button className="btn btn-primary" type="submit">Unlock Month & Slip</button>
            </form>
          </Modal>
        )}
      </div>
    );
  }

  if (section === "advances") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div><h3>Advances, Loans & Bonus / F&F</h3><div className="muted" style={{ fontSize: 12.5 }}>Loan EMI auto-deducts in payroll; Diwali Bonus & Full-and-Final settlements</div></div>
          <div className="row">
            <button className="btn" onClick={() => setAdvOpen(true)}>+ Record Advance / Loan</button>
            <button className="btn btn-primary" onClick={() => setFfOpen(true)}>+ Bonus / F&F Settlement</button>
          </div>
        </div>
        <div className="grid grid-2">
          <div className="card table-wrap">
            <h4>Active Advances & Loan EMIs</h4>
            <table className="table mt-2">
              <thead><tr><th>Staff</th><th>Type</th><th>EMI/mo</th><th>Remaining</th><th>Status</th></tr></thead>
              <tbody>
                {advances.map((a) => (
                  <tr key={a.id}><td>{a.employee_name}</td><td>{a.kind}</td><td>₹{a.monthly_emi_inr}</td><td>₹{a.remaining_inr}</td><td><StatusBadge status={a.status} /></td></tr>
                ))}
                {advances.length === 0 && <tr><td colSpan={5} className="muted">No advances or loans recorded.</td></tr>}
              </tbody>
            </table>
          </div>
          <div className="card table-wrap">
            <h4>Bonuses, Gratuity & F&F Settlements</h4>
            <table className="table mt-2">
              <thead><tr><th>Staff</th><th>Type</th><th>Net Payout</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {ffList.map((f) => (
                  <tr key={f.id}>
                    <td>{f.employee_name}</td><td>{f.kind}</td><td>₹{f.net_inr}</td><td><StatusBadge status={f.status} /></td>
                    <td>{f.status === "Draft" && <button className="btn" style={{ padding: "3px 8px", fontSize: 11.5 }} onClick={async () => { await request(`/api/hr/ff-settlements/${f.id}`, { method: "PATCH", body: JSON.stringify({ status: "Approved" }) }); loadCurrent(); }}>Approve</button>}</td>
                  </tr>
                ))}
                {ffList.length === 0 && <tr><td colSpan={5} className="muted">No bonuses or F&F settlements yet.</td></tr>}
              </tbody>
            </table>
          </div>
        </div>
        {advOpen && (
          <Modal open={advOpen} title="Record Salary Advance or Loan" onClose={() => setAdvOpen(false)}>
            <form onSubmit={async (e) => { e.preventDefault(); await request("/api/hr/advances", { method: "POST", body: JSON.stringify({ ...advForm, employee_id: Number(advForm.employee_id), principal_inr: Number(advForm.principal_inr), monthly_emi_inr: Number(advForm.monthly_emi_inr) }) }); notify("Advance/loan saved"); setAdvOpen(false); loadCurrent(); }} className="grid" style={{ gap: 10 }}>
              <Field label="Employee"><select className="input" required value={advForm.employee_id} onChange={(e) => setAdvForm({ ...advForm, employee_id: e.target.value })}><option value="">Select staff...</option>{employees.map((em) => <option key={em.id} value={em.id}>{em.full_name} ({em.payroll_unit})</option>)}</select></Field>
              <Field label="Kind"><select className="input" value={advForm.kind} onChange={(e) => setAdvForm({ ...advForm, kind: e.target.value })}><option>Advance</option><option>Loan</option></select></Field>
              <div className="grid grid-2">
                <Field label="Total Amount (₹)"><input className="input" type="number" value={advForm.principal_inr} onChange={(e) => setAdvForm({ ...advForm, principal_inr: e.target.value })} /></Field>
                <Field label="Monthly EMI Deduction (₹)"><input className="input" type="number" value={advForm.monthly_emi_inr} onChange={(e) => setAdvForm({ ...advForm, monthly_emi_inr: e.target.value })} /></Field>
              </div>
              <Field label="Reason"><input className="input" value={advForm.reason} onChange={(e) => setAdvForm({ ...advForm, reason: e.target.value })} /></Field>
              <button className="btn btn-primary" type="submit">Save Advance</button>
            </form>
          </Modal>
        )}
        {ffOpen && (
          <Modal open={ffOpen} title="Bonus / Gratuity / Full-and-Final" onClose={() => setFfOpen(false)}>
            <form onSubmit={async (e) => { e.preventDefault(); await request("/api/hr/ff-settlements", { method: "POST", body: JSON.stringify({ ...ffForm, employee_id: Number(ffForm.employee_id), gross_inr: Number(ffForm.gross_inr), recovery_inr: Number(ffForm.recovery_inr) }) }); notify("Settlement saved"); setFfOpen(false); loadCurrent(); }} className="grid" style={{ gap: 10 }}>
              <Field label="Employee"><select className="input" required value={ffForm.employee_id} onChange={(e) => setFfForm({ ...ffForm, employee_id: e.target.value })}><option value="">Select staff...</option>{employees.map((em) => <option key={em.id} value={em.id}>{em.full_name} ({em.payroll_unit})</option>)}</select></Field>
              <Field label="Type"><select className="input" value={ffForm.kind} onChange={(e) => setFfForm({ ...ffForm, kind: e.target.value })}><option>Bonus</option><option>DiwaliBonus</option><option>Gratuity</option><option>LeaveEncashment</option><option>FullAndFinal</option></select></Field>
              <div className="grid grid-2">
                <Field label="Gross Amount (₹)"><input className="input" type="number" value={ffForm.gross_inr} onChange={(e) => setFfForm({ ...ffForm, gross_inr: e.target.value })} /></Field>
                <Field label="Recovery / Notice (₹)"><input className="input" type="number" value={ffForm.recovery_inr} onChange={(e) => setFfForm({ ...ffForm, recovery_inr: e.target.value })} /></Field>
              </div>
              <Field label="Notes"><input className="input" value={ffForm.notes} onChange={(e) => setFfForm({ ...ffForm, notes: e.target.value })} /></Field>
              <button className="btn btn-primary" type="submit">Save Settlement</button>
            </form>
          </Modal>
        )}
      </div>
    );
  }

  if (section === "leaves") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div><h3>Leave Requests & Approvals</h3><div className="muted" style={{ fontSize: 12.5 }}>Approving a leave automatically marks those dates as "Leave" in Daily Attendance</div></div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Employee</th><th>Type</th><th>Dates</th><th>Reason</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {leaves.map((l) => (
                <tr key={l.id}>
                  <td><strong>{l.employee_name}</strong></td><td>{l.leave_type}</td><td>{l.from_date} → {l.to_date}</td><td>{l.reason}</td><td><StatusBadge status={l.status} /></td>
                  <td>{l.status === "Pending" && (
                    <div className="row" style={{ gap: 6 }}>
                      <button className="btn btn-primary" style={{ padding: "3px 8px", fontSize: 12 }} onClick={() => decideLeave(l.id, "Approved")}>Approve</button>
                      <button className="btn" style={{ padding: "3px 8px", fontSize: 12 }} onClick={() => decideLeave(l.id, "Rejected")}>Reject</button>
                    </div>
                  )}</td>
                </tr>
              ))}
              {leaves.length === 0 && <tr><td colSpan={6} className="muted">No leave requests submitted yet.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    );
  }

  if (section === "documents") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="between">
          <div><h3>Staff Documents & Expiry Alerts</h3><div className="muted" style={{ fontSize: 12.5 }}>MNC/MMC registrations, Pharmacy licenses, Aadhaar, PAN, Police verification & Hep-B vaccination</div></div>
          <button className="btn btn-primary" onClick={() => setDocOpen(true)}>+ Add Document</button>
        </div>
        <div className="card table-wrap">
          <table className="table">
            <thead><tr><th>Employee</th><th>Unit</th><th>Document Type</th><th>Number</th><th>Expiry Date</th><th>Status</th></tr></thead>
            <tbody>
              {docs.map((d) => (
                <tr key={d.id}>
                  <td><strong>{d.employee_name}</strong></td><td>{d.payroll_unit}</td><td>{d.doc_type}</td><td>{d.doc_number}</td>
                  <td>{d.expiry_date || "—"} {d.expiring_soon && <span className="badge badge-warn">Expiring Soon</span>}</td>
                  <td><StatusBadge status={d.verified ? "Verified" : "Pending"} /></td>
                </tr>
              ))}
              {docs.length === 0 && <tr><td colSpan={6} className="muted">No employee documents tracked yet.</td></tr>}
            </tbody>
          </table>
        </div>
        {docOpen && (
          <Modal open={docOpen} title="Track Employee Document / License" onClose={() => setDocOpen(false)}>
            <form onSubmit={async (e) => { e.preventDefault(); await request("/api/hr/documents", { method: "POST", body: JSON.stringify({ ...docForm, employee_id: Number(docForm.employee_id) }) }); notify("Document added"); setDocOpen(false); loadCurrent(); }} className="grid" style={{ gap: 10 }}>
              <Field label="Employee"><select className="input" required value={docForm.employee_id} onChange={(e) => setDocForm({ ...docForm, employee_id: e.target.value })}><option value="">Select staff...</option>{employees.map((em) => <option key={em.id} value={em.id}>{em.full_name}</option>)}</select></Field>
              <Field label="Document Type"><select className="input" value={docForm.doc_type} onChange={(e) => setDocForm({ ...docForm, doc_type: e.target.value })}><option>MNC_Reg</option><option>MMC_Reg</option><option>PharmacyLicense</option><option>Aadhaar</option><option>PAN</option><option>PoliceVerification</option><option>HepBVaccine</option><option>Contract</option></select></Field>
              <div className="grid grid-2">
                <Field label="Registration / ID No"><input className="input" value={docForm.doc_number} onChange={(e) => setDocForm({ ...docForm, doc_number: e.target.value })} /></Field>
                <Field label="Expiry Date"><input className="input" type="date" value={docForm.expiry_date} onChange={(e) => setDocForm({ ...docForm, expiry_date: e.target.value })} /></Field>
              </div>
              <button className="btn btn-primary" type="submit">Save Document</button>
            </form>
          </Modal>
        )}
      </div>
    );
  }

  // section === "settings" (Statutory Exports & Separate vs Combined Rules)
  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="between">
        <div><h3>Statutory Exports & Payroll Rules</h3><div className="muted" style={{ fontSize: 12.5 }}>Download government compliance files and configure Separate vs. Combined unit payrolls</div></div>
        <input className="input" type="month" style={{ width: "auto" }} value={month} onChange={(e) => setMonth(e.target.value)} />
      </div>
      <div className="card">
        <h4>Government Compliance & Bank Exports ({month})</h4>
        <div className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
          <button className="btn btn-primary" onClick={() => downloadAuth(`/api/hr/statutory/pf-ecr.txt?month=${month}`, `pf-ecr-${month}.txt`)}>⬇ PF ECR (.txt)</button>
          <button className="btn btn-primary" onClick={() => downloadAuth(`/api/hr/statutory/esic.csv?month=${month}`, `esic-${month}.csv`)}>⬇ ESIC Monthly CSV</button>
          <button className="btn btn-primary" onClick={() => downloadAuth(`/api/hr/statutory/pt-form3.csv?month=${month}`, `pt-form3-${month}.csv`)}>⬇ Maharashtra PT Form III</button>
          <button className="btn" onClick={() => downloadAuth(`/api/hr/statutory/form16.csv?year=${month.slice(0, 4)}`, `form16-${month.slice(0, 4)}.csv`)}>⬇ Form 16 Summary CSV</button>
          <button className="btn" onClick={() => downloadAuth(`/api/hr/payroll/export.csv?month=${month}`, `bank-neft-${month}.csv`)}>⬇ Bank NEFT CSV</button>
        </div>
      </div>
      {settings && (
        <form onSubmit={saveSettings} className="card grid" style={{ gap: 14 }}>
          <h4>Separate vs. Combined Unit Payroll Modes</h4>
          <div className="grid grid-3">
            <Field label="Canteen Staff Payroll">
              <select className="input" value={settings.canteen_mode} onChange={(e) => setSettings({ ...settings, canteen_mode: e.target.value })}>
                <option value="separate">Separate (managed inside Canteen)</option>
                <option value="combined">Combined (inside Main Hospital HR)</option>
              </select>
            </Field>
            <Field label="Pathology / Lab Staff Payroll">
              <select className="input" value={settings.pathology_mode} onChange={(e) => setSettings({ ...settings, pathology_mode: e.target.value })}>
                <option value="separate">Separate (managed inside Lab)</option>
                <option value="combined">Combined (inside Main Hospital HR)</option>
              </select>
            </Field>
            <Field label="Medical Store / Pharmacy Payroll">
              <select className="input" value={settings.pharmacy_mode} onChange={(e) => setSettings({ ...settings, pharmacy_mode: e.target.value })}>
                <option value="separate">Separate (managed inside Pharmacy)</option>
                <option value="combined">Combined (inside Main Hospital HR)</option>
              </select>
            </Field>
          </div>
          <h4 className="mt-2">Global Statutory Formula Defaults</h4>
          <div className="grid grid-4">
            <Field label="PF Rate (%)"><input className="input" type="number" step="0.1" value={settings.pf_rate_pct} onChange={(e) => setSettings({ ...settings, pf_rate_pct: Number(e.target.value) })} /></Field>
            <Field label="ESIC Rate (%)"><input className="input" type="number" step="0.01" value={settings.esic_rate_pct} onChange={(e) => setSettings({ ...settings, esic_rate_pct: Number(e.target.value) })} /></Field>
            <Field label="ESIC Ceiling (₹)"><input className="input" type="number" value={settings.esic_gross_ceiling_paise / 100} onChange={(e) => setSettings({ ...settings, esic_gross_ceiling_paise: Number(e.target.value) * 100 })} /></Field>
            <Field label="Maharashtra PT (₹)"><input className="input" type="number" value={settings.pt_amount_paise / 100} onChange={(e) => setSettings({ ...settings, pt_amount_paise: Number(e.target.value) * 100 })} /></Field>
            <Field label="OT Multiplier"><input className="input" type="number" step="0.1" value={settings.ot_multiplier} onChange={(e) => setSettings({ ...settings, ot_multiplier: Number(e.target.value) })} /></Field>
            <Field label="Grace Period (mins)"><input className="input" type="number" value={settings.grace_minutes} onChange={(e) => setSettings({ ...settings, grace_minutes: Number(e.target.value) })} /></Field>
            <Field label="Late Marks / ½ Day"><input className="input" type="number" value={settings.late_marks_per_half_day} onChange={(e) => setSettings({ ...settings, late_marks_per_half_day: Number(e.target.value) })} /></Field>
            <Field label="Night Duty Allowance (₹)"><input className="input" type="number" value={settings.night_allowance_paise / 100} onChange={(e) => setSettings({ ...settings, night_allowance_paise: Number(e.target.value) * 100 })} /></Field>
            <Field label="Doctor TDS 194J (%)"><input className="input" type="number" step="0.5" value={settings.tds_doctor_pct} onChange={(e) => setSettings({ ...settings, tds_doctor_pct: Number(e.target.value) })} /></Field>
          </div>
          <div><button className="btn btn-primary" type="submit">Save Payroll Settings</button></div>
        </form>
      )}
    </div>
  );
}
