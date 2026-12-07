package cli

// MAOP-004B: worker composition and workspace binding for concurrent analysis.
//
// Each concurrent filesystem-backed analysis worker gets its own agent, harness,
// undo registry, cancellation context, and working directory. The working
// directory is a distinct Git worktree provisioned through the existing
// parallel.GitWorkspaces, and the worker agent is constructed with the enforced
// RootReadOnly primary profile (MAOP-004A). Text-only providers never open a
// working directory, so they need no workspace.
//
// The factory fails closed: if a bound worker cannot be constructed, the unit
// yields an explicit FailureNoAgent and there is no fallback to a shared writable
// agent or the primary checkout.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/git"
	"github.com/imhttran/agentic-sop/internal/orchestration"
	"github.com/imhttran/agentic-sop/internal/parallel"
	"github.com/imhttran/agentic-sop/internal/toolharness"
)

// analysisContent collects per-unit analysis text across per-worker adapters. It
// is safe for concurrent workers.
type analysisContent struct {
	mu  sync.Mutex
	out map[string]string
}

func newAnalysisContent() *analysisContent {
	return &analysisContent{out: map[string]string{}}
}

func (c *analysisContent) set(taskID, text string) {
	if c == nil || taskID == "" || text == "" {
		return
	}
	c.mu.Lock()
	c.out[taskID] = text
	c.mu.Unlock()
}

func (c *analysisContent) contents() map[string]string {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]string, len(c.out))
	for k, v := range c.out {
		out[k] = v
	}
	return out
}

// analysisAgentFactory builds one bound worker agent per assignment. It is the
// per-worker seam the coordinator calls through orchestration.AgentFactory.
type analysisAgentFactory struct {
	d              deps
	cfg            config.Config
	tasks          map[string]*domain.Task
	content        *analysisContent
	session        *analysisWorkspaceSession
	needsWorkspace bool
	projectDir     string
}

func (f *analysisAgentFactory) New(ctx context.Context, unit orchestration.WorkUnit) (agent.Agent, error) {
	task, ok := f.tasks[unit.TaskID]
	if !ok {
		return nil, fmt.Errorf("analysis worker: unknown task %q", unit.TaskID)
	}

	harness, provider, model, class := f.cfg.Agent.Harness, f.cfg.Agent.Provider, f.cfg.Agent.Model, f.cfg.Agent.Class

	if f.needsWorkspace {
		if f.session == nil {
			return nil, errors.New("analysis worker: no workspace session configured")
		}
		dir, err := f.session.Create(ctx, task)
		if err != nil {
			return nil, err
		}
		if f.d.newWorkerAgent == nil {
			// Fail closed: never fall back to a shared, writable agent or the
			// primary checkout when the bound worker cannot be built.
			return nil, errors.New("analysis worker: no root-bound agent factory configured")
		}
		a, err := f.d.newWorkerAgent(harness, provider, model, class, dir, f.projectDir, toolharness.RootReadOnly)
		if err != nil {
			return nil, err
		}
		return f.bind(a, task)
	}

	// Text-only provider: no filesystem access, so no workspace is needed. A
	// fresh agent is still constructed per worker.
	if f.d.newAgent == nil {
		return nil, errors.New("analysis worker: no agent factory configured")
	}
	a, err := f.d.newAgent(harness, provider, model, class)
	if err != nil {
		return nil, err
	}
	return f.bind(a, task)
}

func (f *analysisAgentFactory) bind(a agent.Agent, task *domain.Task) (agent.Agent, error) {
	if a == nil {
		return nil, fmt.Errorf("analysis worker: agent factory returned no agent for %s", task.ID)
	}
	return newAnalysisResponseAdapter(a, []*domain.Task{task}, f.content), nil
}

// analysisWorkerUsesFilesystem reports whether the effective agent opens a
// working directory. Only the tool harness with the native Ollama transport or an
// enabled oMLX tool loop does; every other provider is text-only.
func analysisWorkerUsesFilesystem(cfg config.Config) (bool, error) {
	h, _ := agent.EffectiveHarness(cfg.Agent.Harness)
	if h != agent.HarnessTool {
		return false, nil
	}
	p, _ := agent.EffectiveProvider(cfg.Agent.Provider)
	switch p {
	case agent.ProviderOllama:
		return true, nil
	case agent.ProviderMLX:
		return agent.MLXToolLoopEnabled()
	default:
		return false, nil
	}
}

// analysisWorkspaceSession provisions distinct, ephemeral analysis worktrees and
// removes them after the wave. Removal is evidence-preserving: a worktree whose
// evidence cannot be verified is preserved, never force-removed, and the error is
// reported without changing the analysis outcome.
type analysisWorkspaceSession struct {
	repo    *git.Adapter
	spaces  parallel.Workspaces
	wave    int
	nonce   string
	mu      sync.Mutex
	seq     int
	created []*domain.Task
}

func newAnalysisWorkspaceSession(dir string, wave int) *analysisWorkspaceSession {
	repo := git.New(dir)
	root := filepath.Join(dir, stateDirName, "worktrees", "analysis")
	return newAnalysisWorkspaceSessionWith(repo, parallel.NewGitWorkspaces(repo, root), wave)
}

func newAnalysisWorkspaceSessionWith(repo *git.Adapter, spaces parallel.Workspaces, wave int) *analysisWorkspaceSession {
	return &analysisWorkspaceSession{
		repo:   repo,
		spaces: spaces,
		wave:   wave,
		nonce:  strconv.FormatInt(time.Now().UnixNano(), 10),
	}
}

// Create provisions a distinct worktree for task. The synthetic identity is
// unique per wave and session, so a re-run never collides with a leftover branch
// or directory. The real task identity is unaffected: attempt attribution still
// records the task's own ID.
func (s *analysisWorkspaceSession) Create(ctx context.Context, task *domain.Task) (string, error) {
	// The workspace identity is synthetic and ASCII-only, so a task title with no
	// sluggable characters (for example "分析") cannot make branch creation fail.
	// The real task identity is recorded by attempt attribution, not by this path.
	s.mu.Lock()
	s.seq++
	seq := s.seq
	s.mu.Unlock()
	synthetic := &domain.Task{
		ID:    "analysis-" + s.nonce + "-" + strconv.Itoa(s.wave) + "-" + strconv.Itoa(seq),
		Title: "analysis",
	}
	dir, err := s.spaces.Create(ctx, synthetic)
	if err != nil {
		return "", fmt.Errorf("analysis workspace for %s: %w", task.ID, err)
	}
	s.mu.Lock()
	s.created = append(s.created, synthetic)
	s.mu.Unlock()
	return dir, nil
}

// Cleanup removes every workspace it created. It uses a fresh bounded context so
// a cancelled or expired run context cannot prevent cleanup. A failed removal is
// reported and the worktree is preserved.
func (s *analysisWorkspaceSession) Cleanup(stderr io.Writer) {
	if s == nil {
		return
	}
	s.mu.Lock()
	created := append([]*domain.Task(nil), s.created...)
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for _, task := range created {
		if err := s.spaces.Remove(ctx, task); err != nil {
			fmt.Fprintf(stderr, "run: analysis workspace %s preserved: %v\n", task.ID, err)
			continue
		}
		if s.repo == nil {
			continue
		}
		branch, err := git.TaskBranchName(task.ID, task.Title)
		if err != nil {
			continue
		}
		if err := s.repo.DeleteBranch(ctx, branch); err != nil {
			fmt.Fprintf(stderr, "run: analysis workspace branch %s not removed: %v\n", branch, err)
		}
	}
}

// taskIndex maps task IDs to their tasks for the per-worker factory.
func taskIndex(tasks []*domain.Task) map[string]*domain.Task {
	m := make(map[string]*domain.Task, len(tasks))
	for _, t := range tasks {
		m[t.ID] = t
	}
	return m
}
