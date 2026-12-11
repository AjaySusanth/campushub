package security

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestIPRateLimiter_SlidingWindowAndSweep(t *testing.T) {
	current := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	limiter := NewIPRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return current }
	limiter.lastSweep = current

	if !limiter.Allow("192.0.2.1") || !limiter.Allow("192.0.2.2") {
		t.Fatal("expected initial requests for separate IPs to be allowed")
	}

	current = current.Add(40 * time.Second) // 12:00:40
	if !limiter.Allow("192.0.2.1") {
		t.Fatal("expected second request within window to be allowed")
	}

	current = current.Add(10 * time.Second) // 12:00:50
	if limiter.Allow("192.0.2.1") {
		t.Fatal("expected third request within window to be rejected")
	}

	// 12:01:01 -> 12:00:00 expired, but 12:00:40 is still active (only 1 slot opens).
	current = current.Add(11 * time.Second)
	if !limiter.Allow("192.0.2.1") {
		t.Fatal("expected one slot to open after oldest request slid out of window")
	}
	if limiter.Allow("192.0.2.1") {
		t.Fatal("expected second request at 12:01:01 to be rejected while 12:00:40 is still active")
	}

	// 12:02:02 -> sweep triggers and removes inactive 192.0.2.2.
	current = current.Add(61 * time.Second)
	if !limiter.Allow("192.0.2.1") {
		t.Fatal("expected request after full window to be allowed")
	}
	if _, exists := limiter.entries["192.0.2.2"]; exists {
		t.Fatal("expected expired IP entry 192.0.2.2 to be swept from map")
	}
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "203.0.113.10:54321"
	req.Header.Set("X-Forwarded-For", "198.51.100.1")

	if got := ClientIP(req); got != "203.0.113.10" {
		t.Fatalf("expected RemoteAddr host 203.0.113.10, got %q", got)
	}
}