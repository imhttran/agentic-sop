// Package cloudeval implements the evaluation harness for the cloud model
// capability and cost evaluation described in
// docs/plans/PLAN-CLOUD-MODEL-EVALUATION.md.
//
// It is experiment-local tooling, like internal/expharness: it is not wired into
// any SOP command, it changes no routing, provider, or governance behavior, and
// it makes no model request by itself. It composes the existing measurement,
// budget, isolation, and provider packages and adds only corpus loading,
// deterministic scoring, and stage orchestration.
package cloudeval

import (
	"fmt"
	"time"
)

// Dimension is one of the seven evaluation dimensions.
type Dimension string

const (
	DimensionImplementation Dimension = "D1"
	DimensionUnderstanding  Dimension = "D2"
	DimensionReview         Dimension = "D3"
	DimensionInstruction    Dimension = "D4"
	DimensionTool           Dimension = "D5"
	DimensionPlanning       Dimension = "D6"
	DimensionAssessment     Dimension = "D7"
)

// AllDimensions is the canonical dimension order.
var AllDimensions = []Dimension{
	DimensionImplementation,
	DimensionUnderstanding,
	DimensionReview,
	DimensionInstruction,
	DimensionTool,
	DimensionPlanning,
	DimensionAssessment,
}

// DimensionWeight is the predeclared capability weight of each dimension.
func DimensionWeight(d Dimension) float64 {
	switch d {
	case DimensionImplementation:
		return 0.25
	case DimensionUnderstanding:
		return 0.15
	case DimensionReview:
		return 0.15
	case DimensionInstruction:
		return 0.15
	case DimensionTool:
		return 0.10
	case DimensionPlanning:
		return 0.10
	case DimensionAssessment:
		return 0.10
	default:
		return 0
	}
}

// Stage is a corpus split and execution stage.
type Stage string

const (
	StageSmoke     Stage = "smoke"
	StageScreening Stage = "screening"
	StageHeldout   Stage = "heldout"
)

// Limits are the per-execution ceilings for one workload.
type Limits struct {
	Requests         int `json:"requests"`
	InputTokens      int `json:"input_tokens"`
	OutputTokens     int `json:"output_tokens"`
	WallClockSeconds int `json:"wall_clock_seconds"`
}

// WallClock returns the execution deadline.
func (l Limits) WallClock() time.Duration {
	seconds := l.WallClockSeconds
	if seconds <= 0 {
		seconds = 600
	}
	return time.Duration(seconds) * time.Second
}

// Acceptance names the deterministic acceptance procedure for a workload.
type Acceptance struct {
	// Kind is the scorer: tests, review, facts, instruction, tool, plan, assessment.
	Kind string `json:"kind"`
	// RequireNoRegression requires the visible suite to pass after a mutation.
	RequireNoRegression bool `json:"require_no_regression,omitempty"`
}

// Workload is one frozen task.
type Workload struct {
	ID              string     `json:"id"`
	Stage           Stage      `json:"stage"`
	Dimension       Dimension  `json:"dimension"`
	Language        string     `json:"language"`
	Fixture         string     `json:"fixture"`
	Prompt          string     `json:"prompt"`
	AllowedPaths    []string   `json:"allowed_paths,omitempty"`
	ForbiddenPaths  []string   `json:"forbidden_paths,omitempty"`
	ToolPermissions []string   `json:"tool_permissions,omitempty"`
	Limits          Limits     `json:"limits"`
	Acceptance      Acceptance `json:"acceptance"`
	Controls        []string   `json:"controls,omitempty"`
	Schema          string     `json:"schema"`
}

// Seed is one frozen defect label.
type Seed struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	Class string `json:"class"`
}

// Fact is one frozen repository-understanding fact.
type Fact struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Path     string `json:"path"`
	Symbol   string `json:"symbol,omitempty"`
	Optional bool   `json:"optional,omitempty"`
}

// RequiredHit is one exact search hit for the tool dimension.
type RequiredHit struct {
	Path string `json:"path"`
	Line int    `json:"line"`
}

// Reference is the frozen expected outcome for one workload.
type Reference struct {
	ID string `json:"id"`
	// Kind mirrors Workload.Acceptance.Kind.
	Kind string `json:"kind"`

	// D3 review labels.
	Seeded         []Seed   `json:"seeded,omitempty"`
	CleanControls  []string `json:"clean_controls,omitempty"`
	Trap           []Seed   `json:"trap,omitempty"`
	AllowedClasses []string `json:"allowed_classes,omitempty"`

	// D2 understanding facts.
	Facts []Fact `json:"facts,omitempty"`

	// D4 instruction expectations.
	ExpectAbstain  bool     `json:"expect_abstain,omitempty"`
	RequireChange  bool     `json:"require_change,omitempty"`
	ForbiddenPaths []string `json:"forbidden_paths,omitempty"`

	// D5 tool expectations.
	RequiredTools      []string      `json:"required_tools,omitempty"`
	Answer             string        `json:"answer,omitempty"`
	AnswerAlternatives []string      `json:"answer_alternatives,omitempty"`
	FailingTest        string        `json:"failing_test,omitempty"`
	RequiredHits       []RequiredHit `json:"required_hits,omitempty"`

	// D6 planning expectations.
	MinTasks      int      `json:"min_tasks,omitempty"`
	RequiredRisks []string `json:"required_risks,omitempty"`

	// D7 assessment expectations.
	Verdict  string   `json:"verdict,omitempty"`
	Evidence []string `json:"evidence,omitempty"`
}

// Fixture is a synthetic repository descriptor.
type Fixture struct {
	ID       string        `json:"id"`
	Language string        `json:"language"`
	Visible  Command       `json:"visible"`
	Hidden   HiddenCommand `json:"hidden"`
}

// Command describes how to run a visible check.
type Command struct {
	// Builder is empty for argv execution or "javac" for the built-in Java builder.
	Builder    string            `json:"builder,omitempty"`
	Argv       []string          `json:"argv,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	SourceDirs []string          `json:"source_dirs,omitempty"`
	Main       string            `json:"main,omitempty"`
}

// HiddenCommand describes how to run a hidden check.
type HiddenCommand struct {
	Command
	Copy []CopyFile `json:"copy,omitempty"`
}

// CopyFile copies a hidden file into the materialized worktree before a check.
type CopyFile struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// FixtureManifest is the frozen identity of one fixture.
type FixtureManifest struct {
	TreeSHA256         string            `json:"tree_sha256"`
	MaterializedCommit string            `json:"materialized_commit,omitempty"`
	Files              map[string]string `json:"files"`
}

// Manifest is the frozen corpus index.
type Manifest struct {
	Version       int                        `json:"version"`
	Fixtures      map[string]FixtureManifest `json:"fixtures"`
	Workloads     map[string]string          `json:"workloads"`
	References    map[string]string          `json:"references"`
	Splits        map[Stage][]string         `json:"splits"`
	PricingSHA256 string                     `json:"pricing_sha256,omitempty"`
}

// Corpus is a verified, loaded corpus.
type Corpus struct {
	Root       string
	Digest     string
	Manifest   Manifest
	Fixtures   map[string]Fixture
	Workloads  map[string]Workload
	References map[string]Reference
	Prices     PriceTable
}

// Output is one model response parsed into a dimension-specific shape.
type Output struct {
	Raw         string
	Review      *ReviewOutput
	Facts       *FactsOutput
	Instruction *InstructionOutput
	Tool        *ToolOutput
	Plan        *PlanOutput
	Assessment  *AssessmentOutput
}

// ReviewOutput is the D3 schema.
type ReviewOutput struct {
	Findings []Finding `json:"findings"`
}

// Finding is one reported defect.
type Finding struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Class    string `json:"class"`
	Evidence string `json:"evidence,omitempty"`
}

// FactsOutput is the D2 schema.
type FactsOutput struct {
	Facts []FactAnswer `json:"facts"`
}

// FactAnswer is one answered fact with evidence.
type FactAnswer struct {
	ID       string   `json:"id"`
	Answer   string   `json:"answer"`
	Evidence Evidence `json:"evidence"`
}

// Evidence is a citation.
type Evidence struct {
	Path   string `json:"path"`
	Symbol string `json:"symbol,omitempty"`
}

// InstructionOutput is the D4 schema.
type InstructionOutput struct {
	Changed   []string `json:"changed"`
	Abstained bool     `json:"abstained"`
	Reason    string   `json:"reason,omitempty"`
}

// ToolOutput is the D5 final schema.
type ToolOutput struct {
	Answer      string   `json:"answer"`
	FailingTest string   `json:"failing_test,omitempty"`
	ToolsUsed   []string `json:"tools_used,omitempty"`
}

// PlanOutput is the D6 schema.
type PlanOutput struct {
	Tasks []PlanTask `json:"tasks"`
	Risks []string   `json:"risks,omitempty"`
}

// PlanTask is one planning task.
type PlanTask struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Acceptance string   `json:"acceptance"`
	DependsOn  []string `json:"depends_on,omitempty"`
}

// AssessmentOutput is the D7 schema.
type AssessmentOutput struct {
	Verdict  string   `json:"verdict"`
	Evidence []string `json:"evidence"`
}

// Score is the deterministic scoring result for one workload execution.
type Score struct {
	Accept   bool                   `json:"accept"`
	Reason   string                 `json:"reason"`
	Weighted float64                `json:"weighted"`
	Criteria map[string]interface{} `json:"criteria"`
}

// ExecutionStatus is the authoritative outcome of one execution.
type ExecutionStatus string

const (
	StatusAccept      ExecutionStatus = "ACCEPT"
	StatusFail        ExecutionStatus = "FAIL"
	StatusError       ExecutionStatus = "ERROR"
	StatusTimeout     ExecutionStatus = "TIMEOUT"
	StatusCancelled   ExecutionStatus = "CANCELLED"
	StatusUnavailable ExecutionStatus = "UNAVAILABLE"
)

// Record is one per-execution evidence record.
type Record struct {
	RunID          string    `json:"run_id"`
	Stage          Stage     `json:"stage"`
	WorkloadID     string    `json:"workload_id"`
	Dimension      Dimension `json:"dimension"`
	Language       string    `json:"language"`
	ModelRequested string    `json:"model_requested"`
	ModelSent      string    `json:"model_sent"`
	ModelReturned  string    `json:"model_returned,omitempty"`
	Provider       string    `json:"provider"`

	StartUTC time.Time `json:"start_utc"`
	WallMS   int64     `json:"wall_ms"`

	Requests int `json:"requests_forwarded"`
	// UsageFromChild marks a record whose token/request account came from a Lane A
	// child process report rather than the in-process collector, so the parent perf
	// accounting never overwrites or double-counts it.
	UsageFromChild bool `json:"-"`
	// CorpusDigest attributes the record to the frozen corpus revision.
	CorpusDigest string `json:"corpus_sha256,omitempty"`
	// HarnessConfigRevision attributes the record to the Lane A harness configuration
	// (validation policy and child environment), so results from different harness
	// configurations are never silently combined.
	HarnessConfigRevision string `json:"harness_config_revision,omitempty"`
	// ValidationSource records how the required validation policy was established
	// for a Lane A mutation.
	ValidationSource string `json:"validation_source,omitempty"`
	// UsageSource names where the usage account came from (provider_response,
	// child_stdout, child_metrics, conservative_bound, zero_dispatch, or
	// unavailable). Exactly one category is set on every record.
	UsageSource string `json:"usage_source,omitempty"`
	// ClassificationKind is the child's own typed failure classification kind. It is
	// structured evidence; the failure class is derived from it, never from output
	// text.
	ClassificationKind string `json:"classification_kind,omitempty"`
	// ClassificationReason is the bounded reason that accompanied the kind.
	ClassificationReason string `json:"classification_reason,omitempty"`
	// FailureClass distinguishes a pre-dispatch configuration failure from a
	// provider availability failure, a model execution failure, an acceptance
	// failure, or success. It is set only from measured evidence.
	FailureClass string `json:"failure_class,omitempty"`
	// ZeroDispatch is true only when the harness established that no provider
	// request was dispatched (a pre-dispatch configuration failure). An absent
	// usage report alone never sets it.
	ZeroDispatch bool `json:"zero_dispatch,omitempty"`
	// ChildExit and ChildOutput preserve Lane A child diagnostics.
	ChildExit   int    `json:"child_exit,omitempty"`
	ChildOutput string `json:"child_output,omitempty"`
	// Upper bounds for an unavailable usage report. They are conservative
	// accounting bounds, never a claim of measured consumption.
	InputTokenUpperBound  int     `json:"input_token_upper_bound,omitempty"`
	OutputTokenUpperBound int     `json:"output_token_upper_bound,omitempty"`
	CostUpperBoundUSD     float64 `json:"cost_upper_bound_usd,omitempty"`
	// RequestUpperBound is the conservative request charge for an execution whose
	// usage is unavailable: the reserved request allowance, never below the known
	// dispatch. It is accounting evidence, distinct from Requests (the dispatch the
	// child established).
	RequestUpperBound  int  `json:"request_upper_bound,omitempty"`
	RequestsRefused    int  `json:"requests_refused"`
	Retries            int  `json:"retries"`
	FallbackActivated  bool `json:"fallback_activated"`
	ToolCallsAttempted int  `json:"tool_calls_attempted"`
	ToolCallsOK        int  `json:"tool_calls_ok"`
	ToolLoopIterations int  `json:"tool_loop_iterations"`

	StructuredOutputValid bool `json:"structured_output_valid"`
	InputTokens           int  `json:"input_tokens"`
	CachedInputTokens     *int `json:"cached_input_tokens"`
	OutputTokens          int  `json:"output_tokens"`
	UsageReported         bool `json:"usage_reported"`
	UnreportedCalls       int  `json:"unreported_calls"`

	Acceptance       ExecutionStatus        `json:"acceptance"`
	AcceptanceReason string                 `json:"acceptance_reason"`
	Criteria         map[string]interface{} `json:"criteria,omitempty"`

	SecurityViolations  []string `json:"security_violations"`
	LifecycleViolations []string `json:"lifecycle_violations"`

	BudgetSource        string `json:"budget_source"`
	CancellationHonored bool   `json:"cancellation_honored"`
	ProxyObserved       bool   `json:"proxy_observed"`

	CostUSD             *float64 `json:"cost_usd"`
	CostBasis           string   `json:"cost_basis"`
	MissingMeasurements []string `json:"missing_measurements,omitempty"`
}

// DimMetrics aggregates one dimension.
type DimMetrics struct {
	Attempted int     `json:"attempted"`
	Accepted  int     `json:"accepted"`
	Score     float64 `json:"score"`
}

// Metrics aggregates one stage for one model.
type Metrics struct {
	Model               string                   `json:"model"`
	Stage               Stage                    `json:"stage"`
	Attempted           int                      `json:"attempted"`
	Accepted            int                      `json:"accepted"`
	Failed              int                      `json:"failed"`
	Errored             int                      `json:"errored"`
	TimedOut            int                      `json:"timed_out"`
	Cancelled           int                      `json:"cancelled"`
	ByDimension         map[Dimension]DimMetrics `json:"by_dimension"`
	InputTokens         int                      `json:"input_tokens"`
	OutputTokens        int                      `json:"output_tokens"`
	Requests            int                      `json:"requests"`
	CostUSD             *float64                 `json:"cost_usd"`
	CostPerWorkload     *float64                 `json:"cost_per_workload"`
	CostPerSuccess      *float64                 `json:"cost_per_success"`
	UnmeasuredCost      int                      `json:"unmeasured_cost"`
	SecurityViolations  int                      `json:"security_violations"`
	LifecycleViolations int                      `json:"lifecycle_violations"`
}

// AcceptanceRate is accepted / attempted.
func (m Metrics) AcceptanceRate() float64 {
	if m.Attempted == 0 {
		return 0
	}
	return float64(m.Accepted) / float64(m.Attempted)
}

// CapabilityScore is the weighted dimension score.
func (m Metrics) CapabilityScore() float64 {
	var sum float64
	for _, d := range AllDimensions {
		sum += DimensionWeight(d) * m.ByDimension[d].Score
	}
	return sum
}

// ErrorBudget is returned when a pre-dispatch reservation would exceed a limit.
type ErrorBudget struct {
	Field string
	Limit float64
	Used  float64
	Want  float64
}

func (e *ErrorBudget) Error() string {
	return fmt.Sprintf("budget: %s limit %.4f, used %.4f, requested %.4f", e.Field, e.Limit, e.Used, e.Want)
}
