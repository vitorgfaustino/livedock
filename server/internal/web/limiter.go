package web

import (
	"sync"
	"time"
)

type rateEntry struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	entries map[string]*rateEntry
	max     int
	window  time.Duration
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{entries: make(map[string]*rateEntry), max: max, window: window}
}

func (l *rateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.cleanup(now)
	entry := l.entries[key]
	if entry == nil || now.After(entry.reset) {
		return true
	}
	return entry.count < l.max
}

func (l *rateLimiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	entry := l.entries[key]
	if entry == nil || now.After(entry.reset) {
		l.entries[key] = &rateEntry{count: 1, reset: now.Add(l.window)}
		return
	}
	entry.count++
}

func (l *rateLimiter) Success(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func (l *rateLimiter) cleanup(now time.Time) {
	if len(l.entries) < 256 {
		return
	}
	for key, entry := range l.entries {
		if now.After(entry.reset) {
			delete(l.entries, key)
		}
	}
}
