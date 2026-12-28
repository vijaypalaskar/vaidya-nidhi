import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

export function SuperAdminPage({ tenants, onRefresh, notify }) {
  const [overview, setOverview] = useState({ total_hospitals: 0, total_patients: 0, total_users: 0, total_mrr_inr: 0, subscriptions: [] });
  const [editSub, setEditSub] = useState(null);
  const [form, setForm] = useState({ slug: "", name: "", custom_domain: "", abdm_hip_id: "", razorpay_account_id: "", plan: "Pro", tenant_type: "hospital", drug_license_no: "" });
  const [mig, setMig] = useState({ source_system: "Palash", tenant_slug: "endoworld", dry_run: true });
  const [migFile, setMigFile] = useState(null);
  const [migResult, setMigResult] = useState(null);

  async function loadOverview() {
    request("/api/superadmin/overview").then(setOverview).catch(() => {});
  }
  useEffect(() => { loadOverview(); }, [tenants.length]);

  async function onboard(e) {
    e.preventDefault();
    try {
      await request("/api/tenants", { method: "POST", body: JSON.stringify(form) });
      notify(`Tenant ${form.name} onboarded!`);
      setForm({ slug: "", name: "", custom_domain: "", abdm_hip_id: "", razorpay_account_id: "", plan: "Pro", tenant_type: "hospital", drug_license_no: "" });
      onRefresh();
      loadOverview();
    } catch (err) { notify(err.message); }
  }

  async function saveSub(e) {
    e.preventDefault();
    try {
      await request(`/api/superadmin/subscriptions/${editSub.tenant_id}`, {
        method: "PUT",
        body: JSON.stringify({
          plan_name: editSub.plan_name, mrr_inr: Number(editSub.mrr_inr),
          max_beds: Number(editSub.max_beds), max_users: Number(editSub.max_users),
          ai_monthly_quota: Number(editSub.ai_monthly_quota),
          feature_flags: editSub.feature_flags || { canteen: true, blood_bank: true, biometric: true, whatsapp_bot: true, kiosk: true },
        }),
      });
      notify(`Subscription updated for ${editSub.name}`);
      setEditSub(null);
      loadOverview();
    } catch (err) { notify(err.message); }
  }

  async function runMigrator(e) {
    e.preventDefault();
    try {
      if (migFile) {
        const fd = new FormData();
        fd.append("file", migFile);
        fd.append("source_system", mig.source_system);
        fd.append("tenant_slug", mig.tenant_slug);
        fd.append("dry_run", String(mig.dry_run));
        const resp = await fetch("/api/tenants/migrate-legacy/upload", { method: "POST", body: fd, credentials: "include" });
        const data = await resp.json();
        if (!resp.ok) throw new Error(data.error || "Migration failed");
        setMigResult(data);
        notify(`${data.dry_run ? "Dry-run" : "Imported"}: ${data.imported} imported, ${data.parsed_rows} parsed`);
        return;
      }
      const res = await request("/api/tenants/migrate-legacy", { method: "POST", body: JSON.stringify(mig) });
      notify(res.message);
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-4">
        <KPI label="Active Hospitals" value={overview.total_hospitals || tenants.length} sub="Strict RLS isolated" />
        <KPI label="Monthly SaaS MRR" value={`₹${Number(overview.total_mrr_inr || 0).toLocaleString("en-IN")}`} sub="Recurring subscriptions" />
        <KPI label="Total Patients" value={overview.total_patients || 0} sub="Across all tenants" />
        <KPI label="Total Staff Logins" value={overview.total_users || 0} sub="5 SaaS sub-roles enabled" />
      </div>

      <div className="card" style={{ padding: 0, overflow: "hidden" }}>
        <div style={{ padding: "14px 18px", borderBottom: "1px solid var(--border)" }} className="between">
          <div>
            <h3>SaaS Subscriptions, Quotas & Feature Flags</h3>
            <div className="muted">Manage plan limits, AI token quotas & renewal dates per hospital</div>
          </div>
        </div>
        <div className="table-wrap">
          <table>
            <thead><tr><th>Hospital</th><th>Plan</th><th>MRR ₹</th><th>Patients / Users</th><th>Bed / User Cap</th><th>AI Quota</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {(overview.subscriptions || []).map((s) => (
                <tr key={s.tenant_id}>
                  <td><strong>{s.name}</strong><div className="muted" style={{ fontSize: 11 }}>{s.slug}</div></td>
                  <td><span className="badge badge-brand">{s.plan_name}</span></td>
                  <td><strong>₹{Number(s.mrr_inr).toLocaleString("en-IN")}</strong></td>
                  <td>{s.patients} / {s.users}</td>
                  <td>{s.max_beds} / {s.max_users}</td>
                  <td>{s.ai_monthly_quota}/mo</td>
                  <td><StatusBadge status={s.status} /></td>
                  <td><button className="btn" style={{ padding: "4px 10px", fontSize: 12 }} onClick={() => setEditSub({ ...s })}>Manage Plan</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="grid grid-2" style={{ gap: 16 }}>
        <div className="card">
          <h3>1-Click Hospital Onboarding</h3>
          <form onSubmit={onboard} className="grid mt-2" style={{ gap: 10 }}>
            <div className="grid grid-2">
              <Field label="Tenant Slug"><input className="input" required placeholder="e.g. apexhospital" value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} /></Field>
              <Field label="Hospital Name"><input className="input" required placeholder="Apex Hospital" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></Field>
            </div>
            <div className="grid grid-2">
              <Field label="Custom Domain"><input className="input" placeholder="apexhospital.com" value={form.custom_domain} onChange={(e) => setForm({ ...form, custom_domain: e.target.value })} /></Field>
              <Field label="ABDM HIP_ID"><input className="input" placeholder="IN271000XXXX" value={form.abdm_hip_id} onChange={(e) => setForm({ ...form, abdm_hip_id: e.target.value })} /></Field>
            </div>
            <div className="grid grid-2">
              <Field label="Tenant Mode">
                <select className="input" value={form.tenant_type} onChange={(e) => setForm({ ...form, tenant_type: e.target.value })}>
                  <option value="hospital">Hospital</option>
                  <option value="pharmacy_partner">Pharmacy Partner</option>
                  <option value="lab_partner">Lab Partner</option>
                </select>
              </Field>
              <Field label="Plan"><select className="input" value={form.plan} onChange={(e) => setForm({ ...form, plan: e.target.value })}><option>Starter</option><option>Pro</option><option>Enterprise</option></select></Field>
            </div>
            <button className="btn btn-primary" type="submit">Provision Tenant & RLS Scope</button>
          </form>
        </div>

        <div className="card">
          <h3>Palash / Akhil / Legacy SQL Data Migrator</h3>
          <form onSubmit={runMigrator} className="grid mt-2" style={{ gap: 10 }}>
            <div className="grid grid-2">
              <Field label="Source"><select className="input" value={mig.source_system} onChange={(e) => setMig({ ...mig, source_system: e.target.value })}><option>Palash</option><option>AkhilMiracle</option><option>LegacySQL</option><option>CSV</option></select></Field>
              <Field label="Target Tenant"><input className="input" value={mig.tenant_slug} onChange={(e) => setMig({ ...mig, tenant_slug: e.target.value })} /></Field>
            </div>
            <Field label="CSV or SQL Dump File"><input className="input" type="file" accept=".csv,.sql" onChange={(e) => setMigFile(e.target.files?.[0] || null)} /></Field>
            <label className="row"><input type="checkbox" checked={mig.dry_run} onChange={(e) => setMig({ ...mig, dry_run: e.target.checked })} /> Dry-run validation before import</label>
            <button className="btn btn-primary" type="submit">{migFile ? (mig.dry_run ? "Validate Dump" : "Import Patients Now") : "Queue Migration Job"}</button>
            {migResult && <div className="muted" style={{ fontSize: 12 }}>Last run: <strong>{migResult.parsed_rows}</strong> parsed · <strong>{migResult.imported}</strong> imported</div>}
          </form>
        </div>
      </div>

      <Modal open={Boolean(editSub)} title={`Manage Plan: ${editSub?.name || ""}`} onClose={() => setEditSub(null)}>
        {editSub && (
          <form onSubmit={saveSub} className="grid" style={{ gap: 10 }}>
            <div className="grid grid-2">
              <Field label="Plan"><select className="input" value={editSub.plan_name} onChange={(e) => setEditSub({ ...editSub, plan_name: e.target.value })}><option>Starter</option><option>Pro</option><option>Enterprise</option></select></Field>
              <Field label="Monthly MRR (₹)"><input className="input" type="number" value={editSub.mrr_inr} onChange={(e) => setEditSub({ ...editSub, mrr_inr: e.target.value })} /></Field>
            </div>
            <div className="grid grid-3">
              <Field label="Max Beds"><input className="input" type="number" value={editSub.max_beds} onChange={(e) => setEditSub({ ...editSub, max_beds: e.target.value })} /></Field>
              <Field label="Max Users"><input className="input" type="number" value={editSub.max_users} onChange={(e) => setEditSub({ ...editSub, max_users: e.target.value })} /></Field>
              <Field label="AI Quota/mo"><input className="input" type="number" value={editSub.ai_monthly_quota} onChange={(e) => setEditSub({ ...editSub, ai_monthly_quota: e.target.value })} /></Field>
            </div>
            <button className="btn btn-primary" type="submit">Save Subscription</button>
          </form>
        )}
      </Modal>
    </div>
  );
}
