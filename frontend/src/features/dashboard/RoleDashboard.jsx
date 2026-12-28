import { useEffect, useState } from "react";
import {
  Area, AreaChart, Bar, BarChart, CartesianGrid, Cell, Legend,
  Line, LineChart, Pie, PieChart, ResponsiveContainer, Tooltip, XAxis, YAxis,
} from "recharts";
import { request } from "../../lib/api.js";
import { DateRangeBar, buildDateQuery } from "../../components/DateRangeBar.jsx";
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
  const isHR = role === "HR";
  const isCanteen = role === "CanteenStaff" || role === "Dietitian";
  const isPharma = role === "Pharmacist" || role === "StoreManager";
  const isLab = role === "LabTech" || role === "Radiologist";
  const isBilling = ["Billing", "Cashier", "TPADesk", "Accountant"].includes(role);
  const isDoctor = ["Doctor", "AssistantDoctor", "Anesthetist"].includes(role);

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="card" style={{ display: "flex", flexDirection: "column", gap: 12, padding: "14px 16px" }}>
        <div className="between" style={{ gap: 8 }}>
          <div>
            <h3 style={{ margin: 0 }}>Welcome, {session.full_name}</h3>
            <div className="muted" style={{ fontSize: 12.5 }}>{session.sub_role || role}{session.department ? ` · ${session.department}` : ""} · {session.tenant_name}</div>
          </div>
        </div>
        <DateRangeBar period={range.period} from={range.from} to={range.to} onChange={setRange} />
      </div>

      {/* KPI Strip tailored by role */}
      <div className="grid grid-4">
        {isCanteen ? (
          <>
            <KPI label="Canteen Sales" value={`₹${Number(s.canteen_sales || 0).toLocaleString("en-IN")}`} sub="Selected period" />
            <KPI label="Total Orders" value={s.canteen_orders ?? 0} sub="Meal & counter orders" />
            <KPI label="Active Beds" value={admissions.length || kpi.beds_occupied || 0} sub="Ward diet synced" />
            <KPI label="Kitchen Team" value={(data?.hr_unit_split || []).find((u) => u.name === "Canteen")?.value || 5} sub="Auto-synced w/ HR" />
          </>
        ) : isPharma ? (
          <>
            <KPI label="Pharmacy Sales" value={`₹${Number(s.pharmacy_sales || 0).toLocaleString("en-IN")}`} sub="Selected period" />
            <KPI label="Rx Orders" value={s.pharmacy_orders ?? 0} sub="Orders & prescriptions" />
            <KPI label="Low / Near-Expiry" value={((data?.pharmacy_stock_health || []).find((x) => x.name === "Low Stock")?.value || 0) + ((data?.pharmacy_stock_health || []).find((x) => x.name === "Near Expiry")?.value || 0)} sub="Needs action" />
            <KPI label="Medical Team" value={(data?.hr_unit_split || []).find((u) => u.name === "Pharmacy")?.value || 4} sub="Active staff" />
          </>
        ) : isHR ? (
          <>
            <KPI label="Total Active Staff" value={(data?.hr_unit_split || []).reduce((a, b) => a + Number(b.value || 0), 0)} sub="All 4 units synced" />
            <KPI label="Latest Payroll" value={`₹${Number((data?.hr_monthly_payroll || []).slice(-1)[0]?.net || 0).toLocaleString("en-IN")}`} sub="Monthly net payout" />
            <KPI label="Present Today" value={(data?.hr_attendance_today || []).find((x) => x.name === "Present")?.value || 0} sub="Biometric + Manual" />
            <KPI label="Months Archived" value={(data?.hr_monthly_payroll || []).length} sub="Previous salary history" />
          </>
        ) : (
          <>
            <KPI label="Hospital Revenue" value={`₹${Number(s.hospital_revenue || kpi.revenue_inr || 0).toLocaleString("en-IN")}`} sub="Collected bills" />
            <KPI label="OPD Visits" value={s.opd_visits ?? kpi.opd_today ?? 0} sub={`${kpi.opd_waiting ?? 0} waiting now`} />
            <KPI label="Beds Occupied" value={`${kpi.beds_occupied ?? 0} / ${kpi.beds_total ?? 0}`} sub={`${admissions.length} active admissions`} />
            <KPI label="Pharmacy + Canteen" value={`₹${Number((s.pharmacy_sales || 0) + (s.canteen_sales || 0)).toLocaleString("en-IN")}`} sub={`${(s.pharmacy_orders || 0) + (s.canteen_orders || 0)} orders`} />
          </>
        )}
      </div>

      {/* Quick Actions */}
      {quickActions.length > 0 && (
        <div className="card" style={{ padding: "12px 16px" }}>
          <div className="muted" style={{ fontSize: 11, fontWeight: 700, textTransform: "uppercase", letterSpacing: "0.06em", marginBottom: 8 }}>Quick Actions</div>
          <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
            {quickActions.slice(0, 6).map((a) => (
              <button key={a.id} type="button" className="btn btn-primary" style={{ fontSize: 12.5, padding: "7px 14px" }} onClick={() => onNavigate(a.id)}>
                {a.icon} {a.label}
              </button>
            ))}
          </div>
        </div>
      )}

      {/* Role-Specific Interactive Recharts */}
      {data && (
        <div className="grid grid-2" style={{ gap: 16 }}>
          {isHR && (
            <>
              <ChartCard title="Monthly Payroll Payout Trend" sub="Gross vs. Net Salary across previous months">
                <LineChart data={data.hr_monthly_payroll || []}>
                  <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                  <XAxis dataKey="month" fontSize={11} />
                  <YAxis fontSize={11} />
                  <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} />
                  <Legend />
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

          {!isHR && !isCanteen && !isPharma && !isBilling && (
            <>
              <ChartCard title={isLab ? "Diagnostic Orders by Department" : "Hospital Revenue Mix"} sub="Live breakdown">
                <PieChart>
                  <Pie
                    data={isLab ? (data.diagnostics_by_kind || []) : (data.revenue_mix || [])}
                    dataKey="value" nameKey="name" cx="50%" cy="50%" innerRadius={50} outerRadius={85} label isAnimationActive={false}
                  >
                    {(isLab ? (data.diagnostics_by_kind || []) : (data.revenue_mix || [])).map((_, i) => <Cell key={i} fill={COLORS[i % COLORS.length]} />)}
                  </Pie>
                  <Tooltip /><Legend />
                </PieChart>
              </ChartCard>
              <ChartCard title={isDoctor ? "Monthly Payroll & Earnings Trend" : "Ward Bed Occupancy"} sub="Live hospital status">
                {isDoctor ? (
                  <LineChart data={data.hr_monthly_payroll || []}>
                    <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                    <XAxis dataKey="month" fontSize={11} /><YAxis fontSize={11} />
                    <Tooltip formatter={(v) => `₹${Number(v).toLocaleString("en-IN")}`} />
                    <Line type="monotone" dataKey="net" name="Net ₹" stroke="#0f766e" strokeWidth={2.5} isAnimationActive={false} />
                  </LineChart>
                ) : (
                  <BarChart data={data.beds_by_ward || []}>
                    <CartesianGrid strokeDasharray="3 3" opacity={0.3} />
                    <XAxis dataKey="ward" fontSize={10} /><YAxis fontSize={11} />
                    <Tooltip /><Legend />
                    <Bar dataKey="occupied" stackId="a" name="Occupied" fill="#dc2626" isAnimationActive={false} />
                    <Bar dataKey="cleaning" stackId="a" name="Cleaning" fill="#d97706" isAnimationActive={false} />
                    <Bar dataKey="available" stackId="a" name="Available" fill="#0f766e" isAnimationActive={false} />
                  </BarChart>
                )}
              </ChartCard>
            </>
          )}
        </div>
      )}
    </div>
  );
}
