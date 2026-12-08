package cloudeval

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// laneAEdit is an in-scope change so the implementation score is well formed; the
// accounting assertions do not depend on the verdict.
func laneAEdit(dir string) error {
	f, err := os.OpenFile(filepath.Join(dir, "client.go"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, _ = f.WriteString("\n// bounded retry added\n")
	return f.Close()
}

func laneAImplRunner(t *testing.T, result LifecycleResult, lerr error, budget Budget) *Runner {
	t.Helper()
	if _, err := os.Stat("../../evals/cloud-model"); err != nil {
		t.Skip("corpus missing")
	}
	c := testCorpus(t)
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, budget)
	r.Life = mockLifecycle{edit: laneAEdit, result: result, err: lerr}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	return r
}

// TestClampLimitsRespectsAllocation proves the child limits are narrowed to the
// reserved allocation when it is smaller than the workload's declared limits.
func TestClampLimitsRespectsAllocation(t *testing.T) {
	got := clampLimits(Limits{Requests: 8, InputTokens: 100, OutputTokens: 50}, Budget{Requests: 5, Tokens: 90})
	if got.Requests != 5 {
		t.Fatalf("requests = %d, want 5", got.Requests)
	}
	if got.InputTokens+got.OutputTokens != 90 {
		t.Fatalf("tokens = %d, want 90", got.InputTokens+got.OutputTokens)
	}
	// An ample allocation leaves the workload limits unchanged.
	same := clampLimits(Limits{Requests: 8, InputTokens: 100, OutputTokens: 50}, Budget{Requests: 40, Tokens: 1 << 20})
	if same.Requests != 8 || same.InputTokens != 100 || same.OutputTokens != 50 {
		t.Fatalf("ample allocation changed limits: %+v", same)
	}
}

// capturingLifecycle records the workload limits it was called with.
type capturingLifecycle struct {
	got    *Limits
	result LifecycleResult
}

func (c *capturingLifecycle) Run(_ context.Context, w Workload, _ string, _ Generator) (LifecycleResult, error) {
	l := w.Limits
	c.got = &l
	return c.result, nil
}

// TestLaneAChildLimitsMatchWorkload proves RunWorkload passes the workload's
// request/token limits (clamped to the reservation) to the Lane A lifecycle.
func TestLaneAChildLimitsMatchWorkload(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["SMK-IMP-01"]
	cap := &capturingLifecycle{result: LifecycleResult{UsageReported: true, Requests: 1, InputTokens: 10, OutputTokens: 5}}
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = cap
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	if _, err := r.RunWorkload(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	if cap.got == nil {
		t.Fatal("lifecycle was not called")
	}
	if cap.got.Requests != w.Limits.Requests || cap.got.InputTokens != w.Limits.InputTokens || cap.got.OutputTokens != w.Limits.OutputTokens {
		t.Fatalf("child limits = %+v, want workload %+v", *cap.got, w.Limits)
	}
}

// TestLaneAContributesToCumulativeStage proves child-reported requests and tokens
// are committed to the stage envelope.
func TestLaneAContributesToCumulativeStage(t *testing.T) {
	r := laneAImplRunner(t, LifecycleResult{UsageReported: true, Requests: 6, InputTokens: 1000, OutputTokens: 500}, nil, stageBudget(t, StageSmoke))
	rec, err := r.RunWorkload(context.Background(), r.Corpus.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatal(err)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Requests != 6 || committed.Tokens != 1500 {
		t.Fatalf("committed = requests %d tokens %d, want 6/1500", committed.Requests, committed.Tokens)
	}
	if rec.Requests != 6 || rec.InputTokens != 1000 || rec.OutputTokens != 500 {
		t.Fatalf("record usage = %+v", rec)
	}
}

// TestLaneACostUsesFrozenPrice proves the estimated cost includes Lane A usage at
// the frozen list price (uncached input).
func TestLaneACostUsesFrozenPrice(t *testing.T) {
	r := laneAImplRunner(t, LifecycleResult{UsageReported: true, Requests: 2, InputTokens: 1_000_000, OutputTokens: 500_000}, nil, stageBudget(t, StageSmoke))
	rec, err := r.RunWorkload(context.Background(), r.Corpus.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatal(err)
	}
	price, ok := r.Corpus.Prices.PriceFor(rec.ModelSent)
	if !ok {
		t.Fatalf("no price for %q", rec.ModelSent)
	}
	want := 1_000_000.0/1e6*price.Input + 500_000.0/1e6*price.Output
	if rec.CostUSD == nil {
		t.Fatal("cost is nil, want a computed cost")
	}
	if d := *rec.CostUSD - want; d > 1e-9 || d < -1e-9 {
		t.Fatalf("cost = %.9f, want %.9f", *rec.CostUSD, want)
	}
	if rec.CachedInputTokens != nil {
		t.Fatalf("cached input = %v, want null (unavailable)", *rec.CachedInputTokens)
	}
}

// TestLaneACountedExactlyOnce proves the child usage is recorded once, not doubled
// by the parent collector.
func TestLaneACountedExactlyOnce(t *testing.T) {
	r := laneAImplRunner(t, LifecycleResult{UsageReported: true, Requests: 6, InputTokens: 1000, OutputTokens: 500}, nil, stageBudget(t, StageSmoke))
	rec, err := r.RunWorkload(context.Background(), r.Corpus.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatal(err)
	}
	if rec.Requests != 6 || rec.InputTokens != 1000 || rec.OutputTokens != 500 {
		t.Fatalf("record usage = %+v, want exactly the child report", rec)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Requests != 6 || committed.Tokens != 1500 {
		t.Fatalf("committed = %+v, want the child usage once", committed)
	}
}

// TestLaneAMixedLanesCannotExceedRequests proves a Lane A execution plus another
// lane's reservation cannot exceed the shared request envelope.
func TestLaneAMixedLanesCannotExceedRequests(t *testing.T) {
	c := testCorpus(t)
	rev := c.Workloads["S2-REV-02"]
	budget := Budget{Executions: 10, Requests: 6 + rev.Limits.Requests - 1, Tokens: 50_000_000, CostUSD: 100, WallClock: time.Hour}
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned(`{"findings":[]}`)}, budget)
	r.Life = mockLifecycle{edit: laneAEdit, result: LifecycleResult{UsageReported: true, Requests: 6, InputTokens: 1000, OutputTokens: 500}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	if _, err := r.RunWorkload(context.Background(), c.Workloads["SMK-IMP-01"]); err != nil {
		t.Fatalf("lane A execution: %v", err)
	}
	if _, err := r.RunWorkload(context.Background(), rev); !errors.Is(err, ErrStageBudget) {
		t.Fatalf("mixed-lane execution error = %v, want ErrStageBudget", err)
	}
}

// TestLaneABudgetExhaustionPreventsDispatch proves the execution envelope stops a
// second Lane A dispatch.
func TestLaneABudgetExhaustionPreventsDispatch(t *testing.T) {
	c := testCorpus(t)
	budget := Budget{Executions: 1, Requests: 100, Tokens: 1_000_000, CostUSD: 100, WallClock: time.Hour}
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, budget)
	r.Life = mockLifecycle{edit: laneAEdit, result: LifecycleResult{UsageReported: true, Requests: 1, InputTokens: 10, OutputTokens: 5}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	if _, err := r.RunWorkload(context.Background(), c.Workloads["SMK-IMP-01"]); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	if _, err := r.RunWorkload(context.Background(), c.Workloads["SMK-IMP-01"]); !errors.Is(err, ErrStageBudget) {
		t.Fatalf("second execution error = %v, want ErrStageBudget", err)
	}
}

// TestLaneAMissingUsageCommitsBound proves an execution that finishes without a
// usable usage report still consumes its conservative bound instead of settling
// as zero, and does not stop the stage.
func TestLaneAMissingUsageCommitsBound(t *testing.T) {
	r := laneAImplRunner(t, LifecycleResult{UsageReported: false}, nil, stageBudget(t, StageSmoke))
	w := r.Corpus.Workloads["SMK-IMP-01"]
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatalf("error = %v, want the bounded unknown to be committed", err)
	}
	if rec.UsageReported {
		t.Fatal("record marked usage reported, want unavailable")
	}
	if rec.Acceptance != StatusError {
		t.Fatalf("acceptance = %s, want ERROR for an unverified execution", rec.Acceptance)
	}
	if rec.RequestUpperBound != w.Limits.Requests {
		t.Fatalf("request bound = %d, want %d", rec.RequestUpperBound, w.Limits.Requests)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Requests != w.Limits.Requests || committed.Tokens != w.Limits.InputTokens+w.Limits.OutputTokens {
		t.Fatalf("committed = %+v, want the reserved allowance charged", committed)
	}
	if committed.CostUSD <= 0 {
		t.Fatalf("committed cost = %f, want a positive conservative cost", committed.CostUSD)
	}
}

// TestLaneAMissingUsageUnboundedFailsClosed proves the stage stops when unknown
// consumption has no conservative bound to account for it.
func TestLaneAMissingUsageUnboundedFailsClosed(t *testing.T) {
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	w := c.Workloads["SMK-IMP-01"]
	w.Limits = Limits{}
	clone := *c
	workloads := map[string]Workload{}
	for k, v := range c.Workloads {
		workloads[k] = v
	}
	workloads[w.ID] = w
	clone.Workloads = workloads
	r := newTestRunner(t, &clone, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, Budget{Executions: 10, WallClock: time.Hour})
	r.Life = mockLifecycle{edit: laneAEdit, result: LifecycleResult{UsageReported: false}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	rec, err := r.RunWorkload(context.Background(), w)
	if !errors.Is(err, ErrUsageUnavailable) {
		t.Fatalf("error = %v, want ErrUsageUnavailable", err)
	}
	if rec.ZeroDispatch {
		t.Fatal("no dispatch evidence must not be relabeled zero dispatch here")
	}
}

// TestLaneAPartialUsageOnFailureRetained proves a failed Lane A execution keeps the
// partial usage the child reported and commits it to the stage envelope.
func TestLaneAPartialUsageOnFailureRetained(t *testing.T) {
	r := laneAImplRunner(t, LifecycleResult{UsageReported: true, Requests: 3, InputTokens: 500, OutputTokens: 100}, errors.New("boom"), stageBudget(t, StageSmoke))
	rec, err := r.RunWorkload(context.Background(), r.Corpus.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatalf("failed execution returned error %v, want a recorded failure", err)
	}
	if rec.Requests != 3 || rec.InputTokens != 500 || rec.OutputTokens != 100 {
		t.Fatalf("partial usage = %+v, want the child report", rec)
	}
	if rec.Acceptance == StatusAccept {
		t.Fatalf("acceptance = %s, want a failure status", rec.Acceptance)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Requests != 3 || committed.Tokens != 600 {
		t.Fatalf("committed = %+v, want partial usage recorded", committed)
	}
}

// TestExecLifecycleAppliesChildLimits proves ExecLifecycle passes the workload's
// request/token limits to the child process and parses its usage.
func TestExecLifecycleAppliesChildLimits(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	work := t.TempDir()
	bin := filepath.Join(work, "fake-sop")
	script := "#!/bin/sh\n" +
		"printf 'progress: run summary\\n' 1>&2\n" +
		"printf '{\"tokens\":{\"m\":{\"calls\":1,\"input\":10,\"output\":5}},\"changed_files\":[],\"output\":\"REQ=%s TOK=%s\"}' \"$SOP_AGENT_MAX_REQUESTS\" \"$SOP_AGENT_MAX_TOTAL_TOKENS\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	w := Workload{Prompt: "implement", Fixture: "fx-go-httpclient", Limits: Limits{Requests: 8, InputTokens: 100000, OutputTokens: 25000}}
	res, err := ExecLifecycle{SOPBinary: bin, Endpoint: "http://127.0.0.1:0", Model: "gpt-oss:120b-cloud", Corpus: laneAValidationCorpus(t)}.
		Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(res.Output, "REQ=8") || !strings.Contains(res.Output, "TOK=125000") {
		t.Fatalf("child limits not applied: output=%q", res.Output)
	}
	if !res.UsageReported || res.Requests != 1 || res.InputTokens != 10 || res.OutputTokens != 5 {
		t.Fatalf("usage = %+v, want one reported call", res)
	}
}

// TestExecLifecyclePreservesPartialUsageOnFailure proves a non-zero child exit that
// still printed usage keeps that partial usage.
func TestExecLifecyclePreservesPartialUsageOnFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	work := t.TempDir()
	bin := filepath.Join(work, "fake-sop")
	script := "#!/bin/sh\n" +
		"printf '{\"tokens\":{\"m\":{\"calls\":2,\"input\":40,\"output\":8}},\"output\":\"partial\"}'\n" +
		"exit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	w := Workload{Prompt: "implement", Fixture: "fx-go-httpclient", Limits: Limits{Requests: 8, InputTokens: 100000, OutputTokens: 25000}}
	res, err := ExecLifecycle{SOPBinary: bin, Model: "gpt-oss:120b-cloud", Corpus: laneAValidationCorpus(t)}.
		Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err == nil {
		t.Fatal("want an error for a non-zero child exit")
	}
	if !res.UsageReported || res.Requests != 2 || res.InputTokens != 40 || res.OutputTokens != 8 {
		t.Fatalf("partial usage = %+v, want the child report preserved", res)
	}
}

// TestExecLifecycleUnreportedCallsNotReported proves a child report whose calls
// omit usage is not treated as a complete report.
func TestExecLifecycleUnreportedCallsNotReported(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	work := t.TempDir()
	bin := filepath.Join(work, "fake-sop")
	script := "#!/bin/sh\nprintf '{\"tokens\":{\"m\":{\"calls\":2,\"input\":10,\"output\":5,\"unreported_calls\":1}},\"output\":\"x\"}'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	w := Workload{Prompt: "x", Fixture: "fx-go-httpclient", Limits: Limits{Requests: 8, InputTokens: 100000, OutputTokens: 25000}}
	res, err := ExecLifecycle{SOPBinary: bin, Model: "gpt-oss:120b-cloud", Corpus: laneAValidationCorpus(t)}.
		Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.UnreportedCalls != 1 {
		t.Fatalf("unreported = %d, want 1", res.UnreportedCalls)
	}
	if res.UsageReported {
		t.Fatal("usage must not be reported when a call omitted usage")
	}
}

// TestLaneAUnreportedCallsCommitBound proves an unreported call propagates to the
// record and commits its conservative bound instead of settling unknown usage as
// zero.
func TestLaneAUnreportedCallsCommitBound(t *testing.T) {
	r := laneAImplRunner(t, LifecycleResult{UsageReported: false, UnreportedCalls: 1, Requests: 2, InputTokens: 10, OutputTokens: 5}, nil, stageBudget(t, StageSmoke))
	rec, err := r.RunWorkload(context.Background(), r.Corpus.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatalf("error = %v, want the bounded unknown to be committed", err)
	}
	if rec.UnreportedCalls != 1 {
		t.Fatalf("record unreported = %d, want 1", rec.UnreportedCalls)
	}
	if rec.Requests != 2 {
		t.Fatalf("known dispatch = %d, want 2 preserved", rec.Requests)
	}
	if rec.Acceptance == StatusAccept {
		t.Fatal("an execution with unreported usage must not be accepted")
	}
}
