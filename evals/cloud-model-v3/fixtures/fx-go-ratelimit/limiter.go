package ratelimit

import "time"

// Limiter is a sliding-window limiter.
type Limiter struct {
	limit  int
	window time.Duration
	hits   []time.Time
}

// New returns a limiter that allows at most limit requests per window.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window}
}

// Allow records a request at now and reports whether it is within the limit.
func (l *Limiter) Allow(now time.Time) bool {
	cutoff := now.Add(-l.window)
	kept := l.hits[:0]
	for _, h := range l.hits {
		if h.After(cutoff) {
			kept = append(kept, h)
		}
	}
	l.hits = kept
	if len(l.hits) <= l.limit {
		l.hits = append(l.hits, now)
		return true
	}
	return false
}
