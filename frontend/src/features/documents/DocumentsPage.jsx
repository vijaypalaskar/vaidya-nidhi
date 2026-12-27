import { useState } from "react";
import { request } from "../../lib/api.js";
import { Field } from "../../components/ui.jsx";

const CATEGORIES = ["clinical", "lab", "discharge", "vendor_pf_esic", "police_verification", "compliance", "billing", "general"];

function formatSize(bytes) {
  const n = Number(bytes || 0);
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / (1024 * 1024)).toFixed(2)} MB`;
}

export function DocumentsPage({ files, onRefresh, notify }) {
  const [category, setCategory] = useState("clinical");
  const [filterCat, setFilterCat] = useState("");
  const [selectedFile, setSelectedFile] = useState(null);
  const [uploading, setUploading] = useState(false);

  async function handleUpload(e) {
    e.preventDefault();
    if (!selectedFile) {
      notify("Select a PDF, JPEG, or PNG file first");
      return;
    }
    setUploading(true);
    try {
      const fd = new FormData();
      fd.append("category", category);
      fd.append("file", selectedFile);
      await request("/api/files", { method: "POST", body: fd });
      notify(`Uploaded ${selectedFile.name} to /app/uploads`);
      setSelectedFile(null);
      e.target.reset();
      onRefresh();
    } catch (err) {
      notify(err.message);
    } finally {
      setUploading(false);
    }
  }

  async function handleDelete(file) {
    try {
      await request(`/api/files/${file.id}`, { method: "DELETE" });
      notify(`Deleted ${file.filename}`);
      onRefresh();
    } catch (err) {
      notify(err.message);
    }
  }

  const shown = filterCat ? files.filter((f) => f.category === filterCat) : files;

  return (
    <div className="grid" style={{ gap: 16 }}>
      <div className="card">
        <h3>Upload Document to Vault (<code>/app/uploads</code>)</h3>
        <div className="muted mt-1" style={{ fontSize: 12 }}>
          Private tenant-isolated storage · Max 10 MB · Magic-byte verified PDF, JPEG, and PNG only.
        </div>
        <form onSubmit={handleUpload} className="grid grid-3 mt-2" style={{ gap: 10, alignItems: "end" }}>
          <Field label="Category">
            <select className="input" value={category} onChange={(e) => setCategory(e.target.value)}>
              {CATEGORIES.map((c) => <option key={c} value={c}>{c}</option>)}
            </select>
          </Field>
          <Field label="File (PDF / JPG / PNG)">
            <input className="input" type="file" accept=".pdf,.jpg,.jpeg,.png" onChange={(e) => setSelectedFile(e.target.files?.[0] || null)} />
          </Field>
          <button className="btn btn-primary" type="submit" disabled={uploading}>
            {uploading ? "Uploading..." : "⬆ Upload to Vault"}
          </button>
        </form>
      </div>

      <div className="card">
        <div className="between">
          <h3>Stored Documents ({shown.length})</h3>
          <select className="input" style={{ width: 200 }} value={filterCat} onChange={(e) => setFilterCat(e.target.value)}>
            <option value="">All Categories</option>
            {CATEGORIES.map((c) => <option key={c} value={c}>{c}</option>)}
          </select>
        </div>
        <div className="table-wrap mt-2">
          <table>
            <thead><tr><th>Filename</th><th>Category</th><th>Type</th><th>Size</th><th>Uploaded By</th><th>Actions</th></tr></thead>
            <tbody>
              {shown.length === 0 && (
                <tr><td colSpan={6} className="muted">No documents uploaded yet. Upload a lab report, discharge PDF, or vendor PF/ESIC certificate above.</td></tr>
              )}
              {shown.map((f) => (
                <tr key={f.id}>
                  <td><strong>{f.filename}</strong></td>
                  <td><span className="badge badge-brand">{f.category}</span></td>
                  <td>{f.content_type}</td>
                  <td>{formatSize(f.size_bytes)}</td>
                  <td>{f.uploaded_by}</td>
                  <td>
                    <div className="row">
                      <a className="btn" href={f.download_url} target="_blank" rel="noreferrer">Open</a>
                      <button className="btn btn-danger" onClick={() => handleDelete(f)}>Delete</button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
