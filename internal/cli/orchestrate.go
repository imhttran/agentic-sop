package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/executionlease"
	"github.com/imhttran/agentic-sop/internal/model"
	"github.com/imhttran/agentic-sop/internal/orchestration"
	"github.com/imhttran/agentic-sop/internal/redact"
	runpkg "github.com/imhttran/agentic-sop/internal/run"
	"github.com/imhttran/agentic-sop/internal/runtrace"
	"github.com/imhttran/agentic-sop/internal/taskfile"
)

// runOrchestrate runs the opt-in, bounded Phase 9 multi-agent execution path
// (ORCH-011) for one task file and prints the deterministic evidence it produced.
//
// It is OFF by default: it refuses unless orchestration.enabled is set, so
// single-agent execution (`sop run`) is unchanged unless an operator explicitly opts
// in. It performs no lifecycle transition, approval, commit, verification, or model-
// routing change: the workers are analysis/proposal workers whose results are
// claims, and the integrated view hands off to centralized verification.
//
// MAOP-001 closes the opt-in path's execution-boundary gap: it participates in
// the existing project execution lease, token-usage accounting, durable run and
// trace evidence, and redaction boundaries. It stays analysis-only at N=1; it
// adds no concurrency, multi-unit selection, attempt attribution, or routing
// change.
func runOrchestrate(args []string, stdout, stderr io.Writer, d deps) int {
	ctx, stop := executionContext()
	defer stop()
	return runOrchestrateContext(ctx, args, stdout, stderr, d)
}

// runOrchestrateContext is runOrchestrate with an injectable context, so the
// lease-release path is testable on cancellation without changing the CLI
// signature.
func runOrchestrateContext(ctx context.Context, args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(stderr, "usage: sop orchestrate TASK.md")
		return exitUsage
	}
	dir, ok := projectDir(d.getwd, stderr)
	if !ok {
		return exitError
	}
	cfg, err := loadConfigOrDefault(dir)
	if err != nil {
		fmt.Fprintf(stderr, "orchestrate: %v\n", err)
		return exitError
	}
	if !cfg.Orchestration.Enabled {
		fmt.Fprintln(stderr, "orchestrate: multi-agent execution is disabled; set orchestration.enabled: true to opt in (single-agent `sop run` is unchanged)")
		return exitError
	}
	spec, err := loadTaskFile(dir, args[0])
	if err != nil {
		fmt.Fprintf(stderr, "orchestrate: %v\n", err)
		return exitError
	}
	if spec.ExecutionMode.Done() {
		fmt.Fprintln(stderr, "orchestrate: execution_mode `done` declares the work already exists; nothing to orchestrate")
		return exitError
	}

	head, _ := repoState(dir)
	if head == "" {
		fmt.Fprintln(stderr, "orchestrate: cannot determine the repository HEAD; orchestration requires a repository identity")
		return exitError
	}

	applyCargoAgentTool(d, cfg)

	// MAOP-001: the opt-in path is an execution like any other. Acquire the same
	// project lease `sop run` and `sop resume` use, and release it on every return
	// path. The lease is acquired before the agent is built, so a competing
	// execution is refused before any work starts. N remains 1 in this stage; the
	// N > 1 refusal is MAOP-002.
	lease, err := executionLease(cfg, dir, executionlease.Owner{
		Kind:   executionlease.KindOrchestrate,
		TaskID: spec.ID,
	}, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "orchestrate: %v\n", err)
		return exitError
	}
	if lease != nil {
		defer lease.Release()
	}

	// MAOP-001: use a unique orchestration run identity that stays associated with
	// the task. A distinct directory means run.New never clears another run's
	// attempts, including a prior `sop run` for the same task.
	runID := newOrchestrateRunID(spec.ID)
	rn, err := runpkg.New(dir, runID)
	if err != nil {
		fmt.Fprintf(stderr, "orchestrate: %v\n", err)
		return exitError
	}

	// Reuse the lifecycle activity/usage plumbing: this attaches the trace
	// collector, the activity recorder and perf.WithUsage to the context, so the
	// same token-accounting boundary `sop run` uses applies here. It also keeps the
	// human-facing activity stream gated exactly as before.
	// The activity recorder emits the task title into the live stream and the trace
	// collector. Redact it (and the task id) before it reaches either sink; the
	// normal run path does not carry an operator-supplied title into this boundary.
	activityID := redact.ModelInput(spec.ID, os.Environ())
	activityTitle := redact.ModelInput(spec.Title, os.Environ())
	activityCtx := taskActivityContext(ctx, rn.Dir(), stdout, activityID, activityTitle)
	started := rn.State().CreatedAt

	revision := orchestration.RepositoryIdentity{Revision: head}
	a, err := d.newAgent(cfg.Agent.Harness, cfg.Agent.Provider, cfg.Agent.Model, cfg.Agent.Class)
	var ev orchestration.OrchestrateEvidence
	if err == nil {
		ev, err = orchestration.Orchestrate(activityCtx, a, orchestrateRequest(cfg, spec, revision))
	}

	completed := time.Now().UTC()
	writeOrchestrationTrace(rn, spec, ev, cfg, runtrace.CollectorFromContext(activityCtx), err, started, completed)
	setOrchestrateRunStage(rn, ev, err)

	if err != nil {
		fmt.Fprintf(stderr, "orchestrate: %v\n", err)
		return exitError
	}

	printOrchestrationEvidence(stdout, spec, runID, ev)
	return exitOK
}

// newOrchestrateRunID returns a unique run-directory id that preserves the task
// association as a prefix. It never reuses a task's run directory, so run.New's
// attempt reset cannot erase a prior `sop run` or orchestration run.
func newOrchestrateRunID(taskID string) string {
	return taskID + "-orchestrate-" + time.Now().UTC().Format("20060102-150405.000000000")
}

// setOrchestrateRunStage records the run-level outcome for the orchestration
// evidence. These are run stages, not domain task statuses; orchestration still
// performs no lifecycle transition.
func setOrchestrateRunStage(rn *runpkg.Run, ev orchestration.OrchestrateEvidence, err error) {
	if rn == nil {
		return
	}
	stage := runpkg.Failed
	switch {
	case err != nil:
		stage = runpkg.Failed
	case ev.Report.NeedsHuman > 0:
		stage = runpkg.WaitingForHuman
	case ev.Report.Succeeded():
		stage = runpkg.Passed
	}
	_ = rn.SetStage(stage)
}

// writeOrchestrationTrace composes and persists trace.json for one analysis-only
// orchestration run. It is best-effort observation, matching runtrace's contract:
// a write failure never changes the orchestration outcome. Every field is evidence
// the orchestration layer already produced; nothing is fabricated.
func writeOrchestrationTrace(rn *runpkg.Run, spec *taskfile.Spec, ev orchestration.OrchestrateEvidence, cfg config.Config, tc *runtrace.Collector, runErr error, started, completed time.Time) {
	if rn == nil || spec == nil {
		return
	}

	execution := runtrace.Execution{
		Capability:    string(agent.Plan),
		ModelClass:    string(model.ClassMedium),
		RoutingSource: "policy",
		Provider:      cfg.Agent.Provider,
		Model:         cfg.Agent.Model,
	}
	if len(ev.Routes) > 0 && ev.Routes[0].Class != "" {
		execution.ModelClass = string(ev.Routes[0].Class)
	} else if cfg.Agent.Class != "" {
		execution.ModelClass = cfg.Agent.Class
	}

	termination := orchestrationTermination(ev, runErr)

	workers := make([]runtrace.WorkerRun, 0, len(ev.Assignments))
	outcomes := make(map[string]orchestration.AssignmentOutcome, len(ev.Report.Outcomes))
	for _, o := range ev.Report.Outcomes {
		outcomes[o.AssignmentID] = o
	}
	for i, asn := range ev.Assignments {
		class := ""
		if i < len(ev.Routes) {
			class = string(ev.Routes[i].Class)
		}
		out, found := outcomes[asn.AssignmentID]
		accepted := found && out.OK()
		acceptedReason, rejectedReason := "", ""
		if accepted {
			acceptedReason = string(out.Result.Status)
		} else if found {
			if out.Failure != orchestration.FailureNone {
				rejectedReason = string(out.Failure)
			} else {
				rejectedReason = string(out.Result.Status)
			}
		} else {
			rejectedReason = "missing outcome"
		}
		workers = append(workers, runtrace.WorkerRun{
			AssignmentID:   asn.AssignmentID,
			TaskID:         asn.TaskID,
			WorkerID:       asn.AssignmentID,
			ModelClass:     class,
			RoutingSource:  "policy",
			Provider:       cfg.Agent.Provider,
			Model:          cfg.Agent.Model,
			Started:        started,
			Completed:      completed,
			Accepted:       accepted,
			AcceptedReason: acceptedReason,
			RejectedReason: rejectedReason,
		})
	}

	var integration []runtrace.IntegrationRun
	if len(ev.Assignments) > 0 {
		integration = append(integration, runtrace.IntegrationRun{
			TaskID:    spec.ID,
			Inputs:    assignmentIDs(ev.Assignments),
			Output:    "integration:" + spec.ID,
			Started:   started,
			Completed: completed,
			Reason:    "claim-only integration; non-authoritative",
		})
	}

	events := runtrace.ComposeOrchestrationEvents(runtrace.OrchestrationRun{
		RunID:       rn.State().ID,
		TaskID:      spec.ID,
		Workers:     workers,
		Integration: integration,
		Termination: runtrace.TerminationRun{
			TaskID:      spec.ID,
			Stage:       termination.Stage,
			Kind:        termination.Kind,
			Disposition: termination.Disposition,
			Action:      termination.Action,
			Reason:      termination.Reason,
			Timestamp:   completed,
		},
	})

	stages := make([]runtrace.StageRecord, 0, len(ev.View.Stages))
	for i, st := range ev.View.Stages {
		rec := runtrace.StageRecord{
			Sequence: i + 1,
			Stage:    string(st),
			TaskID:   spec.ID,
		}
		if st == orchestration.StageIntegrate {
			rec.Inputs = assignmentIDs(ev.Assignments)
			rec.Output = "integration:" + spec.ID
			rec.NextStage = string(ev.View.NextStage)
		}
		stages = append(stages, rec)
	}

	in := runtrace.Inputs{
		RunID:               rn.State().ID,
		TaskID:              spec.ID,
		StartedAt:           started,
		CompletedAt:         completed,
		Execution:           execution,
		Iterations:          tc.Iterations(),
		IterationsTruncated: tc.Dropped() > 0,
		RepositoryMutations: tc.Mutations(),
		Termination:         termination,
		Stages:              stages,
		OrchestrationEvents: events,
		Budgets:             traceBudgets(),
		Context:             runtrace.ContextInfo{},
	}
	_ = runtrace.Write(rn.Dir(), runtrace.Build(in))
}

// orchestrationTermination describes the orchestration run's end state with
// observational labels. It never claims a domain task status or a lifecycle
// verdict; the worker claims remain non-authoritative.
func orchestrationTermination(ev orchestration.OrchestrateEvidence, runErr error) runtrace.Termination {
	if runErr != nil {
		return runtrace.Termination{
			Stage:       "ORCHESTRATION",
			Kind:        "ANALYSIS_ONLY",
			Disposition: "FAILED",
			Reason:      runtrace.OneLine(runErr.Error()),
		}
	}
	tr := runtrace.Termination{
		Stage:  "ORCHESTRATION",
		Kind:   "ANALYSIS_ONLY",
		Reason: "analysis-only orchestration; worker claims are non-authoritative",
	}
	switch {
	case ev.Report.NeedsHuman > 0:
		tr.Disposition = "NEEDS_HUMAN"
		tr.HumanRequired = true
	case ev.Report.Failed > 0 || ev.Report.Cancelled > 0 || ev.Report.Errored > 0:
		tr.Disposition = "FAILED"
	case ev.Report.Succeeded():
		tr.Disposition = "COMPLETED"
	default:
		tr.Disposition = "INCOMPLETE"
	}
	return tr
}

// assignmentIDs returns the opaque assignment references in caller order.
func assignmentIDs(assignments []orchestration.WorkAssignment) []string {
	if len(assignments) == 0 {
		return nil
	}
	out := make([]string, 0, len(assignments))
	for _, a := range assignments {
		out = append(out, a.AssignmentID)
	}
	return out
}

// orchestrationBudget resolves the canonical orchestration envelope from config.
// A zero field keeps the documented bounded default; the environment overrides
// are applied by the coordinator's ResolveEffective path at enforcement time.
func orchestrationBudget(cfg config.Config) orchestration.OrchestrationBudget {
	budget := orchestration.Defaults()
	if cfg.Orchestration.MaxAssignments > 0 {
		budget.MaxAssignments = cfg.Orchestration.MaxAssignments
	}
	if cfg.Orchestration.MaxWorkers > 0 {
		budget.MaxWorkers = cfg.Orchestration.MaxWorkers
	}
	if cfg.Orchestration.MaxActiveWorkers > 0 {
		budget.MaxActiveWorkers = cfg.Orchestration.MaxActiveWorkers
	}
	return budget
}

// orchestrationExecutionPolicy resolves the execution policy. max_parallel_tasks
// is an alias for max_concurrency; max_concurrency is canonical when both are
// set. The policy carries the same single-writer ownership the lifecycle uses.
func orchestrationExecutionPolicy(cfg config.Config) orchestration.ExecutionPolicy {
	concurrency := cfg.Orchestration.MaxConcurrency
	if concurrency == 0 {
		concurrency = cfg.Orchestration.MaxParallelTasks
	}
	return orchestration.ExecutionPolicy{
		Mode:           orchestration.ExecutionParallel,
		MaxConcurrency: concurrency,
		Ownership:      orchestration.OwnershipSingleWriter,
		Budget:         orchestrationBudget(cfg),
	}
}

// orchestrateRequest assembles the deterministic opt-in request from config and the
// task file. The initial production policy is parallel reasoning/proposal (a
// non-mutating analysis unit with a deny-all write scope) plus controlled
// integration, per the Phase 9 plan.
func orchestrateRequest(cfg config.Config, spec *taskfile.Spec, revision orchestration.RepositoryIdentity) orchestration.OrchestrateRequest {
	policy := orchestrationExecutionPolicy(cfg)
	return orchestration.OrchestrateRequest{
		Decompose: orchestration.DecomposeRequest{
			Candidates: []orchestration.DecompositionCandidate{{
				TaskID:     spec.ID,
				Capability: agent.Plan,
				Task:       spec.Render(),
				Scope:      orchestration.Scope{},
			}},
			Limit:              cfg.Orchestration.DecompositionLimit,
			RepositoryIdentity: revision,
			AcceptanceCriteria: spec.AcceptanceCriteria,
			ValidationCommands: completionValidationCommands(cfg),
		},
		Policy:   policy,
		Conflict: orchestration.ConflictInput{CurrentIdentity: revision},
		Baseline: orchestration.NewProgressBaseline(),
		Context: orchestration.WorkerContextRequest{
			TaskID:             spec.ID,
			Task:               spec.Render(),
			AcceptanceCriteria: spec.AcceptanceCriteria,
		},
		Routing: orchestration.WorkerRoutingRequest{Baseline: model.ClassMedium, Capability: agent.Plan},
	}
}

// printOrchestrationEvidence renders the deterministic evidence one opt-in run
// produced. Nothing here is a verdict: worker results are claims and the integrated
// view is non-authoritative. The block passes through the existing redaction
// chokepoint before it reaches stdout.
func printOrchestrationEvidence(w io.Writer, spec *taskfile.Spec, runID string, ev orchestration.OrchestrateEvidence) {
	var b strings.Builder
	fmt.Fprintln(&b, "SOP multi-agent orchestration (opt-in)")
	fmt.Fprintln(&b)
	fmt.Fprintf(&b, "Task: %s\n", spec.ID)
	fmt.Fprintf(&b, "Run: %s\n", runID)
	fmt.Fprintln(&b, "Execution: analysis only, N=1; no concurrent units; claims are non-authoritative")
	fmt.Fprintf(&b, "Assignments: %d\n", len(ev.Assignments))
	for i, asn := range ev.Assignments {
		class := ""
		if i < len(ev.Routes) {
			class = string(ev.Routes[i].Class)
		}
		fmt.Fprintf(&b, "  - %s capability=%s class=%s\n", asn.AssignmentID, asn.Capability, class)
	}
	for _, o := range ev.Report.Outcomes {
		if o.Failure == orchestration.FailureNone {
			fmt.Fprintf(&b, "  %s: %s\n", o.AssignmentID, o.Result.Status)
		} else {
			fmt.Fprintf(&b, "  %s: rejected (%s)\n", o.AssignmentID, o.Failure)
		}
	}
	fmt.Fprintf(&b, "completed=%d needs_human=%d failed=%d cancelled=%d errored=%d\n",
		ev.Report.Completed, ev.Report.NeedsHuman, ev.Report.Failed, ev.Report.Cancelled, ev.Report.Errored)
	fmt.Fprintf(&b, "integration: %d claim(s), next stage %s, authoritative=%t\n", len(ev.View.Claims), ev.View.NextStage, ev.View.Authoritative)
	fmt.Fprintln(&b, "note: claims are non-authoritative; centralized verification remains authoritative")
	fmt.Fprint(w, redact.ModelInput(b.String(), os.Environ()))
}
