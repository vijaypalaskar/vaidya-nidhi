import { useState } from "react";

const DEPT_ROLES = [
  {
    dept: "Leadership",
    roles: [
      { label: "Hospital Admin", sub: "Director", slug: "endoworld", user: "endo.admin" },
      { label: "Super Admin", sub: "Platform Owner", slug: "platform", user: "super.admin" },
      { label: "Med. Superintendent", sub: "Clinical Head", slug: "endoworld", user: "medsup.ewh" },
    ],
  },
  {
    dept: "Doctors & OT",
    roles: [
      { label: "Senior Consultant", sub: "Cardiology", slug: "endoworld", user: "dr.deshmukh" },
      { label: "RMO / Asst Doc", sub: "Emergency", slug: "endoworld", user: "rmo.ewh" },
      { label: "Anesthetist", sub: "OT & ICU", slug: "endoworld", user: "anesth.ewh" },
      { label: "Physiotherapist", sub: "Rehab", slug: "endoworld", user: "physio.ewh" },
    ],
  },
  {
    dept: "Nursing",
    roles: [
      { label: "Matron (Head)", sub: "Nursing Admin", slug: "endoworld", user: "matron.ewh" },
      { label: "ICU Sister", sub: "Critical Care", slug: "endoworld", user: "nurse.ewh" },
    ],
  },
  {
    dept: "Pathology",
    roles: [
      { label: "Pathology / Lab", sub: "Chief Pathologist", slug: "endoworld", user: "lab.ewh" },
      { label: "Phlebotomist", sub: "Sample Pickup", slug: "endoworld", user: "phleb.ewh" },
    ],
  },
  {
    dept: "Radiology",
    roles: [
      { label: "Radiologist", sub: "MD Radiology", slug: "endoworld", user: "radio.ewh" },
    ],
  },
  {
    dept: "Pharmacy",
    roles: [
      { label: "Chief Pharmacist", sub: "Medical Store", slug: "endoworld", user: "pharma.ewh" },
      { label: "Store Manager", sub: "Central Store", slug: "endoworld", user: "store.ewh" },
    ],
  },
  {
    dept: "Canteen",
    roles: [
      { label: "Canteen Manager", sub: "Kitchen & P&L", slug: "endoworld", user: "canteen.ewh" },
      { label: "Dietitian", sub: "Ward Diet Rules", slug: "endoworld", user: "diet.ewh" },
    ],
  },
  {
    dept: "Front & Billing",
    roles: [
      { label: "Front Desk", sub: "OPD & Queue", slug: "endoworld", user: "frontdesk.ewh" },
      { label: "Billing Exec", sub: "Invoices", slug: "endoworld", user: "billing.ewh" },
      { label: "Cashier", sub: "Shift Drawer", slug: "endoworld", user: "cashier.ewh" },
      { label: "TPA / MJPJAY", sub: "Cashless Desk", slug: "endoworld", user: "tpa.ewh" },
    ],
  },
  {
    dept: "HR & Accounts",
    roles: [
      { label: "HR Manager", sub: "Payroll & Bio", slug: "endoworld", user: "hr.ewh" },
      { label: "Accountant", sub: "Tally & Ledger", slug: "endoworld", user: "acct.ewh" },
      { label: "MRD Officer", sub: "Medical Records", slug: "endoworld", user: "mrd.ewh" },
    ],
  },
  {
    dept: "Facility & Ops",
    roles: [
      { label: "Biomedical Eng.", sub: "AMC & MGPS", slug: "endoworld", user: "biomed.ewh" },
      { label: "Security", sub: "Gate & SOS", slug: "endoworld", user: "guard.ewh" },
      { label: "Housekeeping", sub: "Cleaning & BMW", slug: "endoworld", user: "hk.ewh" },
      { label: "Ambulance", sub: "Driver / EMT", slug: "endoworld", user: "amb.ewh" },
    ],
  },
  {
    dept: "Patient & GP",
    roles: [
      { label: "Patient", sub: "Health Locker", slug: "endoworld", user: "patient.demo" },
      { label: "Family", sub: "Caregiver", slug: "endoworld", user: "family.demo" },
      { label: "Referring GP", sub: "External Clinic", slug: "endoworld", user: "gp.ewh" },
    ],
  },
];

export function DepartmentDemoLogin({ onQuickLogin }) {
  const [activeDept, setActiveDept] = useState("Leadership");
  const current = DEPT_ROLES.find((d) => d.dept === activeDept) || DEPT_ROLES[0];

  return (
    <div className="mt-3" style={{ borderTop: "1px solid var(--border)", paddingTop: 12 }}>
      <div className="between" style={{ marginBottom: 8 }}>
        <span className="muted" style={{ fontSize: 11.5, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.05em" }}>
          Quick Demo Access · 30 Roles by Department
        </span>
      </div>
      <div className="demo-dept-tabs">
        {DEPT_ROLES.map((d) => (
          <button
            key={d.dept}
            type="button"
            className={`btn ${activeDept === d.dept ? "btn-primary" : ""}`}
            style={{ fontSize: 11, padding: "3px 8px", borderRadius: 999 }}
            onClick={() => setActiveDept(d.dept)}
          >
            {d.dept}
          </button>
        ))}
      </div>
      <div className="grid" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(min(100%, 170px), 1fr))", gap: 6 }}>
        {current.roles.map((r) => (
          <button
            key={r.user}
            type="button"
            className="btn"
            style={{ flexDirection: "column", alignItems: "flex-start", padding: "7px 10px", gap: 1, textAlign: "left" }}
            onClick={() => onQuickLogin(r.slug, r.user)}
          >
            <strong style={{ fontSize: 12 }}>{r.label}</strong>
            <span className="muted" style={{ fontSize: 10.5 }}>{r.sub} · {r.user}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
