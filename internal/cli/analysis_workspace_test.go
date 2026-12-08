package cli

// MAOP-004B: per-worker composition and workspace binding. These tests use
// synthetic workspaces and agents; no real repository or model is touched.

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/orchestration"
	"github.com/imhttran/agentic-sop/internal/toolharness"
	"github.com/imhttran/agentic-sop/internal/worktreeevidence"
)

type completedAnalysisAgent struct{}

func (completedAnalysisAgent) Generate(context.Context, agent.Request) (agent.Response, error) {
	return agent.Response{Outcome: &agent.Outcome{Status: agent.OutcomeCompleted}}, nil
}

type fakeWorkspaces struct {
	mu         sync.Mutex
	base       string
	created    []string
	removed    []string
	tasks      []*domain.Task
	failRemove bool
	n          int
}

func newFakeWorkspaces(t *testing.T) *fakeWorkspaces {
	t.Helper()
	return &fakeWorkspaces{base: t.TempDir()}
}

func (w *fakeWorkspaces) Create(_ context.Context, task *domain.Task) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.n++
	dir := filepath.Join(w.base, "ws-"+strconv.Itoa(w.n))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	w.created = append(w.created, dir)
	w.tasks = append(w.tasks, task)
	return dir, nil
}

func (w *fakeWorkspaces) Remove(_ context.Context, task *domain.Task) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.failRemove {
		return errors.New("evidence not preserved")
	}
	w.removed = append(w.removed, task.ID)
	return nil
}

func (w *fakeWorkspaces) snapshot() (created, removed []string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.created...), append([]string(nil), w.removed...)
}

func TestAnalysisWorkersUseDistinctWorkingDirectories(t *testing.T) {
	ws := newFakeWorkspaces(t)
	session := newAnalysisWorkspaceSessionWith(nil, ws, 1)
	var mu sync.Mutex
	var roots []string
	var modes []toolharness.RootMode
	var projects []string

	d := deps{
		newAgent: func(string, string, string, string) (agent.Agent, error) {
			t.Fatal("text-only factory used for a filesystem-backed worker")
			return nil, nil
		},
		newWorkerAgent: func(_, _, _, _, root, project string, mode toolharness.RootMode) (agent.Agent, error) {
			mu.Lock()
			roots = append(roots, root)
			modes = append(modes, mode)
			projects = append(projects, project)
			mu.Unlock()
			return completedAnalysisAgent{}, nil
		},
	}
	tasks := []*domain.Task{{ID: "T1", Title: "One"}, {ID: "T2", Title: "Two"}}
	f := &analysisAgentFactory{
		d: d, cfg: config.Config{}, tasks: taskIndex(tasks),
		content: newAnalysisContent(), session: session, needsWorkspace: true,
		projectDir: "/project",
	}

	var wg sync.WaitGroup
	for _, id := range []string{"T1", "T2"} {
		unit := orchestration.WorkUnit{TaskID: id, Capability: agent.Plan}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.New(context.Background(), unit); err != nil {
				t.Errorf("factory.New(%s): %v", id, err)
			}
		}()
	}
	wg.Wait()

	if len(roots) != 2 || roots[0] == roots[1] {
		t.Fatalf("worker roots = %v, want two distinct directories", roots)
	}
	for _, mode := range modes {
		if mode != toolharness.RootReadOnly {
			t.Errorf("worker mode = %q, want %q", mode, toolharness.RootReadOnly)
		}
	}
	for _, project := range projects {
		if project != "/project" {
			t.Errorf("worker project dir = %q, want the original project directory", project)
		}
	}
	created, _ := ws.snapshot()
	if len(created) != 2 {
		t.Fatalf("workspaces created = %v, want 2", created)
	}
	var buf bytes.Buffer
	session.Cleanup(&buf)
	_, removed := ws.snapshot()
	if len(removed) != 2 {
		t.Fatalf("workspaces removed = %v, want 2", removed)
	}
}

func TestAnalysisFactoryFailsClosedWithoutWorkerFactory(t *testing.T) {
	ws := newFakeWorkspaces(t)
	session := newAnalysisWorkspaceSessionWith(nil, ws, 1)
	called := false
	d := deps{newAgent: func(string, string, string, string) (agent.Agent, error) {
		called = true
		return completedAnalysisAgent{}, nil
	}}
	tasks := []*domain.Task{{ID: "T1", Title: "One"}}
	f := &analysisAgentFactory{
		d: d, cfg: config.Config{}, tasks: taskIndex(tasks),
		content: newAnalysisContent(), session: session, needsWorkspace: true,
	}
	if _, err := f.New(context.Background(), orchestration.WorkUnit{TaskID: "T1", Capability: agent.Plan}); err == nil {
		t.Fatal("factory did not fail closed without a root-bound worker factory")
	}
	if called {
		t.Fatal("factory fell back to the shared agent after a construction failure")
	}
}

func TestAnalysisTextOnlyNeedsNoWorkspace(t *testing.T) {
	ws := newFakeWorkspaces(t)
	called := 0
	d := deps{newAgent: func(string, string, string, string) (agent.Agent, error) {
		called++
		return completedAnalysisAgent{}, nil
	}}
	tasks := []*domain.Task{{ID: "T1", Title: "One"}}
	f := &analysisAgentFactory{
		d: d, cfg: config.Config{}, tasks: taskIndex(tasks),
		content: newAnalysisContent(), session: nil, needsWorkspace: false,
	}
	if _, err := f.New(context.Background(), orchestration.WorkUnit{TaskID: "T1", Capability: agent.Plan}); err != nil {
		t.Fatalf("text-only factory.New: %v", err)
	}
	if called != 1 {
		t.Fatalf("text-only agent factory called %d times, want 1", called)
	}
	if created, _ := ws.snapshot(); len(created) != 0 {
		t.Fatalf("text-only worker provisioned workspaces: %v", created)
	}
}

func TestAnalysisWorkspaceRemovalFailureIsPreserved(t *testing.T) {
	ws := newFakeWorkspaces(t)
	ws.failRemove = true
	session := newAnalysisWorkspaceSessionWith(nil, ws, 1)
	if _, err := session.Create(context.Background(), &domain.Task{ID: "T1", Title: "One"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	var buf bytes.Buffer
	session.Cleanup(&buf)
	if !strings.Contains(buf.String(), "preserved") {
		t.Fatalf("cleanup did not report the preserved workspace: %q", buf.String())
	}
}

func TestAnalysisWorkerUsesFilesystem(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.Config
		want bool
	}{
		{"tool ollama", config.Config{Agent: config.Agent{Harness: agent.HarnessTool, Provider: agent.ProviderOllama}}, true},
		{"command provider", config.Config{Agent: config.Agent{Harness: agent.HarnessTool, Provider: agent.ProviderCommand}}, false},
		{"openai-compatible", config.Config{Agent: config.Agent{Harness: agent.HarnessTool, Provider: agent.ProviderOpenAICompatible}}, false},
	}
	for _, tc := range cases {
		got, err := analysisWorkerUsesFilesystem(tc.cfg)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: usesFilesystem = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestAnalysisWorkspaceSyntheticIdentityIsASCII(t *testing.T) {
	ws := newFakeWorkspaces(t)
	session := newAnalysisWorkspaceSessionWith(nil, ws, 1)
	if _, err := session.Create(context.Background(), &domain.Task{ID: "T1", Title: "\u5206\u6790"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if len(ws.tasks) != 1 {
		t.Fatalf("tasks = %d, want 1", len(ws.tasks))
	}
	got := ws.tasks[0]
	if got.Title != "analysis" {
		t.Errorf("synthetic title = %q, want a fixed ASCII title", got.Title)
	}
	for _, r := range got.ID {
		if r > 127 {
			t.Fatalf("synthetic id %q is not ASCII", got.ID)
		}
	}
}

func TestAnalysisCleanupRecordsEvidenceFailureSeparately(t *testing.T) {
	ws := newFakeWorkspaces(t)
	session := newAnalysisWorkspaceSessionWith(nil, ws, 1)
	session.projectDir = t.TempDir()
	dir, err := session.Create(context.Background(), &domain.Task{ID: "T1", Title: "One"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// Give the workspace lifecycle evidence, then plant a mismatched archive so
	// preservation fails. The workspace must be preserved.
	if err := os.MkdirAll(filepath.Join(dir, ".agent-sdlc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".agent-sdlc", "state.db"), []byte("state"), 0o600); err != nil {
		t.Fatal(err)
	}
	archiveRoot := filepath.Join(session.projectDir, stateDirName, "archive", "worktree-evidence")
	identity, err := worktreeevidence.Identity(dir)
	if err != nil {
		t.Fatalf("identity: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(archiveRoot, identity), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(archiveRoot, identity, "state.db"), []byte("different"), 0o600); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	errs := session.Cleanup(&buf)
	if errs["T1"] == nil {
		t.Fatalf("no evidence error recorded: %v", errs)
	}
	if !strings.Contains(buf.String(), "evidence") {
		t.Fatalf("cleanup did not report the evidence failure: %q", buf.String())
	}
	if _, statErr := os.Stat(dir); statErr != nil {
		t.Fatalf("workspace with unpreserved evidence was removed: %v", statErr)
	}
	if _, removed := ws.snapshot(); len(removed) != 0 {
		t.Fatalf("workspace was removed despite an evidence failure: %v", removed)
	}
}

func TestAnalysisOutcomeUnknownIsNeverSuccess(t *testing.T) {
	outcome, code := analysisOutcome(orchestration.AssignmentOutcome{}, false)
	if outcome != "unknown" || code != "missing_outcome" {
		t.Fatalf("missing outcome = %q/%q, want unknown/missing_outcome", outcome, code)
	}
	outcome, _ = analysisOutcome(orchestration.AssignmentOutcome{
		Result: orchestration.WorkResult{Status: agent.OutcomeStatus("bogus")},
	}, true)
	if outcome != "unknown" {
		t.Fatalf("unknown status = %q, want unknown (never success)", outcome)
	}
}

func TestAnalysisWorkspaceMarkerDoesNotDirtyWorktree(t *testing.T) {
	dir := t.TempDir()
	gitInitCommit(t, dir)
	session := newAnalysisWorkspaceSession(dir, 1)
	workspace, err := session.Create(context.Background(), &domain.Task{ID: "T1", Title: "One"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	var buf bytes.Buffer
	if errs := session.Cleanup(&buf); len(errs) != 0 {
		t.Fatalf("cleanup errors = %v; a marker must not dirty the worktree: %s", errs, buf.String())
	}
	if _, statErr := os.Stat(workspace); !os.IsNotExist(statErr) {
		t.Fatalf("worktree was not removed: %v", statErr)
	}
}
