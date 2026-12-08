package cloudeval

import (
	"context"
	"errors"
	"testing"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/failure"
	"github.com/imhttran/agentic-sop/internal/perf"
)

// reportingGen answers with fixed content and records provider usage, so a
// read-only or tool lane observes the same accounting a real provider produces.
type reportingGen struct {
	model   string
	content string
	input   int
	output  int
}

func (g reportingGen) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	perf.AddUsage(ctx, g.model, g.input, g.output)
	return agent.Response{Content: g.content}, nil
}

func (g reportingGen) Model() string { return g.model }

// TestFailureClassFromTypedKind proves the evaluation maps SOP's typed failure
// kinds to evaluation failure classes and needs no output text to do it.
func TestFailureClassFromTypedKind(t *testing.T) {
	cases := []struct {
		kind failure.Kind
		want FailureClass
	}{
		{failure.ValidationNotConfigured, FailureConfig},
		{failure.TransientProvider, FailureAvailability},
		{failure.ApprovalRequired, FailureLifecycle},
		{failure.SecurityBoundary, FailureLifecycle},
		{failure.DestructiveOperation, FailureLifecycle},
		{failure.Unknown, FailureUnknown},
		{failure.EmptyResponse, FailureModel},
		{failure.NoProgress, FailureModel},
		{failure.IncompleteImplementation, FailureModel},
		{failure.NoChangesProduced, FailureModel},
		{failure.NoChangesDetected, FailureModel},
		{failure.CompilerError, FailureModel},
		{failure.TestFailure, FailureModel},
		{failure.LintFailure, FailureModel},
		{failure.BlockingFindings, FailureModel},
		{failure.ToolFailure, FailureModel},
		{failure.ReplanRequired, FailureModel},
	}
	for _, tc := range cases {
		rec := Record{Acceptance: StatusError, ClassificationKind: string(tc.kind)}
		if got := classifyFailure(rec, errors.New("anything")); got != tc.want {
			t.Errorf("kind %s => %s, want %s", tc.kind, got, tc.want)
		}
	}
}

// TestOutputTextCannotChangeClassification is the regression for the Stage 1
// false positive where `401` inside a run id produced `availability`. Run ids,
// model names, token counts, and provider-looking words in the child's output must
// never change a classification.
func TestOutputTextCannotChangeClassification(t *testing.T) {
	const poisoned = `{
  "work_item_id": "prompt-20261208-063401",
  "status": "incomplete",
  "tokens": {"m": {"calls": 8, "input": 24693, "output": 401}},
  "report_path": "prompt-401-connection-refused-no-such-host-timeout-config-invalid"
}
run: CONTINUE (IMPLEMENT_NO_CHANGES)
classification: CONTINUE (IMPLEMENT_NO_CHANGES, HIGH)`

	cases := []struct {
		name string
		rec  Record
		want FailureClass
	}{
		{
			name: "typed kind wins over poisoned output",
			rec: Record{
				Acceptance: StatusError, ClassificationKind: string(failure.NoChangesDetected),
				ChildExit: 1, Requests: 8, ChildOutput: poisoned,
			},
			want: FailureModel,
		},
		{
			name: "pre-dispatch failure with poisoned output is still config",
			rec: Record{
				Acceptance: StatusError, ChildExit: 1, Requests: 0,
				ChildOutput: poisoned,
			},
			want: FailureConfig,
		},
		{
			name: "dispatched failure with poisoned output is still model",
			rec: Record{
				Acceptance: StatusError, ChildExit: 1, Requests: 1, UsageReported: true,
				ChildOutput: poisoned,
			},
			want: FailureModel,
		},
		{
			name: "typed config wins over availability words",
			rec: Record{
				Acceptance: StatusError, ClassificationKind: string(failure.ValidationNotConfigured),
				ChildExit: 1, Requests: 17, ChildOutput: "connection refused timeout unavailable 401",
			},
			want: FailureConfig,
		},
	}
	for _, tc := range cases {
		if got := classifyFailure(tc.rec, errors.New(poisoned)); got != tc.want {
			t.Errorf("%s: class = %s, want %s", tc.name, got, tc.want)
		}
	}
}

// TestClassifierUsesDispatchFactsWithoutTypedEvidence proves the fallback decides
// from structured dispatch/exit facts, not text.
func TestClassifierUsesDispatchFactsWithoutTypedEvidence(t *testing.T) {
	if got := classifyFailure(Record{Acceptance: StatusError, ChildExit: -1}, errors.New("no such file or directory")); got != FailureConfig {
		t.Fatalf("pre-dispatch failure = %s, want config", got)
	}
	if got := classifyFailure(Record{Acceptance: StatusError, Requests: 2}, nil); got != FailureModel {
		t.Fatalf("dispatched failure = %s, want model", got)
	}
	if got := classifyFailure(Record{Acceptance: StatusError}, context.DeadlineExceeded); got != FailureAvailability {
		t.Fatalf("deadline = %s, want availability", got)
	}
	if got := classifyFailure(Record{Acceptance: StatusError}, nil); got != FailureUnknown {
		t.Fatalf("no evidence = %s, want unknown", got)
	}
}

// TestRunIdentifierDoesNotCreateAvailability proves the exact Stage 1 regression:
// a run id containing `401` with a dispatched failure stays a model outcome.
func TestRunIdentifierDoesNotCreateAvailability(t *testing.T) {
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	r := newTestRunner(t, c, scriptedGen{model: "inkling-2-small:cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = mockLifecycle{
		result: LifecycleResult{
			UsageReported: true,
			Requests:      8,
			ChildExit:     1,
			ChildOutput:   `{"work_item_id":"prompt-20261208-063401"} run: CONTINUE (IMPLEMENT_NO_CHANGES)`,
		},
		err: errors.New("lifecycle: exit 1: prompt-20261208-063401"),
	}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	rec, err := r.RunWorkload(context.Background(), c.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusError {
		t.Fatalf("acceptance = %s, want ERROR", rec.Acceptance)
	}
	if rec.FailureClass != string(FailureModel) {
		t.Fatalf("failure class = %q, want model", rec.FailureClass)
	}
}

// TestZeroDispatchUsageSource proves an established pre-dispatch failure carries
// the zero-dispatch provenance and consumes no resource.
func TestZeroDispatchUsageSource(t *testing.T) {
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = mockLifecycle{result: LifecycleResult{
		ChildExit:     1,
		ChildOutput:   "prompt-401-timeout: connection refused",
		UsageReported: false,
	}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	_, records, err := r.RunStage(context.Background(), StageSmoke)
	if !errors.Is(err, ErrHarnessConfig) {
		t.Fatalf("error = %v, want ErrHarnessConfig", err)
	}
	if len(records) != 1 || !records[0].ZeroDispatch {
		t.Fatalf("records = %+v, want one zero-dispatch attempt", records)
	}
	if records[0].UsageSource != UsageSourceZeroDispatch {
		t.Fatalf("usage source = %q, want %q", records[0].UsageSource, UsageSourceZeroDispatch)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Requests != 0 || committed.Tokens != 0 || committed.CostUSD != 0 {
		t.Fatalf("committed = %+v, want no charged resources", committed)
	}
}

// TestUsageSourceOnEveryLane proves every lane records exactly one provenance
// category: provider-reported, recovered child usage, conservative bound, zero
// dispatch, and unavailable.
func TestUsageSourceOnEveryLane(t *testing.T) {
	// Read-only lane: provider-reported usage.
	c := testCorpus(t)
	w := c.Workloads["SMK-REV-01"]
	ref := c.References[w.ID]
	ro := newTestRunner(t, c, reportingGen{model: "gpt-oss:120b-cloud", content: correctJSON(t, w, ref), input: 120, output: 60}, stageBudget(t, StageSmoke))
	rec, err := ro.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if !rec.UsageReported {
		t.Fatalf("read-only usage not reported: %+v", rec)
	}
	if rec.UsageSource != UsageSourceProvider {
		t.Fatalf("read-only usage source = %q, want %q", rec.UsageSource, UsageSourceProvider)
	}

	// Lane A with a measured child report.
	measured := laneAImplRunner(t, LifecycleResult{UsageReported: true, Requests: 4, InputTokens: 100, OutputTokens: 50, UsageSource: UsageSourceChildStdout}, nil, stageBudget(t, StageSmoke))
	rec, err = measured.RunWorkload(context.Background(), measured.Corpus.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatal(err)
	}
	if rec.UsageSource != UsageSourceChildStdout {
		t.Fatalf("measured lane A usage source = %q, want %q", rec.UsageSource, UsageSourceChildStdout)
	}

	// Lane A with unknown but bounded usage.
	bounded := laneAImplRunner(t, LifecycleResult{UsageReported: false, Requests: 2}, nil, stageBudget(t, StageSmoke))
	rec, err = bounded.RunWorkload(context.Background(), bounded.Corpus.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatal(err)
	}
	if rec.UsageSource != UsageSourceConservativeBound {
		t.Fatalf("bounded usage source = %q, want %q", rec.UsageSource, UsageSourceConservativeBound)
	}

	// Lane A with unbounded unknown usage: unavailable, and the stage fails closed.
	unbounded := unboundedLaneARunner(t)
	rec, err = unbounded.RunWorkload(context.Background(), unbounded.Corpus.Workloads["SMK-IMP-01"])
	if !errors.Is(err, ErrUsageUnavailable) {
		t.Fatalf("unbounded usage error = %v, want ErrUsageUnavailable", err)
	}
	if rec.UsageSource != UsageSourceUnavailable {
		t.Fatalf("unbounded usage source = %q, want %q", rec.UsageSource, UsageSourceUnavailable)
	}
}

// unboundedLaneARunner returns a runner whose single workload declares no token
// allowance, so unknown usage cannot be bounded.
func unboundedLaneARunner(t *testing.T) *Runner {
	t.Helper()
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	w := c.Workloads["SMK-IMP-01"]
	w.Limits = Limits{}
	clone := *c
	clone.Workloads = map[string]Workload{w.ID: w}
	r := newTestRunner(t, &clone, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, Budget{Executions: 5, WallClock: stageBudget(t, StageSmoke).WallClock})
	r.Life = mockLifecycle{edit: laneAEdit, result: LifecycleResult{UsageReported: false}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	return r
}
