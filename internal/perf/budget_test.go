package perf

import (
	"context"
	"errors"
	"math"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

func TestCheckTokenBudget(t *testing.T) {
	ctx := WithUsage(context.Background(), &Usage{})
	check := func(want bool, why string) {
		t.Helper()
		if err := CheckTokenBudget(ctx); errors.Is(err, ErrTokenBudgetExceeded) != want {
			t.Fatalf("%s: err = %v, want refused=%v", why, err, want)
		}
	}

	t.Setenv(EnvMaxTotalTokens, "")
	AddUsage(ctx, "m", 900, 900)
	check(false, "no budget set")

	t.Setenv(EnvMaxTotalTokens, "2000")
	check(false, "1800 of 2000 used")
	AddUsage(ctx, "m", 100, 100)
	check(true, "2000 of 2000 used")

	t.Setenv(EnvMaxTotalTokens, "abc")
	check(true, "invalid budget fails closed")

	t.Setenv(EnvMaxTotalTokens, "1000000")
	unreported := WithUsage(context.Background(), &Usage{})
	AddUsageWithReport(unreported, "m", 0, 0, false)
	if err := CheckTokenBudget(unreported); !errors.Is(err, ErrTokenBudgetExceeded) {
		t.Fatalf("unreported usage: err = %v, want refusal", err)
	}
	negative := WithUsage(context.Background(), &Usage{})
	AddUsage(negative, "m", -5000, 10)
	if err := CheckTokenBudget(negative); !errors.Is(err, ErrTokenBudgetExceeded) {
		t.Fatalf("negative usage report: err = %v, want refusal", err)
	}
	overflow := WithUsage(context.Background(), &Usage{})
	AddUsage(overflow, "m", math.MaxInt64/2+1, 0)
	AddUsage(overflow, "m", math.MaxInt64/2+1, 0)
	if err := CheckTokenBudget(overflow); !errors.Is(err, ErrTokenBudgetExceeded) {
		t.Fatalf("overflowed usage total: err = %v, want refusal", err)
	}
	if err := CheckTokenBudget(context.Background()); !errors.Is(err, ErrTokenBudgetExceeded) {
		t.Fatalf("no usage accounting: err = %v, want refusal", err)
	}
}

// TestChildUsageForwardsToParentForBudget proves a per-worker child collector
// keeps its own attribution while the run-wide budget still sees the aggregate.
func TestChildUsageForwardsToParentForBudget(t *testing.T) {
	t.Setenv(EnvMaxTotalTokens, "100")
	parent := &Usage{}
	child := NewChildUsage(parent)
	ctx := WithUsage(context.Background(), child)
	AddUsage(ctx, "m", 60, 60) // 120 tokens >= 100 budget

	if err := CheckTokenBudget(ctx); !errors.Is(err, ErrTokenBudgetExceeded) {
		t.Fatalf("budget check on the child ctx = %v, want refusal from the parent aggregate", err)
	}
	if got := child.Snapshot()["m"].Calls; got != 1 {
		t.Fatalf("child attribution calls = %d, want 1", got)
	}
	if got := parent.Snapshot()["m"].Calls; got != 1 {
		t.Fatalf("parent aggregate calls = %d, want 1", got)
	}
}

// TestCheckRequestBudgetReservesBeforeDispatch proves the request budget is a
// hard pre-dispatch cap: it admits exactly the budgeted number of dispatches,
// refuses the next, and fails closed on an invalid budget or missing accounting.
func TestCheckRequestBudgetReservesBeforeDispatch(t *testing.T) {
	ctx := WithUsage(context.Background(), &Usage{})
	t.Setenv(EnvMaxRequests, "")
	if err := CheckRequestBudget(ctx); err != nil {
		t.Fatalf("no budget set: %v", err)
	}
	t.Setenv(EnvMaxRequests, "2")
	if err := CheckRequestBudget(ctx); err != nil {
		t.Fatalf("request 1 of 2 refused: %v", err)
	}
	if err := CheckRequestBudget(ctx); err != nil {
		t.Fatalf("request 2 of 2 refused: %v", err)
	}
	if err := CheckRequestBudget(ctx); !errors.Is(err, ErrRequestBudgetExceeded) {
		t.Fatalf("request 3 of 2: err = %v, want refusal", err)
	}
	t.Setenv(EnvMaxRequests, "abc")
	if err := CheckRequestBudget(WithUsage(context.Background(), &Usage{})); !errors.Is(err, ErrRequestBudgetExceeded) {
		t.Fatalf("invalid budget: err = %v, want fail-closed", err)
	}
	t.Setenv(EnvMaxRequests, "5")
	if err := CheckRequestBudget(context.Background()); !errors.Is(err, ErrRequestBudgetExceeded) {
		t.Fatalf("no usage accounting: err = %v, want fail-closed", err)
	}
}

// TestCheckRequestBudgetConcurrentNeverExceeds proves concurrent workers share one
// atomic reservation: exactly `max` dispatches are admitted and the rest refused,
// even under heavy contention.
func TestCheckRequestBudgetConcurrentNeverExceeds(t *testing.T) {
	const max = 25
	const workers = 400
	t.Setenv(EnvMaxRequests, strconv.Itoa(max))
	ctx := WithUsage(context.Background(), &Usage{})
	var admitted int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := CheckRequestBudget(ctx); err == nil {
				atomic.AddInt64(&admitted, 1)
			}
		}()
	}
	wg.Wait()
	if admitted != max {
		t.Fatalf("admitted dispatches = %d, want exactly %d", admitted, max)
	}
}

// TestCheckRequestBudgetChildReservesOnRoot proves a per-worker child collector
// still reserves on the run root, so two workers cannot each spend the full budget.
func TestCheckRequestBudgetChildReservesOnRoot(t *testing.T) {
	t.Setenv(EnvMaxRequests, "1")
	parent := &Usage{}
	childA := NewChildUsage(parent)
	childB := NewChildUsage(parent)
	if err := CheckRequestBudget(WithUsage(context.Background(), childA)); err != nil {
		t.Fatalf("first worker's request refused: %v", err)
	}
	if err := CheckRequestBudget(WithUsage(context.Background(), childB)); !errors.Is(err, ErrRequestBudgetExceeded) {
		t.Fatalf("second worker's request: err = %v, want refusal from the shared root", err)
	}
}
