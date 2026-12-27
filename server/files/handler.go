// Package files provides the private /app/uploads document vault (PDF/JPEG/PNG, max 10 MB)
// with magic-byte sniffing and tenant-scoped PostgreSQL RLS metadata (mirrored from kasliwal-poorva).
package files

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/platform"
)

const maxUploadBytes = 10 << 20 // 10 MB

type handler struct{ *platform.App }

// RegisterRoutes mounts tenant-scoped document upload/list/download/delete routes.
func RegisterRoutes(mux *http.ServeMux, app *platform.App) {
	h := &handler{App: app}
	mux.HandleFunc("GET /api/files", h.listFiles)
	mux.HandleFunc("POST /api/files", h.uploadFile)
	mux.HandleFunc("GET /api/files/{id}/download", h.downloadFile)
	mux.HandleFunc("DELETE /api/files/{id}", h.deleteFile)
}

func sniffAllowedType(head []byte) (string, string, bool) {
	ct := http.DetectContentType(head)
	switch {
	case strings.HasPrefix(ct, "application/pdf"):
		return "application/pdf", ".pdf", true
	case strings.HasPrefix(ct, "image/jpeg"):
		return "image/jpeg", ".jpg", true
	case strings.HasPrefix(ct, "image/png"):
		return "image/png", ".png", true
	default:
		return ct, "", false
	}
}

func (h *handler) listFiles(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	items := make([]map[string]any, 0)
	_ = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(r.Context(), `
			SELECT id, filename, content_type, size_bytes, category, uploaded_by, created_at
			FROM uploaded_documents
			WHERE tenant_id = $1::uuid AND ($2 = '' OR category = $2)
			ORDER BY created_at DESC LIMIT 200
		`, id.TenantID, category)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var fid, sz int64
			var fn, ct, cat, ub string
			var ca time.Time
			if rows.Scan(&fid, &fn, &ct, &sz, &cat, &ub, &ca) == nil {
				items = append(items, map[string]any{
					"id": fid, "filename": fn, "content_type": ct, "size_bytes": sz,
					"category": cat, "uploaded_by": ub, "created_at": ca,
					"download_url": "/api/files/" + itoa(fid) + "/download",
				})
			}
		}
		return nil
	})
	platform.WriteJSON(w, http.StatusOK, items)
}

func (h *handler) uploadFile(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+(1<<20))
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		platform.WriteError(w, http.StatusBadRequest, "file too large or invalid multipart form (max 10 MB)")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "missing multipart field 'file'")
		return
	}
	defer file.Close()

	category := strings.TrimSpace(r.FormValue("category"))
	if category == "" {
		category = "clinical"
	}

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		platform.WriteError(w, http.StatusBadRequest, "could not read uploaded file")
		return
	}
	contentType, ext, ok := sniffAllowedType(head[:n])
	if !ok {
		platform.WriteError(w, http.StatusBadRequest, "only PDF, JPEG, and PNG files are allowed")
		return
	}

	randBytes := make([]byte, 16)
	_, _ = rand.Read(randBytes)
	storageKey := hex.EncodeToString(randBytes) + ext
	destDir := h.UploadDir
	if destDir == "" {
		destDir = "/app/uploads"
	}
	if err := os.MkdirAll(destDir, 0o750); err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "upload directory unavailable")
		return
	}
	destPath := filepath.Join(destDir, storageKey)
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		platform.WriteError(w, http.StatusInternalServerError, "could not create upload file")
		return
	}
	written1, err := out.Write(head[:n])
	if err != nil {
		_ = out.Close()
		_ = os.Remove(destPath)
		platform.WriteError(w, http.StatusInternalServerError, "could not write upload file")
		return
	}
	written2, err := io.Copy(out, io.LimitReader(file, maxUploadBytes-int64(written1)+1))
	_ = out.Close()
	total := int64(written1) + written2
	if err != nil || total > maxUploadBytes {
		_ = os.Remove(destPath)
		platform.WriteError(w, http.StatusBadRequest, "upload exceeds 10 MB limit")
		return
	}

	safeName := filepath.Base(header.Filename)
	var fid int64
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO uploaded_documents (tenant_id, filename, content_type, size_bytes, storage_key, category, uploaded_by)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7) RETURNING id
		`, id.TenantID, safeName, contentType, total, storageKey, category, id.Username).Scan(&fid)
	})
	if err != nil {
		_ = os.Remove(destPath)
		platform.DatabaseError(h.Logger, w, "save file metadata", err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, map[string]any{
		"id": fid, "filename": safeName, "content_type": contentType, "size_bytes": total,
		"category": category, "download_url": "/api/files/" + itoa(fid) + "/download",
	})
}

func (h *handler) downloadFile(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid file id")
		return
	}
	var filename, ct, key string
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			SELECT filename, content_type, storage_key FROM uploaded_documents
			WHERE tenant_id = $1::uuid AND id = $2
		`, id.TenantID, fid).Scan(&filename, &ct, &key)
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "file not found")
		return
	}
	fullPath := filepath.Join(h.UploadDir, filepath.Base(key))
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", `inline; filename="`+strings.ReplaceAll(filename, `"`, "")+`"`)
	http.ServeFile(w, r, fullPath)
}

func (h *handler) deleteFile(w http.ResponseWriter, r *http.Request) {
	id := auth.IdentityFromContext(r.Context())
	fid, err := platform.ParseID(r.PathValue("id"))
	if err != nil {
		platform.WriteError(w, http.StatusBadRequest, "invalid file id")
		return
	}
	var key string
	err = platform.WithTenantTx(r.Context(), h.Pool, id.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `
			DELETE FROM uploaded_documents WHERE tenant_id = $1::uuid AND id = $2 RETURNING storage_key
		`, id.TenantID, fid).Scan(&key)
	})
	if err != nil {
		platform.WriteError(w, http.StatusNotFound, "file not found")
		return
	}
	_ = os.Remove(filepath.Join(h.UploadDir, filepath.Base(key)))
	w.WriteHeader(http.StatusNoContent)
}

func itoa(v int64) string {
	b := make([]byte, 0, 20)
	if v == 0 {
		return "0"
	}
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	return string(b)
}
