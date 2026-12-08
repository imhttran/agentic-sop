package dae

import (
	"context"
	"testing"

	"github.com/imhttran/agentic-sop/decision"
)

func TestRunProbeSuccess(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
	res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "" {
		t.Fatalf("probe failed: %s: %s", res.ErrorCategory, res.ErrorDetail)
	}
	if !res.SchemaValid || res.Choice != "AUTO_FIX" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if !res.UsageReported || res.InputTokens == nil || *res.InputTokens != 10 {
		t.Fatalf("unexpected usage: %+v", res)
	}
	if res.Confidence == nil || *res.Confidence != 0.8 {
		t.Fatalf("unexpected confidence: %+v", res)
	}
	if fake.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", fake.calls)
	}
}

func TestRunProbeRejectsDisallowedChoice(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{result: testResult("CONTINUE", 10, 0)}
	res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "malformed_response" {
		t.Fatalf("category = %q, want malformed_response", res.ErrorCategory)
	}
	if res.SchemaValid {
		t.Fatal("disallowed choice marked schema valid")
	}
	if fake.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", fake.calls)
	}
}

func TestRunProbeProviderErrorIsClassified(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{err: &decision.ProviderError{Provider: "fake", Kind: decision.KindUnavailable}}
	res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "unavailable" {
		t.Fatalf("category = %q, want unavailable", res.ErrorCategory)
	}
	if res.UsageReported {
		t.Fatal("failed probe marked usage reported")
	}
	if fake.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", fake.calls)
	}
}

func TestRunProbeBudgetErrorDoesNotCallProvider(t *testing.T) {
	b := newTestBudget(t)
	for i := 0; i < 5; i++ {
		fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
		if res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0); res.ErrorCategory != "" {
			t.Fatalf("probe %d failed: %s", i+1, res.ErrorDetail)
		}
	}
	fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
	res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "budget" {
		t.Fatalf("category = %q, want budget", res.ErrorCategory)
	}
	if fake.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", fake.calls)
	}
}

func TestRunProbeRejectsInvalidRequest(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
	res := RunProbe(context.Background(), b, fake, decision.DecisionRequest{}, Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "invalid_request" {
		t.Fatalf("category = %q, want invalid_request", res.ErrorCategory)
	}
	if fake.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", fake.calls)
	}
}

func TestRunProbeRejectsMultipleQuestions(t *testing.T) {
	b := newTestBudget(t)
	req := testRequest()
	req.Questions = append(req.Questions, decision.Question{ID: "second", Type: decision.QuestionChoice, Criteria: "c", Choices: []string{"A", "B"}})
	fake := &fakeProvider{result: testResult("AUTO_FIX", 10, 0)}
	res := RunProbe(context.Background(), b, fake, req, Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "invalid_request" {
		t.Fatalf("category = %q, want invalid_request", res.ErrorCategory)
	}
	if fake.calls != 0 {
		t.Fatalf("provider calls = %d, want 0", fake.calls)
	}
}

func TestRunProbeTimeoutIsClassified(t *testing.T) {
	b := newTestBudget(t)
	fake := &fakeProvider{err: context.DeadlineExceeded}
	res := RunProbe(context.Background(), b, fake, testRequest(), Candidate{ID: "c", Provider: "nimble"}, 0)
	if res.ErrorCategory != "timeout" {
		t.Fatalf("category = %q, want timeout", res.ErrorCategory)
	}
}
