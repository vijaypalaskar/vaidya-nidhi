// Package platform contains shared application dependencies, tenant context, Redis client, and HTTP helpers.
package platform

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// App contains shared runtime dependencies for domain handlers.
type App struct {
	Pool          *pgxpool.Pool
	Redis         *RedisClient
	Logger        *log.Logger
	UploadDir     string
	OrthancURL    string
	OrthancUser   string
	OrthancPass   string
	Notifications Notifier
	heartbeatMu   sync.RWMutex
	heartbeats    map[string]time.Time
}

// RecordHeartbeat updates the last-run UTC timestamp for a named background worker.
func (a *App) RecordHeartbeat(name string) {
	if a == nil || name == "" {
		return
	}
	a.heartbeatMu.Lock()
	if a.heartbeats == nil {
		a.heartbeats = make(map[string]time.Time)
	}
	a.heartbeats[name] = time.Now().UTC()
	a.heartbeatMu.Unlock()
}

// Heartbeats returns a snapshot of worker heartbeat timestamps formatted as RFC3339 UTC strings.
func (a *App) Heartbeats() map[string]string {
	out := make(map[string]string)
	if a == nil {
		return out
	}
	a.heartbeatMu.RLock()
	for k, v := range a.heartbeats {
		out[k] = v.Format(time.RFC3339)
	}
	a.heartbeatMu.RUnlock()
	return out
}

// Notifier abstracts FCM push delivery across domain packages.
type Notifier interface {
	Configured() bool
	SendToUser(ctx context.Context, tenantID, username, title, body string) error
	SendToRole(ctx context.Context, tenantID, role, title, body string) error
}
