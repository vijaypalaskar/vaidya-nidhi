import { useEffect, useState } from "react";
import { ArrowRight, CheckCircle2, Circle, Rocket } from "lucide-react";
import { request } from "../../lib/api.js";

const LICENSE_LABEL = {
  OneTime: "One-Time + Annual AMC",
  Lease: "Lease / Rent",
  Subscription: "SaaS Subscription",
};

export function OnboardingGuidePage({ session, onNavigate, notify }) {
  const [guide, setGuide] = useState(null);
  const [busyKey, setBusyKey] = useState("");

  async function load() {
    const res = await request("/api/onboarding/guide").catch(() => null);
    if (res) setGuide(res);
  }

  useEffect(() => { load(); }, [session?.tenant_id]);

  async function toggleStep(step) {
    setBusyKey(step.key);
    try {
      await request(`/api/onboarding/guide/${step.key}`, {
        method: "POST",
        body: JSON.stringify({ completed: !step.completed }),
      });
      await load();
      notify(`${step.title} marked ${!step.completed ? "complete" : "pending"}`);
    } catch (err) {
      notify(err.message);
    } finally {
      setBusyKey("");
    }
  }

  if (!guide) {
    return <div className="card"><div className="skeleton" style={{ height: 220 }} /></div>;
  }

  const isPharmacy = guide.tenant_type === "pharmacy_partner";

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="card">
        <div className="between" style={{ gap: 12 }}>
          <div className="row" style={{ gap: 12 }}>
            <div style={{ width: 42, height: 42, borderRadius: 12, background: "var(--brand-soft)", color: "var(--brand)", display: "grid", placeItems: "center" }}>
              <Rocket size={20} />
            </div>
            <div>
              <h3>{isPharmacy ? "Medical & Pharmacy Store Onboarding Guide" : "Hospital Go-Live Onboarding Guide"}</h3>
              <div className="muted">
                {guide.tenant_name} · Step-by-step launch checklist tailored to your setup
              </div>
            </div>
          </div>
          <div className="row" style={{ gap: 8 }}>
            <span className="badge badge-brand">{isPharmacy ? "Pharmacy Partner" : "Hospital Mode"}</span>
            <span className={`badge ${guide.license_type === "OneTime" ? "badge-ok" : guide.license_type === "Lease" ? "badge-warn" : ""}`}>
              {LICENSE_LABEL[guide.license_type] || "SaaS Subscription"}
            </span>
          </div>
        </div>

        <div className="mt-3">
          <div className="between" style={{ fontSize: 13, marginBottom: 6 }}>
            <strong>{guide.completed_count} of {guide.total_count} steps completed</strong>
            <strong style={{ color: "var(--brand)" }}>{guide.percent}% Ready</strong>
          </div>
          <div style={{ height: 10, background: "var(--border)", borderRadius: 999, overflow: "hidden" }}>
            <div style={{ width: `${guide.percent}%`, height: "100%", background: guide.percent === 100 ? "#16a34a" : "var(--brand)", borderRadius: 999, transition: "width 0.3s ease" }} />
          </div>
        </div>
      </div>

      <div className="grid" style={{ gap: 10 }}>
        {(guide.steps || []).map((step, idx) => (
          <div
            key={step.key}
            className="card"
            style={{
              padding: "14px 16px",
              borderColor: step.completed ? "#86efac" : "var(--border)",
              background: step.completed ? "rgba(22, 163, 74, 0.04)" : "var(--surface)",
            }}
          >
            <div className="between" style={{ gap: 12, flexWrap: "wrap" }}>
              <div className="row" style={{ gap: 12, flex: "1 1 280px", alignItems: "flex-start" }}>
                <div style={{ marginTop: 2, color: step.completed ? "#16a34a" : "var(--ink-muted)" }}>
                  {step.completed ? <CheckCircle2 size={20} /> : <Circle size={20} />}
                </div>
                <div>
                  <div className="row" style={{ gap: 8 }}>
                    <strong style={{ textDecoration: step.completed ? "line-through" : "none", opacity: step.completed ? 0.8 : 1 }}>
                      {idx + 1}. {step.title}
                    </strong>
                    <span className="badge" style={{ fontSize: 10 }}>
                      {step.source === "manual" ? "Manual" : step.auto_detected ? "Auto-detected" : "Pending"}
                    </span>
                  </div>
                  <div className="muted" style={{ fontSize: 12.5, marginTop: 3 }}>{step.description}</div>
                </div>
              </div>

              <div className="row" style={{ gap: 8 }}>
                <button
                  type="button"
                  disabled={busyKey === step.key}
                  className="btn"
                  style={{ fontSize: 12 }}
                  onClick={() => toggleStep(step)}
                >
                  {step.completed ? "Mark Pending" : "Mark Done"}
                </button>
                <button
                  type="button"
                  className="btn btn-primary"
                  style={{ fontSize: 12 }}
                  onClick={() => onNavigate(step.route)}
                >
                  {step.cta} <ArrowRight size={13} />
                </button>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
