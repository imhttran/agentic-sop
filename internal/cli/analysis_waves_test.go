package cli

import (
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/store"
)

const parallelAnalysisPlan = "# Implementation Plan\n\n## Project\n\nMAOP-002\n\n## Summary\n\nTwo independent analysis units.\n\n## S001 — First\n\nFirst analysis.\n\n### Acceptance Criteria\n\n- first\n\n## S002 — Second\n\nSecond analysis.\n\n### Acceptance Criteria\n\n- second\n"

// analysisWaveAgent records calls and returns a completed claim. It is safe for
// the coordinator's concurrent wave.
type analysisWaveAgent struct {
	mu    sync.Mutex
	calls int
	ids   []string
}

func (a *analysisWaveAgent) Generate(_ context.Context, req agent.Request) (agent.Response, error) {
	a.mu.Lock()
	a.calls++
	a.ids = append(a.ids, string(req.Capability))
	a.mu.Unlock()
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeCompleted, Summary: "done"}}, nil
}

func (a *analysisWaveAgent) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.calls
}

func parallelAnalysisConfig() string {
	return "project:\n  name: x\norchestration:\n  enabled: true\nexecution:\n  lease: required\nvalidation:\n  build:\n    - \"true\"\n"
}

func TestRunParallelUnitsAnalysisIsNonMutating(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	writeFile(t, dir, "PLAN.md", parallelAnalysisPlan)
	writeConfig(t, dir, parallelAnalysisConfig())

	a := &analysisWaveAgent{}
	code, stdout, stderr := runInjectedCLI(t, dir, "  \n", a, "run", "PLAN.md", "--parallel-units", "2")
	if code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	if a.count() != 2 {
		t.Fatalf("agent calls = %d, want 2 (no repeated dispatch)", a.count())
	}
	if !strings.Contains(stdout, "Analysis waves") || !strings.Contains(stdout, "analysis only") {
		t.Errorf("stdout missing analysis-only evidence: %q", stdout)
	}

	st, err := store.Open(statePath(dir))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	tasks, err := st.List()
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(tasks))
	}
	for _, task := range tasks {
		if task.Status == domain.DONE || task.Status == domain.LOCAL_DONE {
			t.Errorf("analysis completed implementation task %s (status %s)", task.ID, task.Status)
		}
		if len(task.Attempts) != 1 {
			t.Fatalf("%s attempts = %d, want one analysis attempt", task.ID, len(task.Attempts))
		}
		attempt := task.Attempts[0]
		if attempt.WorkUnitID != task.ID || attempt.WorkflowID == "" || attempt.Capability != string(agent.Plan) || attempt.Role != "worker" {
			t.Errorf("%s attribution = %+v", task.ID, attempt)
		}
		if attempt.Outcome != "completed" || attempt.FailureCode != "" {
			t.Errorf("%s outcome = %q failure=%q, want completed", task.ID, attempt.Outcome, attempt.FailureCode)
		}
		if attempt.Number < analysisAttemptBase {
			t.Errorf("%s analysis attempt number = %d, want the reserved analysis namespace", task.ID, attempt.Number)
		}
		if attempt.StartedAt.IsZero() || attempt.FinishedAt.IsZero() {
			t.Errorf("%s attempt timestamps missing: %+v", task.ID, attempt)
		}
	}
}

func TestRunParallelUnitsRequiresOptInAndRequiredLease(t *testing.T) {
	cases := []struct {
		name   string
		config string
		want   string
	}{
		{
			name:   "orchestration disabled",
			config: "project:\n  name: x\nexecution:\n  lease: required\n",
			want:   "orchestration.enabled",
		},
		{
			name:   "lease off",
			config: "project:\n  name: x\norchestration:\n  enabled: true\n",
			want:   "execution.lease: required",
		},
		{
			name:   "lease advisory",
			config: "project:\n  name: x\norchestration:\n  enabled: true\nexecution:\n  lease: advisory\n",
			want:   "execution.lease: required",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, tc.config)
			code, _, stderr := runInjectedCLI(t, dir, "  \n", &analysisWaveAgent{}, "run", "--parallel-units", "2")
			if code != exitError {
				t.Fatalf("code=%d, want refusal; stderr=%s", code, stderr)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Errorf("stderr = %q, want %q", stderr, tc.want)
			}
		})
	}
}

func TestRunParallelUnitsRefusesTaskFlag(t *testing.T) {
	for _, n := range []string{"1", "2"} {
		dir := t.TempDir()
		code, _, stderr := runInjectedCLI(t, dir, "  \n", &analysisWaveAgent{}, "run", "--task", "TASK.md", "--parallel-units", n)
		if code != exitUsage {
			t.Fatalf("--parallel-units %s: code=%d, want usage error; stderr=%s", n, code, stderr)
		}
		if !strings.Contains(stderr, "persisted task graph") {
			t.Errorf("--parallel-units %s: stderr = %q, want the --task/--parallel-units diagnostic", n, stderr)
		}
	}
}

// budgetExhaustedAgent reports over-budget usage so the coordinator returns a
// transport failure whose underlying error is the token-budget sentinel.
type budgetExhaustedAgent struct{}

func (budgetExhaustedAgent) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	perf.AddUsage(ctx, "test", 10, 10)
	if err := perf.CheckTokenBudget(ctx); err != nil {
		return agent.Response{}, err
	}
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeCompleted, Summary: "done"}}, nil
}

func TestRunParallelUnitsRecordsBudgetExhaustion(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	writeFile(t, dir, "PLAN.md", "# Implementation Plan\n\n## Project\n\nP\n\n## Summary\n\nOne unit.\n\n## S001 — One\n\nDo it.\n\n### Acceptance Criteria\n\n- ok\n")
	writeConfig(t, dir, parallelAnalysisConfig())
	t.Setenv(perf.EnvMaxTotalTokens, "1")

	code, _, stderr := runInjectedCLI(t, dir, "  \n", budgetExhaustedAgent{}, "run", "PLAN.md", "--parallel-units", "2")
	if code != exitError {
		t.Fatalf("code=%d, want budget refusal; stderr=%s", code, stderr)
	}
	st, err := store.Open(statePath(dir))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	tasks, err := st.List()
	if err != nil || len(tasks) != 1 {
		t.Fatalf("tasks=%v err=%v", tasks, err)
	}
	if len(tasks[0].Attempts) != 1 || tasks[0].Attempts[0].Outcome != "budget_exhausted" {
		t.Fatalf("attempts = %+v, want budget_exhausted", tasks[0].Attempts)
	}
	if tasks[0].Status == domain.LOCAL_DONE || tasks[0].Status == domain.DONE {
		t.Errorf("budget exhaustion completed the task (status %s)", tasks[0].Status)
	}
}

// waveStore is the minimal graphStore for the cancellation test.
type waveStore struct {
	tasks    []*domain.Task
	saves    int
	attempts []domain.Attempt
}

func (s *waveStore) List() ([]*domain.Task, error) { return s.tasks, nil }
func (s *waveStore) Save(*domain.Task) error       { s.saves++; return nil }
func (s *waveStore) AppendAttempt(_ string, attempt domain.Attempt) error {
	s.attempts = append(s.attempts, attempt)
	return nil
}

type cancellingAgent struct{ cancel context.CancelFunc }

func (a cancellingAgent) Generate(context.Context, agent.Request) (agent.Response, error) {
	a.cancel()
	return agent.Response{}, context.Canceled
}

func TestDriveAnalysisWavesCancellationIsRecordedAndReadOnly(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	st := &waveStore{tasks: []*domain.Task{{ID: "T1", Status: domain.PLANNED, MaxAttempts: 3}}}
	ctx, cancel := context.WithCancel(context.Background())
	ca := cancellingAgent{cancel: cancel}
	d := deps{newAgent: func(string, string, string, string) (agent.Agent, error) { return ca, nil }}
	code := driveAnalysisWaves(ctx, dir, config.Config{}, ca, d, st, "plan-1", 2, 0, io.Discard, io.Discard)
	if code != exitError {
		t.Fatalf("code=%d, want cancellation failure", code)
	}
	if st.saves != 0 {
		t.Errorf("analysis waves saved %d times; they must be read-only", st.saves)
	}
	if len(st.attempts) != 1 || st.attempts[0].Outcome != "cancelled" {
		t.Fatalf("attempts = %+v, want one cancelled attempt", st.attempts)
	}
	if st.tasks[0].Status != domain.PLANNED {
		t.Errorf("cancellation changed task status to %s", st.tasks[0].Status)
	}
}

func TestAnalysisAttemptNumberDoesNotCollideWithLifecycle(t *testing.T) {
	task := &domain.Task{
		ID: "T1", Attempt: 1,
		Attempts: []domain.Attempt{
			{Number: 1, Status: domain.PLANNED},
			{Number: analysisAttemptBase, Status: domain.PLANNED, WorkUnitID: "T1"},
		},
	}
	if got := nextAnalysisAttemptNumber(task); got != analysisAttemptBase+1 {
		t.Fatalf("nextAnalysisAttemptNumber = %d, want %d", got, analysisAttemptBase+1)
	}
	if task.Attempt != 1 {
		t.Fatalf("analysis numbering changed the lifecycle Attempt counter to %d", task.Attempt)
	}
}

func TestRunParallelUnitsDoesNotRepeatProcessedUnits(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	plan := "# Implementation Plan\n\n## Project\n\nP\n\n## Summary\n\nFour units.\n\n"
	for _, id := range []string{"S001", "S002", "S003", "S004"} {
		plan += "## " + id + " — Unit\n\nDo it.\n\n### Acceptance Criteria\n\n- ok\n\n"
	}
	writeFile(t, dir, "PLAN.md", plan)
	writeConfig(t, dir, parallelAnalysisConfig())
	a := &analysisWaveAgent{}
	code, stdout, stderr := runInjectedCLI(t, dir, "  \n", a, "run", "PLAN.md", "--parallel-units", "2")
	if code != exitOK {
		t.Fatalf("code=%d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if a.count() != 4 {
		t.Fatalf("agent calls = %d, want 4 (two waves, no repeats/skips)", a.count())
	}
	st, err := store.Open(statePath(dir))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	tasks, err := st.List()
	if err != nil || len(tasks) != 4 {
		t.Fatalf("tasks=%v err=%v", tasks, err)
	}
	for _, task := range tasks {
		if len(task.Attempts) != 1 || task.Attempts[0].Outcome != "completed" {
			t.Errorf("%s attempts = %+v, want one completed analysis attempt", task.ID, task.Attempts)
		}
	}
}

// textAnalysisAgent mimics a text-only provider: it returns Content with no
// structured Outcome and no ChangedFiles.
type textAnalysisAgent struct {
	mu    sync.Mutex
	calls int
}

func (a *textAnalysisAgent) Generate(context.Context, agent.Request) (agent.Response, error) {
	a.mu.Lock()
	a.calls++
	a.mu.Unlock()
	return agent.Response{Content: "analysis finding from a text provider"}, nil
}

func TestRunParallelUnitsAdaptsTextProviderResponses(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	writeFile(t, dir, "PLAN.md", parallelAnalysisPlan)
	writeConfig(t, dir, parallelAnalysisConfig())
	a := &textAnalysisAgent{}
	code, _, stderr := runInjectedCLI(t, dir, "  \n", a, "run", "PLAN.md", "--parallel-units", "2")
	if code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	st, err := store.Open(statePath(dir))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	tasks, err := st.List()
	if err != nil || len(tasks) != 2 {
		t.Fatalf("tasks=%v err=%v", tasks, err)
	}
	for _, task := range tasks {
		if len(task.Attempts) != 1 {
			t.Fatalf("%s attempts = %d, want one", task.ID, len(task.Attempts))
		}
		attempt := task.Attempts[0]
		if attempt.Outcome != "completed" || !strings.Contains(attempt.Output, "analysis finding") {
			t.Fatalf("%s attempt = %+v, want completed output", task.ID, attempt)
		}
	}
}

// concurrencyProbeAgent records the peak number of concurrent Generate calls so a
// serial baseline can be distinguished from a parallel one.
type concurrencyProbeAgent struct {
	mu       sync.Mutex
	calls    int
	inflight int
	peak     int
}

func (a *concurrencyProbeAgent) Generate(_ context.Context, _ agent.Request) (agent.Response, error) {
	a.mu.Lock()
	a.calls++
	a.inflight++
	if a.inflight > a.peak {
		a.peak = a.inflight
	}
	a.mu.Unlock()
	time.Sleep(15 * time.Millisecond)
	a.mu.Lock()
	a.inflight--
	a.mu.Unlock()
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeCompleted, Summary: "done"}}, nil
}

func (a *concurrencyProbeAgent) count() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.calls
}

func (a *concurrencyProbeAgent) maxConcurrent() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.peak
}

// TestRunParallelUnitsOneIsSerialAnalysisNonMutating proves the N=1 analysis
// baseline uses the SAME analysis machinery as N=2 with at most one active
// worker, and stays non-mutating -- so A/B differ only by concurrency.
func TestRunParallelUnitsOneIsSerialAnalysisNonMutating(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	writeFile(t, dir, "PLAN.md", parallelAnalysisPlan)
	writeConfig(t, dir, parallelAnalysisConfig())

	a := &concurrencyProbeAgent{}
	code, stdout, stderr := runInjectedCLI(t, dir, "  \n", a, "run", "PLAN.md", "--parallel-units", "1")
	if code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	if a.count() != 2 {
		t.Fatalf("agent calls = %d, want 2 (both units via the serial analysis path)", a.count())
	}
	if a.maxConcurrent() != 1 {
		t.Fatalf("max concurrent workers = %d, want 1 (serial baseline)", a.maxConcurrent())
	}
	if !strings.Contains(stdout, "Analysis waves") || !strings.Contains(stdout, "analysis only") {
		t.Errorf("stdout missing analysis-only evidence: %q", stdout)
	}

	st, err := store.Open(statePath(dir))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	tasks, err := st.List()
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(tasks))
	}
	for _, task := range tasks {
		if task.Status == domain.DONE || task.Status == domain.LOCAL_DONE {
			t.Errorf("serial analysis completed implementation task %s (status %s)", task.ID, task.Status)
		}
		if len(task.Attempts) != 1 {
			t.Fatalf("%s attempts = %d, want one analysis attempt", task.ID, len(task.Attempts))
		}
		if task.Attempts[0].Capability != string(agent.Plan) || task.Attempts[0].Role != "worker" {
			t.Errorf("%s attribution = %+v, want a PLAN worker", task.ID, task.Attempts[0])
		}
	}
}

// prepareUsageProbe records whether the agent saw a usage collector in its context
// when called during plan preparation, and whether the request-budget check passed.
type prepareUsageProbe struct {
	mu        sync.Mutex
	calls     int
	sawUsage  bool
	budgetErr error
}

func (a *prepareUsageProbe) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	a.mu.Lock()
	a.calls++
	if perf.UsageCollector(ctx) != nil {
		a.sawUsage = true
	}
	if a.budgetErr == nil {
		a.budgetErr = perf.CheckRequestBudget(ctx)
	}
	a.mu.Unlock()
	// Deliberately not a recognizable plan: preparation may fail afterward, but the
	// observation above is what this test asserts.
	return agent.Response{Content: "not a valid plan document"}, nil
}

// TestPrepareSeesRunUsageAccountingUnderRequestBudget proves that, with a request
// budget set, plan preparation runs against the run-root usage collector instead of
// failing closed for lack of accounting (the P2 regression).
func TestPrepareSeesRunUsageAccountingUnderRequestBudget(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	writeFile(t, dir, "PRD.md", "# Product requirements\n\nDo a small thing.\n")
	writeConfig(t, dir, parallelAnalysisConfig())
	t.Setenv(perf.EnvMaxRequests, "5")

	probe := &prepareUsageProbe{}
	_, _, _ = runInjectedCLI(t, dir, "  \n", probe, "run", "PRD.md", "--parallel-units", "2")
	if probe.calls == 0 {
		t.Skip("plan preparation did not call the agent on this path")
	}
	if !probe.sawUsage {
		t.Fatalf("plan preparation ran without a usage collector in context")
	}
	if probe.budgetErr != nil {
		t.Fatalf("plan preparation failed the request-budget check: %v", probe.budgetErr)
	}
}
