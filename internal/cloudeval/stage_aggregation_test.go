package cloudeval

import (
	"context"
	"errors"
	"os/exec"
	"testing"
	"time"
)

func oneWorkloadCorpus(t *testing.T, id string) *Corpus {
	t.Helper()
	c := testCorpus(t)
	clone := *c
	clone.Manifest.Splits = map[Stage][]string{StageSmoke: {id}}
	return &clone
}

// laneAValidationCorpus is the corpus a Lane A test needs: the harness derives the
// deterministic validation policy from the frozen fixture descriptor.
func laneAValidationCorpus(t *testing.T) *Corpus {
	t.Helper()
	return testCorpus(t)
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
}

func TestFailedConfigAttemptAppearsInAggregate(t *testing.T) {
	requireGit(t)
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = mockLifecycle{
		result: LifecycleResult{
			ChildExit:     1,
			ChildOutput:   `prompt: model locality: cannot resolve locality for class "medium"`,
			UsageReported: false,
		},
		err: errors.New(`lifecycle: exit 1: prompt: model locality: cannot resolve locality for class "medium"`),
	}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}

	metrics, records, err := r.RunStage(context.Background(), StageSmoke)
	if !errors.Is(err, ErrHarnessConfig) {
		t.Fatalf("error = %v, want ErrHarnessConfig", err)
	}
	if metrics.Attempted != 1 || metrics.Errored != 1 {
		t.Fatalf("metrics = %+v, want attempted=1 errored=1", metrics)
	}
	if len(records) != 1 {
		t.Fatalf("records = %d, want the failed attempt preserved", len(records))
	}
	rec := records[0]
	if rec.FailureClass != string(FailureConfig) {
		t.Fatalf("failure class = %q, want config", rec.FailureClass)
	}
	if !rec.ZeroDispatch {
		t.Fatal("pre-dispatch configuration failure must set zero_dispatch")
	}
	if rec.Requests != 0 || rec.InputTokens != 0 || rec.OutputTokens != 0 {
		t.Fatalf("usage = %+v, want zero for an established zero-dispatch failure", rec)
	}
	if rec.RequestUpperBound != 0 || rec.InputTokenUpperBound != 0 || rec.OutputTokenUpperBound != 0 {
		t.Fatalf("bounds = %+v, want none for an established zero-dispatch failure", rec)
	}
	if rec.CostUSD == nil || *rec.CostUSD != 0 || rec.CostBasis != "zero_dispatch" {
		t.Fatalf("cost = %v basis=%q, want $0 basis=zero_dispatch", rec.CostUSD, rec.CostBasis)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Executions != 1 || committed.Requests != 0 {
		t.Fatalf("committed = %+v, want one attempt and no requests", committed)
	}
}

func TestMissingUsageWithDispatchIsBoundedNotZero(t *testing.T) {
	requireGit(t)
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = mockLifecycle{result: LifecycleResult{
		UsageReported: false,
		Requests:      2,
		InputTokens:   10,
		OutputTokens:  5,
	}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}

	_, records, err := r.RunStage(context.Background(), StageSmoke)
	if err != nil {
		t.Fatalf("error = %v, want a bounded unknown to be committed, not a stop", err)
	}
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	rec := records[0]
	if rec.FailureClass != string(FailureModel) {
		t.Fatalf("failure class = %q, want model (dispatched with unknown usage)", rec.FailureClass)
	}
	if rec.ZeroDispatch {
		t.Fatal("an absent report after dispatch must not be recorded as zero dispatch")
	}
	if rec.CostUSD != nil {
		t.Fatalf("cost = %v, want nil for unknown usage", *rec.CostUSD)
	}
	if !containsString(rec.MissingMeasurements, "usage") {
		t.Fatalf("missing measurements = %v, want usage", rec.MissingMeasurements)
	}
	if rec.Acceptance != StatusError {
		t.Fatalf("acceptance = %s, want ERROR for unavailable usage", rec.Acceptance)
	}
	w := c.Workloads["SMK-IMP-01"]
	if rec.CorpusDigest != c.Digest {
		t.Fatalf("corpus digest = %q, want %q", rec.CorpusDigest, c.Digest)
	}
	if rec.InputTokenUpperBound != w.Limits.InputTokens || rec.OutputTokenUpperBound != w.Limits.OutputTokens {
		t.Fatalf("upper bounds = %d/%d, want %d/%d", rec.InputTokenUpperBound, rec.OutputTokenUpperBound, w.Limits.InputTokens, w.Limits.OutputTokens)
	}
	if rec.CostUpperBoundUSD <= 0 {
		t.Fatalf("cost upper bound = %f, want a positive bound", rec.CostUpperBoundUSD)
	}
	if rec.RequestUpperBound != w.Limits.Requests {
		t.Fatalf("request upper bound = %d, want the reserved allowance %d", rec.RequestUpperBound, w.Limits.Requests)
	}
	if rec.Requests != 2 {
		t.Fatalf("known dispatch = %d, want 2 preserved as evidence", rec.Requests)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	want := Budget{Executions: 1, Requests: w.Limits.Requests, Tokens: w.Limits.InputTokens + w.Limits.OutputTokens, CostUSD: rec.CostUpperBoundUSD}
	if committed.Requests != want.Requests || committed.Tokens != want.Tokens {
		t.Fatalf("committed = %+v, want the conservative bound %+v", committed, want)
	}
	if committed.CostUSD <= 0 {
		t.Fatalf("committed cost = %f, want a positive conservative cost", committed.CostUSD)
	}
}

func TestRunnerSelectsExactWorkload(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["SMK-REV-01"]
	ref := c.References[w.ID]
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned(correctJSON(t, w, ref))}, stageBudget(t, StageSmoke))
	r.WorkloadIDs = []string{"SMK-REV-01"}
	metrics, records, err := r.RunStage(context.Background(), StageSmoke)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Attempted != 1 || len(records) != 1 || records[0].WorkloadID != "SMK-REV-01" {
		t.Fatalf("selection ran %+v, want only SMK-REV-01", records)
	}
}

func TestBudgetRefusalRecordedAsBudget(t *testing.T) {
	c := oneWorkloadCorpus(t, "SMK-REV-01")
	ref := c.References["SMK-REV-01"]
	gen := scriptedGen{model: "gpt-oss:120b-cloud", fn: canned(correctJSON(t, c.Workloads["SMK-REV-01"], ref))}
	budget := Budget{Executions: 1, Requests: 100, Tokens: 1_000_000, CostUSD: 100, WallClock: time.Hour}
	r := newTestRunner(t, c, gen, budget)
	w := c.Workloads["SMK-REV-01"]
	if _, err := r.RunWorkload(context.Background(), w); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	rec, err := r.RunWorkload(context.Background(), w)
	if !errors.Is(err, ErrStageBudget) {
		t.Fatalf("second execution error = %v, want ErrStageBudget", err)
	}
	if rec.FailureClass != string(FailureBudget) {
		t.Fatalf("failure class = %q, want budget", rec.FailureClass)
	}
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
