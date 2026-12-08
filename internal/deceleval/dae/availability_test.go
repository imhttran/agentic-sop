package dae

import (
	"context"
	"testing"
)

func TestCheckAvailability(t *testing.T) {
	ctx := context.Background()
	avail := &fakeProvider{available: true}
	unavail := &fakeProvider{available: false}

	if CheckAvailability(ctx, nil, false) {
		t.Fatal("nil provider must be unavailable")
	}
	if CheckAvailability(ctx, nil, true) {
		t.Fatal("nil provider must stay unavailable even with assume-available")
	}
	if !CheckAvailability(ctx, avail, false) {
		t.Fatal("an available provider must pass")
	}
	if CheckAvailability(ctx, unavail, false) {
		t.Fatal("an unavailable provider must fail")
	}
	if !CheckAvailability(ctx, unavail, true) {
		t.Fatal("assume-available must bypass the /api/tags listing")
	}
}
