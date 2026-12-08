package cli

// MAOP-005 M14: analysis-path perf metrics and trace persistence.

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/eval"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/runtrace"
)

type usageAnalysisAgent struct{}

func (usageAnalysisAgent) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	perf.AddUsageWithReport(ctx, "test-model", 10, 5, true)
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeCompleted, Summary: "done"}}, nil
}

func analysisRunDirs(t *testing.T, dir string) []string {
	t.Helper()
	runs, err := filepath.Glob(filepath.Join(dir, stateDirName, "runs", "*-analysis-*"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	return runs
}

func TestAnalysisWavesPersistMetricsAndTrace(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	writeFile(t, dir, "PLAN.md", parallelAnalysisPlan)
	writeConfig(t, dir, parallelAnalysisConfig())
	a := usageAnalysisAgent{}

	if code, _, stderr := runInjectedCLI(t, dir, "  \n", a, "run", "PLAN.md", "--parallel-units", "2"); code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	runs := analysisRunDirs(t, dir)
	if len(runs) != 1 {
		t.Fatalf("analysis run dirs = %v, want one", runs)
	}

	data, err := os.ReadFile(filepath.Join(runs[0], "metrics.json"))
	if err != nil {
		t.Fatalf("metrics.json: %v", err)
	}
	var run perf.Run
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatalf("parse metrics: %v", err)
	}
	if len(run.Tasks) != 2 {
		t.Fatalf("metrics tasks = %d, want 2", len(run.Tasks))
	}
	if run.Counts.AgentCalls != 2 {
		t.Fatalf("run agent calls = %d, want 2 (aggregated with the tasks)", run.Counts.AgentCalls)
	}
	tok := run.Tokens["test-model"]
	if tok.Calls != 2 || tok.Input != 20 || tok.Output != 10 {
		t.Fatalf("run tokens = %+v, want 2 calls / 20 in / 10 out (no double counting)", tok)
	}
	for _, task := range run.Tasks {
		if task.Tokens == nil {
			t.Errorf("task %s has no worker-level token attribution", task.ID)
		}
	}

	tdata, err := os.ReadFile(filepath.Join(runs[0], "trace.json"))
	if err != nil {
		t.Fatalf("trace.json: %v", err)
	}
	var tr runtrace.Trace
	if err := json.Unmarshal(tdata, &tr); err != nil {
		t.Fatalf("parse trace: %v", err)
	}
	if tr.SchemaVersion != runtrace.SchemaVersion {
		t.Errorf("schema = %d, want %d", tr.SchemaVersion, runtrace.SchemaVersion)
	}
	if tr.Execution.Capability != "plan" {
		t.Errorf("capability = %q, want plan", tr.Execution.Capability)
	}
	if len(tr.OrchestrationEvents) == 0 {
		t.Errorf("trace has no orchestration events")
	}

	// Compatibility with the existing evaluator: a standard schema-7 trace is
	// consumed by eval.Evaluate.
	capability := "plan"
	res := eval.Evaluate(tr, eval.Fixture{Name: "compat", Expected: eval.Expectation{
		Execution: &eval.ExecutionExpectation{Capability: &capability},
	}})
	if !res.Passed {
		t.Fatalf("eval compatibility failed: %+v", res.Diagnostics)
	}

	// A second run gets a distinct identity.
	if code, _, stderr := runInjectedCLI(t, dir, "  \n", a, "run", "PLAN.md", "--parallel-units", "2"); code != exitOK {
		t.Fatalf("second run code=%d stderr=%s", code, stderr)
	}
	if got := len(analysisRunDirs(t, dir)); got != 2 {
		t.Fatalf("analysis run dirs = %d, want unique identities (2)", got)
	}
}

func TestAnalysisCancellationPreservesPartialMetrics(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	st := &waveStore{tasks: []*domain.Task{{ID: "T1", Status: domain.PLANNED, MaxAttempts: 3}}}
	ctx, cancel := context.WithCancel(context.Background())
	ca := cancellingAgent{cancel: cancel}
	d := deps{newAgent: func(string, string, string, string) (agent.Agent, error) { return ca, nil }}

	code := driveAnalysisWaves(ctx, dir, config.Config{}, ca, d, st, "plan-1", 2, 0, io.Discard, io.Discard)
	if code != exitError {
		t.Fatalf("code = %d, want cancellation failure", code)
	}
	runs := analysisRunDirs(t, dir)
	if len(runs) != 1 {
		t.Fatalf("analysis run dirs = %v, want one", runs)
	}
	if _, err := os.Stat(filepath.Join(runs[0], "metrics.json")); err != nil {
		t.Fatalf("partial metrics not preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(runs[0], "trace.json")); err != nil {
		t.Fatalf("partial trace not preserved: %v", err)
	}
}

type usageScriptAgent struct{ report func(context.Context) }

func (a usageScriptAgent) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	if a.report != nil {
		a.report(ctx)
	}
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeCompleted, Summary: "ok"}}, nil
}

func TestUsageByTaskDistinguishesZeroFromUnavailable(t *testing.T) {
	f := &analysisAgentFactory{content: newAnalysisContent()}
	zero, err := f.bind(usageScriptAgent{report: func(ctx context.Context) {
		perf.AddUsageWithReport(ctx, "m", 0, 0, true)
	}}, &domain.Task{ID: "T1", Title: "zero"})
	if err != nil {
		t.Fatal(err)
	}
	unreported, err := f.bind(usageScriptAgent{report: func(ctx context.Context) {
		perf.AddUsageWithReport(ctx, "m", -1, -1, false)
	}}, &domain.Task{ID: "T2", Title: "unreported"})
	if err != nil {
		t.Fatal(err)
	}
	none, err := f.bind(usageScriptAgent{}, &domain.Task{ID: "T3", Title: "none"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []agent.Agent{zero, unreported, none} {
		if _, err := a.Generate(context.Background(), agent.Request{}); err != nil {
			t.Fatalf("generate: %v", err)
		}
	}
	got := f.UsageByTask()
	z := got["T1"]["m"]
	if z.Calls != 1 || z.Input != 0 || z.Output != 0 || z.UnreportedCalls != 0 {
		t.Fatalf("measured zero = %+v, want calls=1 with zero tokens", z)
	}
	u := got["T2"]["m"]
	if u.UnreportedCalls != 1 {
		t.Fatalf("unreported = %+v, want one unreported call", u)
	}
	if _, ok := got["T3"]; ok {
		t.Fatalf("worker with no usage should be absent (unavailable), got %+v", got["T3"])
	}
}

type failingAnalysisAgent struct{}

func (failingAnalysisAgent) Generate(context.Context, agent.Request) (agent.Response, error) {
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeFailed, Summary: "boom"}}, nil
}

func TestAnalysisTraceRecordsFailureTermination(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	writeFile(t, dir, "PLAN.md", parallelAnalysisPlan)
	writeConfig(t, dir, parallelAnalysisConfig())

	code, _, _ := runInjectedCLI(t, dir, "  \n", failingAnalysisAgent{}, "run", "PLAN.md", "--parallel-units", "2")
	if code == exitOK {
		t.Fatal("failing analysis should not exit OK")
	}
	runs := analysisRunDirs(t, dir)
	if len(runs) != 1 {
		t.Fatalf("analysis run dirs = %v", runs)
	}
	data, err := os.ReadFile(filepath.Join(runs[0], "trace.json"))
	if err != nil {
		t.Fatalf("trace.json: %v", err)
	}
	var tr runtrace.Trace
	if err := json.Unmarshal(data, &tr); err != nil {
		t.Fatalf("parse trace: %v", err)
	}
	if tr.Termination.Disposition != "FAILED" {
		t.Fatalf("termination = %q, want FAILED for a failed analysis", tr.Termination.Disposition)
	}
}
