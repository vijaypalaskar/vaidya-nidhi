import { lazy, Suspense, useEffect, useMemo, useState } from "react";
import { request } from "./lib/api.js";
import { languages, loadSavedLang, saveLang, t } from "./lib/i18n.js";
import { flushDeltaSync, listPendingMutations } from "./lib/offlineSync.js";
import { KPI } from "./components/ui.jsx";
import { CommandPalette } from "./components/CommandPalette.jsx";
import { flattenRoleItems, getRoleGroups } from "./config/roleApps.js";

const OpdPage = lazy(() => import("./features/opd/OpdPage.jsx").then((m) => ({ default: m.OpdPage })));
const DoctorEmrPage = lazy(() => import("./features/doctor/DoctorEmrPage.jsx").then((m) => ({ default: m.DoctorEmrPage })));
const IpdPage = lazy(() => import("./features/ipd/IpdPage.jsx").then((m) => ({ default: m.IpdPage })));
const OtLisPage = lazy(() => import("./features/otlis/OtLisPage.jsx").then((m) => ({ default: m.OtLisPage })));
const PharmacyPage = lazy(() => import("./features/pharmacy/PharmacyPage.jsx").then((m) => ({ default: m.PharmacyPage })));
const BillingPage = lazy(() => import("./features/billing/BillingPage.jsx").then((m) => ({ default: m.BillingPage })));
const CanteenPage = lazy(() => import("./features/canteen/CanteenPage.jsx").then((m) => ({ default: m.CanteenPage })));
const EmergencyPage = lazy(() => import("./features/emergency/EmergencyPage.jsx").then((m) => ({ default: m.EmergencyPage })));
const BloodBankPage = lazy(() => import("./features/bloodbank/BloodBankPage.jsx").then((m) => ({ default: m.BloodBankPage })));
const StoresPage = lazy(() => import("./features/stores/StoresPayrollPage.jsx").then((m) => ({ default: m.StoresPage })));
const MisReportsPage = lazy(() => import("./features/mis/MisReportsPage.jsx").then((m) => ({ default: m.MisReportsPage })));
const FieldOpsPage = lazy(() => import("./features/fieldops/FieldOpsPage.jsx").then((m) => ({ default: m.FieldOpsPage })));
const HospitalOpsPage = lazy(() => import("./features/hospitalops/HospitalOpsPage.jsx").then((m) => ({ default: m.HospitalOpsPage })));
const VendorsPage = lazy(() => import("./features/vendors/VendorsPage.jsx").then((m) => ({ default: m.VendorsPage })));
const CompliancePage = lazy(() => import("./features/compliance/CompliancePage.jsx").then((m) => ({ default: m.CompliancePage })));
const DocumentsPage = lazy(() => import("./features/documents/DocumentsPage.jsx").then((m) => ({ default: m.DocumentsPage })));
const IntegrationsPage = lazy(() => import("./features/settings/IntegrationsPage.jsx").then((m) => ({ default: m.IntegrationsPage })));
const SpecialtiesPage = lazy(() => import("./features/specialties/SpecialtiesPage.jsx").then((m) => ({ default: m.SpecialtiesPage })));
const SuperAdminPage = lazy(() => import("./features/superadmin/SuperAdminPage.jsx").then((m) => ({ default: m.SuperAdminPage })));
const UsersPage = lazy(() => import("./features/users/UsersPage.jsx").then((m) => ({ default: m.UsersPage })));
const HrAppPages = lazy(() => import("./features/hr/HrAppPages.jsx").then((m) => ({ default: m.HrAppPages })));
const MySpacePages = lazy(() => import("./features/hr/MySpacePages.jsx").then((m) => ({ default: m.MySpacePages })));
const PatientAppPages = lazy(() => import("./features/patient/PatientAppPages.jsx").then((m) => ({ default: m.PatientAppPages })));

function currentShiftLabel() {
  const h = new Date().getHours();
  if (h >= 7 && h < 14) return "Morning Shift";
  if (h >= 14 && h < 22) return "Evening Shift";
  return "Night Shift";
}

function readHashId() {
  const raw = String(window.location.hash || "").replace(/^#\/?/, "").trim();
  return raw || "";
}

export default function App() {
  const [session, setSession] = useState(null);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(() => readHashId() || "overview");
  const [collapsedGroups, setCollapsedGroups] = useState({});
  const [menuOpen, setMenuOpen] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
  const [sseLive, setSseLive] = useState(false);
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

  function navigate(id) {
    setPage(id);
    setMenuOpen(false);
    const targetHash = `#/${id}`;
    if (window.location.hash !== targetHash) {
      window.location.hash = targetHash;
    }
  }

  useEffect(() => {
    const onHash = () => {
      const h = readHashId();
      if (h) setPage(h);
    };
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", theme);
    localStorage.setItem("vn_theme", theme);
  }, [theme]);

  useEffect(() => {
    const onKey = (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setCmdOpen((cur) => !cur);
      } else if (e.key === "Escape") {
        setCmdOpen(false);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  useEffect(() => {
    if (!session || typeof EventSource === "undefined") {
      setSseLive(false);
      return undefined;
    }
    const es = new EventSource("/api/events/stream");
    es.addEventListener("connected", () => setSseLive(true));
    es.addEventListener("tick", () => setSseLive(true));
    es.addEventListener("update", (ev) => {
      setSseLive(true);
      try {
        const msg = JSON.parse(ev.data || "{}");
        if (msg.event) notify(`Live update: ${msg.event.replaceAll("_", " ")}`);
      } catch {}
    });
    es.onerror = () => setSseLive(false);
    return () => es.close();
  }, [session?.username]);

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
      const roleItems = flattenRoleItems(s.role);
      const views = new Set(roleItems.map((i) => i.view));
      const hasView = (v) => views.has(v);
      const soft = (cond, path) => (cond ? request(path) : Promise.resolve([]));
      const isPatient = ["Patient", "Family"].includes(s.role);
      const isAdmin = ["SuperAdmin", "HospitalAdmin", "MedicalSuperintendent"].includes(s.role);

      const settled = await Promise.allSettled([
        !isPatient && hasView("overview") ? request("/api/dashboard") : Promise.resolve({}),
        soft(hasView("opd") || hasView("doctor_emr") || hasView("ipd") || hasView("billing") || hasView("ot_lis"), "/api/clinical/patients"),
        soft(hasView("opd") || hasView("doctor_emr"), "/api/clinical/opd"),
        soft(hasView("ipd"), "/api/clinical/wards"),
        soft(hasView("ipd") || hasView("ot_lis"), "/api/clinical/admissions"),
        soft(hasView("ot_lis"), "/api/clinical/ot"),
        soft(hasView("ot_lis"), "/api/clinical/icu"),
        soft(hasView("ot_lis"), "/api/clinical/diagnostics"),
        soft(isAdmin || ["Pharmacist", "StoreManager"].includes(s.role), "/api/pharmacy/batches"),
        soft(hasView("pharmacy"), "/api/pharmacy/indents"),
        soft(isAdmin || ["Pharmacist", "StoreManager"].includes(s.role), "/api/pharmacy/narcotics"),
        soft(isAdmin || ["Pharmacist", "StoreManager"].includes(s.role), "/api/pharmacy/purchase-orders"),
        soft(hasView("billing"), "/api/finance/invoices"),
        soft(hasView("billing"), "/api/finance/ledger"),
        soft(hasView("billing"), "/api/finance/doctor-payouts"),
        soft(hasView("canteen"), "/api/ops/canteen"),
        soft(hasView("vendors") || (hasView("overview") && (isAdmin || s.role === "HR")), "/api/ops/contracts"),
        soft(hasView("compliance") || (hasView("overview") && (isAdmin || s.role === "HR")), "/api/ops/compliance"),
        soft(hasView("specialties") || (hasView("overview") && !isPatient && (isAdmin || ["Doctor", "AssistantDoctor", "Anesthetist", "Nurse", "NursingHead", "LabTech", "Radiologist"].includes(s.role))), "/api/specialties/packs"),
        soft(hasView("documents"), "/api/files"),
        soft(hasView("integrations"), "/api/settings/providers"),
        soft(s.role === "SuperAdmin", "/api/tenants"),
        soft(isAdmin || s.role === "HR", "/api/users"),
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

      const allowedIds = roleItems.map((i) => i.id);
      const fromHash = readHashId();
      setPage((cur) => {
        if (fromHash && allowedIds.includes(fromHash)) return fromHash;
        if (allowedIds.includes(cur)) return cur;
        const first = allowedIds[0] || "overview";
        window.location.hash = `#/${first}`;
        return first;
      });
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
      window.location.hash = "";
      await loadAll();
    } catch (err) {
      notify(err.message);
    }
  }

  async function quickLogin(tenant_slug, username) {
    try {
      await request("/api/login", { method: "POST", body: JSON.stringify({ tenant_slug, username, password: "Vaidya@2026" }) });
      window.location.hash = "";
      await loadAll();
    } catch (err) {
      notify(err.message);
    }
  }

  async function handleLogout() {
    await request("/api/logout", { method: "POST" }).catch(() => {});
    setSession(null);
    setPage("overview");
    window.location.hash = "";
  }

  const roleGroups = useMemo(() => (session ? getRoleGroups(session.role) : []), [session?.role]);
  const roleItems = useMemo(() => (session ? flattenRoleItems(session.role) : []), [session?.role]);
  const activeItem = useMemo(
    () => roleItems.find((i) => i.id === page) || roleItems[0] || { id: "overview", label: "Dashboard", group: "Hospital", view: "overview", props: {} },
    [roleItems, page]
  );

  if (loading) {
    return <div className="login-wrap"><div className="card">Loading Vaidya Nidhi...</div></div>;
  }

  if (!session) {
    const demoLogins = [
      { label: "Admin", slug: "endoworld", user: "endo.admin" },
      { label: "HR & Payroll", slug: "endoworld", user: "hr.ewh" },
      { label: "Doctor", slug: "endoworld", user: "dr.deshmukh" },
      { label: "Front Desk", slug: "endoworld", user: "frontdesk.ewh" },
      { label: "Nurse", slug: "endoworld", user: "nurse.ewh" },
      { label: "Pharmacy", slug: "endoworld", user: "pharma.ewh" },
      { label: "Billing", slug: "endoworld", user: "billing.ewh" },
      { label: "Canteen", slug: "endoworld", user: "canteen.ewh" },
      { label: "Lab", slug: "endoworld", user: "lab.ewh" },
      { label: "Security", slug: "endoworld", user: "guard.ewh" },
      { label: "Housekeeping", slug: "endoworld", user: "hk.ewh" },
      { label: "Patient", slug: "endoworld", user: "patient.demo" },
      { label: "Super Admin", slug: "platform", user: "super.admin" },
    ];
    return (
      <div className="login-wrap">
        <div className="card login-card" style={{ width: "min(480px, 94vw)" }}>
          <div className="brand" style={{ border: "none", paddingBottom: 0 }}>
            <div className="brand-mark">VN</div>
            <div>
              <div className="brand-name">Vaidya Nidhi</div>
              <div className="brand-sub">{t(lang, "brand_sub")} · Chhatrapati Sambhajinagar</div>
            </div>
          </div>
          <form onSubmit={handleLogin} className="grid mt-2" style={{ gap: 12 }}>
            <div>
              <label className="field-label">Hospital Code</label>
              <input className="input" name="tenant_slug" placeholder="endoworld" defaultValue="endoworld" />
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
          <div className="mt-3" style={{ borderTop: "1px solid var(--border)", paddingTop: 12 }}>
            <div className="muted" style={{ fontSize: 12, marginBottom: 8 }}>Quick Demo Login (1 click):</div>
            <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
              {demoLogins.map((d) => (
                <button
                  key={d.user}
                  type="button"
                  className={`btn ${d.user === "hr.ewh" ? "btn-primary" : ""}`}
                  style={{ fontSize: 12, padding: "5px 10px" }}
                  onClick={() => quickLogin(d.slug, d.user)}
                >
                  {d.label}
                </button>
              ))}
            </div>
          </div>
        </div>
        {toast && <div className="toast-float">{toast}</div>}
      </div>
    );
  }

  const p = activeItem.props || {};
  const view = activeItem.view;

  return (
    <div className="shell">
      <div className={`sidebar-backdrop ${menuOpen ? "open" : ""}`} onClick={() => setMenuOpen(false)} />
      <aside className={`sidebar ${menuOpen ? "mobile-open" : ""}`} style={{ display: "flex", flexDirection: "column" }}>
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

        <div className="sidebar-scroll">
          {roleGroups.map((g) => {
            const isCollapsed = Boolean(collapsedGroups[g.group]);
            return (
              <div key={g.group} className="nav-group">
                <button
                  type="button"
                  className="nav-group-btn"
                  onClick={() => setCollapsedGroups((prev) => ({ ...prev, [g.group]: !prev[g.group] }))}
                >
                  <span>{g.group}</span>
                  <span>{isCollapsed ? "▸" : "▾"}</span>
                </button>
                {!isCollapsed && g.items.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    className={`nav-btn ${activeItem.id === item.id ? "active" : ""}`}
                    onClick={() => navigate(item.id)}
                  >
                    <span>{item.icon}</span>
                    <span>{item.label}</span>
                  </button>
                ))}
              </div>
            );
          })}
        </div>

        <div style={{ marginTop: "auto", paddingTop: 12, borderTop: "1px solid var(--border)" }}>
          <div className="muted" style={{ fontSize: 12 }}>{session.full_name}</div>
          <div className="row mt-1" style={{ gap: 6 }}>
            <span className="badge badge-brand">{session.role}</span>
            <span className="muted" style={{ fontSize: 11 }}>{roleItems.length} pages</span>
          </div>
          <button className="btn mt-2" style={{ width: "100%" }} onClick={handleLogout}>{t(lang, "sign_out")}</button>
        </div>
      </aside>

      <div className="main">
        <header className="topbar">
          <div className="row">
            <button className="btn mobile-menu-btn" type="button" aria-label="Open menu" onClick={() => setMenuOpen(true)}>☰</button>
            <div>
              <div className="breadcrumb">
                <span>{activeItem.group}</span>
                <span>›</span>
                <strong>{activeItem.label}</strong>
              </div>
              <h2 style={{ marginTop: 2 }}>{activeItem.icon} {activeItem.label}</h2>
            </div>
          </div>
          <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
            <span className="shift-pill">🕐 {currentShiftLabel()}{sseLive ? " · Live" : ""}</span>
            <button className="btn" type="button" onClick={() => setCmdOpen(true)}>🔍 {t(lang, "cmd_k")}</button>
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
          {view === "overview" && !["Patient", "Family"].includes(session.role) && (
            <>
              <div className="grid grid-4">
                <KPI label={t(lang, "kpi_patients")} value={kpi.total_patients ?? 0} sub={t(lang, "kpi_patients_sub")} />
                <KPI label={t(lang, "kpi_opd")} value={`${kpi.opd_today ?? 0} / ${kpi.opd_waiting ?? 0}`} sub={t(lang, "kpi_opd_sub")} />
                <KPI label={t(lang, "kpi_ipd")} value={`${kpi.beds_occupied ?? 0} / ${kpi.beds_total ?? 0}`} sub={`${admissions.length} ${t(lang, "kpi_ipd_sub")}`} />
                <KPI label={t(lang, "kpi_revenue")} value={`₹${Number(kpi.revenue_inr || 0).toLocaleString("en-IN")}`} sub={t(lang, "kpi_revenue_sub")} />
              </div>
              <div className="grid grid-2 mt-3">
                <div className="card">
                  <h3>Quick Shortcuts</h3>
                  <p className="muted mt-1">Jump directly to common daily hospital desks for your role.</p>
                  <div className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
                    {roleItems.slice(1, 7).map((item) => (
                      <button key={item.id} className="btn" onClick={() => navigate(item.id)}>
                        {item.icon} {item.label}
                      </button>
                    ))}
                  </div>
                </div>
                <div className="card">
                  <h3>{t(lang, "enabled_packs")} ({packs.filter((pk) => pk.enabled).length} / {packs.length})</h3>
                  <div className="row mt-2">
                    {packs.filter((pk) => pk.enabled).map((pk) => <span key={pk.key} className="badge badge-brand">{pk.name}</span>)}
                    {packs.filter((pk) => pk.enabled).length === 0 && <span className="muted">Toggle packs under 10 Specialty Packs.</span>}
                  </div>
                  <div className="mt-3 muted" style={{ fontSize: 12.5 }}>
                    Pending diagnostics: <strong>{kpi.pending_labs ?? 0}</strong> · Outsourced contracts: <strong>{contracts.length}</strong> · Compliance items: <strong>{compliance.length}</strong>
                  </div>
                </div>
              </div>
            </>
          )}

          <Suspense fallback={<div className="card muted">Loading page...</div>}>
            {view === "hr" && <HrAppPages section={p.section || "dashboard"} unitScope={p.unitScope || ""} session={session} notify={notify} />}
            {view === "myspace" && <MySpacePages section={p.section || "my_attendance"} session={session} notify={notify} />}
            {view === "patient" && <PatientAppPages section={p.section || "home"} session={session} />}
            {view === "opd" && <OpdPage opd={opd} patients={patients} online={online} onRefresh={loadAll} onOfflineAdded={() => setPendingSync((x) => x + 1)} notify={notify} />}
            {view === "doctor_emr" && <DoctorEmrPage opd={opd} forcedTab={p.forcedTab || ""} onRefresh={loadAll} notify={notify} />}
            {view === "ipd" && <IpdPage wards={wards} admissions={admissions} patients={patients} onRefresh={loadAll} notify={notify} />}
            {view === "emergency" && <EmergencyPage notify={notify} />}
            {view === "ot_lis" && <OtLisPage otList={otList} icuLogs={icuLogs} diagnostics={diagnostics} admissions={admissions} patients={patients} forcedTab={p.forcedTab || ""} onRefresh={loadAll} notify={notify} />}
            {view === "blood_bank" && <BloodBankPage notify={notify} />}
            {view === "pharmacy" && <PharmacyPage batches={batches} indents={indents} narcotics={narcotics} pos={pos} forcedTab={p.forcedTab || ""} onRefresh={loadAll} notify={notify} />}
            {view === "stores" && <StoresPage forcedTab={p.forcedTab || ""} notify={notify} />}
            {view === "billing" && <BillingPage invoices={invoices} ledger={ledger} payouts={payouts} patients={patients} forcedTab={p.forcedTab || ""} onRefresh={loadAll} notify={notify} />}
            {view === "mis" && <MisReportsPage session={session} notify={notify} />}
            {view === "canteen" && <CanteenPage canteen={canteen} forcedTab={p.forcedTab || ""} onRefresh={loadAll} notify={notify} />}
            {view === "field_ops" && <FieldOpsPage session={session} focusCategory={p.focusCategory || ""} pageTitle={p.pageTitle || ""} notify={notify} />}
            {view === "hospitalops" && <HospitalOpsPage session={session} forcedTab={p.forcedTab || ""} notify={notify} />}
            {view === "vendors" && <VendorsPage contracts={contracts} onRefresh={loadAll} notify={notify} />}
            {view === "compliance" && <CompliancePage compliance={compliance} onRefresh={loadAll} notify={notify} />}
            {view === "documents" && <DocumentsPage files={files} onRefresh={loadAll} notify={notify} />}
            {view === "users" && <UsersPage users={users} session={session} onRefresh={loadAll} notify={notify} />}
            {view === "integrations" && <IntegrationsPage providers={providers} onRefresh={loadAll} notify={notify} />}
            {view === "specialties" && <SpecialtiesPage packs={packs} session={session} onRefresh={loadAll} notify={notify} />}
            {view === "superadmin" && session.role === "SuperAdmin" && <SuperAdminPage tenants={tenants} onRefresh={loadAll} notify={notify} />}
          </Suspense>
        </main>
      </div>

      <CommandPalette
        open={cmdOpen}
        onClose={() => setCmdOpen(false)}
        navItems={roleItems.map((i) => ({ id: i.id, icon: i.icon, label: `${i.group} › ${i.label}` }))}
        patients={patients}
        onNavigate={(id) => navigate(id)}
        onSelectPatient={(pt) => {
          notify(`Selected ${pt.full_name} (${pt.uhid})`);
          const opdItem = roleItems.find((i) => i.view === "opd");
          navigate(opdItem ? opdItem.id : roleItems[0]?.id || "overview");
        }}
      />

      {toast && <div className="toast-float">{toast}</div>}
    </div>
  );
}
