package cloudeval

import (
	"errors"
	"testing"
	"time"
)

func TestStageBudgets(t *testing.T) {
	cases := []struct {
		stage Stage
		want  Budget
	}{
		{StageSmoke, Budget{
			Executions: 21, Requests: 150, Tokens: 2_400_000,
			InputTokens: 1_540_000, OutputTokens: 329_000, CostUSD: 1.20, WallClock: 6 * time.Hour,
		}},
		{StageScreening, Budget{
			Executions: 98, Requests: 510, Tokens: 9_700_000,
			InputTokens: 6_580_000, OutputTokens: 1_162_000, CostUSD: 4.50, WallClock: 22 * time.Hour,
		}},
		{StageHeldout, Budget{
			Executions: 108, Requests: 675, Tokens: 12_300_000,
			InputTokens: 8_190_000, OutputTokens: 1_584_000, CostUSD: 21.40, WallClock: 26 * time.Hour,
		}},
	}
	for _, tc := range cases {
		got, err := StageBudget(tc.stage)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("%s budget = %+v, want %+v", tc.stage, got, tc.want)
		}
	}
}

func TestReserveIsPreDispatchAndCumulative(t *testing.T) {
	e := NewEnforcer(Budget{Executions: 2, Requests: 4, Tokens: 100, CostUSD: 1, WallClock: time.Hour}, nil)
	first, err := e.Reserve(Budget{Executions: 1, Requests: 2, Tokens: 50, CostUSD: 0.4, WallClock: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	first.Settle(Budget{Executions: 1, Requests: 1, Tokens: 40, CostUSD: 0.3, WallClock: time.Second})
	second, err := e.Reserve(Budget{Executions: 1, Requests: 2, Tokens: 50, CostUSD: 0.4, WallClock: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	second.Settle(Budget{Executions: 1, Requests: 2, Tokens: 40, CostUSD: 0.2, WallClock: time.Second})
	if _, err := e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 1, CostUSD: 0.1, WallClock: time.Second}); err == nil {
		t.Fatal("third execution must exceed the two-execution stage budget")
	} else {
		var budgetErr *ErrorBudget
		if !errors.As(err, &budgetErr) || budgetErr.Field != "executions" {
			t.Fatalf("error = %v, want executions budget error", err)
		}
	}
}

func TestRetriesAndToolCallsCountAgainstRequests(t *testing.T) {
	e := NewEnforcer(Budget{Executions: 2, Requests: 5, Tokens: 1000, CostUSD: 10, WallClock: time.Hour}, nil)
	r, err := e.Reserve(Budget{Executions: 1, Requests: 3, Tokens: 100, CostUSD: 1, WallClock: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	// Three provider requests: one first attempt plus two tool/retry calls.
	r.Settle(Budget{Executions: 1, Requests: 3, Tokens: 90, CostUSD: 0.5, WallClock: time.Second})
	if _, err := e.Reserve(Budget{Executions: 1, Requests: 3, Tokens: 100, CostUSD: 1, WallClock: time.Minute}); err == nil {
		t.Fatal("cumulative requests 3+3 must exceed the five-request stage budget")
	}
	_, committed, _ := e.Snapshot()
	if committed.Requests != 3 {
		t.Fatalf("committed requests = %d, want 3", committed.Requests)
	}
}

func TestCostIsEstimatedPreDispatch(t *testing.T) {
	e := NewEnforcer(Budget{Executions: 2, Requests: 10, Tokens: 1000, CostUSD: 1, WallClock: time.Hour}, nil)
	r, err := e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 100, CostUSD: 0.6, WallClock: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	r.Settle(Budget{Executions: 1, Requests: 1, Tokens: 100, CostUSD: 0.5, WallClock: time.Second})
	if _, err := e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 100, CostUSD: 0.6, WallClock: time.Minute}); err == nil {
		t.Fatal("estimated cost 0.5+0.6 must exceed the one-dollar stage budget")
	} else {
		var budgetErr *ErrorBudget
		if !errors.As(err, &budgetErr) || budgetErr.Field != "cost" {
			t.Fatalf("error = %v, want cost budget error", err)
		}
	}
}

func TestReleaseDoesNotCommit(t *testing.T) {
	e := NewEnforcer(Budget{Executions: 1, Requests: 1, Tokens: 10, CostUSD: 1, WallClock: time.Hour}, nil)
	r, err := e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 10, CostUSD: 0.2, WallClock: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	r.Release()
	_, committed, reserved := e.Snapshot()
	if committed != (Budget{}) || reserved != (Budget{}) {
		t.Fatalf("released reservation leaked: committed=%+v reserved=%+v", committed, reserved)
	}
}

func TestPerfEnv(t *testing.T) {
	b := Budget{Requests: 150, Tokens: 2_400_000}
	env := b.PerfEnv()
	if env["SOP_AGENT_MAX_REQUESTS"] != "150" || env["SOP_AGENT_MAX_TOTAL_TOKENS"] != "2400000" {
		t.Fatalf("unexpected perf env: %v", env)
	}
}

func TestEnforcementClass(t *testing.T) {
	if Enforcement("requests") != EnforceablePreDispatch {
		t.Fatal("requests must be pre-dispatch")
	}
	if Enforcement("cost") != EstimatedPreDispatch {
		t.Fatal("cost must be an estimate")
	}
	if Enforcement("wall_clock") != Retrospective {
		t.Fatal("wall clock must be retrospective")
	}
}

func TestHistoricalSeedConsumesSlot(t *testing.T) {
	e := NewEnforcer(Budget{Executions: 2, Requests: 10, Tokens: 1000, CostUSD: 10, WallClock: time.Hour}, nil)
	e.Seed(Budget{Executions: 1, Requests: 3, Tokens: 100, CostUSD: 0.1, WallClock: time.Second})
	first, err := e.Reserve(Budget{Executions: 1, Requests: 3, Tokens: 100, CostUSD: 0.1, WallClock: time.Minute})
	if err != nil {
		t.Fatalf("second execution with one historical attempt: %v", err)
	}
	first.Settle(Budget{Executions: 1, Requests: 3, Tokens: 100, CostUSD: 0.1, WallClock: time.Second})
	if _, err := e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 1, CostUSD: 0.1, WallClock: time.Second}); err == nil {
		t.Fatal("third execution must exceed the two-attempt ceiling")
	}
}

// TestSeparateTokenCeilings proves input and output tokens are enforced as their
// own pre-dispatch ceilings, not only as a combined total.
func TestSeparateTokenCeilings(t *testing.T) {
	limit := Budget{Executions: 2, Requests: 10, Tokens: 1_000_000, InputTokens: 600, OutputTokens: 400, CostUSD: 10, WallClock: time.Hour}
	e := NewEnforcer(limit, nil)
	_, err := e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 700, InputTokens: 650, OutputTokens: 50, CostUSD: 0.1, WallClock: time.Minute})
	var budgetErr *ErrorBudget
	if !errors.As(err, &budgetErr) || budgetErr.Field != "input_tokens" {
		t.Fatalf("error = %v, want an input_tokens budget error", err)
	}

	e = NewEnforcer(limit, nil)
	_, err = e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 700, InputTokens: 300, OutputTokens: 450, CostUSD: 0.1, WallClock: time.Minute})
	if !errors.As(err, &budgetErr) || budgetErr.Field != "output_tokens" {
		t.Fatalf("error = %v, want an output_tokens budget error", err)
	}

	// Within both separate ceilings, the reservation is accepted.
	e = NewEnforcer(limit, nil)
	if _, err := e.Reserve(Budget{Executions: 1, Requests: 1, Tokens: 700, InputTokens: 500, OutputTokens: 200, CostUSD: 0.1, WallClock: time.Minute}); err != nil {
		t.Fatalf("reservation within the separate ceilings: %v", err)
	}
}
