package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/runtrace"
	"github.com/imhttran/agentic-sop/internal/store"
)

// analysisAttempt seeds one attributed analysis attempt for task ID. It mirrors the
// shape MAOP-002 records: the reserved analysis number namespace and a non-empty
// work-unit identity.
func analysisAttempt(unit, workflow, outcome string, started, finished time.Time) domain.Attempt {
	return domain.Attempt{
		Number:     analysisAttemptBase,
		Status:     domain.PLANNED,
		Reason:     "analysis-only " + outcome,
		Timestamp:  finished,
		Duration:   finished.Sub(started),
		WorkflowID: workflow,
		WorkUnitID: unit,
		Capability: "plan",
		Role:       "worker",
		Provider:   "openai",
		Model:      "gpt-4o",
		Locality:   "cloud",
		Outcome:    outcome,
		Evidence:   []string{"assignment:A1", "class:medium"},
		StartedAt:  started,
		FinishedAt: finished,
	}
}

// TestStatusShowsWorkflowGraph proves `sop status --detailed` reconstructs the
// workflow view from persisted records: the workflow identity, the work unit, the
// lifecycle/analysis attempt breakdown, and the per-attempt attribution.
func TestStatusShowsWorkflowGraph(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	seedTask(t, dir, &domain.Task{
		ID: "T001", Title: "Domain model", Status: domain.LOCAL_DONE,
		Attempts:  []domain.Attempt{analysisAttempt("T001", "PLAN-9", "completed", now.Add(-time.Minute), now)},
		CreatedAt: now, UpdatedAt: now,
	})

	code, out, errOut := runCLI(t, dir, "status", "--detailed")
	if code != exitOK {
		t.Fatalf("status --detailed code=%d stderr=%s", code, errOut)
	}
	for _, want := range []string{
		"workflow: PLAN-9",
		"work units: T001",
		"attempt breakdown: lifecycle=0 analysis=1",
		"analysis attempt 1000000: completed",
		"role=worker",
		"capability=plan",
		"provider=openai",
		"model=gpt-4o",
		"timing: started=",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("detailed status missing %q:\n%s", want, out)
		}
	}
}

// TestStatusNamesBlockingPredecessor proves the detailed view names the blocking
// predecessor of a blocked unit through the existing dependency-resolution
// semantics (domain.Task.ResolveDependencies).
func TestStatusNamesBlockingPredecessor(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	seedTask(t, dir, &domain.Task{ID: "T001", Title: "Prerequisite", Status: domain.PLANNED, CreatedAt: now, UpdatedAt: now})
	seedTask(t, dir, &domain.Task{
		ID: "T002", Title: "Dependant", Status: domain.BLOCKED,
		BlockedReason: domain.DEPENDENCIES_INCOMPLETE,
		DependencyIDs: []string{"T001"},
		CreatedAt:     now, UpdatedAt: now,
	})

	code, out, errOut := runCLI(t, dir, "status", "--detailed")
	if code != exitOK {
		t.Fatalf("status --detailed code=%d stderr=%s", code, errOut)
	}
	for _, want := range []string{
		"blocked: DEPENDENCIES_INCOMPLETE",
		"blocking: T001 (requires DONE)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("detailed status missing %q:\n%s", want, out)
		}
	}
}

// TestStatusRendersDomainStatusAndOutcome proves the authoritative domain status is
// rendered separately from the analysis attempt outcome, and that an analysis
// failure is never turned into a lifecycle blocker or an implementation completion.
func TestStatusRendersDomainStatusAndOutcome(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	failed := analysisAttempt("T001", "PLAN-9", "failed", now.Add(-time.Minute), now)
	failed.FailureCode = "transport"
	seedTask(t, dir, &domain.Task{
		ID: "T001", Title: "Review me", Status: domain.REVIEW,
		Attempts:  []domain.Attempt{failed},
		CreatedAt: now, UpdatedAt: now,
	})

	code, out, errOut := runCLI(t, dir, "status", "--detailed")
	if code != exitOK {
		t.Fatalf("status --detailed code=%d stderr=%s", code, errOut)
	}
	// The domain status line is the lifecycle verdict and stays REVIEW.
	if !strings.Contains(out, "T001 REVIEW") {
		t.Errorf("detailed status did not render the domain status:\n%s", out)
	}
	if !strings.Contains(out, "analysis attempt 1000000: failed") {
		t.Errorf("detailed status did not render the attempt outcome:\n%s", out)
	}
	if !strings.Contains(out, "failure=transport") {
		t.Errorf("detailed status did not render the failure code:\n%s", out)
	}
	// Analysis failure must never be represented as a lifecycle blocker or completion.
	if strings.Contains(out, "blocked:") {
		t.Errorf("analysis failure was rendered as a lifecycle blocker:\n%s", out)
	}
	if strings.Contains(out, "DONE") {
		t.Errorf("analysis failure was rendered as completion:\n%s", out)
	}
}

// TestStatusLegacyAttributionRendersUnavailable proves a legacy analysis attempt
// with missing attribution renders explicit "unavailable"/"unknown" markers rather
// than synthesized values.
func TestStatusLegacyAttributionRendersUnavailable(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	seedTask(t, dir, &domain.Task{
		ID: "T001", Title: "Legacy", Status: domain.PLANNED,
		Attempts:  []domain.Attempt{{Number: analysisAttemptBase, Status: domain.PLANNED, WorkUnitID: "T001"}},
		CreatedAt: now, UpdatedAt: now,
	})

	code, out, errOut := runCLI(t, dir, "status", "--detailed")
	if code != exitOK {
		t.Fatalf("status --detailed code=%d stderr=%s", code, errOut)
	}
	for _, want := range []string{
		"analysis attempt 1000000: unknown",
		"workflow: unavailable",
		"timing: started=unavailable finished=unavailable duration=unavailable",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("legacy attribution missing %q:\n%s", want, out)
		}
	}
}

// TestStatusDetailRedactsSecrets proves sensitive values are redacted before they
// reach stdout.
func TestStatusDetailRedactsSecrets(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	const secret = "supersecret1234567890"
	t.Setenv("SOP_TEST_TOKEN", secret)
	now := time.Now().UTC()
	attempt := analysisAttempt("T001", "PLAN-9", "failed", now.Add(-time.Minute), now)
	attempt.Reason = "provider rejected token=" + secret
	seedTask(t, dir, &domain.Task{
		ID: "T001", Title: "Sensitive", Status: domain.BLOCKED,
		BlockedReason: domain.NO_PROGRESS,
		BlockedDetail: "retry with " + secret,
		Attempts:      []domain.Attempt{attempt},
		CreatedAt:     now, UpdatedAt: now,
	})

	code, out, errOut := runCLI(t, dir, "status", "--detailed")
	if code != exitOK {
		t.Fatalf("status --detailed code=%d stderr=%s", code, errOut)
	}
	if strings.Contains(out, secret) {
		t.Errorf("detailed status leaked a secret:\n%s", out)
	}
	if !strings.Contains(out, "[redacted]") {
		t.Errorf("detailed status did not mark the redacted value:\n%s", out)
	}
}

// TestStatusDetailedReadOnly proves the detailed view mutates nothing: the same
// task records (status, attempts, attribution) are present before and after.
func TestStatusDetailedReadOnly(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	seedTask(t, dir, &domain.Task{
		ID: "T001", Title: "Read only", Status: domain.LOCAL_DONE,
		Attempts:  []domain.Attempt{analysisAttempt("T001", "PLAN-9", "completed", now.Add(-time.Minute), now)},
		CreatedAt: now, UpdatedAt: now,
	})

	snapshot := func() []*domain.Task {
		st, err := store.Open(statePath(dir))
		if err != nil {
			t.Fatalf("open store: %v", err)
		}
		defer st.Close()
		tasks, err := st.List()
		if err != nil {
			t.Fatalf("list tasks: %v", err)
		}
		return tasks
	}

	before := snapshot()
	if code, _, errOut := runCLI(t, dir, "status", "--detailed"); code != exitOK {
		t.Fatalf("status --detailed code=%d stderr=%s", code, errOut)
	}
	after := snapshot()
	if !reflect.DeepEqual(before, after) {
		t.Errorf("detailed status mutated persisted tasks:\nbefore=%+v\nafter=%+v", before, after)
	}
}

// TestStatusDetailedSerialUnchanged proves a serial task (no analysis attempts)
// renders exactly the previous detailed shape with no orchestration rows.
func TestStatusDetailedSerialUnchanged(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	seedTask(t, dir, &domain.Task{ID: "T001", Title: "Base", Status: domain.LOCAL_DONE, CreatedAt: now, UpdatedAt: now})
	seedTask(t, dir, &domain.Task{
		ID: "T002", Title: "Serial", Status: domain.PLANNED,
		DependencyIDs: []string{"T001"},
		Attempts:      []domain.Attempt{{Number: 1, Status: domain.PLANNED}},
		CreatedAt:     now, UpdatedAt: now,
	})

	code, out, errOut := runCLI(t, dir, "status", "--detailed")
	if code != exitOK {
		t.Fatalf("status --detailed code=%d stderr=%s", code, errOut)
	}
	for _, want := range []string{"depends on: T001", "attempts: 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("detailed status missing the preserved row %q:\n%s", want, out)
		}
	}
	for _, absent := range []string{"analysis attempt", "attempt breakdown", "workflow:"} {
		if strings.Contains(out, absent) {
			t.Errorf("serial detailed status must not render %q:\n%s", absent, out)
		}
	}
}

// seedRunTrace seeds a reportable run directory: a minimal report.json (so the
// report path is taken) and the given trace.json.
func seedRunTrace(t *testing.T, dir, id string, trace runtrace.Trace) {
	t.Helper()
	runDir := filepath.Join(dir, stateDirName, "runs", id)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("mkdir run dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(runDir, "report.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("write report.json: %v", err)
	}
	data, err := json.Marshal(trace)
	if err != nil {
		t.Fatalf("marshal trace: %v", err)
	}
	if err := os.WriteFile(filepath.Join(runDir, runtrace.FileName), data, 0o644); err != nil {
		t.Fatalf("write trace.json: %v", err)
	}
}

// orchestratedTrace is a small persisted orchestration graph.
func orchestratedTrace() runtrace.Trace {
	now := time.Now().UTC()
	return runtrace.Trace{
		SchemaVersion: runtrace.SchemaVersion,
		RunID:         "R1",
		TaskID:        "T001",
		StartedAt:     now.Add(-time.Minute),
		CompletedAt:   now,
		OrchestrationEvents: []runtrace.OrchestrationEvent{
			{Sequence: 1, Kind: runtrace.EventAssignmentCreated, AssignmentID: "A1", TaskID: "T001"},
			{Sequence: 2, Kind: runtrace.EventWorkerSelected, AssignmentID: "A1", WorkerID: "W1", Parents: []string{"assignment:A1"}},
			{Sequence: 3, Kind: runtrace.EventWorkerCompleted, AssignmentID: "A1", WorkerID: "W1"},
			{Sequence: 4, Kind: runtrace.EventResultAccepted, AssignmentID: "A1", WorkerID: "W1", Status: "accepted"},
		},
	}
}

// TestReportRendersOrchestrationGraph proves `sop report` reconstructs and renders
// the orchestration graph from the persisted trace by reusing
// runtrace.ReconstructOrchestrationGraph.
func TestReportRendersOrchestrationGraph(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	seedRunTrace(t, dir, "R1", orchestratedTrace())

	code, out, errOut := runCLI(t, dir, "report", "R1")
	if code != exitOK {
		t.Fatalf("report code=%d stderr=%s", code, errOut)
	}
	for _, want := range []string{
		"Orchestration graph:",
		"Nodes:",
		"Edges:",
		"task:T001",
		"assignment:A1",
		"worker:W1",
		"result:A1",
		"->",
		"[created]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report missing orchestration graph element %q:\n%s", want, out)
		}
	}
}

// TestReportOmitsOrchestrationGraphForSerialRun proves a serial trace (no
// orchestration events) renders no orchestration graph, preserving existing output.
func TestReportOmitsOrchestrationGraphForSerialRun(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	seedRunTrace(t, dir, "R1", runtrace.Trace{
		SchemaVersion: runtrace.SchemaVersion,
		RunID:         "R1",
		StartedAt:     now.Add(-time.Minute),
		CompletedAt:   now,
	})

	code, out, errOut := runCLI(t, dir, "report", "R1")
	if code != exitOK {
		t.Fatalf("report code=%d stderr=%s", code, errOut)
	}
	if !strings.Contains(out, "Trace:") {
		t.Errorf("serial report should still render the trace summary:\n%s", out)
	}
	if strings.Contains(out, "Orchestration graph:") {
		t.Errorf("serial report must not render an orchestration graph:\n%s", out)
	}
}

// seedTraceOnly writes a run directory with trace.json but no report.json, matching
// the opt-in `sop orchestrate` path.
func seedTraceOnly(t *testing.T, dir, id string, trace runtrace.Trace) {
	t.Helper()
	runDir := filepath.Join(dir, stateDirName, "runs", id)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatalf("mkdir run dir: %v", err)
	}
	data, err := json.Marshal(trace)
	if err != nil {
		t.Fatalf("marshal trace: %v", err)
	}
	if err := os.WriteFile(filepath.Join(runDir, runtrace.FileName), data, 0o644); err != nil {
		t.Fatalf("write trace.json: %v", err)
	}
}

// TestReportRendersOrchestrationWithoutReportJSON proves `sop report <id>` reaches
// the orchestration graph for a real `sop orchestrate` run, which persists trace.json
// but no report.json.
func TestReportRendersOrchestrationWithoutReportJSON(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	seedTraceOnly(t, dir, "R1", orchestratedTrace())

	code, out, errOut := runCLI(t, dir, "report", "R1")
	if code != exitOK {
		t.Fatalf("report code=%d stderr=%s", code, errOut)
	}
	for _, want := range []string{"Trace:", "Orchestration graph:", "task:T001", "assignment:A1"} {
		if !strings.Contains(out, want) {
			t.Errorf("orchestration-only report missing %q:\n%s", want, out)
		}
	}
}

// TestReportTraceOnlyWithoutOrchestrationStillErrors proves a trace with no
// orchestration events and no report.json keeps the previous "no report" behavior.
func TestReportTraceOnlyWithoutOrchestrationStillErrors(t *testing.T) {
	dir := t.TempDir()
	initProject(t, dir)
	now := time.Now().UTC()
	seedTraceOnly(t, dir, "R1", runtrace.Trace{
		SchemaVersion: runtrace.SchemaVersion,
		RunID:         "R1",
		StartedAt:     now.Add(-time.Minute),
		CompletedAt:   now,
	})

	code, _, errOut := runCLI(t, dir, "report", "R1")
	if code == exitOK {
		t.Fatalf("report should still error with no report and no orchestration events")
	}
	if !strings.Contains(errOut, "no report for run R1") {
		t.Errorf("unexpected stderr: %s", errOut)
	}
}
