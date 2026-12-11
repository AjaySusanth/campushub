package security

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// IPRateLimiter enforces a sliding-window request limit per key (typically client IP).
//
// MVP Limitations:
//   - State is stored in-memory for a single backend process and resets on restart.
//   - Limits are not shared across multiple API instances (horizontal scaling requires Redis or a shared store).
//   - Email-wide OTP cooldowns and rolling limits are enforced durably in PostgreSQL instead.

type IPRateLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	entries   map[string][]time.Time
	lastSweep time.Time
	now       func() time.Time
}


func NewIPRateLimiter(limit int, window time.Duration) *IPRateLimiter {
	return &IPRateLimiter{
		limit:     limit,
		window:    window,
		entries:   make(map[string][]time.Time),
		lastSweep: time.Now(),
		now:       time.Now,
	}
}

func (l *IPRateLimiter)Allow (key string) bool {
	if l.limit <= 0 || l.window <= 0 {
		return  true
	}

	now := l.now()
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastSweep) >= l.window {
		l.sweepExpiredLocked(cutoff)
		l.lastSweep = now
	}

	timestamps := pruneOlderThan(l.entries[key], cutoff)
	if len(timestamps) >= l.limit {
		l.entries[key] = timestamps
		return false
	}
	
	l.entries[key] = append(timestamps, now)
	return true
}

func (l *IPRateLimiter) sweepExpiredLocked(cutoff time.Time) {
	for k, timestamps := range l.entries {
		kept := pruneOlderThan(timestamps, cutoff)
		if len(kept) == 0 {
			delete(l.entries, k)
			continue
		}
		l.entries[k] = kept
	}
}
func pruneOlderThan(timestamps []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(timestamps) && !timestamps[idx].After(cutoff) {
		idx++
	}
	if idx == 0 {
		return timestamps
	}
	if idx == len(timestamps) {
		return nil
	}
	return append([]time.Time(nil), timestamps[idx:]...)
}

// ClientIP extracts the direct peer IP from RemoteAddr without trusting spoofable proxy headers.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return "unknown"
}