import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { downloadFile } from "../../lib/download.js";
import { StatusBadge } from "../../components/ui.jsx";

export function Patient360Drawer({ patient, onClose }) {
  const [timeline, setTimeline] = useState({ opd: [], ipd: [], diagnostics: [] });

  useEffect(() => {
    if (!patient?.id) return;
    request(`/api/clinical/patients/${patient.id}/timeline`)
      .then((d) => setTimeline({ opd: d?.opd || [], ipd: d?.ipd || [], diagnostics: d?.diagnostics || [] }))
      .catch(() => {});
  }, [patient?.id]);

  if (!patient) return null;

  return (
    <div className="drawer-backdrop" onClick={onClose}>
      <div className="drawer-panel" onClick={(e) => e.stopPropagation()}>
        <div className="between">
          <div>
            <div className="muted" style={{ fontSize: 11, fontWeight: 700, textTransform: "uppercase" }}>Patient 360° Profile</div>
            <h3 style={{ fontSize: 20, marginTop: 2 }}>{patient.full_name}</h3>
            <div className="muted">{patient.uhid} · {patient.gender} · {patient.age_years}y · {patient.blood_group || "—"}</div>
          </div>
          <button type="button" className="btn" onClick={onClose}>✕</button>
        </div>

        <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
          <span className="badge badge-brand">Phone: {patient.phone || "—"}</span>
          {patient.abha_number && <span className="badge badge-ok">ABHA: {patient.abha_number}</span>}
          {patient.allergies && patient.allergies !== "None" && <span className="badge badge-danger">Allergy: {patient.allergies}</span>}
        </div>

        <div className="row" style={{ gap: 8 }}>
          <button type="button" className="btn btn-primary" onClick={() => downloadFile(`/api/clinical/patients/${patient.id}/fhir-bundle`, `fhir-${patient.uhid}.json`)}>
            Export FHIR R4 JSON
          </button>
          <a className="btn" href="/api/pdf/sample/health-locker" target="_blank" rel="noreferrer">Summary PDF</a>
        </div>

        <div style={{ borderTop: "1px solid var(--border)", paddingTop: 12 }}>
          <h4>OPD Visits ({timeline.opd.length})</h4>
          <div className="grid mt-1" style={{ gap: 8 }}>
            {timeline.opd.map((v, i) => (
              <div key={i} className="card" style={{ padding: 10, background: "var(--surface-subtle)" }}>
                <div className="between"><strong>{v.visit_date || "Visit"}</strong><StatusBadge status={v.status || "Completed"} /></div>
                <div className="muted" style={{ fontSize: 12 }}>{v.chief_complaint || "—"} · {v.doctor_username || ""}</div>
              </div>
            ))}
            {timeline.opd.length === 0 && <div className="muted">No OPD visits recorded yet.</div>}
          </div>
        </div>

        <div style={{ borderTop: "1px solid var(--border)", paddingTop: 12 }}>
          <h4>IPD Admissions ({timeline.ipd.length})</h4>
          <div className="grid mt-1" style={{ gap: 8 }}>
            {timeline.ipd.map((a, i) => (
              <div key={i} className="card" style={{ padding: 10, background: "var(--surface-subtle)" }}>
                <div className="between"><strong>{a.ipd_number || "IPD"}</strong><StatusBadge status={a.status || "Admitted"} /></div>
                <div className="muted" style={{ fontSize: 12 }}>{a.diagnosis || "—"}</div>
              </div>
            ))}
            {timeline.ipd.length === 0 && <div className="muted">No IPD admissions yet.</div>}
          </div>
        </div>

        <div style={{ borderTop: "1px solid var(--border)", paddingTop: 12 }}>
          <h4>Lab & Scan Orders ({timeline.diagnostics.length})</h4>
          <div className="grid mt-1" style={{ gap: 8 }}>
            {timeline.diagnostics.map((d, i) => (
              <div key={i} className="card" style={{ padding: 10, background: "var(--surface-subtle)" }}>
                <div className="between"><strong>{d.test_name || "Test"}</strong><StatusBadge status={d.status || "Ordered"} /></div>
                <div className="muted" style={{ fontSize: 12 }}>{d.order_kind || "LIS"}</div>
              </div>
            ))}
            {timeline.diagnostics.length === 0 && <div className="muted">No diagnostics yet.</div>}
          </div>
        </div>
      </div>
    </div>
  );
}
