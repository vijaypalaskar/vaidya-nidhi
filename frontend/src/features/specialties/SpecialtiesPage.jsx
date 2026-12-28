import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge } from "../../components/ui.jsx";
import { DentalPack } from "./packs/DentalPack.jsx";
import { CardiologyPack } from "./packs/CardiologyPack.jsx";
import { PathologyPack } from "./packs/PathologyPack.jsx";
import { PsychiatryPack } from "./packs/PsychiatryPack.jsx";
import { PediatricsPack } from "./packs/PediatricsPack.jsx";
import { IvfPack } from "./packs/IvfPack.jsx";
import { OrthoPack } from "./packs/OrthoPack.jsx";
import { OphthalPack } from "./packs/OphthalPack.jsx";
import { OncologyPack } from "./packs/OncologyPack.jsx";
import { AyurvedaPack } from "./packs/AyurvedaPack.jsx";
import {
  DermaPack, EndocrinePack, EntPack, GastroPack,
  MaternityPack, NeurologyPack, PulmoPack, UrologyPack,
} from "./packs/NewSpecialtyPacks.jsx";

export function SpecialtiesPage({ packs, session, onRefresh, onNavigate, notify }) {
  const [activePack, setActivePack] = useState("dental");
  const [records, setRecords] = useState([]);
  const [usage, setUsage] = useState(null);
  const [requests, setRequests] = useState([]);
  const [reqTarget, setReqTarget] = useState(null);
  const [reqReason, setReqReason] = useState("");

  async function loadMeta() {
    const [u, rq] = await Promise.all([
      request("/api/plans/my-usage").catch(() => null),
      request("/api/specialties/requests").catch(() => []),
    ]);
    setUsage(u);
    setRequests(Array.isArray(rq) ? rq : []);
  }

  useEffect(() => { loadMeta(); }, [packs.length, session?.tenant_id]);

  const enabledCount = packs.filter((p) => p.enabled).length;
  const maxSpecs = usage?.max_specialties ?? 18;
  const atPlanLimit = session.role !== "SuperAdmin" && enabledCount >= maxSpecs;

  async function togglePack(pack) {
    if (!pack.enabled && atPlanLimit) {
      setReqTarget(pack);
      setReqReason("");
      return;
    }
    try {
      await request(`/api/tenants/${session.tenant_id}/specialties`, {
        method: "PUT",
        body: JSON.stringify({ pack_key: pack.key, enabled: !pack.enabled }),
      });
      notify(`${pack.name} ${!pack.enabled ? "enabled" : "disabled"}`);
      onRefresh();
      loadMeta();
    } catch (err) {
      notify(err.message);
      if (String(err.message).toLowerCase().includes("limit")) {
        setReqTarget(pack);
      }
    }
  }

  async function submitRequest(e) {
    e.preventDefault();
    if (!reqTarget) return;
    try {
      await request("/api/specialties/requests", {
        method: "POST",
        body: JSON.stringify({ pack_key: reqTarget.key, reason: reqReason }),
      });
      notify(`Request sent to SuperAdmin to enable ${reqTarget.name}`);
      setReqTarget(null);
      setReqReason("");
      loadMeta();
    } catch (err) {
      notify(err.message);
    }
  }

  async function loadRecords(packKey) {
    try {
      const data = await request(`/api/specialties/${packKey}/records`);
      setRecords(Array.isArray(data) ? data : []);
    } catch {
      setRecords([]);
    }
  }

  useEffect(() => { loadRecords(activePack); }, [activePack]);

  async function saveRecord(packKey, title, data) {
    try {
      await request(`/api/specialties/${packKey}/records`, {
        method: "POST",
        body: JSON.stringify({ title, data }),
      });
      notify(`Saved ${title} to ${packKey}`);
      loadRecords(packKey);
    } catch (err) { notify(err.message); }
  }

  async function payAddon(reqRow) {
    try {
      await request(`/api/specialties/requests/${reqRow.id}/pay`, { method: "POST" });
      notify(`Paid ₹${reqRow.amount_inr} & unlocked ${reqRow.pack_key}!`);
      onRefresh();
      loadMeta();
    } catch (err) {
      notify(err.message);
    }
  }

  const pendingPackKeys = new Set(requests.filter((r) => r.status === "Pending").map((r) => r.pack_key));
  const isAdminLike = ["HospitalAdmin", "MedicalSuperintendent", "SuperAdmin"].includes(session.role);

  return (
    <div className="grid" style={{ gap: 16 }}>
      {/* Plan Quota Banner */}
      <div className="card between" style={{ background: atPlanLimit ? "var(--warning-bg)" : "var(--brand-soft)", borderColor: atPlanLimit ? "#f59e0b" : "var(--brand)" }}>
        <div>
          <strong>Plan: {usage?.plan_name || "Enterprise"} — {enabledCount} / {maxSpecs} Specialty Packs Enabled</strong>
          <div className="muted" style={{ fontSize: 12 }}>
            {atPlanLimit
              ? "Plan limit reached. Request SuperAdmin approval to unlock a specific pack, or upgrade your plan."
              : "Toggle packs included in your plan anytime."}
          </div>
        </div>
        {isAdminLike && onNavigate && (
          <button type="button" className="btn btn-primary" onClick={() => onNavigate("plans")}>View Plans & Upgrade →</button>
        )}
      </div>

      <div className="grid grid-3">
        {packs.map((p) => {
          const isPending = pendingPackKeys.has(p.key);
          return (
            <div className="card" key={p.key} style={{ borderColor: activePack === p.key ? "var(--brand)" : "var(--border)" }}>
              <div className="between">
                <span className="badge badge-brand">{p.category}</span>
                {p.enabled ? (
                  <button className="btn btn-primary" onClick={() => togglePack(p)}>Enabled ✓</button>
                ) : isPending ? (
                  <span className="badge badge-warn">Pending Approval</span>
                ) : atPlanLimit ? (
                  <button className="btn" onClick={() => { setReqTarget(p); setReqReason(""); }}>Request Enable</button>
                ) : (
                  <button className="btn" onClick={() => togglePack(p)}>Enable</button>
                )}
              </div>
              <h4 className="mt-2">{p.name}</h4>
              <p className="muted mt-1" style={{ fontSize: 12 }}>{p.description}</p>
              <button className="btn mt-2" style={{ width: "100%" }} onClick={() => setActivePack(p.key)}>
                {activePack === p.key ? "Workspace Open ↓" : "Open Deep Workspace"}
              </button>
            </div>
          );
        })}
      </div>

      {requests.length > 0 && (
        <div className="card">
          <h4>My Specialty Enable Requests ({requests.length})</h4>
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Pack</th><th>Mode</th><th>Reason</th><th>Status</th><th>SuperAdmin Note</th><th>Action / Date</th></tr></thead>
              <tbody>
                {requests.map((r) => (
                  <tr key={r.id}>
                    <td><strong>{r.pack_key}</strong></td>
                    <td>
                      <span className={`badge ${r.billing_mode === "Paid" ? "badge-warn" : "badge-ok"}`}>
                        {r.billing_mode === "Paid" ? `Paid ₹${Number(r.amount_inr || 0).toLocaleString("en-IN")}` : "Free"}
                      </span>
                    </td>
                    <td>{r.reason || "—"}</td>
                    <td><StatusBadge status={r.status} /></td>
                    <td>{r.admin_note || "—"}</td>
                    <td style={{ fontSize: 11.5 }}>
                      {r.status === "Approved" && r.billing_mode === "Paid" && r.payment_status === "Pending" ? (
                        <button type="button" className="btn btn-primary" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => payAddon(r)}>
                          Pay ₹{Number(r.amount_inr).toLocaleString("en-IN")} & Unlock
                        </button>
                      ) : r.payment_status === "Paid" ? (
                        <span className="badge badge-ok">Paid & Unlocked</span>
                      ) : (
                        String(r.created_at).slice(0, 10)
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      <div className="card">
        <h3>Interactive Workspace: <span style={{ color: "var(--brand)" }}>{packs.find((p) => p.key === activePack)?.name || activePack}</span></h3>
        <div className="mt-2">
          {activePack === "dental" && <DentalPack onSave={(t, d) => saveRecord("dental", t, d)} />}
          {activePack === "cardiology" && <CardiologyPack onSave={(t, d) => saveRecord("cardiology", t, d)} />}
          {activePack === "pathology" && <PathologyPack onSave={(t, d) => saveRecord("pathology", t, d)} />}
          {activePack === "psychiatry" && <PsychiatryPack onSave={(t, d) => saveRecord("psychiatry", t, d)} />}
          {activePack === "pediatrics_nicu" && <PediatricsPack onSave={(t, d) => saveRecord("pediatrics_nicu", t, d)} notify={notify} />}
          {activePack === "ivf_gynec" && <IvfPack onSave={(t, d) => saveRecord("ivf_gynec", t, d)} />}
          {activePack === "orthopedics" && <OrthoPack onSave={(t, d) => saveRecord("orthopedics", t, d)} />}
          {activePack === "ophthalmology" && <OphthalPack onSave={(t, d) => saveRecord("ophthalmology", t, d)} />}
          {activePack === "oncology_dialysis" && <OncologyPack onSave={(t, d) => saveRecord("oncology_dialysis", t, d)} />}
          {activePack === "ayurveda" && <AyurvedaPack onSave={(t, d) => saveRecord("ayurveda", t, d)} notify={notify} />}
          {activePack === "neurology" && <NeurologyPack onSave={(t, d) => saveRecord("neurology", t, d)} />}
          {activePack === "maternity_labor" && <MaternityPack onSave={(t, d) => saveRecord("maternity_labor", t, d)} />}
          {activePack === "endocrinology" && <EndocrinePack onSave={(t, d) => saveRecord("endocrinology", t, d)} />}
          {activePack === "dermatology" && <DermaPack onSave={(t, d) => saveRecord("dermatology", t, d)} />}
          {activePack === "ent" && <EntPack onSave={(t, d) => saveRecord("ent", t, d)} />}
          {activePack === "gastroenterology" && <GastroPack onSave={(t, d) => saveRecord("gastroenterology", t, d)} />}
          {activePack === "pulmonology" && <PulmoPack onSave={(t, d) => saveRecord("pulmonology", t, d)} />}
          {activePack === "urology_nephrology" && <UrologyPack onSave={(t, d) => saveRecord("urology_nephrology", t, d)} />}
        </div>

        <div className="mt-3">
          <h4>Saved Records ({records.length})</h4>
          <div className="mt-1" style={{ display: "grid", gap: 6 }}>
            {records.length === 0 && <div className="muted" style={{ fontSize: 12 }}>No records saved yet for this specialty pack.</div>}
            {records.map((r) => (
              <div key={r.id} className="between" style={{ padding: "8px 10px", background: "var(--surface-subtle)", borderRadius: 8, fontSize: 12.5 }}>
                <div><strong>{r.title}</strong><div className="muted" style={{ fontSize: 11 }}>{JSON.stringify(r.data)}</div></div>
                <span className="muted" style={{ fontSize: 11 }}>{String(r.created_at).slice(0, 10)}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      <Modal open={Boolean(reqTarget)} title={`Request Pack: ${reqTarget?.name || ""}`} onClose={() => setReqTarget(null)}>
        <form onSubmit={submitRequest} className="grid" style={{ gap: 12 }}>
          <div className="muted" style={{ fontSize: 12.5 }}>
            Your current <strong>{usage?.plan_name}</strong> plan includes {maxSpecs} specialty packs. Send a request to SuperAdmin to enable <strong>{reqTarget?.name}</strong> as an approved add-on.
          </div>
          <Field label="Reason / Department Requirement">
            <textarea className="input" rows={3} required placeholder="e.g. Launching Cardiology OPD next month with 2 consultants..." value={reqReason} onChange={(e) => setReqReason(e.target.value)} />
          </Field>
          <div className="row">
            <button type="submit" className="btn btn-primary">Send Request to SuperAdmin</button>
            {isAdminLike && onNavigate && (
              <button type="button" className="btn" onClick={() => { setReqTarget(null); onNavigate("plans"); }}>Upgrade Plan Instead</button>
            )}
          </div>
        </form>
      </Modal>
    </div>
  );
}
