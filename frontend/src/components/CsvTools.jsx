import { useState } from "react";
import { request } from "../lib/api.js";
import { Modal } from "./ui.jsx";

export function CsvExportButton({ href, label = "Export CSV" }) {
  return (
    <a className="btn" href={href} download>
      ⬇ {label}
    </a>
  );
}

export function CsvImportButton({
  title,
  endpoint,
  templateHeaders,
  sampleRow,
  templateFilename = "template.csv",
  onDone,
  notify,
  label = "Import CSV",
}) {
  const [open, setOpen] = useState(false);
  const [file, setFile] = useState(null);
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState(null);

  function downloadTemplate() {
    const csv = `${templateHeaders}\n${sampleRow}\n`;
    const blob = new Blob([csv], { type: "text/csv;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = templateFilename;
    a.click();
    URL.revokeObjectURL(url);
  }

  async function handleSubmit(e) {
    e.preventDefault();
    if (!file) {
      notify("Select a CSV file first");
      return;
    }
    setBusy(true);
    setResult(null);
    try {
      const fd = new FormData();
      fd.append("file", file);
      const res = await request(endpoint, { method: "POST", body: fd });
      setResult(res);
      notify(`Imported ${res.imported} row(s), skipped ${res.skipped}`);
      if (onDone) onDone();
    } catch (err) {
      notify(err.message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <button className="btn" type="button" onClick={() => { setOpen(true); setResult(null); }}>
        ⬆ {label}
      </button>
      <Modal open={open} title={title} onClose={() => setOpen(false)}>
        <form onSubmit={handleSubmit} className="grid" style={{ gap: 12 }}>
          <div className="muted" style={{ fontSize: 12.5 }}>
            Required columns: <code>{templateHeaders}</code>
          </div>
          <button className="btn" type="button" style={{ justifySelf: "start" }} onClick={downloadTemplate}>
            ⬇ Download Sample Template CSV
          </button>
          <input className="input" type="file" accept=".csv,text/csv" onChange={(e) => setFile(e.target.files?.[0] || null)} />
          {result && (
            <div className="card" style={{ background: "var(--brand-soft)", padding: 10 }}>
              <strong>Imported:</strong> {result.imported} · <strong>Skipped:</strong> {result.skipped}
            </div>
          )}
          <button className="btn btn-primary" type="submit" disabled={busy}>
            {busy ? "Importing..." : "Upload & Import CSV"}
          </button>
        </form>
      </Modal>
    </>
  );
}
