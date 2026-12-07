package cli

// MAOP-004C: serial mutating worker execution with park-and-report.
//
// When orchestration.mutating_worktrees is enabled, the existing lifecycle
// driver runs one mutating task at a time in a dedicated worktree, records a
// claim, and parks the run at the existing WAITING_FOR_HUMAN boundary. The
// worktree is preserved; the task is never completed from a claim. After the
// operator integrates the work manually and approves the request, the ordinary
// lifecycle verifies the integrated repository state before completion.
//
// The executor implements the existing parallel.Executor contract. It performs
// no lifecycle transition and holds no store handle.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	sopctx "github.com/imhttran/agentic-sop/internal/context"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/failure"
	"github.com/imhttran/agentic-sop/internal/git"
	"github.com/imhttran/agentic-sop/internal/parallel"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/prompt"
	runpkg "github.com/imhttran/agentic-sop/internal/run"
	"github.com/imhttran/agentic-sop/internal/taskfile"
	"github.com/imhttran/agentic-sop/internal/testrunner"
	"github.com/imhttran/agentic-sop/internal/toolharness"
	"github.com/imhttran/agentic-sop/internal/worktreeevidence"
)

const (
	// parkedMutatingWorkerPrefix marks an approval request raised by the
	// park-and-report mode, so the driver can tell an approved park from any other
	// approval and run the ordinary lifecycle against the integrated state.
	parkedMutatingWorkerPrefix = "PARKED_MUTATING_WORKER:"
	// workerAttemptBase reserves a namespace for mutating worker attempts, so they
	// never collide with lifecycle attempts (low numbers) or analysis attempts
	// (analysisAttemptBase..workerAttemptBase-1).
	workerAttemptBase = 2_000_000
)

// workerClaim is the typed result of one mutating worker. It is a claim, never a
// lifecycle outcome.
type workerClaim struct {
	Outcome           string
	FailureCode       string
	ChangedFiles      []string
	ValidationPassed  bool
	ValidationSummary string
	Evidence          []string
	StartedAt         time.Time
	FinishedAt        time.Time
}

// mutatingWorker runs one mutating task in dir and exposes its claim. Execute
// matches the existing internal/parallel.Executor contract.
type mutatingWorker interface {
	Execute(ctx context.Context, task *domain.Task, dir string) error
	Claim() workerClaim
}

// mutatingWorkerExecutor is the concrete worker. It builds a per-worker agent
// bound to the worktree (MAOP-004B composition), runs the implementation, and
// validates in the worktree. It performs no lifecycle transition.
type mutatingWorkerExecutor struct {
	cfg        config.Config
	d          deps
	projectDir string
	claim      workerClaim
}

var _ parallel.Executor = (*mutatingWorkerExecutor)(nil)

func (e *mutatingWorkerExecutor) Claim() workerClaim { return e.claim }

func (e *mutatingWorkerExecutor) Execute(ctx context.Context, task *domain.Task, dir string) error {
	e.claim = workerClaim{Outcome: "unknown", StartedAt: time.Now().UTC()}
	finish := func() { e.claim.FinishedAt = time.Now().UTC() }

	if e.d.newWorkerAgent == nil {
		e.claim.FailureCode = "agent_construction"
		finish()
		return errors.New("mutating worker: no root-bound agent factory configured")
	}
	workerAgent, err := e.d.newWorkerAgent(
		e.cfg.Agent.Harness, e.cfg.Agent.Provider, e.cfg.Agent.Model, e.cfg.Agent.Class,
		dir, e.projectDir, toolharness.RootReadWrite,
	)
	if err != nil {
		e.claim.FailureCode = "agent_construction"
		finish()
		return err
	}

	spec := specFromTask(task)
	input := spec.Render()
	// Include the already-verified required-retrieval evidence carried on the deps.
	// It is rendered through the same protected prompt context path the ordinary
	// implementation uses, so untrusted document text stays delimited and marked.
	if evidence := workerEvidenceInput(e.cfg, e.d); evidence != "" {
		input += "\n\n" + evidence
	}
	resp, err := workerAgent.Generate(ctx, agent.Request{
		Capability:         agent.Implement,
		AcceptanceCriteria: spec.AcceptanceCriteria,
		ValidationCommands: completionValidationCommands(e.cfg),
		Task:               spec.Render(),
		Input:              input,
		OutputRequirements: "Implement the task in the isolated workspace and summarize the changes.",
	})
	e.claim.ChangedFiles = append([]string(nil), resp.ChangedFiles...)
	if err != nil {
		e.claim.Outcome = cancelledOrFailed(ctx)
		e.claim.FailureCode = "agent_error"
		finish()
		return err
	}
	if resp.Outcome == nil || resp.Outcome.Status != agent.OutcomeCompleted {
		e.claim.Outcome = outcomeLabel(resp.Outcome)
		e.claim.FailureCode = "not_completed"
		finish()
		return fmt.Errorf("mutating worker did not complete: %s", e.claim.Outcome)
	}

	// Worker-local verification runs in the worktree, the state the worker
	// actually produced. It is a claim signal; the authoritative verification runs
	// against the integrated repository after operator approval.
	rec := perf.NewRecorder(task.ID)
	suite := timedValidation(ctx, dir, e.cfg.Validation, rec)
	e.claim.ValidationPassed = suitePassed(suite)
	e.claim.ValidationSummary = verificationDetail(suite)
	e.claim.Evidence = append(e.claim.Evidence, "validation:"+e.claim.ValidationSummary)
	if !e.claim.ValidationPassed {
		e.claim.Outcome = "failed"
		e.claim.FailureCode = "validation_failed"
		finish()
		return errors.New("mutating worker validation failed")
	}

	e.claim.Outcome = "completed"
	finish()
	return nil
}

func cancelledOrFailed(ctx context.Context) string {
	if ctx.Err() != nil || errors.Is(ctx.Err(), context.Canceled) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "cancelled"
	}
	return "failed"
}

func outcomeLabel(o *agent.Outcome) string {
	if o == nil {
		return "unknown"
	}
	switch o.Status {
	case agent.OutcomeCompleted:
		return "completed"
	case agent.OutcomeNeedsHuman:
		return "needs_human"
	case agent.OutcomeFailed:
		return "failed"
	default:
		return "unknown"
	}
}

func suitePassed(suite testrunner.SuiteResult) bool {
	for _, r := range suite.Results {
		if r.Status != testrunner.Pass {
			return false
		}
	}
	return true
}

// createMutatingWorkspace provisions a dedicated worktree for one mutating task.
// The branch/worktree identity is synthetic and unique, so it never collides with
// a task branch or a leftover workspace. The worktree is never removed here: an
// unresolved claim preserves its work product.
func createMutatingWorkspace(ctx context.Context, projectDir string, task *domain.Task) (string, error) {
	repo := git.New(projectDir)
	root := filepath.Join(projectDir, stateDirName, "worktrees", "mutating")
	spaces := parallel.NewGitWorkspaces(repo, root)
	synthetic := &domain.Task{
		ID:    "mutating-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		Title: "mutating",
	}
	dir, err := spaces.Create(ctx, synthetic)
	if err != nil {
		return "", err
	}
	// Record the per-work-unit archive identity before the worker runs. It is
	// unique per attempt and stable for the removal guard.
	if err := worktreeevidence.WriteWorkUnitIdentity(dir, synthetic.ID); err != nil {
		return dir, err
	}
	return dir, nil
}

// runParkedMutatingWorker executes one mutating worker in a dedicated workspace,
// records its claim as an attempt, preserves the workspace, and parks the run at
// the existing WAITING_FOR_HUMAN boundary. It never completes the task.
func runParkedMutatingWorker(ctx context.Context, dir string, cfg config.Config, d deps, saver graphStore, task *domain.Task, rn *runpkg.Run, stdout, stderr io.Writer) int {
	// Preserve the pre-mutation gates: a task the early pre-execution checkpoint or
	// the security-readiness probe would stop must not be mutated first.
	if handled, code := runWorkerPreMutationGates(ctx, dir, cfg, d, specFromTask(task), task, rn, stdout, stderr); handled {
		return code
	}
	started := time.Now().UTC()
	workspace := ""
	var claim workerClaim
	var execErr error

	if d.createMutatingWorkspace != nil {
		workspace, execErr = d.createMutatingWorkspace(ctx, dir, task)
	} else {
		workspace, execErr = createMutatingWorkspace(ctx, dir, task)
	}
	if execErr != nil {
		claim = workerClaim{Outcome: "failed", FailureCode: "workspace_error", StartedAt: started, FinishedAt: time.Now().UTC()}
	} else {
		worker := newMutatingWorkerFor(d, cfg, dir)
		if worker == nil {
			claim = workerClaim{Outcome: "failed", FailureCode: "worker_construction", StartedAt: started, FinishedAt: time.Now().UTC()}
			execErr = errors.New("mutating worker: no worker configured")
		} else {
			claim, execErr = executeWorkerClaimed(ctx, worker, task, workspace)
		}
	}
	if claim.StartedAt.IsZero() {
		claim.StartedAt = started
	}
	if claim.FinishedAt.IsZero() {
		claim.FinishedAt = time.Now().UTC()
	}
	if claim.Outcome == "" {
		claim.Outcome = "unknown"
	}

	evidence := append([]string(nil), claim.Evidence...)
	if workspace != "" {
		evidence = append(evidence, "workspace:"+workspace)
		archiveRoot := filepath.Join(dir, stateDirName, "archive", worktreeevidence.ArchiveDirName)
		archive, evErr := worktreeevidence.Preserve(workspace, archiveRoot)
		switch {
		case evErr != nil:
			// Evidence failure is recorded separately and never rewrites the claim or
			// the task outcome. The worktree itself is still preserved.
			evidence = append(evidence, "evidence-error:"+evErr.Error())
			fmt.Fprintf(stderr, "run: preserve evidence for %s: %v\n", task.ID, evErr)
		case archive != "":
			evidence = append(evidence, "archive:"+archive)
		}
	}
	for _, f := range claim.ChangedFiles {
		evidence = append(evidence, "changed:"+f)
	}
	attempt := domain.Attempt{
		Number:      nextWorkerAttemptNumber(task),
		Status:      task.Status,
		Reason:      "mutating worker " + claim.Outcome + " (claim-only; operator integration required)",
		Output:      claim.ValidationSummary,
		Timestamp:   claim.FinishedAt,
		Duration:    claim.FinishedAt.Sub(claim.StartedAt),
		WorkflowID:  activePlanID(dir),
		WorkUnitID:  task.ID,
		Capability:  string(agent.Implement),
		Role:        "worker",
		Provider:    cfg.Agent.Provider,
		Model:       cfg.Agent.Model,
		Worktree:    workspace,
		Outcome:     claim.Outcome,
		FailureCode: claim.FailureCode,
		Evidence:    evidence,
		StartedAt:   claim.StartedAt,
		FinishedAt:  claim.FinishedAt,
	}
	if err := saver.AppendAttempt(task.ID, attempt); err != nil {
		fmt.Fprintf(stderr, "run: record mutating worker attempt for %s: %v\n", task.ID, err)
	}

	parkRunAtHumanBoundary(rn, task.ID, stderr)
	reason := fmt.Sprintf("%s worker %s in %s; integrate manually, then run: sop approve %s",
		parkedMutatingWorkerPrefix, claim.Outcome, workspaceOrUnknown(workspace), task.ID)
	requestEvidence := fmt.Sprintf("workspace=%s attempt=%d outcome=%s validation=%s failure=%s",
		workspaceOrUnknown(workspace), attempt.Number, claim.Outcome, oneLine(claim.ValidationSummary), claim.FailureCode)
	recordHumanApprovalRequest(ctx, dir, rn, task, runpkg.WaitingForHuman, failure.NeedsHuman, reason, requestEvidence)

	printParkedMutatingWorker(stdout, task, workspace, attempt.Number, claim, execErr)
	return exitApprovalBlocked
}

// executeWorkerClaimed runs Execute with a panic boundary so a worker panic is
// recorded as an explicit outcome and never crashes the driver.
func executeWorkerClaimed(ctx context.Context, worker mutatingWorker, task *domain.Task, dir string) (claim workerClaim, err error) {
	defer func() {
		if r := recover(); r != nil {
			claim = worker.Claim()
			if claim.Outcome == "" {
				claim.Outcome = "unknown"
			}
			claim.FailureCode = "panic"
			claim.FinishedAt = time.Now().UTC()
			err = fmt.Errorf("mutating worker panic: %v", r)
		}
	}()
	err = worker.Execute(ctx, task, dir)
	claim = worker.Claim()
	return claim, err
}

func newMutatingWorkerFor(d deps, cfg config.Config, projectDir string) mutatingWorker {
	if d.newMutatingWorker != nil {
		return d.newMutatingWorker(cfg, projectDir)
	}
	return &mutatingWorkerExecutor{cfg: cfg, d: d, projectDir: projectDir}
}

func nextWorkerAttemptNumber(task *domain.Task) int {
	n := workerAttemptBase
	for _, a := range task.Attempts {
		if a.Number >= workerAttemptBase && a.Number >= n {
			n = a.Number + 1
		}
	}
	return n
}

// parkedClaimResolved reports whether an operator already approved this task's
// park-and-report request. The approval record survives a new run, so the
// ordinary lifecycle then verifies the integrated repository state.
func parkedClaimResolved(rn *runpkg.Run) bool {
	req, ok := rn.Approval()
	if !ok || req.Status != domain.ApprovalApproved {
		return false
	}
	return strings.HasPrefix(req.Reason, parkedMutatingWorkerPrefix)
}

func workspaceOrUnknown(workspace string) string {
	if strings.TrimSpace(workspace) == "" {
		return "(unavailable)"
	}
	return workspace
}

// runWorkerPreMutationGates applies the existing pre-mutation gates before an
// isolated worker runs: the early JEV pre-execution checkpoint and the security
// readiness probe. Both park at the existing human boundary; neither is bypassed.
func runWorkerPreMutationGates(ctx context.Context, dir string, cfg config.Config, d deps, spec *taskfile.Spec, task *domain.Task, rn *runpkg.Run, stdout, stderr io.Writer) (bool, int) {
	pre := runEarlyGate(ctx, cfg, d, dir, spec, rn, runpkg.CheckpointPreExecution)
	if pre.Escalate {
		parkRunAtHumanBoundary(rn, task.ID, stderr)
		recordHumanApprovalRequest(ctx, dir, rn, task, runpkg.WaitingForHuman, failure.NeedsHuman, pre.Reason, pre.Reason)
		fmt.Fprintf(stdout, "%s NEEDS_HUMAN (early JEV pre-execution)\n  %s\n", task.ID, pre.Reason)
		return true, exitApprovalBlocked
	}
	if readiness := runSecurityReadiness(cfg, dir, stdout); readinessBlocks(readiness) {
		reason := readinessReason(readiness)
		parkRunAtHumanBoundary(rn, task.ID, stderr)
		recordHumanApprovalRequest(ctx, dir, rn, task, runpkg.WaitingForHuman, failure.NeedsHuman, reason, reason)
		fmt.Fprintf(stdout, "%s NEEDS_HUMAN (security readiness)\n  %s\n", task.ID, reason)
		return true, exitApprovalBlocked
	}
	return false, exitOK
}

// workerEvidenceInput renders the already-verified required-retrieval evidence as
// the protected prompt context section. It reuses prompt.Compile so retrieved text
// keeps its untrusted delimiters and trust-boundary notice; it is never joined in
// verbatim. It returns empty when retrieval did not run, failed, or is not the
// authorized configured corpus.
func workerEvidenceInput(cfg config.Config, d deps) string {
	if !d.ragAttempt.Attempted || d.ragAttempt.Err != nil {
		return ""
	}
	resolved, err := cfg.RAG.Resolved(nil)
	if err != nil || !resolved.Enabled || d.ragAttempt.Corpus != resolved.Corpus {
		return ""
	}
	items := sopctx.KnowledgeItems(d.ragAttempt.Evidence, resolved.TopK, resolved.ContextBudgetBytes)
	if len(items) == 0 {
		return ""
	}
	ctxSummary := sopctx.FromInputs(sopctx.Inputs{Knowledge: items}, sopctx.DefaultLimits())
	compiled := prompt.Compile(prompt.Input{
		Capability:         agent.Implement,
		Class:              prompt.Medium,
		Context:            ctxSummary,
		OutputRequirements: "Implement the task in the isolated workspace and summarize the changes.",
	})
	return compiled.Evidence()
}

func printParkedMutatingWorker(w io.Writer, task *domain.Task, workspace string, attempt int, claim workerClaim, err error) {
	fmt.Fprintf(w, "%s PARKED (mutating worker %s)\n", task.ID, claim.Outcome)
	fmt.Fprintf(w, "  workspace: %s\n", workspaceOrUnknown(workspace))
	fmt.Fprintf(w, "  attempt: %d\n", attempt)
	fmt.Fprintf(w, "  validation: %s\n", oneLine(claim.ValidationSummary))
	if err != nil {
		fmt.Fprintf(w, "  worker error: %v\n", err)
	}
	if strings.TrimSpace(workspace) != "" {
		fmt.Fprintf(w, "  The workspace is preserved. Integrate it manually, then run: sop approve %s\n", task.ID)
	}
	fmt.Fprintf(w, "  The task is not complete; dependent tasks remain blocked.\n")
}
