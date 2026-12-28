import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field } from "../../components/ui.jsx";

const DEFAULTS = {
  hospital: {
    invoice_prefix: "HOSP",
    opd_prefix: "OPD",
    gst_percent: 0,
    default_consult_fee: 500,
    payroll_mode: "Separate",
    thermal_paper: "80mm",
    require_discharge_checklist: true,
    whatsapp_auto_receipt: true,
  },
  pharmacy_partner: {
    invoice_prefix: "MED",
    drug_license_no: "",
    gstin: "",
    gst_percent: 12,
    expiry_alert_days: 90,
    low_stock_alert_qty: 10,
    require_rx_schedule_h: true,
    thermal_paper: "80mm",
    home_delivery: true,
  },
  lab_partner: {
    invoice_prefix: "LAB",
    nabl_number: "",
    pathologist_name: "",
    gst_percent: 0,
    home_collection_fee: 150,
    auto_verify_delta: true,
    whatsapp_auto_report: true,
    thermal_paper: "80mm",
  },
};

export function TenantSettingsPage({ session, notify }) {
  const [meta, setMeta] = useState({ tenant_type: "hospital", tenant_name: session?.tenant_name || "", tenant_slug: session?.tenant_slug || "", drug_license_no: "" });
  const [cfg, setCfg] = useState(DEFAULTS.hospital);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  async function load() {
    setLoading(true);
    try {
      const res = await request("/api/settings/tenant-config");
      const tType = res?.tenant_type || (["Pharmacist", "StoreManager"].includes(session?.role) ? "pharmacy_partner" : session?.role === "LabTech" ? "lab_partner" : "hospital");
      setMeta({
        tenant_type: tType,
        tenant_name: res?.tenant_name || session?.tenant_name || "",
        tenant_slug: res?.tenant_slug || session?.tenant_slug || "",
        drug_license_no: res?.drug_license_no || res?.config?.drug_license_no || "",
      });
      setCfg({ ...(DEFAULTS[tType] || DEFAULTS.hospital), ...(res?.config || {}) });
    } catch (err) {
      notify(err.message || "Could not load settings");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { load(); }, [session?.tenant_id]);

  function setVal(key, val) {
    setCfg((prev) => ({ ...prev, [key]: val }));
  }

  async function save(e) {
    e.preventDefault();
    setSaving(true);
    try {
      const payload = {
        config: {
          ...cfg,
          ...(meta.tenant_type === "pharmacy_partner" ? { drug_license_no: meta.drug_license_no || cfg.drug_license_no || "" } : {}),
        },
        drug_license_no: meta.tenant_type === "pharmacy_partner" ? (meta.drug_license_no || cfg.drug_license_no || "") : "",
      };
      await request("/api/settings/tenant-config", {
        method: "PUT",
        body: JSON.stringify(payload),
      });
      notify("Settings saved successfully!");
      await load();
    } catch (err) {
      notify(err.message || "Save failed");
    } finally {
      setSaving(false);
    }
  }

  if (loading) {
    return <div className="card"><div className="skeleton" style={{ height: 180 }} /></div>;
  }

  const isPharmacy = meta.tenant_type === "pharmacy_partner";
  const isLab = meta.tenant_type === "lab_partner";
  const heading = isPharmacy
    ? "Medical & Pharmacy Store Settings"
    : isLab
      ? "Pathology & Diagnostic Lab Settings"
      : "Hospital Operations Settings";
  const badgeText = isPharmacy ? "Pharmacy Partner" : isLab ? "Lab Partner" : "Hospital Mode";

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="card">
        <div className="between" style={{ gap: 10 }}>
          <div>
            <h3>{heading}</h3>
            <div className="muted">
              {meta.tenant_name} · Tenant code <strong>{meta.tenant_slug}</strong>
            </div>
          </div>
          <span className="badge badge-brand">{badgeText}</span>
        </div>

        <form onSubmit={save} className="grid mt-3" style={{ gap: 14 }}>
          {isPharmacy && (
            <>
              <div className="grid grid-3" style={{ gap: 12 }}>
                <Field label="Drug License No (Form 20B / 21B)">
                  <input className="input" placeholder="MH-CSN-20B-XXXX" value={meta.drug_license_no || cfg.drug_license_no || ""} onChange={(e) => { setMeta({ ...meta, drug_license_no: e.target.value }); setVal("drug_license_no", e.target.value); }} />
                </Field>
                <Field label="GSTIN">
                  <input className="input" placeholder="27AAECS1234F1Z5" value={cfg.gstin || ""} onChange={(e) => setVal("gstin", e.target.value)} />
                </Field>
                <Field label="Default GST %">
                  <select className="input" value={Number(cfg.gst_percent ?? 12)} onChange={(e) => setVal("gst_percent", Number(e.target.value))}>
                    <option value={0}>0% (Exempt)</option>
                    <option value={5}>5%</option>
                    <option value={12}>12%</option>
                    <option value={18}>18%</option>
                  </select>
                </Field>
              </div>
              <div className="grid grid-3" style={{ gap: 12 }}>
                <Field label="Receipt / Invoice Prefix">
                  <input className="input" value={cfg.invoice_prefix || "MED"} onChange={(e) => setVal("invoice_prefix", e.target.value)} />
                </Field>
                <Field label="Near-Expiry Alert (Days)">
                  <input className="input" type="number" min="7" max="365" value={cfg.expiry_alert_days ?? 90} onChange={(e) => setVal("expiry_alert_days", Number(e.target.value))} />
                </Field>
                <Field label="Low-Stock Alert Qty">
                  <input className="input" type="number" min="1" max="500" value={cfg.low_stock_alert_qty ?? 10} onChange={(e) => setVal("low_stock_alert_qty", Number(e.target.value))} />
                </Field>
              </div>
              <div className="grid grid-2" style={{ gap: 12 }}>
                <Field label="Thermal Printer Paper Size">
                  <select className="input" value={cfg.thermal_paper || "80mm"} onChange={(e) => setVal("thermal_paper", e.target.value)}>
                    <option value="80mm">80mm Thermal Roll</option>
                    <option value="58mm">58mm Compact Roll</option>
                    <option value="A4">A4 Full GST Invoice</option>
                  </select>
                </Field>
                <div className="grid" style={{ gap: 8, alignContent: "center", paddingTop: 14 }}>
                  <label className="row" style={{ gap: 8 }}>
                    <input type="checkbox" checked={Boolean(cfg.require_rx_schedule_h)} onChange={(e) => setVal("require_rx_schedule_h", e.target.checked)} />
                    <span>Require prescription upload for Schedule H / H1 drugs</span>
                  </label>
                  <label className="row" style={{ gap: 8 }}>
                    <input type="checkbox" checked={Boolean(cfg.home_delivery)} onChange={(e) => setVal("home_delivery", e.target.checked)} />
                    <span>Enable home delivery & WhatsApp order updates</span>
                  </label>
                </div>
              </div>
            </>
          )}

          {isLab && (
            <>
              <div className="grid grid-3" style={{ gap: 12 }}>
                <Field label="NABL Accreditation No">
                  <input className="input" placeholder="MC-XXXX" value={cfg.nabl_number || ""} onChange={(e) => setVal("nabl_number", e.target.value)} />
                </Field>
                <Field label="Sign-Off Pathologist Name">
                  <input className="input" placeholder="Dr. A. Kulkarni, MD" value={cfg.pathologist_name || ""} onChange={(e) => setVal("pathologist_name", e.target.value)} />
                </Field>
                <Field label="Report / Receipt Prefix">
                  <input className="input" value={cfg.invoice_prefix || "LAB"} onChange={(e) => setVal("invoice_prefix", e.target.value)} />
                </Field>
              </div>
              <div className="grid grid-3" style={{ gap: 12 }}>
                <Field label="Home Collection Fee (₹)">
                  <input className="input" type="number" min="0" value={cfg.home_collection_fee ?? 150} onChange={(e) => setVal("home_collection_fee", Number(e.target.value))} />
                </Field>
                <Field label="Default GST %">
                  <input className="input" type="number" min="0" max="28" value={cfg.gst_percent ?? 0} onChange={(e) => setVal("gst_percent", Number(e.target.value))} />
                </Field>
                <Field label="Slip Print Size">
                  <select className="input" value={cfg.thermal_paper || "80mm"} onChange={(e) => setVal("thermal_paper", e.target.value)}>
                    <option value="80mm">80mm Barcode / Slip</option>
                    <option value="A4">A4 Lab Report</option>
                  </select>
                </Field>
              </div>
              <div className="row" style={{ gap: 18, flexWrap: "wrap" }}>
                <label className="row" style={{ gap: 8 }}>
                  <input type="checkbox" checked={Boolean(cfg.auto_verify_delta)} onChange={(e) => setVal("auto_verify_delta", e.target.checked)} />
                  <span>Enable delta auto-verification rules</span>
                </label>
                <label className="row" style={{ gap: 8 }}>
                  <input type="checkbox" checked={Boolean(cfg.whatsapp_auto_report)} onChange={(e) => setVal("whatsapp_auto_report", e.target.checked)} />
                  <span>Auto-send approved PDF reports on WhatsApp</span>
                </label>
              </div>
            </>
          )}

          {!isPharmacy && !isLab && (
            <>
              <div className="grid grid-3" style={{ gap: 12 }}>
                <Field label="Invoice Prefix">
                  <input className="input" value={cfg.invoice_prefix || "EWH"} onChange={(e) => setVal("invoice_prefix", e.target.value)} />
                </Field>
                <Field label="OPD Token Prefix">
                  <input className="input" value={cfg.opd_prefix || "OPD"} onChange={(e) => setVal("opd_prefix", e.target.value)} />
                </Field>
                <Field label="Default Consultation Fee (₹)">
                  <input className="input" type="number" min="0" value={cfg.default_consult_fee ?? 500} onChange={(e) => setVal("default_consult_fee", Number(e.target.value))} />
                </Field>
              </div>
              <div className="grid grid-3" style={{ gap: 12 }}>
                <Field label="Default Hospital GST %">
                  <input className="input" type="number" min="0" max="28" value={cfg.gst_percent ?? 0} onChange={(e) => setVal("gst_percent", Number(e.target.value))} />
                </Field>
                <Field label="Department Payroll Mode">
                  <select className="input" value={cfg.payroll_mode || "Separate"} onChange={(e) => setVal("payroll_mode", e.target.value)}>
                    <option value="Separate">Separate (Hospital / Canteen / Pharmacy / Lab)</option>
                    <option value="Combined">Combined Single Hospital Payroll</option>
                  </select>
                </Field>
                <Field label="Default Print Paper Size">
                  <select className="input" value={cfg.thermal_paper || "80mm"} onChange={(e) => setVal("thermal_paper", e.target.value)}>
                    <option value="80mm">80mm Thermal Roll</option>
                    <option value="58mm">58mm Thermal Roll</option>
                    <option value="A4">A4 Full Page</option>
                  </select>
                </Field>
              </div>
              <div className="row" style={{ gap: 18, flexWrap: "wrap" }}>
                <label className="row" style={{ gap: 8 }}>
                  <input type="checkbox" checked={Boolean(cfg.require_discharge_checklist)} onChange={(e) => setVal("require_discharge_checklist", e.target.checked)} />
                  <span>Require 5-department discharge clearance before gate-pass</span>
                </label>
                <label className="row" style={{ gap: 8 }}>
                  <input type="checkbox" checked={Boolean(cfg.whatsapp_auto_receipt)} onChange={(e) => setVal("whatsapp_auto_receipt", e.target.checked)} />
                  <span>Auto-send OPD token & receipt on WhatsApp</span>
                </label>
              </div>
            </>
          )}

          <div className="row" style={{ justifyContent: "flex-end", borderTop: "1px solid var(--border)", paddingTop: 12 }}>
            <button type="button" className="btn" onClick={load}>Reset</button>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? "Saving..." : "Save Settings"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
