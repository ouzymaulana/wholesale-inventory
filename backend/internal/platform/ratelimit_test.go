package platform

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	l := NewRateLimiter(3, 50*time.Millisecond)

	for i := 1; i <= 3; i++ {
		if ok, _ := l.Allow("budi"); !ok {
			t.Fatalf("hit %d refused, limit is 3", i)
		}
	}
	ok, retryAfter := l.Allow("budi")
	if ok || retryAfter <= 0 {
		t.Fatalf("4th hit: ok = %v, retryAfter = %v; want refused with a wait", ok, retryAfter)
	}
	if ok, _ := l.Allow("sari"); !ok {
		t.Fatal("another key must have its own count")
	}

	time.Sleep(60 * time.Millisecond) // the window ends
	if ok, _ := l.Allow("budi"); !ok {
		t.Fatal("a new window must allow again")
	}

	var none *RateLimiter
	if ok, _ := none.Allow("x"); !ok {
		t.Fatal("a nil limiter must allow everything")
	}
}

func TestClientIP(t *testing.T) {
	trusted := []string{"127.0.0.1"}
	cases := []struct {
		name, remote, xff, want string
	}{
		{"direct client", "203.0.113.9:5000", "", "203.0.113.9"},
		{"untrusted sender cannot fake its address", "203.0.113.9:5000", "1.2.3.4", "203.0.113.9"},
		{"trusted proxy passes the browser address", "127.0.0.1:5000", "198.51.100.7", "198.51.100.7"},
		{"forged entries left of the proxy's are ignored", "127.0.0.1:5000", "1.2.3.4, 198.51.100.7", "198.51.100.7"},
		{"trusted proxy without header", "127.0.0.1:5000", "", "127.0.0.1"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := ClientIP(r, trusted); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}
