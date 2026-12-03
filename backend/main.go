// Command stokgrosir runs the HTTP API for the wholesale grocery stock app.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ouzymaulana/wholesale-inventory/backend/internal/auth"
	"github.com/ouzymaulana/wholesale-inventory/backend/internal/platform"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log) // so slog.Error(...) in any package uses this JSON logger
	if err := run(log); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

// run wires everything together and blocks until the server stops.
func run(log *slog.Logger) error {
	// ctx is cancelled when you press Ctrl+C (SIGINT) or the OS asks the program to stop (SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}

	db, err := platform.OpenDB(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", healthHandler(db))

	authHandler := &auth.Handler{
		Repo:         &auth.Repository{DB: db},
		Mailer:       platform.Mailer{Addr: os.Getenv("MAIL_ADDR"), From: os.Getenv("MAIL_FROM")},
		AppURL:       os.Getenv("APP_URL"),
		SecureCookie: os.Getenv("COOKIE_SECURE") == "true",
		// 10 login attempts per 15 minutes, and 5 emails per hour, per IP and per email address.
		LoginLimiter:   platform.NewRateLimiter(10, 15*time.Minute),
		EmailLimiter:   platform.NewRateLimiter(5, time.Hour),
		TrustedProxies: strings.Split(os.Getenv("TRUSTED_PROXIES"), ","),
	}
	authHandler.Routes(mux)

	srv := &http.Server{
		Addr: addr,
		// Every request passes through: log → CSRF check → the matching route.
		Handler:           platform.LogRequests(log, platform.RequireCSRFHeader(mux)),
		ReadHeaderTimeout: 5 * time.Second,   // drop clients that send headers too slowly
		ReadTimeout:       15 * time.Second,  // whole request (headers + body); stops slow-body attacks
		WriteTimeout:      30 * time.Second,  // time to write the response; keeps a stuck handler from holding the connection forever
		IdleTimeout:       120 * time.Second, // close keep-alive connections that sit unused
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return err // the server could not start, e.g. the port is taken
	case <-ctx.Done():
	}

	// Graceful shutdown: stop accepting new requests and let running ones finish.
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// healthHandler reports whether the API can reach the database.
func healthHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			platform.WriteError(w, http.StatusServiceUnavailable, "database tidak dapat dihubungi")
			return
		}
		platform.WriteJSON(w, http.StatusOK, map[string]string{"db": "ok"})
	}
}
