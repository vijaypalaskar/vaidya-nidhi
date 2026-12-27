// Package admin configures and runs the Vaidya Nidhi multi-tenant modular monolith API.
package admin

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stratedge/vaidya-nidhi-server/ai"
	"github.com/stratedge/vaidya-nidhi-server/auth"
	"github.com/stratedge/vaidya-nidhi-server/clinical"
	"github.com/stratedge/vaidya-nidhi-server/docs"
	"github.com/stratedge/vaidya-nidhi-server/files"
	"github.com/stratedge/vaidya-nidhi-server/finance"
	"github.com/stratedge/vaidya-nidhi-server/hospitalops"
	"github.com/stratedge/vaidya-nidhi-server/mobile"
	"github.com/stratedge/vaidya-nidhi-server/notifications"
	"github.com/stratedge/vaidya-nidhi-server/operations"
	"github.com/stratedge/vaidya-nidhi-server/pdf"
	"github.com/stratedge/vaidya-nidhi-server/pharmacy"
	"github.com/stratedge/vaidya-nidhi-server/platform"
	"github.com/stratedge/vaidya-nidhi-server/settings"
	"github.com/stratedge/vaidya-nidhi-server/specialties"
	"github.com/stratedge/vaidya-nidhi-server/tenants"
)

func connectDatabase(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 15
	var pool *pgxpool.Pool
	for i := 0; i < 15; i++ {
		pool, err = pgxpool.NewWithConfig(ctx, cfg)
		if err == nil && pool.Ping(ctx) == nil {
			return pool, nil
		}
		time.Sleep(1 * time.Second)
	}
	return nil, err
}

// Run starts the HTTP API server.
func Run() {
	logger := log.New(os.Stdout, "vaidya: ", log.LstdFlags|log.LUTC)
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		logger.Fatal("DATABASE_URL is required")
	}
	cookieSecure := false
	if v := os.Getenv("SESSION_COOKIE_SECURE"); v != "" {
		cookieSecure, _ = strconv.ParseBool(v)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	pool, err := connectDatabase(ctx, databaseURL)
	if err != nil {
		logger.Fatalf("connect database: %v", err)
	}
	defer pool.Close()
	if err := initializeDatabase(ctx, pool); err != nil {
		logger.Fatalf("initialize database: %v", err)
	}
	runtimePool := pool
	if appDBURL := os.Getenv("APP_DATABASE_URL"); appDBURL != "" {
		if rp, err := connectDatabase(ctx, appDBURL); err == nil {
			runtimePool = rp
			defer runtimePool.Close()
			logger.Printf("runtime DB pool connected using non-superuser APP_DATABASE_URL (strict RLS enforced)")
		}
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	_ = os.MkdirAll(uploadDir, 0o750)

	redisClient := platform.NewRedisClient(os.Getenv("REDIS_URL"))
	notifSvc := notifications.NewService(runtimePool, logger)
	shared := &platform.App{
		Pool:          runtimePool,
		Redis:         redisClient,
		Logger:        logger,
		UploadDir:     uploadDir,
		OrthancURL:    os.Getenv("ORTHANC_URL"),
		OrthancUser:   os.Getenv("ORTHANC_USERNAME"),
		OrthancPass:   os.Getenv("ORTHANC_PASSWORD"),
		Notifications: notifSvc,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		dbErr := pool.Ping(r.Context())
		if r.URL.Query().Get("details") == "1" {
			redisOK := redisClient != nil && redisClient.Ping(r.Context()) == nil
			platform.WriteJSON(w, http.StatusOK, map[string]any{
				"status":     map[bool]string{true: "ok", false: "degraded"}[dbErr == nil],
				"database":   map[bool]string{true: "ok", false: "error"}[dbErr == nil],
				"strict_rls": os.Getenv("APP_DATABASE_URL") != "",
				"redis":      map[bool]string{true: "ok", false: "unavailable"}[redisOK],
				"orthanc":    shared.OrthancURL != "",
				"fcm":        notifSvc.Configured(),
				"workers":    shared.Heartbeats(),
				"service":    "vaidya-nidhi-api",
			})
			return
		}
		if dbErr != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	docs.RegisterRoutes(mux)
	authSvc := auth.NewService(cookieSecure, logger, runtimePool)
	authSvc.RegisterRoutes(mux)
	tenants.RegisterRoutes(mux, shared)
	clinical.RegisterRoutes(mux, shared)
	clinical.RegisterPhase2Routes(mux, shared)
	clinical.RegisterWave1Routes(mux, shared)
	pharmacy.RegisterRoutes(mux, shared)
	finance.RegisterRoutes(mux, shared)
	operations.RegisterRoutes(mux, shared)
	hospitalops.RegisterRoutes(mux, shared)
	specialties.RegisterRoutes(mux, shared)
	notifSvc.RegisterRoutes(mux)
	ai.RegisterRoutes(mux, shared)
	mobile.RegisterRoutes(mux, shared)
	pdf.RegisterRoutes(mux, shared)
	files.RegisterRoutes(mux, shared)
	settings.RegisterRoutes(mux, shared)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	slogger := newJSONLogger()
	limiter := newRateLimiter(120)
	srv := &http.Server{
		Addr:              addr,
		Handler:           requestIDAndLogging(slogger, securityHeaders(corsMiddleware(limiter.middleware(authSvc.Middleware(mux))))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	notifSvc.StartReminderWorker(stopCtx, shared)
	go func() {
		logger.Printf("Vaidya Nidhi API listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("server error: %v", err)
		}
	}()
	<-stopCtx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}
