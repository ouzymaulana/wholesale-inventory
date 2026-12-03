package platform

import (
	"log/slog"
	"net/http"
	"time"
)

// LogRequests wraps a handler and logs method, path, status and duration
// for every request.
func LogRequests(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"ms", time.Since(start).Milliseconds(),
		)
	})
}

// RequireCSRFHeader rejects state-changing requests that lack the
// X-Requested-With header. Another website can make a visitor's browser send
// a form POST with their cookie (CSRF), but it cannot add a custom header
// without a CORS preflight, and this API never approves one.
func RequireCSRFHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		safe := r.Method == http.MethodGet || r.Method == http.MethodHead
		if !safe && r.Header.Get("X-Requested-With") == "" {
			WriteError(w, http.StatusForbidden, "permintaan ditolak")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// statusRecorder remembers the status code a handler wrote,
// because http.ResponseWriter does not expose it afterwards.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
