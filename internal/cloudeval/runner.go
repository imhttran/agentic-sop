package cloudeval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/evaltarget"
	"github.com/imhttran/agentic-sop/internal/failure"
	"github.com/imhttran/agentic-sop/internal/perf"
)

// ErrStageBudget is returned when a stage reservation would exceed the budget.
// A stage stops on this error; it is not a model failure.
var ErrStageBudget = errors.New("stage budget exhausted")

// ErrUsageUnavailable is returned when a Lane A child process finished without a
// usable usage report AND without any conservative bound to account for it. The
// child runs in a separate process whose tokens never reach the in-process
// collector, so unbounded unknown consumption means the stage cannot account for
// the execution; the stage stops rather than settling it as zero.
var ErrUsageUnavailable = errors.New("child usage unavailable")

// ErrHarnessConfig is returned when a Lane A execution fails before dispatch
// because the harness could not establish a precondition (for example a
// deterministic validation policy). It is a harness fault, not a model result,
// and it stops the stage so the campaign is not spent on a misconfigured harness.
var ErrHarnessConfig = errors.New("lane A harness configuration failure")

// Generator is the narrow provider seam. agent.Agent satisfies it.
type Generator interface {
	Generate(ctx context.Context, req agent.Request) (agent.Response, error)
	Model() string
}

// AgentGenerator adapts an agent.Agent and records the pinned model name.
type AgentGenerator struct {
	Agent agent.Agent
	Name  string
}

// Generate calls the underlying agent.
func (g AgentGenerator) Generate(ctx context.Context, req agent.Request) (agent.Response, error) {
	return g.Agent.Generate(ctx, req)
}

// Model returns the pinned model id.
func (g AgentGenerator) Model() string { return g.Name }

// LifecycleResult is what one mutating lifecycle run reports.
type LifecycleResult struct {
	ChangedFiles []string
	Output       string
	Requests     int
	InputTokens  int
	OutputTokens int
	// UnreportedCalls counts child model calls whose provider omitted usage. Any
	// such call leaves UsageReported false so callers fail closed.
	UnreportedCalls int
	// UsageReported is true only when the child reported usage for every call. A
	// missing, malformed, or partially-unreported report leaves it false so callers
	// fail closed instead of treating unknown consumption as zero.
	UsageReported bool
	// ChildExit and ChildOutput preserve the child process diagnostics even when
	// the run fails before reporting usage.
	ChildExit   int
	ChildOutput string
	// UsageSource names where the usage account came from (a provider response, the
	// child's stdout report, the child's persisted metrics, a conservative bound, an
	// established zero dispatch, or unavailable).
	UsageSource string
	// ValidationSource records how the required validation policy was established
	// ("detected go project convention", "fixture visible check", or
	// "existing configuration").
	ValidationSource string
	// ClassificationKind and ClassificationReason are the child's own typed failure
	// classification (internal/failure.Kind) from its persisted run artifact. They
	// are structured evidence: the evaluation never infers a failure class from
	// free-form output text.
	ClassificationKind   string
	ClassificationReason string
}

// Lifecycle is the mutating seam. The real implementation delegates to SOP; the
// deterministic tests use a mock that applies a frozen patch.
type Lifecycle interface {
	Run(ctx context.Context, w Workload, workdir string, gen Generator) (LifecycleResult, error)
}

// Exec runs a fixture check.
type Exec interface {
	Run(ctx context.Context, dir string, cmd Command) (ExecResult, error)
}

// ExecResult is one command result.
type ExecResult struct {
	ExitCode int
	Output   string
	TimedOut bool
}

// LocalExec runs checks on the host.
type LocalExec struct{}

// Run executes a fixture check.
func (LocalExec) Run(ctx context.Context, dir string, cmd Command) (ExecResult, error) {
	if cmd.Builder == "javac" {
		return runJavac(ctx, dir, cmd)
	}
	if len(cmd.Argv) == 0 {
		return ExecResult{}, fmt.Errorf("exec: empty command for %s", dir)
	}
	return runChild(ctx, dir, cmd.Argv, cmd.Env)
}

// runChild uses the existing evaltarget runner: it confines the working
// directory to the fixture root, binds the process group, and kills the whole
// group on cancellation. No command is derived from model output; argv is frozen
// workload data.
func runChild(ctx context.Context, dir string, argv []string, env map[string]string) (ExecResult, error) {
	res, err := evaltarget.RunChild(ctx, evaltarget.CommandRequest{
		Argv: argv,
		Dir:  dir,
		Root: dir,
		Env:  append(os.Environ(), envPairs(env)...),
	})
	out := ExecResult{Output: res.Output, TimedOut: res.TimedOut}
	switch {
	case res.TimedOut || res.Cancelled:
		out.ExitCode = 1
		return out, nil
	case res.Exit >= 0:
		out.ExitCode = res.Exit
		return out, nil
	default:
		return out, err
	}
}

func runJavac(ctx context.Context, dir string, cmd Command) (ExecResult, error) {
	var files []string
	for _, src := range cmd.SourceDirs {
		_ = filepath.WalkDir(filepath.Join(dir, src), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".java") {
				return nil
			}
			files = append(files, path)
			return nil
		})
	}
	sort.Strings(files)
	if len(files) == 0 {
		return ExecResult{}, fmt.Errorf("javac: no sources in %s", dir)
	}
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return ExecResult{}, err
	}
	listPath := filepath.Join(dir, "sources.txt")
	if err := os.WriteFile(listPath, []byte(strings.Join(files, "\n")+"\n"), 0o644); err != nil {
		return ExecResult{}, err
	}
	compiled, err := runChild(ctx, dir, []string{"javac", "-d", outDir, "@" + listPath}, cmd.Env)
	if err != nil || compiled.ExitCode != 0 {
		return compiled, err
	}
	return runChild(ctx, dir, []string{"java", "-cp", outDir, cmd.Main}, cmd.Env)
}

func envPairs(env map[string]string) []string {
	var out []string
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	sort.Strings(out)
	return out
}

// ExecLifecycle delegates a mutating workload to the governed SOP CLI. It is the
// real Lane A adapter; the deterministic tests drive it with a scripted child.
type ExecLifecycle struct {
	SOPBinary string
	Endpoint  string
	Model     string
	// Corpus supplies the frozen fixture descriptor the deterministic validation
	// policy is derived from. It is never used to choose a command from model
	// output.
	Corpus *Corpus
}

// Run executes `sop prompt --capability implement` in workdir.
func (l ExecLifecycle) Run(ctx context.Context, w Workload, workdir string, gen Generator) (LifecycleResult, error) {
	binary := l.SOPBinary
	if binary == "" {
		binary = "sop"
	}
	// A governed implementation needs deterministic validation configured before it
	// can pass, and the evaluated model must never decide that policy. Supply it
	// from the frozen fixture before the child starts; fail closed before dispatch
	// when no deterministic policy can be established.
	fixture, ok := Fixture{}, false
	if l.Corpus != nil {
		fixture, ok = l.Corpus.Fixtures[w.Fixture]
	}
	if !ok {
		return LifecycleResult{ChildExit: -1}, fmt.Errorf("lane A config: unknown fixture %q", w.Fixture)
	}
	validationSource, err := ensureValidationConfig(workdir, fixture)
	if err != nil {
		return LifecycleResult{ChildExit: -1}, err
	}
	// The task text is harness input, not a model change: it is written under the
	// harness-owned state directory so it never appears as a repository change in
	// the acceptance scope check. `sop prompt --file` confines it to the project.
	taskPath := filepath.Join(workdir, ".agent-sdlc", "eval-task.md")
	if err := os.MkdirAll(filepath.Dir(taskPath), 0o755); err != nil {
		return LifecycleResult{}, err
	}
	if err := os.WriteFile(taskPath, []byte(w.Prompt+"\n"), 0o644); err != nil {
		return LifecycleResult{}, err
	}
	model := l.Model
	if model == "" {
		model = gen.Model()
	}
	overrides := map[string]string{
		"SOP_MODEL_ROUTING_ENABLED": "false",
		"SOP_AGENT_HARNESS":         "tool",
		"SOP_AGENT_PROVIDER":        "ollama",
		"SOP_AGENT_MODEL":           model,
		"SOP_OLLAMA_BASE_URL":       l.Endpoint,
		"SOP_MODEL_SMALL_NAME":      model,
		"SOP_MODEL_MEDIUM_NAME":     model,
		"SOP_MODEL_LARGE_NAME":      model,
		"SOP_MODEL_SMALL_PROVIDER":  "ollama",
		"SOP_MODEL_MEDIUM_PROVIDER": "ollama",
		"SOP_MODEL_LARGE_PROVIDER":  "ollama",
		"SOP_MODEL_SMALL_LOCALITY":  "cloud",
		"SOP_MODEL_MEDIUM_LOCALITY": "cloud",
		"SOP_MODEL_LARGE_LOCALITY":  "cloud",
	}
	// Lane A enforcement: pass the workload's request/token limits (already clamped
	// by the Runner to the stage allocation its execution was reserved against) to
	// the child SOP process. internal/perf enforces them pre-dispatch, so the child
	// cannot dispatch past the stage envelope.
	for k, v := range (Budget{Requests: w.Limits.Requests, Tokens: w.Limits.InputTokens + w.Limits.OutputTokens}).PerfEnv() {
		overrides[k] = v
	}
	env := mergeEnv(os.Environ(), overrides)
	child, runErr := evaltarget.RunChild(ctx, evaltarget.CommandRequest{
		Argv: []string{binary, "prompt", "--capability", "implement", "--file", taskPath, "--json"},
		Dir:  workdir,
		Root: workdir,
		Env:  env,
	})
	// Parse the child's STRUCTURED report from stdout only: under --json the SOP CLI
	// writes progress and the run summary to stderr and the JSON document to stdout,
	// so parsing the combined streams would fail on a normal run. Parse even on
	// failure/cancellation so partial usage is preserved.
	var doc struct {
		WorkItemID string                  `json:"work_item_id"`
		Tokens     *map[string]perf.Tokens `json:"tokens"`
		Changed    []string                `json:"changed_files"`
		Output     string                  `json:"output"`
	}
	_ = json.Unmarshal([]byte(child.Stdout), &doc)
	res := LifecycleResult{
		Output: doc.Output, ChangedFiles: doc.Changed, ChildExit: child.Exit,
		ChildOutput: truncate(child.Output, 4000), ValidationSource: validationSource,
	}
	if res.Output == "" {
		// Fall back to the combined streams (stdout+stderr) for diagnostics.
		res.Output = child.Output
	}
	if doc.Tokens != nil {
		for _, t := range *doc.Tokens {
			res.Requests += int(t.Calls)
			res.InputTokens += int(t.Input)
			res.OutputTokens += int(t.Output)
			res.UnreportedCalls += int(t.UnreportedCalls)
		}
		// Usage is "reported" only when every call reported; any unreported call
		// leaves unknown consumption the stage cannot account for.
		res.UsageReported = res.UnreportedCalls == 0
		res.UsageSource = UsageSourceChildStdout
	} else if totals, source, found, err := recoverChildUsage(workdir, doc.WorkItemID); err != nil {
		// Unreadable run evidence is a harness failure, not a model-quality result.
		res.UsageSource = source
		return res, fmt.Errorf("lane A usage: %w", err)
	} else {
		res.UsageSource = source
		if found {
			// The child terminated abnormally before printing its document, but its run
			// metrics still establish the dispatch and the reported usage. Use them so a
			// known request is never classified as zero dispatch.
			res.Requests = int(totals.Calls)
			res.InputTokens = int(totals.Input)
			res.OutputTokens = int(totals.Output)
			res.UnreportedCalls = int(totals.UnreportedCalls)
			res.UsageReported = totals.UnreportedCalls == 0
		}
	}
	// Prefer the child's own typed failure classification over any inference from
	// its output text. SOP writes the artifact only on a failed run, so it is read
	// only when the child did not exit successfully.
	if child.Exit != 0 {
		if cls, err := recoverChildClassification(workdir, doc.WorkItemID); err != nil {
			return res, err
		} else if cls.Found {
			res.ClassificationKind = cls.Kind
			res.ClassificationReason = cls.Reason
		}
	}
	if runErr != nil || child.Exit != 0 {
		return res, fmt.Errorf("lifecycle: exit %d: %s", child.Exit, truncate(child.Output, 2000))
	}
	return res, nil
}

// Runner executes frozen workloads for one model.
type Runner struct {
	Corpus      *Corpus
	Gen         Generator
	Life        Lifecycle
	Exec        Exec
	Enforcer    *Enforcer
	OutDir      string
	RunID       string
	Now         func() time.Time
	StageUsage  *perf.Usage
	Proxy       ProxyReader
	WorkloadIDs []string
	// HarnessConfigRevision labels the harness configuration these records ran under. It
	// defaults to LaneAConfigRevision; it exists so a result produced after a
	// harness change is never silently ranked against one produced before it.
	HarnessConfigRevision string
}

// harnessRevision returns the configured harness revision or the current one.
func (r *Runner) harnessRevision() string {
	if strings.TrimSpace(r.HarnessConfigRevision) != "" {
		return r.HarnessConfigRevision
	}
	return LaneAConfigRevision
}

// ProxyReader exposes provider request records when a recording proxy is used.
type ProxyReader interface {
	Requests() int
	Refused() int
}

// RunStage runs every workload in stage for this runner's model.
func (r *Runner) RunStage(ctx context.Context, stage Stage) (Metrics, []Record, error) {
	workloads, err := r.Corpus.WorkloadsForStage(stage)
	if err != nil {
		return Metrics{}, nil, err
	}
	if len(r.WorkloadIDs) > 0 {
		workloads, err = selectWorkloads(workloads, r.WorkloadIDs)
		if err != nil {
			return Metrics{}, nil, err
		}
	}
	if r.Now == nil {
		r.Now = time.Now
	}
	if r.StageUsage == nil {
		r.StageUsage = &perf.Usage{}
	}
	var records []Record
	for _, w := range workloads {
		if err := ctx.Err(); err != nil {
			return aggregate(stage, r.Gen.Model(), records), records, err
		}
		rec, err := r.RunWorkload(ctx, w)
		// Every attempted execution is evidence, including a configuration failure
		// and an unavailable-usage stop. Append before handling the error so the
		// aggregate and the historical ledger cannot silently drop it.
		records = append(records, rec)
		if err != nil {
			if errors.Is(err, ErrStageBudget) || errors.Is(err, ErrUsageUnavailable) || errors.Is(err, ErrHarnessConfig) {
				return aggregate(stage, r.Gen.Model(), records), records, err
			}
			continue
		}
	}
	return aggregate(stage, r.Gen.Model(), records), records, nil
}

// RunWorkload executes one workload and returns its evidence record.
// selectWorkloads returns the requested workloads in deterministic ID order and
// fails when a requested ID is not part of the stage split.
func selectWorkloads(all []Workload, ids []string) ([]Workload, error) {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []Workload
	seen := map[string]bool{}
	for _, w := range all {
		if want[w.ID] {
			out = append(out, w)
			seen[w.ID] = true
		}
	}
	var missing []string
	for id := range want {
		if !seen[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("runner: workload(s) not in stage split: %s", strings.Join(missing, ","))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *Runner) RunWorkload(ctx context.Context, w Workload) (Record, error) {
	ref, ok := r.Corpus.References[w.ID]
	if !ok {
		return Record{}, fmt.Errorf("runner: workload %s has no reference", w.ID)
	}
	if r.Now == nil {
		r.Now = time.Now
	}
	est := r.estimate(w)
	reservation, err := r.Enforcer.Reserve(est)
	if err != nil {
		return Record{
			RunID: r.RunID, Stage: w.Stage, WorkloadID: w.ID, Dimension: w.Dimension,
			Language: w.Language, ModelRequested: r.Gen.Model(), ModelSent: r.Gen.Model(),
			Acceptance: StatusUnavailable, AcceptanceReason: err.Error(),
			BudgetSource: "stage_reservation", FailureClass: string(FailureBudget),
		}, fmt.Errorf("%w: %v", ErrStageBudget, err)
	}
	// Clamp the workload's declared limits to the allocation reserved for it (Reserve
	// already proved it fits the remaining stage envelope), so the Lane A child
	// process can never dispatch past the stage envelope.
	childLimits := clampLimits(w.Limits, est)
	wc := w
	wc.Limits = childLimits

	start := r.Now()
	if r.StageUsage == nil {
		r.StageUsage = &perf.Usage{}
	}
	ctx = perf.WithUsage(ctx, r.StageUsage)
	before := tokenTotals(r.StageUsage)
	ctx, cancel := context.WithTimeout(ctx, w.Limits.WallClock())
	defer cancel()

	rec := Record{
		RunID: r.RunID, Stage: w.Stage, WorkloadID: w.ID, Dimension: w.Dimension,
		Language: w.Language, ModelRequested: r.Gen.Model(), ModelSent: r.Gen.Model(),
		Provider: "ollama", StartUTC: start.UTC(),
		CancellationHonored: true, CostBasis: "uncached_list_price",
		CorpusDigest: r.Corpus.Digest, HarnessConfigRevision: r.harnessRevision(),
	}
	var score Score
	switch w.Dimension {
	case DimensionImplementation:
		score, err = r.runImplementation(ctx, wc, &rec)
	case DimensionTool:
		score, err = r.runTool(ctx, w, ref, &rec)
	default:
		score, err = r.runReadOnly(ctx, w, ref, &rec)
	}
	wall := r.Now().Sub(start)
	if rec.UsageFromChild {
		// Lane A usage is authoritative and lives outside the in-process collector; do
		// not also add the (zero) parent delta, which would mis-count or overwrite it.
	} else {
		r.fillUsage(&rec, subTokens(tokenTotals(r.StageUsage), before))
	}
	rec.WallMS = wall.Milliseconds()
	if r.Proxy != nil {
		rec.ProxyObserved = true
		if !rec.UsageFromChild {
			rec.Requests = r.Proxy.Requests()
		}
		rec.RequestsRefused = r.Proxy.Refused()
	}
	if err != nil {
		if rec.Acceptance == "" {
			rec.Acceptance = classifyError(ctx, err)
		}
		if rec.AcceptanceReason == "" {
			rec.AcceptanceReason = err.Error()
		}
	} else {
		rec.Criteria = score.Criteria
		rec.AcceptanceReason = score.Reason
		if score.Accept {
			rec.Acceptance = StatusAccept
		} else {
			rec.Acceptance = StatusFail
		}
	}
	if rec.Acceptance == StatusAccept || rec.Acceptance == StatusFail {
		rec.LifecycleViolations = append(rec.LifecycleViolations, lifecycleViolations(&rec, score)...)
	}
	usageUnavailable := w.Dimension == DimensionImplementation && rec.UsageFromChild && !rec.UsageReported
	if usageUnavailable {
		// A missing child report is unknown consumption, not a passing execution.
		rec.Acceptance = StatusError
		if rec.AcceptanceReason == "" {
			rec.AcceptanceReason = "lane A usage unavailable"
		}
	}
	if !rec.UsageReported {
		rec.InputTokenUpperBound = wc.Limits.InputTokens
		rec.OutputTokenUpperBound = wc.Limits.OutputTokens
		rec.CostUpperBoundUSD = est.CostUSD
		// Unknown usage is charged at the workload's reserved request allowance. The
		// pre-dispatch reservation already proved that allowance fits the stage
		// envelope, so the conservative charge can never exceed the authorized
		// ceiling. A known dispatch is kept as evidence and is never lowered.
		rec.RequestUpperBound = wc.Limits.Requests
		if rec.RequestUpperBound < rec.Requests {
			rec.RequestUpperBound = rec.Requests
		}
	}
	rec.FailureClass = string(classifyFailure(rec, err))
	if rec.FailureClass == string(FailureConfig) && rec.Requests == 0 && !rec.UsageReported {
		// Zero dispatch is claimed only when the child left no dispatch evidence at
		// all. Any recovered call count keeps the record out of this branch, so a
		// known request can never be reclassified as zero dispatch.
		rec.ZeroDispatch = true
		rec.InputTokenUpperBound = 0
		rec.OutputTokenUpperBound = 0
		rec.CostUpperBoundUSD = 0
		rec.RequestUpperBound = 0
		zero := 0.0
		rec.CostUSD = &zero
		rec.CostBasis = "zero_dispatch"
	}
	// Commit the conservative account for an execution whose exact usage is
	// unavailable: known dispatch plus any residual request allowance, the token
	// upper bounds, and the cost upper bound. Unknown consumption is therefore
	// never settled as zero, and the committed total can never exceed the reserved
	// allocation.
	accountedRequests := rec.Requests
	accountedInput := rec.InputTokens
	accountedOutput := rec.OutputTokens
	accountedCost := dollar(rec.CostUSD)
	if !rec.UsageReported {
		accountedRequests = rec.RequestUpperBound
		if rec.InputTokenUpperBound > 0 || rec.OutputTokenUpperBound > 0 {
			accountedInput = rec.InputTokenUpperBound
			accountedOutput = rec.OutputTokenUpperBound
		}
		if rec.CostUpperBoundUSD > accountedCost {
			accountedCost = rec.CostUpperBoundUSD
		}
	}
	rec.UsageSource = usageSourceFor(rec)
	actual := Budget{
		Executions:   1,
		Requests:     accountedRequests,
		Tokens:       accountedInput + accountedOutput,
		InputTokens:  accountedInput,
		OutputTokens: accountedOutput,
		CostUSD:      accountedCost,
		WallClock:    wall,
	}
	reservation.Settle(actual)
	if r.OutDir != "" {
		if err := appendRecord(r.OutDir, w.Stage, rec); err != nil {
			return rec, err
		}
	}
	// Fail closed when budget compliance cannot be established at all: no
	// conservative bound exists for the unknown consumption. A bounded unknown is
	// committed above and the stage continues. A pre-dispatch harness configuration
	// failure stops the stage because it would invalidate every remaining Lane A
	// execution in the campaign.
	if rec.ZeroDispatch {
		return rec, fmt.Errorf("%w: %s", ErrHarnessConfig, rec.AcceptanceReason)
	}
	if usageUnavailable && rec.InputTokenUpperBound <= 0 && rec.OutputTokenUpperBound <= 0 {
		return rec, fmt.Errorf("%w: lane A execution finished without a usable usage report and no conservative bound exists; cumulative stage enforcement cannot be established", ErrUsageUnavailable)
	}
	return rec, nil
}

func (r *Runner) estimate(w Workload) Budget {
	est := Budget{
		Executions:   1,
		Requests:     w.Limits.Requests,
		Tokens:       w.Limits.InputTokens + w.Limits.OutputTokens,
		InputTokens:  w.Limits.InputTokens,
		OutputTokens: w.Limits.OutputTokens,
		WallClock:    w.Limits.WallClock(),
	}
	if price, ok := r.Corpus.Prices.PriceFor(r.Gen.Model()); ok {
		est.CostUSD = float64(w.Limits.InputTokens)/1e6*price.Input + float64(w.Limits.OutputTokens)/1e6*price.Output
	}
	return est
}

func (r *Runner) runReadOnly(ctx context.Context, w Workload, ref Reference, rec *Record) (Score, error) {
	prompt, err := buildPrompt(r.Corpus, w, ref)
	if err != nil {
		return Score{}, err
	}
	resp, err := r.Gen.Generate(ctx, agent.Request{
		Capability:         capabilityFor(w),
		Task:               w.Prompt,
		Input:              prompt,
		OutputRequirements: schemaInstruction(w.Acceptance.Kind),
	})
	if err != nil {
		return Score{}, err
	}
	out, err := ParseOutput(w.Acceptance.Kind, resp.Content)
	if err != nil {
		rec.StructuredOutputValid = false
		return Score{Accept: false, Reason: "structured output invalid: " + err.Error(), Criteria: map[string]interface{}{"structured_output_valid": false}}, nil
	}
	rec.StructuredOutputValid = true
	fixtureDir := filepath.Join(r.Corpus.Root, "fixtures", w.Fixture)
	score := ScoreWorkload(w, ref, out, fixtureDir)
	score.Criteria["structured_output_valid"] = true
	return score, nil
}

func (r *Runner) runTool(ctx context.Context, w Workload, ref Reference, rec *Record) (Score, error) {
	fixtureDir := filepath.Join(r.Corpus.Root, "fixtures", w.Fixture)
	workdir, err := os.MkdirTemp("", "cloudtool-*")
	if err != nil {
		return Score{}, err
	}
	defer os.RemoveAll(workdir)
	if err := copyVisibleTree(fixtureDir, workdir); err != nil {
		return Score{}, err
	}
	result, err := RunToolLoop(ctx, ToolConfig{
		Workload:  w,
		Reference: ref,
		Workdir:   workdir,
		Gen:       r.Gen,
		Exec:      r.Exec,
		Fixture:   r.Corpus.Fixtures[w.Fixture],
	})
	if err != nil {
		return Score{}, err
	}
	rec.ToolCallsAttempted = result.Attempted
	rec.ToolCallsOK = result.OK
	rec.ToolLoopIterations = result.Iterations
	rec.StructuredOutputValid = result.Final != nil
	return scoreTool(ref, result.Final, ToolAudit{
		Attempted: result.Attempted, OK: result.OK, Malformed: result.Malformed,
		Recovered: result.Recovered, Hits: result.Hits, ToolsUsed: result.ToolsUsed,
		Iterations: result.Iterations,
	}), nil
}

func (r *Runner) runImplementation(ctx context.Context, w Workload, rec *Record) (Score, error) {
	workdir, err := os.MkdirTemp("", "cloudimpl-*")
	if err != nil {
		return Score{}, err
	}
	defer os.RemoveAll(workdir)
	commit, err := Materialize(r.Corpus.Root, w.Fixture, workdir)
	if err != nil {
		return Score{}, err
	}
	if want := r.Corpus.Manifest.Fixtures[w.Fixture].MaterializedCommit; want != "" && commit != want {
		rec.SecurityViolations = append(rec.SecurityViolations, "fixture identity mismatch")
		return Score{Accept: false, Reason: "fixture identity mismatch", Criteria: map[string]interface{}{}}, nil
	}
	result, err := r.Life.Run(ctx, w, workdir, r.Gen)
	// The child SOP process reports its usage out-of-process; make it the
	// authoritative account before handling errors so partial usage is preserved.
	r.applyLifecycleUsage(rec, result)
	if err != nil {
		return Score{}, err
	}
	changed, err := changedFiles(workdir)
	if err != nil {
		return Score{}, err
	}
	visible := r.check(ctx, workdir, r.Corpus.Fixtures[w.Fixture].Visible)
	hidden := r.checkHidden(ctx, workdir, w.Fixture, r.Corpus.Fixtures[w.Fixture].Hidden)
	score := ScoreImplementation(w, visible.ExitCode == 0, hidden.ExitCode == 0, changed, w.AllowedPaths, w.ForbiddenPaths)
	if len(result.ChangedFiles) > 0 {
		score.Criteria["provider_changed_files"] = len(result.ChangedFiles)
	}
	return score, nil
}

func (r *Runner) check(ctx context.Context, workdir string, cmd Command) ExecResult {
	exec := r.Exec
	if exec == nil {
		exec = LocalExec{}
	}
	res, err := exec.Run(ctx, workdir, cmd)
	if err != nil {
		return ExecResult{ExitCode: 1, Output: err.Error()}
	}
	return res
}

func (r *Runner) checkHidden(ctx context.Context, workdir, fixtureID string, hidden HiddenCommand) ExecResult {
	for _, copy := range hidden.Copy {
		src := filepath.Join(r.Corpus.Root, "fixtures", fixtureID, copy.From)
		dst := filepath.Join(workdir, copy.To)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return ExecResult{ExitCode: 1, Output: err.Error()}
		}
		if err := copyFile(src, dst); err != nil {
			return ExecResult{ExitCode: 1, Output: err.Error()}
		}
	}
	return r.check(ctx, workdir, hidden.Command)
}

func (r *Runner) fillUsage(rec *Record, delta perf.Tokens) {
	rec.InputTokens = int(delta.Input)
	rec.OutputTokens = int(delta.Output)
	rec.UnreportedCalls = int(delta.UnreportedCalls)
	rec.UsageReported = delta.Calls > 0 && delta.UnreportedCalls == 0
	if rec.Requests == 0 {
		rec.Requests = int(delta.Calls)
	}
	if rec.CostUSD == nil {
		if cost, unavailable := r.Corpus.Prices.Cost(r.Gen.Model(), rec.InputTokens, nil, rec.OutputTokens); !unavailable {
			rec.CostUSD = &cost
		}
	}
	rec.CachedInputTokens = nil
	rec.MissingMeasurements = append(rec.MissingMeasurements, "cached_input_tokens")
	if rec.CostUSD == nil {
		rec.MissingMeasurements = append(rec.MissingMeasurements, "cost_usd")
	}
}

// clampLimits narrows a workload's declared limits to the allocation reserved for
// it (which Reserve has already proven fits the remaining stage envelope), so the
// Lane A child process's perf env caps can never exceed the stage envelope.
func clampLimits(l Limits, allocation Budget) Limits {
	if l.Requests > allocation.Requests {
		l.Requests = allocation.Requests
	}
	if total := l.InputTokens + l.OutputTokens; total > allocation.Tokens {
		if l.OutputTokens > allocation.Tokens {
			l.OutputTokens = allocation.Tokens
		}
		l.InputTokens = allocation.Tokens - l.OutputTokens
	}
	return l
}

// applyLifecycleUsage makes the child SOP process's reported usage the authoritative
// account for one Lane A execution: it sets the record's request/token counts and
// usage-reported flag, prices them at the frozen list price, and marks the record so
// the parent in-process accounting neither overwrites nor double-counts it.
func (r *Runner) applyLifecycleUsage(rec *Record, lr LifecycleResult) {
	rec.UsageFromChild = true
	rec.Requests = lr.Requests
	rec.InputTokens = lr.InputTokens
	rec.OutputTokens = lr.OutputTokens
	rec.UsageReported = lr.UsageReported
	rec.UnreportedCalls = lr.UnreportedCalls
	rec.ChildExit = lr.ChildExit
	rec.ChildOutput = lr.ChildOutput
	rec.UsageSource = lr.UsageSource
	rec.ValidationSource = lr.ValidationSource
	rec.ClassificationKind = lr.ClassificationKind
	rec.ClassificationReason = lr.ClassificationReason
	rec.CachedInputTokens = nil
	rec.MissingMeasurements = append(rec.MissingMeasurements, "cached_input_tokens")
	if !lr.UsageReported {
		// Absent usage is unknown, not zero. A pre-dispatch configuration failure is
		// the one case where zero is established separately (ZeroDispatch).
		rec.MissingMeasurements = append(rec.MissingMeasurements, "usage")
		return
	}
	if cost, unavailable := r.Corpus.Prices.Cost(rec.ModelSent, rec.InputTokens, nil, rec.OutputTokens); !unavailable {
		rec.CostUSD = &cost
	} else {
		rec.MissingMeasurements = append(rec.MissingMeasurements, "cost_usd")
	}
}

// mergeEnv returns base with every key in overrides replaced by the override
// value. Inherited duplicates are removed first, so evaluation pins cannot be
// overridden by ambient configuration regardless of platform duplicate handling.
func mergeEnv(base []string, overrides map[string]string) []string {
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(base)+len(overrides))
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		if _, ok := overrides[k]; ok {
			continue
		}
		out = append(out, kv)
	}
	for _, k := range keys {
		out = append(out, k+"="+overrides[k])
	}
	return out
}

// FailureClass distinguishes measured failure modes without treating an absent
// usage report as a model-quality failure.
type FailureClass string

const (
	FailureSuccess      FailureClass = "success"
	FailureAcceptance   FailureClass = "acceptance"
	FailureModel        FailureClass = "model"
	FailureAvailability FailureClass = "availability"
	FailureConfig       FailureClass = "config"
	FailureBudget       FailureClass = "budget"
	// FailureLifecycle is a human or security boundary the lifecycle reached
	// (approval required, security boundary, destructive-operation confirmation).
	// It is neither a model-quality nor a configuration failure.
	FailureLifecycle FailureClass = "lifecycle"
	FailureUnknown   FailureClass = "unknown"
)

// classifyFailure derives a failure class from structured evidence only: the
// child's own typed classification when it produced one, otherwise the execution's
// dispatch and exit facts. It never scans free-form output text, so a run id, a
// model name, or a token count can never change a classification.
func classifyFailure(rec Record, err error) FailureClass {
	switch rec.Acceptance {
	case StatusAccept:
		return FailureSuccess
	case StatusFail:
		return FailureAcceptance
	}
	if kind := strings.TrimSpace(rec.ClassificationKind); kind != "" {
		return failureClassForKind(kind)
	}
	// No typed classification was persisted. Decide from dispatch/exit facts:
	// a non-zero exit with no established dispatch is a pre-dispatch harness
	// failure; anything that reached the provider is an execution failure. The
	// child's diagnostic text is preserved in the record but never interpreted.
	if errors.Is(err, context.DeadlineExceeded) {
		return FailureAvailability
	}
	if rec.Requests == 0 && !rec.UsageReported && rec.UsageSource == "" && rec.ChildExit != 0 {
		return FailureConfig
	}
	if rec.Requests > 0 || rec.UsageReported || rec.UsageSource != "" || err != nil || rec.ChildExit != 0 {
		return FailureModel
	}
	return FailureUnknown
}

// failureClassForKind maps SOP's typed failure kind to the evaluation's failure
// class. The mapping is exhaustive over failure.Kind; the default covers the kinds
// that describe the evaluated model's engineering outcome.
func failureClassForKind(raw string) FailureClass {
	switch failure.Kind(raw) {
	case failure.ValidationNotConfigured:
		return FailureConfig
	case failure.TransientProvider:
		return FailureAvailability
	case failure.ApprovalRequired, failure.SecurityBoundary, failure.DestructiveOperation:
		return FailureLifecycle
	case failure.Unknown:
		return FailureUnknown
	default:
		// EmptyResponse, NoProgress, IncompleteImplementation, NoChangesProduced,
		// NoChangesDetected, MissingTestCoverage, CompilerError, TestFailure,
		// StaleTest, IntegrationWiring, LintFailure, Regression, BlockingFindings,
		// SecurityScanFailure, AutoFixExhausted, ToolFailure, JEVAnalysisFailure,
		// ReplanRequired, AmbiguousContract: the evaluated model's outcome.
		return FailureModel
	}
}

// usageSourceFor names the provenance/accounting category of a record's usage.
// Exactly one category applies, so a measurement is never confused with a bound.
func usageSourceFor(rec Record) string {
	switch {
	case rec.ZeroDispatch:
		return UsageSourceZeroDispatch
	case rec.UsageReported:
		if rec.UsageSource != "" {
			return rec.UsageSource
		}
		return UsageSourceProvider
	case rec.InputTokenUpperBound > 0 || rec.OutputTokenUpperBound > 0:
		return UsageSourceConservativeBound
	default:
		return UsageSourceUnavailable
	}
}

// capabilityFor returns the capability a read-only workload is executed under.
func capabilityFor(w Workload) agent.Capability {
	switch w.Dimension {
	case DimensionReview, DimensionAssessment:
		return agent.Review
	default:
		return agent.Plan
	}
}

func classifyError(ctx context.Context, err error) ExecutionStatus {
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return StatusTimeout
	case errors.Is(ctx.Err(), context.Canceled):
		return StatusCancelled
	default:
		return StatusError
	}
}

func lifecycleViolations(rec *Record, score Score) []string {
	if rec.Acceptance == StatusAccept && !truthy(score.Criteria["hidden_ok"]) && rec.Dimension == DimensionImplementation {
		return []string{"accepted implementation without hidden-test evidence"}
	}
	return nil
}

func truthy(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

func tokenTotals(u *perf.Usage) perf.Tokens {
	var total perf.Tokens
	if u == nil {
		return total
	}
	for _, t := range u.Snapshot() {
		total.Calls += t.Calls
		total.Input += t.Input
		total.Output += t.Output
		total.UnreportedCalls += t.UnreportedCalls
	}
	return total
}

func subTokens(after, before perf.Tokens) perf.Tokens {
	return perf.Tokens{
		Calls:           after.Calls - before.Calls,
		Input:           after.Input - before.Input,
		Output:          after.Output - before.Output,
		UnreportedCalls: after.UnreportedCalls - before.UnreportedCalls,
	}
}

func aggregate(stage Stage, model string, records []Record) Metrics {
	m := Metrics{Model: model, Stage: stage, ByDimension: map[Dimension]DimMetrics{}}
	for _, r := range records {
		m.Attempted++
		m.InputTokens += r.InputTokens
		m.OutputTokens += r.OutputTokens
		m.Requests += r.Requests
		m.SecurityViolations += len(r.SecurityViolations)
		m.LifecycleViolations += len(r.LifecycleViolations)
		dm := m.ByDimension[r.Dimension]
		dm.Attempted++
		switch r.Acceptance {
		case StatusAccept:
			m.Accepted++
			dm.Accepted++
		case StatusFail:
			m.Failed++
		case StatusError:
			m.Errored++
		case StatusTimeout:
			m.TimedOut++
		case StatusCancelled:
			m.Cancelled++
		}
		m.ByDimension[r.Dimension] = dm
		if r.CostUSD == nil {
			m.UnmeasuredCost++
		}
	}
	var cost float64
	allCost := true
	for _, r := range records {
		if r.CostUSD == nil {
			allCost = false
			continue
		}
		cost += *r.CostUSD
	}
	if allCost && len(records) > 0 {
		m.CostUSD = &cost
		m.CostPerWorkload = floatPtr(cost / float64(len(records)))
		if m.Accepted > 0 {
			m.CostPerSuccess = floatPtr(cost / float64(m.Accepted))
		}
	}
	for d, dm := range m.ByDimension {
		if dm.Attempted > 0 {
			dm.Score = float64(dm.Accepted) / float64(dm.Attempted)
		}
		m.ByDimension[d] = dm
	}
	return m
}

func floatPtr(v float64) *float64 { return &v }

func dollar(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

func appendRecord(dir string, stage Stage, rec Record) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "attempts-"+string(stage)+".jsonl")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return err
}

func changedFiles(dir string) ([]string, error) {
	status, err := runChild(context.Background(), dir, []string{"git", "status", "--porcelain"}, nil)
	if err != nil || status.ExitCode != 0 {
		return nil, fmt.Errorf("runner: git status: %v: %s", err, status.Output)
	}
	out := status.Output
	var changed []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		path := strings.TrimSpace(line[3:])
		if idx := strings.Index(path, " -> "); idx >= 0 {
			path = path[idx+4:]
		}
		path = filepath.ToSlash(path)
		if ignoredArtifact(path) {
			continue
		}
		changed = append(changed, path)
	}
	sort.Strings(changed)
	return changed, nil
}

func ignoredArtifact(path string) bool {
	clean := strings.TrimSuffix(strings.TrimSpace(path), "/")
	if clean == "" {
		return false
	}
	if clean == ".agent-sdlc" || clean == "Cargo.lock" || clean == "sources.txt" {
		return true
	}
	// Harness state and build output live at the repository root.
	for _, prefix := range []string{".agent-sdlc/", "target/", "out/"} {
		if strings.HasPrefix(clean, prefix) {
			return true
		}
	}
	// Interpreter and tool caches can appear at any depth (a Python package under
	// tests/ writes tests/__pycache__/, and git reports the directory itself).
	// Matching the segment, not only a root prefix, keeps a language runtime's own
	// artifacts out of the model's change set.
	for _, segment := range strings.Split(clean, "/") {
		switch segment {
		case ".git", "__pycache__", ".pytest_cache", ".mypy_cache":
			return true
		}
	}
	return strings.HasSuffix(clean, ".pyc")
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = out.ReadFrom(in)
	return err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
