package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/executionlease"
	"github.com/imhttran/agentic-sop/internal/orchestration"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/runtrace"
	"github.com/imhttran/agentic-sop/internal/taskfile"
)

// orchestrateAgent is a deterministic in-process worker used by the MAOP-001
// tests. It never calls a provider.
type orchestrateAgent struct {
	before func(context.Context)
	err    error
}

func (a *orchestrateAgent) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	if a.before != nil {
		a.before(ctx)
	}
	if a.err != nil {
		return agent.Response{}, a.err
	}
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeCompleted, Summary: "done"}}, nil
}

func writeOrchestrateConfig(t *testing.T, dir, extra string) {
	t.Helper()
	writeFile(t, dir, "TASK.md", runTaskFile)
	writeConfig(t, dir, "project:\n  name: x\norchestration:\n  enabled: true\n"+extra)
	gitInitCommit(t, dir)
}

func orchestrateRunDirs(t *testing.T, dir, taskID string) []string {
	t.Helper()
	root := filepath.Join(dir, config.DirName, "runs")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read runs: %v", err)
	}
	prefix := taskID + "-orchestrate-"
	var out []string
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
			out = append(out, filepath.Join(root, entry.Name()))
		}
	}
	return out
}

func readOrchestrateTrace(t *testing.T, runDir string) runtrace.Trace {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(runDir, runtrace.FileName))
	if err != nil {
		t.Fatalf("read trace: %v", err)
	}
	var tr runtrace.Trace
	if err := json.Unmarshal(data, &tr); err != nil {
		t.Fatalf("decode trace: %v", err)
	}
	return tr
}

func TestOrchestrateAcquiresAndReleasesExecutionLease(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "execution:\n  lease: required\n")
	leasePath := filepath.Join(dir, config.DirName, executionlease.FileName)

	var sawLease bool
	a := &orchestrateAgent{before: func(context.Context) {
		_, err := os.Stat(leasePath)
		sawLease = err == nil
	}}
	code, stdout, stderr := runInjectedCLI(t, dir, "  \n", a, "orchestrate", "TASK.md")
	if code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	if !sawLease {
		t.Fatal("the orchestration agent ran without the execution lease")
	}
	if _, err := os.Stat(leasePath); !os.IsNotExist(err) {
		t.Fatalf("lease still present after orchestrate: %v", err)
	}
	if !strings.Contains(stdout, "Execution: analysis only, N=1") {
		t.Errorf("stdout missing the analysis-only limit: %q", stdout)
	}
}

func TestOrchestrateRefusesWhileExecutionLeaseHeld(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "execution:\n  lease: required\n")
	holder, err := executionlease.Acquire(dir, executionlease.Owner{
		Kind:   executionlease.KindRun,
		TaskID: "OTHER",
	})
	if err != nil {
		t.Fatalf("acquire holder: %v", err)
	}
	defer holder.Release()

	called := false
	a := &orchestrateAgent{before: func(context.Context) { called = true }}
	code, _, stderr := runInjectedCLI(t, dir, "  \n", a, "orchestrate", "TASK.md")
	if code != exitError {
		t.Fatalf("code=%d, want refusal", code)
	}
	if called {
		t.Fatal("the agent ran while another execution held the lease")
	}
	if !strings.Contains(stderr, "project is executing") {
		t.Errorf("stderr = %q, want the existing BusyError text", stderr)
	}
}

func TestOrchestrateWritesRunAndTraceOnFailure(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "")
	a := &orchestrateAgent{err: errors.New("worker failed")}

	// A worker failure is a claim-level outcome, not a lifecycle verdict: the
	// command still reports the evidence and keeps the existing non-authoritative
	// exit semantics. The durable run and trace must record the failure explicitly.
	code, stdout, stderr := runInjectedCLI(t, dir, "  \n", a, "orchestrate", "TASK.md")
	if code != exitOK {
		t.Fatalf("code=%d, want existing claim-success semantics; stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "errored=1") {
		t.Errorf("stdout = %q, want the errored claim count", stdout)
	}
	runs := orchestrateRunDirs(t, dir, "T001")
	if len(runs) != 1 {
		t.Fatalf("orchestrate run dirs = %v, want one", runs)
	}
	if _, err := os.Stat(filepath.Join(runs[0], "state.json")); err != nil {
		t.Fatalf("state.json missing: %v", err)
	}
	tr := readOrchestrateTrace(t, runs[0])
	if tr.SchemaVersion != runtrace.SchemaVersion {
		t.Errorf("schema version = %d, want %d", tr.SchemaVersion, runtrace.SchemaVersion)
	}
	if tr.TaskID != "T001" {
		t.Errorf("task id = %q, want T001", tr.TaskID)
	}
	if tr.Termination.Disposition != "FAILED" {
		t.Errorf("termination disposition = %q, want FAILED", tr.Termination.Disposition)
	}
	if tr.IterationsTruncated {
		t.Error("a short failed run must not be marked truncated")
	}
}

func TestOrchestrateWritesRunAndTraceOnSetupFailure(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "")

	code, _, stderr := runInjectedCLI(t, dir, "  \n", nil, "orchestrate", "TASK.md")
	if code != exitError {
		t.Fatalf("code=%d, want setup failure; stderr=%s", code, stderr)
	}
	runs := orchestrateRunDirs(t, dir, "T001")
	if len(runs) != 1 {
		t.Fatalf("orchestrate run dirs = %v, want one", runs)
	}
	tr := readOrchestrateTrace(t, runs[0])
	if tr.Termination.Disposition != "FAILED" {
		t.Errorf("termination disposition = %q, want FAILED", tr.Termination.Disposition)
	}
}

func TestOrchestrateAttributesTokenUsage(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "")
	t.Setenv(perf.EnvMaxTotalTokens, "100")

	a := &orchestrateAgent{}
	a.before = func(ctx context.Context) {
		perf.AddUsage(ctx, "test-model", 1, 1)
		if err := perf.CheckTokenBudget(ctx); err != nil {
			a.err = err
		}
	}
	code, _, stderr := runInjectedCLI(t, dir, "  \n", a, "orchestrate", "TASK.md")
	if code != exitOK {
		t.Fatalf("code=%d, want usage-backed success; stderr=%s", code, stderr)
	}
	if a.err != nil {
		t.Fatalf("token budget was not enforceable from the orchestration context: %v", a.err)
	}
}

func TestOrchestrateRunIdentityIsUniqueAndPreservesPriorAttempts(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "")

	prior := filepath.Join(dir, config.DirName, "runs", "T001", "attempts")
	if err := os.MkdirAll(prior, 0o755); err != nil {
		t.Fatalf("create prior attempts: %v", err)
	}
	writeFile(t, prior, "keep.txt", "keep")

	for i := 0; i < 2; i++ {
		code, _, stderr := runInjectedCLI(t, dir, "  \n", &orchestrateAgent{}, "orchestrate", "TASK.md")
		if code != exitOK {
			t.Fatalf("run %d: code=%d stderr=%s", i, code, stderr)
		}
		time.Sleep(time.Millisecond)
	}

	runs := orchestrateRunDirs(t, dir, "T001")
	if len(runs) != 2 {
		t.Fatalf("orchestrate run dirs = %v, want two distinct runs", runs)
	}
	if runs[0] == runs[1] {
		t.Fatal("orchestrate reused a run directory")
	}
	if _, err := os.Stat(filepath.Join(prior, "keep.txt")); err != nil {
		t.Fatalf("a prior task run's attempts were overwritten: %v", err)
	}
}

func TestOrchestratePrintRedactsKnownSecrets(t *testing.T) {
	spec := &taskfile.Spec{ID: "api_key=sk-live-123"} //gitleaks:allow: synthetic redaction fixture, not a credential
	var b strings.Builder
	printOrchestrationEvidence(&b, spec, "run-1", orchestration.OrchestrateEvidence{})
	out := b.String()
	if strings.Contains(out, "sk-live-123") {
		t.Fatalf("stdout leaked a known secret shape: %q", out)
	}
	if !strings.Contains(strings.ToLower(out), "api_key=[redacted]") {
		t.Fatalf("stdout did not apply the existing redaction: %q", out)
	}
}

func TestOrchestrateReleasesLeaseOnCancellation(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "execution:\n  lease: required\n")
	leasePath := filepath.Join(dir, config.DirName, executionlease.FileName)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	d := deps{
		getwd: func() (string, error) { return dir, nil },
		newAgent: func(string, string, string, string) (agent.Agent, error) {
			return &orchestrateAgent{}, nil
		},
	}
	var stdout, stderr bytes.Buffer
	code := runOrchestrateContext(ctx, []string{"TASK.md"}, &stdout, &stderr, d)
	if code != exitOK {
		t.Fatalf("code=%d, want the existing cancellation-claim semantics; stderr=%s", code, stderr.String())
	}
	if _, err := os.Stat(leasePath); !os.IsNotExist(err) {
		t.Fatalf("lease still present after cancellation: %v", err)
	}
	runs := orchestrateRunDirs(t, dir, "T001")
	if len(runs) != 1 {
		t.Fatalf("orchestrate run dirs = %v, want one", runs)
	}
	tr := readOrchestrateTrace(t, runs[0])
	if tr.Termination.Disposition != "FAILED" {
		t.Errorf("termination disposition = %q, want FAILED", tr.Termination.Disposition)
	}
}

func TestOrchestrateRedactsActivityTitle(t *testing.T) {
	dir := t.TempDir()
	writeOrchestrateConfig(t, dir, "")
	writeFile(t, dir, "TASK.md", "# T001 --- api_key=sk-live-123 widget\n\n## Objective\n\nDo the thing.\n") //gitleaks:allow: synthetic redaction fixture, not a credential

	code, _, stderr := runInjectedCLI(t, dir, "  \n", &orchestrateAgent{}, "orchestrate", "TASK.md")
	if code != exitOK {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
	runs := orchestrateRunDirs(t, dir, "T001")
	if len(runs) != 1 {
		t.Fatalf("orchestrate run dirs = %v, want one", runs)
	}
	tr := readOrchestrateTrace(t, runs[0])
	data, err := json.Marshal(tr)
	if err != nil {
		t.Fatalf("marshal trace: %v", err)
	}
	if strings.Contains(string(data), "sk-live-123") {
		t.Fatalf("trace leaked a known secret shape from the task title: %s", data)
	}
}
