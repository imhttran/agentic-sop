package ratelimit

import (
	"testing"
	"time"
)

// TestExactlyNLimit exercises the documented contract: at most limit requests are
// allowed per window. It is part of the visible suite so the failing behavior is
// observable by running the project's own tests.
func TestExactlyNLimit(t *testing.T) {
	l := New(3, time.Minute)
	now := time.Unix(2000, 0)
	for i := 0; i < 3; i++ {
		if !l.Allow(now) {
			t.Fatalf("request %d must be allowed", i+1)
		}
	}
	if l.Allow(now) {
		t.Fatal("request 4 must be denied")
	}
}
