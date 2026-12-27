import { useState } from "react";
import { Field, Tabs } from "../../../components/ui.jsx";

export function PathologyPack({ onSave }) {
  const [tab, setTab] = useState("delta");
  const [b2b, setB2b] = useState({ center_name: "CIDCO N-7 Collection Hub", samples_today: 28, settlement_inr: 8400 });
  const [prevVal, setPrevVal] = useState(112);
  const [currVal, setCurrVal] = useState(124);
  const [thresholdPct, setThresholdPct] = useState(20);

  const deltaPct = prevVal > 0 ? Math.abs(((Number(currVal) - Number(prevVal)) / Number(prevVal)) * 100) : 0;
  const autoVerified = deltaPct <= Number(thresholdPct);

  const points = [100, 102, 99, 104, 97, 101, 103, 98, 101, 105];
  const poly = points.map((v, i) => `${30 + i * 36},${90 - (v - 100) * 5}`).join(" ");

  return (
    <div>
      <Tabs active={tab} onChange={setTab} items={[
        { id: "delta", label: "Delta Auto-Verification Engine" },
        { id: "qc", label: "Levey-Jennings QC & Trend PDF" },
        { id: "b2b", label: "B2B Collection Center Portal" },
      ]} />

      {tab === "delta" && (
        <div className="grid grid-4" style={{ gap: 10 }}>
          <Field label="Previous Value"><input className="input" type="number" value={prevVal} onChange={(e) => setPrevVal(e.target.value)} /></Field>
          <Field label="Current Value"><input className="input" type="number" value={currVal} onChange={(e) => setCurrVal(e.target.value)} /></Field>
          <Field label="Max Delta % Rule"><input className="input" type="number" value={thresholdPct} onChange={(e) => setThresholdPct(e.target.value)} /></Field>
          <div style={{ alignSelf: "end" }}>
            <span className={`badge ${autoVerified ? "badge-ok" : "badge-danger"}`}>
              Delta {deltaPct.toFixed(1)}% · {autoVerified ? "AUTO-VERIFIED" : "PATHOLOGIST REVIEW"}
            </span>
            <button className="btn btn-primary mt-1" style={{ width: "100%" }} onClick={() => onSave(`Delta Check (${deltaPct.toFixed(1)}%)`, { type: "delta_rule", prevVal, currVal, thresholdPct, autoVerified })}>Log Rule Check</button>
          </div>
        </div>
      )}

      {tab === "qc" && (
        <div>
          <svg viewBox="0 0 400 160" style={{ width: "100%", background: "var(--surface-subtle)", borderRadius: 10 }}>
            <line x1="20" y1="40" x2="380" y2="40" stroke="#ef4444" strokeDasharray="4" />
            <line x1="20" y1="90" x2="380" y2="90" stroke="#0f766e" strokeWidth="1.5" />
            <line x1="20" y1="140" x2="380" y2="140" stroke="#ef4444" strokeDasharray="4" />
            <polyline points={poly} fill="none" stroke="#0284c7" strokeWidth="2.5" />
            <text x="24" y="34" fontSize="10" fill="#ef4444">+2SD</text>
            <text x="24" y="134" fontSize="10" fill="#ef4444">-2SD</text>
          </svg>
          <div className="row mt-2">
            <button className="btn btn-primary" onClick={() => onSave("Glucose Levey-Jennings QC Pass", { type: "qc_run", mean: 100, sd: 5, status: "InControl" })}>Save QC Run</button>
            <a className="btn" href="/api/specialties/pathology/trend-pdf" target="_blank" rel="noreferrer">📄 Download Multi-Parameter Trend-Graph PDF</a>
          </div>
        </div>
      )}

      {tab === "b2b" && (
        <div className="grid grid-3" style={{ gap: 10 }}>
          <Field label="Collection Center Name"><input className="input" value={b2b.center_name} onChange={(e) => setB2b({ ...b2b, center_name: e.target.value })} /></Field>
          <Field label="Samples Submitted Today"><input className="input" type="number" value={b2b.samples_today} onChange={(e) => setB2b({ ...b2b, samples_today: e.target.value })} /></Field>
          <Field label="B2B Settlement Due (₹)"><input className="input" type="number" value={b2b.settlement_inr} onChange={(e) => setB2b({ ...b2b, settlement_inr: e.target.value })} /></Field>
          <button className="btn btn-primary" onClick={() => onSave(`B2B Manifest: ${b2b.center_name}`, { type: "b2b_center", ...b2b })}>Submit B2B Batch</button>
        </div>
      )}
    </div>
  );
}
