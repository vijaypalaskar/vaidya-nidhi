import { lazy, Suspense, useEffect, useState } from "react";
import { request } from "./lib/api.js";
import { languages, loadSavedLang, saveLang, t } from "./lib/i18n.js";
import { flushDeltaSync, listPendingMutations } from "./lib/offlineSync.js";
import { KPI } from "./components/ui.jsx";
import { CommandPalette } from "./components/CommandPalette.jsx";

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

const NAV_ITEMS = [
  { id: "overview", icon: "📊" },
  { id: "opd", icon: "🎫" },
  { id: "doctor_emr", icon: "🩺" },
  { id: "ipd", icon: "🛏️" },
  { id: "emergency", icon: "🚑" },
  { id: "ot_lis", icon: "🔬" },
  { id: "blood_bank", icon: "🩸" },
  { id: "pharmacy", icon: "💊" },
  { id: "stores", icon: "📦" },
  { id: "billing", icon: "💳" },
  { id: "mis", icon: "📈" },
  { id: "canteen", icon: "🍲" },
  { id: "field_ops", icon: "🚨" },
  { id: "hospitalops", icon: "🛠️" },
  { id: "vendors", icon: "🧾" },
  { id: "compliance", icon: "🛡️" },
  { id: "documents", icon: "📁" },
  { id: "users", icon: "👥" },
  { id: "integrations", icon: "🔌" },
  { id: "specialties", icon: "🧩" },
  { id: "superadmin", icon: "🏢" },
];

// Mirrors server/auth/access.go across all 30 Palash-aligned hospital roles.
const ROLE_NAV_ALLOWLIST = {
  SuperAdmin: NAV_ITEMS.map((n) => n.id),
  HospitalAdmin: NAV_ITEMS.filter((n) => n.id !== "superadmin").map((n) => n.id),
  MedicalSuperintendent: NAV_ITEMS.filter((n) => n.id !== "superadmin").map((n) => n.id),
  Doctor: ["overview", "opd", "doctor_emr", "emergency", "ipd", "ot_lis", "blood_bank", "pharmacy", "hospitalops", "specialties", "documents"],
  AssistantDoctor: ["overview", "opd", "doctor_emr", "emergency", "ipd", "ot_lis", "blood_bank", "pharmacy", "hospitalops", "specialties", "documents"],
  Anesthetist: ["overview", "opd", "doctor_emr", "emergency", "ipd", "ot_lis", "blood_bank", "pharmacy", "hospitalops", "documents"],
  Nurse: ["overview", "opd", "doctor_emr", "emergency", "ipd", "ot_lis", "blood_bank", "pharmacy", "hospitalops", "specialties", "documents"],
  NursingHead: ["overview", "opd", "doctor_emr", "emergency", "ipd", "ot_lis", "blood_bank", "pharmacy", "hospitalops", "specialties", "documents"],
  Physiotherapist: ["overview", "opd", "ipd", "specialties", "hospitalops"],
  Dietitian: ["overview", "ipd", "canteen", "hospitalops"],
  Reception: ["overview", "opd", "emergency", "ipd", "billing", "hospitalops"],
  Pharmacist: ["overview", "pharmacy", "stores", "hospitalops"],
  StoreManager: ["overview", "pharmacy", "stores", "hospitalops"],
  LabTech: ["overview", "ot_lis", "blood_bank", "specialties", "documents", "hospitalops"],
  Radiologist: ["overview", "ot_lis", "specialties", "documents", "hospitalops"],
  Billing: ["overview", "billing", "mis", "ipd", "hospitalops"],
  Cashier: ["overview", "billing", "mis", "ipd", "hospitalops"],
  TPADesk: ["overview", "billing", "mis", "ipd", "hospitalops"],
  Accountant: ["overview", "billing", "mis", "hospitalops"],
  MRD: ["overview", "ipd", "compliance", "documents", "hospitalops"],
  BiomedicalEngineer: ["overview", "hospitalops"],
  HR: ["overview", "vendors", "compliance", "mis", "users", "hospitalops"],
  ReferringGP: ["opd"],
  Security: ["field_ops", "hospitalops"],
  Housekeeping: ["field_ops", "hospitalops"],
  CanteenStaff: ["canteen", "hospitalops"],
  Phlebotomist: ["field_ops", "hospitalops"],
  AmbulanceDriver: ["field_ops", "hospitalops"],
  Patient: ["overview"],
  Family: ["overview"],
};

export default function App() {
  const [session, setSession] = useState(null);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState("overview");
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

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", theme);
    localStorage.setItem("vn_theme", theme);
  }, [theme]);

  // Global Ctrl+K Command Palette shortcut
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

  // Lightweight SSE live connection for TV queue / bed map refresh ticks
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
      const allowedTabs = ROLE_NAV_ALLOWLIST[s.role] || ["overview"];
      const allow = (tab) => allowedTabs.includes(tab);
      const soft = (cond, path) => (cond ? request(path) : Promise.resolve([]));
      const isPatient = ["Patient", "Family"].includes(s.role);
      const isAdmin = ["SuperAdmin", "HospitalAdmin", "MedicalSuperintendent"].includes(s.role);
      const settled = await Promise.allSettled([
        !isPatient && allow("overview") ? request("/api/dashboard") : Promise.resolve({}),
        soft(allow("opd") || allow("doctor_emr") || allow("ipd") || allow("billing") || allow("ot_lis"), "/api/clinical/patients"),
        soft(allow("opd") || allow("doctor_emr"), "/api/clinical/opd"),
        soft(allow("ipd"), "/api/clinical/wards"),
        soft(allow("ipd") || allow("ot_lis"), "/api/clinical/admissions"),
        soft(allow("ot_lis"), "/api/clinical/ot"),
        soft(allow("ot_lis"), "/api/clinical/icu"),
        soft(allow("ot_lis"), "/api/clinical/diagnostics"),
        soft(isAdmin || ["Pharmacist", "StoreManager"].includes(s.role), "/api/pharmacy/batches"),
        soft(allow("pharmacy"), "/api/pharmacy/indents"),
        soft(isAdmin || ["Pharmacist", "StoreManager"].includes(s.role), "/api/pharmacy/narcotics"),
        soft(isAdmin || ["Pharmacist", "StoreManager"].includes(s.role), "/api/pharmacy/purchase-orders"),
        soft(allow("billing"), "/api/finance/invoices"),
        soft(allow("billing"), "/api/finance/ledger"),
        soft(allow("billing"), "/api/finance/doctor-payouts"),
        soft(allow("canteen"), "/api/ops/canteen"),
        soft(allow("vendors") || (allow("overview") && (isAdmin || s.role === "HR")), "/api/ops/contracts"),
        soft(allow("compliance") || (allow("overview") && (isAdmin || s.role === "HR")), "/api/ops/compliance"),
        soft(allow("specialties") || (allow("overview") && !isPatient && (isAdmin || ["Doctor","AssistantDoctor","Anesthetist","Nurse","NursingHead","LabTech","Radiologist"].includes(s.role))), "/api/specialties/packs"),
        soft(allow("documents"), "/api/files"),
        soft(allow("integrations"), "/api/settings/providers"),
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
      setPage((cur) => {
        const roleHome = {
          Doctor: "doctor_emr", AssistantDoctor: "doctor_emr", Anesthetist: "doctor_emr",
          Reception: "opd", Nurse: "ipd", NursingHead: "ipd",
          Pharmacist: "pharmacy", StoreManager: "stores",
          LabTech: "ot_lis", Radiologist: "ot_lis",
          Billing: "billing", Cashier: "billing", TPADesk: "billing", Accountant: "billing",
          CanteenStaff: "canteen", Dietitian: "canteen",
          Security: "field_ops", Housekeeping: "field_ops", Phlebotomist: "field_ops", AmbulanceDriver: "field_ops",
        };
        if (cur === "overview" && roleHome[s.role] && allowedTabs.includes(roleHome[s.role])) {
          return roleHome[s.role];
        }
        return allowedTabs.includes(cur) ? cur : allowedTabs[0];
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
      await loadAll();
    } catch (err) {
      notify(err.message);
    }
  }

  async function quickLogin(tenant_slug, username) {
    try {
      await request("/api/login", { method: "POST", body: JSON.stringify({ tenant_slug, username, password: "Vaidya@2026" }) });
      await loadAll();
    } catch (err) {
      notify(err.message);
    }
  }

  async function handleLogout() {
    await request("/api/logout", { method: "POST" }).catch(() => {});
    setSession(null);
    setPage("overview");
  }

  if (loading) {
    return <div className="login-wrap"><div className="card">Loading Vaidya Nidhi...</div></div>;
  }

  if (!session) {
    const demoLogins = [
      { label: "Admin", slug: "endoworld", user: "endo.admin" },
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
        <div className="card login-card" style={{ width: "min(460px, 94vw)" }}>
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
                  className={`btn ${d.user === "canteen.ewh" ? "btn-primary" : ""}`}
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

  const visibleNav = NAV_ITEMS
    .filter((n) => (ROLE_NAV_ALLOWLIST[session.role] || []).includes(n.id))
    .map((n) => ({ ...n, label: t(lang, n.id) }));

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
        {visibleNav.map((item) => (
          <button key={item.id} className={`nav-btn ${page === item.id ? "active" : ""}`} onClick={() => { setPage(item.id); setMenuOpen(false); }}>
            <span>{item.icon}</span>
            <span>{item.label}</span>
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
              <div className="muted" style={{ fontSize: 12 }}>{session.tenant_name}{sseLive ? " · Updated automatically" : ""}</div>
            </div>
          </div>
          <div className="row">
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
                  <div className="row mt-2" style={{ gap: 8, flexWrap: "wrap" }}>
                    <button className="btn btn-primary" onClick={() => setPage("opd")}>🎫 Open OPD Queue</button>
                    <button className="btn" onClick={() => setPage("ipd")}>🛏️ Wards & Beds</button>
                    <button className="btn" onClick={() => setPage("canteen")}>🍲 Canteen & Diet</button>
                    <button className="btn" onClick={() => setPage("specialties")}>{t(lang, "open_specialties")}</button>
                  </div>
                  <details className="mt-3">
                    <summary className="muted" style={{ fontSize: 12, cursor: "pointer" }}>Website booking code (for IT team)</summary>
                    <pre className="code-wrap mt-1">
{`<script src="${window.location.origin}/widgets/vaidya-widget.js" data-hospital="${session.tenant_slug}"></script>
<button data-vaidya-book>Book OPD Appointment</button>
<script src="${window.location.origin}/widgets/vaidya-report-widget.js" data-hospital="${session.tenant_slug}"></script>
<button data-vaidya-reports>Patient Report Portal</button>`}
                    </pre>
                  </details>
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

          <Suspense fallback={<div className="card muted">Loading module...</div>}>
            {page === "opd" && <OpdPage opd={opd} patients={patients} online={online} onRefresh={loadAll} onOfflineAdded={() => setPendingSync((p) => p + 1)} notify={notify} />}
            {page === "doctor_emr" && <DoctorEmrPage opd={opd} onRefresh={loadAll} notify={notify} />}
            {page === "ipd" && <IpdPage wards={wards} admissions={admissions} patients={patients} onRefresh={loadAll} notify={notify} />}
            {page === "emergency" && <EmergencyPage notify={notify} />}
            {page === "ot_lis" && <OtLisPage otList={otList} icuLogs={icuLogs} diagnostics={diagnostics} admissions={admissions} patients={patients} onRefresh={loadAll} notify={notify} />}
            {page === "blood_bank" && <BloodBankPage notify={notify} />}
            {page === "pharmacy" && <PharmacyPage batches={batches} indents={indents} narcotics={narcotics} pos={pos} onRefresh={loadAll} notify={notify} />}
            {page === "stores" && <StoresPage notify={notify} />}
            {page === "billing" && <BillingPage invoices={invoices} ledger={ledger} payouts={payouts} patients={patients} onRefresh={loadAll} notify={notify} />}
            {page === "mis" && <MisReportsPage session={session} notify={notify} />}
            {page === "canteen" && <CanteenPage canteen={canteen} onRefresh={loadAll} notify={notify} />}
            {page === "field_ops" && <FieldOpsPage session={session} notify={notify} />}
            {page === "hospitalops" && <HospitalOpsPage session={session} notify={notify} />}
            {page === "vendors" && <VendorsPage contracts={contracts} onRefresh={loadAll} notify={notify} />}
            {page === "compliance" && <CompliancePage compliance={compliance} onRefresh={loadAll} notify={notify} />}
            {page === "documents" && <DocumentsPage files={files} onRefresh={loadAll} notify={notify} />}
            {page === "users" && <UsersPage users={users} session={session} onRefresh={loadAll} notify={notify} />}
            {page === "integrations" && <IntegrationsPage providers={providers} onRefresh={loadAll} notify={notify} />}
            {page === "specialties" && <SpecialtiesPage packs={packs} session={session} onRefresh={loadAll} notify={notify} />}
            {page === "superadmin" && session.role === "SuperAdmin" && <SuperAdminPage tenants={tenants} onRefresh={loadAll} notify={notify} />}
          </Suspense>
        </main>
      </div>

      <CommandPalette
        open={cmdOpen}
        onClose={() => setCmdOpen(false)}
        navItems={visibleNav}
        patients={patients}
        onNavigate={(id) => setPage(id)}
        onSelectPatient={(p) => {
          notify(`Selected ${p.full_name} (${p.uhid})`);
          setPage(visibleNav.some((n) => n.id === "opd") ? "opd" : visibleNav[0]?.id || "overview");
        }}
      />

      {toast && <div className="toast-float">{toast}</div>}
    </div>
  );
}
