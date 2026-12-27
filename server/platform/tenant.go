package platform

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type tenantCtxKey struct{}

// WithTenantID attaches the resolved tenant UUID to the request context.
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantCtxKey{}, tenantID)
}

// TenantIDFromContext returns the active tenant UUID (empty if unset).
func TenantIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(tenantCtxKey{}).(string); ok {
		return v
	}
	return ""
}

// WithTenantTx runs fn inside a PostgreSQL transaction scoped by app.tenant_id for Row-Level Security (RLS).
func WithTenantTx(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(tx pgx.Tx) error) error {
	if tenantID == "" {
		return fmt.Errorf("missing tenant_id for RLS transaction")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		return fmt.Errorf("set RLS tenant context: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// TenantIDFromRequest resolves tenant_id from authenticated context, X-Tenant-ID header, or query param.
func TenantIDFromRequest(r *http.Request) string {
	if id := TenantIDFromContext(r.Context()); id != "" {
		return id
	}
	if id := r.Header.Get("X-Tenant-ID"); id != "" {
		return id
	}
	return r.URL.Query().Get("tenant_id")
}
