// Package docs serves the embedded OpenAPI 3.0 specification and offline explorer.
package docs

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.yaml
var openapiYAML []byte

// RegisterRoutes mounts /api/openapi.yaml and /api/docs.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(openapiYAML)
	})
	mux.HandleFunc("GET /api/docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(docsHTML))
	})
}

const docsHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width,initial-scale=1" />
  <title>Vaidya Nidhi API Docs (OpenAPI 3.0)</title>
  <style>
    body{font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;margin:0;background:#0f172a;color:#e2e8f0}
    header{padding:20px 24px;border-bottom:1px solid #334155;display:flex;justify-content:space-between;align-items:center}
    main{max-width:960px;margin:0 auto;padding:20px 24px}
    pre{background:#020617;padding:16px;border-radius:10px;overflow:auto;font-size:12px;line-height:1.5}
    a.btn{padding:8px 12px;background:#0f766e;color:#fff;border-radius:8px;text-decoration:none;font-weight:600}
  </style>
</head>
<body>
  <header>
    <div><h1 style="margin:0;font-size:20px">Vaidya Nidhi Multi-Tenant Hospital API</h1><div style="font-size:12px;color:#94a3b8">OpenAPI 3.0.3 · PostgreSQL RLS · Redis · Orthanc DICOM · Razorpay Route</div></div>
    <a class="btn" href="/api/openapi.yaml" target="_blank">Download YAML</a>
  </header>
  <main><pre id="spec">Loading...</pre></main>
  <script>fetch('/api/openapi.yaml').then(r=>r.text()).then(t=>{document.getElementById('spec').textContent=t});</script>
</body>
</html>`
