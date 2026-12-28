import { lazy, Suspense, useEffect, useMemo, useState } from "react";
import {
  ChevronDown, ChevronRight, Menu, PanelLeftClose, PanelLeftOpen,
  RefreshCw, Search, ShieldCheck, Sparkles, X,
} from "lucide-react";
import { request } from "./lib/api.js";
import { languages, loadSavedLang, saveLang, t } from "./lib/i18n.js";
import { flushDeltaSync, listPendingMutations } from "./lib/offlineSync.js";
import { CommandPalette } from "./components/CommandPalette.jsx";
import { NotificationBell, ProfileMenu } from "./components/TopbarMenus.jsx";
import { NavIcon } from "./components/NavIcon.jsx";
import { AppSwitcher } from "./components/AppSwitcher.jsx";
import { DepartmentDemoLogin } from "./components/DepartmentDemoLogin.jsx";
import { flattenRoleItems, getRoleGroups } from "./config/roleApps.js";
import { Patient360Drawer } from "./features/parity/Patient360Drawer.jsx";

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
const TenantSettingsPage = lazy(() => import("./features/settings/TenantSettingsPage.jsx").then((m) => ({ default: m.TenantSettingsPage })));
const FireSafetyPage = lazy(() => import("./features/fire/FireSafetyPage.jsx").then((m) => ({ default: m.FireSafetyPage })));
const OnboardingGuidePage = lazy(() => import("./features/onboarding/OnboardingGuidePage.jsx").then((m) => ({ default: m.OnboardingGuidePage })));
const SpecialtiesPage = lazy(() => import("./features/specialties/SpecialtiesPage.jsx").then((m) => ({ default: m.SpecialtiesPage })));
const SuperAdminPage = lazy(() => import("./features/superadmin/SuperAdminPage.jsx").then((m) => ({ default: m.SuperAdminPage })));
const UsersPage = lazy(() => import("./features/users/UsersPage.jsx").then((m) => ({ default: m.UsersPage })));
const HrAppPages = lazy(() => import("./features/hr/HrAppPages.jsx").then((m) => ({ default: m.HrAppPages })));
const MySpacePages = lazy(() => import("./features/hr/MySpacePages.jsx").then((m) => ({ default: m.MySpacePages })));
const PatientAppPages = lazy(() => import("./features/patient/PatientAppPages.jsx").then((m) => ({ default: m.PatientAppPages })));
const RoleDashboard = lazy(() => import("./features/dashboard/RoleDashboard.jsx").then((m) => ({ default: m.RoleDashboard })));
const HrExtrasPages = lazy(() => import("./features/hr/HrExtrasPages.jsx").then((m) => ({ default: m.HrExtrasPages })));
const ModuleExtrasPages = lazy(() => import("./features/extras/ModuleExtrasPages.jsx").then((m) => ({ default: m.ModuleExtrasPages })));
const V15ParityPages = lazy(() => import("./features/parity/V15ParityPages.jsx").then((m) => ({ default: m.V15ParityPages })));
const OpsPlusPages = lazy(() => import("./features/opsplus/OpsPlusPages.jsx").then((m) => ({ default: m.OpsPlusPages })));
const PlansUpgradePage = lazy(() => import("./features/plans/PlansUpgradePage.jsx").then((m) => ({ default: m.PlansUpgradePage })));

function readRouteId() {
  const fromHash = String(window.location.hash || "").replace(/^#\/?/, "").trim();
  if (fromHash) return fromHash;
  return String(window.location.pathname || "").replace(/^\/+/, "").replace(/\/+$/, "").trim();
}

function PageSkeleton() {
  return (
    <div className="grid" style={{ gap: 14 }}>
      <div className="grid grid-4">
        {[1, 2, 3, 4].map((i) => <div key={i} className="card"><div className="skeleton" style={{ width: "45%" }} /><div className="skeleton mt-1" style={{ height: 32, width: "70%" }} /></div>)}
      </div>
      <div className="card"><div className="skeleton" style={{ height: 220 }} /></div>
    </div>
  );
}

export default function App() {
  const [session, setSession] = useState(null);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(() => readRouteId() || "overview");
  const [collapsed, setCollapsed] = useState(false);
  const [collapsedGroups, setCollapsedGroups] = useState({});
  const [menuOpen, setMenuOpen] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
  const [patient360, setPatient360] = useState(null);
  const [lang, setLang] = useState(loadSavedLang);
  const [theme, setTheme] = useState(() => localStorage.getItem("vn_theme") || "light");
  const [online, setOnline] = useState(navigator.onLine);
  const [pendingSync, setPendingSync] = useState(0);
  const [activeFireAlarms, setActiveFireAlarms] = useState([]);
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
    setTimeout(() => setToast(""), 3500);
  }

  function navigate(id) {
    setPage(id);
    setMenuOpen(false);
    const targetPath = `/${id}`;
    if (window.location.pathname !== targetPath || window.location.hash) {
      window.history.pushState({}, "", targetPath);
    }
  }

  useEffect(() => {
    const onPop = () => { const r = readRouteId(); if (r) setPage(r); };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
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
        setPatient360(null);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  useEffect(() => {
    if (!session || typeof EventSource === "undefined") return undefined;
    const es = new EventSource("/api/events/stream");
    es.addEventListener("update", (ev) => {
      try {
        const msg = JSON.parse(ev.data || "{}");
        if (msg.event) notify(`Live update: ${msg.event.replaceAll("_", " ")}`);
        if (msg.event === "fire_alarm" || msg.event === "fire_alarm_updated") {
          request("/api/ops/fire-safety/summary").then((r) => setActiveFireAlarms(r?.active_alarms || [])).catch(() => {});
        }
      } catch {}
    });
    return () => es.close();
  }, [session?.username]);

  useEffect(() => {
    if (!session || ["Patient", "Family", "SuperAdmin"].includes(session.role)) {
      setActiveFireAlarms([]);
      return undefined;
    }
    const checkFire = () => request("/api/ops/fire-safety/summary").then((r) => setActiveFireAlarms(r?.active_alarms || [])).catch(() => {});
    checkFire();
    const tmr = setInterval(checkFire, 30000);
    return () => clearInterval(tmr);
  }, [session?.tenant_id, session?.role]);

  useEffect(() => {
    const onUp = () => {
      setOnline(true);
      flushDeltaSync().then((r) => { setPendingSync(0); if (r.applied > 0) notify(`Synced ${r.applied} offline change(s)`); }).catch(() => {});
    };
    const onDown = () => setOnline(false);
    window.addEventListener("online", onUp);
    window.addEventListener("offline", onDown);
    listPendingMutations().then((m) => setPendingSync(m.length)).catch(() => {});
    return () => { window.removeEventListener("online", onUp); window.removeEventListener("offline", onDown); };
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
        soft(isAdmin || ["HR", "Pharmacist", "StoreManager", "CanteenStaff", "LabTech", "Radiologist"].includes(s.role), s.role === "SuperAdmin" ? "/api/users?tenant_id=all" : "/api/users"),
      ]);
      const v = (i, f) => (settled[i].status === "fulfilled" ? settled[i].value : f);
      setKpi(v(0, {})); setPatients(v(1, [])); setOpd(v(2, [])); setWards(v(3, []));
      setAdmissions(v(4, [])); setOtList(v(5, [])); setIcuLogs(v(6, [])); setDiagnostics(v(7, []));
      setBatches(v(8, [])); setIndents(v(9, [])); setNarcotics(v(10, [])); setPos(v(11, []));
      setInvoices(v(12, [])); setLedger(v(13, [])); setPayouts(v(14, [])); setCanteen(v(15, []));
      setContracts(v(16, [])); setCompliance(v(17, [])); setPacks(v(18, [])); setFiles(v(19, []));
      setProviders(v(20, [])); setTenants(v(21, [])); setUsers(v(22, []));

      const allowedIds = roleItems.map((i) => i.id);
      const fromRoute = readRouteId();
      setPage((cur) => {
        const next = (fromRoute && allowedIds.includes(fromRoute)) ? fromRoute : (allowedIds.includes(cur) ? cur : (allowedIds[0] || "overview"));
        const target = `/${next}`;
        if (window.location.pathname !== target || window.location.hash) {
          window.history.replaceState({}, "", target);
        }
        return next;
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
      window.history.replaceState({}, "", "/");
      await loadAll();
    } catch (err) { notify(err.message); }
  }

  async function quickLogin(tenant_slug, username) {
    try {
      await request("/api/login", { method: "POST", body: JSON.stringify({ tenant_slug, username, password: "Vaidya@2026" }) });
      window.history.replaceState({}, "", "/");
      await loadAll();
    } catch (err) { notify(err.message); }
  }

  async function handleLogout() {
    await request("/api/logout", { method: "POST" }).catch(() => {});
    setSession(null);
    setPage("overview");
    window.history.replaceState({}, "", "/");
  }

  async function handleImpersonate(userRow) {
    try {
      await request(`/api/auth/impersonate/${userRow.id}`, { method: "POST" });
      window.history.replaceState({}, "", "/");
      notify(`Switched to ${userRow.full_name} (${userRow.role})`);
      await loadAll();
    } catch (err) {
      notify(err.message);
    }
  }

  async function handleStopImpersonation() {
    try {
      await request("/api/auth/stop-impersonation", { method: "POST" });
      window.history.replaceState({}, "", "/");
      notify("Returned to admin account");
      await loadAll();
    } catch (err) {
      notify(err.message);
    }
  }

  const roleGroups = useMemo(() => (session ? getRoleGroups(session.role) : []), [session?.role]);
  const roleItems = useMemo(() => (session ? flattenRoleItems(session.role) : []), [session?.role]);
  const activeItem = useMemo(
    () => roleItems.find((i) => i.id === page) || roleItems[0] || { id: "overview", label: "Dashboard", group: "Hospital", view: "overview", props: {} },
    [roleItems, page]
  );

  if (loading) {
    return <div style={{ padding: 32 }}><PageSkeleton /></div>;
  }

  // Split-Screen Modern Enterprise Login Hero
  if (!session) {
    return (
      <div className="login-split">
        <section className="login-hero">
          <div className="row" style={{ gap: 12 }}>
            <div className="brand-mark" style={{ width: 42, height: 42, fontSize: 15 }}>VN</div>
            <div>
              <div style={{ fontSize: 20, fontWeight: 800, letterSpacing: "-0.02em" }}>Vaidya Nidhi</div>
              <div style={{ fontSize: 12, color: "#94a3b8" }}>Multi-Tenant Hospital Operating System</div>
            </div>
          </div>

          <div style={{ maxWidth: 460 }}>
            <div className="badge" style={{ background: "rgba(45,212,191,0.16)", color: "#2dd4bf", marginBottom: 16 }}>
              <Sparkles size={12} /> Built for Modern Indian Hospitals
            </div>
            <h1 style={{ fontSize: 38, lineHeight: 1.12, fontWeight: 800, color: "#fff" }}>
              Run every ward, pharmacy, kitchen & payroll on one calm platform.
            </h1>
            <p style={{ color: "#94a3b8", fontSize: 14.5, marginTop: 14, lineHeight: 1.6 }}>
              Offline-first speed, Marathi/Hindi/English AI voice notes, formula-driven payroll with biometric sync, NABH safety, FHIR R4, and multi-hospital SaaS control.
            </p>
            <div className="grid grid-3 mt-3" style={{ gap: 10 }}>
              <div className="login-hero-stat"><div style={{ fontSize: 22, fontWeight: 800, color: "#2dd4bf" }}>30+</div><div style={{ fontSize: 11, color: "#94a3b8" }}>Roles & Sub-Roles</div></div>
              <div className="login-hero-stat"><div style={{ fontSize: 22, fontWeight: 800, color: "#2dd4bf" }}>10</div><div style={{ fontSize: 11, color: "#94a3b8" }}>Specialty Packs</div></div>
              <div className="login-hero-stat"><div style={{ fontSize: 22, fontWeight: 800, color: "#2dd4bf" }}>ABDM</div><div style={{ fontSize: 11, color: "#94a3b8" }}>FHIR R4 & NABH</div></div>
            </div>
          </div>

          <div className="row" style={{ gap: 16, fontSize: 12, color: "#64748b" }}>
            <span className="row" style={{ gap: 5 }}><ShieldCheck size={14} color="#2dd4bf" /> Strict Tenant Isolation</span>
            <span>·</span>
            <span>Chhatrapati Sambhajinagar Demo Edition</span>
          </div>
        </section>

        <section className="login-form-side">
          <div className="login-mobile-brand">
            <div className="brand-mark" style={{ width: 38, height: 38, fontSize: 14 }}>VN</div>
            <div>
              <div style={{ fontSize: 18, fontWeight: 800, color: "var(--ink)", lineHeight: 1.15 }}>Vaidya Nidhi</div>
              <div style={{ fontSize: 11.5, color: "var(--ink-muted)" }}>Multi-Tenant Hospital Operating System</div>
            </div>
          </div>
          <div className="card login-card">
            <h2 style={{ fontSize: 22 }}>Sign in to your workspace</h2>
            <p className="muted mt-1">Enter your hospital code and staff credentials</p>
            <form onSubmit={handleLogin} className="grid mt-3" style={{ gap: 12 }}>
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
              <button className="btn btn-primary mt-1" type="submit" style={{ padding: "10px" }}>{t(lang, "sign_in")}</button>
            </form>

            <DepartmentDemoLogin onQuickLogin={quickLogin} />
          </div>
        </section>
        {toast && <div className="toast-float">{toast}</div>}
      </div>
    );
  }

  const p = activeItem.props || {};
  const view = activeItem.view;
  const isAdminLike = ["SuperAdmin", "HospitalAdmin", "MedicalSuperintendent"].includes(session.role);
  const inSubApp = isAdminLike && activeItem.group === "Department App";

  return (
    <div className="shell">
      <div className={`sidebar-backdrop ${menuOpen ? "open" : ""}`} onClick={() => setMenuOpen(false)} />
      <aside className={`sidebar ${collapsed ? "collapsed" : ""} ${menuOpen ? "mobile-open" : ""}`}>
        <div className="brand">
          <div className="row" style={{ flexWrap: "nowrap", minWidth: 0, flex: 1 }}>
            <div className="brand-mark">VN</div>
            <div className="brand-text" style={{ minWidth: 0 }}>
              <div className="brand-name">Vaidya Nidhi</div>
              <div className="brand-sub">{session.tenant_name}</div>
            </div>
          </div>
          <button className="sidebar-collapse-btn" type="button" title={collapsed ? "Expand sidebar" : "Collapse sidebar"} onClick={() => setCollapsed((c) => !c)}>
            {collapsed ? <PanelLeftOpen size={15} /> : <PanelLeftClose size={15} />}
          </button>
          <button className="btn mobile-menu-btn mobile-close-btn btn-icon" type="button" aria-label="Close navigation menu" onClick={() => setMenuOpen(false)}><X size={16} /></button>
        </div>

        <div className="sidebar-scroll">
          {roleGroups.map((g) => {
            const isGroupCollapsed = Boolean(collapsedGroups[g.group]);
            return (
              <div key={g.group} className="nav-group">
                <button
                  type="button"
                  className="nav-group-btn"
                  onClick={() => setCollapsedGroups((prev) => ({ ...prev, [g.group]: !prev[g.group] }))}
                >
                  <span>{g.group}</span>
                  {isGroupCollapsed ? <ChevronRight size={12} /> : <ChevronDown size={12} />}
                </button>
                {!isGroupCollapsed && g.items.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    title={item.label}
                    className={`nav-btn ${activeItem.id === item.id ? "active" : ""}`}
                    onClick={() => navigate(item.id)}
                  >
                    <NavIcon id={item.id} view={item.view} size={16} />
                    <span className="nav-label">{item.label}</span>
                  </button>
                ))}
              </div>
            );
          })}
        </div>

        <div className="sidebar-footer">
          <div className="sidebar-user-meta">
            <div style={{ fontWeight: 600, fontSize: 12.5, color: "#f1f5f9", whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>{session.full_name}</div>
            <div style={{ fontSize: 11, color: "#94a3b8" }}>{session.sub_role || session.role}</div>
          </div>
        </div>
      </aside>

      <div className="main">
        {session.impersonated_by && (
          <div className="impersonate-banner">
            <span>Viewing as <strong>{session.full_name}</strong> ({session.role}) · {session.tenant_name}</span>
            <button type="button" className="btn" style={{ padding: "3px 10px", fontSize: 11.5 }} onClick={handleStopImpersonation}>
              ← Return to {session.impersonated_by} ({session.impersonated_role})
            </button>
          </div>
        )}
        {activeFireAlarms.length > 0 && (
          <div className="fire-alarm-banner">
            <span>
              🔥 <strong>CODE RED FIRE ALARM:</strong>{" "}
              {activeFireAlarms.map((a) => `${a.alarm_code} · ${a.zone_name} (${a.floor_label}) [${a.severity}]`).join("  |  ")}
            </span>
            {roleItems.some((i) => i.id === "fire_safety") && (
              <button type="button" className="btn" style={{ background: "#fff", color: "#991b1b", fontWeight: 700, padding: "3px 10px", fontSize: 11.5 }} onClick={() => navigate("fire_safety")}>
                Open Fire Safety →
              </button>
            )}
          </div>
        )}
        <header className="topbar">
          <div className="topbar-left">
            <button className="btn mobile-menu-btn btn-icon" type="button" aria-label="Open navigation menu" onClick={() => setMenuOpen(true)}><Menu size={17} /></button>
            {inSubApp && (
              <button type="button" className="btn topbar-admin-back" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => navigate("overview")}>← Admin</button>
            )}
            <div style={{ minWidth: 0, overflow: "hidden" }}>
              <div className="breadcrumb">
                <span className="breadcrumb-group">{activeItem.group}</span>
                <span className="breadcrumb-sep">/</span>
                <strong>{activeItem.label}</strong>
              </div>
            </div>
          </div>

          <div className="topbar-right">
            <button type="button" className="topbar-search" aria-label="Search patients or pages" onClick={() => setCmdOpen(true)}>
              <Search size={14} style={{ flexShrink: 0 }} />
              <span className="topbar-search-label">Search patients or pages...</span>
              <span className="kbd">Ctrl K</span>
            </button>

            <span className={`badge topbar-status-badge ${online ? "badge-ok" : "badge-warn"}`} style={{ fontSize: 10.5 }} title={online ? "Online" : `Offline (${pendingSync} pending)`}>
              <span className={`status-dot ${online ? "status-dot-live" : "status-dot-offline"}`} />
              <span className="topbar-status-text">{online ? "Live" : `Offline ${pendingSync}`}</span>
            </span>
            {isAdminLike && session.role !== "SuperAdmin" && <AppSwitcher onNavigate={navigate} />}
            <NotificationBell onNavigate={navigate} />
            <button type="button" className="btn btn-icon btn-ghost topbar-refresh-btn" title="Refresh data" onClick={loadAll}><RefreshCw size={15} /></button>
            <ProfileMenu
              session={session}
              theme={theme}
              lang={lang}
              languages={languages}
              onToggleTheme={() => setTheme(theme === "light" ? "dark" : "light")}
              onChangeLang={(c) => { setLang(c); saveLang(c); }}
              onLogout={handleLogout}
              notify={notify}
            />
          </div>
        </header>

        <main className="content">
          <Suspense fallback={<PageSkeleton />}>
            {(view === "overview" || view === "dashboard") && !["Patient", "Family"].includes(session.role) && (
              <RoleDashboard
                session={session}
                kpi={kpi}
                admissions={admissions}
                quickActions={roleItems.filter((i) => i.id !== activeItem.id && i.view !== "myspace").slice(0, 6)}
                onNavigate={navigate}
              />
            )}
            {view === "hr" && <HrAppPages section={p.section || "dashboard"} unitScope={p.unitScope || ""} session={session} notify={notify} />}
            {view === "hrextras" && <HrExtrasPages section={p.section || "history"} session={session} notify={notify} />}
            {view === "extras" && <ModuleExtrasPages mode={p.mode || "wastage"} notify={notify} />}
            {view === "parity" && <V15ParityPages section={p.section || "tariffs"} session={session} notify={notify} />}
            {view === "opsplus" && <OpsPlusPages notify={notify} />}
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
            {view === "users" && <UsersPage users={users} tenants={tenants} session={session} onRefresh={loadAll} onImpersonate={handleImpersonate} notify={notify} />}
            {view === "integrations" && <IntegrationsPage providers={providers} onRefresh={loadAll} notify={notify} />}
            {view === "tenant_settings" && <TenantSettingsPage session={session} notify={notify} />}
            {view === "fire_safety" && <FireSafetyPage session={session} onAlarmChanged={setActiveFireAlarms} notify={notify} />}
            {view === "onboarding" && <OnboardingGuidePage session={session} onNavigate={navigate} notify={notify} />}
            {view === "plans" && <PlansUpgradePage session={session} onRefresh={loadAll} notify={notify} />}
            {view === "specialties" && <SpecialtiesPage packs={packs} session={session} onRefresh={loadAll} onNavigate={navigate} notify={notify} />}
            {view === "superadmin" && session.role === "SuperAdmin" && <SuperAdminPage tenants={tenants} initialTab={p.tab || ""} onRefresh={loadAll} notify={notify} />}
          </Suspense>
        </main>
      </div>

      <CommandPalette
        open={cmdOpen}
        onClose={() => setCmdOpen(false)}
        navItems={roleItems.map((i) => ({ id: i.id, icon: "", label: `${i.group} › ${i.label}` }))}
        patients={patients}
        onNavigate={(id) => navigate(id)}
        onSelectPatient={(pt) => setPatient360(pt)}
      />

      <Patient360Drawer patient={patient360} onClose={() => setPatient360(null)} />

      {toast && <div className="toast-float">{toast}</div>}
    </div>
  );
}
