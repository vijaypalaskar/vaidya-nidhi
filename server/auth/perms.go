package auth

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

type cachedPerm struct {
	perms     map[string]bool
	expiresAt time.Time
}

var (
	permCacheMu sync.RWMutex
	permCache   = make(map[string]cachedPerm)
)

// InvalidateRolePermCache clears the cached permission template for a tenant/role after admin edits.
func InvalidateRolePermCache(tenantID, role string) {
	permCacheMu.Lock()
	delete(permCache, tenantID+"|"+role)
	permCacheMu.Unlock()
}

// permKeyForPath maps API paths to the customizable 30-role permission matrix keys.
func permKeyForPath(path string) string {
	switch {
	case strings.HasSuffix(path, ".csv") || strings.HasSuffix(path, ".xml"):
		return "reports_export"
	case strings.HasPrefix(path, "/api/clinical/patients") || strings.HasPrefix(path, "/api/clinical/opd"):
		return "opd"
	case strings.HasPrefix(path, "/api/clinical/wards") || strings.HasPrefix(path, "/api/clinical/beds") || strings.HasPrefix(path, "/api/clinical/admissions"):
		return "ipd"
	case strings.HasPrefix(path, "/api/clinical/ot") || strings.HasPrefix(path, "/api/clinical/icu") || strings.HasPrefix(path, "/api/clinical/diagnostics") || strings.HasPrefix(path, "/api/clinical/dicom/"):
		return "ot_lis"
	case strings.HasPrefix(path, "/api/pharmacy/"):
		return "pharmacy"
	case strings.HasPrefix(path, "/api/finance/"):
		return "billing"
	case strings.HasPrefix(path, "/api/ops/assets") || strings.HasPrefix(path, "/api/ops/helpdesk") || strings.HasPrefix(path, "/api/ops/vouchers") || strings.HasPrefix(path, "/api/ops/alert-policies"):
		return "hospitalops"
	case strings.HasPrefix(path, "/api/ops/contracts"):
		return "vendors"
	case strings.HasPrefix(path, "/api/ops/compliance"):
		return "compliance"
	case strings.HasPrefix(path, "/api/users"):
		return "users"
	default:
		return ""
	}
}

func (s *Service) canAccessDynamic(ctx context.Context, tenantID, role, method, path string) bool {
	if role == "SuperAdmin" {
		return true
	}
	baseAllowed := CanAccess(role, method, path)
	key := permKeyForPath(path)
	if key == "" || s.pool == nil || role == "HospitalAdmin" || role == "MedicalSuperintendent" {
		return baseAllowed
	}
	cacheKey := tenantID + "|" + role
	now := time.Now()
	permCacheMu.RLock()
	entry, ok := permCache[cacheKey]
	permCacheMu.RUnlock()
	if !ok || now.After(entry.expiresAt) {
		var raw json.RawMessage
		err := s.pool.QueryRow(ctx, `SELECT permissions FROM role_permissions WHERE tenant_id = $1::uuid AND role = $2`, tenantID, role).Scan(&raw)
		perms := map[string]bool{}
		if err == nil && len(raw) > 0 {
			_ = json.Unmarshal(raw, &perms)
		}
		entry = cachedPerm{perms: perms, expiresAt: now.Add(30 * time.Second)}
		permCacheMu.Lock()
		permCache[cacheKey] = entry
		permCacheMu.Unlock()
	}
	if override, hasOverride := entry.perms[key]; hasOverride {
		return override
	}
	return baseAllowed
}

// EffectiveDefaults returns the static baseline allow map for UI checkbox display.
func EffectiveDefaults(role string) map[string]bool {
	return map[string]bool{
		"opd":            CanAccess(role, "GET", "/api/clinical/opd"),
		"ipd":            CanAccess(role, "GET", "/api/clinical/admissions"),
		"ot_lis":         CanAccess(role, "GET", "/api/clinical/diagnostics"),
		"pharmacy":       CanAccess(role, "GET", "/api/pharmacy/batches"),
		"billing":        CanAccess(role, "GET", "/api/finance/invoices"),
		"hospitalops":    CanAccess(role, "GET", "/api/ops/assets"),
		"vendors":        CanAccess(role, "GET", "/api/ops/contracts"),
		"compliance":     CanAccess(role, "GET", "/api/ops/compliance"),
		"users":          CanAccess(role, "GET", "/api/users"),
		"reports_export": CanAccess(role, "GET", "/api/finance/invoices/export.csv"),
	}
}
