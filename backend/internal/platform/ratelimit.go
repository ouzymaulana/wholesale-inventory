package platform

import (
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RateLimiter allows at most Limit hits per key in each Window (a "fixed
// window" counter). Keys are things like "login:email:budi@contoh.com" or
// "login:ip:10.0.0.5".
//
// ponytail: counts live in this process's memory, so they reset on restart and
// are not shared between several API servers. Move them to Redis when the API
// runs on more than one server.
type RateLimiter struct {
	Limit  int
	Window time.Duration

	mu        sync.Mutex // the map is used by many requests at once
	hits      map[string]*window
	lastSweep time.Time
}

type window struct {
	count   int
	resetAt time.Time
}

// NewRateLimiter returns a limiter that allows limit hits per key per window.
func NewRateLimiter(limit int, per time.Duration) *RateLimiter {
	return &RateLimiter{Limit: limit, Window: per, hits: map[string]*window{}}
}

// Allow records one hit for key. It returns true when the hit is within the
// limit, or false plus how long until the key may try again.
// A nil limiter allows everything, which keeps tests that do not set one simple.
func (l *RateLimiter) Allow(key string) (ok bool, retryAfter time.Duration) {
	if l == nil {
		return true, 0
	}
	now := time.Now()

	l.mu.Lock()
	defer l.mu.Unlock()

	// Forget finished windows now and then, so the map does not grow forever.
	if now.Sub(l.lastSweep) > l.Window {
		for k, w := range l.hits {
			if now.After(w.resetAt) {
				delete(l.hits, k)
			}
		}
		l.lastSweep = now
	}

	w := l.hits[key]
	if w == nil || now.After(w.resetAt) {
		w = &window{resetAt: now.Add(l.Window)}
		l.hits[key] = w
	}
	w.count++
	if w.count > l.Limit {
		return false, w.resetAt.Sub(now)
	}
	return true, 0
}

// TooManyRequests answers 429 with a Retry-After header in whole seconds.
func TooManyRequests(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := int(retryAfter.Seconds()) + 1 // round up so clients never retry a moment too early
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	WriteError(w, http.StatusTooManyRequests, "terlalu banyak percobaan, coba lagi beberapa saat lagi")
}

// ClientIP returns the address of the browser that made the request.
//
// Behind a proxy (our Next.js server forwarding /api/*), RemoteAddr is the
// proxy, not the browser. The proxy then puts the browser's address at the
// end of the X-Forwarded-For header. That header is trusted only when the
// request really comes from one of trustedProxies; anyone else could write
// whatever they like into it.
func ClientIP(r *http.Request, trustedProxies []string) string {
	remote, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remote = r.RemoteAddr
	}
	if !slices.Contains(trustedProxies, remote) {
		return remote
	}
	xff := r.Header.Get("X-Forwarded-For")
	if xff == "" {
		return remote
	}
	// The right-most entry is the one our proxy added; entries to its left
	// came from the client and may be forged.
	parts := strings.Split(xff, ",")
	return strings.TrimSpace(parts[len(parts)-1])
}
