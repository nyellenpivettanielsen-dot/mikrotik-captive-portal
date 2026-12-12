package main

import (
	"sync"
	"time"
)

type rateEntry struct { count int; reset time.Time }
type rateLimiter struct {
	mu sync.Mutex
	limit int
	window time.Duration
	entries map[string]rateEntry
}
func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{limit:limit,window:window,entries:map[string]rateEntry{}}
}
func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now:=time.Now()
	e:=l.entries[key]
	if now.After(e.reset) { e=rateEntry{reset:now.Add(l.window)} }
	e.count++
	l.entries[key]=e
	if len(l.entries) > 2048 {
		for k, v := range l.entries { if now.After(v.reset) { delete(l.entries,k) } }
		if len(l.entries) > 4096 { l.entries = map[string]rateEntry{} }
	}
	return e.count<=l.limit
}
