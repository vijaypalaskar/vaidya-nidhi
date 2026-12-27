import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field, StatusBadge } from "../../components/ui.jsx";

export function SuperAdminPage({ tenants, onRefresh, notify }) {
  const [form, setForm] = useState({ slug: "", name: "", custom_domain: "", abdm_hip_id: "", razorpay_account_id: "", plan: "Pro", tenant_type: "hospital", drug_license_no: "" });
  const [mig, setMig] = useState({ source_system: "Palash", tenant_slug: "endoworld", dry_run: true });
  const [migFile, setMigFile] = useState(null);
  const [migResult, setMigResult] = useState(null);

  async function onboard(e) {
    e.preventDefault();
    try {
      await request("/api/tenants", { method: "POST", body: JSON.stringify(form) });
      notify(`Tenant ${form.name} onboarded!`);
      setForm({ slug: "", name: "", custom_domain: "", abdm_hip_id: "", razorpay_account_id: "", plan: "Pro", tenant_type: "hospital", drug_license_no: "" });
      onRefresh();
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
        notify(`${data.dry_run ? "Dry-run" : "Imported"}: ${data.imported} imported, ${data.parsed_rows} parsed, ${data.skipped} skipped`);
        return;
      }
      const res = await request("/api/tenants/migrate-legacy", { method: "POST", body: JSON.stringify(mig) });
      notify(res.message);
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid grid-2">
      <div className="card">
        <h3>1-Click Hospital Onboarding</h3>
        <form onSubmit={onboard} className="grid mt-2" style={{ gap: 10 }}>
          <Field label="Tenant Slug"><input className="input" required placeholder="e.g. apexhospital" value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} /></Field>
          <Field label="Hospital Name"><input className="input" required placeholder="Apex Multispecialty Hospital" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></Field>
          <Field label="Custom Domain"><input className="input" placeholder="apexhospital.com" value={form.custom_domain} onChange={(e) => setForm({ ...form, custom_domain: e.target.value })} /></Field>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="ABDM HIP_ID"><input className="input" placeholder="IN271000XXXX" value={form.abdm_hip_id} onChange={(e) => setForm({ ...form, abdm_hip_id: e.target.value })} /></Field>
            <Field label="Razorpay Route Account"><input className="input" placeholder="acc_..." value={form.razorpay_account_id} onChange={(e) => setForm({ ...form, razorpay_account_id: e.target.value })} /></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 10 }}>
            <Field label="Tenant Mode">
              <select className="input" value={form.tenant_type} onChange={(e) => setForm({ ...form, tenant_type: e.target.value })}>
                <option value="hospital">Hospital</option>
                <option value="pharmacy_partner">Pharmacy Partner (External Medical Store)</option>
                <option value="lab_partner">Lab Partner (Diagnostic Center)</option>
              </select>
            </Field>
            <Field label="Drug License No (for Pharmacy Partner)">
              <input className="input" placeholder="MH-CSN-20B-XXXXX" value={form.drug_license_no} onChange={(e) => setForm({ ...form, drug_license_no: e.target.value })} />
            </Field>
          </div>
          <Field label="Plan"><select className="input" value={form.plan} onChange={(e) => setForm({ ...form, plan: e.target.value })}><option>Starter</option><option>Pro</option><option>Enterprise</option></select></Field>
          <button className="btn btn-primary" type="submit">Provision Tenant & RLS Scope</button>
        </form>
      </div>

      <div className="grid" style={{ gap: 16 }}>
        <div className="card">
          <h3>Active Hospital Tenants ({tenants.length})</h3>
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Hospital</th><th>Domain</th><th>HIP ID</th><th>Plan</th><th>Status</th></tr></thead>
              <tbody>{tenants.map((t) => <tr key={t.id}><td><strong>{t.name}</strong><div className="muted" style={{ fontSize: 11 }}>{t.slug}</div></td><td>{t.custom_domain}</td><td>{t.abdm_hip_id}</td><td>{t.plan}</td><td><StatusBadge status={t.status} /></td></tr>)}</tbody>
            </table>
          </div>
        </div>
        <div className="card">
          <h3>Palash / Legacy SQL Data Migrator</h3>
          <form onSubmit={runMigrator} className="grid mt-2" style={{ gap: 10 }}>
            <div className="grid grid-2" style={{ gap: 10 }}>
              <Field label="Source"><select className="input" value={mig.source_system} onChange={(e) => setMig({ ...mig, source_system: e.target.value })}><option>Palash</option><option>LegacySQL</option><option>CSV</option></select></Field>
              <Field label="Target Tenant"><input className="input" value={mig.tenant_slug} onChange={(e) => setMig({ ...mig, tenant_slug: e.target.value })} /></Field>
            </div>
            <Field label="CSV or SQL Dump File (FullName,Phone,Age,Gender,UHID)">
              <input className="input" type="file" accept=".csv,.sql" onChange={(e) => setMigFile(e.target.files?.[0] || null)} />
            </Field>
            <label className="row"><input type="checkbox" checked={mig.dry_run} onChange={(e) => setMig({ ...mig, dry_run: e.target.checked })} /> Dry-run validation before import</label>
            <button className="btn btn-primary" type="submit">{migFile ? (mig.dry_run ? "Validate Dump (Dry Run)" : "Import Patients Now") : "Queue Migration Job"}</button>
            {migResult && (
              <div className="muted" style={{ fontSize: 12 }}>
                Last run ({migResult.source_system} → {migResult.tenant_slug}): <strong>{migResult.parsed_rows}</strong> parsed · <strong>{migResult.imported}</strong> imported · <strong>{migResult.skipped}</strong> skipped
              </div>
            )}
          </form>
        </div>
      </div>
    </div>
  );
}
