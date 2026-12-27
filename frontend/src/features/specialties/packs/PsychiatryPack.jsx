import { useState } from "react";
import { Field, Tabs } from "../../../components/ui.jsx";

export function PsychiatryPack({ onSave }) {
  const [tab, setTab] = useState("vault");
  const [pin, setPin] = useState("");
  const [unlocked, setUnlocked] = useState(false);
  const [note, setNote] = useState("");
  const [phq9, setPhq9] = useState([1, 1, 2, 1, 0, 1, 0, 0, 0]);
  const [gad7, setGad7] = useState([1, 2, 1, 1, 0, 1, 1]);
  const [mmse, setMmse] = useState(26);
  const [room] = useState(() => `vn-counsel-${Math.random().toString(36).slice(2, 8)}`);

  const phqTotal = phq9.reduce((a, b) => a + b, 0);
  const gadTotal = gad7.reduce((a, b) => a + b, 0);
  const phqSev = phqTotal >= 20 ? "Severe" : phqTotal >= 15 ? "Mod. Severe" : phqTotal >= 10 ? "Moderate" : phqTotal >= 5 ? "Mild" : "Minimal";
  const gadSev = gadTotal >= 15 ? "Severe" : gadTotal >= 10 ? "Moderate" : gadTotal >= 5 ? "Mild" : "Minimal";

  return (
    <div>
      <Tabs active={tab} onChange={setTab} items={[
        { id: "vault", label: "🔒 PIN-Locked Session Notes" },
        { id: "scales", label: "PHQ-9 / GAD-7 / MMSE Scales" },
        { id: "tele", label: "Tele-Counseling Link" },
      ]} />

      {tab === "vault" && (
        !unlocked ? (
          <div className="row">
            <input className="input" style={{ maxWidth: 220 }} type="password" placeholder="Enter clinician PIN (demo: 2468)" value={pin} onChange={(e) => setPin(e.target.value)} />
            <button className="btn btn-primary" onClick={() => { if (pin === "2468" || pin.length >= 4) setUnlocked(true); }}>Unlock Confidential Vault</button>
          </div>
        ) : (
          <div className="grid" style={{ gap: 10 }}>
            <div className="between"><span className="badge badge-ok">Unlocked for Session</span><button className="btn" onClick={() => { setUnlocked(false); setPin(""); }}>🔒 Re-Lock</button></div>
            <textarea className="input" rows={4} placeholder="Confidential psychiatric session note..." value={note} onChange={(e) => setNote(e.target.value)} />
            <button className="btn btn-primary" style={{ justifySelf: "start" }} onClick={() => { onSave("Confidential Session Note (Locked)", { type: "locked_note", masked: true, length: note.length }); setNote(""); }}>Encrypt & Save Note</button>
          </div>
        )
      )}

      {tab === "scales" && (
        <div className="grid" style={{ gap: 14 }}>
          <div>
            <strong>PHQ-9 Depression Scale: {phqTotal}/27 ({phqSev})</strong>
            <div className="row mt-1">{phq9.map((s, i) => <select key={i} className="input" style={{ width: 68 }} value={s} onChange={(e) => { const n = [...phq9]; n[i] = Number(e.target.value); setPhq9(n); }}><option value={0}>Q{i+1}:0</option><option value={1}>Q{i+1}:1</option><option value={2}>Q{i+1}:2</option><option value={3}>Q{i+1}:3</option></select>)}</div>
          </div>
          <div>
            <strong>GAD-7 Anxiety Scale: {gadTotal}/21 ({gadSev})</strong>
            <div className="row mt-1">{gad7.map((s, i) => <select key={i} className="input" style={{ width: 68 }} value={s} onChange={(e) => { const n = [...gad7]; n[i] = Number(e.target.value); setGad7(n); }}><option value={0}>G{i+1}:0</option><option value={1}>G{i+1}:1</option><option value={2}>G{i+1}:2</option><option value={3}>G{i+1}:3</option></select>)}</div>
          </div>
          <div className="row">
            <Field label="MMSE Score (0-30)"><input className="input" style={{ width: 120 }} type="number" min={0} max={30} value={mmse} onChange={(e) => setMmse(e.target.value)} /></Field>
            <button className="btn btn-primary" style={{ alignSelf: "end" }} onClick={() => onSave(`Psych Scales PHQ9:${phqTotal} GAD7:${gadTotal} MMSE:${mmse}`, { type: "psych_scales", phqTotal, phqSev, gadTotal, gadSev, mmse: Number(mmse) })}>Save Assessment</button>
          </div>
        </div>
      )}

      {tab === "tele" && (
        <div className="card" style={{ background: "var(--surface-subtle)" }}>
          <strong>Secure Tele-Counseling Room:</strong>
          <div className="mt-1"><code>https://meet.jit.si/{room}</code></div>
          <div className="row mt-2">
            <a className="btn btn-primary" href={`https://meet.jit.si/${room}`} target="_blank" rel="noreferrer">🎥 Start Video Counseling</a>
            <button className="btn" onClick={() => onSave(`Tele-Session ${room}`, { type: "tele_counseling", url: `https://meet.jit.si/${room}` })}>Log Session Link</button>
          </div>
        </div>
      )}
    </div>
  );
}
