import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { KPI, StatusBadge } from "../../components/ui.jsx";

export function PatientAppPages({ section = "home", session }) {
  const [locker, setLocker] = useState({ visits: [], reports: [] });
  const [care, setCare] = useState([]);

  useEffect(() => {
    request("/api/mobile/consumer/locker").then((d) => setLocker(d || { visits: [], reports: [] })).catch(() => {});
    request("/api/mobile/consumer/care-items").then((d) => setCare(Array.isArray(d) ? d : d?.items || [])).catch(() => {});
  }, [section]);

  if (section === "home") {
    return (
      <div className="grid" style={{ gap: 16 }}>
        <div className="grid grid-3">
          <KPI label="Past Visits" value={(locker.visits || []).length} sub={session.tenant_name} />
          <KPI label="Lab & Scan Reports" value={(locker.reports || []).length} sub="Digital reports" />
          <KPI label="Health Trackers" value={care.length} sub="Vaccines, pills & ABHA" />
        </div>
        <div className="card">
          <h3>Welcome, {session.full_name}</h3>
          <p className="muted mt-1">View your visits, prescriptions, lab reports, family vaccines, pill reminders, and ABHA cards from the sidebar.</p>
          <a className="btn btn-primary mt-2" style={{ display: "inline-block" }} href="/api/pdf/sample/health-locker" target="_blank" rel="noreferrer">Download Health Summary PDF</a>
        </div>
      </div>
    );
  }
  if (section === "visits") {
    return (
      <div className="card table-wrap">
        <h3>Past Visits & Prescriptions</h3>
        <table className="table mt-2">
          <thead><tr><th>Date</th><th>Doctor</th><th>Complaint</th><th>Status</th></tr></thead>
          <tbody>
            {(locker.visits || []).map((v, i) => <tr key={i}><td>{v.visit_date || "—"}</td><td>{v.doctor_username || "Doctor"}</td><td>{v.chief_complaint || "—"}</td><td><StatusBadge status={v.status || "Completed"} /></td></tr>)}
            {(locker.visits || []).length === 0 && <tr><td colSpan={4} className="muted">No past hospital visits linked yet.</td></tr>}
          </tbody>
        </table>
      </div>
    );
  }
  if (section === "reports") {
    return (
      <div className="card table-wrap">
        <h3>Lab & Scan Reports</h3>
        <table className="table mt-2">
          <thead><tr><th>Test</th><th>Type</th><th>Status</th></tr></thead>
          <tbody>
            {(locker.reports || []).map((r, i) => <tr key={i}><td>{r.test_name || "Report"}</td><td>{r.order_kind || "LIS"}</td><td><StatusBadge status={r.status || "Verified"} /></td></tr>)}
            {(locker.reports || []).length === 0 && <tr><td colSpan={3} className="muted">No lab or scan reports yet.</td></tr>}
          </tbody>
        </table>
      </div>
    );
  }
  if (section === "vaccines" || section === "pills" || section === "abha") {
    const kindMap = { vaccines: "Vaccine", pills: "PillReminder", abha: "ABHACard" };
    const titleMap = { vaccines: "Family Vaccination Tracker", pills: "Daily Pill Reminders", abha: "Family ABHA Cards" };
    const rows = care.filter((c) => c.kind === kindMap[section]);
    return (
      <div className="card table-wrap">
        <h3>{titleMap[section]}</h3>
        <table className="table mt-2">
          <thead><tr><th>Member</th><th>Title</th><th>Schedule / Info</th><th>Status</th></tr></thead>
          <tbody>
            {rows.map((r) => <tr key={r.id}><td>{r.member_name}</td><td><strong>{r.title}</strong></td><td>{r.schedule_info}</td><td><StatusBadge status={r.status} /></td></tr>)}
            {rows.length === 0 && <tr><td colSpan={4} className="muted">No items added yet. Use the Vaidya Nidhi mobile app to sync live entries.</td></tr>}
          </tbody>
        </table>
      </div>
    );
  }
  return (
    <div className="card">
      <h3>Bills & Hospital Help</h3>
      <p className="muted mt-1">Contact <strong>{session.tenant_name}</strong> front desk for billing receipts, discharge copies, or appointment support.</p>
      <a className="btn btn-primary mt-2" style={{ display: "inline-block" }} href="/api/pdf/sample/invoice" target="_blank" rel="noreferrer">Download Sample Receipt PDF</a>
    </div>
  );
}
