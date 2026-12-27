import { useEffect, useState } from "react";
import { request } from "../../lib/api.js";
import { Field, Modal, StatusBadge, Tabs } from "../../components/ui.jsx";

const GROUPS = ["A+", "A-", "B+", "B-", "O+", "O-", "AB+", "AB-"];

export function BloodBankPage({ notify }) {
  const [tab, setTab] = useState("stock");
  const [bags, setBags] = useState([]);
  const [donors, setDonors] = useState([]);
  const [issues, setIssues] = useState([]);
  const [bagOpen, setBagOpen] = useState(false);
  const [donorOpen, setDonorOpen] = useState(false);
  const [issueTarget, setIssueTarget] = useState(null);
  const [issuePatient, setIssuePatient] = useState("");
  const [bagForm, setBagForm] = useState({ bag_code: "", blood_group: "O+", component: "PRBC", units: 1, expiry_date: "2027-02-15", screened_safe: true });
  const [donorForm, setDonorForm] = useState({ donor_name: "", phone: "", blood_group: "O+", age: 28, screening_status: "Cleared" });

  async function load() {
    const safe = (u) => request(u).catch(() => []);
    const [b, d, i] = await Promise.all([safe("/api/clinical/blood/inventory"), safe("/api/clinical/blood/donors"), safe("/api/clinical/blood/issues")]);
    setBags(b); setDonors(d); setIssues(i);
  }

  useEffect(() => { load(); }, []);

  async function addBag(e) {
    e.preventDefault();
    try {
      await request("/api/clinical/blood/inventory", { method: "POST", body: JSON.stringify({ ...bagForm, units: Number(bagForm.units) }) });
      notify("Blood bag added to inventory");
      setBagOpen(false);
      load();
    } catch (err) { notify(err.message); }
  }

  async function addDonor(e) {
    e.preventDefault();
    try {
      await request("/api/clinical/blood/donors", { method: "POST", body: JSON.stringify({ ...donorForm, age: Number(donorForm.age) }) });
      notify("Donor registered");
      setDonorOpen(false);
      load();
    } catch (err) { notify(err.message); }
  }

  async function confirmIssue(e) {
    e.preventDefault();
    if (!issueTarget) return;
    try {
      await request("/api/clinical/blood/issue", { method: "POST", body: JSON.stringify({ bag_id: issueTarget.id, patient_name: issuePatient, cross_match_status: "Compatible" }) });
      notify(`Issued ${issueTarget.bag_code} (${issueTarget.blood_group}) to ${issuePatient}`);
      setIssueTarget(null); setIssuePatient("");
      load();
    } catch (err) { notify(err.message); }
  }

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="grid grid-4" style={{ gap: 10 }}>
        {GROUPS.map((g) => {
          const count = bags.filter((b) => b.blood_group === g && b.status === "Available").reduce((s, b) => s + Number(b.units || 0), 0);
          return (
            <div key={g} className="card" style={{ padding: 12, textAlign: "center" }}>
              <div style={{ fontSize: 18, fontWeight: 700, color: count === 0 ? "#B91C1C" : "var(--brand)" }}>{g}</div>
              <div className="muted" style={{ fontSize: 12 }}>{count} unit(s) ready</div>
            </div>
          );
        })}
      </div>

      <div className="card">
        <div className="between">
          <Tabs active={tab} onChange={setTab} items={[
            { id: "stock", label: `Blood Bags (${bags.length})` },
            { id: "donors", label: `Donors (${donors.length})` },
            { id: "issues", label: `Issued Log (${issues.length})` },
          ]} />
          <div className="row">
            {tab === "stock" && <button className="btn btn-primary" onClick={() => setBagOpen(true)}>+ Add Blood Bag</button>}
            {tab === "donors" && <button className="btn btn-primary" onClick={() => setDonorOpen(true)}>+ Register Donor</button>}
          </div>
        </div>

        {tab === "stock" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Bag Code</th><th>Group</th><th>Component</th><th>Units</th><th>Expiry</th><th>Screened</th><th>Status</th><th>Action</th></tr></thead>
              <tbody>
                {bags.map((b) => (
                  <tr key={b.id}>
                    <td><strong>{b.bag_code}</strong></td><td><strong>{b.blood_group}</strong></td><td>{b.component}</td><td>{b.units}</td><td>{b.expiry_date}</td>
                    <td>{b.screened_safe ? "✓ Safe" : "Pending"}</td><td><StatusBadge status={b.status} /></td>
                    <td>{b.status === "Available" && <button className="btn btn-primary" onClick={() => setIssueTarget(b)}>Cross-Match & Issue</button>}</td>
                  </tr>
                ))}
                {bags.length === 0 && <tr><td colSpan={8} className="muted">No blood bags in stock yet.</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "donors" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Donor Name</th><th>Group</th><th>Age</th><th>Phone</th><th>Screening</th></tr></thead>
              <tbody>
                {donors.map((d) => <tr key={d.id}><td><strong>{d.donor_name}</strong></td><td>{d.blood_group}</td><td>{d.age}</td><td>{d.phone}</td><td><StatusBadge status={d.screening_status} /></td></tr>)}
                {donors.length === 0 && <tr><td colSpan={5} className="muted">No donors registered yet.</td></tr>}
              </tbody>
            </table>
          </div>
        )}

        {tab === "issues" && (
          <div className="table-wrap mt-2">
            <table>
              <thead><tr><th>Bag</th><th>Group</th><th>Patient</th><th>Cross-Match</th><th>Issued By</th></tr></thead>
              <tbody>
                {issues.map((i) => <tr key={i.id}><td>{i.bag_code}</td><td>{i.blood_group}</td><td><strong>{i.patient_name}</strong></td><td>{i.cross_match_status}</td><td>{i.issued_by}</td></tr>)}
                {issues.length === 0 && <tr><td colSpan={5} className="muted">No blood issues recorded yet.</td></tr>}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <Modal open={bagOpen} title="Add Blood Bag" onClose={() => setBagOpen(false)}>
        <form onSubmit={addBag} className="grid" style={{ gap: 10 }}>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Blood Group"><select className="input" value={bagForm.blood_group} onChange={(e) => setBagForm({ ...bagForm, blood_group: e.target.value })}>{GROUPS.map((g) => <option key={g}>{g}</option>)}</select></Field>
            <Field label="Component"><select className="input" value={bagForm.component} onChange={(e) => setBagForm({ ...bagForm, component: e.target.value })}><option>PRBC</option><option>WholeBlood</option><option>FFP</option><option>Platelets</option><option>Cryo</option></select></Field>
          </div>
          <div className="grid grid-2" style={{ gap: 8 }}>
            <Field label="Bag Code (optional)"><input className="input" value={bagForm.bag_code} onChange={(e) => setBagForm({ ...bagForm, bag_code: e.target.value })} /></Field>
            <Field label="Expiry Date"><input className="input" type="date" required value={bagForm.expiry_date} onChange={(e) => setBagForm({ ...bagForm, expiry_date: e.target.value })} /></Field>
          </div>
          <label className="row"><input type="checkbox" checked={bagForm.screened_safe} onChange={(e) => setBagForm({ ...bagForm, screened_safe: e.target.checked })} /> HIV / HBsAg / HCV / VDRL screening cleared</label>
          <button className="btn btn-primary" type="submit">Add to Blood Bank</button>
        </form>
      </Modal>

      <Modal open={donorOpen} title="Register Blood Donor" onClose={() => setDonorOpen(false)}>
        <form onSubmit={addDonor} className="grid" style={{ gap: 10 }}>
          <Field label="Donor Name"><input className="input" required value={donorForm.donor_name} onChange={(e) => setDonorForm({ ...donorForm, donor_name: e.target.value })} /></Field>
          <div className="grid grid-3" style={{ gap: 8 }}>
            <Field label="Blood Group"><select className="input" value={donorForm.blood_group} onChange={(e) => setDonorForm({ ...donorForm, blood_group: e.target.value })}>{GROUPS.map((g) => <option key={g}>{g}</option>)}</select></Field>
            <Field label="Age"><input className="input" type="number" value={donorForm.age} onChange={(e) => setDonorForm({ ...donorForm, age: e.target.value })} /></Field>
            <Field label="Phone"><input className="input" value={donorForm.phone} onChange={(e) => setDonorForm({ ...donorForm, phone: e.target.value })} /></Field>
          </div>
          <button className="btn btn-primary" type="submit">Save Donor</button>
        </form>
      </Modal>

      <Modal open={Boolean(issueTarget)} title={`Issue Blood Bag ${issueTarget?.bag_code || ""}`} onClose={() => setIssueTarget(null)}>
        <form onSubmit={confirmIssue} className="grid" style={{ gap: 10 }}>
          <Field label="Patient Name"><input className="input" required value={issuePatient} onChange={(e) => setIssuePatient(e.target.value)} /></Field>
          <button className="btn btn-primary" type="submit">Confirm Compatible & Issue</button>
        </form>
      </Modal>
    </div>
  );
}
