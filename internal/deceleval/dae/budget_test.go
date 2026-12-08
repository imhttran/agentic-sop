package dae

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/perf"
)

func newTestBudget(t *testing.T) *Budget {
	t.Helper()
	t.Setenv(perf.EnvMaxRequests, "")
	t.Setenv(perf.EnvMaxTotalTokens, "")
	a := testAuth()
	b, err := NewBudget(&a)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

func TestBudgetCumulativeRequestEnforcement(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
	for i := 0; i < 5; i++ {
		res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
		if res.ErrorCategory != "" {
			t.Fatalf("probe %d failed: %s: %s", i+1, res.ErrorCategory, res.ErrorDetail)
		}
	}
	sixth := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if sixth.ErrorCategory != "budget" {
		t.Fatalf("sixth probe category = %q, want budget", sixth.ErrorCategory)
	}
	if fake.calls != 5 {
		t.Fatalf("provider calls = %d, want 5", fake.calls)
	}
	sum := b.Summary()
	if sum.Current.Requests != 5 || sum.Combined.Requests != 7 || sum.RemainingRequests != 0 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
	if !sum.WithinLimits {
		t.Fatalf("summary outside limits: %+v", sum)
	}
}

func TestBudgetTokenFailClosedOnExhaustion(t *testing.T) {
	t.Setenv(perf.EnvMaxRequests, "")
	t.Setenv(perf.EnvMaxTotalTokens, "")
	a := testAuth()
	a.Limits.TotalTokens = 316 // historical 306 + 10
	b, err := NewBudget(&a)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
	first := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if first.ErrorCategory != "" || !first.UsageReported {
		t.Fatalf("first probe: %+v", first)
	}
	second := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if second.ErrorCategory != "budget" {
		t.Fatalf("second probe category = %q, want budget", second.ErrorCategory)
	}
	if fake.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", fake.calls)
	}
}

func TestBudgetFailsClosedOnUnreportedUsage(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{result: testResult("AUTO_FIX", 0, 0)}
	first := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if first.ErrorCategory != "" {
		t.Fatalf("first probe failed: %s", first.ErrorDetail)
	}
	if first.UsageReported {
		t.Fatal("zero usage should be recorded as unreported")
	}
	second := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if second.ErrorCategory != "budget" {
		t.Fatalf("second probe category = %q, want budget fail-closed", second.ErrorCategory)
	}
	if fake.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", fake.calls)
	}
}

func TestBudgetRestoresEnvironment(t *testing.T) {
	t.Setenv(perf.EnvMaxRequests, "99")
	t.Setenv(perf.EnvMaxTotalTokens, "999")
	a := testAuth()
	b, err := NewBudget(&a)
	if err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv(perf.EnvMaxRequests); got != "5" {
		t.Fatalf("effective request cap = %q, want 5", got)
	}
	if got := os.Getenv(perf.EnvMaxTotalTokens); got != "999" {
		t.Fatalf("effective token cap = %q, want 999", got)
	}
	b.Close()
	if got := os.Getenv(perf.EnvMaxRequests); got != "99" {
		t.Fatalf("request cap not restored: %q", got)
	}
	if got := os.Getenv(perf.EnvMaxTotalTokens); got != "999" {
		t.Fatalf("token cap not restored: %q", got)
	}
	b.Close() // idempotent
}

func TestBudgetInvalidExistingCapFailsClosed(t *testing.T) {
	t.Setenv(perf.EnvMaxRequests, "abc")
	t.Setenv(perf.EnvMaxTotalTokens, "")
	a := testAuth()
	if _, err := NewBudget(&a); err == nil {
		t.Fatal("invalid existing request cap accepted")
	}
}

func TestBudgetSummaryIncludesHistoricalConsumption(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
	res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "" {
		t.Fatal(res.ErrorDetail)
	}
	sum := b.Summary()
	if sum.Historical.Requests != 2 || sum.Current.Requests != 1 || sum.Combined.Requests != 3 {
		t.Fatalf("unexpected request accounting: %+v", sum)
	}
	if sum.Combined.InputTokens != 316 || sum.RemainingTokens != 14020 {
		t.Fatalf("unexpected token accounting: %+v", sum)
	}
	if !sum.WithinLimits {
		t.Fatalf("summary outside limits: %+v", sum)
	}
}

func TestBudgetMachineTimeFailsClosed(t *testing.T) {
	t.Setenv(perf.EnvMaxRequests, "")
	t.Setenv(perf.EnvMaxTotalTokens, "")
	a := testAuth()
	a.Limits.MachineMinutes = 0.00001 // 0.6 ms
	a.Consumed.MachineSeconds = 0
	b, err := NewBudget(&a)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	time.Sleep(2 * time.Millisecond)
	if err := b.CheckRequest(b.Context(context.Background())); !errors.Is(err, ErrMachineBudgetExceeded) {
		t.Fatalf("machine check = %v, want ErrMachineBudgetExceeded", err)
	}
}
