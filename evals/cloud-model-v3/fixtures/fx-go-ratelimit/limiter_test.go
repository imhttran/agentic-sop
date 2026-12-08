package ratelimit

import (
	"testing"
	"time"
)

func TestAllowsUpToLimit(t *testing.T) {
	l := New(2, time.Minute)
	now := time.Unix(1000, 0)
	if !l.Allow(now) || !l.Allow(now) {
		t.Fatal("first two requests must be allowed")
	}
}
