import { useEffect, useState } from "react";
import { Flame, ShieldAlert, ShieldCheck, Volume2 } from "lucide-react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

function playAlarmTone() {
  try {
    const AudioCtx = window.AudioContext || window.webkitAudioContext;
    if (!AudioCtx) return;
    const ctx = new AudioCtx();
    [880, 660, 880, 660].forEach((freq, idx) => {
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = "triangle";
      osc.frequency.value = freq;
      gain.gain.value = 0.08;
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start(ctx.currentTime + idx * 0.22);
      osc.stop(ctx.currentTime + idx * 0.22 + 0.18);
    });
  } catch {}
}

const CAN_MANAGE_ROLES = [
  "SuperAdmin", "HospitalAdmin", "MedicalSuperintendent",
  "Security", "BiomedicalEngineer", "NursingHead",
  "Pharmacist", "StoreManager", "LabTech",
];

export function FireSafetyPage({ session, onAlarmChanged, notify }) {
  const [tab, setTab] = useState("alarms");
  const [data, setData] = useState({ active_count: 0, equipment_total: 0, due_or_expired: 0, drills_count: 0, active_alarms: [], alarms: [], equipment: [], drills: [] });
  const [alarmModal, setAlarmModal] = useState(false);
  const [eqModal, setEqModal] = useState(false);
  const [drillModal, setDrillModal] = useState(false);
  const [alarmForm, setAlarmForm] = useState({ zone_name: "", floor_label: "Ground Floor", severity: "Emergency", trigger_source: "ManualSOS", description: "" });
  const [eqForm, setEqForm] = useState({ asset_tag: "", equipment_type: "Extinguisher-ABC", floor_zone: "", last_inspected: "", next_due_date: "", status: "OK", notes: "" });
  const [drillForm, setDrillForm] = useState({ drill_date: "", zone_name: "", participants_count: 20, evacuation_seconds: 180, coordinator: "", observations: "", passed: true });
  const canManage = CAN_MANAGE_ROLES.includes(session?.role);

  async function load() {
    const res = await request("/api/ops/fire-safety/summary").catch(() => null);
    if (res) {
      setData(res);
      if (onAlarmChanged) onAlarmChanged(res.active_alarms || []);
    }
  }

  useEffect(() => { load(); }, [session?.tenant_id]);

  async function submitAlarm(e) {
    e.preventDefault();
    try {
      const res = await request("/api/ops/fire-safety/alarms", {
        method: "POST",
        body: JSON.stringify(alarmForm),
      });
      if (alarmForm.severity !== "Drill") playAlarmTone();
      notify(`CODE RED ${res.alarm_code} triggered for ${alarmForm.zone_name}!`);
      setAlarmModal(false);
      setAlarmForm({ zone_name: "", floor_label: "Ground Floor", severity: "Emergency", trigger_source: "ManualSOS", description: "" });
      load();
    } catch (err) { notify(err.message); }
  }

  async function updateAlarm(alarm, status) {
    try {
      await request(`/api/ops/fire-safety/alarms/${alarm.id}`, {
        method: "PATCH",
        body: JSON.stringify({ status }),
      });
      notify(`Alarm ${alarm.alarm_code} marked ${status}`);
      load();
    } catch (err) { notify(err.message); }
  }

  async function submitEq(e) {
    e.preventDefault();
    try {
      await request("/api/ops/fire-safety/equipment", { method: "POST", body: JSON.stringify(eqForm) });
      notify(`Added fire safety asset ${eqForm.asset_tag}`);
      setEqModal(false);
      setEqForm({ asset_tag: "", equipment_type: "Extinguisher-ABC", floor_zone: "", last_inspected: "", next_due_date: "", status: "OK", notes: "" });
      load();
    } catch (err) { notify(err.message); }
  }

  async function markEq(eq, status) {
    try {
      await request(`/api/ops/fire-safety/equipment/${eq.id}`, { method: "PATCH", body: JSON.stringify({ status }) });
      notify(`${eq.asset_tag} marked ${status}`);
      load();
    } catch (err) { notify(err.message); }
  }

  async function removeEq(eq) {
    try {
      await request(`/api/ops/fire-safety/equipment/${eq.id}`, { method: "DELETE" });
      notify(`Removed ${eq.asset_tag}`);
      load();
    } catch (err) { notify(err.message); }
  }

  async function submitDrill(e) {
    e.preventDefault();
    try {
      await request("/api/ops/fire-safety/drills", {
        method: "POST",
        body: JSON.stringify({
          ...drillForm,
          participants_count: Number(drillForm.participants_count || 0),
          evacuation_seconds: Number(drillForm.evacuation_seconds || 0),
        }),
      });
      notify("Mock evacuation drill logged");
      setDrillModal(false);
      setDrillForm({ drill_date: "", zone_name: "", participants_count: 20, evacuation_seconds: 180, coordinator: "", observations: "", passed: true });
      load();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      {/* Live Active Alarm Hero */}
      {data.active_count > 0 && (
        <div className="fire-alarm-banner" style={{ borderRadius: 12, padding: "14px 18px" }}>
          <div className="row" style={{ gap: 10 }}>
            <Flame size={22} />
            <div>
              <strong>CODE RED ACTIVE — {data.active_count} active fire alert(s)</strong>
              <div style={{ fontSize: 12.5, opacity: 0.95 }}>
                {data.active_alarms.map((a) => `${a.alarm_code}: ${a.zone_name} (${a.floor_label}) [${a.severity}]`).join(" · ")}
              </div>
            </div>
          </div>
          <div className="row" style={{ gap: 8 }}>
            <button type="button" className="btn" style={{ background: "#fff", color: "#991b1b", fontWeight: 700 }} onClick={playAlarmTone}>
              <Volume2 size={14} /> Sound Chime
            </button>
          </div>
        </div>
      )}

      {/* Header Action Card */}
      <div className="card">
        <div className="between" style={{ gap: 12 }}>
          <div>
            <h3>Fire Safety Alarm & NABH Compliance (Code Red)</h3>
            <div className="muted">Instant fire alarm broadcast, extinguishers & hydrant inspections, and mock evacuation drills for {session?.tenant_name}.</div>
          </div>
          <button type="button" className="btn btn-danger" style={{ fontWeight: 700, padding: "10px 16px" }} onClick={() => setAlarmModal(true)}>
            <ShieldAlert size={16} /> Trigger Fire Alarm (Code Red)
          </button>
        </div>
      </div>

      <div className="grid grid-4">
        <KPI label="Active Alarms" value={data.active_count} sub={data.active_count > 0 ? "Immediate response required!" : "All zones clear"} />
        <KPI label="Fire Equipment" value={data.equipment_total} sub="Extinguishers, hydrants & panels" />
        <KPI label="Refill / Due Soon" value={data.due_or_expired} sub="Needs inspection / refill" />
        <KPI label="Mock Drills Logged" value={data.drills_count} sub="Evacuation readiness" />
      </div>

      <div className="tabs">
        <button type="button" className={`tab-btn ${tab === "alarms" ? "active" : ""}`} onClick={() => setTab("alarms")}>Active Alarms & Log ({data.alarms.length})</button>
        <button type="button" className={`tab-btn ${tab === "equipment" ? "active" : ""}`} onClick={() => setTab("equipment")}>Equipment & Refill ({data.equipment.length})</button>
        <button type="button" className={`tab-btn ${tab === "drills" ? "active" : ""}`} onClick={() => setTab("drills")}>Mock Drills ({data.drills.length})</button>
        <button type="button" className={`tab-btn ${tab === "guide" ? "active" : ""}`} onClick={() => setTab("guide")}>R.A.C.E. / P.A.S.S. Guide</button>
      </div>

      {tab === "alarms" && (
        <div className="card table-wrap">
          <div className="between" style={{ marginBottom: 10 }}>
            <h3>Fire Alarm History</h3>
            <button type="button" className="btn" style={{ fontSize: 12 }} onClick={load}>Refresh</button>
          </div>
          <table>
            <thead><tr><th>Code</th><th>Zone / Floor</th><th>Severity</th><th>Source</th><th>Triggered By</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {data.alarms.map((a) => (
                <tr key={a.id}>
                  <td><strong>{a.alarm_code}</strong><div className="muted" style={{ fontSize: 11 }}>{String(a.triggered_at).slice(0, 16).replace("T", " ")}</div></td>
                  <td><strong>{a.zone_name}</strong><div className="muted" style={{ fontSize: 11 }}>{a.floor_label}</div></td>
                  <td><span className={`badge ${a.severity === "Emergency" ? "badge-danger" : a.severity === "Warning" ? "badge-warn" : "badge-brand"}`}>{a.severity}</span></td>
                  <td>{a.trigger_source}</td>
                  <td>{a.triggered_by}</td>
                  <td><StatusBadge status={a.status} /></td>
                  <td>
                    {canManage && a.status !== "Cleared" ? (
                      <div className="row" style={{ gap: 6 }}>
                        {a.status === "Active" && <button type="button" className="btn" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => updateAlarm(a, "Acknowledged")}>Acknowledge</button>}
                        <button type="button" className="btn btn-primary" style={{ padding: "4px 9px", fontSize: 11.5 }} onClick={() => updateAlarm(a, "Cleared")}>All Clear</button>
                      </div>
                    ) : (
                      <span className="muted" style={{ fontSize: 11.5 }}>{a.cleared_by ? `Cleared by ${a.cleared_by}` : "—"}</span>
                    )}
                  </td>
                </tr>
              ))}
              {data.alarms.length === 0 && <tr><td colSpan={7} className="muted">No fire alarms logged yet. All zones clear.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "equipment" && (
        <div className="card table-wrap">
          <div className="between" style={{ marginBottom: 10 }}>
            <h3>Fire Extinguishers, Hydrants & Exit Checks</h3>
            {canManage && <button type="button" className="btn btn-primary" onClick={() => setEqModal(true)}>+ Add Equipment</button>}
          </div>
          <table>
            <thead><tr><th>Asset Tag</th><th>Type</th><th>Floor / Zone</th><th>Last Inspected</th><th>Next Due</th><th>Status</th><th>Action</th></tr></thead>
            <tbody>
              {data.equipment.map((eq) => (
                <tr key={eq.id}>
                  <td><strong>{eq.asset_tag}</strong><div className="muted" style={{ fontSize: 11 }}>{eq.notes}</div></td>
                  <td>{eq.equipment_type}</td>
                  <td>{eq.floor_zone}</td>
                  <td>{eq.last_inspected || "—"}</td>
                  <td>{eq.next_due_date || "—"}</td>
                  <td><span className={`badge ${eq.status === "OK" ? "badge-ok" : eq.status === "DueSoon" ? "badge-warn" : "badge-danger"}`}>{eq.status}</span></td>
                  <td>
                    {canManage && (
                      <div className="row" style={{ gap: 5 }}>
                        <button type="button" className="btn" style={{ padding: "3px 8px", fontSize: 11 }} onClick={() => markEq(eq, "OK")}>OK</button>
                        <button type="button" className="btn" style={{ padding: "3px 8px", fontSize: 11 }} onClick={() => markEq(eq, "NeedsRefill")}>Refill</button>
                        <button type="button" className="btn btn-danger" style={{ padding: "3px 8px", fontSize: 11 }} onClick={() => removeEq(eq)}>Delete</button>
                      </div>
                    )}
                  </td>
                </tr>
              ))}
              {data.equipment.length === 0 && <tr><td colSpan={7} className="muted">No fire safety equipment registered yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "drills" && (
        <div className="card table-wrap">
          <div className="between" style={{ marginBottom: 10 }}>
            <h3>Mock Evacuation Drill Register</h3>
            {canManage && <button type="button" className="btn btn-primary" onClick={() => setDrillModal(true)}>+ Log Mock Drill</button>}
          </div>
          <table>
            <thead><tr><th>Date</th><th>Zone</th><th>Participants</th><th>Evac Time</th><th>Coordinator</th><th>Result</th><th>Observations</th></tr></thead>
            <tbody>
              {data.drills.map((d) => (
                <tr key={d.id}>
                  <td>{d.drill_date}</td>
                  <td><strong>{d.zone_name}</strong></td>
                  <td>{d.participants_count}</td>
                  <td>{d.evacuation_seconds}s</td>
                  <td>{d.coordinator || "—"}</td>
                  <td><span className={`badge ${d.passed ? "badge-ok" : "badge-danger"}`}>{d.passed ? "Passed" : "Needs Retrain"}</span></td>
                  <td style={{ fontSize: 12 }}>{d.observations || "—"}</td>
                </tr>
              ))}
              {data.drills.length === 0 && <tr><td colSpan={7} className="muted">No mock drills recorded yet.</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {tab === "guide" && (
        <div className="grid grid-2" style={{ gap: 16 }}>
          <div className="card">
            <h3 className="row" style={{ gap: 8 }}><ShieldAlert size={18} color="#dc2626" /> R.A.C.E. Hospital Fire Protocol</h3>
            <ul style={{ marginTop: 10, paddingLeft: 18, lineHeight: 1.85, fontSize: 13 }}>
              <li><strong>R — Rescue:</strong> Move patients in immediate danger (wheelchair / stretcher / drag sheet) to safe zone behind fire doors.</li>
              <li><strong>A — Alarm:</strong> Pull nearest Manual Call Point (MCP), dial extension / press <strong>Code Red</strong> above.</li>
              <li><strong>C — Confine:</strong> Close doors & windows; shut off zone medical oxygen (MGPS) valve if instructed by officer.</li>
              <li><strong>E — Extinguish / Evacuate:</strong> Use proper extinguisher only for small fires; never use elevators. Assemble at Gate B.</li>
            </ul>
          </div>
          <div className="card">
            <h3 className="row" style={{ gap: 8 }}><ShieldCheck size={18} color="#0f766e" /> P.A.S.S. Extinguisher Method</h3>
            <ul style={{ marginTop: 10, paddingLeft: 18, lineHeight: 1.85, fontSize: 13 }}>
              <li><strong>P — Pull</strong> the safety pin breaking the tamper seal.</li>
              <li><strong>A — Aim</strong> the nozzle low at the base of the fire.</li>
              <li><strong>S — Squeeze</strong> the handle smoothly to discharge agent.</li>
              <li><strong>S — Sweep</strong> side to side across the base of flames.</li>
            </ul>
            <div className="muted mt-2" style={{ fontSize: 12 }}>
              <strong>Emergency Contacts:</strong> Fire Brigade: <strong>101</strong> · Ambulance: <strong>108</strong> · Hospital Disaster Control: <strong>Ext. 100</strong>
            </div>
          </div>
        </div>
      )}

      <Modal open={alarmModal} title="Trigger Code Red Fire Alarm" onClose={() => setAlarmModal(false)}>
        <form onSubmit={submitAlarm} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2">
            <Field label="Zone / Department">
              <input className="input" required placeholder="e.g. OT Complex / Pharmacy Backroom" value={alarmForm.zone_name} onChange={(e) => setAlarmForm({ ...alarmForm, zone_name: e.target.value })} />
            </Field>
            <Field label="Floor">
              <select className="input" value={alarmForm.floor_label} onChange={(e) => setAlarmForm({ ...alarmForm, floor_label: e.target.value })}>
                <option>Basement</option><option>Ground Floor</option><option>1st Floor</option><option>2nd Floor</option><option>3rd Floor</option><option>Terrace</option>
              </select>
            </Field>
          </div>
          <div className="grid grid-2">
            <Field label="Severity">
              <select className="input" value={alarmForm.severity} onChange={(e) => setAlarmForm({ ...alarmForm, severity: e.target.value })}>
                <option value="Emergency">Emergency (Real Fire)</option>
                <option value="Warning">Warning (Smoke / Smell)</option>
                <option value="Drill">Drill (Scheduled Test)</option>
              </select>
            </Field>
            <Field label="Trigger Source">
              <select className="input" value={alarmForm.trigger_source} onChange={(e) => setAlarmForm({ ...alarmForm, trigger_source: e.target.value })}>
                <option value="ManualSOS">Manual SOS / MCP</option>
                <option value="SmokePanel">Smoke Detector Panel</option>
                <option value="HeatDetector">Heat Detector</option>
                <option value="MockDrill">Mock Drill</option>
              </select>
            </Field>
          </div>
          <Field label="Details / Notes">
            <textarea className="input" rows={3} placeholder="Describe exact location or hazard..." value={alarmForm.description} onChange={(e) => setAlarmForm({ ...alarmForm, description: e.target.value })} />
          </Field>
          <button type="submit" className="btn btn-danger" style={{ padding: 10, fontWeight: 700 }}>
            🚨 Broadcast Code Red Alert Now
          </button>
        </form>
      </Modal>

      <Modal open={eqModal} title="Add Fire Safety Equipment" onClose={() => setEqModal(false)}>
        <form onSubmit={submitEq} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2">
            <Field label="Asset Tag"><input className="input" required placeholder="e.g. FE-2F-04" value={eqForm.asset_tag} onChange={(e) => setEqForm({ ...eqForm, asset_tag: e.target.value })} /></Field>
            <Field label="Equipment Type">
              <select className="input" value={eqForm.equipment_type} onChange={(e) => setEqForm({ ...eqForm, equipment_type: e.target.value })}>
                <option>Extinguisher-ABC</option><option>Extinguisher-CO2</option><option>Extinguisher-Foam</option>
                <option>Hydrant</option><option>SmokeDetector</option><option>SprinklerPanel</option><option>EmergencyExit</option><option>AlarmPanel</option>
              </select>
            </Field>
          </div>
          <Field label="Floor / Zone"><input className="input" required placeholder="e.g. 2nd Floor · East Corridor" value={eqForm.floor_zone} onChange={(e) => setEqForm({ ...eqForm, floor_zone: e.target.value })} /></Field>
          <div className="grid grid-3">
            <Field label="Last Inspected"><input className="input" type="date" value={eqForm.last_inspected} onChange={(e) => setEqForm({ ...eqForm, last_inspected: e.target.value })} /></Field>
            <Field label="Next Due Date"><input className="input" type="date" value={eqForm.next_due_date} onChange={(e) => setEqForm({ ...eqForm, next_due_date: e.target.value })} /></Field>
            <Field label="Status">
              <select className="input" value={eqForm.status} onChange={(e) => setEqForm({ ...eqForm, status: e.target.value })}>
                <option>OK</option><option>DueSoon</option><option>Expired</option><option>NeedsRefill</option>
              </select>
            </Field>
          </div>
          <Field label="Notes"><input className="input" value={eqForm.notes} onChange={(e) => setEqForm({ ...eqForm, notes: e.target.value })} /></Field>
          <button type="submit" className="btn btn-primary">Save Equipment</button>
        </form>
      </Modal>

      <Modal open={drillModal} title="Log Mock Evacuation Drill" onClose={() => setDrillModal(false)}>
        <form onSubmit={submitDrill} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2">
            <Field label="Drill Date"><input className="input" type="date" value={drillForm.drill_date} onChange={(e) => setDrillForm({ ...drillForm, drill_date: e.target.value })} /></Field>
            <Field label="Zone"><input className="input" required placeholder="e.g. ICU & Ground Lobby" value={drillForm.zone_name} onChange={(e) => setDrillForm({ ...drillForm, zone_name: e.target.value })} /></Field>
          </div>
          <div className="grid grid-3">
            <Field label="Participants"><input className="input" type="number" value={drillForm.participants_count} onChange={(e) => setDrillForm({ ...drillForm, participants_count: e.target.value })} /></Field>
            <Field label="Evac Time (sec)"><input className="input" type="number" value={drillForm.evacuation_seconds} onChange={(e) => setDrillForm({ ...drillForm, evacuation_seconds: e.target.value })} /></Field>
            <Field label="Coordinator"><input className="input" placeholder="Safety Officer" value={drillForm.coordinator} onChange={(e) => setDrillForm({ ...drillForm, coordinator: e.target.value })} /></Field>
          </div>
          <Field label="Observations"><textarea className="input" rows={2} value={drillForm.observations} onChange={(e) => setDrillForm({ ...drillForm, observations: e.target.value })} /></Field>
          <label className="row" style={{ gap: 8 }}>
            <input type="checkbox" checked={drillForm.passed} onChange={(e) => setDrillForm({ ...drillForm, passed: e.target.checked })} />
            <span>Drill passed target evacuation time (&lt; 4 mins)</span>
          </label>
          <button type="submit" className="btn btn-primary">Save Drill Record</button>
        </form>
      </Modal>
    </div>
  );
}
