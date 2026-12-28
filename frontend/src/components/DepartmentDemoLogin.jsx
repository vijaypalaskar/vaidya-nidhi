import { useMemo, useState } from "react";

const DEPT_ROLES = [
  {
    dept: "Plans & Licensing",
    roles: [
      { label: "Enterprise SaaS", roleKey: "HospitalAdmin", sub: "Endoworld · All Packs", slug: "endoworld", user: "endo.admin" },
      { label: "Pro SaaS", roleKey: "HospitalAdmin", sub: "Apex Care · 10 Packs", slug: "apexcare", user: "apex.admin" },
      { label: "Starter SaaS", roleKey: "HospitalAdmin", sub: "Khandagle · 3 Packs", slug: "khandagle", user: "khandagle.admin" },
      { label: "Pharmacy SaaS", roleKey: "Pharmacist", sub: "Shree Ganesh Medical", slug: "medstore", user: "medstore.admin" },
      { label: "Hospital One-Time + AMC", roleKey: "HospitalAdmin", sub: "Siddharth · ₹3.5L + AMC", slug: "siddharth", user: "siddharth.admin" },
      { label: "Medical One-Time + AMC", roleKey: "Pharmacist", sub: "CarePlus · ₹75k + AMC", slug: "caremed", user: "caremed.admin" },
      { label: "Hospital Lease / Rent", roleKey: "HospitalAdmin", sub: "CityLife · ₹18k/mo Lease", slug: "citylife", user: "citylife.admin" },
      { label: "Pharmacy Lease / Rent", roleKey: "Pharmacist", sub: "Metro · ₹3.5k/mo Rent", slug: "leasemed", user: "leasemed.admin" },
      { label: "Super Admin", roleKey: "SuperAdmin", sub: "Platform Owner", slug: "platform", user: "super.admin" },
    ],
  },
  {
    dept: "Leadership",
    roles: [
      { label: "Hospital Admin", roleKey: "HospitalAdmin", sub: "Director", slug: "endoworld", user: "endo.admin" },
      { label: "Super Admin", roleKey: "SuperAdmin", sub: "Platform Owner", slug: "platform", user: "super.admin" },
      { label: "Med. Superintendent", roleKey: "MedicalSuperintendent", sub: "Clinical Head", slug: "endoworld", user: "medsup.ewh" },
    ],
  },
  {
    dept: "Doctors & OT",
    roles: [
      { label: "Doctor", roleKey: "Doctor", sub: "Senior Consultant · Cardiology", slug: "endoworld", user: "dr.deshmukh" },
      { label: "Assistant Doctor", roleKey: "AssistantDoctor", sub: "RMO · Emergency", slug: "endoworld", user: "rmo.ewh" },
      { label: "Anesthetist", roleKey: "Anesthetist", sub: "OT & ICU", slug: "endoworld", user: "anesth.ewh" },
      { label: "Physiotherapist", roleKey: "Physiotherapist", sub: "Rehab", slug: "endoworld", user: "physio.ewh" },
    ],
  },
  {
    dept: "Nursing",
    roles: [
      { label: "Nursing Head", roleKey: "NursingHead", sub: "Matron / Admin", slug: "endoworld", user: "matron.ewh" },
      { label: "Nurse", roleKey: "Nurse", sub: "ICU Sister", slug: "endoworld", user: "nurse.ewh" },
    ],
  },
  {
    dept: "Pathology",
    roles: [
      { label: "Lab Tech", roleKey: "LabTech", sub: "Chief Pathologist", slug: "endoworld", user: "lab.ewh" },
      { label: "Phlebotomist", roleKey: "Phlebotomist", sub: "Sample Pickup", slug: "endoworld", user: "phleb.ewh" },
    ],
  },
  {
    dept: "Radiology",
    roles: [
      { label: "Radiologist", roleKey: "Radiologist", sub: "MD Radiology", slug: "endoworld", user: "radio.ewh" },
    ],
  },
  {
    dept: "Pharmacy",
    roles: [
      { label: "Pharmacist", roleKey: "Pharmacist", sub: "Chief Medical Store", slug: "endoworld", user: "pharma.ewh" },
      { label: "Store Manager", roleKey: "StoreManager", sub: "Central Store", slug: "endoworld", user: "store.ewh" },
    ],
  },
  {
    dept: "Canteen",
    roles: [
      { label: "Canteen Staff", roleKey: "CanteenStaff", sub: "Manager & Kitchen P&L", slug: "endoworld", user: "canteen.ewh" },
      { label: "Dietitian", roleKey: "Dietitian", sub: "Ward Diet Rules", slug: "endoworld", user: "diet.ewh" },
    ],
  },
  {
    dept: "Front & Billing",
    roles: [
      { label: "Reception", roleKey: "Reception", sub: "OPD & Smart Queue", slug: "endoworld", user: "frontdesk.ewh" },
      { label: "Billing", roleKey: "Billing", sub: "Invoices & Claims", slug: "endoworld", user: "billing.ewh" },
      { label: "Cashier", roleKey: "Cashier", sub: "Shift Drawer", slug: "endoworld", user: "cashier.ewh" },
      { label: "TPA Desk", roleKey: "TPADesk", sub: "Cashless & MJPJAY", slug: "endoworld", user: "tpa.ewh" },
    ],
  },
  {
    dept: "HR & Accounts",
    roles: [
      { label: "HR", roleKey: "HR", sub: "Payroll & Biometric", slug: "endoworld", user: "hr.ewh" },
      { label: "Accountant", roleKey: "Accountant", sub: "Tally & Ledger", slug: "endoworld", user: "acct.ewh" },
      { label: "MRD", roleKey: "MRD", sub: "Medical Records", slug: "endoworld", user: "mrd.ewh" },
    ],
  },
  {
    dept: "Facility & Ops",
    roles: [
      { label: "Biomedical Engineer", roleKey: "BiomedicalEngineer", sub: "AMC & MGPS", slug: "endoworld", user: "biomed.ewh" },
      { label: "Security", roleKey: "Security", sub: "Gate & SOS", slug: "endoworld", user: "guard.ewh" },
      { label: "Housekeeping", roleKey: "Housekeeping", sub: "Cleaning & BMW", slug: "endoworld", user: "hk.ewh" },
      { label: "AmbulanceDriver", roleKey: "AmbulanceDriver", sub: "Driver / EMT", slug: "endoworld", user: "amb.ewh" },
    ],
  },
  {
    dept: "Patient & GP",
    roles: [
      { label: "Patient", roleKey: "Patient", sub: "Health Locker", slug: "endoworld", user: "patient.demo" },
      { label: "Family", roleKey: "Family", sub: "Caregiver", slug: "endoworld", user: "family.demo" },
      { label: "ReferringGP", roleKey: "ReferringGP", sub: "External Clinic", slug: "endoworld", user: "gp.ewh" },
    ],
  },
];

export function DepartmentDemoLogin({ onQuickLogin }) {
  const [activeDept, setActiveDept] = useState("All");
  const [query, setQuery] = useState("");

  const allUnique = useMemo(() => {
    const seen = new Set();
    const out = [];
    for (const d of DEPT_ROLES) {
      for (const r of d.roles) {
        const key = `${r.slug}:${r.user}`;
        if (!seen.has(key)) {
          seen.add(key);
          out.push({ ...r, dept: d.dept });
        }
      }
    }
    return out;
  }, []);

  const visibleRoles = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (q) {
      return allUnique.filter((r) =>
        `${r.label} ${r.roleKey} ${r.sub} ${r.user} ${r.slug} ${r.dept}`.toLowerCase().includes(q)
      );
    }
    if (activeDept === "All") return allUnique;
    return (DEPT_ROLES.find((d) => d.dept === activeDept)?.roles || []);
  }, [activeDept, query, allUnique]);

  return (
    <div className="mt-3" style={{ borderTop: "1px solid var(--border)", paddingTop: 12 }}>
      <div className="between" style={{ marginBottom: 8 }}>
        <span className="muted" style={{ fontSize: 11, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.05em" }}>
          Quick Demo Access · {allUnique.length} Accounts (Starter / Pro / Enterprise)
        </span>
      </div>
      <input
        className="input"
        style={{ padding: "6px 10px", fontSize: 12, marginBottom: 8 }}
        placeholder="Search role, dept or username (e.g. Phlebotomist, Doctor, Ambulance, Starter)..."
        value={query}
        onChange={(e) => setQuery(e.target.value)}
      />
      {!query.trim() && (
        <div className="demo-dept-tabs">
          <button
            type="button"
            className={`btn ${activeDept === "All" ? "btn-primary" : ""}`}
            style={{ fontSize: 10.8, padding: "3px 8px", borderRadius: 999 }}
            onClick={() => setActiveDept("All")}
          >
            All ({allUnique.length})
          </button>
          {DEPT_ROLES.map((d) => (
            <button
              key={d.dept}
              type="button"
              className={`btn ${activeDept === d.dept ? "btn-primary" : ""}`}
              style={{ fontSize: 10.8, padding: "3px 8px", borderRadius: 999 }}
              onClick={() => setActiveDept(d.dept)}
            >
              {d.dept}
            </button>
          ))}
        </div>
      )}
      <div
        className="grid"
        style={{
          gridTemplateColumns: "repeat(auto-fit, minmax(min(100%, 165px), 1fr))",
          gap: 6,
          maxHeight: activeDept === "All" || query.trim() ? 220 : "none",
          overflowY: activeDept === "All" || query.trim() ? "auto" : "visible",
          paddingRight: 2,
        }}
      >
        {visibleRoles.map((r) => (
          <button
            key={`${r.slug}:${r.user}`}
            type="button"
            className="btn"
            style={{ flexDirection: "column", alignItems: "flex-start", padding: "7px 10px", gap: 1, textAlign: "left" }}
            onClick={() => onQuickLogin(r.slug, r.user)}
          >
            <strong style={{ fontSize: 11.8 }}>{r.label}</strong>
            <span className="muted" style={{ fontSize: 10.2 }}>{r.sub} · {r.user}</span>
          </button>
        ))}
        {visibleRoles.length === 0 && (
          <div className="muted" style={{ fontSize: 12, padding: 8 }}>No matching demo account found.</div>
        )}
      </div>
    </div>
  );
}
