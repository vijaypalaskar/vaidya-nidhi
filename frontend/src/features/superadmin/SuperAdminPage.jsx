import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

export function SuperAdminPage({ tenants, initialTab = "", onRefresh, notify }) {
  const [tab, setTab] = useState(initialTab || "subs");
  const [overview, setOverview] = useState({ total_hospitals: 0, total_patients: 0, total_users: 0, total_mrr_inr: 0, onetime_tenants: 0, total_onetime_inr: 0, total_amc_inr: 0, lease_tenants: 0, total_lease_mrr_inr: 0, total_deposits_inr: 0, subscriptions: [] });
  useEffect(() => { if (initialTab) setTab(initialTab); }, [initialTab]);
  const [specReqs, setSpecReqs] = useState([]);
  const [plans, setPlans] = useState([]);
  const [payments, setPayments] = useState([]);
  const [editPlan, setEditPlan] = useState(null);
  const [editSub, setEditSub] = useState(null);
  const [paidReq, setPaidReq] = useState(null);
  const [paidAmt, setPaidAmt] = useState("1500");
  const [health, setHealth] = useState(null);
  const [bc, setBc] = useState({ title: "", body: "", priority: "Urgent", target_slug: "all" });
  const [form, setForm] = useState({ slug: "", name: "", custom_domain: "", abdm_hip_id: "", razorpay_account_id: "", plan: "Pro", tenant_type: "hospital", drug_license_no: "" });
  const [mig, setMig] = useState({ source_system: "Palash", tenant_slug: "endoworld", dry_run: true });
  const [migFile, setMigFile] = useState(null);
  const [migResult, setMigResult] = useState(null);

  async function loadOverview() {
    const [ov, rq, pl, pm, hl] = await Promise.all([
      request("/api/superadmin/overview").catch(() => ({ total_hospitals: 0, total_patients: 0, total_users: 0, total_mrr_inr: 0, subscriptions: [] })),
      request("/api/specialties/requests").catch(() => []),
      request("/api/plans/catalog").catch(() => []),
      request("/api/superadmin/subscription-payments").catch(() => []),
      request("/api/healthz?details=1").catch(() => null),
    ]);
    setOverview(ov);
    setSpecReqs(Array.isArray(rq) ? rq : []);
    setPlans(Array.isArray(pl) ? pl : []);
    setPayments(Array.isArray(pm) ? pm : []);
    setHealth(hl);
  }
  useEffect(() => { loadOverview(); }, [tenants.length]);

  async function decideSpec(reqItem, status, billingMode = "Free", amountINR = 0) {
    try {
      await request(`/api/specialties/requests/${reqItem.id}`, {
        method: "PATCH",
        body: JSON.stringify({
          status,
          billing_mode: billingMode,
          amount_inr: Number(amountINR || 0),
          admin_note: status === "Approved"
            ? (billingMode === "Paid" ? `Approved as Paid Add-On (₹${amountINR})` : "Approved Free by SuperAdmin")
            : "Please upgrade plan",
        }),
      });
      notify(`${reqItem.pack_key} ${status} (${billingMode}) for ${reqItem.hospital_name}`);
      setPaidReq(null);
      loadOverview();
    } catch (err) { notify(err.message); }
  }

  async function toggleTenantStatus(sub) {
    const next = sub.status === "Suspended" ? "Active" : "Suspended";
    try {
      await request(`/api/superadmin/tenants/${sub.tenant_id}/status`, {
        method: "POST",
        body: JSON.stringify({ status: next }),
      });
      notify(`${sub.name} marked ${next}`);
      loadOverview();
      if (onRefresh) onRefresh();
    } catch (err) { notify(err.message); }
  }

  async function sendBroadcast(e) {
    e.preventDefault();
    try {
      const res = await request("/api/superadmin/broadcast", {
        method: "POST",
        body: JSON.stringify(bc),
      });
      notify(`Broadcast sent to ${res.sent_hospitals} hospital(s)!`);
      setBc({ title: "", body: "", priority: "Urgent", target_slug: "all" });
    } catch (err) { notify(err.message); }
  }

  async function savePlanCatalog(e) {
    e.preventDefault();
    try {
      await request(`/api/superadmin/plans/${editPlan.plan_key}`, {
        method: "PUT",
        body: JSON.stringify({
          display_name: editPlan.display_name,
          tagline: editPlan.tagline,
          monthly_inr: Number(editPlan.monthly_inr),
          annual_inr: Number(editPlan.annual_inr),
          max_beds: Number(editPlan.max_beds),
          max_users: Number(editPlan.max_users),
          max_specialties: Number(editPlan.max_specialties),
          ai_monthly_quota: Number(editPlan.ai_monthly_quota),
        }),
      });
      notify(`Updated ${editPlan.plan_key} plan defaults`);
      setEditPlan(null);
      loadOverview();
    } catch (err) { notify(err.message); }
  }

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
          plan_name: editSub.plan_name,
          license_type: editSub.license_type || "Subscription",
          mrr_inr: Number(editSub.mrr_inr || 0),
          one_time_fee_inr: Number(editSub.one_time_fee_inr || 0),
          amc_annual_inr: Number(editSub.amc_annual_inr || 0),
          amc_valid_until: editSub.amc_valid_until || "",
          lease_monthly_inr: Number(editSub.lease_monthly_inr || 0),
          lease_deposit_inr: Number(editSub.lease_deposit_inr || 0),
          lease_start_date: editSub.lease_start_date || "",
          lease_end_date: editSub.lease_end_date || "",
          lease_lockin_months: Number(editSub.lease_lockin_months || 12),
          lease_note: editSub.lease_note || "",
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
        <KPI label="Active Tenants" value={overview.total_hospitals || tenants.length} sub={`${overview.total_patients || 0} patients · ${overview.total_users || 0} logins`} />
        <KPI label="SaaS MRR" value={`₹${Number(overview.total_mrr_inr || 0).toLocaleString("en-IN")}`} sub="Recurring SaaS only" />
        <KPI label="One-Time + AMC" value={`${overview.onetime_tenants || 0} tenants`} sub={`₹${Number(overview.total_onetime_inr || 0).toLocaleString("en-IN")} · AMC ₹${Number(overview.total_amc_inr || 0).toLocaleString("en-IN")}/yr`} />
        <KPI label="Lease / Rent" value={`${overview.lease_tenants || 0} tenants`} sub={`₹${Number(overview.total_lease_mrr_inr || 0).toLocaleString("en-IN")}/mo · Dep ₹${Number(overview.total_deposits_inr || 0).toLocaleString("en-IN")}`} />
      </div>

      <div className="row" style={{ gap: 6 }}>
        <button type="button" className={`btn ${tab === "subs" ? "btn-primary" : ""}`} onClick={() => setTab("subs")}>Hospitals & Subscriptions</button>
        <button type="button" className={`btn ${tab === "requests" ? "btn-primary" : ""}`} onClick={() => setTab("requests")}>
          Specialty Requests ({specReqs.filter((r) => r.status === "Pending").length})
        </button>
        <button type="button" className={`btn ${tab === "plans" ? "btn-primary" : ""}`} onClick={() => setTab("plans")}>Edit Plan Catalog</button>
        <button type="button" className={`btn ${tab === "payments" ? "btn-primary" : ""}`} onClick={() => setTab("payments")}>Upgrade Payments ({payments.length})</button>
        <button type="button" className={`btn ${tab === "health" ? "btn-primary" : ""}`} onClick={() => setTab("health")}>System Health & Broadcast</button>
      </div>

      {tab === "health" && (
        <div className="grid grid-2" style={{ gap: 16 }}>
          <div className="card">
            <h3>Platform Infrastructure Health</h3>
            <div className="grid grid-2 mt-2" style={{ gap: 10 }}>
              <KPI label="PostgreSQL DB" value={health?.database || "—"} sub={health?.strict_rls ? "Strict RLS Active" : "Check RLS"} />
              <KPI label="Redis Queue" value={health?.redis || "—"} sub="Pub/Sub & Counters" />
              <KPI label="Orthanc DICOM" value={health?.orthanc ? "Online" : "Offline"} sub="RIS-PACS Viewer" />
              <KPI label="FCM Push" value={health?.fcm ? "Ready" : "Off"} sub="Mobile Notifications" />
            </div>
            {health?.workers && (
              <div className="muted mt-2" style={{ fontSize: 12 }}>
                Reminders Worker last tick: <strong>{health.workers.reminders}</strong>
              </div>
            )}
          </div>
          <div className="card">
            <h3>Broadcast Announcement to Hospitals</h3>
            <form onSubmit={sendBroadcast} className="grid mt-2" style={{ gap: 10 }}>
              <div className="grid grid-2">
                <Field label="Target">
                  <select className="input" value={bc.target_slug} onChange={(e) => setBc({ ...bc, target_slug: e.target.value })}>
                    <option value="all">All Active Hospitals</option>
                    {tenants.map((t) => <option key={t.id} value={t.slug}>{t.name}</option>)}
                  </select>
                </Field>
                <Field label="Priority">
                  <select className="input" value={bc.priority} onChange={(e) => setBc({ ...bc, priority: e.target.value })}>
                    <option>Normal</option><option>Urgent</option><option>Critical</option>
                  </select>
                </Field>
              </div>
              <Field label="Title"><input className="input" required placeholder="e.g. Scheduled Maintenance / New Feature" value={bc.title} onChange={(e) => setBc({ ...bc, title: e.target.value })} /></Field>
              <Field label="Message"><textarea className="input" rows={3} required placeholder="Write notice for all hospital staff..." value={bc.body} onChange={(e) => setBc({ ...bc, body: e.target.value })} /></Field>
              <button type="submit" className="btn btn-primary">📢 Send Broadcast Notice</button>
            </form>
          </div>
        </div>
      )}

      {tab === "requests" && (
        <div className="card table-wrap">
          <h3>Hospital Specialty Pack Requests</h3>
          <table className="mt-2">
            <thead><tr><th>Hospital</th><th>Pack</th><th>Requested By</th><th>Reason</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {specReqs.map((r) => (
                <tr key={r.id}>
                  <td><strong>{r.hospital_name}</strong><div className="muted" style={{ fontSize: 11 }}>{r.tenant_slug}</div></td>
                  <td><span className="badge badge-brand">{r.pack_key}</span></td>
                  <td>{r.requested_by}</td>
                  <td>{r.reason || "—"}</td>
                  <td><StatusBadge status={r.status} /></td>
                  <td>
                    {r.status === "Pending" ? (
                      <div className="row">
                        <button type="button" className="btn btn-primary" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => decideSpec(r, "Approved", "Free", 0)}>Approve Free</button>
                        <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => { setPaidReq(r); setPaidAmt("1500"); }}>Approve Paid ₹</button>
                        <button type="button" className="btn btn-danger" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => decideSpec(r, "Rejected", "Free", 0)}>Reject</button>
                      </div>
                    ) : (
                      <span className="muted" style={{ fontSize: 11.5 }}>
                        {r.billing_mode === "Paid" ? `Paid ₹${r.amount_inr} (${r.payment_status})` : r.billing_mode} · {r.decided_by || "Done"}
                      </span>
                    )}
                  </td>
                </tr>
              ))}
              {specReqs.length === 0 && <tr><td colSpan={6} className="muted">No specialty requests yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "plans" && (
        <div className="grid grid-3" style={{ gap: 14 }}>
          {plans.map((p) => (
            <div key={p.plan_key} className="card">
              <div className="between"><strong>{p.display_name}</strong><span className="badge badge-brand">{p.plan_key}</span></div>
              <div className="muted" style={{ fontSize: 12 }}>{p.tagline}</div>
              <div style={{ fontSize: 22, fontWeight: 800, marginTop: 8 }}>₹{Number(p.monthly_inr).toLocaleString("en-IN")}/mo</div>
              <div className="muted" style={{ fontSize: 11.5 }}>Annual: ₹{Number(p.annual_inr).toLocaleString("en-IN")}/yr</div>
              <div className="grid mt-2" style={{ gap: 4, fontSize: 12 }}>
                <span>Beds Cap: {p.max_beds >= 9000 ? "Unlimited" : p.max_beds}</span>
                <span>Staff Users Cap: {p.max_users >= 9000 ? "Unlimited" : p.max_users}</span>
                <span>Specialty Packs: {p.max_specialties}</span>
                <span>AI Quota: {p.ai_monthly_quota}/mo</span>
              </div>
              <button type="button" className="btn btn-primary mt-2" style={{ width: "100%" }} onClick={() => setEditPlan({ ...p })}>Edit {p.display_name}</button>
            </div>
          ))}
        </div>
      )}

      {tab === "payments" && (
        <div className="card table-wrap">
          <h3>SaaS Plan Upgrade Payments</h3>
          <table className="mt-2">
            <thead><tr><th>Hospital</th><th>Plan</th><th>Cycle</th><th>Amount ₹</th><th>Payment ID</th><th>Mode</th><th>Status</th></tr></thead>
            <tbody>
              {payments.map((pm) => (
                <tr key={pm.id}>
                  <td><strong>{pm.hospital_name}</strong></td>
                  <td><span className="badge badge-brand">{pm.plan_key}</span></td>
                  <td>{pm.billing_cycle}</td>
                  <td>₹{Number(pm.amount_inr).toLocaleString("en-IN")}</td>
                  <td style={{ fontSize: 11.5 }}>{pm.payment_id || "—"}</td>
                  <td>{pm.payment_mode}</td>
                  <td><StatusBadge status={pm.status} /></td>
                </tr>
              ))}
              {payments.length === 0 && <tr><td colSpan={7} className="muted">No upgrade payments yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "subs" && (
      <>
      <div className="card" style={{ padding: 0, overflow: "hidden" }}>
        <div style={{ padding: "14px 18px", borderBottom: "1px solid var(--border)" }} className="between">
          <div>
            <h3>SaaS Subscriptions, Quotas & Feature Flags</h3>
            <div className="muted">Manage plan limits, AI token quotas & renewal dates per hospital</div>
          </div>
        </div>
        <div className="table-wrap">
          <table>
            <thead><tr><th>Tenant</th><th>Type</th><th>Plan & Billing</th><th>Fee / AMC</th><th>Patients / Users</th><th>Bed / User Cap</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {(overview.subscriptions || []).map((s) => (
                <tr key={s.tenant_id}>
                  <td><strong>{s.name}</strong><div className="muted" style={{ fontSize: 11 }}>{s.slug}</div></td>
                  <td><span className="badge">{s.tenant_type === "pharmacy_partner" ? "Pharmacy" : s.tenant_type === "lab_partner" ? "Lab" : "Hospital"}</span></td>
                  <td>
                    <div className="row" style={{ gap: 4 }}>
                      <span className="badge badge-brand">{s.plan_name}</span>
                      <span className={`badge ${s.license_type === "OneTime" ? "badge-ok" : s.license_type === "Lease" ? "badge-warn" : ""}`}>
                        {s.license_type === "OneTime" ? "One-Time" : s.license_type === "Lease" ? "Lease" : "SaaS"}
                      </span>
                    </div>
                  </td>
                  <td>
                    {s.license_type === "OneTime" ? (
                      <div style={{ fontSize: 12 }}>
                        <strong>₹{Number(s.one_time_fee_inr || 0).toLocaleString("en-IN")}</strong>
                        <div className="muted" style={{ fontSize: 10.5 }}>AMC ₹{Number(s.amc_annual_inr || 0).toLocaleString("en-IN")}/yr{s.amc_valid_until ? ` · ${s.amc_valid_until}` : ""}</div>
                      </div>
                    ) : s.license_type === "Lease" ? (
                      <div style={{ fontSize: 12 }}>
                        <strong>₹{Number(s.lease_monthly_inr || 0).toLocaleString("en-IN")}/mo</strong>
                        <div className="muted" style={{ fontSize: 10.5 }}>Dep ₹{Number(s.lease_deposit_inr || 0).toLocaleString("en-IN")}{s.lease_end_date ? ` · till ${s.lease_end_date}` : ""}</div>
                      </div>
                    ) : (
                      <strong>₹{Number(s.mrr_inr).toLocaleString("en-IN")}/mo</strong>
                    )}
                  </td>
                  <td>{s.patients} / {s.users}</td>
                  <td>{s.max_beds} / {s.max_users}</td>
                  <td><StatusBadge status={s.status} /></td>
                  <td>
                    <div className="row">
                      <button className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => setEditSub({ ...s, license_type: s.license_type || "Subscription" })}>Manage Plan</button>
                      <button className={`btn ${s.status === "Suspended" ? "btn-primary" : "btn-danger"}`} style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => toggleTenantStatus(s)}>
                        {s.status === "Suspended" ? "Activate" : "Suspend"}
                      </button>
                    </div>
                  </td>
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
              <Field label="Plan"><select className="input" value={form.plan} onChange={(e) => setForm({ ...form, plan: e.target.value })}><option>Starter</option><option>Pro</option><option>Enterprise</option><option>PharmacyLite</option><option>PharmacyPro</option></select></Field>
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
      </>
      )}

      <Modal open={Boolean(editSub)} title={`Manage Plan: ${editSub?.name || ""}`} onClose={() => setEditSub(null)}>
        {editSub && (
          <form onSubmit={saveSub} className="grid" style={{ gap: 10 }}>
            <div className="grid grid-2">
              <Field label="License Type">
                <select className="input" value={editSub.license_type || "Subscription"} onChange={(e) => setEditSub({ ...editSub, license_type: e.target.value })}>
                  <option value="Subscription">Monthly / Annual SaaS Subscription</option>
                  <option value="OneTime">One-Time Perpetual License + AMC</option>
                  <option value="Lease">Lease / Rent Agreement</option>
                </select>
              </Field>
              <Field label="Plan">
                <select className="input" value={editSub.plan_name} onChange={(e) => setEditSub({ ...editSub, plan_name: e.target.value })}>
                  <option>Starter</option><option>Pro</option><option>Enterprise</option><option>PharmacyLite</option><option>PharmacyPro</option>
                </select>
              </Field>
            </div>
            {editSub.license_type === "OneTime" ? (
              <div className="grid grid-3">
                <Field label="One-Time Fee (₹)"><input className="input" type="number" value={editSub.one_time_fee_inr || 0} onChange={(e) => setEditSub({ ...editSub, one_time_fee_inr: e.target.value })} /></Field>
                <Field label="Annual AMC (₹/yr)"><input className="input" type="number" value={editSub.amc_annual_inr || 0} onChange={(e) => setEditSub({ ...editSub, amc_annual_inr: e.target.value })} /></Field>
                <Field label="AMC Valid Until"><input className="input" type="date" value={editSub.amc_valid_until || ""} onChange={(e) => setEditSub({ ...editSub, amc_valid_until: e.target.value })} /></Field>
              </div>
            ) : editSub.license_type === "Lease" ? (
              <div className="grid" style={{ gap: 10 }}>
                <div className="grid grid-3">
                  <Field label="Monthly Lease (₹/mo)"><input className="input" type="number" value={editSub.lease_monthly_inr || 0} onChange={(e) => setEditSub({ ...editSub, lease_monthly_inr: e.target.value })} /></Field>
                  <Field label="Security Deposit (₹)"><input className="input" type="number" value={editSub.lease_deposit_inr || 0} onChange={(e) => setEditSub({ ...editSub, lease_deposit_inr: e.target.value })} /></Field>
                  <Field label="Lock-in (Months)"><input className="input" type="number" value={editSub.lease_lockin_months || 12} onChange={(e) => setEditSub({ ...editSub, lease_lockin_months: e.target.value })} /></Field>
                </div>
                <div className="grid grid-2">
                  <Field label="Lease Start"><input className="input" type="date" value={editSub.lease_start_date || ""} onChange={(e) => setEditSub({ ...editSub, lease_start_date: e.target.value })} /></Field>
                  <Field label="Lease End"><input className="input" type="date" value={editSub.lease_end_date || ""} onChange={(e) => setEditSub({ ...editSub, lease_end_date: e.target.value })} /></Field>
                </div>
                <Field label="Agreement Note"><input className="input" placeholder="e.g. Turnkey Software + Cloud Lease" value={editSub.lease_note || ""} onChange={(e) => setEditSub({ ...editSub, lease_note: e.target.value })} /></Field>
              </div>
            ) : (
              <Field label="Monthly MRR (₹)"><input className="input" type="number" value={editSub.mrr_inr} onChange={(e) => setEditSub({ ...editSub, mrr_inr: e.target.value })} /></Field>
            )}
            <div className="grid grid-3">
              <Field label="Max Beds"><input className="input" type="number" value={editSub.max_beds} onChange={(e) => setEditSub({ ...editSub, max_beds: e.target.value })} /></Field>
              <Field label="Max Users"><input className="input" type="number" value={editSub.max_users} onChange={(e) => setEditSub({ ...editSub, max_users: e.target.value })} /></Field>
              <Field label="AI Quota/mo"><input className="input" type="number" value={editSub.ai_monthly_quota} onChange={(e) => setEditSub({ ...editSub, ai_monthly_quota: e.target.value })} /></Field>
            </div>
            <button className="btn btn-primary" type="submit">Save License & Limits</button>
          </form>
        )}
      </Modal>

      <Modal open={Boolean(editPlan)} title={`Edit Plan: ${editPlan?.plan_key || ""}`} onClose={() => setEditPlan(null)}>
        {editPlan && (
          <form onSubmit={savePlanCatalog} className="grid" style={{ gap: 10 }}>
            <Field label="Display Name"><input className="input" value={editPlan.display_name} onChange={(e) => setEditPlan({ ...editPlan, display_name: e.target.value })} /></Field>
            <Field label="Tagline"><input className="input" value={editPlan.tagline} onChange={(e) => setEditPlan({ ...editPlan, tagline: e.target.value })} /></Field>
            <div className="grid grid-2">
              <Field label="Monthly Price ₹"><input className="input" type="number" value={editPlan.monthly_inr} onChange={(e) => setEditPlan({ ...editPlan, monthly_inr: e.target.value })} /></Field>
              <Field label="Annual Price ₹"><input className="input" type="number" value={editPlan.annual_inr} onChange={(e) => setEditPlan({ ...editPlan, annual_inr: e.target.value })} /></Field>
            </div>
            <div className="grid grid-2">
              <Field label="Max Beds (9999=Unlimited)"><input className="input" type="number" value={editPlan.max_beds} onChange={(e) => setEditPlan({ ...editPlan, max_beds: e.target.value })} /></Field>
              <Field label="Max Staff Users"><input className="input" type="number" value={editPlan.max_users} onChange={(e) => setEditPlan({ ...editPlan, max_users: e.target.value })} /></Field>
            </div>
            <div className="grid grid-2">
              <Field label="Max Specialty Packs"><input className="input" type="number" value={editPlan.max_specialties} onChange={(e) => setEditPlan({ ...editPlan, max_specialties: e.target.value })} /></Field>
              <Field label="AI Calls / Month"><input className="input" type="number" value={editPlan.ai_monthly_quota} onChange={(e) => setEditPlan({ ...editPlan, ai_monthly_quota: e.target.value })} /></Field>
            </div>
            <button type="submit" className="btn btn-primary">Save Plan Settings</button>
          </form>
        )}
      </Modal>

      <Modal open={Boolean(paidReq)} title={`Approve Paid Add-On: ${paidReq?.pack_key || ""}`} onClose={() => setPaidReq(null)}>
        {paidReq && (
          <div className="grid" style={{ gap: 12 }}>
            <div className="muted" style={{ fontSize: 12.5 }}>
              Hospital <strong>{paidReq.hospital_name}</strong> will see a <strong>Pay & Unlock</strong> button. Once paid, the pack automatically enables!
            </div>
            <Field label="Add-On Price (₹ / month excl. GST)">
              <input className="input" type="number" min="100" value={paidAmt} onChange={(e) => setPaidAmt(e.target.value)} />
            </Field>
            <button type="button" className="btn btn-primary" onClick={() => decideSpec(paidReq, "Approved", "Paid", Number(paidAmt || 1500))}>
              Approve as Paid Add-On (₹{paidAmt})
            </button>
          </div>
        )}
      </Modal>
    </div>
  );
}
