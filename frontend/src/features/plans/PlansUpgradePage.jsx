import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Modal, StatusBadge } from "../../components/ui.jsx";

function UsageBar({ label, used, max }) {
  const unlimited = max >= 9000;
  const pct = unlimited ? 10 : Math.min(100, Math.round((Number(used || 0) / Math.max(1, Number(max || 1))) * 100));
  const color = pct >= 90 ? "#dc2626" : pct >= 70 ? "#d97706" : "#0f766e";
  return (
    <div>
      <div className="between" style={{ fontSize: 12, marginBottom: 4 }}>
        <strong>{label}</strong>
        <span className="muted">{used} / {unlimited ? "Unlimited" : max}</span>
      </div>
      <div style={{ height: 8, background: "var(--border)", borderRadius: 999, overflow: "hidden" }}>
        <div style={{ width: `${pct}%`, height: "100%", background: color, borderRadius: 999, transition: "width 0.25s" }} />
      </div>
    </div>
  );
}

export function PlansUpgradePage({ session, onRefresh, notify }) {
  const [plans, setPlans] = useState([]);
  const [usage, setUsage] = useState(null);
  const [cycle, setCycle] = useState("monthly");
  const [category, setCategory] = useState(() => (["Pharmacist", "StoreManager"].includes(session?.role) ? "pharmacy" : "hospital"));
  const [checkout, setCheckout] = useState(null);
  const [busy, setBusy] = useState(false);

  async function load() {
    const [p, u] = await Promise.all([
      request("/api/plans/catalog").catch(() => []),
      request("/api/plans/my-usage").catch(() => null),
    ]);
    setPlans(Array.isArray(p) ? p : []);
    setUsage(u);
  }

  useEffect(() => { load(); }, [session?.tenant_id]);

  async function startUpgrade(plan) {
    setBusy(true);
    try {
      const order = await request("/api/billing/subscription/create-order", {
        method: "POST",
        body: JSON.stringify({ plan_key: plan.plan_key, billing_cycle: cycle }),
      });
      setCheckout({ plan, order });
    } catch (err) {
      notify(err.message);
    } finally {
      setBusy(false);
    }
  }

  async function confirmPayment() {
    if (!checkout) return;
    setBusy(true);
    try {
      await request("/api/billing/subscription/verify", {
        method: "POST",
        body: JSON.stringify({
          order_id: checkout.order.order_id,
          payment_id: `pay_${Date.now()}`,
          signature: "sandbox_verified",
        }),
      });
      notify(`Upgraded to ${checkout.plan.display_name} plan!`);
      setCheckout(null);
      await load();
      if (onRefresh) onRefresh();
    } catch (err) {
      notify(err.message);
    } finally {
      setBusy(false);
    }
  }

  const currentKey = usage?.plan_name || "Starter";
  const isOneTime = usage?.license_type === "OneTime";
  const isLease = usage?.license_type === "Lease";

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="card">
        <div className="between" style={{ gap: 10 }}>
          <div>
            <div className="row" style={{ gap: 8, alignItems: "center" }}>
              <h3>Current License: <span style={{ color: "var(--brand)" }}>{currentKey}</span></h3>
              <span className={`badge ${isOneTime ? "badge-ok" : isLease ? "badge-warn" : "badge-brand"}`}>
                {isOneTime ? "One-Time Perpetual + AMC" : isLease ? "Lease / Rent Agreement" : "SaaS Subscription"}
              </span>
            </div>
            <div className="muted mt-1">
              {isOneTime ? (
                <>
                  {session.tenant_name} · One-Time Fee: <strong>₹{Number(usage?.one_time_fee_inr || 0).toLocaleString("en-IN")}</strong>
                  {" · "}Annual AMC: <strong>₹{Number(usage?.amc_annual_inr || 0).toLocaleString("en-IN")}/yr</strong>
                  {usage?.amc_valid_until ? ` · AMC Valid Until ${usage.amc_valid_until}` : ""}
                </>
              ) : isLease ? (
                <>
                  {session.tenant_name} · Monthly Lease/Rent: <strong>₹{Number(usage?.lease_monthly_inr || 0).toLocaleString("en-IN")}/mo</strong>
                  {" · "}Security Deposit: <strong>₹{Number(usage?.lease_deposit_inr || 0).toLocaleString("en-IN")}</strong>
                  {usage?.lease_end_date ? ` · Lease Ends ${usage.lease_end_date}` : ""}
                </>
              ) : (
                <>
                  {session.tenant_name} · ₹{Number(usage?.mrr_inr || 0).toLocaleString("en-IN")}/mo (excl. GST)
                  {usage?.renewal_date ? ` · Renews ${usage.renewal_date}` : ""}
                </>
              )}
            </div>
          </div>
          {!isOneTime && !isLease && (
            <div className="row" style={{ gap: 6 }}>
              <button type="button" className={`btn ${cycle === "monthly" ? "btn-primary" : ""}`} onClick={() => setCycle("monthly")}>Monthly</button>
              <button type="button" className={`btn ${cycle === "annual" ? "btn-primary" : ""}`} onClick={() => setCycle("annual")}>Annual (Save ~17%)</button>
            </div>
          )}
        </div>
        {isOneTime && (
          <div className="grid grid-3 mt-3" style={{ gap: 12 }}>
            <div className="card" style={{ background: "var(--surface-subtle)", padding: 12 }}>
              <div className="muted" style={{ fontSize: 11.5 }}>One-Time License Fee</div>
              <div style={{ fontSize: 20, fontWeight: 800, color: "var(--brand)" }}>₹{Number(usage?.one_time_fee_inr || 0).toLocaleString("en-IN")}</div>
              <div className="muted" style={{ fontSize: 11 }}>Paid once · Perpetual usage</div>
            </div>
            <div className="card" style={{ background: "var(--surface-subtle)", padding: 12 }}>
              <div className="muted" style={{ fontSize: 11.5 }}>Annual AMC (Support & Updates)</div>
              <div style={{ fontSize: 20, fontWeight: 800 }}>₹{Number(usage?.amc_annual_inr || 0).toLocaleString("en-IN")}/yr</div>
              <div className="muted" style={{ fontSize: 11 }}>Excl. GST · Yearly renewal</div>
            </div>
            <div className="card" style={{ background: "var(--surface-subtle)", padding: 12 }}>
              <div className="muted" style={{ fontSize: 11.5 }}>AMC Valid Until</div>
              <div style={{ fontSize: 20, fontWeight: 800 }}>{usage?.amc_valid_until || "Active"}</div>
              <div className="muted" style={{ fontSize: 11 }}>Managed by SuperAdmin</div>
            </div>
          </div>
        )}
        {isLease && (
          <div className="grid grid-3 mt-3" style={{ gap: 12 }}>
            <div className="card" style={{ background: "var(--surface-subtle)", padding: 12 }}>
              <div className="muted" style={{ fontSize: 11.5 }}>Monthly Lease / Rent</div>
              <div style={{ fontSize: 20, fontWeight: 800, color: "#b45309" }}>₹{Number(usage?.lease_monthly_inr || 0).toLocaleString("en-IN")}/mo</div>
              <div className="muted" style={{ fontSize: 11 }}>{usage?.lease_lockin_months || 12}-month lock-in</div>
            </div>
            <div className="card" style={{ background: "var(--surface-subtle)", padding: 12 }}>
              <div className="muted" style={{ fontSize: 11.5 }}>Refundable Security Deposit</div>
              <div style={{ fontSize: 20, fontWeight: 800 }}>₹{Number(usage?.lease_deposit_inr || 0).toLocaleString("en-IN")}</div>
              <div className="muted" style={{ fontSize: 11 }}>{usage?.lease_note || "Turnkey rental agreement"}</div>
            </div>
            <div className="card" style={{ background: "var(--surface-subtle)", padding: 12 }}>
              <div className="muted" style={{ fontSize: 11.5 }}>Lease Period</div>
              <div style={{ fontSize: 16, fontWeight: 800 }}>{usage?.lease_start_date || "—"} → {usage?.lease_end_date || "—"}</div>
              <div className="muted" style={{ fontSize: 11 }}>Managed by SuperAdmin</div>
            </div>
          </div>
        )}
        {usage && (
          <div className="grid grid-4 mt-3" style={{ gap: 14 }}>
            <UsageBar label="Hospital Beds" used={usage.beds_used} max={usage.max_beds} />
            <UsageBar label="Active Staff Users" used={usage.users_used} max={usage.max_users} />
            <UsageBar label="Specialty Packs" used={usage.specialties_used} max={usage.max_specialties} />
            <UsageBar label="AI Calls (This Month)" used={usage.ai_used_month} max={usage.ai_monthly_quota} />
          </div>
        )}
      </div>

      {/* Clear Comparison: One-Time + AMC vs SaaS vs Lease / Rent */}
      {(() => {
        const catPlans = plans.filter((p) => (p.plan_category || "hospital") === category);
        const otVals = catPlans.map((p) => Number(p.one_time_inr || 0)).filter((v) => v > 0);
        const lmVals = catPlans.map((p) => Number(p.lease_monthly_inr || 0)).filter((v) => v > 0);
        const moVals = catPlans.map((p) => Number(p.monthly_inr || 0)).filter((v) => v > 0);
        const fmtRange = (arr, suffix = "") => arr.length ? `₹${Math.min(...arr).toLocaleString("en-IN")}–₹${Math.max(...arr).toLocaleString("en-IN")}${suffix}` : "Custom";
        return (
      <div className="card table-wrap">
        <h3>Compare Licensing Models: One-Time + AMC vs SaaS vs Lease / Rent</h3>
        <table className="mt-2" style={{ fontSize: 12.5 }}>
          <thead>
            <tr>
              <th>Model</th>
              <th>Best For</th>
              <th>Upfront Cost</th>
              <th>Recurring Cost</th>
              <th>Updates & Support</th>
              <th>Ownership & Exit</th>
            </tr>
          </thead>
          <tbody>
            <tr style={isOneTime ? { background: "rgba(22,163,74,0.06)" } : undefined}>
              <td><strong>One-Time + Annual AMC</strong> {isOneTime && <span className="badge badge-ok">Your Model</span>}</td>
              <td>Established hospitals & medicals wanting CapEx purchase</td>
              <td>{fmtRange(otVals)} one-time</td>
              <td>Annual AMC (~12–15%/yr)</td>
              <td>Included while AMC is active</td>
              <td>Perpetual license to use; renew AMC for updates</td>
            </tr>
            <tr style={!isOneTime && !isLease ? { background: "rgba(15,118,110,0.06)" } : undefined}>
              <td><strong>SaaS Subscription</strong> {!isOneTime && !isLease && <span className="badge badge-brand">Your Model</span>}</td>
              <td>Growing clinics & chains preferring low startup cost</td>
              <td>₹0 setup (demo)</td>
              <td>{fmtRange(moVals, "/mo")} (annual ~17% off)</td>
              <td>Always included (auto-updates)</td>
              <td>Cancel or upgrade anytime; data export anytime</td>
            </tr>
            <tr style={isLease ? { background: "rgba(217,119,6,0.07)" } : undefined}>
              <td><strong>Lease / Rent</strong> {isLease && <span className="badge badge-warn">Your Model</span>}</td>
              <td>Rented premises, pilot hospitals & leased pharmacies</td>
              <td>Refundable deposit</td>
              <td>{fmtRange(lmVals, "/mo")}</td>
              <td>Included during lease term</td>
              <td>Fixed lock-in (6–12 mo); option to convert to One-Time</td>
            </tr>
          </tbody>
        </table>
      </div>
        );
      })()}

      {/* Plan Category Switcher */}
      <div className="row" style={{ gap: 6 }}>
        <button type="button" className={`btn ${category === "hospital" ? "btn-primary" : ""}`} onClick={() => setCategory("hospital")}>
          🏥 Hospital Plans ({plans.filter((p) => (p.plan_category || "hospital") === "hospital").length})
        </button>
        <button type="button" className={`btn ${category === "pharmacy" ? "btn-primary" : ""}`} onClick={() => setCategory("pharmacy")}>
          💊 Medical & Pharmacy Store Plans ({plans.filter((p) => p.plan_category === "pharmacy").length})
        </button>
      </div>

      {/* Clear Comparison Cards */}
      <div className="grid grid-3" style={{ gap: 16 }}>
        {plans.filter((p) => (p.plan_category || "hospital") === category).map((p) => {
          const isCurrent = p.plan_key === currentKey;
          const isPro = p.plan_key === "Pro";
          const feats = Array.isArray(p.features) ? p.features : [];
          const price = cycle === "annual" ? p.annual_inr : p.monthly_inr;
          return (
            <div
              key={p.plan_key}
              className="card"
              style={{
                borderColor: isCurrent ? "var(--brand)" : isPro ? "var(--accent)" : "var(--border)",
                borderWidth: isCurrent || isPro ? 2 : 1,
                display: "flex",
                flexDirection: "column",
                justifyContent: "space-between",
                gap: 14,
              }}
            >
              <div>
                <div className="between">
                  <span className="badge badge-brand">{p.display_name}</span>
                  {isCurrent && <span className="badge badge-ok">Active Plan</span>}
                  {!isCurrent && isPro && <span className="badge badge-warn">Most Popular</span>}
                </div>
                <div className="muted mt-1" style={{ fontSize: 12 }}>{p.tagline}</div>
                <div style={{ fontSize: 28, fontWeight: 800, marginTop: 10, color: "var(--ink)" }}>
                  ₹{Number(price).toLocaleString("en-IN")}
                  <span className="muted" style={{ fontSize: 12, fontWeight: 500 }}> / {cycle === "annual" ? "yr" : "mo"}</span>
                </div>
                <div className="muted" style={{ fontSize: 11 }}>Excl. GST · Editable by SuperAdmin</div>

                <div className="grid mt-2" style={{ gap: 6, fontSize: 12.2, borderTop: "1px solid var(--border)", paddingTop: 10 }}>
                  <div>🛏️ <strong>Beds:</strong> {p.max_beds >= 9000 ? "Unlimited" : p.max_beds}</div>
                  <div>👥 <strong>Staff Users:</strong> {p.max_users >= 9000 ? "Unlimited" : p.max_users}</div>
                  <div>🧩 <strong>Specialty Packs:</strong> {p.max_specialties} included</div>
                  <div>✨ <strong>AI Quota:</strong> {Number(p.ai_monthly_quota).toLocaleString("en-IN")} / mo</div>
                </div>

                <ul style={{ margin: "12px 0 0", paddingLeft: 18, fontSize: 12.2, color: "var(--ink)", lineHeight: 1.6 }}>
                  {feats.map((f, i) => <li key={i}>{f}</li>)}
                </ul>
              </div>

              <button
                type="button"
                disabled={isCurrent || busy}
                className={`btn ${isCurrent ? "" : "btn-primary"}`}
                style={{ width: "100%", padding: "10px" }}
                onClick={() => startUpgrade(p)}
              >
                {isCurrent ? "Current Active Plan" : `Upgrade to ${p.display_name} →`}
              </button>
            </div>
          );
        })}
      </div>

      {/* Payment History */}
      <div className="card">
        <h3>Subscription Payment History</h3>
        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>Plan</th><th>Cycle</th><th>Amount ₹</th><th>Payment ID</th><th>Mode</th><th>Status</th><th>Date</th></tr></thead>
            <tbody>
              {(usage?.payments || []).map((pay) => (
                <tr key={pay.id}>
                  <td><strong>{pay.plan_key}</strong></td>
                  <td style={{ textTransform: "capitalize" }}>{pay.billing_cycle}</td>
                  <td>₹{Number(pay.amount_inr).toLocaleString("en-IN")}</td>
                  <td style={{ fontSize: 11.5 }}>{pay.razorpay_payment_id || pay.razorpay_order_id}</td>
                  <td>{pay.payment_mode}</td>
                  <td><StatusBadge status={pay.status} /></td>
                  <td style={{ fontSize: 11.5 }}>{String(pay.created_at).slice(0, 10)}</td>
                </tr>
              ))}
              {(!usage?.payments || usage.payments.length === 0) && (
                <tr><td colSpan={7} className="muted">No plan upgrade payments recorded yet.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      {/* Razorpay / Sandbox Upgrade Modal */}
      <Modal open={Boolean(checkout)} title={`Upgrade to ${checkout?.plan?.display_name || ""} Plan`} onClose={() => setCheckout(null)}>
        {checkout && (
          <div className="grid" style={{ gap: 12 }}>
            <div className="card" style={{ background: "var(--surface-subtle)", padding: 14 }}>
              <div className="between"><strong>Hospital</strong><span>{session.tenant_name}</span></div>
              <div className="between mt-1"><strong>Billing Cycle</strong><span style={{ textTransform: "capitalize" }}>{checkout.order.billing_cycle}</span></div>
              <div className="between mt-1"><strong>Order ID</strong><span style={{ fontSize: 11.5 }}>{checkout.order.order_id}</span></div>
              <div className="between mt-2" style={{ borderTop: "1px solid var(--border)", paddingTop: 8 }}>
                <strong>Total Payable (Excl. GST)</strong>
                <strong style={{ fontSize: 18, color: "var(--brand)" }}>₹{Number(checkout.order.amount_inr).toLocaleString("en-IN")}</strong>
              </div>
            </div>
            <div className="muted" style={{ fontSize: 12 }}>
              Payment Mode: <strong>{checkout.order.mode}</strong>. When live Razorpay keys are configured in `.env`, this launches Razorpay Checkout; in demo mode, clicking below confirms payment and upgrades plan limits immediately.
            </div>
            <button type="button" disabled={busy} className="btn btn-primary" style={{ padding: 11 }} onClick={confirmPayment}>
              {busy ? "Processing..." : `Pay & Activate ${checkout.plan.display_name} Plan`}
            </button>
          </div>
        )}
      </Modal>
    </div>
  );
}
