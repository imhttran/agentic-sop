package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/imhttran/agentic-sop/internal/activity"
	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/autonomy"
	"github.com/imhttran/agentic-sop/internal/config"
	sopctx "github.com/imhttran/agentic-sop/internal/context"
	"github.com/imhttran/agentic-sop/internal/decisionmemory"
	"github.com/imhttran/agentic-sop/internal/executionlease"
	"github.com/imhttran/agentic-sop/internal/failure"
	"github.com/imhttran/agentic-sop/internal/git"
	"github.com/imhttran/agentic-sop/internal/model"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/planner"
	"github.com/imhttran/agentic-sop/internal/prompt"
	"github.com/imhttran/agentic-sop/internal/quality"
	"github.com/imhttran/agentic-sop/internal/review"
	"github.com/imhttran/agentic-sop/internal/router"
	runpkg "github.com/imhttran/agentic-sop/internal/run"
	"github.com/imhttran/agentic-sop/internal/runtrace"
	"github.com/imhttran/agentic-sop/internal/security"
	"github.com/imhttran/agentic-sop/internal/taskfile"
	"github.com/imhttran/agentic-sop/internal/testrunner"
	"github.com/imhttran/agentic-sop/internal/validate"
	"github.com/imhttran/agentic-sop/internal/verifcache"
)

// runRun drives the local lifecycle. With a task file it runs that one task; with
// no arguments it drives the persisted task graph in dependency order.
//
//	task → plan → implement → detect changes
//	     → { validate → review → gate → fix } → report
//
// The braces are a bounded fix loop (≤ quality.max_fix_cycles; exhaustion yields
// NEEDS_HUMAN). A run never commits, pushes, or merges.
func runRun(args []string, stdout, stderr io.Writer, d deps) int {
	opts, ok := parseRunArgs(args, stderr)
	if !ok {
		return exitUsage
	}
	d.modelClass = opts.modelClass
	var err error
	d.taskInputs, err = loadTaskInputs()
	if err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	if opts.taskArg != "" {
		return runSingleTask(opts.taskArg, stdout, stderr, d)
	}
	return runGraph(opts.planArg, opts.maxTasks, opts.parallelUnits, stdout, stderr, d)
}

// runUsage is the one-line usage for `sop run`.
const runUsage = "usage: sop run [--max-tasks N] [--parallel-units N] [--model-class small|medium|large] [PLAN.md | --task TASK.md]"

// runOptions are the parsed arguments of `sop run`.
type runOptions struct {
	planArg       string
	taskArg       string
	modelClass    string
	maxTasks      int
	parallelUnits int
}

// parseRunArgs parses "sop run [--model-class CLASS] [PLAN.md | --task TASK.md]":
// no arguments discovers the project plan, one argument names an execution PLAN,
// --task names a single task file, and --model-class overrides the model-routing
// class for this invocation.
func parseRunArgs(args []string, stderr io.Writer) (runOptions, bool) {
	var opts runOptions
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--task":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, runUsage)
				return runOptions{}, false
			}
			opts.taskArg = args[i+1]
			i++
		case strings.HasPrefix(a, "--task="):
			opts.taskArg = strings.TrimPrefix(a, "--task=")
		case a == "--model-class":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, runUsage)
				return runOptions{}, false
			}
			opts.modelClass = args[i+1]
			i++
		case strings.HasPrefix(a, "--model-class="):
			opts.modelClass = strings.TrimPrefix(a, "--model-class=")
		case a == "--max-tasks":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, runUsage)
				return runOptions{}, false
			}
			n, ok := parseMaxTasks(args[i+1])
			if !ok {
				fmt.Fprintf(stderr, "invalid --max-tasks value %q: want a positive integer\n%s\n", args[i+1], runUsage)
				return runOptions{}, false
			}
			opts.maxTasks = n
			i++
		case a == "--parallel-units":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, runUsage)
				return runOptions{}, false
			}
			n, ok := parseMaxTasks(args[i+1])
			if !ok {
				fmt.Fprintf(stderr, "invalid --parallel-units value %q: want a positive integer\n%s\n", args[i+1], runUsage)
				return runOptions{}, false
			}
			opts.parallelUnits = n
			i++
		case strings.HasPrefix(a, "--parallel-units="):
			raw := strings.TrimPrefix(a, "--parallel-units=")
			n, ok := parseMaxTasks(raw)
			if !ok {
				fmt.Fprintf(stderr, "invalid --parallel-units value %q: want a positive integer\n%s\n", raw, runUsage)
				return runOptions{}, false
			}
			opts.parallelUnits = n
		case strings.HasPrefix(a, "--max-tasks="):
			raw := strings.TrimPrefix(a, "--max-tasks=")
			n, ok := parseMaxTasks(raw)
			if !ok {
				fmt.Fprintf(stderr, "invalid --max-tasks value %q: want a positive integer\n%s\n", raw, runUsage)
				return runOptions{}, false
			}
			opts.maxTasks = n
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(stderr, "unknown flag %s\n%s\n", a, runUsage)
			return runOptions{}, false
		default:
			if opts.planArg != "" {
				fmt.Fprintln(stderr, runUsage)
				return runOptions{}, false
			}
			opts.planArg = a
		}
	}
	if opts.planArg != "" && opts.taskArg != "" {
		fmt.Fprintln(stderr, runUsage)
		return runOptions{}, false
	}
	if opts.taskArg != "" && opts.maxTasks > 0 {
		fmt.Fprintln(stderr, runUsage)
		return runOptions{}, false
	}
	if opts.taskArg != "" && opts.parallelUnits > 0 {
		fmt.Fprintln(stderr, "run: --parallel-units applies to the persisted task graph, not a single --task invocation")
		fmt.Fprintln(stderr, runUsage)
		return runOptions{}, false
	}
	return opts, true
}

// parseMaxTasks parses the --max-tasks value: a strictly positive integer. A
// non-positive, non-numeric, or blank value is rejected so the operator
// execution bound can never be silently ignored or treated as unlimited.
func parseMaxTasks(raw string) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// runSingleTask runs one task file through the local lifecycle.
func runSingleTask(file string, stdout, stderr io.Writer, d deps) int {
	dir, ok := projectDir(d.getwd, stderr)
	if !ok {
		return exitError
	}

	spec, err := loadTaskFile(dir, file)
	if err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	// execution_mode done declares a plan stage whose work already exists, so its
	// task is recorded as satisfied rather than executed. A single --task invocation
	// has nothing to record against, so the mode is rejected here instead of being
	// silently ignored (which would implement work the operator declared done).
	if spec.ExecutionMode.Done() {
		fmt.Fprintln(stderr, "run: `--task` always executes a task; execution_mode `done` applies to plan stages")
		return exitError
	}

	// A single --task run is an ordinary project run: materialize the documented
	// default configuration (which carries the validation policy) when the project
	// has none, exactly as a plan run does, so the change can be verified. Without
	// this, a configless --task run had no validation commands at all and could not
	// verify what it changed. It writes only the config template and the state
	// self-ignore; the ad-hoc task has no scheduler store to initialize.
	if _, cerr := config.LoadDir(dir); errors.Is(cerr, config.ErrNotFound) {
		if _, warnings, werr := ensureConfigTemplate(dir); werr != nil {
			fmt.Fprintf(stderr, "run: %v\n", werr)
			return exitError
		} else {
			reportWarnings(stderr, warnings)
		}
	}
	cfg, err := loadConfigOrDefault(dir)
	if err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	// One execution per project: the lease is held for this task's lifetime and the
	// holder is named when execution.lease is required and another execution has it.
	lease, err := executionLease(cfg, dir, executionlease.Owner{
		Kind:   executionlease.KindRun,
		TaskID: spec.ID,
		// The job id identifies a start-launched child, so the parent that launched it
		// can confirm which lease record belongs to the child it started.
		JobID: strings.TrimSpace(os.Getenv(JobEnvID)),
	}, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	defer lease.Release()
	routing, err := applyModelRouting(context.Background(), &cfg, d.modelClass)
	if err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	if err := applyRoutingEnabled(&d, cfg); err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	if err := applyEscalationEnabled(&d, cfg); err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	if err := applyReplanPolicy(&d, cfg); err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	if err := applyStageModels(context.Background(), &d, cfg); err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	// Carry the resolved evidence down to the lifecycle so the run records it.
	d.routing = routing
	applyCargoAgentTool(d, cfg)

	stack := resolveExecutionStack(cfg)
	printExecutionStack(stdout, dir, cfg, stack, routing)
	fmt.Fprintln(stdout)

	id := runID(spec)
	priorStage, _ := runpkg.Load(dir, id)
	rn, err := runpkg.New(dir, id)
	if err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	_ = rn.Write("task.md", spec.Render())

	a, err := d.newAgent(cfg.Agent.Harness, cfg.Agent.Provider, cfg.Agent.Model, cfg.Agent.Class)
	if err != nil {
		fmt.Fprintf(stderr, "run: %v\n", err)
		return exitError
	}
	if !d.routingEnabled {
		// The run-level/default selection is what executes only when the automatic
		// per-task router is off. With the router on, each task's final selection is
		// built, validated, and capability-guarded in applyTaskRouting instead, so the
		// default agent MUST NOT be rejected here (Phase 5.4 §36).
		if err := guardCapability(a, agent.Implement); err != nil {
			fmt.Fprintf(stderr, "run: %v\n", err)
			return exitError
		}
		if err := validateSelectedModel(context.Background(), cfg, routing); err != nil {
			fmt.Fprintf(stderr, "run: %v\n", err)
			return exitError
		}
	}

	baseCtx, stop := executionContext()
	defer stop()
	ctx := taskActivityContext(baseCtx, rn.Dir(), stdout, rn.State().ID, spec.Title)

	// Optional early JEV task-triage checkpoint (Phase 3). Single-task mode has no
	// scheduler store to requeue into, so a policy escalation stops with a clear
	// human boundary message instead of silently running the task. A disabled gate
	// is a strict no-op.
	sess := newRunSession()
	defer sess.warnEarlyJEVDown(stderr)
	tri := runEarlyGate(ctx, cfg, d, dir, spec, rn, runpkg.CheckpointTaskTriage)
	sess.noteEarlyJEV(tri)
	if tri.Escalate {
		fmt.Fprintf(stdout, "%s NEEDS_HUMAN (early JEV triage)\n  %s\n", rn.State().ID, tri.Reason)
		printParkedHumanGate(stdout, rn.State().ID, string(runpkg.WaitingForHuman), tri.Reason, "sop run --task "+file, false)
		return exitError
	}

	res, err := runAttempts(ctx, dir, cfg, a, d, spec, rn, sess, currentApprovalBoundary(rn, priorStage), tri, stdout)
	if ctxErr := ctx.Err(); ctxErr != nil {
		fmt.Fprintf(stdout, "%s interrupted: %v\n", rn.State().ID, ctxErr)
		return exitError
	}
	emitClassificationActivity(ctx, res.classification, res.decision)
	if err != nil {
		return failRun(rn, stderr, err)
	}
	code := emitRunSummary(stdout, dir, cfg, rn, res)
	// An ad-hoc `--task` run that stops at a human boundary names it too, but it has no
	// stored task, so there is no resolvable approval gate: it prints the boundary and
	// how to continue instead of a command that would fail.
	if humanBoundary(res.stage, res.classification, res.decision) {
		printParkedHumanGate(stdout, rn.State().ID, string(res.stage),
			firstNonBlank(firstReason(res.gate), res.classification.Reason), "sop run --task "+file, false)
	}
	return code
}

// lifeResult is the outcome of one local lifecycle.
type lifeResult struct {
	gate          quality.Result
	cycles        int
	stage         runpkg.Stage
	suite         testrunner.SuiteResult
	report        review.Report
	verifiedFirst bool
	satisfaction  *agent.CompletionEvidence
	// outcome is the objective-level acceptance verdict derived from the task
	// specification after the gate. It is nil when the task declared no objective;
	// it distinguishes PASS/LOCAL_DONE from verified completion and, when the
	// operator-enabled verdict gate (SOP-HARD-01) is ON, records the resolved local
	// lifecycle disposition on that verdict.
	outcome *outcomeArtifact
	perf    perf.Task
	// jevDoc is the JEV run artifact written during the lifecycle, or nil when
	// JEV did not run. It is diagnostic evidence referenced by the report; it is
	// never workflow state and never feeds a decision.
	jevDoc *jevRunDoc
	// jevPath is the repository-relative path of the persisted JEV artifact, so
	// the report can point a reader at it. Empty when JEV did not run.
	jevPath string
	// classification is the failure-fixability classification for a run that did
	// not pass. It is zero when the run passed (or before it has been computed).
	// It is diagnostic: it records WHY the lifecycle stopped and what disposition
	// it applied, and never overrides the gate's own decision.
	classification failure.Classification
	// decision is the risk-based autonomy decision applied to the classification:
	// the single authority on whether the failure is handled automatically or needs
	// a human. It is zero when the run passed. It is diagnostic evidence the driver
	// acts on; the classification alone never implies human approval.
	decision autonomy.Decision
	// modelSelection is the resolved, non-secret model-routing evidence for the
	// run, or nil when routing is inactive. It is diagnostic: it records which
	// class, provider, model, and layer the run used and why, and never feeds a
	// decision. When per-task routing applied, this is the task's own selection.
	modelSelection *model.Selection
	// routing is the per-task routing decision (Phase 3.5), or nil when no routing
	// applied. It records the class, the deterministic reasons, the resolved
	// selection, and the typed signals used. It is diagnostic evidence; it never
	// feeds a decision beyond the model choice it already recorded.
	routing *taskRouting
	// ctx is the canonical context the harness supplied to the agent for the last
	// implementation attempt. It is diagnostic evidence: the trace records its
	// summary, and nothing reads it back to drive a decision.
	ctx sopctx.Context
	// security is the optional security add-on evidence for this attempt. It is nil
	// when the add-on is disabled. It is recorded in the report and passed to the
	// existing quality gate; it never adds a second lifecycle.
	security *security.Scan
}

// executeLifecycle runs the lifecycle for spec, writing artifacts (including the
// report) into rn. It returns an error only for infrastructure failures
// (planner/agent/validation/review), which the caller records as a failed run; a
// deterministic gate failure is a normal result.
func executeLifecycle(ctx context.Context, dir string, cfg config.Config, a agent.Agent, d deps, spec *taskfile.Spec, rn *runpkg.Run, sess *runSession, approval failure.ApprovalBoundary, tri earlyGateResult, stdout io.Writer) (lifeResult, error) {
	// Invalidate any verdict recorded by a previous run or attempt before this
	// attempt can stop early. The acceptance verdict describes the LATEST attempt;
	// a run that stops before deriving one (no changes, a failed gate, an
	// infrastructure error, a human boundary) must not leave an earlier VERIFIED
	// visible to `sop verify`.
	if err := clearOutcomeArtifact(rn); err != nil {
		return lifeResult{}, err
	}
	// Persist the non-secret model-routing evidence before the lifecycle runs, so
	// the selected class/provider/model and why remain inspectable even when the
	// lifecycle stops early. It is diagnostic: nothing reads it back.
	if d.routing.Active {
		writeModelSelectionArtifact(rn, d.routing.Selection, stageModelDocs(cfg, d))
	}
	res, err := runStages(ctx, dir, cfg, a, d, spec, rn, sess, approval, tri, stdout)
	// Record lifecycle accounting before any early return, so a failed attempt is
	// counted too. Counts are absolute totals and the report id makes a repeat
	// idempotent; a write failure is surfaced rather than silently losing evidence.
	countsErr := recordLifecycleCounts(dir, rn, spec.ID, res)
	// A per-task routing decision (Phase 3.5) supersedes the run-level selection:
	// the task's own resolved class/provider/model is recorded, and a routing
	// artifact records the class, reasons, and typed signals. Both are diagnostic.
	if res.routing != nil {
		res.modelSelection = &res.routing.Selection
		writeModelSelectionArtifact(rn, res.routing.Selection, stageModelDocs(cfg, d))
		// Persist the routing decision and surface any contract violation (an
		// unknown version or source that failed closed at the store boundary) rather
		// than discarding it. The artifact is diagnostic only, so this never changes
		// the run's already-fixed decision; it is reported so a failed write is not
		// mistaken for success.
		//
		// An escalated attempt (Phase 5) never overwrites it: routing.json records what
		// the router FIRST chose, and an escalation is a different fact, recorded in
		// its own attempt record.
		if res.routing.Source != runpkg.RoutingSourceEscalation {
			if werr := writeRoutingDecisionArtifact(rn, rn.State().ID, res.routing); werr != nil {
				fmt.Fprintf(stdout, "warning: routing decision artifact not persisted: %v\n", werr)
			}
		}
	} else {
		res.modelSelection = modelSelectionDoc(d.routing)
	}
	// Optional external decision-evidence checkpoint (SEAM-004). It can only ADD
	// attention: it replaces a result's decision with a human boundary when a
	// configured, validated provider returns adverse evidence, and is a strict no-op
	// otherwise. It modifies res.decision only, never res.classification, res.gate, or
	// res.stage, so the bounded recovery/model-escalation loop — which reads the
	// classification, gate, and suite, never the decision — is unaffected: decision
	// evidence stays independent of execution-model routing.
	res = applyDecisionEvidence(ctx, cfg, d, spec, res, func(doc *decisionEvidenceDoc) {
		// Persist the sanitized SEAM-004 record when the checkpoint consulted a
		// configured provider. Observation is best-effort and never changes the result.
		writeDecisionEvidenceArtifact(rn, doc)
	})
	// Persist the failure classification and the autonomy decision beside the other
	// run artifacts before any early return, so a failure that stopped the lifecycle
	// is still recorded. They are diagnostic evidence: nothing reads them back to
	// drive a decision.
	if res.classification.Disposition != "" {
		writeClassificationArtifact(rn, res.classification, res.decision)
	}
	if err != nil {
		// Persist the trace for a stopped run too: its trajectory and the attached
		// classification are exactly what a reader needs. Best-effort observation.
		writeRunTrace(rn, res, cfg, runtrace.CollectorFromContext(ctx))
		// Return the partial result alongside the error so a caller can still act
		// on any classification the lifecycle attached before it stopped.
		return res, err
	}
	if countsErr != nil {
		return res, countsErr
	}

	if err := rn.Write("report.md", buildRunReport(spec, cfg, res)); err != nil {
		return res, fmt.Errorf("write run report: %w", err)
	}
	if err := writeOutcomeArtifact(rn, res.outcome); err != nil {
		return res, err
	}
	completion := ""
	var mutations *int
	if res.satisfaction != nil {
		completion = agent.AlreadySatisfied
		zero := 0
		mutations = &zero
	}
	writeRunJSON(rn, "report.json", runReportDoc{
		ID:                  rn.State().ID,
		Stage:               res.stage,
		Provider:            cfg.Agent.Provider,
		Engine:              cfg.Review.Engine,
		Decision:            res.gate.Decision,
		Reasons:             res.gate.Reasons,
		FixCycles:           res.cycles,
		ExecutionMode:       string(spec.ExecutionMode),
		VerifiedFirst:       res.verifiedFirst,
		Validation:          res.suite.Results,
		AlreadySatisfied:    res.satisfaction,
		Completion:          completion,
		RepositoryMutations: mutations,
		Findings:            res.report.Findings,
		// JEV is diagnostic evidence, reported in its own section and pointing at
		// the persisted artifact. It is separate from the validation and review
		// sections, which remain authoritative.
		JEV: jevReportSection(res.jevDoc, res.jevPath),
		// Security is the optional scanner evidence: verdict, coverage, content
		// identity, per-adapter executions, normalized findings, and provenance. It is
		// omitted when the add-on is disabled.
		Security: res.security,
		// ModelSelection is the non-secret model-routing evidence: the selected class,
		// provider, model, locality, layer, whether a fallback was used, and why. It is
		// omitted when model routing is inactive.
		ModelSelection: res.modelSelection,
		Routing:        routingDocFor(res.routing),
		Classification: classificationDoc(res.classification),
		Outcome:        res.outcome,
		Performance:    res.perf,
		GeneratedAt:    time.Now().UTC(),
	})
	// Persist the canonical structured run trace beside the report. It composes the
	// evidence already produced above; it is best-effort observation and never
	// changes the run outcome.
	writeRunTrace(rn, res, cfg, runtrace.CollectorFromContext(ctx))
	// Decision-memory capture. It runs after verification and after the report artifacts
	// exist, is idempotent, and is strictly best-effort: a capture failure is reported on
	// the console and never changes the task verdict or the run outcome.
	captureStarted := time.Now()
	captureReport, captureErr := captureOutcome(dir, cfg, spec.ID)
	writeMemoryCapture(rn, cfg, captureStarted, captureReport, captureErr, stdout)
	if captureErr != nil {
		fmt.Fprintf(stdout, "decision memory: capture failed (task verdict unchanged): %v\n", captureErr)
	}
	return res, nil
}

// autonomyDoc returns a pointer to the autonomy decision for the report, or nil
// when no decision was made (a passing run), so an existing PASS report is
// unchanged.
func autonomyDoc(d autonomy.Decision) *autonomy.Decision {
	if d.Action == "" {
		return nil
	}
	return &d
}

// classificationDoc returns a pointer to the classification for the report, or
// nil when the run passed (nothing failed to classify). The report omits a nil
// classification, so an existing PASS report is unchanged.
func classificationDoc(cls failure.Classification) *failure.Classification {
	if cls.Disposition == "" {
		return nil
	}
	return &cls
}

// writeClassificationArtifact persists the failure classification and the
// autonomy decision as the run's classification artifact. It embeds the
// classification at the top level, so existing readers of classification.json are
// unaffected, and adds the decision as provenance. It is best-effort: a write
// failure never changes the run outcome.
func writeClassificationArtifact(rn *runpkg.Run, cls failure.Classification, decision autonomy.Decision) {
	artifact := classificationArtifact{Classification: cls, Autonomy: autonomyDoc(decision)}
	data, err := json.MarshalIndent(artifact, "", "  ")
	if err != nil {
		return
	}
	_ = rn.Write("classification.json", string(append(data, '\n')))
}

// decisionEvidenceArtifactName is the sanitized SEAM-004 decision-evidence record
// written beside the other run artifacts. It carries no secrets and no raw model
// text.
const decisionEvidenceArtifactName = "decision-evidence.json"

// writeDecisionEvidenceArtifact persists the sanitized SEAM-004 decision-evidence
// record when the checkpoint consulted a configured provider (doc is nil
// otherwise). It records only the boundary outcome, the canonical choice and
// confidence when SOP accepted the result, and the baseline/final governance
// actions — never a prompt, model response, credential, endpoint, or path. It is
// best-effort observation: a write failure never changes the run decision.
func writeDecisionEvidenceArtifact(rn *runpkg.Run, doc *decisionEvidenceDoc) {
	if rn == nil || doc == nil {
		return
	}
	doc.RunID = string(rn.State().ID)
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return
	}
	_ = rn.Write(decisionEvidenceArtifactName, string(append(data, '\n')))
}

// retainedReviewSummary is recorded on a report that carries findings from an
// earlier review because REVIEW did not run for this cycle. It makes the
// carried-forward state explicit in the run artifacts.
const retainedReviewSummary = "REVIEW did not run for this cycle; the findings of the most recent executed review are carried forward because they remain unresolved."

// runStages performs the lifecycle for one task. An ordinary task runs plan →
// implement → (validate → review → gate → fix)*. A verify-first task runs the
// configured deterministic validation first and invokes the implementation agent
// only when that validation fails (or when there is nothing configured to
// verify). It returns the final result and writes the intermediate artifacts.
func runStages(ctx context.Context, dir string, cfg config.Config, a agent.Agent, d deps, spec *taskfile.Spec, rn *runpkg.Run, sess *runSession, approval failure.ApprovalBoundary, tri earlyGateResult, stdout io.Writer) (res lifeResult, err error) {
	reports := taskReportDeliverables(spec)
	// ctxSummary is the canonical context built for the last implementation attempt,
	// carried to the run trace. The harness owns its selection and limits; the model
	// never selects its own context.
	var ctxSummary sopctx.Context
	if rawOutputEvidence(spec) {
		_ = os.Setenv(envCommandEvidenceLog, filepath.Join(rn.Dir(), "command-evidence.jsonl"))
		defer func() { _ = os.Unsetenv(envCommandEvidenceLog) }()
	}
	if len(reports) > 0 {
		readDiff := d.readDiff
		d.readDiff = func(ctx context.Context, dir string) (string, error) {
			diff, err := readDiff(ctx, dir)
			if err != nil {
				return "", err
			}
			declared, err := git.New(dir).DiffFiles(ctx, reports...)
			return diff + declared, err
		}
	}
	rec := perf.NewRecorder(rn.State().ID)
	// trouting holds the per-task routing decision once it is made, so the deferred
	// assignment records it even when the lifecycle returns through a literal.
	var trouting *taskRouting
	defer func() {
		res.perf = rec.Task()
		res.perf.Tokens = perf.UsageFrom(ctx)
		_ = writeMetrics(rn, res.perf)
		res.routing = trouting
	}()

	// ar observes the lifecycle for the activity stream. It is nil when reporting
	// is disabled (or no consumer is registered), and every emit on it is a no-op,
	// so it never affects execution.
	ar := activity.FromContext(ctx)

	// Ordinary IMPLEMENT tasks need governed mutation or verified completion
	// evidence. That evidence may span earlier invocations of the same task.
	// A verify-first task proves acceptance with the configured validation (no
	// implementation agent of its own), and an execution_mode done stage's work is
	// declared already present, so neither requires a change here. The rule reads
	// only the task's declared execution mode; a model claim alone cannot waive it.
	changeRequired := !spec.ExecutionMode.VerifyFirst() && !spec.ExecutionMode.Done()

	// Risk-based verification (RBV-003): select the configured command set the gate
	// requires for this task's deterministic verification tier. Off by default, so the
	// full configured set runs exactly as it did before.
	vset := selectValidation(cfg, spec)
	// The tier also gates the optional JEV analysis (RBV-004): with risk-based
	// verification enabled, JEV runs only for the HIGH tier.
	tier := verificationTier(cfg, spec)

	var (
		plan       *planner.Plan
		diff       string
		sealed     *testrunner.SuiteResult // validation already run for a verify-first task
		failureCtx string

		// cycles counts the bounded fix cycles taken in this invocation. The gate,
		// the report, and the performance record read the same counter, so
		// "fix cycles: n/max" can never disagree with the recorded FIX count.
		cycles int
		// implMutation is SOP's OBSERVED mutation evidence for the ordinary
		// IMPLEMENT/FIX invocations, separate from accumulated task evidence.
		// Only harness-observed paths or invocation-scoped content changes count.
		// Narration, pre-existing dirty work, tool intent, a write
		// request, a test run, and a model-guessed git status are never evidence.
		implMutation     bool
		alreadySatisfied bool
		satisfaction     *agent.CompletionEvidence
		// Legacy providers may explicitly finish without changes. That completion
		// still needs actual, successful configured validation and the quality gate;
		// neither an empty suite nor an unverified ALREADY_SATISFIED claim suffices.
		legacyNoChange bool
		// pendingOutcome is a non-completed mutating (IMPLEMENT/FIX) outcome whose
		// disposition is deferred until SOP's own deterministic validation has run,
		// so structured build/test evidence outranks the agent's free-form summary.
		// It is cleared once the evidence is consumed.
		pendingOutcome *agent.Outcome
		pendingSource  string

		// validationRequired reports that this task deterministically requires
		// configured validation before it may pass (an ordinary mutating task whose
		// invocation changed the repository). validationConfigured reports whether any
		// validation command is configured. The gate reads both: a required and absent
		// validation set fails closed instead of passing an empty suite, and the
		// classification names it a configuration failure rather than an implementation
		// defect.
		validationRequired   bool
		validationConfigured bool
	)

	// Verification-first: run the configured deterministic validation before any
	// agent is invoked. A pass needs no agent at all; a failure is handed to the
	// implementation agent below; with nothing configured to run there is nothing
	// to verify, so the task takes the ordinary implementation path.
	if spec.ExecutionMode.VerifyFirst() {
		_ = rn.SetStage(runpkg.Validating)
		// The working-tree change identifies the validation inputs, so it is read
		// before validation: a reuse hit is then decided against the same tree the
		// suite would run against.
		diff, err = d.readDiff(ctx, dir)
		if err != nil {
			return lifeResult{}, fmt.Errorf("diff: %w", err)
		}
		// The task's change evidence is recorded before the agent-less validation,
		// so a verify-first pass still contributes to the task's accumulated
		// implementation evidence.
		recordTaskChanges(rn, changedFiles(diff), reports...)
		suite := sessionValidation(ctx, dir, sess.scope(cfg, vset, tier, rn), diff, rec, sess)
		switch {
		case len(suite.Results) == 0:
		case suite.Passed():
			sealed = &suite
			rec.AgentCallAvoided()
		default:
			failureCtx = validationFailureContext(suite)
		}
	}

	if sealed == nil {
		if d.resumeFrom == string(runpkg.Implementing) {
			// Resumed run: the PLAN stage already completed in the parked run, so it is NOT
			// repeated. Load the plan that run produced so earlier stages are preserved.
			prior, perr := loadPriorPlan(dir, rn)
			if perr != nil {
				return lifeResult{}, fmt.Errorf("planner resume: %w", perr)
			}
			plan = prior
		} else {
			// Plan (must not mutate the repository). An invalid execution graph is
			// returned to the agent for correction rather than failing the task; each
			// repair is a real agent call and is reported in the run metrics.
			_ = rn.SetStage(runpkg.Planning)
			ar.Emit(activity.StagePlan, "generating plan", "")
			stop := rec.Measure(perf.StagePlan)
			// The compiled plan's capability inventory is authoritative for this task-level
			// plan (SOP-PLANNER-CAP-001), so the planner records existing capabilities
			// instead of re-deriving them from task prose and does not promote a repository
			// discovery target to an external prerequisite. An ad-hoc/no-plan context is
			// empty and preserves the previous behavior.
			planAgent, perr := stageAgent(cfg, d, model.StagePlan, agent.Plan, a)
			if perr != nil {
				return lifeResult{}, fmt.Errorf("plan: %w", perr)
			}
			pctx := loadPlanContext(dir, spec.ID)
			if pctx.Project == "" {
				pctx.Project = cfg.Project.Name
			}
			plan, err = planner.New(planAgent).OnRepair(func(attempt int, cause error) {
				rec.PlanRepair()
				rec.AgentCall()
				fmt.Fprintf(stdout, "plan: invalid plan returned to the agent for correction (attempt %d): %v\n", attempt, cause)
			}).GenerateWithContext(ctx, d.taskInput(spec.ID, spec.Render()), pctx)
			stop()
			rec.AgentCall()
			if err != nil {
				return lifeResult{}, fmt.Errorf("plan: %w", err)
			}
			_ = rn.Write("plan.md", plan.RenderMarkdown())
		}

		// Implement: the agent edits the repository; its summary is recorded but Git
		// remains the authority on what changed. The input carries the deterministic
		// failure that made the agent necessary, and the previous attempt's outcome,
		// so it can address the blocker rather than repeat the request that stopped it.
		// Optional early JEV pre-execution checkpoint (Phase 3): analysis of the
		// proposed execution context immediately before implementation, after the
		// precheck and planning. It is analysis-only and a strict no-op unless
		// early_jev.gates.pre_execution is enabled. A policy escalation stops the
		// task at the existing human boundary; the lifecycle itself is unchanged.
		pre := runEarlyGate(ctx, cfg, d, dir, spec, rn, runpkg.CheckpointPreExecution)
		sess.noteEarlyJEV(pre)
		if pre.Escalate {
			_ = rn.SetStage(runpkg.WaitingForHuman)
			return lifeResult{
				gate:           fail(pre.Reason),
				stage:          runpkg.WaitingForHuman,
				classification: pre.Decision.Classification,
				decision:       pre.Decision,
			}, nil
		} else {
			// Deterministic per-task model routing (Phase 3.5). It runs immediately
			// before implementation, using the freshest evidence. It only selects the
			// model for the bounded implementation work: it never approves, blocks, or
			// bypasses a gate. A manual --model-class override always wins. Routing is
			// OFF by default, so this is a no-op unless enabled.
			ra, tr, rerr := applyTaskRouting(ctx, cfg, d, spec, tri, pre, a, stdout)
			if rerr != nil {
				return lifeResult{}, fmt.Errorf("model routing: %w", rerr)
			}
			if tr != nil {
				a, trouting = ra, tr
			}
		}

		// Optional early security-readiness probe (SEC-LEFT-003). It runs at the
		// existing pre-execution seam, before the implementation agent, and only
		// when the add-on is active. It is a read-only inspection that reuses the
		// same detection, selection, and capability classification `sop security
		// inspect` uses; it builds no adapter and runs no scanner. A required gate
		// that cannot be satisfied fails closed through the existing failure
		// classifier (SecurityScanFailure / Block); report-only and advisory
		// configurations emit diagnostics only and never block. A disabled add-on
		// is a strict no-op, so ordinary tasks are unchanged.
		if readiness := runSecurityReadiness(cfg, dir, stdout); readinessBlocks(readiness) {
			cls := failure.Classify(failure.Evidence{
				Source:          "SECURITY",
				SecurityFailed:  true,
				SecurityVerdict: "NOT_READY",
				SecurityReason:  readinessReason(readiness),
			})
			decision := decideAutonomy(cfg, cls)
			_ = rn.SetStage(runpkg.Failed)
			ar.Emit(activity.StageFailed, string(cls.Disposition), readinessReason(readiness))
			return lifeResult{
				gate:           fail(readinessReason(readiness)),
				stage:          runpkg.Failed,
				classification: cls,
				decision:       decision,
			}, nil
		}

		_ = rn.SetStage(runpkg.Implementing)
		ar.Emit(activity.StageImplement, "implementing", "")
		// The canonical context the harness supplies to the agent, built from evidence
		// it already holds. It is deterministic and model-free; the trace records its
		// summary and nothing reads it back to drive a decision.
		var ragCitations []string
		var advisoryCitations []string
		ctxSummary, ragCitations, advisoryCitations = implementContext(ctx, spec, plan, rn, cfg, trouting, failureCtx, d)
		// The Prompt Compiler (CTX-005) owns the structure of the model input: it turns
		// the canonical context, the prior attempt, and caller observations into
		// deterministic, bounded, provenance-carrying evidence. It invokes no model.
		var attemptBlock string
		if sig, had := rn.ReadAttempt(); had {
			attemptBlock = "A previous attempt at this task did not complete:\n\n" + sig
		}
		compiled := prompt.Compile(prompt.Input{
			Capability:         agent.Implement,
			Class:              promptClass(trouting, d),
			Task:               spec.Render(),
			Context:            ctxSummary,
			Attempt:            attemptBlock,
			Observations:       withPlannerDecisions(d.taskInputs[spec.ID], d.plannerEarlier, d.plannerAnswer),
			OutputRequirements: "Implement the plan in the working tree and summarize the changes.",
		})
		input := compiled.Evidence()
		// Prompt inclusion (RAG-SOP-003 4B-2B2a-3): refresh rag.json after the compiler
		// has applied its own budget, using exact citation identities.
		updateRAGPromptInclusion(rn, dir, spec.ID, input, ragCitations)
		updateAdvisoryInclusion(rn, dir, spec.ID, input, advisoryCitations)
		// Record the deterministic input size (canonical context and compiled prompt) for
		// this attempt. It is diagnostic measurement only (RBV-013): nothing reads it
		// back, and no value is inferred from text length.
		rec.InputAssembled(ctxSummary.Bytes(), compiled.Bytes)
		var before map[string]string
		if d.snapshotRepository != nil {
			before, err = d.snapshotRepository(ctx, dir)
			if err != nil {
				return lifeResult{}, fmt.Errorf("implement mutation baseline: %w", err)
			}
		}
		implStop := rec.Measure(perf.StageImplement)
		impl, err := a.Generate(ctx, agent.Request{
			Capability:          agent.Implement,
			AcceptanceCriteria:  spec.AcceptanceCriteria,
			ValidationCommands:  completionValidationCommands(cfg),
			Task:                spec.Render(),
			Input:               input,
			Deliverables:        reports,
			RawOutputEvidence:   rawOutputEvidence(spec),
			DiscoveryIterations: spec.DiscoveryIterations,
			OutputRequirements:  "Implement the plan in the working tree and summarize the changes.",
			// The planner is offered to the executor only when the operator enabled it, so a
			// model-driven executor can raise a planner question the lifecycle can continue.
			PlannerAvailable: cfg.Planner.Enabled,
		})
		implStop()
		rec.AgentCall()
		if err != nil {
			return lifeResult{}, fmt.Errorf("implement: %w", err)
		}
		rec.OutputProduced(len(impl.Content))
		_ = rn.WriteReply("implementation.md", impl.Content)
		alreadySatisfied = impl.VerifiedAlreadySatisfied && impl.Outcome != nil &&
			impl.Outcome.Status == agent.OutcomeCompleted && impl.Outcome.Completion == agent.AlreadySatisfied
		if alreadySatisfied {
			satisfaction = impl.Outcome.Evidence
		}
		// Record the invocation's observed changes as task-scoped evidence even when
		// it did not complete, so the next bounded invocation (and JEV) keeps the
		// implementation the task already produced.
		recordTaskChanges(rn, impl.ChangedFiles, reports...)

		// The working tree is read before a non-completed outcome is classified. SOP's
		// own deterministic validation runs against it below, and a structured build
		// or test result outranks the agent's free-form summary: an in-progress edit
		// that broke the build is a compiler error, not an unexplained human boundary.
		diff, err = d.readDiff(ctx, dir)
		if err != nil {
			return lifeResult{}, fmt.Errorf("diff: %w", err)
		}
		paths, observed, err := invocationChanges(ctx, dir, d, before, impl.ChangedFiles, diff, reports...)
		if err != nil {
			return lifeResult{}, fmt.Errorf("implement mutation observation: %w", err)
		}
		recordTaskChanges(rn, paths, reports...)
		_ = rn.Write("diff.patch", diff)

		implMutation = observed
		// The legacy no-change completion is for providers that cannot report what
		// they changed. One that reports it changed nothing (a non-nil empty list)
		// must prove an already-done task through ALREADY_SATISFIED instead: a bare
		// "completed" with existing files and green tests once passed a feature
		// that was never written.
		legacyNoChange = impl.Outcome != nil && impl.Outcome.Status == agent.OutcomeCompleted &&
			!impl.Outcome.ChangesExpected && impl.Outcome.Completion == "" && impl.ChangedFiles == nil

		// Structured planner request raised by the executor during implementation: SOP
		// persists the question and parks THIS run. It is not a human gate.
		if impl.Outcome != nil && impl.Outcome.Status == agent.OutcomeNeedsPlanner {
			if _, perr := raisePlannerQuestion(dir, spec.ID, impl.Outcome.Planner); perr != nil {
				return lifeResult{}, perr
			}
			_ = rn.SetStage(runpkg.WaitingForPlanner)
			return lifeResult{stage: runpkg.WaitingForPlanner, cycles: cycles, gate: quality.Result{Decision: quality.Continue, Reasons: []string{"planner question raised"}}}, nil
		}

		if impl.Outcome != nil && impl.Outcome.Status != agent.OutcomeCompleted {
			if implMutation {
				// Changes were left behind: defer the disposition until the configured
				// validation has run, so a broken build the invocation introduced is
				// classified from evidence rather than from prose.
				pendingOutcome, pendingSource = impl.Outcome, "IMPLEMENT"
			} else {
				// Nothing changed, so there is nothing to validate: the outcome's own
				// signal stands (a budget/no-change exhaustion is a continuation).
				return outcomeResult(ctx, cfg, rn, "IMPLEMENT", impl.Outcome, cycles, approval), nil
			}
		}

		// A claimed change with no current or accumulated task evidence is a failure.
		// A final invocation may instead verify earlier governed work; leave that
		// evidence available to validation/review/JEV without calling it a new change.
		changesExpected := impl.Outcome == nil || impl.Outcome.ChangesExpected
		if !implMutation && changesExpected && !alreadySatisfied && len(taskChangeEvidence(rn, reports...)) == 0 {
			_ = rn.SetStage(runpkg.Failed)
			ar.Emit(activity.StageFailed, "FAIL", "no repository changes")
			return noChangesFailure(cfg, "IMPLEMENT", "agent reported successful implementation but produced no repository changes"), nil
		}
	} else {
		// Verification-first pass: no agent produced a change, so there is nothing
		// for this task to review. The working tree was already read for the
		// validation identity; record it for the report.
		_ = rn.Write("diff.patch", diff)
	}

	// verifiedFirst marks the fast path: the deterministic validation passed and no
	// implementation agent ran.
	verifiedFirst := sealed != nil

	maxCycles := cfg.Quality.MaxFixCycles
	// The autonomy policy governs whether the bounded fix loop may run at all: a
	// conservative level that withholds automatic fixes hands the failure to the
	// driver (which applies the same policy) instead of mutating the repository.
	autoPolicy := cfg.AutonomyPolicy()
	var suite testrunner.SuiteResult
	var report review.Report
	var gate quality.Result
	// securityScan is the latest security stage evidence. It is nil when the add-on
	// is disabled, and the report/gate read only the final attempt's evidence.
	var securityScan *security.Scan
	// retainedReviewFindings holds the findings of the most recent EXECUTED
	// review. REVIEW is the resolution path: it runs against the current code and
	// its result replaces this set. When REVIEW does not run for a cycle (an empty
	// working-tree diff, a verify-first pass, or a failed validation), the retained
	// findings are carried into the gate, so a cycle without REVIEW can never
	// silently clear a blocking finding that REVIEW raised earlier.
	var retainedReviewFindings []review.Finding
	var jevEv *jevRunEvidence
	// jevDoc holds the persisted JEV artifact for the final iteration so the
	// report can reference it. It is written at the quality seam below, where JEV
	// evidence is produced, and is always the latest result of the run.
	var jevDoc *jevRunDoc

	for {
		if sealed != nil {
			// The verification-first pre-check already ran the validation.
			suite = *sealed
			sealed = nil
		} else {
			// Validate: deterministic, fail-fast. Uncompilable changes never reach review.
			_ = rn.SetStage(runpkg.Validating)
			suite = sessionValidation(ctx, dir, sess.scope(cfg, vset, tier, rn), diff, rec, sess)
		}

		// A non-completed mutating outcome is classified on the deterministic
		// validation evidence just produced, never on the agent's prose alone. When
		// SOP's own build/test result confirms a fixable failure, the ambiguous
		// outcome is dropped and the existing fix loop repairs it (the gate below is
		// red, so the loop runs and review/JEV are skipped). Otherwise the outcome's
		// disposition — a continuation, a retry, or a genuine human boundary — is
		// reported, with the deterministic evidence folded in.
		if pendingOutcome != nil {
			class := pendingClassification(cfg, suite, pendingSource, pendingOutcome, cycles, approval)
			if class.Disposition == failure.AutoFix {
				pendingOutcome = nil
			} else {
				return pendingResult(ctx, cfg, rn, pendingOutcome, class, cycles), nil
			}
		}

		// Review only when validation passed, there is something to review, and the
		// change came from an implementation: a verify-first pass made no change of
		// its own, so there is nothing for this task to review.
		report = review.Report{}
		// reviewRan records whether REVIEW executed for THIS cycle, so a cycle that
		// skipped it can carry the previous findings forward instead of clearing them.
		reviewRan := false
		if rawOutputEvidence(spec) {
			if ierr := injectCapturedEvidence(dir, reports, rn.Dir()); ierr != nil {
				return lifeResult{}, fmt.Errorf("captured evidence: %w", ierr)
			}
		}
		// The task required a change and this provider reported none, with no
		// earlier task evidence and no ALREADY_SATISFIED proof: there is nothing of
		// the task's own to review, so the bounded no-change verdict applies now,
		// before review would fail on an empty scope.
		if suite.Passed() && changeRequired && !verifiedFirst && !implMutation && !alreadySatisfied &&
			!legacyNoChange && len(taskChangeEvidence(rn, reports...)) == 0 {
			class := failure.Classify(failure.Evidence{Source: "IMPLEMENT", ChangeRequired: true, MutationObserved: false})
			return noChangesCompletion(cfg, rn, class), nil
		}
		if suite.Passed() && !verifiedFirst && strings.TrimSpace(diff) != "" {
			// The review input is restricted to the task's OWN change set: the
			// invocation-scoped changed files (rn.ChangedFiles(), recorded by
			// recordTaskChanges from invocationChanges) unioned with the declared
			// deliverables (reports). The whole working tree is never reviewed, so an
			// unrelated pre-existing modification cannot leak into the review.
			scope := newReviewScope(rn.ChangedFiles(), reports, reports...)
			// A legitimate no-change completion (the invocation completed without
			// requiring a change, or it proved ALREADY_SATISFIED) has nothing of its own
			// to review: the dirty entries in the working tree are only unrelated
			// pre-existing modifications. That is the "no changes to review" case, not a
			// fail-closed one, so review is skipped for exactly this invocation. When the
			// task instead required a change and no task-owned path can be established,
			// the seam fails closed rather than reviewing the whole tree.
			nothingOfOwn := !changeRequired || legacyNoChange || alreadySatisfied
			if !scope.empty() || !nothingOfOwn {
				reviewDiff, serr := reviewInput(ctx, dir, scope, diff, changeRequired, !nothingOfOwn, reports...)
				if serr != nil {
					return lifeResult{}, fmt.Errorf("review: %w", serr)
				}
				// The applied planner decision is part of the review context on a resumed run: the
				// reviewer must be able to see that the delegated scope question was answered by the
				// planner, not decided unilaterally. It is appended AFTER task-input selection (so a
				// caller override still leads) and is a strict no-op when no answer is present, keeping
				// a non-planner run's input byte-identical.
				reviewTask := withPlannerDecisions(d.taskInput(spec.ID, spec.Render()), d.plannerEarlier, d.plannerAnswer)
				reviewKey := reviewIdentity(cfg.Review.Engine, reviewTask, reviewDiff)
				if cached, ok := sess.cachedReview(reviewKey); ok {
					rec.ReviewReused()
					report = cached
					reviewRan = true
				} else {
					_ = rn.SetStage(runpkg.Reviewing)
					ar.Emit(activity.StageReview, "reviewing changes", "")
					provider, perr := reviewProvider(cfg, d)
					if perr != nil {
						return lifeResult{}, fmt.Errorf("review: %w", perr)
					}
					revStop := rec.Measure(perf.StageReview)
					report, err = provider.Review(ctx, review.Request{Task: reviewTask, Diff: reviewDiff})
					revStop()
					rec.ReviewRun()
					if err != nil {
						if review.IsMalformedOutput(err) {
							// Explicit run-level classification of a malformed REVIEW
							// response. This is a bounded outcome that is never a pass: it
							// maps deterministically to the existing human boundary,
							// distinct from the generic fail-closed infrastructure error.
							// The provider's retained Report (every finding that parsed
							// with a valid severity) is preserved, so a genuine
							// HIGH/CRITICAL finding emitted beside the malformed output is
							// still surfaced and still blocks at its severity.
							return malformedOutputResult(cfg, rn, err), nil
						}
						return lifeResult{}, fmt.Errorf("review: %w", err)
					}
					sess.cacheReview(reviewKey, report)
					reviewRan = true
				}
			}
		}

		// REVIEW is the resolution path. When it ran, its result becomes the retained
		// set; when it did not run, the retained findings still stand and must reach
		// the gate. A cycle without REVIEW therefore cannot clear a blocking finding.
		if reviewRan {
			retainedReviewFindings = report.Findings
		} else if len(retainedReviewFindings) > 0 {
			report.Findings = retainedReviewFindings
			report.Summary = retainedReviewSummary
		}

		// Optional JEV analysis runs at the quality seam: after validation and
		// review have produced their evidence and before the gate decides. It is
		// read-only and add-only — with JEV disabled it is a no-op, so the gate sees
		// exactly what it saw before. A blocking JEV finding fails the gate and enters
		// the same bounded fix loop below; after a fix, validation, review, and JEV
		// all rerun before the gate is evaluated again. JEV invocation metrics are
		// recorded on rec as diagnostics only; they never influence the gate.
		//
		// JEV is a POST-validation engineering review: it runs only once the
		// deterministic basic validation is green. While a build/test/lint check is
		// red, the failure is deterministic and auto-fixable; running the (expensive)
		// model analysis against a known-broken tree would only add latency and noise,
		// and the pending fix would invalidate it. After the fix reruns validation,
		// JEV runs then. The evidence is cleared each iteration so a red validation
		// never leaves the gate weighing a stale JEV result.
		//
		// The task-scoped change evidence accumulated across this task's invocations
		// (not only this one) is handed to JEV, so a no-change final invocation still
		// reviews the implementation the task produced earlier.
		//
		// JEV analyses a CHANGE. A verify-first pass makes no change of its own (there may
		// be no working-tree diff at all), so there is nothing for JEV to analyse and it
		// is skipped — exactly as review is skipped for a verify-first pass. This mirrors
		// the review guard and avoids invoking JEV against an empty diff (which could only
		// waste a model call or fail closed, blocking an otherwise-complete task). A task
		// that did produce a change still runs JEV; the task-scoped change evidence is
		// supplied to it when it exists. Non-verify-first runs are unchanged.
		jevEv = nil
		if suite.Passed() && shouldRunJEV(cfg, tier) && !verifiedFirst {
			jevEv = runOptionalJEV(ctx, cfg, d, spec, rn, diff, suite, report, dir, rec)

			// Persist the JEV result as a run artifact beside the other diagnostics,
			// so results are available after the run. Persistence is best-effort and
			// never changes the run outcome; the same document is referenced by the
			// report. It is diagnostic evidence only: nothing here is read back to
			// drive a decision.
			jevDoc = persistedJEVDoc(rn, jevEv)
		}

		// A task that deterministically requires a change and actually changed the
		// repository must have validation configured before it may pass; otherwise the
		// empty suite would be mistaken for a passing verification.
		validationRequired = changeRequired && (implMutation || len(taskChangeEvidence(rn, reports...)) > 0)
		validationConfigured = validate.Enabled(cfg.Validation)
		// PostgreSQL integration requirement (RAG-SOP-004): derived from the changed
		// paths only; configured means a CLASSIFIED integration command exists.
		postgresRequired := validationRequired && quality.PostgresIntegrationRequired(changedFiles(diff))
		postgresConfigured := validate.PostgresConfigured(cfg.Validation)
		postgresPassed := hasCategory(suite, testrunner.PostgresIntegration) && categoryPassed(suite, testrunner.PostgresIntegration)

		// Optional security add-on: run configured adapters at the existing quality
		// seam. Report-only records evidence as an advisory; required mode blocks on
		// FAIL/INDETERMINATE through the single quality gate below. The add-on is a
		// strict no-op when disabled.
		securityScan = nil
		if cfg.SecurityGateActive() {
			securityScan, err = runSecurityGate(ctx, cfg, dir, spec, rn)
			if err != nil {
				return lifeResult{}, fmt.Errorf("security: %w", err)
			}
		}

		gate = quality.Evaluate(cfg.Quality, quality.Input{
			BuildPassed:  categoryPassed(suite, testrunner.Build),
			TestPassed:   categoryPassed(suite, testrunner.UnitTest),
			LintRequired: hasCategory(suite, testrunner.Lint),
			LintPassed:   categoryPassed(suite, testrunner.Lint),
			Unresolved:   report.Findings,
			FixCycles:    cycles,
			JEV:          jevEv.gateEvidence(),

			ValidationRequired:   validationRequired,
			ValidationConfigured: validationConfigured,
			PostgresRequired:     postgresRequired,
			PostgresConfigured:   postgresConfigured,
			PostgresPassed:       postgresPassed,
			Security:             securityGateEvidence(cfg, securityScan),
		})
		ar.Emit(activity.StageQuality, string(gate.Decision), "")

		// Persist validation, review, and gate evidence as soon as the gate is
		// evaluated, not only after the loop. A later FIX cycle that fails before it
		// re-validates must not erase the evidence explaining why the gate failed:
		// the blocking review findings and the gate's own reasons must survive so
		// the failure is diagnosable. These are diagnostics; nothing reads them back.
		writeRunJSON(rn, "validation.json", suite)
		writeRunJSON(rn, "review.json", report)
		writeRunJSON(rn, "gate.json", gate)

		// A failing check is actionable in its own right: the bounded repair loop must
		// run for it, not only for blocking review findings. A blocking JEV finding
		// is actionable the same way and enters this same loop (it is not a second
		// fix lifecycle: same stage, same budget, same counter). Review is skipped
		// when validation fails, so without this a broken build or test would never
		// reach a fix at all. The loop still stops when the gate passes, the fix
		// budget is spent, or nothing is left to act on.
		validationFailed := !suite.Passed()
		actionable := quality.BlockingFindings(cfg.Quality.FailOn, report.Findings) +
			quality.JEVBlockingFindings(cfg.Quality.JEVFailOn(), jevEv.gateEvidence())
		if gate.Decision != quality.Fail || cycles >= maxCycles || (!validationFailed && actionable == 0) {
			break
		}
		if !autoPolicy.AutoFix {
			// The configured autonomy level withholds automatic fixes: stop here and
			// let the driver's autonomy decision apply (it will require a human).
			break
		}

		// Fix, then re-validate and re-review (regression protection).
		_ = rn.SetStage(runpkg.Fixing)
		ar.Emit(activity.StageFix, "applying fix", "")
		cycles++
		rec.FixCycle()
		var before map[string]string
		if d.snapshotRepository != nil {
			before, err = d.snapshotRepository(ctx, dir)
			if err != nil {
				return lifeResult{}, fmt.Errorf("fix mutation baseline: %w", err)
			}
		}
		// The same applied decision is carried into the fix context. The ordering matches the
		// review site: task-input selection/overrides are applied to the base fix context first,
		// and the applied planner decision is appended LAST so it is never displaced by an
		// override. It is a strict no-op when no planner answer is present.
		fixInput := withPlannerDecisions(
			d.taskInput(spec.ID, fixContext(
				plan.RenderMarkdown(), report, suite, diff,
				jevEv, cfg.Quality.JEVFailOn())),
			d.plannerEarlier, d.plannerAnswer)
		// Record this fix attempt's input size (RBV-013). A fix does not build a canonical
		// context, so only the prompt size is recorded; the context size keeps its
		// largest value from the implementation attempt. Metadata only.
		rec.InputAssembled(0, len(fixInput))
		fixStop := rec.Measure(perf.StageFix)
		fix, err := a.Generate(ctx, agent.Request{
			Capability:          agent.Fix,
			AcceptanceCriteria:  spec.AcceptanceCriteria,
			ValidationCommands:  completionValidationCommands(cfg),
			Task:                spec.Render(),
			Input:               fixInput,
			Deliverables:        reports,
			RawOutputEvidence:   rawOutputEvidence(spec),
			DiscoveryIterations: spec.DiscoveryIterations,
			OutputRequirements:  "Fix the failing checks and blocking findings in the working tree and summarize the changes.",
		})
		fixStop()
		rec.AgentCall()
		if err != nil {
			return lifeResult{}, fmt.Errorf("fix: %w", err)
		}
		rec.OutputProduced(len(fix.Content))
		_ = rn.WriteReply(fmt.Sprintf("fix-%d.md", cycles), fix.Content)
		// A later fix invalidates an earlier already-satisfied verdict. Only the
		// current proof can be used; a run that implemented changes is not a
		// zero-mutation completion merely because its final FIX needed no edit.
		alreadySatisfied = false
		satisfaction = nil
		if !implMutation && fix.VerifiedAlreadySatisfied && fix.Outcome != nil && fix.Outcome.Status == agent.OutcomeCompleted && fix.Outcome.Completion == agent.AlreadySatisfied {
			alreadySatisfied = true
			satisfaction = fix.Outcome.Evidence
		}
		legacyNoChange = fix.Outcome != nil && fix.Outcome.Status == agent.OutcomeCompleted &&
			!fix.Outcome.ChangesExpected && fix.Outcome.Completion == "" && fix.ChangedFiles == nil
		recordTaskChanges(rn, fix.ChangedFiles, reports...)

		// Re-read the working tree after the fix so the next classification sees what
		// the fix actually produced.
		diff, err = d.readDiff(ctx, dir)
		if err != nil {
			return lifeResult{}, fmt.Errorf("diff: %w", err)
		}
		paths, fixMutation, err := invocationChanges(ctx, dir, d, before, fix.ChangedFiles, diff, reports...)
		if err != nil {
			return lifeResult{}, fmt.Errorf("fix mutation observation: %w", err)
		}
		recordTaskChanges(rn, paths, reports...)
		implMutation = implMutation || fixMutation

		if fix.Outcome != nil && fix.Outcome.Status != agent.OutcomeCompleted {
			if fixMutation {
				// A fix that did not complete is not trusted on its own prose: re-validate
				// the tree and let structured evidence decide. The pending check at the top
				// of the loop then either continues the deterministic repair or reports the
				// outcome's disposition (a tool-budget exhaustion is a continuation).
				pendingOutcome, pendingSource = fix.Outcome, "FIX"
				continue
			}
			return withVerification(outcomeResult(ctx, cfg, rn, "FIX", fix.Outcome, cycles, approval), suite, report), nil
		}

		if !fixMutation && !alreadySatisfied && !legacyNoChange {
			_ = rn.SetStage(runpkg.Failed)
			ar.Emit(activity.StageFailed, "FAIL", "no repository changes")
			return withVerification(noChangesFailure(cfg, "FIX", "agent reported a fix but produced no repository changes"), suite, report), nil
		}
		_ = rn.Write("diff.patch", diff)
	}

	// Completion is task-scoped; mutation attribution is invocation-scoped. Prior
	// governed work remains available to the independent quality/JEV gate. Legacy
	// no-change completion requires actual green validation, not just model prose
	// or a vacuously passing empty suite. Explicit ALREADY_SATISFIED still requires
	// the trusted harness proof above. Missing evidence uses the existing bounded
	// IMPLEMENT_NO_CHANGES continuation, never an artificial mutation or PASS.
	// Green validation only proves the existing code builds: a declared
	// deliverable that does not exist proves the work is not already done, so a
	// no-change claim against a missing deliverable is never a validated pass.
	validatedNoChange := legacyNoChange && len(suite.Results) > 0 && suite.Passed() &&
		len(missingDeliverables(spec, dir)) == 0
	if gate.Decision == quality.Pass && changeRequired && !verifiedFirst && !implMutation && !alreadySatisfied &&
		len(taskChangeEvidence(rn, reports...)) == 0 && !validatedNoChange {
		class := failure.Classify(failure.Evidence{Source: "IMPLEMENT", ChangeRequired: true, MutationObserved: false})
		return noChangesCompletion(cfg, rn, class), nil
	}

	// Classify the gate failure and apply the configured autonomy policy before the
	// stage is finalized, so the run report and the driver's recovery decision
	// record why the lifecycle stopped, what disposition it applied, and whether a
	// human is required. A pass has no failure to classify or decide.
	var class failure.Classification
	var decision autonomy.Decision
	if gate.Decision != quality.Pass {
		ev := verificationEvidence(cfg, suite, report, cycles, jevEv, approval, securityScan)
		ev.ValidationRequired = validationRequired
		ev.ValidationConfigured = validationConfigured
		class = failure.Classify(ev)
		decision = decideAutonomy(cfg, class)
	}

	stage := runpkg.Passed
	switch {
	case decision.Action == autonomy.ActionTerminal:
		// Bounded automation exhausted: a terminal automation state, not a human
		// boundary, even though the quality gate labeled the exhausted fix loop a
		// human decision. It reports the effective action.
		stage = runpkg.Failed
		ar.Emit(activity.StageFailed, string(decision.Action), firstReason(gate))
	default:
		switch gate.Decision {
		case quality.Fail:
			stage = runpkg.Failed
			ar.Emit(activity.StageFailed, string(gate.Decision), firstReason(gate))
		case quality.NeedsHuman:
			stage = runpkg.WaitingForHuman
			ar.Emit(activity.StageBlocked, string(gate.Decision), firstReason(gate))
		case quality.Continue:
			// Never produced by Evaluate, but a continuation must not be mistaken for a
			// pass if a future gate verdict returns one.
			stage = runpkg.Failed
			ar.Emit(activity.StageClassify, string(gate.Decision), firstReason(gate))
		default:
			ar.Emit(activity.StageComplete, string(gate.Decision), "")
		}
	}
	if gate.Decision != quality.Pass {
		satisfaction = nil
	}
	_ = rn.SetStage(stage)
	// Derive the objective-level verdict and resolve the local lifecycle through
	// the operator-enabled verdict gate (SOP-HARD-01). deriveGatedOutcome is the
	// single production call site for the gate: with the flag OFF (the default) it
	// records nothing extra, so the lifecycle is unchanged; with the flag ON it
	// records the resolved disposition (and any observable waiver denial) on the
	// artifact before it is persisted and rendered.
	return lifeResult{
		gate:           gate,
		cycles:         cycles,
		stage:          stage,
		suite:          suite,
		report:         report,
		verifiedFirst:  verifiedFirst,
		satisfaction:   satisfaction,
		outcome:        deriveGatedOutcome(cfg, spec, dir, gate),
		jevDoc:         jevDoc,
		jevPath:        jevArtifactRef(dir, rn),
		classification: class,
		decision:       decision,
		ctx:            ctxSummary,
		security:       securityScan,
	}, nil
}

// malformedOutputResult classifies a malformed REVIEW response as an explicit
// human boundary at the run level. It is reached only through the explicit
// review.IsMalformedOutput(err) check at the run-level review caller, so the
// classification does not depend on the generic fail-closed infrastructure
// fallback.
//
// A malformed review response is a bounded outcome that is never a pass: no
// valid report could be obtained, so a human must inspect the raw response and
// decide how to proceed. The provider's retained Report — every finding that
// parsed with a valid severity alongside the malformed one — is preserved in the
// result, so a genuine HIGH/CRITICAL finding still surfaces through the review
// report and still blocks at its severity.
//
// The classification is constructed deterministically (NEEDS_HUMAN, high
// confidence) rather than derived from the raw response text, so the routing to
// the human boundary can never depend on incidental words inside the malformed
// model output. The existing human-approval boundary and severity thresholds are
// unchanged: the result is mapped to the WAITING_FOR_HUMAN stage and a
// NEEDS_HUMAN gate, and the retained report is carried verbatim.
func malformedOutputResult(cfg config.Config, rn *runpkg.Run, err error) lifeResult {
	reason := "the review response could not be parsed into a valid report; a human decision is required"
	var report review.Report
	var mo *review.ErrMalformedOutput
	if errors.As(err, &mo) {
		report = mo.Report
		if detail := strings.TrimSpace(mo.Error()); detail != "" {
			reason = detail
		}
	}
	cls := failure.Classification{
		Kind:        failure.Unknown,
		Disposition: failure.NeedsHuman,
		Confidence:  failure.High,
		Reason:      reason,
	}
	decision := decideAutonomy(cfg, cls)
	stage := runpkg.WaitingForHuman
	gate := quality.Result{Decision: quality.NeedsHuman, Reasons: []string{reason}}
	if decision.Action == autonomy.ActionTerminal {
		// The configured autonomy policy withholds even the human boundary's
		// automation: report the effective terminal action, exactly as the
		// gate-failure path does, so an operator is never told a human is required
		// when the policy has exhausted automation.
		stage = runpkg.Failed
		gate = quality.Result{Decision: quality.Fail, Reasons: []string{reason}}
	}
	_ = rn.SetStage(stage)
	return lifeResult{
		gate:           gate,
		stage:          stage,
		report:         report,
		classification: cls,
		decision:       decision,
	}
}

// verificationEvidence builds the structured evidence for a deterministic gate
// failure: which configured check failed, the blocking findings that remain, the
// fix budget, and whether JEV failed closed, so the classifier can decide whether
// the failure is safely auto-fixable, a bounded continuation, or has exhausted its
// bounded budget. A JEV analysis failure is a bounded, non-human signal: it is
// recorded so the classification preserves its reason instead of falling through
// to an "unknown" human boundary.
func verificationEvidence(cfg config.Config, suite testrunner.SuiteResult, report review.Report, cycles int, jevEv *jevRunEvidence, approval failure.ApprovalBoundary, securityScan *security.Scan) failure.Evidence {
	buildFailed := hasCategory(suite, testrunner.Build) && !categoryPassed(suite, testrunner.Build)
	testFailed := hasCategory(suite, testrunner.UnitTest) && !categoryPassed(suite, testrunner.UnitTest)
	lintFailed := hasCategory(suite, testrunner.Lint) && !categoryPassed(suite, testrunner.Lint)
	ev := failure.Evidence{
		Source:           "VALIDATE",
		Approval:         approval,
		BuildFailed:      buildFailed,
		TestFailed:       testFailed,
		LintFailed:       lintFailed,
		Detail:           verificationDetail(suite),
		BlockingFindings: quality.BlockingFindings(cfg.Quality.FailOn, report.Findings),
		FixCycles:        cycles,
		MaxFixCycles:     cfg.Quality.MaxFixCycles,
	}
	// A required security scan that did not pass is an explicit deterministic
	// failure. Report-only evidence stays advisory and never reaches this path.
	if sec := securityGateEvidence(cfg, securityScan); sec != nil && sec.Required {
		if verdict := strings.ToUpper(strings.TrimSpace(sec.Verdict)); verdict != "PASS" {
			ev.SecurityFailed = true
			ev.SecurityVerdict = verdict
			ev.SecurityReason = sec.Reason
		}
	}
	// A fail-closed JEV is an analysis/provider failure, not a human decision. Its
	// authoritative reason is carried through so the classification and the report
	// say the task is blocked because JEV could not produce a valid result.
	if jevEvidence := jevEv.gateEvidence(); jevEvidence != nil && jevEvidence.FailClosed {
		ev.JEVFailed = true
		ev.JEVReason = jevEvidence.Reason
	}
	// Required test coverage is only "missing" when nothing else failed: a build
	// failure that skipped the tests is a compiler error, not a coverage gap.
	if cfg.Quality.RequiresTests() && !hasCategory(suite, testrunner.UnitTest) && !buildFailed && !testFailed && !lintFailed {
		ev.TestsMissing = true
	}
	// Only the blocking ones, the same rule the gate and the fix loop already use
	// (quality.JEVSeverityPriority over the fail_on severities). A fail-closed JEV is
	// handled above as an analysis failure, not a finding.
	ev.BlockingFindings += quality.JEVBlockingFindings(cfg.Quality.JEVFailOn(), jevEv.gateEvidence())
	return ev
}

// pendingClassification classifies a non-completed mutating (IMPLEMENT/FIX)
// outcome against SOP's own deterministic validation result, so a structured build
// or test failure outranks the agent's free-form summary. It reuses the classifier's
// fixed evidence precedence: a red `go build` is a compiler error even when the
// agent's summary is empty, and the bounded fix budget still applies.
func pendingClassification(cfg config.Config, suite testrunner.SuiteResult, source string, outcome *agent.Outcome, cycles int, approval failure.ApprovalBoundary) failure.Classification {
	return failure.Classify(failure.Evidence{
		Source:       source,
		Outcome:      outcome,
		Approval:     approval,
		BuildFailed:  hasCategory(suite, testrunner.Build) && !categoryPassed(suite, testrunner.Build),
		TestFailed:   hasCategory(suite, testrunner.UnitTest) && !categoryPassed(suite, testrunner.UnitTest),
		LintFailed:   hasCategory(suite, testrunner.Lint) && !categoryPassed(suite, testrunner.Lint),
		Detail:       verificationDetail(suite),
		FixCycles:    cycles,
		MaxFixCycles: cfg.Quality.MaxFixCycles,
	})
}

// verificationDetail returns a short, bounded diagnostic for the first failing
// validation check (for example the compiler error line from a red `go build`), so
// a report states the concrete failure instead of relying on the agent's summary.
// It returns "" when every check passed or produced no output.
func verificationDetail(suite testrunner.SuiteResult) string {
	for _, r := range suite.Results {
		if r.Status == testrunner.Pass {
			continue
		}
		if out := strings.TrimSpace(firstNonBlank(r.Stderr, r.Stdout)); out != "" {
			return fmt.Sprintf("%s `%s`: %s", r.Category, r.Command, boundedDetail(out))
		}
		return fmt.Sprintf("%s `%s`: %s", r.Category, r.Command, r.Status)
	}
	return ""
}

// boundedDetail keeps a validation diagnostic short enough for a one-line reason.
func boundedDetail(out string) string {
	const maxLen = 400
	out = strings.Join(strings.Fields(out), " ")
	if len(out) <= maxLen {
		return out
	}
	// Trim to a rune boundary so the diagnostic never ends mid-character.
	cut := maxLen
	for cut > 0 && !utf8.RuneStart(out[cut]) {
		cut--
	}
	return out[:cut] + "…"
}

// firstNonBlank returns the first argument that carries non-whitespace text.
func firstNonBlank(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// emitRunSummary prints the run's outcome and returns the process exit code.
func emitRunSummary(stdout io.Writer, dir string, cfg config.Config, rn *runpkg.Run, res lifeResult) int {
	// The displayed outcome is the effective one: a terminal autonomy decision
	// (bounded automation exhausted) is reported as a failure, not as the gate's
	// human label, so an operator is never told a human is required when none is.
	outcome := res.gate.Decision
	if res.decision.Action == autonomy.ActionTerminal {
		outcome = quality.Fail
	}
	fmt.Fprintf(stdout, "run %s: %s\n", rn.State().ID, outcome)
	if res.verifiedFirst {
		fmt.Fprintln(stdout, "verified first: the configured validation passed; no implementation agent was invoked")
	}
	for _, reason := range res.gate.Reasons {
		fmt.Fprintf(stdout, "  - %s\n", reason)
	}
	for _, advisory := range res.gate.Advisories {
		fmt.Fprintf(stdout, "  advisory: %s\n", advisory)
	}
	fmt.Fprintf(stdout, "fix cycles: %d/%d\n", res.cycles, cfg.Quality.MaxFixCycles)
	writeClassification(stdout, res.classification, res.decision)
	writeAutonomySummary(stdout, res.decision)
	if res.perf.Measured() {
		fmt.Fprintf(stdout, "performance: %s\n", res.perf.Line())
	}

	// JEV reporting: a concise read-only projection of the persisted JEV result,
	// so a user can tell whether JEV executed, see blocking findings with their
	// severity and source location, reach non-blocking findings, and locate the
	// report. It renders nothing when JEV did not run (res.jevDoc == nil), so a
	// disabled/absent JEV leaves the CLI output exactly as it was before. It is
	// diagnostic output only and never workflow state.
	writeJEVReport(stdout, res.jevDoc, cfg.Quality.JEVFailOn(), res.jevPath)

	if rel := relDir(dir, rn.Dir()); rel != "" {
		fmt.Fprintf(stdout, "report: %s/report.md\n", rel)
	}
	writeOutcomeSummary(stdout, res.outcome)
	if res.gate.Decision == quality.Pass {
		if cfg.Human.RequiresApprovalBeforeCommit() {
			fmt.Fprintln(stdout, "human approval required before commit; completed locally without committing.")
		} else {
			fmt.Fprintln(stdout, "completed locally without committing (commit with sop commit).")
		}
		return exitOK
	}
	return exitError
}

// writeClassification prints the failure classification for a run that did not
// pass: the disposition SOP applied, the failure kind, the confidence, and the
// reason. It renders nothing for a passing run (an empty classification), so a
// PASS leaves the CLI output unchanged. It is diagnostic output: the disposition
// describes what the lifecycle already decided, it never decides anything.
func writeClassification(w io.Writer, cls failure.Classification, d autonomy.Decision) {
	if cls.Disposition == "" {
		return
	}
	// The autonomy decision is authoritative over the classifier's conservative
	// label, so the disposition shown is the effective one: a bounded automation
	// exhaustion reads TERMINAL rather than the classifier's NEEDS_HUMAN.
	disposition := string(cls.Disposition)
	if d.Action == autonomy.ActionTerminal {
		disposition = string(autonomy.ActionTerminal)
	}
	fmt.Fprintf(w, "classification: %s (%s, %s)\n", disposition, cls.Kind, cls.Confidence)
	if reason := strings.TrimSpace(cls.Reason); reason != "" {
		fmt.Fprintf(w, "  reason: %s\n", reason)
	}
}

// writeAutonomySummary prints the autonomy decision beneath the classification, so
// a reader sees the risk, the level, the resulting action, and why. It renders
// nothing when no decision was made (a passing run).
func writeAutonomySummary(w io.Writer, d autonomy.Decision) {
	if d.Action == "" {
		return
	}
	fmt.Fprintf(w, "autonomy: %s risk=%s decision=%s\n", strings.ToUpper(string(d.Level)), d.Risk, d.Action)
	if reason := strings.TrimSpace(d.Reason); reason != "" {
		fmt.Fprintf(w, "  reason: %s\n", reason)
	}
}

// fail builds a FAIL result carrying a single reason.
func fail(reason string) quality.Result {
	return quality.Result{Decision: quality.Fail, Reasons: []string{reason}}
}

// withVerification carries the validation results and review findings that sent the
// lifecycle into a fix cycle onto a result that ends during that cycle. Without them the
// run report reads "validation NOT RUN" and "No findings" while gate.json still records
// the unresolved findings. It changes no decision: the gate and classification are kept.
func withVerification(r lifeResult, suite testrunner.SuiteResult, report review.Report) lifeResult {
	r.suite = suite
	r.report = report
	return r
}

// noChangesFailure is the terminal result for SOP's own deterministic verdict that a
// mutating invocation claimed success while producing no repository change. The
// verdict is CLASSIFIED (failure.NoChangesProduced) rather than left empty, so the
// failure is reported like any other and the bounded recovery policy (Phase 5) may
// escalate it to a stronger model. The AUTO_FIX disposition is an automatically
// actionable failure, so with recovery off the existing lifecycle path is unchanged:
// the task still stops and is blocked at the existing boundary.
func noChangesFailure(cfg config.Config, source, reason string) lifeResult {
	cls := failure.Classify(failure.Evidence{Source: source, NoChangesProduced: true})
	return lifeResult{gate: fail(reason), stage: runpkg.Failed, classification: cls, decision: decideAutonomy(cfg, cls)}
}

// noChangesCompletion is the authoritative finalization for a change-requiring
// IMPLEMENT task whose invocation completed against an unchanged repository with
// the configured validation green. It is NOT a pass and NOT a hard failure: the
// verdict is a retryable continuation, reported with the existing vocabulary as
// termination=no_changes, diagnostic=IMPLEMENT_NO_CHANGES, outcome=CONTINUE, so
// the driver's existing bounded requeue path continues the work on a fresh
// invocation. It is deliberately distinct from the no-progress guard's
// IMPLEMENT_NO_PROGRESS (five consecutive non-mutating turns) and shares no
// second mechanism with it; the model's changes_expected is recorded as evidence
// and is never consulted here.
func noChangesCompletion(cfg config.Config, rn *runpkg.Run, cls failure.Classification) lifeResult {
	decision := decideAutonomy(cfg, cls)
	reason := cls.Reason
	// The existing continuation path reports a retryable disposition as CONTINUE at
	// the FAILED stage, exactly as an agent-requested requeue does, so the driver
	// requeues through the same bounded recovery path rather than inventing a new
	// one.
	_ = rn.SetStage(runpkg.Failed)
	return lifeResult{
		gate:           quality.Result{Decision: quality.Continue, Reasons: []string{reason}},
		stage:          runpkg.Failed,
		classification: cls,
		decision:       decision,
	}
}

// firstReason returns the gate's first reason, or "" when there is none. It is
// the short, single-line detail the activity stream attaches to a terminal
// event; the full reasons remain in the run report.
func firstReason(gate quality.Result) string {
	if len(gate.Reasons) == 0 {
		return ""
	}
	return gate.Reasons[0]
}

// emitOutcomeActivity reports a non-completed agent outcome on the activity
// stream. A resumable continuation (a retryable disposition) is reported as a
// CLASSIFY event carrying the disposition, so it is visibly distinct from a human
// boundary (BLOCKED) and a hard failure (FAILED): the operator sees SOP will
// continue on its own.
func emitOutcomeActivity(ar *activity.Recorder, outcome *agent.Outcome, class failure.Classification) {
	if class.Retryable() {
		ar.Emit(activity.StageClassify, string(class.Disposition), string(class.Kind))
		return
	}
	if outcome.Status == agent.OutcomeNeedsHuman {
		ar.Emit(activity.StageBlocked, string(outcome.Status), "")
		return
	}
	ar.Emit(activity.StageFailed, string(outcome.Status), "")
}

// emitClassificationActivity reports a non-empty failure classification and the
// autonomy decision on the activity stream carried by ctx. It is a no-op when
// reporting is disabled or the run passed (an empty classification).
func emitClassificationActivity(ctx context.Context, cls failure.Classification, decision autonomy.Decision) {
	if cls.Disposition == "" {
		return
	}
	activity.FromContext(ctx).Emit(activity.StageClassify, string(cls.Disposition), string(cls.Kind))
	emitAutonomyActivity(ctx, decision)
}

// The outcome-result helpers map a non-completed agent outcome to a run result and
// report it on the activity stream. SOP owns the lifecycle, so the failure
// classifier's evidence decides the disposition rather than the status label alone:
// an outcome that is a resumable continuation (budget/no-change exhaustion, a
// transient provider failure) is NOT a human boundary even though the harness
// labels it needs_human to request a requeue. Such an outcome is reported as
// CONTINUE so the operator sees SOP will continue on its own, and the driver
// requeues it through the existing bounded recovery path. Only a genuine human
// boundary (approval, safety, ambiguity) becomes NEEDS_HUMAN; any other reported
// failure becomes FAIL. A reported outcome is never treated as success. The
// classification is attached to the result, so the driver applies the same
// disposition logic it applies to a deterministic gate failure.

// outcomeReason is the short human-readable reason for a non-completed outcome:
// its explicit reason, then its summary, then its status label, so a report always
// explains why the invocation stopped.
func outcomeReason(outcome *agent.Outcome) string {
	reason := outcome.Reason
	if reason == "" {
		reason = outcome.Summary
	}
	if reason == "" {
		reason = string(outcome.Status)
	}
	return reason
}

// outcomeResult classifies a non-completed agent outcome from its own evidence
// alone and maps it to a run result. Use it when no deterministic validation
// evidence exists (for example a no-change invocation).
func outcomeResult(ctx context.Context, cfg config.Config, rn *runpkg.Run, source string, outcome *agent.Outcome, cycles int, approval failure.ApprovalBoundary) lifeResult {
	class := failure.Classify(failure.Evidence{Source: source, Outcome: outcome, Approval: approval})
	emitOutcomeActivity(activity.FromContext(ctx), outcome, class)
	return classifiedOutcome(cfg, rn, outcome, class, cycles)
}

// pendingResult maps a non-completed mutating outcome that SOP has re-classified
// with its own deterministic validation evidence. A structured, exhausted
// deterministic failure is a genuine boundary regardless of the agent's own status
// label, so it takes the same stage the gate-failure path uses; every other
// disposition keeps the outcome's own status mapping (a continuation, a retry, or
// a hard failure).
func pendingResult(ctx context.Context, cfg config.Config, rn *runpkg.Run, outcome *agent.Outcome, class failure.Classification, cycles int) lifeResult {
	emitOutcomeActivity(activity.FromContext(ctx), outcome, class)
	if class.Kind == failure.AutoFixExhausted {
		decision := decideAutonomy(cfg, class)
		reason := outcomeReason(outcome)
		stage := runpkg.WaitingForHuman
		gate := quality.Result{Decision: quality.NeedsHuman, Reasons: []string{reason}}
		if decision.Action == autonomy.ActionTerminal {
			stage = runpkg.Failed
			gate = quality.Result{Decision: quality.Fail, Reasons: []string{reason}}
		}
		_ = rn.SetStage(stage)
		return lifeResult{gate: gate, cycles: cycles, stage: stage, classification: class, decision: decision}
	}
	return classifiedOutcome(cfg, rn, outcome, class, cycles)
}

// classifiedOutcome maps an already-classified non-completed outcome to a run
// result. The autonomy policy — not the raw disposition or the harness's status
// label — decides whether a human is required, so the classification carries the
// disposition the driver acts on. A resumable continuation of a needs_human
// outcome is reported as CONTINUE (never NEEDS_HUMAN); a genuine human boundary is
// NEEDS_HUMAN; any other reported failure becomes FAIL.
func classifiedOutcome(cfg config.Config, rn *runpkg.Run, outcome *agent.Outcome, class failure.Classification, cycles int) lifeResult {
	reason := outcomeReason(outcome)
	// A no-progress stop is recoverable exactly once. The recovery journal is the
	// durable evidence that the checkpoint retry was already spent, so this
	// invocation is the terminal classification rather than another retry.
	if class.Kind == failure.NoProgress && priorNoProgressRecoveries(rn) > 0 {
		class.Disposition = failure.Block
		class.Reason = "bounded no-progress recovery exhausted: " + class.Reason
	}
	decision := decideAutonomy(cfg, class)

	if outcome.Status == agent.OutcomeNeedsHuman && class.Retryable() {
		// A resumable continuation: the invocation did not finish, but no human
		// decision is required. Report CONTINUE (never NEEDS_HUMAN), mirroring the
		// gate-failure path where a retryable disposition is a non-pass result.
		_ = rn.SetStage(runpkg.Failed)
		return lifeResult{gate: quality.Result{Decision: quality.Continue, Reasons: []string{reason}}, cycles: cycles, stage: runpkg.Failed, classification: class, decision: decision}
	}
	// A BLOCK disposition (a bounded no-progress stop) is neither a resumable
	// continuation nor a human decision: it must NOT park the run at
	// WAITING_FOR_HUMAN, because the approval subsystem treats that stage as a
	// genuine human boundary and would create an approve/decline gate.
	if outcome.Status == agent.OutcomeNeedsHuman && class.Disposition != failure.Block {
		_ = rn.SetStage(runpkg.WaitingForHuman)
		return lifeResult{gate: quality.Result{Decision: quality.NeedsHuman, Reasons: []string{reason}}, cycles: cycles, stage: runpkg.WaitingForHuman, classification: class, decision: decision}
	}
	_ = rn.SetStage(runpkg.Failed)
	return lifeResult{gate: quality.Result{Decision: quality.Fail, Reasons: []string{reason}}, cycles: cycles, stage: runpkg.Failed, classification: class, decision: decision}
}

// failRun marks the run failed, reports the stage error, and returns the error
// exit code.
func failRun(rn *runpkg.Run, stderr io.Writer, err error) int {
	_ = rn.SetStage(runpkg.Failed)
	fmt.Fprintf(stderr, "run: %v\n", err)
	return exitError
}

// loadConfigOrDefault returns the project configuration, falling back to the
// built-in defaults when no configuration file exists.
func loadConfigOrDefault(dir string) (config.Config, error) {
	loaded, err := config.LoadDir(dir)
	if err == nil {
		if _, err := applyModelRouting(context.Background(), loaded, ""); err != nil {
			return config.Config{}, err
		}
		return *loaded, nil
	}
	if errors.Is(err, config.ErrNotFound) {
		cfg := config.Default()
		if _, err := applyModelRouting(context.Background(), &cfg, ""); err != nil {
			return config.Config{}, err
		}
		// A configless project still honors the documented security environment,
		// including its enabled-block defaults. With no environment value this is a
		// strict no-op and the add-on stays disabled.
		if err := config.ResolveSecurityEnv(&cfg); err != nil {
			return config.Config{}, err
		}
		return cfg, nil
	}
	return config.Config{}, err
}

// boundedValidationStream bounds one validation stream included in a model
// prompt to the canonical context limit, so a failing check that streams a huge
// diagnostic cannot make the prompt unbounded. It cuts on a rune boundary and
// marks the cut.
func boundedValidationStream(s string) string {
	limit := sopctx.DefaultLimits().MaxBytes
	if limit <= 0 || len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + fmt.Sprintf("\n… [truncated %d bytes]", len(s)-cut)
}

// validationFailureContext renders the deterministic validation failure that made
// an implementation agent necessary, so a verify-first task's agent starts from
// the actual failure instead of rediscovering it.
func validationFailureContext(suite testrunner.SuiteResult) string {
	var b strings.Builder
	b.WriteString("# Validation failed\n\nThe configured validation did not pass, so an implementation is required.\n")
	for _, r := range suite.Results {
		if r.Status == testrunner.Pass {
			continue
		}
		fmt.Fprintf(&b, "\n- %s %s `%s`\n", r.Status, r.Category, r.Command)
		for _, stream := range []string{r.Stdout, r.Stderr} {
			if out := strings.TrimSpace(stream); out != "" {
				fmt.Fprintf(&b, "\n```\n%s\n```\n", boundedValidationStream(redactDiagnosticText(out)))
			}
		}
	}
	return b.String()
}

// rawOutputEvidence reports whether a task's contract explicitly requires raw
// command output in its deliverable. It reads the declared acceptance criteria and
// deliverables — task data — never the artifact content, so it is not a prose
// heuristic over the produced report.
// envCommandEvidenceLog names the file the agent appends captured command evidence
// to (JSONL). SOP sets it for a task that requires raw output, to a path inside the
// task's run directory, so the captured evidence is SOP-owned; it is unset for every
// other task, so nothing is captured needlessly.
const envCommandEvidenceLog = "SOP_COMMAND_EVIDENCE_LOG"

// rawOutputEvidence reports whether a task's contract explicitly requires raw
// command output in its deliverable.
func rawOutputEvidence(spec *taskfile.Spec) bool {
	for _, item := range append(append([]string{}, spec.AcceptanceCriteria...), spec.Deliverables...) {
		if strings.Contains(strings.ToLower(item), "raw output") {
			return true
		}
	}
	return false
}

// fixContext renders the bounded context a fix is given: the plan, the
// deterministic validation failure that still stands (when a check failed), the
// blocking review findings, the actionable JEV findings (when JEV ran), and the
// current diff. The existing sections keep their order; the JEV section is a
// distinct block appended after the failure/review evidence and before the diff.
func fixContext(plan string, report review.Report, suite testrunner.SuiteResult, diff string, jev *jevRunEvidence, jevFailOn []string) string {
	var b strings.Builder
	b.WriteString("# Plan\n\n")
	b.WriteString(strings.TrimSpace(plan))
	if !suite.Passed() {
		b.WriteString("\n\n")
		b.WriteString(validationFailureContext(suite))
	}
	b.WriteString("\n\n# Blocking findings\n\n")
	for _, f := range report.Findings {
		location := f.File
		if f.Line > 0 {
			location = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		fmt.Fprintf(&b, "- %s %s — %s: %s\n", f.Severity, location, f.Title, f.Detail)
	}
	if section := jev.findingsSection(jevFailOn); section != "" {
		b.WriteString("\n")
		b.WriteString(section)
	}
	b.WriteString("\n# Current diff\n\n")
	b.WriteString(diff)
	return b.String()
}

// loadTaskFile reads a task file, resolving a relative path against the project
// directory.
func loadTaskFile(dir, arg string) (*taskfile.Spec, error) {
	path := arg
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, arg)
	}
	return taskfile.Load(path)
}

// runID derives a stable run id from the task file, falling back to a timestamp
// when the file has no id.
func runID(spec *taskfile.Spec) string {
	if id := strings.TrimSpace(spec.ID); id != "" {
		return id
	}
	return "run-" + time.Now().UTC().Format("20060102-150405")
}

// categoryPassed reports whether a category's check passed. A category that did
// not run (not configured, or not reached due to fail-fast) is not treated as a
// failure here; a build failure is what stops the suite.
func categoryPassed(suite testrunner.SuiteResult, category testrunner.Category) bool {
	for _, r := range suite.Results {
		if r.Category == category {
			return r.Status == testrunner.Pass
		}
	}
	return true
}

// hasCategory reports whether the suite contained a check of the category.
func hasCategory(suite testrunner.SuiteResult, category testrunner.Category) bool {
	for _, r := range suite.Results {
		if r.Category == category {
			return true
		}
	}
	return false
}

// timedValidation runs the configured validation and records its stage time, its
// per-category durations, and one validation execution. It is the single place a
// suite is measured, so counts and timings cannot drift from where validation runs.
func timedValidation(ctx context.Context, dir string, v config.Validation, rec *perf.Recorder) testrunner.SuiteResult {
	// Announce the validation commands before they run, so a slow suite is
	// visible as it runs rather than only after it returns.
	ar := activity.FromContext(ctx)
	for _, check := range validate.Checks(v) {
		ar.Emit(activity.StageValidate, check.Command, "")
	}
	stop := rec.Measure(perf.StageValidation)
	suite := validate.Run(ctx, dir, v)
	stop()
	rec.ValidationRun()
	for _, r := range suite.Results {
		rec.AddValidation(validationCategory(r.Category), r.Duration)
	}
	return suite
}

// sessionValidation runs the configured validation, reusing a prior passing result
// when the command set and working-tree change are unchanged. It is the single
// place the reuse decision is made, so the cache and the run cannot drift.
func sessionValidation(ctx context.Context, dir string, v config.Validation, diff string, rec *perf.Recorder, sess *runSession) testrunner.SuiteResult {
	key := validationIdentity(v, diff)
	if suite, ok := sess.cachedValidation(key); ok {
		rec.ValidationReused()
		return suite
	}
	suite := timedValidation(ctx, dir, v, rec)
	sess.cacheValidation(key, suite)
	return suite
}

// validationCategory maps a runner category to the performance model's categories.
func validationCategory(c testrunner.Category) string {
	switch c {
	case testrunner.UnitTest, testrunner.IntegrationTest:
		return perf.CategoryTest
	case testrunner.Lint:
		return perf.CategoryLint
	default:
		return perf.CategoryBuild
	}
}

// writeMetrics persists a task's performance record beside its other run
// artifacts. Metrics are diagnostic only and are never read back to drive a
// decision.
func writeMetrics(rn *runpkg.Run, t perf.Task) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return rn.Write("metrics.json", string(append(data, '\n')))
}

// writeRunJSON writes a JSON artifact best-effort; artifacts never change the
// run's outcome.
func writeRunJSON(rn *runpkg.Run, name string, v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	_ = rn.Write(name, string(append(data, '\n')))
}

// modelSelectionDoc returns the persistable, non-secret model-routing evidence
// for a run, or nil when routing is inactive. model.Selection carries no
// credential, so the artifact never records a secret.
func modelSelectionDoc(routing model.Result) *model.Selection {
	if !routing.Active {
		return nil
	}
	sel := routing.Selection
	return &sel
}

// writeModelSelectionArtifact persists the resolved model-routing evidence as a
// versioned run artifact beside report.json, so the selected class/provider/model,
// the layer that chose it, whether a fallback was used, and why are all durable. It
// is written before the lifecycle so it survives a run that stops early. It is
// evidence only: nothing reads it back to drive a decision.
func writeModelSelectionArtifact(rn *runpkg.Run, sel model.Selection, stages map[string]runpkg.StageModel) {
	art := runpkg.ModelSelectionArtifact{
		SchemaVersion:  runpkg.ModelSelectionVersion,
		Class:          string(sel.Class),
		Provider:       sel.Provider,
		Model:          sel.Model,
		Locality:       string(sel.Locality),
		LocalitySource: string(sel.LocalitySource),
		Source:         string(sel.Source),
		Fallback:       sel.Fallback,
		Reason:         sel.Reason,
		Stages:         stages,
	}
	// Fail closed on an unsupported version rather than persist an artifact a
	// consumer cannot interpret. The write itself stays best-effort, like the other
	// run artifacts: it never changes the run's outcome.
	if err := art.Validate(); err != nil {
		return
	}
	writeRunJSON(rn, "model-selection.json", art)
}

// relDir returns target relative to base when possible, else target.
func relDir(base, target string) string {
	if rel, err := filepath.Rel(base, target); err == nil {
		return rel
	}
	return target
}

// runReportDoc is the machine-readable run report.
type runReportDoc struct {
	Completion          string                    `json:"completion,omitempty"`
	RepositoryMutations *int                      `json:"repository_mutations,omitempty"`
	AlreadySatisfied    *agent.CompletionEvidence `json:"already_satisfied,omitempty"`
	ID                  string                    `json:"id"`
	Stage               runpkg.Stage              `json:"stage"`
	Provider            string                    `json:"provider"`
	Engine              string                    `json:"review_engine"`
	Decision            quality.Decision          `json:"decision"`
	Reasons             []string                  `json:"reasons"`
	FixCycles           int                       `json:"fix_cycles"`
	ExecutionMode       string                    `json:"execution_mode"`
	VerifiedFirst       bool                      `json:"verified_first"`
	Validation          []testrunner.Result       `json:"validation"`
	Findings            []review.Finding          `json:"findings"`
	// JEV is the JEV diagnostic evidence section: a distinct, attributed summary
	// of the JEV result that points at the persisted artifact. It is separate
	// from Validation and Findings, which remain authoritative, and is omitted
	// when JEV did not run.
	JEV *jevReportDoc `json:"jev,omitempty"`
	// Security is the optional security scanner evidence, omitted when the add-on is
	// disabled. It is diagnostic evidence for the configured tools and scope, not a
	// proof that the repository has no vulnerabilities.
	Security *security.Scan `json:"security,omitempty"`
	// Performance is the task's timing/count record: diagnostic metadata only,
	// never an input to a decision.
	Performance perf.Task `json:"performance"`
	// ModelSelection is the non-secret model-routing evidence for the run: the
	// selected class, provider, model, locality, the layer that chose them,
	// whether a fallback was used, and why. It is omitted when model routing is
	// inactive, so a run without routing is unchanged.
	ModelSelection *model.Selection `json:"model_selection,omitempty"`
	// Routing is the per-task routing decision (Phase 3.5): the class, source,
	// deterministic reasons, the resolved provider/model, and the typed signals
	// used. It is omitted when no routing decision was recorded.
	Routing *routingDoc `json:"routing,omitempty"`
	// Classification is the failure-fixability classification for a run that did
	// not pass: the kind, the disposition SOP applied, and the reason. It is
	// omitted for a passing run, so an existing PASS report is unchanged.
	Classification *failure.Classification `json:"classification,omitempty"`
	// Outcome is the objective-level acceptance verdict derived from the task
	// specification (VERIFIED/PARTIAL/HOLD). It is omitted when the task declared no
	// objective, so an existing PASS report is unchanged.
	Outcome     *outcomeArtifact `json:"outcome,omitempty"`
	GeneratedAt time.Time        `json:"generated_at"`
}

// buildRunReport renders the human-readable report.
func buildRunReport(spec *taskfile.Spec, cfg config.Config, res lifeResult) string {
	var b strings.Builder
	heading := strings.TrimSpace(spec.ID)
	if title := strings.TrimSpace(spec.Title); title != "" {
		heading += " — " + title
	}
	fmt.Fprintf(&b, "# Run: %s\n\n", heading)
	fmt.Fprintf(&b, "- Provider: `%s`\n", cfg.Agent.Provider)
	fmt.Fprintf(&b, "- Review engine: `%s`\n", cfg.Review.Engine)
	fmt.Fprintf(&b, "- Stage: `%s`\n", res.stage)
	fmt.Fprintf(&b, "- Fix cycles: %d/%d\n", res.cycles, cfg.Quality.MaxFixCycles)
	if res.satisfaction != nil {
		b.WriteString("\n- Completion: ALREADY_SATISFIED\n- Repository mutations: 0\n")
		for _, item := range res.satisfaction.Acceptance {
			fmt.Fprintf(&b, "- Acceptance: %s — inspected %s\n", item.Criterion, strings.Join(item.Paths, ", "))
		}
	}
	if res.verifiedFirst {
		b.WriteString("- Execution: `verify-first` (validation passed; no implementation agent invoked)\n")
	}
	fmt.Fprintf(&b, "- Gate: `%s`\n", res.gate.Decision)
	for _, advisory := range res.gate.Advisories {
		fmt.Fprintf(&b, "- Advisory: %s\n", advisory)
	}
	writeOutcomeReport(&b, res.outcome)
	b.WriteString("\n")
	writeModelSelectionReport(&b, res.modelSelection)
	writeRoutingReport(&b, routingDocFor(res.routing))

	b.WriteString("## Task\n\n")
	b.WriteString(strings.TrimSpace(spec.Render()))
	b.WriteString("\n\n## Validation\n\n")
	if len(res.suite.Results) == 0 {
		writeNoValidationResults(&b, cfg)
	} else {
		for _, r := range res.suite.Results {
			fmt.Fprintf(&b, "- %s %s `%s`\n", r.Status, r.Category, r.Command)
		}
	}

	b.WriteString("\n## Review\n\n")
	report := res.report
	if len(report.Findings) == 0 {
		if s := strings.TrimSpace(report.Summary); s != "" {
			b.WriteString(s + "\n")
		} else {
			b.WriteString("No findings.\n")
		}
	} else {
		for _, f := range report.Findings {
			location := f.File
			if f.Line > 0 {
				location = fmt.Sprintf("%s:%d", f.File, f.Line)
			}
			fmt.Fprintf(&b, "- %s %s — %s\n", f.Severity, location, f.Title)
		}
	}

	// JEV is reported in its own section, after Review and before Gate, so a
	// reader can tell the JEV diagnostic evidence apart from validation and
	// review. It is rendered only when JEV ran.
	if section := renderJEVSection(res.jevDoc, res.jevPath); section != "" {
		b.WriteString("\n")
		b.WriteString(section)
	}

	// Security is optional evidence from the configured scanner adapters. It is
	// rendered only when the add-on ran; a disabled add-on leaves the report
	// unchanged.
	if res.security != nil {
		b.WriteString("\n## Security\n\n")
		fmt.Fprintf(&b, "- Verdict: `%s`\n", res.security.Verdict)
		fmt.Fprintf(&b, "- Coverage: `%s`\n", res.security.Coverage)
		fmt.Fprintf(&b, "- Mode: `%s`\n", res.security.Policy.Mode)
		if res.security.Content.Commit != "" {
			fmt.Fprintf(&b, "- Commit: `%s`\n", res.security.Content.Commit)
		}
		if res.security.Content.Dirty {
			fmt.Fprintf(&b, "- Content digest: `%s` (dirty)\n", res.security.Content.Digest)
		}
		for _, adapter := range res.security.Adapters {
			fmt.Fprintf(&b, "- Adapter `%s` (%s): `%s`, coverage `%s`\n", adapter.AdapterID, adapter.Category, adapter.Status, adapter.Coverage)
		}
		fmt.Fprintf(&b, "- Findings: %d (suppressed %d)\n", res.security.Metrics.Findings, res.security.Metrics.Suppressed)
		fmt.Fprintf(&b, "- Evidence: `.agent-sdlc/runs/%s/security/scan.json`\n", res.security.RunID)
	}

	b.WriteString("\n## Gate\n\n")
	for _, reason := range res.gate.Reasons {
		fmt.Fprintf(&b, "- %s\n", reason)
	}
	writeClassificationReport(&b, res.classification)
	writeAutonomyReport(&b, res.decision)
	return b.String()
}

// writeNoValidationResults renders the Validation section when the suite produced
// no results. It distinguishes a suite with configured checks that did not run
// (the lifecycle stopped before validation) from a project with no checks
// configured at all, so a report never claims "no validation commands
// configured" when checks were configured. The executed-results path is
// unaffected.
func writeNoValidationResults(b *strings.Builder, cfg config.Config) {
	checks := validate.Checks(cfg.Validation)
	if len(checks) == 0 {
		b.WriteString("No validation commands configured.\n")
		return
	}
	b.WriteString("Validation checks configured but NOT RUN: the lifecycle stopped before validation.\n\n")
	for _, check := range checks {
		fmt.Fprintf(b, "- NOT RUN %s `%s`\n", check.Category, check.Command)
	}
}

// writeModelSelectionReport renders the resolved model-routing evidence in the
// run report, so the class/provider/model and why they were chosen are durable.
// It renders nothing when routing is inactive.
func writeModelSelectionReport(b *strings.Builder, sel *model.Selection) {
	if sel == nil {
		return
	}
	b.WriteString("## Model selection\n\n")
	fmt.Fprintf(b, "- Class: `%s`\n", sel.Class)
	fmt.Fprintf(b, "- Provider: `%s`\n", sel.Provider)
	fmt.Fprintf(b, "- Model: `%s`\n", sel.Model)
	fmt.Fprintf(b, "- Locality: `%s`\n", sel.Locality)
	if sel.LocalitySource != "" {
		fmt.Fprintf(b, "- Locality source: `%s`\n", sel.LocalitySource)
	}
	fmt.Fprintf(b, "- Source: `%s`\n", sel.Source)
	fmt.Fprintf(b, "- Reason: %s\n", sel.Reason)
	if sel.Fallback {
		b.WriteString("- Fallback: `true`\n")
	}
	b.WriteString("\n")
}

// writeRoutingReport renders the per-task routing decision in the run report, so
// the class, the resolved model, the source, the reasons, and the typed evidence
// that informed it are durable. It renders nothing when no routing decision was
// recorded.
func writeRoutingReport(b *strings.Builder, r *routingDoc) {
	if r == nil {
		return
	}
	b.WriteString("## Model routing\n\n")
	fmt.Fprintf(b, "- Class: `%s`\n", r.Class)
	fmt.Fprintf(b, "- Provider: `%s`\n", r.Provider)
	fmt.Fprintf(b, "- Model: `%s`\n", r.Model)
	fmt.Fprintf(b, "- Locality: `%s`\n", r.Locality)
	if r.LocalitySource != "" {
		fmt.Fprintf(b, "- Locality source: `%s`\n", r.LocalitySource)
	}
	fmt.Fprintf(b, "- Source: `%s`\n", r.Source)
	if len(r.Reasons) > 0 {
		fmt.Fprintf(b, "- Reasons: %s\n", router.ReasonsText(r.Reasons))
	}
	if cps := routingCheckpointsText(r.Checkpoints); cps != "" {
		fmt.Fprintf(b, "- Checkpoints: %s\n", cps)
	}
	if ev := routingEvidenceMarkdown(r.Signals); ev != "" {
		fmt.Fprintf(b, "- Evidence: %s\n", ev)
	}
	b.WriteString("\n")
}

// writeClassificationReport renders the failure classification in the run report,
// so the reason the lifecycle stopped and the disposition it applied are durable
// and auditable. It renders nothing for a passing run.
func writeClassificationReport(b *strings.Builder, cls failure.Classification) {
	if cls.Disposition == "" {
		return
	}
	b.WriteString("\n## Classification\n\n")
	fmt.Fprintf(b, "- Kind: `%s`\n", cls.Kind)
	fmt.Fprintf(b, "- Disposition: `%s`\n", cls.Disposition)
	fmt.Fprintf(b, "- Confidence: `%s`\n", cls.Confidence)
	if reason := strings.TrimSpace(cls.Reason); reason != "" {
		fmt.Fprintf(b, "- Reason: %s\n", reason)
	}
}

// completionValidationCommands is caller-owned policy, not model-selected proof.
func completionValidationCommands(cfg config.Config) []string {
	var commands []string
	for _, check := range validate.Checks(cfg.Validation) {
		commands = append(commands, check.Command)
	}
	return commands
}

// implementContext builds the canonical context the harness supplies to the agent for
// one implementation attempt, from evidence it already holds: the task and its plan,
// the run's already-attributed changed files, the resolved execution identity, and any
// recovery evidence handed to this attempt. It is deterministic and model-free: the
// harness owns selection, ordering, provenance, and limits, and the model never selects
// its own context.
// loadPriorPlan reads the plan a parked run already produced, so a resumed run
// does not repeat the PLAN stage. A run parked by `sop planner ask` before it has
// executed has no per-run plan.md; the active plan is then the same plan that run
// would have produced, so it is loaded from plan provenance rather than failing
// the resume with a missing-file error.
func loadPriorPlan(dir string, rn *runpkg.Run) (*planner.Plan, error) {
	data, err := os.ReadFile(filepath.Join(rn.Dir(), "plan.md"))
	if err == nil {
		p, perr := planner.PlanFromMarkdown(string(data))
		if perr != nil || p == nil {
			return nil, fmt.Errorf("parse prior plan: %v", perr)
		}
		return p, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read prior plan: %w", err)
	}
	return loadActivePlan(dir)
}

// loadActivePlan compiles the project's active plan from the provenance file's
// source document. It is the resume fallback for a run that never reached the PLAN
// stage, and it fails closed when no readable source exists.
func loadActivePlan(dir string) (*planner.Plan, error) {
	data, err := os.ReadFile(filepath.Join(dir, config.DirName, planMetaName))
	if err != nil {
		return nil, fmt.Errorf("read prior plan: the run has no plan.md and no active plan is recorded: %w", err)
	}
	var meta struct {
		Source string `json:"source"`
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("read prior plan: unreadable plan provenance: %w", err)
	}
	source := strings.TrimSpace(meta.Source)
	if source == "" {
		return nil, errors.New("read prior plan: the run has no plan.md and the active plan records no source")
	}
	if !filepath.IsAbs(source) {
		source = filepath.Join(dir, source)
	}
	doc, err := os.ReadFile(source)
	if err != nil {
		return nil, fmt.Errorf("read prior plan: the active plan source is unreadable: %w", err)
	}
	p, perr := planner.PlanFromMarkdown(string(doc))
	if perr != nil || p == nil {
		return nil, fmt.Errorf("parse prior plan: %v", perr)
	}
	return p, nil
}

func implementContext(ctx context.Context, spec *taskfile.Spec, plan *planner.Plan, rn *runpkg.Run, cfg config.Config, trouting *taskRouting, failureCtx string, d deps) (sopctx.Context, []string, []string) {
	execution := sopctx.Item{
		Source:   sopctx.SourceExecution,
		Identity: "execution",
		Reason:   "the selected execution target for this attempt",
		Priority: sopctx.PriorityExecution,
		Text:     executionContextText(cfg, trouting, d),
	}

	var recovery []sopctx.Item
	if d.attempt != nil && d.attempt.FailureContext != "" {
		recovery = append(recovery, sopctx.Item{
			Source:   sopctx.SourceRecovery,
			Identity: "attempt-context",
			Reason:   "the previous attempt's bounded failure context",
			Priority: sopctx.PriorityRecovery,
			Text:     d.attempt.FailureContext,
		})
	}
	if failureCtx != "" {
		recovery = append(recovery, sopctx.Item{
			Source:   sopctx.SourceRecovery,
			Identity: "validation-context",
			Reason:   "the deterministic validation failure carried into this attempt",
			Priority: sopctx.PriorityRecovery,
			Text:     failureCtx,
		})
	}

	var changed []string
	if rn != nil {
		changed = rn.ChangedFiles()
	}

	// The task, acceptance criteria, and execution identity are carried by the agent
	// request's own fields or the execution item; the context carries the plan and the
	// evidence, so the compiled prompt does not copy the task. Decision memory and the
	// dependency handoff capsules are included only when opted in.
	var memory []sopctx.Item
	if cfg.ContextEfficiency.DecisionMemory {
		memory = applicableDecisionItems(d)
	}
	if cfg.ContextEfficiency.Handoff {
		memory = append(memory, d.handoffItems...)
	}
	// RAG knowledge (RAG-SOP-003 4B-2A3b). A task that declares RequiredEvidence uses
	// the ALREADY-VERIFIED attempt evidence carried on d.ragAttempt (no second
	// retrieval); it is used only when retrieval succeeded and its corpus is the
	// authorized configured corpus. Optional tasks keep the existing path. Disabled
	// RAG yields nil, so the context and prompt are byte-identical.
	// d.ragAttempt is set (Attempted) only by required-evidence enforcement, which has
	// already validated every declared identity and the authorized corpus. Reuse that
	// same evidence; do not retrieve again. Optional tasks (Attempted == false) use
	// the existing optional path.
	var knowledge []sopctx.Item
	if d.ragAttempt.Attempted {
		if d.ragAttempt.Err == nil {
			if resolved, rerr := cfg.RAG.Resolved(nil); rerr == nil && resolved.Enabled && d.ragAttempt.Corpus == resolved.Corpus {
				knowledge = sopctx.KnowledgeItems(d.ragAttempt.Evidence, resolved.TopK, resolved.ContextBudgetBytes)
			}
		}
	} else {
		knowledge = optionalRAGKnowledge(ctx, cfg, spec, d)
	}
	// Experimental bounded advisory retrieval (RDM-003). It is a separate, optional
	// layer from the RAG-SOP-003 path: a task with declared required evidence keeps
	// its authoritative attempt evidence and never runs a second retrieval.
	var advisory AdvisoryResult
	if !d.ragAttempt.Attempted && spec != nil && len(spec.RequiredEvidence) == 0 {
		fc := strings.TrimSpace(failureCtx)
		if fc == "" && d.attempt != nil {
			fc = strings.TrimSpace(d.attempt.FailureContext)
		}
		var advItems []sopctx.Item
		advItems, advisory = advisoryKnowledgeForAttempt(ctx, cfg, spec, d.advisoryRetriever, cfg.Project.Name, fc)
		knowledge = append(knowledge, advItems...)
	}
	// Content-free RAG telemetry (RAG-SOP-003 4B-2B2a). used_in_context is true only
	// when knowledge items actually enter the context.
	rec := ragTelemetry{TaskID: spec.ID, Attempt: d.attemptNumber, Mode: ragModeOptional, Status: ragStatusSucceed, ReasonCode: ragReasonNone}
	if resolved, rerr := cfg.RAG.Resolved(nil); rerr != nil || !resolved.Enabled {
		rec.Status, rec.ReasonCode = ragStatusSkipped, ragReasonDisabled
	} else {
		rec.Corpus = resolved.Corpus
	}
	if d.ragAttempt.Attempted {
		rec.Mode = ragModeRequired
		rec.Corpus = d.ragAttempt.Corpus
		if d.ragAttempt.Err != nil {
			rec.Status, rec.ReasonCode = ragStatusFailed, ragReasonFailure
		}
	}
	for _, it := range knowledge {
		if strings.TrimSpace(it.Text) == "" {
			continue // renderContext skips empty-text items; do not count them as used
		}
		rec.EvidenceCount++
		rec.EvidenceBytes += len(it.Text)
		if strings.Contains(it.Reason, sopctx.UnverifiedEvidence) {
			rec.UnverifiedCount++
		}
	}
	rec.UsedInContext = rec.EvidenceCount > 0
	if rec.Mode == ragModeOptional && rec.Status == ragStatusSucceed && !rec.UsedInContext && rec.Corpus != "" {
		rec.Status, rec.ReasonCode = ragStatusFailed, ragReasonFallback
	}
	if advisory.Status != "" {
		rec.AdvisoryPhase = string(advisory.Phase)
		rec.AdvisoryStatus = advisory.Status
		rec.AdvisoryDurationMS = advisory.DurationMS
		rec.AdvisoryReason = advisory.ReasonCode
		rec.AdvisoryCompatibility = advisory.Compatibility
		rec.AdvisoryCount = len(advisory.Items)
		rec.AdvisoryTokens = advisory.Tokens
		seen := map[string]bool{}
		for _, it := range advisory.Items {
			rec.AdvisoryRecords = append(rec.AdvisoryRecords, it.SourceRef)
			if c := string(it.Corpus); c != "" && !seen[c] {
				seen[c] = true
				rec.AdvisoryCorpus = strings.TrimSpace(rec.AdvisoryCorpus + " " + c)
			}
		}
	}
	writeRAGTelemetry(rn, rec)

	return sopctx.FromInputs(sopctx.Inputs{
		TaskID:       spec.ID,
		Plan:         plan.RenderMarkdown(),
		ChangedFiles: changed,
		Execution:    []sopctx.Item{execution},
		Recovery:     recovery,
		Memory:       memory,
		Knowledge:    knowledge,
		Retrieved:    codeRetrievalItems(cfg, spec, failureCtx, rn, d),
	}, sopctx.DefaultLimits()), knowledgeCitations(knowledge), advisoryCitations(advisory.Items)
}

// applicableDecisionItems returns the durable decisions applicable to the current
// repository as canonical context items (CTX-010). A decision recorded under another
// repository state is never returned, so memory cannot override current evidence. The
// items carry the lowest priority and are purely informational.
func applicableDecisionItems(d deps) []sopctx.Item {
	if d.getwd == nil {
		return nil
	}
	dir, err := d.getwd()
	if err != nil {
		return nil
	}
	head, dirty := repoState(dir)
	repository := verifcache.RepositoryIdentity(head, dirty, "")
	store, err := loadDecisionStore(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "run: %v\n", err)
	}

	var items []sopctx.Item
	for _, scope := range []decisionmemory.Scope{
		decisionmemory.ScopeRepository,
		decisionmemory.ScopeProject,
		decisionmemory.ScopeArchitecture,
	} {
		for _, r := range store.Applicable(scope, repository) {
			items = append(items, sopctx.Item{
				Source:   sopctx.SourceMemory,
				Identity: r.ID(),
				Reason:   "durable decision applicable to this repository",
				Priority: sopctx.PriorityGeneric,
				Text:     r.Decision + " - " + r.Reason,
			})
		}
	}
	return items
}

// executionContextText renders the resolved execution identity deterministically: the
// routing class when one applied, plus the provider and model.
func executionContextText(cfg config.Config, trouting *taskRouting, d deps) string {
	provider, model, class := cfg.Agent.Provider, cfg.Agent.Model, ""
	switch {
	case trouting != nil:
		provider, model = trouting.Selection.Provider, trouting.Selection.Model
		class = string(trouting.Selection.Class)
	case d.routing.Active:
		provider, model = d.routing.Selection.Provider, d.routing.Selection.Model
		class = string(d.routing.Selection.Class)
	}
	if class != "" {
		return fmt.Sprintf("class=%s provider=%s model=%s", class, provider, model)
	}
	return fmt.Sprintf("provider=%s model=%s", provider, model)
}

// promptClass selects the Prompt Compiler's byte-bound class from the same routing
// evidence the execution identity uses. It never selects a provider or model; it only
// sizes the bounded model input. With no routing evidence it returns MEDIUM.
func promptClass(trouting *taskRouting, d deps) prompt.Class {
	class := ""
	switch {
	case trouting != nil:
		class = string(trouting.Selection.Class)
	case d.routing.Active:
		class = string(d.routing.Selection.Class)
	}
	if c, ok := prompt.ParseClass(class); ok {
		return c
	}
	return prompt.Medium
}
