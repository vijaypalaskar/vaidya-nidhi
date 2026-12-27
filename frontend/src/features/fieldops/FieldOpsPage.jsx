import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, KPI, Modal, StatusBadge } from "../../components/ui.jsx";

const ROLE_ACTIONS = {
  Security: [
    { category: "VisitorPass", label: "Issue Visitor / Attendant Pass", location: "Main Gate", notes: "Visitor pass checked & issued" },
    { category: "GatePassScan", label: "Check Discharge Gate-Pass", location: "Exit Gate", notes: "Patient discharge clearance verified" },
    { category: "NICUMatch", label: "Infant & Mother Barcode Check", location: "NICU Wing", notes: "Mother-baby band matched" },
    { category: "PatrolCheckpoint", label: "Night Patrol Checkpoint", location: "Floor 2", notes: "Patrol round completed" },
    { category: "AmbulanceLog", label: "Ambulance Entry / Exit", location: "Emergency Bay", notes: "Ambulance logged at gate" },
  ],
  Housekeeping: [
    { category: "BedCleaned", label: "Mark Bed Cleaned & Ready", location: "Ward A", notes: "Room sanitized & ready for next patient" },
    { category: "HygieneQR", label: "ICU / Washroom Hygiene Check", location: "ICU-1", notes: "Cleaning checklist completed" },
    { category: "WastePickup", label: "Bio-Medical Waste Pickup", location: "Utility Room", notes: "Color-coded bins collected" },
  ],
  Phlebotomist: [
    { category: "HomeSampleScan", label: "Home Sample Collected", location: "Home Visit", notes: "Barcode tube collected & chilled" },
    { category: "LabDropoff", label: "Drop Samples at Lab", location: "Pathology Desk", notes: "Samples handed over to lab" },
  ],
  AmbulanceDriver: [
    { category: "AmbulanceDispatch", label: "Start Ambulance Trip", location: "Emergency Bay", notes: "Dispatched for patient pickup" },
    { category: "AmbulanceReturn", label: "Complete Trip & Fuel Check", location: "Hospital Gate", notes: "Patient dropped safely" },
  ],
};

export function FieldOpsPage({ session, notify, focusCategory = "", pageTitle = "" }) {
  const [events, setEvents] = useState([]);
  const [customOpen, setCustomOpen] = useState(null);
  const [location, setLocation] = useState("");
  const [notes, setNotes] = useState("");

  const role = session.role;
  const allActions = ROLE_ACTIONS[role] || ROLE_ACTIONS.Security;
  const actions = focusCategory ? allActions.filter((a) => a.category === focusCategory) : allActions;
  const displayActions = actions.length > 0 ? actions : allActions;

  async function load() {
    try {
      const data = await request("/api/mobile/field/tasks");
      setEvents(data.events || []);
    } catch {
      setEvents([]);
    }
  }

  useEffect(() => { load(); }, []);

  async function logEntry(e) {
    e.preventDefault();
    if (!customOpen) return;
    try {
      await request("/api/mobile/field/events", {
        method: "POST",
        body: JSON.stringify({
          category: customOpen.category,
          location: location || customOpen.location,
          notes: notes || customOpen.notes,
        }),
      });
      notify(`${customOpen.label} saved`);
      setCustomOpen(null);
      setLocation("");
      setNotes("");
      load();
    } catch (err) {
      notify(err.message);
    }
  }

  async function triggerSOS() {
    try {
      await request("/api/mobile/field/sos", {
        method: "POST",
        body: JSON.stringify({ location: "Main Gate / Casualty", notes: "Emergency alert raised from duty desk" }),
      });
      notify("Emergency Alert (Code Violet) sent to Security & Hospital Admin!");
      load();
    } catch (err) {
      notify(err.message);
    }
  }

  const activeAlerts = events.filter((e) => e.category === "CodeVioletSOS" && e.status === "Active").length;
  const visibleEvents = focusCategory ? events.filter((e) => e.category === focusCategory) : events;

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-3">
        <KPI label="My Role" value={role === "AmbulanceDriver" ? "Ambulance" : role} sub={session.full_name} />
        <KPI label="Today's Activity Log" value={events.length} sub="Recorded checkpoints & tasks" />
        <KPI label="Active Alerts" value={activeAlerts} sub="Emergency responses open" />
      </div>

      <div className="card">
        <div className="between">
          <div>
            <h3>{pageTitle || (role === "Security" ? "Gate & Security Duty Desk" : role === "Housekeeping" ? "Cleaning & Bed Turnaround Desk" : role === "Phlebotomist" ? "Home Sample Pickup Desk" : "Ambulance Duty Desk")}</h3>
            <div className="muted" style={{ fontSize: 12 }}>Tap any quick action below to record a duty entry.</div>
          </div>
          {role === "Security" && (
            <button className="btn btn-danger" onClick={triggerSOS}>🚨 Emergency Alert</button>
          )}
        </div>

        <div className="grid grid-3 mt-2" style={{ gap: 10 }}>
          {displayActions.map((a) => (
            <button
              key={a.category}
              type="button"
              className="card"
              style={{ textAlign: "left", cursor: "pointer", padding: 14, background: "var(--surface-subtle)" }}
              onClick={() => { setCustomOpen(a); setLocation(a.location); setNotes(a.notes); }}
            >
              <strong style={{ fontSize: 14 }}>{a.label}</strong>
              <div className="muted mt-1" style={{ fontSize: 12 }}>Default: {a.location}</div>
            </button>
          ))}
        </div>
      </div>

      <div className="card">
        <h3>Recent Duty Log</h3>
        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>Activity</th><th>Staff</th><th>Location</th><th>Details</th><th>Status</th><th>Time</th></tr></thead>
            <tbody>
              {visibleEvents.map((ev) => (
                <tr key={ev.id}>
                  <td><strong>{ev.category}</strong></td>
                  <td>{ev.actor}</td>
                  <td>{ev.location}</td>
                  <td>{ev.notes}</td>
                  <td><StatusBadge status={ev.status} /></td>
                  <td style={{ fontSize: 12 }}>{String(ev.created_at).slice(0, 16).replace("T", " ")}</td>
                </tr>
              ))}
              {visibleEvents.length === 0 && (
                <tr><td colSpan={6} className="muted">No duty entries logged yet. Tap a quick action above to record one.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </div>

      <Modal open={Boolean(customOpen)} title={customOpen?.label || "Log Entry"} onClose={() => setCustomOpen(null)}>
        <form onSubmit={logEntry} className="grid" style={{ gap: 10 }}>
          <Field label="Location / Gate / Room"><input className="input" required value={location} onChange={(e) => setLocation(e.target.value)} /></Field>
          <Field label="Notes"><textarea className="input" rows={3} value={notes} onChange={(e) => setNotes(e.target.value)} /></Field>
          <button className="btn btn-primary" type="submit">Save Entry</button>
        </form>
      </Modal>
    </div>
  );
}
