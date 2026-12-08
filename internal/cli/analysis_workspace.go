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
	"os"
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
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/toolharness"
	"github.com/imhttran/agentic-sop/internal/worktreeevidence"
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
	runUsage       *perf.Usage
	usageMu        sync.Mutex
	usageByTask    map[string]*perf.Usage
	timingMu       sync.Mutex
	timingByTask   map[string]workerTiming
}

// workerTiming is one worker's own execution window, distinct from the wave
// duration.
type workerTiming struct {
	started  time.Time
	finished time.Time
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
	// Capture this worker's token usage separately from every other worker. The
	// coordinator context carries no shared usage collector, so summing these
	// snapshots cannot double-count a call.
	// A child collector forwards into the run-level aggregate, so replacing the
	// context value preserves token-budget enforcement while keeping attribution.
	usage := perf.NewChildUsage(f.runUsage)
	f.usageMu.Lock()
	if f.usageByTask == nil {
		f.usageByTask = map[string]*perf.Usage{}
	}
	f.usageByTask[task.ID] = usage
	f.usageMu.Unlock()
	f.timingMu.Lock()
	if f.timingByTask == nil {
		f.timingByTask = map[string]workerTiming{}
	}
	f.timingMu.Unlock()
	return newAnalysisResponseAdapter(&usageCapturingAgent{factory: f, taskID: task.ID, inner: a, usage: usage}, []*domain.Task{task}, f.content), nil
}

// usageCapturingAgent injects a per-worker usage collector into the agent's
// context, so one worker's reported tokens stay attributable to that worker.
type usageCapturingAgent struct {
	factory *analysisAgentFactory
	taskID  string
	inner   agent.Agent
	usage   *perf.Usage
}

func (a *usageCapturingAgent) Generate(ctx context.Context, req agent.Request) (agent.Response, error) {
	started := time.Now().UTC()
	resp, err := a.inner.Generate(perf.WithUsage(ctx, a.usage), req)
	finished := time.Now().UTC()
	if a.factory != nil {
		a.factory.timingMu.Lock()
		a.factory.timingByTask[a.taskID] = workerTiming{started: started, finished: finished}
		a.factory.timingMu.Unlock()
	}
	return resp, err
}

// Timings returns each worker's own execution window.
func (f *analysisAgentFactory) Timings() map[string]workerTiming {
	f.timingMu.Lock()
	defer f.timingMu.Unlock()
	out := make(map[string]workerTiming, len(f.timingByTask))
	for id, t := range f.timingByTask {
		out[id] = t
	}
	return out
}

// UsageByTask returns each worker's reported usage by model. An absent entry means
// the worker reported no usage (unavailable), which is distinct from a measured
// zero.
func (f *analysisAgentFactory) UsageByTask() map[string]map[string]perf.Tokens {
	f.usageMu.Lock()
	defer f.usageMu.Unlock()
	out := make(map[string]map[string]perf.Tokens, len(f.usageByTask))
	for id, u := range f.usageByTask {
		if snap := u.Snapshot(); len(snap) > 0 {
			out[id] = snap
		}
	}
	return out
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
	repo       *git.Adapter
	spaces     parallel.Workspaces
	projectDir string
	wave       int
	nonce      string
	mu         sync.Mutex
	seq        int
	created    []analysisWorkspace
}

// analysisWorkspace records one provisioned analysis workspace, its synthetic
// task (used for branch cleanup), and the real task it analyzes.
type analysisWorkspace struct {
	task   *domain.Task // synthetic, stable branch identity
	realID string
	dir    string
}

func newAnalysisWorkspaceSession(dir string, wave int) *analysisWorkspaceSession {
	repo := git.New(dir)
	root := filepath.Join(dir, stateDirName, "worktrees", "analysis")
	session := newAnalysisWorkspaceSessionWith(repo, parallel.NewGitWorkspaces(repo, root), wave)
	session.projectDir = dir
	return session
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
	s.created = append(s.created, analysisWorkspace{task: synthetic, realID: task.ID, dir: dir})
	s.mu.Unlock()
	// Record the per-work-unit archive identity before the worker runs. SOP state
	// is protected from model writes, so the identity is stable for the removal
	// guard and is unique per attempt (repeated attempts cannot collide).
	if err := worktreeevidence.WriteWorkUnitIdentity(dir, synthetic.ID); err != nil {
		return "", fmt.Errorf("analysis workspace identity for %s: %w", task.ID, err)
	}
	return dir, nil
}

// Worktrees returns the real task id to workspace directory map for attempt
// attribution. Text-only workers have no entry.
func (s *analysisWorkspaceSession) Worktrees() map[string]string {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]string, len(s.created))
	for _, w := range s.created {
		out[w.realID] = w.dir
	}
	return out
}

// Cleanup removes every workspace it created. It uses a fresh bounded context so
// a cancelled or expired run context cannot prevent cleanup. Removal preserves
// evidence first (the git adapter refuses otherwise), is idempotent, and deletes
// only the synthetic worker branch after the worktree is gone. A failed removal
// or an evidence-preservation failure is returned per task and the workspace is
// preserved; it never changes the analysis outcome.
func (s *analysisWorkspaceSession) Cleanup(stderr io.Writer) map[string]error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	created := append([]analysisWorkspace(nil), s.created...)
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	errs := map[string]error{}
	for _, w := range created {
		if _, statErr := os.Stat(w.dir); os.IsNotExist(statErr) {
			// Idempotent: the worktree is already gone; only the synthetic branch may
			// remain. Do not treat this as an error.
			s.deleteSyntheticBranch(ctx, w.task, stderr)
			continue
		}
		// Preserve any lifecycle evidence first; the git adapter verifies the archive
		// before removal. The archive identity is the per-work-unit identity recorded
		// in the worktree, so repeated attempts cannot collide.
		if s.projectDir != "" {
			archiveRoot := filepath.Join(s.projectDir, stateDirName, "archive", worktreeevidence.ArchiveDirName)
			if _, err := worktreeevidence.Preserve(w.dir, archiveRoot); err != nil {
				msg := fmt.Errorf("analysis workspace %s evidence: %w", w.dir, err)
				errs[w.realID] = msg
				fmt.Fprintf(stderr, "run: %v\n", msg)
				continue
			}
		}
		if err := s.spaces.Remove(ctx, w.task); err != nil {
			msg := fmt.Errorf("analysis workspace %s preserved: %w", w.dir, err)
			errs[w.realID] = msg
			fmt.Fprintf(stderr, "run: %v\n", msg)
			continue
		}
		s.deleteSyntheticBranch(ctx, w.task, stderr)
	}
	return errs
}

// deleteSyntheticBranch removes only the provably worker-owned synthetic branch.
// It is best-effort: a failed delete leaves the branch and is reported.
func (s *analysisWorkspaceSession) deleteSyntheticBranch(ctx context.Context, task *domain.Task, stderr io.Writer) {
	if s.repo == nil {
		return
	}
	branch, err := git.TaskBranchName(task.ID, task.Title)
	if err != nil {
		return
	}
	if err := s.repo.DeleteBranch(ctx, branch); err != nil {
		fmt.Fprintf(stderr, "run: analysis workspace branch %s not removed: %v\n", branch, err)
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
