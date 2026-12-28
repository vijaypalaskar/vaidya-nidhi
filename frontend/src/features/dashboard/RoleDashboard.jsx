import { useEffect, useState } from "react";
import {
  Area, AreaChart, Bar, BarChart, CartesianGrid, Cell, Legend,
  Line, LineChart, Pie, PieChart, ResponsiveContainer, Tooltip, XAxis, YAxis,
} from "recharts";
import { request } from "../../lib/api.js";
import { DateRangeBar, buildDateQuery } from "../../components/DateRangeBar.jsx";
import { downloadFile } from "../../lib/download.js";
import { KPI } from "../../components/ui.jsx";

const COLORS = ["#0f766e", "#2563eb", "#d97706", "#dc2626", "#7c3aed", "#0891b2"];

function ChartCard({ title, sub, children }) {
  return (
    <div className="card" style={{ minWidth: 0 }}>
      <div className="between" style={{ marginBottom: 10 }}>
        <div>
          <h4 style={{ margin: 0 }}>{title}</h4>
          {sub && <div className="muted" style={{ fontSize: 11.5 }}>{sub}</div>}
        </div>
      </div>
      <div style={{ width: "100%", height: 240 }}>
        <ResponsiveContainer width="100%" height="100%">{children}</ResponsiveContainer>
      </div>
    </div>
  );
}

export function RoleDashboard({ session, kpi = {}, admissions = [], quickActions = [], onNavigate }) {
  const [range, setRange] = useState({ period: "all", from: "", to: "" });
  const [data, setData] = useState(null);

  useEffect(() => {
    const qs = buildDateQuery(range);
    request(`/api/analytics/dashboard${qs ? "?" + qs : ""}`).then(setData).catch(() => setData(null));
  }, [range.period, range.from, range.to]);

  const role = session.role;
  const s = data?.summary || {};
  const ops = data?.ops_counts || {};

  const isExec = ["SuperAdmin", "HospitalAdmin", "MedicalSuperintendent"].includes(role);
  const isBilling = ["Billing", "Cashier", "TPADesk", "Accountant"].includes(role);
  const isHR = role === "HR";
  const isCanteen = role === "CanteenStaff" || role === "Dietitian";
  const isPharma = role === "Pharmacist" || role === "StoreManager";
  const isLab = ["LabTech", "Radiologist", "Phlebotomist"].includes(role);
  const isDoctor = ["Doctor", "AssistantDoctor", "Anesthetist"].includes(role);
  const isNurse = ["Nurse", "NursingHead", "Physiotherapist"].includes(role);
  const isReception = role === "Reception";
  const isField = ["Security", "Housekeeping", "AmbulanceDriver"].includes(role);
  const isGP = role === "ReferringGP";
  const isMRDOrBio = role === "MRD" || role === "BiomedicalEngineer";

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="card" style={{ display: "flex", flexDirection: "column", gap: 12, padding: "14px 16px" }}>
        <div className="between" style={{ gap: 8 }}>
          <div>
            <h3 style={{ margin: 0 }}>Welcome, {session.full_name}</h3>
            <div className="row mt-1" style={{ gap: 8, flexWrap: "wrap", alignItems: "center" }}>
              <span className="muted" style={{ fontSize: 12.5 }}>
                {session.sub_role || role}{session.department ? ` · ${session.department}` : ""} · {session.tenant_name}
              </span>
              {session.plan_name && session.tenant_slug !== "platform" && !isGP && (
                <span className={`badge ${session.license_type === "OneTime" ? "badge-ok" : session.license_type === "Lease" ? "badge-warn" : "badge-brand"}`} style={{ fontSize: 10.5 }}>
                  {session.plan_name} · {session.license_type === "OneTime" ? "One-Time + AMC" : session.license_type === "Lease" ? "Lease" : "SaaS"}
                </span>
              )}
            </div>
          </div>
          {isGP && (
            <button type="button" className="btn btn-primary" onClick={() => onNavigate("opd")}>+ Refer New Patient</button>
          )}
        </div>
        {!isGP && !isField && <DateRangeBar period={range.period} from={range.from} to={range.to} onChange={setRange} />}
      </div>

      {/* Role-Strict KPI Strip — ZERO hospital revenue leakage to clinical/ops/GP roles! */}
      <div className="grid grid-4">
        {isExec && (
          <>
            <KPI label="Hospital Revenue" value={`₹${Number(s.hospital_revenue || kpi.revenue_inr || 0).toLocaleString("en-IN")}`} sub="Collected bills" />
            <KPI label="OPD Visits" value={s.opd_visits ?? kpi.opd_today ?? 0} sub={`${kpi.opd_waiting ?? 0} waiting now`} />
            <KPI label="Beds Occupied" value={`${kpi.beds_occupied ?? 0} / ${kpi.beds_total ?? 0}`} sub={`${admissions.length} active admissions`} />
            <KPI label="Pending Approvals" value={(ops.pending_leaves ?? 0) + (ops.pending_spec_requests ?? 0) + (ops.open_incidents ?? 0)} sub={`${ops.pending_leaves ?? 0} leaves · ${ops.open_incidents ?? 0} incidents`} />
          </>
        )}
        {isBilling && (
          <>
            <KPI label="Collected Revenue" value={`₹${Number(s.hospital_revenue || kpi.revenue_inr || 0).toLocaleString("en-IN")}`} sub="Selected period" />
            <KPI label="Pharmacy Sales" value={`₹${Number(s.pharmacy_sales || 0).toLocaleString("en-IN")}`} sub={`${s.pharmacy_orders ?? 0} orders`} />
            <KPI label="Canteen Sales" value={`₹${Number(s.canteen_sales || 0).toLocaleString("en-IN")}`} sub={`${s.canteen_orders ?? 0} orders`} />
            <KPI label="Active Admissions" value={admissions.length || kpi.beds_occupied || 0} sub="Discharge billing queue" />
          </>
        )}
        {isCanteen && (
          <>
            <KPI label="Canteen Sales" value={`₹${Number(s.canteen_sales || 0).toLocaleString("en-IN")}`} sub="Selected period" />
            <KPI label="Total Orders" value={s.canteen_orders ?? 0} sub="Meal & counter orders" />
            <KPI label="Special Diets" value={ops.special_diets ?? 0} sub="Diabetic / Renal / Soft / NPO" />
            <KPI label="Wastage Loss" value={`₹${Number(ops.wastage_loss_inr || 0).toLocaleString("en-IN")}`} sub="Logged kitchen loss" />
          </>
        )}
        {isPharma && (
          <>
            <KPI label="Pharmacy Sales" value={`₹${Number(s.pharmacy_sales || 0).toLocaleString("en-IN")}`} sub="Selected period" />
            <KPI label="Rx Orders" value={s.pharmacy_orders ?? 0} sub="Orders & prescriptions" />
            <KPI label="Low / Near-Expiry" value={((data?.pharmacy_stock_health || []).find((x) => x.name === "Low Stock")?.value || 0) + ((data?.pharmacy_stock_health || []).find((x) => x.name === "Near Expiry")?.value || 0)} sub="Needs action" />
            <KPI label="Short-Book Open" value={ops.shortbook_pending ?? 0} sub="Pending reorder items" />
          </>
        )}
        {isHR && (
          <>
            <KPI label="Total Active Staff" value={(data?.hr_unit_split || []).reduce((a, b) => a + Number(b.value || 0), 0)} sub="All 4 units synced" />
            <KPI label="Latest Payroll" value={`₹${Number((data?.hr_monthly_payroll || []).slice(-1)[0]?.net || 0).toLocaleString("en-IN")}`} sub="Monthly net payout" />
            <KPI label="Present Today" value={(data?.hr_attendance_today || []).find((x) => x.name === "Present")?.value || 0} sub="Biometric + Manual" />
            <KPI label="Pending Leaves" value={ops.pending_leaves ?? 0} sub="Awaiting HR action" />
          </>
        )}
        {isDoctor && (
          <>
            <KPI label="OPD Waiting" value={kpi.opd_waiting ?? 0} sub={`${s.opd_visits ?? 0} visits total`} />
            <KPI label="IPD Active Rounds" value={admissions.length || kpi.beds_occupied || 0} sub="Currently admitted" />
            <KPI label="My Latest Payout" value={`₹${Number((data?.hr_monthly_payroll || []).slice(-1)[0]?.net || 0).toLocaleString("en-IN")}`} sub="Personal statement" />
            <KPI label="Open Lab Results" value={(data?.diagnostics_by_status || []).find((x) => x.name === "PendingApproval")?.value || 0} sub="Awaiting sign-off" />
          </>
        )}
        {isNurse && (
          <>
            <KPI label="Active Admissions" value={admissions.length || kpi.beds_occupied || 0} sub="Under ward care" />
            <KPI label="Beds Occupied" value={`${kpi.beds_occupied ?? 0} / ${kpi.beds_total ?? 0}`} sub="Live floor status" />
            <KPI label="Active Porters" value={ops.active_porters ?? 0} sub="Wheelchair / stretcher" />
            <KPI label="Open Incidents" value={ops.open_incidents ?? 0} sub="Safety reporting" />
          </>
        )}
        {isReception && (
          <>
            <KPI label="OPD Today / Period" value={s.opd_visits ?? kpi.opd_today ?? 0} sub="Registered patients" />
            <KPI label="Waiting Queue" value={kpi.opd_waiting ?? 0} sub="In OPD lobby now" />
            <KPI label="Beds Available" value={Math.max(0, (kpi.beds_total ?? 0) - (kpi.beds_occupied ?? 0))} sub={`of ${kpi.beds_total ?? 0} total beds`} />
            <KPI label="Active Porters" value={ops.active_porters ?? 0} sub="Transport queue" />
          </>
        )}
        {isLab && (
          <>
            <KPI label="Total Lab/Scan Orders" value={(data?.diagnostics_by_kind || []).reduce((a, b) => a + Number(b.value || 0), 0)} sub="All departments" />
            <KPI label="Pending Approval" value={(data?.diagnostics_by_status || []).find((x) => x.name === "PendingApproval")?.value || 0} sub="Needs pathologist sign-off" />
            <KPI label="Ordered / Collected" value={(data?.diagnostics_by_status || []).filter((x) => ["Ordered", "SampleCollected"].includes(x.name)).reduce((a, b) => a + Number(b.value || 0), 0)} sub="In pipeline" />
            <KPI label="Team Active" value={(data?.hr_unit_split || []).find((u) => u.name === "Pathology")?.value || 0} sub="Pathology unit" />
          </>
        )}
        {isField && (
          <>
            <KPI label="Field Events Logged" value={(data?.field_events_by_category || []).reduce((a, b) => a + Number(b.value || 0), 0)} sub="Gate / Hygiene / Trip logs" />
            <KPI label="Active Porter Tasks" value={ops.active_porters ?? 0} sub="Pending completion" />
            <KPI label="Code Violet SOS" value={ops.active_sos ?? 0} sub={ops.active_sos > 0 ? "Action required!" : "All clear"} />
            <KPI label="Open Incidents" value={ops.open_incidents ?? 0} sub="Escalated tickets" />
          </>
        )}
        {isMRDOrBio && (
          <>
            <KPI label="Statutory Licenses" value={(data?.licenses_by_status || []).reduce((a, b) => a + Number(b.value || 0), 0)} sub="Tracked in vault" />
            <KPI label="Expiring / Expired" value={(data?.licenses_by_status || []).filter((x) => x.name !== "Active").reduce((a, b) => a + Number(b.value || 0), 0)} sub="Needs renewal" />
            <KPI label="Open Safety Incidents" value={ops.open_incidents ?? 0} sub="NABH tracker" />
            <KPI label="Active Admissions" value={admissions.length || 0} sub="Current MRD files" />
          </>
        )}
        {isGP && (
          <>
            <KPI label="Total Referrals" value={data?.gp_summary?.total_referred ?? 0} sub="Connected OPD visits" />
            <KPI label="Waiting / Scheduled" value={data?.gp_summary?.waiting ?? 0} sub="At hospital now" />
            <KPI label="Completed Visits" value={data?.gp_summary?.completed ?? 0} sub="Consultation done" />
            <KPI label="Partner Hospital" value={session.tenant_slug} sub={session.tenant_name} />
          </>
        )}
      </div>

      {/* Quick Actions + Role-Specific Instant Exports */}
      {quickActions.length > 0 && (
        <div className="card" style={{ padding: "12px 16px" }}>
          <div className="between" style={{ marginBottom: 8 }}>
            <div className="muted" style={{ fontSize: 11, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.06em" }}>Quick Actions & Reports</div>
            <div className="row" style={{ gap: 6 }}>
              {isExec && (
                <>
                  <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => downloadFile("/api/ops/compliance/nabh-dossier-pdf", "nabh-audit-dossier.pdf")}>📄 NABH PDF</button>
                  <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => downloadFile("/api/finance/excel.xlsx", "hospital-finance.xlsx")}>⬇ Finance .xlsx</button>
                </>
              )}
              {isBilling && <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => downloadFile("/api/finance/excel.xlsx", "billing-report.xlsx")}>⬇ Billing .xlsx</button>}
              {isHR && <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => downloadFile("/api/hr/excel/payroll.xlsx", "payroll-report.xlsx")}>⬇ Payroll .xlsx</button>}
              {isPharma && <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => downloadFile("/api/pharmacy/excel.xlsx", "pharmacy-report.xlsx")}>⬇ Stock .xlsx</button>}
              {isCanteen && <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => downloadFile("/api/ops/canteen/excel.xlsx", "canteen-report.xlsx")}>⬇ Canteen .xlsx</button>}
            </div>
          </div>
          <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
            {quickActions.slice(0, 6).map((a) => (
              <button key={a.id} type="button" className="btn btn-primary" style={{ fontSize: 12.5, padding: "7px 14px" }} onClick={() => onNavigate(a.id)}>
                {a.icon} {a.label}
              </button>
            ))}
          </div>
        </div>
      )}

      {/* Actionable Operational Alerts Strip (Exec / HR / Pharma / Billing / Field) */}
      {(isExec || isHR || isPharma || isField) && (
        <div className="grid grid-4" style={{ gap: 10 }}>
          {(ops.active_sos ?? 0) > 0 && (
            <button type="button" className="card" style={{ borderLeft: "4px solid #dc2626", textAlign: "left", cursor: "pointer", padding: "10px 14px" }} onClick={() => onNavigate("sec/home")}>
              <strong style={{ color: "#b91c1c" }}>🚨 {ops.active_sos} Active Code Violet SOS</strong>
              <div className="muted" style={{ fontSize: 11.5 }}>Tap to respond immediately</div>
            </button>
          )}
          {(ops.pending_leaves ?? 0) > 0 && (isExec || isHR) && (
            <button type="button" className="card" style={{ borderLeft: "4px solid #d97706", textAlign: "left", cursor: "pointer", padding: "10px 14px" }} onClick={() => onNavigate("hr/leaves")}>
              <strong>🌴 {ops.pending_leaves} Leave Request(s)</strong>
              <div className="muted" style={{ fontSize: 11.5 }}>Pending HR approval</div>
            </button>
          )}
          {(ops.pending_spec_requests ?? 0) > 0 && isExec && (
            <button type="button" className="card" style={{ borderLeft: "4px solid #0284c7", textAlign: "left", cursor: "pointer", padding: "10px 14px" }} onClick={() => onNavigate(role === "SuperAdmin" ? "superadmin" : "specialties")}>
              <strong>🧩 {ops.pending_spec_requests} Specialty Request(s)</strong>
              <div className="muted" style={{ fontSize: 11.5 }}>Awaiting approval</div>
            </button>
          )}
          {(ops.shortbook_pending ?? 0) > 0 && (isExec || isPharma) && (
            <button type="button" className="card" style={{ borderLeft: "4px solid #0f766e", textAlign: "left", cursor: "pointer", padding: "10px 14px" }} onClick={() => onNavigate("pharmacy/shortbook")}>
              <strong>📌 {ops.shortbook_pending} Short-Book Items</strong>
              <div className="muted" style={{ fontSize: 11.5 }}>Reorder wish-list open</div>
            </button>
          )}
        </div>
      )}

      {/* Strictly Role-Scoped Interactive Charts */}
      {data && (
        <div className="grid grid-2" style={{ gap: 16 }}>
          {isExec && (
            <>
              <ChartCard title="Hospital Revenue Mix" sub="Bills, Medical Store & Canteen">
                <PieChart>
                  <Pie data={data.revenue_mix || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.revenue_mix || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} /><Legend />
                </PieChart>
              </ChartCard>
              <ChartCard title="Ward Bed Occupancy" sub="Live floor status">
                <BarChart data={data.beds_by_ward || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="ward" fontSize={10} /><YAxis fontSize={11} />
                  <Tooltip /><Legend />
                  <Bar dataKey="occupied" stackId="a" name="Occupied" fill="#dc2626" isAnimationActive={false} />
                  <Bar dataKey="cleaning" stackId="a" name="Cleaning" fill="#d97706" isAnimationActive={false} />
                  <Bar dataKey="available" stackId="a" name="Available" fill="#0f766e" isAnimationActive={false} />
                </BarChart>
              </ChartCard>
              <ChartCard title="7-Day OPD Visit Trend" sub="Daily patient footfall">
                <AreaChart data={data.opd_daily_trend || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="day" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip />
                  <Area type="monotone" dataKey="visits" name="OPD Visits" stroke="#0284c7" fill="#bae6fd" strokeWidth={2.5} isAnimationActive={false} />
                </AreaChart>
              </ChartCard>
              <ChartCard title="Revenue by Payer Type" sub="Self, TPA, MJPJAY & Corporate">
                <PieChart>
                  <Pie data={data.billing_by_payer || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.billing_by_payer || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} /><Legend />
                </PieChart>
              </ChartCard>
            </>
          )}

          {isBilling && (
            <>
              <ChartCard title="Monthly Billed vs. Collected" sub="Invoices trend">
                <BarChart data={data.billing_by_month || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="month" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} /><Legend />
                  <Bar dataKey="billed" name="Billed ₹" fill="#2563eb" radius={[4, 4, 0, 0]} isAnimationActive={false} />
                  <Bar dataKey="collected" name="Collected ₹" fill="#0f766e" radius={[4, 4, 0, 0]} isAnimationActive={false} />
                </BarChart>
              </ChartCard>
              <ChartCard title="Revenue by Payer Type" sub="Self, TPA, MJPJAY & Corporate">
                <PieChart>
                  <Pie data={data.billing_by_payer || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.billing_by_payer || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} /><Legend />
                </PieChart>
              </ChartCard>
            </>
          )}

          {isHR && (
            <>
              <ChartCard title="Monthly Payroll Payout Trend" sub="Gross vs. Net Salary">
                <LineChart data={data.hr_monthly_payroll || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="month" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} /><Legend />
                  <Line type="monotone" dataKey="gross" name="Gross ₹" stroke="#2563eb" strokeWidth={2.5} isAnimationActive={false} />
                  <Line type="monotone" dataKey="net" name="Net ₹" stroke="#0f766e" strokeWidth={2.5} isAnimationActive={false} />
                </LineChart>
              </ChartCard>
              <ChartCard title="Staff Distribution by Unit" sub="Hospital, Canteen, Pathology & Pharmacy">
                <PieChart>
                  <Pie data={data.hr_unit_split || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.hr_unit_split || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip /><Legend />
                </PieChart>
              </ChartCard>
              <ChartCard title="Today's Attendance Status" sub="Biometric + manual marks">
                <PieChart>
                  <Pie data={data.hr_attendance_today || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.hr_attendance_today || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip /><Legend />
                </PieChart>
              </ChartCard>
            </>
          )}

          {isCanteen && (
            <>
              <ChartCard title="Monthly Sales vs. Purchases" sub="Collection & kitchen grocery expenses">
                <BarChart data={data.canteen_by_month || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="month" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} /><Legend />
                  <Bar dataKey="sales" name="Sales ₹" fill="#0f766e" radius={[4, 4, 0, 0]} isAnimationActive={false} />
                  <Bar dataKey="expense" name="Expense ₹" fill="#d97706" radius={[4, 4, 0, 0]} isAnimationActive={false} />
                </BarChart>
              </ChartCard>
              <ChartCard title="Orders by Channel" sub="Patient Diet, Visitor Counter, Staff & Room">
                <PieChart>
                  <Pie data={data.canteen_by_channel || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.canteen_by_channel || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} /><Legend />
                </PieChart>
              </ChartCard>
            </>
          )}

          {isPharma && (
            <>
              <ChartCard title="Monthly Pharmacy Sales" sub="Order history trend">
                <AreaChart data={data.pharmacy_sales_by_month || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="month" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} />
                  <Area type="monotone" dataKey="sales" name="Sales ₹" stroke="#0f766e" fill="#99f6e4" strokeWidth={2.5} isAnimationActive={false} />
                </AreaChart>
              </ChartCard>
              <ChartCard title="Medicine Stock Health" sub="Healthy vs Low vs Near-Expiry vs Expired">
                <PieChart>
                  <Pie data={data.pharmacy_stock_health || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.pharmacy_stock_health || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip /><Legend />
                </PieChart>
              </ChartCard>
            </>
          )}

          {isDoctor && (
            <>
              <ChartCard title="OPD Visits by Status" sub="Waiting, consulting & completed">
                <PieChart>
                  <Pie data={data.opd_by_status || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.opd_by_status || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip /><Legend />
                </PieChart>
              </ChartCard>
              <ChartCard title="7-Day OPD Footfall" sub="Daily consultation trend">
                <AreaChart data={data.opd_daily_trend || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="day" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip />
                  <Area type="monotone" dataKey="visits" name="Visits" stroke="#0f766e" fill="#99f6e4" strokeWidth={2.5} isAnimationActive={false} />
                </AreaChart>
              </ChartCard>
            </>
          )}

          {(isNurse || isReception) && (
            <>
              <ChartCard title="Ward Bed Occupancy" sub="Live floor status (no financials)">
                <BarChart data={data.beds_by_ward || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="ward" fontSize={10} /><YAxis fontSize={11} />
                  <Tooltip /><Legend />
                  <Bar dataKey="occupied" stackId="a" name="Occupied" fill="#dc2626" isAnimationActive={false} />
                  <Bar dataKey="cleaning" stackId="a" name="Cleaning" fill="#d97706" isAnimationActive={false} />
                  <Bar dataKey="available" stackId="a" name="Available" fill="#0f766e" isAnimationActive={false} />
                </BarChart>
              </ChartCard>
              <ChartCard title="7-Day OPD Check-In Trend" sub="Daily queue volume">
                <AreaChart data={data.opd_daily_trend || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="day" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip />
                  <Area type="monotone" dataKey="visits" name="Visits" stroke="#0284c7" fill="#bae6fd" strokeWidth={2.5} isAnimationActive={false} />
                </AreaChart>
              </ChartCard>
            </>
          )}

          {isLab && (
            <>
              <ChartCard title="Diagnostic Orders by Department" sub="Pathology, Radiology & more">
                <PieChart>
                  <Pie data={data.diagnostics_by_kind || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.diagnostics_by_kind || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip /><Legend />
                </PieChart>
              </ChartCard>
              <ChartCard title="Orders by Workflow Status" sub="Ordered, collected & approved">
                <BarChart data={data.diagnostics_by_status || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="name" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip />
                  <Bar dataKey="value" name="Orders" fill="#0284c7" radius={[4, 4, 0, 0]} isAnimationActive={false} />
                </BarChart>
              </ChartCard>
            </>
          )}

          {isField && (
            <>
              <ChartCard title="Field Ops Activity by Type" sub="Gate passes, beds cleaned, scans & trips">
                <BarChart data={data.field_events_by_category || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="name" fontSize={10} /><YAxis fontSize={11} />
                  <Tooltip />
                  <Bar dataKey="value" name="Logs" fill="#0f766e" radius={[4, 4, 0, 0]} isAnimationActive={false} />
                </BarChart>
              </ChartCard>
              <ChartCard title="Daily Hospital Footfall (Context)" sub="OPD visits (last 7 days)">
                <AreaChart data={data.opd_daily_trend || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="day" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip />
                  <Area type="monotone" dataKey="visits" name="Visits" stroke="#2563eb" fill="#bfdbfe" strokeWidth={2} isAnimationActive={false} />
                </AreaChart>
              </ChartCard>
            </>
          )}

          {isMRDOrBio && (
            <>
              <ChartCard title="Statutory License Status" sub="Active, expiring & expired">
                <PieChart>
                  <Pie data={data.licenses_by_status || []} dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}>
                    {(data.licenses_by_status || []).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip /><Legend />
                </PieChart>
              </ChartCard>
              <ChartCard title="Ward Bed Occupancy Overview" sub="Non-financial hospital capacity">
                <BarChart data={data.beds_by_ward || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="ward" fontSize={10} /><YAxis fontSize={11} />
                  <Tooltip /><Legend />
                  <Bar dataKey="occupied" stackId="a" name="Occupied" fill="#dc2626" isAnimationActive={false} />
                  <Bar dataKey="available" stackId="a" name="Available" fill="#0f766e" isAnimationActive={false} />
                </BarChart>
              </ChartCard>
            </>
          )}

          {isGP && (
            <>
              <ChartCard title="Referral OPD Status" sub="Live status at partner hospital">
                <BarChart data={data.opd_by_status || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="name" fontSize={11} /><YAxis fontSize={11} />
                  <Tooltip />
                  <Bar dataKey="value" name="Patients" fill="#0f766e" radius={[4, 4, 0, 0]} isAnimationActive={false} />
                </BarChart>
              </ChartCard>
              <div className="card" style={{ display: "flex", flexDirection: "column", justifyContent: "space-between", gap: 12 }}>
                <div>
                  <h4>Referring GP Portal</h4>
                  <p className="muted mt-1">Send patient referrals directly to <strong>{session.tenant_name}</strong> OPD desk and track appointment status in real time.</p>
                </div>
                <button type="button" className="btn btn-primary" onClick={() => onNavigate("opd")}>Open Referrals & OPD Status →</button>
              </div>
            </>
          )}
        </div>
      )}
    </div>
  );
}
