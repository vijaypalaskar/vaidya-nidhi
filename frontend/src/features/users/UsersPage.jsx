import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";
import { CsvExportButton } from "../../components/CsvTools.jsx";

const ALL_ROLES = [
  "HospitalAdmin", "Doctor", "Nurse", "Reception", "Pharmacist",
  "LabTech", "Radiologist", "Billing", "HR", "ReferringGP",
  "Security", "Housekeeping", "CanteenStaff", "Phlebotomist",
  "Patient", "Family", "SuperAdmin",
];

export function UsersPage({ users, session, onRefresh, notify }) {
  const [query, setQuery] = useState("");
  const [roleFilter, setRoleFilter] = useState("");
  const [createOpen, setCreateOpen] = useState(false);
  const [editTarget, setEditTarget] = useState(null);
  const [form, setForm] = useState({ username: "", full_name: "", email: "", phone: "", password: "", role: "Doctor", department: "", specialization: "" });
  const [editForm, setEditForm] = useState({ full_name: "", role: "", department: "", specialization: "", phone: "", email: "", active: true, new_password: "" });

  const allowedCreateRoles = session.role === "SuperAdmin" ? ALL_ROLES : ALL_ROLES.filter((r) => r !== "SuperAdmin");

  const filtered = users.filter((u) => {
    if (roleFilter && u.role !== roleFilter) return false;
    if (query.trim()) {
      const q = query.trim().toLowerCase();
      return (u.full_name || "").toLowerCase().includes(q) || (u.username || "").toLowerCase().includes(q) || (u.department || "").toLowerCase().includes(q);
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

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-3">
        <KPI label="Total Accounts" value={users.length} sub="Current hospital tenant" />
        <KPI label="Active Users" value={activeCount} sub={`${users.length - activeCount} inactive`} />
        <KPI label="Roles Assigned" value={`${distinctRoles} / 17`} sub="Role-based access active" />
      </div>

      <div className="card">
        <div className="between">
          <div className="row" style={{ flex: 1 }}>
            <input className="input" style={{ maxWidth: 260 }} placeholder="Search name, username, dept..." value={query} onChange={(e) => setQuery(e.target.value)} />
            <select className="input" style={{ maxWidth: 190 }} value={roleFilter} onChange={(e) => setRoleFilter(e.target.value)}>
              <option value="">All Roles</option>
              {ALL_ROLES.map((r) => <option key={r} value={r}>{r}</option>)}
            </select>
          </div>
          <div className="row">
            <CsvExportButton href="/api/users/export.csv" label="Export CSV" />
            <button className="btn btn-primary" onClick={() => setCreateOpen(true)}>+ Add User</button>
          </div>
        </div>

        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>User</th><th>Role</th><th>Department</th><th>Contact</th><th>Status</th><th>Actions</th></tr></thead>
            <tbody>
              {filtered.map((u) => (
                <tr key={u.id}>
                  <td><strong>{u.full_name}</strong><div className="muted" style={{ fontSize: 11 }}>{u.username}</div></td>
                  <td><span className="badge badge-brand">{u.role}</span></td>
                  <td>{u.department || "-"}{u.specialization ? <div className="muted" style={{ fontSize: 11 }}>{u.specialization}</div> : null}</td>
                  <td style={{ fontSize: 12 }}>{u.phone || "-"}<div className="muted" style={{ fontSize: 11 }}>{u.email}</div></td>
                  <td><StatusBadge status={u.active ? "Active" : "Suspended"} /></td>
                  <td>
                    <div className="row">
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
            <Field label="Specialization"><input className="input" value={form.specialization} onChange={(e) => setForm({ ...form, specialization: e.target.value })} /></Field>
          </div>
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
            <Field label="Specialization"><input className="input" value={editForm.specialization} onChange={(e) => setEditForm({ ...editForm, specialization: e.target.value })} /></Field>
          </div>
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
