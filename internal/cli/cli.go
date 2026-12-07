// Package cli implements the sop command-line interface. It parses
// arguments and drives the domain and store layers; workflow/orchestration
// logic belongs to later tasks.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/config"
	sopctx "github.com/imhttran/agentic-sop/internal/context"
	"github.com/imhttran/agentic-sop/internal/decision"
	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/git"
	"github.com/imhttran/agentic-sop/internal/github"
	"github.com/imhttran/agentic-sop/internal/jev"
	"github.com/imhttran/agentic-sop/internal/model"
	"github.com/imhttran/agentic-sop/internal/ollamaagent"
	"github.com/imhttran/agentic-sop/internal/planflow"
	"github.com/imhttran/agentic-sop/internal/recovery"
	"github.com/imhttran/agentic-sop/internal/redact"
	"github.com/imhttran/agentic-sop/internal/resume"
	"github.com/imhttran/agentic-sop/internal/toolharness"
)

// Version is the CLI version reported by the version command.
const Version = "dev"

const (
	// stateDirName is the per-project directory holding sop state. Its value
	// comes from the config package, the single owner of the on-disk layout.
	stateDirName = config.DirName
	// stateFileName is the SQLite database file name inside stateDirName.
	stateFileName = "state.db"
)

// Exit codes returned by Run.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// deps holds the external boundaries the CLI depends on so commands can be
// driven with fakes in tests: the working-directory resolver, the agent
// constructor (parameterised by the configured harness, provider, and model),
// the resume observer, and the working-tree diff reader.
type deps struct {
	getwd    func() (string, error)
	newAgent func(harness, provider, model, class string) (agent.Agent, error)
	// newWorkerAgent builds a worker agent bound to an explicit root and primary
	// root mode. It is the per-worker seam MAOP-004B uses; when it is nil, a caller
	// that needs a bound worker must fail closed (never share a writable agent).
	newWorkerAgent func(harness, provider, model, class, root, projectDir string, mode toolharness.RootMode) (agent.Agent, error)
	// createMutatingWorkspace and newMutatingWorker are the MAOP-004C worker
	// seams. Tests inject them; production uses the package defaults.
	createMutatingWorkspace func(ctx context.Context, projectDir string, task *domain.Task) (string, error)
	newMutatingWorker       func(cfg config.Config, projectDir string) mutatingWorker
	// setCargoAgentTool carries the project's cargo.agent_tool permission into the
	// tool-harness agent factory. It is a setter because the factory is built before
	// the project configuration is loaded; tests that inject newAgent leave it nil.
	setCargoAgentTool func(bool)
	newResources      func(dir string) (resume.Observer, error)
	readDiff          func(ctx context.Context, dir string) (string, error)
	// plannerAnswer carries the applied planner answer into a resumed stage's
	// implementation input. It is empty for ordinary runs.
	plannerAnswer string
	// plannerEarlier carries the run's earlier applied planner decisions (oldest first),
	// so a multi-round resume sees every decision, not only the latest.
	plannerEarlier []plannerDecision
	// resumeFrom, when set to a supported stage, tells the lifecycle to resume at that
	// stage without repeating earlier completed stages (planner resume).
	resumeFrom string
	// snapshotRepository observes file content around IMPLEMENT/FIX for providers
	// which do not return invocation-scoped mutation paths. It is read-only.
	snapshotRepository func(context.Context, string) (map[string]string, error)
	commit             func(ctx context.Context, dir, message string) error
	newGitHub          func(dir string) github.Client
	// acpWorkEnv builds the start-work seams the ACP prompt-submission bridge
	// uses. Nil selects the production environment; tests inject a deterministic
	// launcher so the ACP CLI integration path runs without spawning a child.
	acpWorkEnv func() workEnv
	// newJEVAnalyzer builds the optional JEV analyzer from configuration. It is
	// consulted only when JEV is enabled; a nil factory (or a nil analyzer, or
	// an error) leaves JEV absent, which is never fatal to the lifecycle.
	newJEVAnalyzer func(cfg config.Config) (jev.Analyzer, error)
	// newJEVAnalyzerForModel builds the JEV analyzer on a named Ollama model. It
	// is used only when models.stages.jev pins a class (see applyStageModels).
	newJEVAnalyzerForModel func(model string) (jev.Analyzer, error)
	// stageModels holds the resolved selection of each pinned supporting stage
	// (plan, review, jev). An absent stage keeps its existing selection.
	stageModels map[model.Stage]model.Selection
	// newDecisionProvider builds the optional, provider-neutral decision provider
	// from configuration (SEAM-003). It is consulted only when the external
	// decision capability is enabled; a nil factory (or a nil provider, or an
	// error) leaves the capability absent, so it is OFF by default and existing
	// behavior is unchanged. The live policy path consumes its validated evidence
	// through applyDecisionEvidence (SEAM-004), which can only add attention.
	newDecisionProvider func(cfg config.Config) (decision.Provider, error)
	// modelClass is the --model-class override for this invocation, if any. It is
	// the highest-precedence input to the optional model-routing layer and is
	// empty for every command that does not accept the flag.
	modelClass string
	// taskInputs is optional, caller-supplied observation text keyed by task ID.
	// It supplies context only; it cannot grant tools, mutation or completion.
	taskInputs map[string]string
	// ragKnowledge is the injectable optional-RAG provider seam (RAG-SOP-003). It is
	// nil in production, where the configured ragclient is used; tests inject a
	// deterministic fake. It can never grant tools, mutation, or completion.
	ragKnowledge ragKnowledgeFunc
	// rawEvidence is the injectable RAW-evidence retrieval seam (RAG-SOP-003); it
	// returns []ragclient.Evidence for required-evidence validation, distinct from
	// ragKnowledge's context items. Nil in production.
	rawEvidence rawEvidenceFunc
	// ragAttempt is the attempt-scoped verified retrieval result (RAG-SOP-003
	// 4B-2A3a). It is attached to the attempt-local deps copy by runScheduledTask and
	// read by implementContext; it is never global or shared across tasks/attempts.
	ragAttempt attemptRetrieval
	// advisoryRetriever is the injectable bounded advisory-retrieval seam (RDM-003).
	// Nil in production, where the local SQLite index is opened from configuration.
	advisoryRetriever AdvisoryRetriever
	// attemptNumber is the current execution attempt (from task.Attempt), reused for
	// RAG telemetry association. No new counter is introduced.
	attemptNumber int
	// routing is the resolved, non-secret model-routing evidence for this
	// invocation. The run commands set it after resolution; each task run records
	// it in its artifacts so the model choice stays auditable after the process
	// exits. It is zero when routing is inactive (no models: block, SOP_MODEL_*
	// variable, or --model-class) and carries no credential.
	routing model.Result
	// routingEnabled is the automatic model-class router feature flag for this
	// invocation (SOP_MODEL_ROUTING_ENABLED / models.routing_enabled). It is OFF by
	// default; the run commands set it after resolution, and only they consult it.
	routingEnabled bool
	// escalation is the bounded execution-recovery policy for this invocation
	// (Phase 5): whether SOP may escalate a failed attempt to the next larger model
	// class, and how many escalations it may take. It is OFF by default, so an
	// existing installation's execution behavior is unchanged.
	escalation recovery.Policy
	// attempt is the escalation provenance for the lifecycle attempt currently
	// running: nil for a first attempt (the class comes from routing), and set only
	// for an attempt the recovery policy selected. It is per-attempt, so the run
	// loop resets it before each lifecycle call.
	attempt *escalationAttempt
	// stdin is the interactive input the approval commands read when they must
	// choose among gates (Phase 6). It is os.Stdin in production and a buffer in
	// tests; prompt text read from it is a DECISION, never a command.
	stdin io.Reader
	// interactive reports whether the approval commands may ask a human at all. It
	// is true only for a real terminal on stdin, and it is injectable so a test can
	// exercise the interactive path without a pseudo-terminal. A nil value falls
	// back to the real terminal check, so an unwired process fails closed.
	interactive func(io.Reader) bool
	// localProbe reports whether a local class's resolved model cannot be served
	// by its runtime, with a short non-secret detail. It is the read-only
	// availability observation behind the local-first cloud fallback. A nil value
	// means "no observation", which model resolution never treats as
	// unavailability, so an unwired process keeps the local model.
	localProbe func(cfg config.Config, sel model.Selection) (unavailable bool, detail string)
	// handoffItems are the context items built from a task's direct dependencies'
	// handoff capsules (RBV-011), when context.handoff is enabled. They are computed
	// once per task from the store and included as lowest-priority context; a nil
	// slice (the default) leaves the context unchanged.
	handoffItems []sopctx.Item
	// requireIsolation refuses to start a new plan on main in the primary
	// checkout (see requirePlanIsolation). Only the real CLI sets it.
	requireIsolation bool
}

func defaultDeps() deps {
	var cargoAgentTool bool
	// build is the single composition root. root=="" keeps the process working
	// directory; mode=="" keeps the historical read-write primary root. A bound
	// worker passes its own root and RootReadOnly so it never shares the primary
	// working directory.
	build := func(harness, provider, model, class, root, projectDir string, mode toolharness.RootMode) (agent.Agent, error) {
		// Resolve the effective harness/provider pair the same way the startup
		// summary does, then build the matching agent. Environment keeps the
		// highest precedence. A bound worker supplies its own root.
		h, _ := agent.EffectiveHarness(harness)
		p, _ := agent.EffectiveProvider(provider)
		dir := strings.TrimSpace(root)
		if dir == "" {
			dir, _ = os.Getwd()
		}
		// The worker root may be an isolated worktree that does not carry the
		// project's gitignored .agent-sdlc configuration. Resolve operator policy
		// (redaction, routes) from the original project directory instead.
		project := strings.TrimSpace(projectDir)
		if project == "" {
			project = dir
		}
		if h == agent.HarnessTool && p == agent.ProviderOllama {
			// The native path: the Ollama tool loop runs in-process against
			// the working tree, with all capabilities (including IMPLEMENT and
			// FIX). SOP remains the workflow authority; the loop owns only
			// tool-bounded execution.
			policy, err := redactionPolicyFromProject(project)
			if err != nil {
				return nil, err
			}
			a, err := ollamaagent.NativeAgentFromEnvWithPolicyAt(model, cargoAgentTool, policy, root, mode)
			if err != nil {
				return nil, err
			}
			return agent.NewChecked(a), nil
		}
		if h == agent.HarnessTool && p == agent.ProviderMLX {
			// The governed oMLX path is opt-in. When enabled, the same bounded
			// tool loop the native Ollama harness uses drives the MLX/oMLX
			// OpenAI-compatible endpoint, so IMPLEMENT and FIX run through the
			// existing controlled tools rather than the text-only transport.
			// When disabled, the existing text-only MLX path below is unchanged.
			on, err := agent.MLXToolLoopEnabled()
			if err != nil {
				return nil, err
			}
			if on {
				policy, err := redactionPolicyFromProject(project)
				if err != nil {
					return nil, err
				}
				a, err := ollamaagent.NativeOMLXAgentFromEnvWithPolicyAt(model, cargoAgentTool, policy, root, mode)
				if err != nil {
					return nil, err
				}
				return agent.NewChecked(agent.NewRedacted(a, policy)), nil
			}
			// Flag off: fall through to the existing text-only MLX transport
			// built by agent.FromConfig below, exactly as before this change.
		}
		if p == agent.ProviderOpenAICompatible {
			// The generic OpenAI-compatible provider owns its endpoint with the
			// documented precedence environment > configuration > default. The
			// agent layer resolves the environment and default tiers; the
			// composition root adds the project-configuration tier, which the
			// factory cannot otherwise see (the agent layer cannot import
			// internal/config). It never substitutes another provider.
			policy, err := redactionPolicyFromProject(project)
			if err != nil {
				return nil, err
			}
			endpoint, key := openAICompatibleRouteFor(project, class)
			a, err := agent.NewOpenAICompatibleExecutionWithKey(endpoint, model, key)
			if err != nil {
				return nil, err
			}
			return agent.NewChecked(agent.NewRedacted(a, policy)), nil
		}
		policy, err := redactionPolicyFromProject(project)
		if err != nil {
			return nil, err
		}
		a, err := agent.FromConfig(provider, model)
		if err != nil {
			return nil, err
		}
		if c, ok := a.(*agent.CommandAgent); ok {
			c = c.WithClass(class)
			// Bind the command subprocess to the worker root. Without this the
			// command provider would run in the process working directory (the
			// primary checkout) even when a bound worker root was requested.
			if strings.TrimSpace(root) != "" {
				c = c.WithDir(root)
			}
			a = c
		}
		return agent.NewChecked(agent.NewRedacted(a, policy)), nil
	}
	d := deps{
		getwd:            os.Getwd,
		requireIsolation: true,
		newWorkerAgent:   build,
		newAgent: func(harness, provider, model, class string) (agent.Agent, error) {
			return build(harness, provider, model, class, "", "", "")
		},
		newResources: func(dir string) (resume.Observer, error) {
			return &gitHubResources{branches: git.New(dir), prs: github.NewCommandClient(dir)}, nil
		},
		readDiff: func(ctx context.Context, dir string) (string, error) {
			// Include untracked files (new files the agent created) so change
			// detection is not blind to them; exclude SOP's own output.
			return git.New(dir).DiffAll(ctx, config.DirName, planflow.ReportsDir)
		},
		snapshotRepository: snapshotRepository,
		commit: func(ctx context.Context, dir, message string) error {
			g := git.New(dir)
			if err := g.Add(ctx); err != nil {
				return err
			}
			return g.Commit(ctx, message)
		},
		newGitHub: func(dir string) github.Client { return github.NewCommandClient(dir) },
		newJEVAnalyzer: func(cfg config.Config) (jev.Analyzer, error) {
			// The default analyzer drives the existing Ollama provider path. An
			// absent/misconfigured provider leaves JEV absent, which the caller
			// treats as non-fatal (never failing the lifecycle).
			return jev.NewOllamaAnalyzerFromEnv()
		},
		newJEVAnalyzerForModel: func(name string) (jev.Analyzer, error) {
			return jev.NewOllamaAnalyzerForModel(name)
		},
		newDecisionProvider: decisionProviderFromConfig,
		stdin:               os.Stdin,
		interactive:         isTerminalReader,
		localProbe:          localRuntimeProbe,
		setCargoAgentTool: func(v bool) {
			cargoAgentTool = v
		},
	}
	return d
}

// applyCargoAgentTool carries the project's independent cargo.agent_tool
// permission into the tool-harness agent factory. Every production command that
// builds an agent from configuration calls it, so the permission cannot silently
// disappear on a path other than `sop run`.
func applyCargoAgentTool(d deps, cfg config.Config) {
	if d.setCargoAgentTool != nil {
		d.setCargoAgentTool(cfg.CargoAgentToolEnabled())
	}
}

// openAICompatibleExecutionEndpoint resolves the generic OpenAI-compatible
// provider's execution endpoint with the documented precedence: environment >
// configuration > default. The environment and default tiers come from the agent
// layer; the configuration tier is read from the project configuration at dir,
// which the agent factory receives no other way. It is used only by the
// production composition root, so a test that injects its own newAgent keeps its
// seam.
func openAICompatibleExecutionEndpoint(dir string) string {
	endpoint, _ := openAICompatibleRouteFor(dir, "")
	return endpoint
}

// openAICompatibleRouteFor resolves the endpoint and credential for one class's
// openai_compatible model from the project configuration (when present) and the
// environment. A class's SOP_MODEL_<CLASS>_BASE_URL takes precedence over the
// shared provider endpoint, and the credential is scoped to the effective
// endpoint's origin (see config.ResolveOpenAICompatibleRoute). The returned
// values are used only to construct that class's agent and are never logged.
func openAICompatibleRouteFor(dir, class string) (endpoint, apiKey string) {
	cfg, err := config.LoadDir(dir)
	if err != nil {
		// No configuration (or an unreadable one): the built-in configuration
		// still resolves the environment, including a class endpoint override, with
		// the same credential scoping.
		def := config.Default()
		cfg = &def
	}
	return cfg.ResolveOpenAICompatibleRoute(model.Class(strings.TrimSpace(class)))
}

// Run parses args and executes a single command, writing normal output to
// stdout and diagnostics to stderr. It returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return run(args, stdout, stderr, defaultDeps())
}

// run is Run with injectable boundaries.
func run(args []string, stdout, stderr io.Writer, d deps) int {
	// Every console write passes through the terminal sink. Model, tool, provider,
	// and command output can carry ANSI/OSC control sequences; filtering here keeps
	// them out of the operator's terminal without altering persisted artifacts or
	// machine-readable JSON (whose encoder already escapes control characters).
	stdout = newTerminalSink(stdout)
	stderr = newTerminalSink(stderr)

	if len(args) == 0 {
		writeHelp(stdout)
		return exitOK
	}

	// Apply the optional project .env before any command resolves configuration or
	// the environment, so a .env-supplied value (for example model routing) is
	// visible everywhere. A missing .env is fine; a malformed one fails clearly.
	if d.getwd != nil {
		if dir, err := d.getwd(); err == nil {
			if err := loadDotEnv(dir); err != nil {
				fmt.Fprintf(stderr, "error: %v\n", err)
				return exitError
			}
		}
	}

	command, rest := args[0], args[1:]
	switch command {
	case "help", "-h", "--help":
		writeHelp(stdout)
		return exitOK
	case "version":
		return runVersion(rest, stdout, stderr)
	case "init":
		return runInit(rest, stdout, stderr, d.getwd)
	case "status":
		return runStatus(rest, stdout, stderr, d.getwd)
	case "task":
		return runTask(rest, stdout, stderr, d.getwd)
	case "question":
		return runQuestion(rest, stdout, stderr, d)
	case "answer":
		return runAnswer(rest, stdout, stderr, d)
	case "planner":
		return runPlanner(rest, stdout, stderr, d)
	case "result":
		return runResult(rest, stdout, stderr, d)
	case "plan":
		return runPlan(rest, stdout, stderr, d)
	case "tasks":
		return runTasks(rest, stdout, stderr, d)
	case "validate":
		return runValidate(rest, stdout, stderr, d.getwd)
	case "security":
		return runSecurity(rest, stdout, stderr, d)
	case "review":
		return runReview(rest, stdout, stderr, d)
	case "run":
		// The drain is best-effort and runs after the command's own outcome is decided,
		// so a notification failure can never change the run's exit status.
		code := runRun(rest, stdout, stderr, d)
		drainNotificationsBestEffort()
		return code
	case "prompt":
		code := runPrompt(rest, stdout, stderr, d)
		drainNotificationsBestEffort()
		return code
	case "notify":
		return runNotify(rest, stdout, stderr, d)
	case "commit":
		return runCommit(rest, stdout, stderr, d)
	case "pr":
		return runPr(rest, stdout, stderr, d)
	case "mcp":
		return runMCP(rest, stdout, stderr, d)
	case "acp":
		return runACP(rest, stdout, stderr, d)
	case "report":
		return runReport(rest, stdout, stderr, d.getwd)
	case "eval":
		return runEval(rest, stdout, stderr, d)
	case "resume":
		return runResume(rest, stdout, stderr, d)
	case "continue":
		return runContinue(rest, stdout, stderr, d)
	case "retry":
		return runRetry(rest, stdout, stderr, d.getwd)
	case "approve":
		return runApprove(rest, stdout, stderr, d)
	case "decline":
		return runDecline(rest, stdout, stderr, d)
	case "approval":
		return runApproval(rest, stdout, stderr, d)
	case "approvals":
		return runApprovals(rest, stdout, stderr, d)
	case "verify":
		return runVerify(rest, stdout, stderr, d.getwd)
	case "outcome":
		return runOutcome(rest, stdout, stderr, d.getwd)
	case "reconcile":
		return runReconcile(rest, stdout, stderr, d)
	case "index":
		return runIndex(rest, stdout, stderr, d)
	case "retrieve":
		return runRetrieve(rest, stdout, stderr, d)
	case "gate":
		return runGate(rest, stdout, stderr, d)
	case "memory":
		return runMemory(rest, stdout, stderr, d)
	case "providers":
		return runProviders(rest, stdout, stderr, d)
	case "controller":
		return runController(rest, stdout, stderr, d)
	case "decision":
		return runDecision(rest, stdout, stderr, d)
	case "orchestrate":
		return runOrchestrate(rest, stdout, stderr, d)
	case "compare":
		return runCompare(rest, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", command)
		fmt.Fprintln(stderr, "run `sop --help` for usage")
		return exitUsage
	}
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: sop version")
		return exitUsage
	}
	fmt.Fprintf(stdout, "sop %s\n", Version)
	return exitOK
}

func writeHelp(w io.Writer) {
	fmt.Fprint(w, `sop — a standard operating procedure for agentic software development

Usage:
  sop <command> [arguments]

Commands:
  init      initialize project state (.agent-sdlc/state.db)
  status    list persisted tasks (--detailed adds dependencies and attempts)
  task <id> show details; task complete <id> --external records an external completion;
            task skip <id> --reason R --evidence F marks it NOT_REQUIRED;
            task recover-stage <id> --by NAME --reason R repairs a stale accepted-outcome run stage
  question  show a planner question, or list questions (question list [--state S])
  answer    record a planner answer (records ANSWERED only; never applies or approves)
  planner   planner continuation: ask | status | continue (opt-in; SPIKE-004)
  result    publish executor results (publish|list); evidence only, never completion
  plan      generate PLAN.md, or sop plan activate|supersede|complete|historicalize
  tasks     build and persist tasks from .agent-sdlc/plan.json
  validate  run the configured build/test/lint commands (--cache reuses an identical verification)
  security  inspect repository content or scan with configured/auto-selected adapters (report-only or required)
  review    review the current changes with the configured engine
  run       run [--max-tasks N] [PLAN.md | --task TASK.md]  (normal entry point)
  prompt    run an ad-hoc prompt through SOP (--capability CAP, --file PATH, --json, --cache)
  commit    commit the current changes (needs --yes when the human gate is on)
  pr        push a task branch and open a pull request (needs --yes)
  mcp       serve tools over the Model Context Protocol (stdio; --status-only)
  acp       serve SOP over the Agent Client Protocol (stdio; initialize, session/new)
  report    print a concise summary of the latest run (--detailed for full evidence)
  retry     requeue a BLOCKED task so the next run retries it (--all for every task)
  approve   record an approval decision on a task's active human approval gate
            (no <task-id> or --select chooses interactively; --run continues after)
  decline   record a decline decision on a task's active human approval gate
            (no <task-id> or --select chooses interactively)
  approval  show SOP's approval request (if any) for a task;
            approval supersede <task-id> --reason TEXT --by NAME supersedes a
            stale PENDING request whose task is already satisfied
  approvals list every task waiting at an approval gate (--json)
  index     build the deterministic Structural Repository Index (.agent-sdlc/context/index.json)
  retrieve  rank repository evidence lexically (deterministic BM25)
  gate      evaluate Phase 8 evidence gates (sop gate retrieve|vector), model-free
  memory    record and list durable engineering decisions (CTX-010 decision memory)
  reconcile reconcile an intentional PLAN change (--accept-changed <id>, --list-changed)
  orchestrate  run the opt-in multi-agent orchestration path for one task (default off)
  compare    run the opt-in HIP-003 baseline/candidate comparison harness (default off)
  providers inspect configured provider runtimes and their models (--models)
  controller serve the SOP Controller dashboard (read-only)
  decision  the decision-adapter CLI: decision decide | decision shadow
  eval      run a corpus of task files and report benchmark metrics
  resume    report the next legal action for interrupted work
  continue  check (read-only) whether the active plan is safe to continue via
            sop run: reconcile-before-continue (--check, --json)
  verify    reprint a task's recorded per-criterion verdict, or a historicalized
            plan's acceptance report: verify --plan <PLAN.md> [--archive <dir>] [--json]
  outcome   print a task outcome, record a waiver, or record a historicalized
            plan's manual decision, annotation, or check evidence:
            outcome --plan <PLAN.md> --accept|--annotate|--run-check ...
  version   print the CLI version
  help      show this help
`)
}

// projectDir resolves the working directory, which T003 treats as the project
// root. It reports failure through stderr.
func projectDir(getwd func() (string, error), stderr io.Writer) (string, bool) {
	dir, err := getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: cannot determine working directory: %v\n", err)
		return "", false
	}
	return dir, true
}

// statePath returns the SQLite state database path for a project directory.
// It is the single place that knows the on-disk state layout.
func statePath(projectDir string) string {
	return filepath.Join(projectDir, stateDirName, stateFileName)
}

// configuredAgent returns the agent harness, provider and model named by the
// project configuration, or ("", "", "") when there is no configuration (the
// environment then decides). A present but invalid configuration is an error,
// not a silent fallback.
func configuredAgent(projectDir string) (harness, provider, modelName string, err error) {
	cfg, err := config.LoadDir(projectDir)
	if errors.Is(err, config.ErrNotFound) {
		// No configuration file: only the model-routing environment (which a .env
		// file may supply) can select an agent. Otherwise the environment decides.
		res, rerr := resolveModelLocality(context.Background(), model.Inputs{Lookup: os.Getenv}, runtimeLocalityObserver(config.Config{}))
		if rerr != nil {
			return "", "", "", rerr
		}
		if res.Active {
			return "", res.Selection.Provider, res.Selection.Model, nil
		}
		return "", "", "", nil
	}
	if err != nil {
		return "", "", "", err
	}
	if _, err := applyModelRouting(context.Background(), cfg, ""); err != nil {
		return "", "", "", err
	}
	return cfg.Agent.Harness, cfg.Agent.Provider, cfg.Agent.Model, nil
}

// redactionPolicyFromProject loads the opt-in LLM02 C1 policy from the project
// configuration. A missing configuration keeps the zero policy, so existing
// projects are unchanged; an enabled but invalid inventory fails closed.
func redactionPolicyFromProject(dir string) (redact.Policy, error) {
	cfg, err := config.LoadDir(dir)
	if errors.Is(err, config.ErrNotFound) {
		return redact.Policy{}, nil
	}
	if err != nil {
		return redact.Policy{}, err
	}
	return cfg.RedactionPolicy(dir)
}
