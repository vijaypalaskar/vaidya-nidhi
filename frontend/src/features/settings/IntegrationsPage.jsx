import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field } from "../../components/ui.jsx";

const PROVIDERS = [
  {
    key: "ai",
    title: "AI Clinical Scribe (Gemini / OpenAI)",
    desc: "Used for Marathi/Hindi/English voice SOAP notes, 1-click discharge summaries & clinical Q&A. Encrypted with AES-256-GCM; falls back to platform .env when disabled.",
    secretField: "api_key",
    secretLabel: "API Key (leave blank to keep existing)",
  },
  {
    key: "whatsapp",
    title: "WhatsApp Business Cloud API",
    desc: "Hospital-owned WhatsApp number for OPD booking, token turn alerts, Rx/Lab/Bill PDFs & vaccination/IVF reminders.",
    secretField: "access_token",
    secretLabel: "Meta Access Token",
  },
  {
    key: "abdm",
    title: "ABDM (M1/M2/M3 & NHCX)",
    desc: "Ayushman Bharat Digital Mission sandbox/live credentials for this hospital's HIP_ID.",
    secretField: "client_secret",
    secretLabel: "ABDM Client Secret",
  },
  {
    key: "razorpay",
    title: "Razorpay Route Overrides",
    desc: "Optional per-hospital override. Default uses platform .env Razorpay Route keys.",
    secretField: "key_secret",
    secretLabel: "Razorpay Key Secret",
  },
  {
    key: "sms",
    title: "SMS Gateway (MSG91 / Twilio)",
    desc: "OTP login & appointment fallback alerts.",
    secretField: "auth_key",
    secretLabel: "SMS Auth Key",
  },
  {
    key: "email",
    title: "Email / SMTP",
    desc: "Discharge summaries, GST invoices & vendor reconciliation emails.",
    secretField: "smtp_password",
    secretLabel: "SMTP Password",
  },
];

export function IntegrationsPage({ providers, onRefresh, notify }) {
  const byKey = Object.fromEntries((providers || []).map((p) => [p.provider, p]));
  const [editing, setEditing] = useState("ai");
  const current = byKey[editing] || { enabled: false, config: {}, has_secrets: false };

  const [enabled, setEnabled] = useState(Boolean(current.enabled));
  const [vendor, setVendor] = useState(current.config?.vendor || "gemini");
  const [model, setModel] = useState(current.config?.model || "gemini-2.5-flash");
  const [billingMode, setBillingMode] = useState(current.config?.billing_mode || "platform");
  const [phoneNumberId, setPhoneNumberId] = useState(current.config?.phone_number_id || "");
  const [clientId, setClientId] = useState(current.config?.client_id || "");
  const [secretValue, setSecretValue] = useState("");
  const [saving, setSaving] = useState(false);

  const [usage, setUsage] = useState(null);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState(null);

  async function loadUsage() {
    try {
      const u = await request("/api/ai/usage");
      setUsage(u);
    } catch {}
  }

  useEffect(() => { loadUsage(); }, []);

  function selectProvider(key) {
    const row = byKey[key] || { enabled: false, config: {}, has_secrets: false };
    setEditing(key);
    setEnabled(Boolean(row.enabled));
    setVendor(row.config?.vendor || "gemini");
    setModel(row.config?.model || "gemini-2.5-flash");
    setBillingMode(row.config?.billing_mode || "platform");
    setPhoneNumberId(row.config?.phone_number_id || "");
    setClientId(row.config?.client_id || "");
    setSecretValue("");
  }

  async function save(e) {
    e.preventDefault();
    setSaving(true);
    const meta = PROVIDERS.find((p) => p.key === editing);
    const config = {};
    if (editing === "ai") {
      config.vendor = vendor;
      config.model = model;
      config.billing_mode = billingMode;
    } else if (editing === "whatsapp") {
      config.phone_number_id = phoneNumberId;
    } else if (editing === "abdm") {
      config.client_id = clientId;
    }
    const secrets = secretValue.trim() ? { [meta.secretField]: secretValue.trim() } : {};
    try {
      await request(`/api/settings/providers/${editing}`, {
        method: "PUT",
        body: JSON.stringify({ enabled, config, secrets }),
      });
      notify(`Saved encrypted ${meta.title} settings`);
      setSecretValue("");
      onRefresh();
      loadUsage();
    } catch (err) {
      notify(err.message);
    } finally {
      setSaving(false);
    }
  }

  async function runTestConnection() {
    setTesting(true);
    setTestResult(null);
    try {
      const res = await request("/api/ai/test-connection", { method: "POST" });
      setTestResult(res);
      notify(res.ok ? `AI ping OK (${res.vendor} · ${res.latency_ms}ms)` : `AI ping failed: ${res.error}`);
      loadUsage();
    } catch (err) {
      setTestResult({ ok: false, error: err.message });
    } finally {
      setTesting(false);
    }
  }

  const activeMeta = PROVIDERS.find((p) => p.key === editing);
  const usedPct = usage ? Math.min(100, Math.round(((usage.used_month || 0) / (usage.quota_limit || 1000)) * 100)) : 0;

  return (
    <div className="grid" style={{ gap: 16 }}>
      {/* Live AI Quota Meter Card */}
      <div className="card">
        <div className="between">
          <div>
            <h3>Monthly AI Quota Meter (<code>ai_usage_logs</code>)</h3>
            <div className="muted" style={{ fontSize: 12 }}>
              {usage ? (
                usage.billing_mode === "byok"
                  ? `BYOK Active (${usage.vendor} / ${usage.model}) — Unlimited SaaS quota`
                  : `${usage.used_month} / ${usage.quota_limit} calls this month (${usage.configured ? `${usage.vendor} · ${usage.model}` : "demo-fallback mode"})`
              ) : "Loading usage..."}
            </div>
          </div>
          <div className="row">
            {testResult && (
              <span className={`badge ${testResult.ok ? "badge-ok" : "badge-danger"}`}>
                {testResult.ok ? `Connected · ${testResult.latency_ms}ms` : "Key Not Configured"}
              </span>
            )}
            <button className="btn btn-primary" type="button" onClick={runTestConnection} disabled={testing}>
              {testing ? "Pinging..." : "⚡ Test Connection"}
            </button>
          </div>
        </div>
        {testResult && !testResult.ok && (
          <div className="muted mt-1" style={{ fontSize: 12, color: "var(--danger)" }}>
            {testResult.error}
          </div>
        )}
        <div style={{ marginTop: 10, height: 10, background: "var(--border)", borderRadius: 999, overflow: "hidden" }}>
          <div style={{ width: `${usedPct}%`, height: "100%", background: usedPct > 85 ? "var(--danger)" : "var(--brand)", transition: "width .3s" }} />
        </div>
        <div className="row mt-1 muted" style={{ fontSize: 11.5 }}>
          <span>OK calls: <strong>{usage?.ok_count ?? 0}</strong></span>
          <span>Errors: <strong>{usage?.error_count ?? 0}</strong></span>
          <span>Mode: <strong>{usage?.billing_mode || "platform"}</strong></span>
        </div>
      </div>

      <div className="grid grid-2" style={{ gap: 16 }}>
        <div className="grid" style={{ gap: 10, alignContent: "start" }}>
          {PROVIDERS.map((p) => {
            const row = byKey[p.key];
            return (
              <button
                key={p.key}
                type="button"
                onClick={() => selectProvider(p.key)}
                className="card"
                style={{
                  textAlign: "left", cursor: "pointer",
                  borderColor: editing === p.key ? "var(--brand)" : "var(--border)",
                  background: editing === p.key ? "var(--brand-soft)" : "var(--surface)",
                }}
              >
                <div className="between">
                  <strong>{p.title}</strong>
                  <div className="row">
                    {row?.has_secrets && <span className="badge badge-brand">Key Stored</span>}
                    <span className={`badge ${row?.enabled ? "badge-ok" : "badge-warn"}`}>
                      {row?.enabled ? "Enabled" : "Using .env / Off"}
                    </span>
                  </div>
                </div>
                <div className="muted mt-1" style={{ fontSize: 12 }}>{p.desc}</div>
              </button>
            );
          })}
        </div>

        <div className="card" style={{ alignSelf: "start" }}>
          <h3>Configure: {activeMeta.title}</h3>
          <div className="muted mt-1" style={{ fontSize: 12 }}>
            Secrets are encrypted server-side with <strong>AES-256-GCM</strong> (<code>PROVIDER_SECRETS_KEY</code>) and never returned to the browser.
          </div>

          <form onSubmit={save} className="grid mt-2" style={{ gap: 12 }}>
            <label className="row" style={{ cursor: "pointer" }}>
              <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
              <strong>Enable tenant-specific override</strong>
            </label>

            {editing === "ai" && (
              <>
                <Field label="Key Mode (Hybrid)">
                  <select className="input" value={billingMode} onChange={(e) => setBillingMode(e.target.value)}>
                    <option value="platform">Platform-Managed Key (quota tracked monthly)</option>
                    <option value="byok">Bring Your Own Key (Hospital's own Gemini/OpenAI bill)</option>
                  </select>
                </Field>
                <div className="grid grid-2" style={{ gap: 10 }}>
                  <Field label="AI Vendor">
                    <select className="input" value={vendor} onChange={(e) => {
                      const v = e.target.value;
                      setVendor(v);
                      setModel(v === "openai" ? "gpt-4o-mini" : "gemini-2.5-flash");
                    }}>
                      <option value="gemini">Google Gemini</option>
                      <option value="openai">OpenAI</option>
                    </select>
                  </Field>
                  <Field label="Model">
                    <input className="input" value={model} onChange={(e) => setModel(e.target.value)} />
                  </Field>
                </div>
              </>
            )}

            {editing === "whatsapp" && (
              <Field label="Meta Phone Number ID">
                <input className="input" value={phoneNumberId} onChange={(e) => setPhoneNumberId(e.target.value)} placeholder="100000000000001" />
              </Field>
            )}

            {editing === "abdm" && (
              <Field label="ABDM Client ID">
                <input className="input" value={clientId} onChange={(e) => setClientId(e.target.value)} placeholder="SBX_..." />
              </Field>
            )}

            <Field label={activeMeta.secretLabel}>
              <input
                className="input"
                type="password"
                value={secretValue}
                onChange={(e) => setSecretValue(e.target.value)}
                placeholder={current.has_secrets ? "•••••••• (stored encrypted)" : "Paste API key / secret"}
              />
            </Field>

            <button className="btn btn-primary" type="submit" disabled={saving}>
              {saving ? "Encrypting & Saving..." : "🔒 Save Encrypted Settings"}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
