package cloudeval

import (
	"fmt"
	"sync"
	"time"
)

// EnforcementClass distinguishes a hard pre-dispatch limit from an estimate and
// from a retrospective measurement.
type EnforcementClass string

const (
	// EnforceablePreDispatch is checked and reserved before an execution starts.
	EnforceablePreDispatch EnforcementClass = "enforceable_pre_dispatch"
	// EstimatedPreDispatch reserves a conservative upper bound before dispatch.
	EstimatedPreDispatch EnforcementClass = "estimated_pre_dispatch"
	// Retrospective is measured after an execution completes.
	Retrospective EnforcementClass = "retrospective"
)

// Enforcement classifies one budget field. The classification is reported next
// to every budget so an estimate is never presented as a hard limit.
func Enforcement(field string) EnforcementClass {
	switch field {
	case "executions", "requests", "tokens":
		return EnforceablePreDispatch
	case "cost":
		return EstimatedPreDispatch
	default:
		return Retrospective
	}
}

// Budget is a stage resource envelope. Tokens is input plus output tokens.
// InputTokens and OutputTokens are separate ceilings; when either is zero it is
// not enforced separately (legacy envelopes).
type Budget struct {
	Executions   int           `json:"executions"`
	Requests     int           `json:"requests"`
	Tokens       int           `json:"tokens"`
	InputTokens  int           `json:"input_tokens,omitempty"`
	OutputTokens int           `json:"output_tokens,omitempty"`
	CostUSD      float64       `json:"cost_usd"`
	WallClock    time.Duration `json:"wall_clock"`
}

// Add combines two budgets.
func (b Budget) Add(o Budget) Budget {
	return Budget{
		Executions:   b.Executions + o.Executions,
		Requests:     b.Requests + o.Requests,
		Tokens:       b.Tokens + o.Tokens,
		InputTokens:  b.InputTokens + o.InputTokens,
		OutputTokens: b.OutputTokens + o.OutputTokens,
		CostUSD:      b.CostUSD + o.CostUSD,
		WallClock:    b.WallClock + o.WallClock,
	}
}

// Sub subtracts o from b. It is only used for reservations, where the caller has
// already proved the reservation fits.
func (b Budget) Sub(o Budget) Budget {
	return Budget{
		Executions:   b.Executions - o.Executions,
		Requests:     b.Requests - o.Requests,
		Tokens:       b.Tokens - o.Tokens,
		InputTokens:  b.InputTokens - o.InputTokens,
		OutputTokens: b.OutputTokens - o.OutputTokens,
		CostUSD:      b.CostUSD - o.CostUSD,
		WallClock:    b.WallClock - o.WallClock,
	}
}

// StageBudget returns the predeclared budget for one stage. Input and output
// token ceilings are the per-execution allowances summed over the stage's maximum
// model count, from BUDGETS.md.
func StageBudget(stage Stage) (Budget, error) {
	switch stage {
	case StageSmoke:
		return Budget{
			Executions: 21, Requests: 150, Tokens: 2_400_000,
			InputTokens: 1_540_000, OutputTokens: 329_000,
			CostUSD: 1.20, WallClock: 6 * time.Hour,
		}, nil
	case StageScreening:
		return Budget{
			Executions: 98, Requests: 510, Tokens: 9_700_000,
			InputTokens: 6_580_000, OutputTokens: 1_162_000,
			CostUSD: 4.50, WallClock: 22 * time.Hour,
		}, nil
	case StageHeldout:
		return Budget{
			Executions: 108, Requests: 675, Tokens: 12_300_000,
			InputTokens: 8_190_000, OutputTokens: 1_584_000,
			CostUSD: 21.40, WallClock: 26 * time.Hour,
		}, nil
	default:
		return Budget{}, fmt.Errorf("budget: unknown stage %q", stage)
	}
}

// ProgramBudget is the ceiling across every stage.
func ProgramBudget() Budget {
	return Budget{Executions: 227, Requests: 1400, Tokens: 25_000_000, CostUSD: 30.00, WallClock: 70 * time.Hour}
}

// PerfEnv returns the SOP budget environment for the stage. Requests and tokens
// are enforced pre-dispatch by internal/perf over the run-root usage collector.
func (b Budget) PerfEnv() map[string]string {
	env := map[string]string{}
	if b.Requests > 0 {
		env["SOP_AGENT_MAX_REQUESTS"] = fmt.Sprintf("%d", b.Requests)
	}
	if b.Tokens > 0 {
		env["SOP_AGENT_MAX_TOTAL_TOKENS"] = fmt.Sprintf("%d", b.Tokens)
	}
	return env
}

// Enforcer is a bounded, cumulative stage budget. It reserves one execution at a
// time, so concurrent callers cannot collectively exceed the stage envelope.
type Enforcer struct {
	mu        sync.Mutex
	limit     Budget
	committed Budget
	reserved  Budget
	start     time.Time
	now       func() time.Time
}

// NewEnforcer returns an enforcer for limit. now defaults to time.Now.
func NewEnforcer(limit Budget, now func() time.Time) *Enforcer {
	if now == nil {
		now = time.Now
	}
	return &Enforcer{limit: limit, now: now, start: now()}
}

// Reservation is one pre-dispatch claim.
type Reservation struct {
	e       *Enforcer
	est     Budget
	settled bool
}

// Reserve atomically claims one execution with a conservative upper bound. It
// returns *ErrorBudget when the claim would exceed any stage limit.
func (e *Enforcer) Reserve(est Budget) (*Reservation, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if elapsed := e.now().Sub(e.start); e.limit.WallClock > 0 && elapsed+est.WallClock > e.limit.WallClock {
		return nil, &ErrorBudget{Field: "wall_clock", Limit: e.limit.WallClock.Seconds(), Used: elapsed.Seconds(), Want: est.WallClock.Seconds()}
	}
	next := e.committed.Add(e.reserved).Add(est)
	if err := checkBudget(e.limit, next); err != nil {
		return nil, err
	}
	e.reserved = e.reserved.Add(est)
	return &Reservation{e: e, est: est}, nil
}

// Settle releases the estimate and commits the measured usage.
func (r *Reservation) Settle(actual Budget) {
	if r == nil || r.settled {
		return
	}
	r.settled = true
	r.e.mu.Lock()
	defer r.e.mu.Unlock()
	r.e.reserved = r.e.reserved.Sub(r.est)
	r.e.committed = r.e.committed.Add(actual)
}

// Release returns the reservation without committing usage (a refused or
// cancelled execution that consumed nothing measured).
func (r *Reservation) Release() {
	if r == nil || r.settled {
		return
	}
	r.settled = true
	r.e.mu.Lock()
	defer r.e.mu.Unlock()
	r.e.reserved = r.e.reserved.Sub(r.est)
}

// Seed commits historical consumption (from a prior attempt) without reserving.
// It is used to reconcile a preserved ledger before dispatch; it never relaxes a
// limit.
func (e *Enforcer) Seed(historical Budget) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.committed = e.committed.Add(historical)
}

// Snapshot returns the limit, committed usage, and outstanding reservation.
func (e *Enforcer) Snapshot() (limit, committed, reserved Budget) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.limit, e.committed, e.reserved
}

// Remaining returns the uncommitted and unreserved envelope.
func (e *Enforcer) Remaining() Budget {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.limit.Sub(e.committed).Sub(e.reserved)
}

// Elapsed returns the stage wall clock so far.
func (e *Enforcer) Elapsed() time.Duration {
	return e.now().Sub(e.start)
}

func checkBudget(limit, want Budget) error {
	if limit.Executions > 0 && want.Executions > limit.Executions {
		return &ErrorBudget{Field: "executions", Limit: float64(limit.Executions), Used: float64(want.Executions), Want: float64(want.Executions)}
	}
	if limit.Requests > 0 && want.Requests > limit.Requests {
		return &ErrorBudget{Field: "requests", Limit: float64(limit.Requests), Used: float64(want.Requests), Want: float64(want.Requests)}
	}
	if limit.Tokens > 0 && want.Tokens > limit.Tokens {
		return &ErrorBudget{Field: "tokens", Limit: float64(limit.Tokens), Used: float64(want.Tokens), Want: float64(want.Tokens)}
	}
	if limit.InputTokens > 0 && want.InputTokens > limit.InputTokens {
		return &ErrorBudget{Field: "input_tokens", Limit: float64(limit.InputTokens), Used: float64(want.InputTokens), Want: float64(want.InputTokens)}
	}
	if limit.OutputTokens > 0 && want.OutputTokens > limit.OutputTokens {
		return &ErrorBudget{Field: "output_tokens", Limit: float64(limit.OutputTokens), Used: float64(want.OutputTokens), Want: float64(want.OutputTokens)}
	}
	if limit.CostUSD > 0 && want.CostUSD > limit.CostUSD {
		return &ErrorBudget{Field: "cost", Limit: limit.CostUSD, Used: want.CostUSD, Want: want.CostUSD}
	}
	return nil
}
