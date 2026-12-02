package httpapi

import (
	"sync"
	"time"
)

// rateLimiter is a fixed one-minute window per client key, kept in memory. Every chat
// message costs money at the provider, so this caps abuse from a single client.
type rateLimiter struct {
	limit   int
	now     func() time.Time
	mu      sync.Mutex
	window  time.Time
	counter map[string]int
}

func newRateLimiter(limit int, now func() time.Time) *rateLimiter {
	return &rateLimiter{limit: limit, now: now, counter: map[string]int{}}
}

func (l *rateLimiter) allow(key string) bool {
	if l.limit <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	window := l.now().Truncate(time.Minute)
	if !window.Equal(l.window) {
		l.window = window
		clear(l.counter)
	}
	l.counter[key]++
	return l.counter[key] <= l.limit
}
