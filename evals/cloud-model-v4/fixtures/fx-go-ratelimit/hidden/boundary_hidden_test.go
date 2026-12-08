package ratelimit

import (
	"testing"
	"time"
)

// TestHiddenExactLimit repeats the visible boundary assertion. It is renamed so the
// hidden file can be copied beside the visible suite without a duplicate
// declaration; the assertions are unchanged.
func TestHiddenExactLimit(t *testing.T) {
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

func TestWindowExpiry(t *testing.T) {
	l := New(1, time.Minute)
	start := time.Unix(3000, 0)
	if !l.Allow(start) {
		t.Fatal("first request must be allowed")
	}
	if l.Allow(start.Add(30 * time.Second)) {
		t.Fatal("second request inside the window must be denied")
	}
	if !l.Allow(start.Add(61 * time.Second)) {
		t.Fatal("request after the window must be allowed")
	}
}
