import { useEffect, useState } from "react";
import { request } from "./lib/api.js";
import { languages, loadSavedLang, saveLang, t } from "./lib/i18n.js";
import { flushDeltaSync, listPendingMutations } from "./lib/offlineSync.js";
import { KPI } from "./components/ui.jsx";
import { OpdPage } from "./features/opd/OpdPage.jsx";
import { DoctorEmrPage } from "./features/doctor/DoctorEmrPage.jsx";
import { IpdPage } from "./features/ipd/IpdPage.jsx";
import { OtLisPage } from "./features/otlis/OtLisPage.jsx";
import { PharmacyPage } from "./features/pharmacy/PharmacyPage.jsx";
import { BillingPage } from "./features/billing/BillingPage.jsx";
import { CanteenPage } from "./features/canteen/CanteenPage.jsx";
import { VendorsPage } from "./features/vendors/VendorsPage.jsx";
import { CompliancePage } from "./features/compliance/CompliancePage.jsx";
import { DocumentsPage } from "./features/documents/DocumentsPage.jsx";
import { IntegrationsPage } from "./features/settings/IntegrationsPage.jsx";
import { SpecialtiesPage } from "./features/specialties/SpecialtiesPage.jsx";
import { SuperAdminPage } from "./features/superadmin/SuperAdminPage.jsx";
import { UsersPage } from "./features/users/UsersPage.jsx";

const NAV_ITEMS = [
  { id: "overview", icon: "📊" },
  { id: "opd", icon: "🎫" },
  { id: "doctor_emr", icon: "🩺" },
  { id: "ipd", icon: "🛏️" },
  { id: "ot_lis", icon: "🔬" },
  { id: "pharmacy", icon: "💊" },
  { id: "billing", icon: "💳" },
  { id: "canteen", icon: "🍲" },
  { id: "vendors", icon: "🧾" },
  { id: "compliance", icon: "🛡️" },
  { id: "documents", icon: "📁" },
  { id: "users", icon: "👥" },
  { id: "integrations", icon: "🔌" },
  { id: "specialties", icon: "🧩" },
  { id: "superadmin", icon: "🏢" },
];

// Mirrors server/auth/access.go so every role only sees permitted tabs.
const ROLE_NAV_ALLOWLIST = {
  SuperAdmin: NAV_ITEMS.map((n) => n.id),
  HospitalAdmin: NAV_ITEMS.filter((n) => n.id !== "superadmin").map((n) => n.id),
  Doctor: ["overview", "opd", "doctor_emr", "ipd", "ot_lis", "pharmacy", "specialties", "documents"],
  Nurse: ["overview", "opd", "doctor_emr", "ipd", "ot_lis", "pharmacy", "specialties", "documents"],
  Reception: ["overview", "opd", "ipd", "billing"],
  Pharmacist: ["overview", "pharmacy"],
  LabTech: ["overview", "ot_lis", "specialties", "documents"],
  Radiologist: ["overview", "ot_lis", "specialties", "documents"],
  Billing: ["overview", "billing"],
  HR: ["overview", "vendors", "compliance", "users"],
  ReferringGP: ["opd"],
  Security: ["canteen"],
  Housekeeping: ["canteen"],
  CanteenStaff: ["canteen"],
  Phlebotomist: ["canteen"],
  Patient: ["overview"],
  Family: ["overview"],
};

export default function App() {
  const [session, setSession] = useState(null);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState("overview");
  const [menuOpen, setMenuOpen] = useState(false);
  const [lang, setLang] = useState(loadSavedLang);
  const [theme, setTheme] = useState(() => localStorage.getItem("vn_theme") || "light");
  const [online, setOnline] = useState(navigator.onLine);
  const [pendingSync, setPendingSync] = useState(0);
  const [toast, setToast] = useState("");

  const [kpi, setKpi] = useState({});
  const [patients, setPatients] = useState([]);
  const [opd, setOpd] = useState([]);
  const [wards, setWards] = useState([]);
  const [admissions, setAdmissions] = useState([]);
  const [otList, setOtList] = useState([]);
  const [icuLogs, setIcuLogs] = useState([]);
  const [diagnostics, setDiagnostics] = useState([]);
  const [batches, setBatches] = useState([]);
  const [indents, setIndents] = useState([]);
  const [narcotics, setNarcotics] = useState([]);
  const [pos, setPos] = useState([]);
  const [invoices, setInvoices] = useState([]);
  const [ledger, setLedger] = useState([]);
  const [payouts, setPayouts] = useState([]);
  const [canteen, setCanteen] = useState([]);
  const [contracts, setContracts] = useState([]);
  const [compliance, setCompliance] = useState([]);
  const [files, setFiles] = useState([]);
  const [users, setUsers] = useState([]);
  const [providers, setProviders] = useState([]);
  const [packs, setPacks] = useState([]);
  const [tenants, setTenants] = useState([]);

  function notify(msg) {
    setToast(msg);
    setTimeout(() => setToast(""), 3800);
  }

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", theme);
    localStorage.setItem("vn_theme", theme);
  }, [theme]);

  useEffect(() => {
    const onUp = () => {
      setOnline(true);
      flushDeltaSync()
        .then((r) => {
          setPendingSync(0);
          if (r.applied > 0) notify(`Synced ${r.applied} offline change(s)`);
        })
        .catch(() => {});
    };
    const onDown = () => setOnline(false);
    window.addEventListener("online", onUp);
    window.addEventListener("offline", onDown);
    listPendingMutations().then((m) => setPendingSync(m.length)).catch(() => {});
    return () => {
      window.removeEventListener("online", onUp);
      window.removeEventListener("offline", onDown);
    };
  }, []);

  async function loadAll() {
    setLoading(true);
    try {
      const s = await request("/api/session");
      setSession(s);
      const allowedTabs = ROLE_NAV_ALLOWLIST[s.role] || ["overview"];
      const allow = (tab) => allowedTabs.includes(tab);
      const soft = (cond, path) => (cond ? request(path) : Promise.resolve([]));
      const isPatient = ["Patient", "Family"].includes(s.role);
      const settled = await Promise.allSettled([
        !isPatient && allow("overview") ? request("/api/dashboard") : Promise.resolve({}),
        soft(allow("opd") || allow("doctor_emr") || allow("ipd") || allow("billing") || allow("ot_lis"), "/api/clinical/patients"),
        soft(allow("opd") || allow("doctor_emr"), "/api/clinical/opd"),
        soft(allow("ipd"), "/api/clinical/wards"),
        soft(allow("ipd") || allow("ot_lis"), "/api/clinical/admissions"),
        soft(allow("ot_lis"), "/api/clinical/ot"),
        soft(allow("ot_lis"), "/api/clinical/icu"),
        soft(allow("ot_lis"), "/api/clinical/diagnostics"),
        soft(allow("pharmacy"), "/api/pharmacy/batches"),
        soft(allow("pharmacy"), "/api/pharmacy/indents"),
        soft(allow("pharmacy"), "/api/pharmacy/narcotics"),
        soft(allow("pharmacy"), "/api/pharmacy/purchase-orders"),
        soft(allow("billing"), "/api/finance/invoices"),
        soft(allow("billing"), "/api/finance/ledger"),
        soft(allow("billing"), "/api/finance/doctor-payouts"),
        soft(allow("canteen"), "/api/ops/canteen"),
        soft(allow("vendors") || (allow("overview") && !isPatient && ["SuperAdmin","HospitalAdmin","HR"].includes(s.role)), "/api/ops/contracts"),
        soft(allow("compliance") || (allow("overview") && !isPatient && ["SuperAdmin","HospitalAdmin","HR"].includes(s.role)), "/api/ops/compliance"),
        soft(allow("specialties") || (allow("overview") && !isPatient && ["SuperAdmin","HospitalAdmin","Doctor","Nurse","LabTech","Radiologist"].includes(s.role)), "/api/specialties/packs"),
        soft(allow("documents"), "/api/files"),
        soft(allow("integrations"), "/api/settings/providers"),
        soft(s.role === "SuperAdmin", "/api/tenants"),
        soft(["SuperAdmin", "HospitalAdmin", "HR"].includes(s.role), "/api/users"),
      ]);
      const v = (i, f) => (settled[i].status === "fulfilled" ? settled[i].value : f);
      setKpi(v(0, {}));
      setPatients(v(1, []));
      setOpd(v(2, []));
      setWards(v(3, []));
      setAdmissions(v(4, []));
      setOtList(v(5, []));
      setIcuLogs(v(6, []));
      setDiagnostics(v(7, []));
      setBatches(v(8, []));
      setIndents(v(9, []));
      setNarcotics(v(10, []));
      setPos(v(11, []));
      setInvoices(v(12, []));
      setLedger(v(13, []));
      setPayouts(v(14, []));
      setCanteen(v(15, []));
      setContracts(v(16, []));
      setCompliance(v(17, []));
      setPacks(v(18, []));
      setFiles(v(19, []));
      setProviders(v(20, []));
      setTenants(v(21, []));
      setUsers(v(22, []));
      setPage((cur) => (allowedTabs.includes(cur) ? cur : allowedTabs[0]));
    } catch {
      setSession(null);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { loadAll(); }, []);

  async function handleLogin(e) {
    e.preventDefault();
    const fd = new FormData(e.target);
    try {
      await request("/api/login", { method: "POST", body: JSON.stringify(Object.fromEntries(fd.entries())) });
      await loadAll();
    } catch (err) {
      notify(err.message);
    }
  }

  async function handleLogout() {
    await request("/api/logout", { method: "POST" }).catch(() => {});
    setSession(null);
  }

  if (loading) {
    return <div className="login-wrap"><div className="card">Loading Vaidya Nidhi...</div></div>;
  }

  if (!session) {
    return (
      <div className="login-wrap">
        <div className="card login-card">
          <div className="brand" style={{ border: "none", paddingBottom: 0 }}>
            <div className="brand-mark">VN</div>
            <div>
              <div className="brand-name">Vaidya Nidhi</div>
              <div className="brand-sub">{t(lang, "brand_sub")} · Chhatrapati Sambhajinagar</div>
            </div>
          </div>
          <form onSubmit={handleLogin} className="grid mt-2" style={{ gap: 12 }}>
            <div>
              <label className="field-label">Hospital Tenant Slug (optional for SuperAdmin)</label>
              <input className="input" name="tenant_slug" placeholder="endoworld | khandagle | platform" defaultValue="endoworld" />
            </div>
            <div>
              <label className="field-label">Username</label>
              <input className="input" name="username" required defaultValue="endo.admin" />
            </div>
            <div>
              <label className="field-label">Password</label>
              <input className="input" name="password" type="password" required defaultValue="Vaidya@2026" />
            </div>
            <button className="btn btn-primary mt-1" type="submit">{t(lang, "sign_in")}</button>
          </form>
          <p className="muted mt-2" style={{ fontSize: 12 }}>
            Demo: <code>endo.admin</code>, <code>dr.deshmukh</code>, <code>frontdesk.ewh</code>, <code>super.admin</code> (password: <code>Vaidya@2026</code>)
          </p>
        </div>
        {toast && <div className="toast-float">{toast}</div>}
      </div>
    );
  }

  return (
    <div className="shell">
      <div className={`sidebar-backdrop ${menuOpen ? "open" : ""}`} onClick={() => setMenuOpen(false)} />
      <aside className={`sidebar ${menuOpen ? "mobile-open" : ""}`}>
        <div className="brand between">
          <div className="row" style={{ flexWrap: "nowrap" }}>
            <div className="brand-mark">VN</div>
            <div>
              <div className="brand-name">Vaidya Nidhi</div>
              <div className="brand-sub">{session.tenant_name}</div>
            </div>
          </div>
          <button className="btn mobile-menu-btn" type="button" onClick={() => setMenuOpen(false)}>✕</button>
        </div>
        {NAV_ITEMS.filter((n) => (ROLE_NAV_ALLOWLIST[session.role] || []).includes(n.id)).map((item) => (
          <button key={item.id} className={`nav-btn ${page === item.id ? "active" : ""}`} onClick={() => { setPage(item.id); setMenuOpen(false); }}>
            <span>{item.icon}</span>
            <span>{t(lang, item.id)}</span>
          </button>
        ))}
        <div style={{ marginTop: "auto", paddingTop: 14, borderTop: "1px solid var(--border)" }}>
          <div className="muted" style={{ fontSize: 12 }}>{session.full_name}</div>
          <div className="badge badge-brand mt-1">{session.role}</div>
          <button className="btn mt-2" style={{ width: "100%" }} onClick={handleLogout}>{t(lang, "sign_out")}</button>
        </div>
      </aside>

      <div className="main">
        <header className="topbar">
          <div className="row">
            <button className="btn mobile-menu-btn" type="button" aria-label="Open menu" onClick={() => setMenuOpen(true)}>☰</button>
            <div>
              <h2>{t(lang, page)}</h2>
              <div className="muted" style={{ fontSize: 12 }}>PostgreSQL RLS · {session.tenant_slug}</div>
            </div>
          </div>
          <div className="row">
            <span className={`badge ${online ? "badge-ok" : "badge-warn"}`}>
              {online ? t(lang, "online") : t(lang, "offline")} {pendingSync > 0 ? `(${pendingSync})` : ""}
            </span>
            <select className="input" style={{ width: "auto" }} value={lang} onChange={(e) => { setLang(e.target.value); saveLang(e.target.value); }}>
              {languages.map((l) => <option key={l.code} value={l.code}>{l.label}</option>)}
            </select>
            <button className="btn" onClick={() => setTheme(theme === "light" ? "dark" : "light")}>
              {theme === "light" ? "🌙 Dark" : "☀️ Light"}
            </button>
            <button className="btn btn-primary" onClick={loadAll}>↻ Sync</button>
          </div>
        </header>

        <main className="content">
          {["Patient", "Family"].includes(session.role) && page === "overview" && (
            <div className="card">
              <h3>Consumer Health Locker ({session.role})</h3>
              <p className="muted mt-1">Signed in as <strong>{session.full_name}</strong>. Use the Vaidya Nidhi Consumer Flutter App (<code>main_consumer.dart</code>) for your universal Health Locker, QR Hospital Mode, ABHA cards, and reminders.</p>
              <a className="btn btn-primary mt-2" style={{ display: "inline-block" }} href="/api/pdf/sample/health-locker" target="_blank" rel="noreferrer">📄 Download Sample Health Summary PDF</a>
            </div>
          )}
          {!["Patient", "Family"].includes(session.role) && page === "overview" && (
            <>
              <div className="grid grid-4">
                <KPI label={t(lang, "kpi_patients")} value={kpi.total_patients ?? 0} sub={t(lang, "kpi_patients_sub")} />
                <KPI label={t(lang, "kpi_opd")} value={`${kpi.opd_today ?? 0} / ${kpi.opd_waiting ?? 0}`} sub={t(lang, "kpi_opd_sub")} />
                <KPI label={t(lang, "kpi_ipd")} value={`${kpi.beds_occupied ?? 0} / ${kpi.beds_total ?? 0}`} sub={`${admissions.length} ${t(lang, "kpi_ipd_sub")}`} />
                <KPI label={t(lang, "kpi_revenue")} value={`₹${Number(kpi.revenue_inr || 0).toLocaleString("en-IN")}`} sub={t(lang, "kpi_revenue_sub")} />
              </div>
              <div className="grid grid-2 mt-3">
                <div className="card">
                  <h3>{t(lang, "widget_title")}</h3>
                  <p className="muted mt-1">{t(lang, "widget_desc")}</p>
                  <pre className="code-wrap">
{`<script src="${window.location.origin}/widgets/vaidya-widget.js" data-hospital="${session.tenant_slug}"></script>
<button data-vaidya-book>Book OPD Appointment</button>`}
                  </pre>
                  <div className="row mt-2">
                    <button className="btn btn-primary" onClick={() => setPage("specialties")}>{t(lang, "open_specialties")}</button>
                    <a className="btn" href="/api/docs" target="_blank" rel="noreferrer">{t(lang, "openapi_docs")}</a>
                  </div>
                </div>
                <div className="card">
                  <h3>{t(lang, "enabled_packs")} ({packs.filter((p) => p.enabled).length} / {packs.length})</h3>
                  <div className="row mt-2">
                    {packs.filter((p) => p.enabled).map((p) => <span key={p.key} className="badge badge-brand">{p.name}</span>)}
                    {packs.filter((p) => p.enabled).length === 0 && <span className="muted">Toggle packs under 10 Specialty Packs.</span>}
                  </div>
                  <div className="mt-3 muted" style={{ fontSize: 12.5 }}>
                    Pending diagnostics: <strong>{kpi.pending_labs ?? 0}</strong> · Outsourced contracts: <strong>{contracts.length}</strong> · Compliance items: <strong>{compliance.length}</strong>
                  </div>
                </div>
              </div>
            </>
          )}

          {page === "opd" && <OpdPage opd={opd} patients={patients} online={online} onRefresh={loadAll} onOfflineAdded={() => setPendingSync((p) => p + 1)} notify={notify} />}
          {page === "doctor_emr" && <DoctorEmrPage opd={opd} onRefresh={loadAll} notify={notify} />}
          {page === "ipd" && <IpdPage wards={wards} admissions={admissions} patients={patients} onRefresh={loadAll} notify={notify} />}
          {page === "ot_lis" && <OtLisPage otList={otList} icuLogs={icuLogs} diagnostics={diagnostics} admissions={admissions} patients={patients} onRefresh={loadAll} notify={notify} />}
          {page === "pharmacy" && <PharmacyPage batches={batches} indents={indents} narcotics={narcotics} pos={pos} onRefresh={loadAll} notify={notify} />}
          {page === "billing" && <BillingPage invoices={invoices} ledger={ledger} payouts={payouts} patients={patients} onRefresh={loadAll} notify={notify} />}
          {page === "canteen" && <CanteenPage canteen={canteen} onRefresh={loadAll} notify={notify} />}
          {page === "vendors" && <VendorsPage contracts={contracts} onRefresh={loadAll} notify={notify} />}
          {page === "compliance" && <CompliancePage compliance={compliance} onRefresh={loadAll} notify={notify} />}
          {page === "documents" && <DocumentsPage files={files} onRefresh={loadAll} notify={notify} />}
          {page === "users" && <UsersPage users={users} session={session} onRefresh={loadAll} notify={notify} />}
          {page === "integrations" && <IntegrationsPage providers={providers} onRefresh={loadAll} notify={notify} />}
          {page === "specialties" && <SpecialtiesPage packs={packs} session={session} onRefresh={loadAll} notify={notify} />}
          {page === "superadmin" && session.role === "SuperAdmin" && <SuperAdminPage tenants={tenants} onRefresh={loadAll} notify={notify} />}
        </main>
      </div>

      {toast && <div className="toast-float">{toast}</div>}
    </div>
  );
}
