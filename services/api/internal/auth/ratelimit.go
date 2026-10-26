package auth

import (
	"sync"
	"time"
)

// RateLimiter is a fixed-window counter per key. It is per process: with
// several API instances, move it to Postgres or Redis.
type RateLimiter struct {
	mu      sync.Mutex
	windows map[string]*window
	sweep   time.Time
}

type window struct {
	start time.Time
	count int
	span  time.Duration
}

func NewRateLimiter() *RateLimiter { return &RateLimiter{windows: map[string]*window{}} }

// Allow records one attempt for key and reports whether it is within limit
// attempts per span.
func (r *RateLimiter) Allow(key string, limit int, span time.Duration) bool {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	if now.Sub(r.sweep) > time.Minute {
		for k, w := range r.windows {
			if now.Sub(w.start) > w.span {
				delete(r.windows, k)
			}
		}
		r.sweep = now
	}
	w, ok := r.windows[key]
	if !ok || now.Sub(w.start) > span {
		r.windows[key] = &window{start: now, count: 1, span: span}
		return true
	}
	w.count++
	return w.count <= limit
}
