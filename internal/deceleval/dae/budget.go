package dae

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/perf"
)

// ErrBudgetClosed is returned when a closed budget is used.
var ErrBudgetClosed = errors.New("dae: budget is closed")

// ErrMachineBudgetExceeded is returned when the DAE-001 machine-time cap is
// exhausted before a request is dispatched.
var ErrMachineBudgetExceeded = errors.New("dae: machine-time budget exceeded")

// Summary is the post-run accounting, including historical consumption.
type Summary struct {
	Authorization           string   `json:"authorization"`
	Limits                  Limits   `json:"limits"`
	Historical              Consumed `json:"historical"`
	Current                 Consumed `json:"current"`
	Combined                Consumed `json:"combined"`
	RemainingRequests       int64    `json:"remaining_requests"`
	RemainingTokens         int64    `json:"remaining_tokens"`
	RemainingMachineSeconds float64  `json:"remaining_machine_seconds"`
	EffectiveRequestCap     int64    `json:"effective_request_cap"`
	EffectiveTokenCap       int64    `json:"effective_token_cap"`
	UsageReported           bool     `json:"usage_reported"`
	WithinLimits            bool     `json:"within_limits"`
	Closed                  bool     `json:"closed"`
}

// Budget enforces the remaining DAE-001 request/token caps through internal/perf
// and tracks historical consumption and machine time around them.
type Budget struct {
	auth *Authorization

	usage *perf.Usage
	start time.Time

	prevRequests    string
	prevRequestsSet bool
	prevTokens      string
	prevTokensSet   bool

	effectiveRequests int64
	effectiveTokens   int64

	requestsUsed  int64
	inputTokens   int64
	outputTokens  int64
	usageReported bool
	closed        bool
}

// NewBudget validates the remaining capacity, saves the current SOP_AGENT_* cap
// environment, and installs the tighter of the remaining capacity and any
// operator-set cap. The caller must Close the budget to restore the environment.
func NewBudget(a *Authorization) (*Budget, error) {
	if err := a.Validate(); err != nil {
		return nil, err
	}
	if a.RemainingRequests() <= 0 {
		return nil, fmt.Errorf("dae: no requests remaining")
	}
	if a.RemainingTokens() <= 0 {
		return nil, fmt.Errorf("dae: no tokens remaining")
	}
	if a.RemainingMachineSeconds() <= 0 {
		return nil, fmt.Errorf("dae: no machine time remaining")
	}

	effectiveRequests, err := tighterCap(perf.EnvMaxRequests, a.RemainingRequests())
	if err != nil {
		return nil, err
	}
	effectiveTokens, err := tighterCap(perf.EnvMaxTotalTokens, a.RemainingTokens())
	if err != nil {
		return nil, err
	}

	b := &Budget{
		auth:              a,
		usage:             &perf.Usage{},
		start:             time.Now(),
		effectiveRequests: effectiveRequests,
		effectiveTokens:   effectiveTokens,
		usageReported:     true,
	}
	b.prevRequests, b.prevRequestsSet = os.LookupEnv(perf.EnvMaxRequests)
	b.prevTokens, b.prevTokensSet = os.LookupEnv(perf.EnvMaxTotalTokens)
	if err := os.Setenv(perf.EnvMaxRequests, strconv.FormatInt(effectiveRequests, 10)); err != nil {
		return nil, err
	}
	if err := os.Setenv(perf.EnvMaxTotalTokens, strconv.FormatInt(effectiveTokens, 10)); err != nil {
		restoreEnv(perf.EnvMaxRequests, b.prevRequests, b.prevRequestsSet)
		return nil, err
	}
	return b, nil
}

// tighterCap returns the smaller of the remaining authorization cap and an
// operator-set cap. An invalid operator cap fails closed.
func tighterCap(envKey string, remaining int64) (int64, error) {
	raw, ok := os.LookupEnv(envKey)
	if !ok || strings.TrimSpace(raw) == "" {
		return remaining, nil
	}
	v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("dae: %s is set to invalid value %q; refusing to weaken the budget", envKey, raw)
	}
	if v < remaining {
		return v, nil
	}
	return remaining, nil
}

// Context returns a context carrying the budget's shared perf.Usage collector.
func (b *Budget) Context(ctx context.Context) context.Context {
	return perf.WithUsage(ctx, b.usage)
}

// CheckRequest applies the machine-time cap, then the existing token and
// request budget checks, in that order. A successful request reservation is
// counted immediately, before dispatch, so a failed provider call still counts.
func (b *Budget) CheckRequest(ctx context.Context) error {
	if b.closed {
		return ErrBudgetClosed
	}
	if b.remainingMachineSeconds() <= 0 {
		return ErrMachineBudgetExceeded
	}
	if err := perf.CheckTokenBudget(ctx); err != nil {
		return err
	}
	if err := perf.CheckRequestBudget(ctx); err != nil {
		return err
	}
	b.requestsUsed++
	return nil
}

// RecordUsage records one provider response against the token budget. A call
// whose server did not report usage is recorded as unreported, which makes the
// next token-budget check fail closed.
func (b *Budget) RecordUsage(ctx context.Context, model string, input, output int, reported bool) {
	perf.AddUsageWithReport(ctx, model, input, output, reported)
	b.inputTokens += int64(input)
	b.outputTokens += int64(output)
	if !reported {
		b.usageReported = false
	}
}

// Close restores the operator's original SOP_AGENT_* cap environment. It is
// idempotent.
func (b *Budget) Close() {
	if b.closed {
		return
	}
	restoreEnv(perf.EnvMaxRequests, b.prevRequests, b.prevRequestsSet)
	restoreEnv(perf.EnvMaxTotalTokens, b.prevTokens, b.prevTokensSet)
	b.closed = true
}

func restoreEnv(key, value string, wasSet bool) {
	if wasSet {
		_ = os.Setenv(key, value)
		return
	}
	_ = os.Unsetenv(key)
}

// Summary reports historical plus current consumption and the remaining caps.
func (b *Budget) Summary() Summary {
	historical := b.auth.Consumed
	current := Consumed{
		Requests:       b.requestsUsed,
		InputTokens:    b.inputTokens,
		OutputTokens:   b.outputTokens,
		MachineSeconds: time.Since(b.start).Seconds(),
	}
	combined := Consumed{
		Requests:       historical.Requests + current.Requests,
		InputTokens:    historical.InputTokens + current.InputTokens,
		OutputTokens:   historical.OutputTokens + current.OutputTokens,
		MachineSeconds: historical.MachineSeconds + current.MachineSeconds,
	}
	remainingRequests := b.auth.Limits.Requests - combined.Requests
	remainingTokens := b.auth.Limits.TotalTokens - combined.InputTokens - combined.OutputTokens
	remainingMachine := b.auth.Limits.MachineMinutes*60 - combined.MachineSeconds
	within := combined.Requests <= b.auth.Limits.Requests &&
		combined.InputTokens+combined.OutputTokens <= b.auth.Limits.TotalTokens &&
		combined.MachineSeconds <= b.auth.Limits.MachineMinutes*60
	return Summary{
		Authorization:           b.auth.ID,
		Limits:                  b.auth.Limits,
		Historical:              historical,
		Current:                 current,
		Combined:                combined,
		RemainingRequests:       remainingRequests,
		RemainingTokens:         remainingTokens,
		RemainingMachineSeconds: remainingMachine,
		EffectiveRequestCap:     b.effectiveRequests,
		EffectiveTokenCap:       b.effectiveTokens,
		UsageReported:           b.usageReported,
		WithinLimits:            within,
		Closed:                  b.closed,
	}
}

func (b *Budget) remainingMachineSeconds() float64 {
	return b.auth.RemainingMachineSeconds() - time.Since(b.start).Seconds()
}
