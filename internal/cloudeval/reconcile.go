package cloudeval

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Correction is an additive correction to one historical execution record. The
// original record is never rewritten. A correction may establish a known
// dispatch that a missing usage report made invisible, or mark unknown
// consumption with conservative upper bounds.
type Correction struct {
	RunID      string `json:"run_id"`
	Model      string `json:"model"`
	WorkloadID string `json:"workload_id"`
	// CorpusSHA256 attributes the corrected attempt to a corpus revision.
	CorpusSHA256 string `json:"corpus_sha256,omitempty"`
	Reason       string `json:"reason"`
	Evidence     string `json:"evidence"`
	// DispatchedRequests is the authoritative request count. A pre-dispatch
	// failure has zero; any known dispatch must be non-zero.
	DispatchedRequests int `json:"dispatched_requests"`
	// KnownDispatchedAtLeast records an observed dispatch whose exact count is
	// unavailable. It is evidence only and can never exceed DispatchedRequests.
	KnownDispatchedAtLeast int `json:"known_dispatched_at_least,omitempty"`
	// InputTokens/OutputTokens are set only when the exact values are known.
	InputTokens  *int `json:"input_tokens,omitempty"`
	OutputTokens *int `json:"output_tokens,omitempty"`
	// Upper bounds are used when exact tokens are unavailable.
	InputTokenUpperBound  int      `json:"input_token_upper_bound,omitempty"`
	OutputTokenUpperBound int      `json:"output_token_upper_bound,omitempty"`
	CostUSD               *float64 `json:"cost_usd,omitempty"`
	CostUpperBoundUSD     float64  `json:"cost_upper_bound_usd,omitempty"`
	ZeroDispatch          bool     `json:"zero_dispatch"`
	FailureClass          string   `json:"failure_class,omitempty"`
}

// Ledger is the corrected cumulative accounting across all historical attempts.
type Ledger struct {
	Attempts               int           `json:"attempts"`
	Requests               int           `json:"requests"`
	KnownInputTokens       int           `json:"known_input_tokens"`
	KnownOutputTokens      int           `json:"known_output_tokens"`
	KnownCostUSD           float64       `json:"known_cost_usd"`
	UnknownUsageAttempts   int           `json:"unknown_usage_attempts"`
	UnboundedUsageAttempts int           `json:"unbounded_usage_attempts"`
	InputTokenUpperBound   int           `json:"input_token_upper_bound"`
	OutputTokenUpperBound  int           `json:"output_token_upper_bound"`
	CostUpperBoundUSD      float64       `json:"cost_upper_bound_usd"`
	WallClock              time.Duration `json:"wall_clock"`
	CorrectionsApplied     int           `json:"corrections_applied"`
	UnmatchedCorrections   []string      `json:"unmatched_corrections,omitempty"`
	Problems               []string      `json:"problems,omitempty"`
}

// LoadCorrections reads a JSONL correction file.
func LoadCorrections(path string) ([]Correction, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Correction
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		var c Correction
		if err := json.Unmarshal([]byte(text), &c); err != nil {
			return nil, fmt.Errorf("corrections line %d: %w", line, err)
		}
		out = append(out, c)
	}
	return out, scanner.Err()
}

// Reconcile applies additive corrections to the historical records and returns
// the corrected cumulative ledger. It fails when a correction is ambiguous,
// contradictory, or unmatched.
func Reconcile(records []Record, corrections []Correction) (Ledger, error) {
	var ledger Ledger
	byKey := map[string]Correction{}
	for _, c := range corrections {
		key := correctionKey(c.RunID, c.Model, c.WorkloadID)
		if _, exists := byKey[key]; exists {
			return Ledger{}, fmt.Errorf("reconcile: duplicate correction for %s/%s/%s", c.RunID, c.Model, c.WorkloadID)
		}
		if c.DispatchedRequests < 0 {
			return Ledger{}, fmt.Errorf("reconcile: negative dispatched requests for %s/%s", c.Model, c.WorkloadID)
		}
		if c.KnownDispatchedAtLeast < 0 || c.KnownDispatchedAtLeast > c.DispatchedRequests {
			return Ledger{}, fmt.Errorf("reconcile: %s/%s known dispatch %d exceeds the accounting bound %d", c.Model, c.WorkloadID, c.KnownDispatchedAtLeast, c.DispatchedRequests)
		}
		if c.ZeroDispatch && c.DispatchedRequests != 0 {
			return Ledger{}, fmt.Errorf("reconcile: %s/%s is zero-dispatch with %d dispatched requests", c.Model, c.WorkloadID, c.DispatchedRequests)
		}
		if !c.ZeroDispatch && c.DispatchedRequests == 0 && (c.InputTokens == nil || *c.InputTokens > 0) {
			// A missing report with no established dispatch is only valid when the
			// correction explicitly establishes zero dispatch.
			if c.InputTokenUpperBound <= 0 && c.OutputTokenUpperBound <= 0 {
				return Ledger{}, fmt.Errorf("reconcile: %s/%s has no dispatch and no usage bound", c.Model, c.WorkloadID)
			}
		}
		byKey[key] = c
	}
	used := map[string]bool{}
	for _, rec := range records {
		ledger.Attempts++
		ledger.WallClock += time.Duration(rec.WallMS) * time.Millisecond
		key := correctionKey(rec.RunID, rec.ModelSent, rec.WorkloadID)
		if c, ok := byKey[key]; ok {
			used[key] = true
			ledger.CorrectionsApplied++
			applyCorrection(&ledger, c)
			continue
		}
		applyRecord(&ledger, rec)
	}
	for key := range byKey {
		if !used[key] {
			ledger.UnmatchedCorrections = append(ledger.UnmatchedCorrections, key)
		}
	}
	sort.Strings(ledger.UnmatchedCorrections)
	if len(ledger.UnmatchedCorrections) > 0 {
		ledger.Problems = append(ledger.Problems, "unmatched corrections: "+strings.Join(ledger.UnmatchedCorrections, ", "))
	}
	if ledger.UnboundedUsageAttempts > 0 {
		ledger.Problems = append(ledger.Problems, fmt.Sprintf("%d attempt(s) have unbounded unknown usage", ledger.UnboundedUsageAttempts))
	}
	if len(ledger.Problems) > 0 {
		return ledger, fmt.Errorf("reconcile: %s", strings.Join(ledger.Problems, "; "))
	}
	return ledger, nil
}

func applyCorrection(l *Ledger, c Correction) {
	l.Requests += c.DispatchedRequests
	if c.ZeroDispatch {
		return
	}
	if c.InputTokens != nil && c.OutputTokens != nil {
		l.KnownInputTokens += *c.InputTokens
		l.KnownOutputTokens += *c.OutputTokens
		l.InputTokenUpperBound += *c.InputTokens
		l.OutputTokenUpperBound += *c.OutputTokens
		if c.CostUSD != nil {
			l.KnownCostUSD += *c.CostUSD
			l.CostUpperBoundUSD += *c.CostUSD
		} else {
			l.CostUpperBoundUSD += c.CostUpperBoundUSD
		}
		return
	}
	l.UnknownUsageAttempts++
	if c.InputTokenUpperBound > 0 && c.OutputTokenUpperBound > 0 {
		l.InputTokenUpperBound += c.InputTokenUpperBound
		l.OutputTokenUpperBound += c.OutputTokenUpperBound
	} else {
		l.UnboundedUsageAttempts++
	}
	l.CostUpperBoundUSD += c.CostUpperBoundUSD
}

func applyRecord(l *Ledger, rec Record) {
	requests := rec.Requests
	if !rec.UsageReported && rec.RequestUpperBound > requests {
		// Unknown usage is charged at its conservative request bound, not at the
		// dispatch that happened to be visible. A known dispatch is never lowered.
		requests = rec.RequestUpperBound
	}
	l.Requests += requests
	if rec.UsageReported {
		l.KnownInputTokens += rec.InputTokens
		l.KnownOutputTokens += rec.OutputTokens
		l.InputTokenUpperBound += rec.InputTokens
		l.OutputTokenUpperBound += rec.OutputTokens
		if rec.CostUSD != nil {
			l.KnownCostUSD += *rec.CostUSD
			l.CostUpperBoundUSD += *rec.CostUSD
		} else {
			l.CostUpperBoundUSD += rec.CostUpperBoundUSD
		}
		return
	}
	l.UnknownUsageAttempts++
	if rec.InputTokenUpperBound > 0 && rec.OutputTokenUpperBound > 0 {
		l.InputTokenUpperBound += rec.InputTokenUpperBound
		l.OutputTokenUpperBound += rec.OutputTokenUpperBound
	} else {
		l.UnboundedUsageAttempts++
	}
	l.CostUpperBoundUSD += rec.CostUpperBoundUSD
}

// Budget returns the conservative cumulative consumption for seeding a stage
// enforcer. It uses the upper bounds, never unknown-as-zero.
func (l Ledger) Budget() Budget {
	return Budget{
		Executions:   l.Attempts,
		Requests:     l.Requests,
		Tokens:       l.InputTokenUpperBound + l.OutputTokenUpperBound,
		InputTokens:  l.InputTokenUpperBound,
		OutputTokens: l.OutputTokenUpperBound,
		CostUSD:      l.CostUpperBoundUSD,
		WallClock:    l.WallClock,
	}
}

func correctionKey(runID, model, workload string) string {
	return runID + "\x00" + model + "\x00" + workload
}
