package perf

import (
	"context"
	"sort"
	"sync"
)

// Tokens is one model's token usage as its server reported it.
type Tokens struct {
	Calls  int64 `json:"calls"`
	Input  int64 `json:"input"`
	Output int64 `json:"output"`
	// UnreportedCalls counts calls whose server did not report usage. It is kept
	// separate from Calls so an absent report is never rendered as zero tokens: the
	// totals above cover only the calls that actually reported usage.
	UnreportedCalls int64 `json:"unreported_calls,omitempty"`
}

// add combines two token records, including the unreported-call count.
func (t Tokens) add(o Tokens) Tokens {
	t.Calls += o.Calls
	t.Input += o.Input
	t.Output += o.Output
	t.UnreportedCalls += o.UnreportedCalls
	return t
}

// Usage collects the token usage of every model call made under one context,
// whichever stage or client made it (implement, fix, plan, review, JEV). It is
// safe for concurrent use. It is diagnostic only: counts come from the server's
// own report, and a server that reports none adds a call with zero tokens.
type Usage struct {
	mu      sync.Mutex
	byModel map[string]Tokens
	// parent, when set, also receives every recorded call. A per-worker child
	// collector keeps that worker's attribution while the run-level parent keeps
	// the aggregate that token-budget enforcement reads.
	parent *Usage

	// reservedRequests counts provider requests reserved for dispatch on the run
	// root. It is only used on the root collector and is guarded by mu.
	reservedRequests int64
}

// NewChildUsage returns a usage collector that also forwards every recorded call
// to parent. The child keeps per-worker attribution; the parent keeps the
// run-wide aggregate, so replacing the context value with a child never weakens
// budget enforcement.
func NewChildUsage(parent *Usage) *Usage {
	return &Usage{parent: parent}
}

// root returns the outermost collector, so budget enforcement always reads the
// run aggregate rather than one worker's slice.
func (u *Usage) root() *Usage {
	seen := 0
	for u != nil && u.parent != nil && seen < 64 {
		u = u.parent
		seen++
	}
	return u
}

// reserveRequest atomically claims one provider-request slot on the run
// aggregate. It returns the number dispatched so far (after a successful claim)
// and whether the claim fit within max. The claim happens before the HTTP
// request, so concurrent workers can never collectively exceed max.
func (u *Usage) reserveRequest(max int64) (int64, bool) {
	root := u.root()
	root.mu.Lock()
	defer root.mu.Unlock()
	if root.reservedRequests >= max {
		return root.reservedRequests, false
	}
	root.reservedRequests++
	return root.reservedRequests, true
}

// Snapshot returns a copy of this collector's own usage, or nil when no call was
// recorded. It is the per-worker attribution view.
func (u *Usage) Snapshot() map[string]Tokens {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.byModel) == 0 {
		return nil
	}
	out := make(map[string]Tokens, len(u.byModel))
	for m, t := range u.byModel {
		out[m] = t
	}
	return out
}

type usageKey struct{}

// WithUsage returns ctx carrying u, so model clients below it can report into it.
func WithUsage(ctx context.Context, u *Usage) context.Context {
	return context.WithValue(ctx, usageKey{}, u)
}

// UsageCollector returns the usage collector carried by ctx, or nil. It lets a
// caller reuse the run-root collector so a budget spans plan preparation and
// execution instead of starting fresh at each stage.
func UsageCollector(ctx context.Context) *Usage {
	u, _ := ctx.Value(usageKey{}).(*Usage)
	return u
}

// AddUsage records one model call on the Usage carried by ctx, if any. It treats
// the call as having reported usage; use AddUsageWithReport when the server may
// omit it.
func AddUsage(ctx context.Context, model string, input, output int) {
	AddUsageWithReport(ctx, model, input, output, true)
}

// AddUsageWithReport records one model call and whether its server reported
// token usage. An unreported call increments UnreportedCalls instead of silently
// recording zero tokens, so a missing report stays distinguishable from a
// measured zero.
func AddUsageWithReport(ctx context.Context, model string, input, output int, reported bool) {
	u, _ := ctx.Value(usageKey{}).(*Usage)
	if u == nil {
		return
	}
	u.record(model, input, output, reported)
}

// record adds one call to this collector and forwards it to the parent chain.
func (u *Usage) record(model string, input, output int, reported bool) {
	if u == nil {
		return
	}
	u.mu.Lock()
	if u.byModel == nil {
		u.byModel = map[string]Tokens{}
	}
	t := u.byModel[model]
	t.Calls++
	// A negative count is not a usable report: counting it would lower the
	// total and let a run slip under its token budget.
	if reported && input >= 0 && output >= 0 {
		t.Input += int64(input)
		t.Output += int64(output)
	} else {
		t.UnreportedCalls++
	}
	u.byModel[model] = t
	parent := u.parent
	u.mu.Unlock()
	parent.record(model, input, output, reported)
}

// UsageFrom returns a copy of the usage carried by ctx, or nil when there is none
// or no call was recorded.
func UsageFrom(ctx context.Context) map[string]Tokens {
	u, _ := ctx.Value(usageKey{}).(*Usage)
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.byModel) == 0 {
		return nil
	}
	out := make(map[string]Tokens, len(u.byModel))
	for m, t := range u.byModel {
		out[m] = t
	}
	return out
}

// TotalTokens sums a usage map across models.
func TotalTokens(byModel map[string]Tokens) Tokens {
	var sum Tokens
	for _, t := range byModel {
		sum = sum.add(t)
	}
	return sum
}

// sortedModels lists a usage map's models in a stable order.
func sortedModels(byModel map[string]Tokens) []string {
	names := make([]string, 0, len(byModel))
	for m := range byModel {
		names = append(names, m)
	}
	sort.Strings(names)
	return names
}

func addTokens(a, b map[string]Tokens) map[string]Tokens {
	if len(b) == 0 {
		return a
	}
	out := make(map[string]Tokens, len(a)+len(b))
	for m, t := range a {
		out[m] = t
	}
	for m, t := range b {
		s := out[m]
		s = s.add(t)
		out[m] = s
	}
	return out
}
