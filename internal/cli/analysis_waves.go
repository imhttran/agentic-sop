package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/model"
	"github.com/imhttran/agentic-sop/internal/orchestration"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/redact"
	"github.com/imhttran/agentic-sop/internal/runtrace"
	"github.com/imhttran/agentic-sop/internal/scheduler"
)

// driveAnalysisWaves runs the MAOP-002 analysis-only concurrency path selected
// by `sop run --parallel-units N` (N > 1). It selects eligible tasks with the
// read-only NextBatch, maps each to a deterministic non-mutating analysis
// assignment, and runs the existing assignment graph in waves. It appends
// attributed attempts but never transitions a task, never marks an
// implementation task complete, and never writes through Store.Save.
//
// N=1 never reaches this function; it keeps the existing serial lifecycle path.
func driveAnalysisWaves(ctx context.Context, dir string, cfg config.Config, a agent.Agent, d deps, st graphStore, planID string, requested, maxTasks int, stdout, stderr io.Writer) (code int) {
	budget := orchestrationBudget(cfg)
	resolvedBudget := budget.ResolveEffective()
	policy := orchestrationExecutionPolicy(cfg)
	// The flag is the requested concurrency. A configured max_concurrency or
	// max_parallel_tasks caps it; MaxWorkers/MaxActiveWorkers and the assignment
	// envelope are applied by EffectiveActiveWorkers and the wave bound below.
	configured := policy.MaxConcurrency
	policy.MaxConcurrency = requested
	if configured > 0 && configured < policy.MaxConcurrency {
		policy.MaxConcurrency = configured
	}
	effective := orchestration.EffectiveActiveWorkers(budget, policy)

	waveSize := requested
	if effective > 0 && effective < waveSize {
		waveSize = effective
	}
	if resolvedBudget.MaxAssignments > 0 && resolvedBudget.MaxAssignments < waveSize {
		waveSize = resolvedBudget.MaxAssignments
	}
	if cfg.Orchestration.DecompositionLimit > 0 && cfg.Orchestration.DecompositionLimit < waveSize {
		waveSize = cfg.Orchestration.DecompositionLimit
	}
	if requested > 1 && waveSize < 2 {
		fmt.Fprintf(stderr, "run: --parallel-units %d cannot be honored within the configured bounds (effective wave size %d); refusing rather than silently serializing\n", requested, waveSize)
		return exitError
	}

	totalLimit := resolvedBudget.MaxAssignments
	if totalLimit <= 0 {
		totalLimit = requested
	}
	if maxTasks > 0 && maxTasks < totalLimit {
		totalLimit = maxTasks
	}
	if totalLimit < 1 {
		totalLimit = 1
	}
	if waveSize > totalLimit {
		waveSize = totalLimit
	}
	if requested > 1 && waveSize < 2 {
		fmt.Fprintf(stderr, "run: --parallel-units %d cannot be honored with the total bound %d; refusing rather than silently serializing\n", requested, totalLimit)
		return exitError
	}

	revision, _ := repoState(dir)
	if revision == "" {
		fmt.Fprintln(stderr, "run: cannot determine the repository HEAD; analysis waves require a repository identity")
		return exitError
	}

	sch := scheduler.New(st)
	// MAOP-005 M14: persist the analysis run's perf aggregate and a compatible
	// trace on every return path, including cancellation, failure, and budget
	// exhaustion. The writes are diagnostic and never change the analysis outcome.
	runStart := time.Now().UTC()
	run := perf.NewRun(runStart)
	runID := analysisRunID(planID)
	// Reuse the run-root collector attached by runGraph so plan preparation and
	// the analysis waves share one request/token allowance; fall back to a fresh
	// root when invoked without one (for example from a test).
	runUsage := perf.UsageCollector(ctx)
	if runUsage == nil {
		runUsage = &perf.Usage{}
	}
	var traceEvents []runtrace.OrchestrationEvent
	var runFailed bool
	lastFailure := ""
	defer func() {
		run.TotalMS = time.Since(runStart).Milliseconds()
		writeRunMetrics(dir, runID, run)
		writeAnalysisTrace(dir, runID, cfg, runStart, time.Now().UTC(), traceEvents, runFailed || code != exitOK, lastFailure)
	}()
	usageCtx := perf.WithUsage(ctx, runUsage)
	processed := map[string]bool{}
	total := 0
	wave := 0

	fmt.Fprintf(stdout, "Analysis waves: requested N=%d, effective wave size=%d, total bound=%d\n", requested, waveSize, totalLimit)
	fmt.Fprintln(stdout, "analysis only: no lifecycle transitions, no repository mutation; mutating units never run concurrently")

	for {
		if err := usageCtx.Err(); err != nil {
			fmt.Fprintf(stderr, "run: analysis cancelled: %v\n", err)
			return exitError
		}
		remaining := totalLimit - total
		if remaining <= 0 {
			break
		}
		size := waveSize
		if size > remaining {
			size = remaining
		}
		// NextBatch is read-only, so processed tasks remain eligible. Ask for
		// enough low-ID candidates to see past the processed prefix, then filter;
		// this never dispatches a unit twice and never skips a later unit.
		batch, err := sch.NextBatch(usageCtx, size+len(processed))
		if err != nil {
			fmt.Fprintf(stderr, "run: select analysis units: %v\n", err)
			return exitError
		}
		filtered := make([]*domain.Task, 0, len(batch))
		for _, task := range batch {
			if !processed[task.ID] {
				filtered = append(filtered, task)
			}
		}
		if len(filtered) == 0 {
			break
		}

		wave++
		start := time.Now().UTC()

		needsWorkspace, err := analysisWorkerUsesFilesystem(cfg)
		if err != nil {
			fmt.Fprintf(stderr, "run: resolve analysis worker profile: %v\n", err)
			return exitError
		}
		content := newAnalysisContent()
		session := newAnalysisWorkspaceSession(dir, wave)
		if !needsWorkspace {
			// Text-only providers never open a working directory; no workspace is
			// provisioned. Each worker still gets a fresh agent instance.
			session = nil
		}
		factory := &analysisAgentFactory{
			d:              d,
			cfg:            cfg,
			tasks:          taskIndex(filtered),
			content:        content,
			session:        session,
			needsWorkspace: needsWorkspace,
			projectDir:     dir,
			runUsage:       runUsage,
		}
		ev, orchErr := orchestration.OrchestrateWithFactory(usageCtx, factory, analysisOrchestrateRequest(cfg, planID, orchestration.RepositoryIdentity{Revision: revision}, filtered, size, policy))
		end := time.Now().UTC()

		// Record per-workload metrics and per-worker token usage. A worker that
		// reported no usage has no entry (unavailable), distinct from a measured
		// zero. Summing the per-worker records here is the only aggregation, so a
		// call is never counted twice.
		usages := factory.UsageByTask()
		timings := factory.Timings()
		for _, task := range filtered {
			ts, tf := start, end
			if tm, ok := timings[task.ID]; ok && !tm.started.IsZero() && !tm.finished.IsZero() {
				ts, tf = tm.started, tm.finished
			}
			// Run.Add aggregates run-level counts and tokens exactly once from each
			// task, so the persisted aggregate is consistent with its tasks.
			run.Add(perf.Task{
				ID:      task.ID,
				TotalMS: tf.Sub(ts).Milliseconds(),
				Counts:  perf.Counts{AgentCalls: 1},
				Tokens:  usages[task.ID],
			})
		}
		traceEvents = append(traceEvents, analysisWaveEvents(ev, cfg, timings, start, end)...)
		if orchErr != nil {
			runFailed = true
			lastFailure = orchErr.Error()
		}
		if !ev.Report.Succeeded() {
			runFailed = true
			if lastFailure == "" {
				lastFailure = "analysis did not complete cleanly"
			}
		}
		var worktrees map[string]string
		var evidenceErrs map[string]error
		if session != nil {
			worktrees = session.Worktrees()
			evidenceErrs = session.Cleanup(stderr)
		}

		failed := recordAnalysisAttempts(st, cfg, planID, filtered, ev, content.contents(), worktrees, evidenceErrs, orchErr, start, end, stderr)
		if failed {
			runFailed = true
			if lastFailure == "" {
				lastFailure = "analysis attempt recording reported a failure"
			}
		}
		for _, task := range filtered {
			processed[task.ID] = true
		}
		total += len(filtered)
		printAnalysisWave(stdout, wave, filtered, ev, orchErr)

		if orchErr != nil {
			return exitError
		}
		if failed {
			return exitError
		}
	}

	if total == 0 {
		fmt.Fprintln(stdout, "analysis waves: no eligible unprocessed units")
	} else if total >= totalLimit {
		fmt.Fprintf(stdout, "analysis waves: stopped at the total bound (%d); remaining eligible units were not dispatched\n", totalLimit)
	}
	return exitOK
}

// analysisOrchestrateRequest maps selected tasks to deterministic non-mutating
// analysis assignments. The task text carries each task's own acceptance
// criteria; the request-level acceptance slice is intentionally empty so one
// task's criteria are never applied to another.
func analysisOrchestrateRequest(cfg config.Config, planID string, revision orchestration.RepositoryIdentity, tasks []*domain.Task, limit int, policy orchestration.ExecutionPolicy) orchestration.OrchestrateRequest {
	candidates := make([]orchestration.DecompositionCandidate, 0, len(tasks))
	for _, task := range tasks {
		candidates = append(candidates, orchestration.DecompositionCandidate{
			TaskID:     task.ID,
			Capability: agent.Plan,
			Task:       analysisTaskText(task),
			Scope:      orchestration.Scope{},
		})
	}
	return orchestration.OrchestrateRequest{
		Decompose: orchestration.DecomposeRequest{
			Candidates:         candidates,
			Limit:              limit,
			RepositoryIdentity: revision,
			ValidationCommands: completionValidationCommands(cfg),
		},
		Policy:   policy,
		Conflict: orchestration.ConflictInput{CurrentIdentity: revision},
		Baseline: orchestration.NewProgressBaseline(),
		Context:  orchestration.WorkerContextRequest{},
		Routing:  orchestration.WorkerRoutingRequest{Baseline: model.ClassMedium, Capability: agent.Plan},
	}
}

// analysisTaskText renders a persisted task for a non-mutating analysis worker.
// It is deterministic and uses only the task's own fields.
func analysisTaskText(task *domain.Task) string {
	var b strings.Builder
	if task.Title != "" {
		fmt.Fprintf(&b, "# %s — %s\n\n", task.ID, task.Title)
	} else {
		fmt.Fprintf(&b, "# %s\n\n", task.ID)
	}
	if task.Objective != "" {
		b.WriteString(task.Objective)
		b.WriteString("\n\n")
	}
	if task.AcceptanceCriteria != "" {
		b.WriteString("## Acceptance criteria\n\n")
		b.WriteString(task.AcceptanceCriteria)
		b.WriteString("\n")
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return task.ID
	}
	return text
}

// recordAnalysisAttempts appends one attributed analysis attempt per dispatched
// assignment. It never calls Save, never changes a task's status, and never
// marks an implementation task complete. It returns true when any unit did not
// complete cleanly so the caller can stop further waves.
const (
	// analysisAttemptBase reserves a distinct attempt-number namespace for
	// non-mutating analysis attempts. The task row's Attempt counter remains the
	// lifecycle retry count, so an analysis attempt never consumes an
	// implementation retry number and can never collide with a lifecycle attempt
	// under the existing (task_id, number) primary key.
	analysisAttemptBase = 1_000_000
)

func recordAnalysisAttempts(st graphStore, cfg config.Config, planID string, tasks []*domain.Task, ev orchestration.OrchestrateEvidence, contentByTask map[string]string, worktrees map[string]string, evidenceErrs map[string]error, orchErr error, started, finished time.Time, stderr io.Writer) bool {
	failed := orchErr != nil
	if orchErr != nil {
		fmt.Fprintf(stderr, "run: analysis wave failed: %v\n", orchErr)
	}
	if len(ev.Assignments) == 0 {
		if orchErr == nil {
			fmt.Fprintln(stderr, "run: analysis wave produced no assignments")
			failed = true
		}
		return failed
	}

	byID := make(map[string]*domain.Task, len(tasks))
	for _, task := range tasks {
		byID[task.ID] = task
	}
	outcomes := make(map[string]orchestration.AssignmentOutcome, len(ev.Report.Outcomes))
	for _, out := range ev.Report.Outcomes {
		outcomes[out.AssignmentID] = out
	}

	for i, asn := range ev.Assignments {
		task, ok := byID[asn.TaskID]
		if !ok {
			fmt.Fprintf(stderr, "run: analysis assignment %s names unknown task %s\n", asn.AssignmentID, asn.TaskID)
			failed = true
			continue
		}
		class := ""
		if i < len(ev.Routes) {
			class = string(ev.Routes[i].Class)
		}
		out, found := outcomes[asn.AssignmentID]
		outcome, failureCode := analysisOutcome(out, found)
		if outcome != "completed" {
			failed = true
		}
		evidence := []string{"assignment:" + asn.AssignmentID, "class:" + class}
		if evidenceErrs[task.ID] != nil {
			// Evidence-preservation failure is recorded separately from the analysis
			// outcome; it never changes the worker outcome or the task status.
			evidence = append(evidence, "evidence-error:"+evidenceErrs[task.ID].Error())
		}
		attempt := domain.Attempt{
			Number:      nextAnalysisAttemptNumber(task),
			Status:      task.Status,
			Reason:      "analysis-only " + outcome,
			Output:      analysisOutput(contentByTask[task.ID], out.Result.Findings),
			Timestamp:   finished,
			Duration:    finished.Sub(started),
			WorkflowID:  planID,
			WorkUnitID:  task.ID,
			Capability:  string(agent.Plan),
			Role:        string(orchestration.RoleWorker),
			Provider:    cfg.Agent.Provider,
			Model:       cfg.Agent.Model,
			Worktree:    worktrees[task.ID],
			Outcome:     outcome,
			FailureCode: failureCode,
			Evidence:    evidence,
			StartedAt:   started,
			FinishedAt:  finished,
		}
		if err := st.AppendAttempt(task.ID, attempt); err != nil {
			fmt.Fprintf(stderr, "run: record analysis attempt for %s: %v\n", task.ID, err)
			failed = true
		}
	}
	return failed
}

// analysisOutcome classifies one assignment outcome without granting lifecycle
// authority. Unknown or missing outcomes are explicit, never success.
func analysisOutcome(out orchestration.AssignmentOutcome, found bool) (string, string) {
	if !found {
		return "unknown", "missing_outcome"
	}
	switch {
	case out.Failure == orchestration.FailureCancelled:
		return "cancelled", string(out.Failure)
	case out.Failure == orchestration.FailureBudget:
		return "budget_exhausted", string(out.Failure)
	case out.Failure == orchestration.FailureTransport && errors.Is(out.Err, perf.ErrTokenBudgetExceeded):
		return "budget_exhausted", "budget_exceeded"
	case out.Failure != orchestration.FailureNone:
		return "failed", string(out.Failure)
	}
	switch out.Result.Status {
	case agent.OutcomeCompleted:
		return "completed", ""
	case agent.OutcomeNeedsHuman:
		return "needs_human", ""
	case agent.OutcomeFailed:
		return "failed", ""
	default:
		return "unknown", string(out.Result.Status)
	}
}

// nextAnalysisAttemptNumber returns the next attempt number in the reserved
// analysis namespace. It ignores lifecycle attempt numbers and the lifecycle
// retry counter, so analysis attempts are unambiguous and do not consume an
// implementation retry or collide with a later lifecycle attempt.
func nextAnalysisAttemptNumber(task *domain.Task) int {
	n := analysisAttemptBase
	for _, attempt := range task.Attempts {
		if attempt.WorkUnitID != "" && attempt.Number >= analysisAttemptBase && attempt.Number >= n {
			n = attempt.Number + 1
		}
	}
	return n
}

// analysisResponseAdapter adapts text-only provider responses (for example the
// native Ollama/OpenAI-compatible Plan path) to the structured outcome contract
// the assignment graph expects, while capturing the full analysis output for
// durable attribution. It never turns a truncation or empty response into
// success.
type analysisResponseAdapter struct {
	inner   agent.Agent
	byText  map[string]string
	content *analysisContent
}

func newAnalysisResponseAdapter(inner agent.Agent, tasks []*domain.Task, content *analysisContent) *analysisResponseAdapter {
	byText := make(map[string]string, len(tasks))
	for _, task := range tasks {
		byText[analysisTaskText(task)] = task.ID
	}
	return &analysisResponseAdapter{inner: inner, byText: byText, content: content}
}

func (a *analysisResponseAdapter) Generate(ctx context.Context, req agent.Request) (agent.Response, error) {
	resp, err := a.inner.Generate(ctx, req)
	if err != nil {
		return resp, err
	}
	taskID := a.byText[req.Task]
	if taskID == "" {
		taskID = a.byText[req.Input]
	}
	content := resp.Content
	if content == "" && resp.Outcome != nil {
		content = resp.Outcome.Summary
	}
	if taskID != "" && content != "" {
		a.content.set(taskID, content)
	}
	if resp.Outcome == nil && !resp.Truncated && strings.TrimSpace(resp.Content) != "" {
		resp.Outcome = &agent.Outcome{Status: agent.OutcomeCompleted, Summary: firstAnalysisLine(resp.Content)}
	}
	return resp, nil
}

func (a *analysisResponseAdapter) contents() map[string]string {
	return a.content.contents()
}

func firstAnalysisLine(text string) string {
	text = strings.TrimSpace(text)
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = strings.TrimSpace(text[:i])
	}
	if len(text) > 4096 {
		text = text[:4096]
	}
	return text
}

// analysisOutput persists the full analysis text (redacted and bounded), or the
// structured findings when a text body was not captured.
func analysisOutput(content string, findings []string) string {
	if strings.TrimSpace(content) == "" {
		content = strings.Join(findings, "\n")
	}
	content = redact.ModelInput(content, os.Environ())
	const maxAnalysisOutput = 64 * 1024
	if len(content) > maxAnalysisOutput {
		content = content[:maxAnalysisOutput] + "\n[truncated]"
	}
	return content
}

func printAnalysisWave(w io.Writer, wave int, tasks []*domain.Task, ev orchestration.OrchestrateEvidence, err error) {
	fmt.Fprintf(w, "wave %d: %d unit(s)", wave, len(tasks))
	if err != nil {
		fmt.Fprintf(w, " error=%v\n", err)
		return
	}
	fmt.Fprintf(w, " completed=%d needs_human=%d failed=%d cancelled=%d errored=%d\n",
		ev.Report.Completed, ev.Report.NeedsHuman, ev.Report.Failed, ev.Report.Cancelled, ev.Report.Errored)
	for _, out := range ev.Report.Outcomes {
		if out.Failure == orchestration.FailureNone {
			fmt.Fprintf(w, "  %s: %s\n", out.TaskID, out.Result.Status)
		} else {
			fmt.Fprintf(w, "  %s: %s (%s)\n", out.TaskID, out.Failure, out.Result.Status)
		}
	}
}
