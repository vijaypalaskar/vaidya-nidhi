import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";
import { CsvExportButton } from "../../components/CsvTools.jsx";

const ALL_ROLES = [
  "SuperAdmin", "HospitalAdmin", "MedicalSuperintendent",
  "Doctor", "AssistantDoctor", "Anesthetist", "Nurse", "NursingHead",
  "Dietitian", "Physiotherapist", "Reception", "Pharmacist", "StoreManager",
  "LabTech", "Radiologist", "Billing", "Cashier", "TPADesk", "Accountant",
  "MRD", "BiomedicalEngineer", "HR", "ReferringGP",
  "Security", "Housekeeping", "CanteenStaff", "Phlebotomist", "AmbulanceDriver",
  "Patient", "Family",
];

const PERM_KEYS = ["opd", "ipd", "ot_lis", "pharmacy", "billing", "hospitalops", "vendors", "compliance", "users", "reports_export"];

const SUB_ROLE_PRESETS = {
  SuperAdmin: ["Platform Owner", "Onboarding Engineer", "Support & Success Exec", "SaaS Finance & Billing", "Security & Audit Officer"],
  HospitalAdmin: ["Hospital Admin / Director", "Branch Operations Manager", "Quality Manager (NABH)", "IT Support / System Admin"],
  MedicalSuperintendent: ["Medical Superintendent", "Blood Bank Officer (BTO)", "PRO / Camp Coordinator"],
  Doctor: ["Senior Consultant", "Visiting Consultant", "Embryologist (IVF)", "Casualty Medical Officer (CMO)"],
  AssistantDoctor: ["Resident Doctor (RMO)", "Junior Intern / Fellow"],
  Anesthetist: ["Chief Anesthetist", "OT Anesthetist"],
  Nurse: ["ICU Staff Nurse (Sister/Brother)", "OT Scrub / Circulating Nurse", "General Ward Nurse", "Casualty / ER Nurse", "Infection Control Nurse (ICN)", "Dialysis / CathLab Technician"],
  NursingHead: ["Nursing Superintendent (Matron)", "ICU In-Charge Sister", "OT In-Charge Sister", "Ward In-Charge Sister", "CSSD Supervisor"],
  Physiotherapist: ["Physiotherapist", "Speech / Occupational Therapist", "Psychologist / Counsellor", "Optometrist / Audiologist"],
  LabTech: ["Chief Pathologist (MD)", "Microbiologist", "Biochemist", "Senior Lab Tech", "Junior Lab Tech", "Histopath / Cytology Tech", "Lab Reception / Accessioning", "Report Dispatch & B2B"],
  Radiologist: ["Chief Radiologist (MD)", "Sonologist (PCPNDT)", "CT / MRI Technologist", "X-Ray Technician", "Radiology Dispatch"],
  Phlebotomist: ["In-House Phlebotomist", "Home Collection Runner"],
  Pharmacist: ["Chief Pharmacist", "OPD Dispensing Pharmacist", "IPD / Ward Pharmacist", "OT / ICU Pharmacist", "Pharmacy Billing / Counter", "GRN / Purchase Receiver", "Medicine Delivery Runner", "Pharmacy Helper"],
  StoreManager: ["Central Store Manager", "Store Keeper", "Purchase Officer (RFQ/PO)"],
  CanteenStaff: ["Canteen Manager", "Diet Supervisor", "Head Cook / Chef", "Assistant Cook", "Tea & Snacks Maker", "Kitchen Helper / Prep", "Ward Tray Runner", "Canteen Counter Cashier"],
  Dietitian: ["Clinical Dietitian", "Nutritionist"],
  Reception: ["Front Office Manager", "Reception Executive", "IPD Admission Desk", "Discharge Coordinator", "Ward Clerk / Secretary"],
  Billing: ["Billing Executive", "Medical Social Worker (MSW)"],
  Cashier: ["Cashier (Shift Drawer)"],
  TPADesk: ["TPA / Cashless Desk", "MJPJAY / PMJAY Coordinator"],
  Accountant: ["Chief Accountant", "Accounts Assistant (Tally/Zoho)"],
  HR: ["HR Manager", "HR Payroll Executive"],
  BiomedicalEngineer: ["Biomedical Engineer", "Maintenance / MGPS / HVAC Engineer", "Electrician / Plumber"],
  Security: ["Security Supervisor", "Main Gate Guard", "Night Patrol Guard"],
  Housekeeping: ["Housekeeping Supervisor", "Ward Boy / Ayah", "ICU Cleaner", "Laundry Supervisor", "BMW Waste Officer", "Porter (Wheelchair/Stretcher)", "Mortuary Attendant"],
  AmbulanceDriver: ["Ambulance Driver", "EMT Paramedic"],
};

export function UsersPage({ users, tenants = [], session, onRefresh, onImpersonate, notify }) {
  const [tab, setTab] = useState("users");
  const [rolePerms, setRolePerms] = useState([]);
  const [permLoaded, setPermLoaded] = useState(false);
  const [query, setQuery] = useState("");
  const [roleFilter, setRoleFilter] = useState("");
  const [tenantFilter, setTenantFilter] = useState("all");
  const [createOpen, setCreateOpen] = useState(false);
  const [editTarget, setEditTarget] = useState(null);
  const [form, setForm] = useState({ username: "", full_name: "", email: "", phone: "", password: "", role: "Doctor", sub_role: "", department: "", specialization: "" });
  const [editForm, setEditForm] = useState({ full_name: "", role: "", sub_role: "", department: "", specialization: "", phone: "", email: "", active: true, new_password: "" });

  const isSuper = session.role === "SuperAdmin";
  const canLoginAs = ["SuperAdmin", "HospitalAdmin", "MedicalSuperintendent"].includes(session.role);
  const allowedCreateRoles = isSuper
    ? ALL_ROLES
    : session.role === "Pharmacist" || session.role === "StoreManager"
      ? ["Pharmacist", "StoreManager"]
      : session.role === "CanteenStaff"
        ? ["CanteenStaff", "Dietitian"]
        : session.role === "LabTech" || session.role === "Radiologist"
          ? ["LabTech", "Radiologist", "Phlebotomist"]
          : ALL_ROLES.filter((r) => r !== "SuperAdmin");

  const filtered = users.filter((u) => {
    if (isSuper && tenantFilter !== "all" && u.tenant_slug !== tenantFilter) return false;
    if (roleFilter && u.role !== roleFilter) return false;
    if (query.trim()) {
      const q = query.trim().toLowerCase();
      return (u.full_name || "").toLowerCase().includes(q) || (u.username || "").toLowerCase().includes(q) || (u.department || "").toLowerCase().includes(q) || (u.tenant_name || "").toLowerCase().includes(q);
    }
    return true;
  });

  async function handleCreate(e) {
    e.preventDefault();
    try {
      await request("/api/users", { method: "POST", body: JSON.stringify(form) });
      notify(`Created user ${form.username} (${form.role})`);
      setCreateOpen(false);
      setForm({ username: "", full_name: "", email: "", phone: "", password: "", role: "Doctor", department: "", specialization: "" });
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  function openEdit(u) {
    setEditTarget(u);
    setEditForm({
      full_name: u.full_name || "",
      role: u.role || "Doctor",
      sub_role: u.sub_role || "",
      department: u.department || "",
      specialization: u.specialization || "",
      phone: u.phone || "",
      email: u.email || "",
      active: Boolean(u.active),
      new_password: "",
    });
  }

  async function handleUpdate(e) {
    e.preventDefault();
    if (!editTarget) return;
    try {
      await request(`/api/users/${editTarget.id}`, {
        method: "PATCH",
        body: JSON.stringify(editForm),
      });
      notify(`Updated ${editTarget.username}`);
      setEditTarget(null);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  async function toggleActive(u) {
    try {
      await request(`/api/users/${u.id}`, {
        method: "PATCH",
        body: JSON.stringify({ active: !u.active }),
      });
      notify(`${u.username} ${!u.active ? "activated" : "deactivated (sessions revoked)"}`);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  const activeCount = users.filter((u) => u.active).length;
  const distinctRoles = new Set(users.map((u) => u.role)).size;

  async function loadPerms() {
    try {
      const data = await request("/api/roles/permissions");
      setRolePerms(data);
      setPermLoaded(true);
    } catch (err) { notify(err.message); }
  }

  async function togglePerm(role, key, curPerms) {
    const next = { ...curPerms, [key]: !curPerms[key] };
    try {
      await request(`/api/roles/permissions/${role}`, {
        method: "PUT",
        body: JSON.stringify({ permissions: next }),
      });
      notify(`Updated ${role} permission: ${key}`);
      loadPerms();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-3">
        <KPI label="Total Accounts" value={users.length} sub="Current hospital tenant" />
        <KPI label="Active Users" value={activeCount} sub={`${users.length - activeCount} inactive`} />
        <KPI label="Staff Roles" value={`${distinctRoles} / 30`} sub="Hospital departments active" />
      </div>

      <div className="card">
        <div className="row mb-2" style={{ marginBottom: 12 }}>
          <button className={`btn ${tab === "users" ? "btn-primary" : ""}`} onClick={() => setTab("users")}>Staff Accounts ({users.length})</button>
          <button className={`btn ${tab === "matrix" ? "btn-primary" : ""}`} onClick={() => { setTab("matrix"); if (!permLoaded) loadPerms(); }}>Access Rights by Role</button>
        </div>

        {tab === "matrix" && (
          <div className="table-wrap">
            <div className="muted" style={{ fontSize: 12, marginBottom: 8 }}>
              ✓ <strong>Checked</strong> = allowed (click to customize per hospital).
            </div>
            <table className="sticky-col-table">
              <thead>
                <tr>
                  <th>Role</th>
                  {PERM_KEYS.map((k) => <th key={k} style={{ fontSize: 11, textTransform: "capitalize" }}>{k.replaceAll("_", " ")}</th>)}
                </tr>
              </thead>
              <tbody>
                {ALL_ROLES.filter((r) => r !== "SuperAdmin").map((role) => {
                  const row = rolePerms.find((p) => p.role === role);
                  const cur = row ? (typeof row.permissions === "string" ? JSON.parse(row.permissions || "{}") : (row.permissions || {})) : {};
                  const defs = row?.defaults || {};
                  return (
                    <tr key={role}>
                      <td><strong>{role}</strong></td>
                      {PERM_KEYS.map((k) => {
                        const effective = Object.prototype.hasOwnProperty.call(cur, k) ? Boolean(cur[k]) : Boolean(defs[k]);
                        const isCustom = Object.prototype.hasOwnProperty.call(cur, k);
                        return (
                          <td key={k} style={{ textAlign: "center" }}>
                            <input
                              type="checkbox"
                              title={isCustom ? "Custom override" : "Built-in default"}
                              style={{ accentColor: isCustom ? "#0F766E" : "#94A3B8" }}
                              checked={effective}
                              onChange={() => togglePerm(role, k, { ...defs, ...cur })}
                            />
                          </td>
                        );
                      })}
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}

        {tab === "users" && (
          <>
        <div className="between">
          <div className="row" style={{ flex: 1 }}>
            <input className="input" style={{ flex: "1 1 180px", maxWidth: "100%", minWidth: 0 }} placeholder="Search name, username, dept..." value={query} onChange={(e) => setQuery(e.target.value)} />
            {isSuper && (
              <select className="input" style={{ flex: "1 1 150px", maxWidth: "100%", minWidth: 0 }} value={tenantFilter} onChange={(e) => setTenantFilter(e.target.value)}>
                <option value="all">All Hospitals</option>
                <option value="platform">Platform</option>
                {tenants.map((t) => <option key={t.id} value={t.slug}>{t.name}</option>)}
              </select>
            )}
            <select className="input" style={{ flex: "1 1 140px", maxWidth: "100%", minWidth: 0 }} value={roleFilter} onChange={(e) => setRoleFilter(e.target.value)}>
              <option value="">All Roles</option>
              {allowedCreateRoles.map((r) => <option key={r} value={r}>{r}</option>)}
            </select>
          </div>
          <div className="row">
            <CsvExportButton href="/api/users/export.csv" label="Export CSV" />
            <button className="btn btn-primary" onClick={() => setCreateOpen(true)}>+ Add User</button>
          </div>
        </div>

        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>User</th>{isSuper && <th>Hospital</th>}<th>Role</th><th>Department</th><th>Contact</th><th>Status</th><th>Actions</th></tr></thead>
            <tbody>
              {filtered.map((u) => (
                <tr key={`${u.tenant_id || ""}-${u.id}`}>
                  <td><strong>{u.full_name}</strong><div className="muted" style={{ fontSize: 11 }}>{u.username}</div></td>
                  {isSuper && <td style={{ fontSize: 12 }}><strong>{u.tenant_name || u.tenant_slug}</strong></td>}
                  <td><span className="badge badge-brand">{u.role}</span>{u.sub_role && <div className="muted" style={{ fontSize: 11 }}>{u.sub_role}</div>}</td>
                  <td>{u.department || "-"}{u.specialization ? <div className="muted" style={{ fontSize: 11 }}>{u.specialization}</div> : null}</td>
                  <td style={{ fontSize: 12 }}>{u.phone || "-"}<div className="muted" style={{ fontSize: 11 }}>{u.email}</div></td>
                  <td><StatusBadge status={u.active ? "Active" : "Suspended"} /></td>
                  <td>
                    <div className="row">
                      {canLoginAs && u.active && u.username !== session.username && onImpersonate && (isSuper || u.role !== "SuperAdmin") && (
                        <button className="btn btn-primary" style={{ padding: "5px 9px", fontSize: 11.5 }} onClick={() => onImpersonate(u)}>🔑 Login As</button>
                      )}
                      <button className="btn" onClick={() => openEdit(u)}>Edit</button>
                      <button className={`btn ${u.active ? "btn-danger" : "btn-primary"}`} onClick={() => toggleActive(u)}>
                        {u.active ? "Deactivate" : "Activate"}
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
          </>
        )}
      </div>

      <Modal open={createOpen} title="Create Staff / Portal User" onClose={() => setCreateOpen(false)}>
        <form onSubmit={handleCreate} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Username"><input className="input" required value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} placeholder="dr.patil" /></Field>
            <Field label="Role"><select className="input" value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}>{allowedCreateRoles.map((r) => <option key={r} value={r}>{r}</option>)}</select></Field>
          </div>
          <Field label="Full Name"><input className="input" required value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Phone"><input className="input" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} /></Field>
            <Field label="Email"><input className="input" type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Department"><input className="input" value={form.department} onChange={(e) => setForm({ ...form, department: e.target.value })} /></Field>
            <Field label="Sub-Role">
              <input className="input" list="subrole-list-new" value={form.sub_role} onChange={(e) => setForm({ ...form, sub_role: e.target.value })} placeholder="e.g. Head Cook / Platform Owner" />
              <datalist id="subrole-list-new">{(SUB_ROLE_PRESETS[form.role] || []).map((s) => <option key={s} value={s} />)}</datalist>
            </Field>
          </div>
          <Field label="Specialization"><input className="input" value={form.specialization} onChange={(e) => setForm({ ...form, specialization: e.target.value })} /></Field>
          <Field label="Initial Password (min 8 chars)"><input className="input" type="password" required minLength={8} value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} /></Field>
          <button className="btn btn-primary" type="submit">Create Account</button>
        </form>
      </Modal>

      <Modal open={Boolean(editTarget)} title={`Edit User: ${editTarget?.username || ""}`} onClose={() => setEditTarget(null)}>
        <form onSubmit={handleUpdate} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Full Name"><input className="input" required value={editForm.full_name} onChange={(e) => setEditForm({ ...editForm, full_name: e.target.value })} /></Field>
            <Field label="Role"><select className="input" value={editForm.role} onChange={(e) => setEditForm({ ...editForm, role: e.target.value })}>{allowedCreateRoles.map((r) => <option key={r} value={r}>{r}</option>)}</select></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Department"><input className="input" value={editForm.department} onChange={(e) => setEditForm({ ...editForm, department: e.target.value })} /></Field>
            <Field label="Sub-Role">
              <input className="input" list="subrole-list-edit" value={editForm.sub_role} onChange={(e) => setEditForm({ ...editForm, sub_role: e.target.value })} placeholder="e.g. ICU Sister / Support Exec" />
              <datalist id="subrole-list-edit">{(SUB_ROLE_PRESETS[editForm.role] || []).map((s) => <option key={s} value={s} />)}</datalist>
            </Field>
          </div>
          <Field label="Specialization"><input className="input" value={editForm.specialization} onChange={(e) => setEditForm({ ...editForm, specialization: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Phone"><input className="input" value={editForm.phone} onChange={(e) => setEditForm({ ...editForm, phone: e.target.value })} /></Field>
            <Field label="Email"><input className="input" type="email" value={editForm.email} onChange={(e) => setEditForm({ ...editForm, email: e.target.value })} /></Field>
          </div>
          <Field label="Reset Password (leave blank to keep current)"><input className="input" type="password" minLength={8} placeholder="Min 8 chars..." value={editForm.new_password} onChange={(e) => setEditForm({ ...editForm, new_password: e.target.value })} /></Field>
          <label className="row"><input type="checkbox" checked={editForm.active} onChange={(e) => setEditForm({ ...editForm, active: e.target.checked })} /> Active account</label>
          <button className="btn btn-primary" type="submit">Save Changes</button>
        </form>
      </Modal>
    </div>
  );
}
