package cloudeval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReconcileAppliesAdditiveCorrection(t *testing.T) {
	rec := Record{
		RunID: "r1", ModelSent: "nemotron-3-super:cloud", WorkloadID: "SMK-IMP-01",
		WallMS: 22955, UsageReported: false, Requests: 0,
	}
	corr := Correction{
		RunID: "r1", Model: "nemotron-3-super:cloud", WorkloadID: "SMK-IMP-01",
		DispatchedRequests: 8, InputTokenUpperBound: 100000, OutputTokenUpperBound: 50000,
		CostUpperBoundUSD: 0.09, ZeroDispatch: false, FailureClass: "model",
	}
	ledger, err := Reconcile([]Record{rec}, []Correction{corr})
	if err != nil {
		t.Fatal(err)
	}
	if ledger.Attempts != 1 || ledger.CorrectionsApplied != 1 {
		t.Fatalf("attempts=%d corrections=%d, want 1/1", ledger.Attempts, ledger.CorrectionsApplied)
	}
	if ledger.Requests != 8 {
		t.Fatalf("requests=%d, want the known dispatch 8", ledger.Requests)
	}
	if ledger.UnknownUsageAttempts != 1 {
		t.Fatalf("unknown usage attempts=%d, want 1", ledger.UnknownUsageAttempts)
	}
	if ledger.InputTokenUpperBound != 100000 || ledger.OutputTokenUpperBound != 50000 {
		t.Fatalf("upper bounds=%d/%d, want 100000/50000", ledger.InputTokenUpperBound, ledger.OutputTokenUpperBound)
	}
	if ledger.CostUpperBoundUSD != 0.09 {
		t.Fatalf("cost upper=%f, want 0.09", ledger.CostUpperBoundUSD)
	}
	if ledger.WallClock != 22955*time.Millisecond {
		t.Fatalf("wall=%s, want 22955ms", ledger.WallClock)
	}
	if ledger.KnownInputTokens != 0 || ledger.KnownOutputTokens != 0 {
		t.Fatal("unknown usage must not be counted as known tokens")
	}
}

func TestReconcileZeroDispatchCorrection(t *testing.T) {
	rec := Record{
		RunID: "r0", ModelSent: "beam:cloud", WorkloadID: "SMK-IMP-01",
		WallMS: 75, UsageReported: false,
	}
	corr := Correction{
		RunID: "r0", Model: "beam:cloud", WorkloadID: "SMK-IMP-01",
		DispatchedRequests: 0, ZeroDispatch: true, FailureClass: "config",
	}
	ledger, err := Reconcile([]Record{rec}, []Correction{corr})
	if err != nil {
		t.Fatal(err)
	}
	if ledger.Requests != 0 || ledger.UnknownUsageAttempts != 0 || ledger.InputTokenUpperBound != 0 {
		t.Fatalf("zero-dispatch ledger = %+v", ledger)
	}
}

func TestReconcileRejectsKnownDispatchAsZero(t *testing.T) {
	corr := Correction{
		RunID: "r", Model: "m", WorkloadID: "w",
		DispatchedRequests: 8, ZeroDispatch: true,
	}
	if _, err := Reconcile(nil, []Correction{corr}); err == nil {
		t.Fatal("a known dispatch must never be classified as zero")
	}
}

func TestReconcileUnmatchedCorrectionFails(t *testing.T) {
	corr := Correction{RunID: "missing", Model: "m", WorkloadID: "w", DispatchedRequests: 1, InputTokens: intp(1), OutputTokens: intp(1)}
	ledger, err := Reconcile(nil, []Correction{corr})
	if err == nil {
		t.Fatal("an unmatched correction must fail closed")
	}
	if len(ledger.UnmatchedCorrections) != 1 {
		t.Fatalf("unmatched = %v, want one", ledger.UnmatchedCorrections)
	}
}

func TestReconcileUnboundedUnknownFails(t *testing.T) {
	rec := Record{RunID: "r", ModelSent: "m", WorkloadID: "w", UsageReported: false}
	ledger, err := Reconcile([]Record{rec}, nil)
	if err == nil {
		t.Fatal("an unbounded unknown-usage record must fail closed")
	}
	if ledger.UnboundedUsageAttempts != 1 {
		t.Fatalf("unbounded = %d, want 1", ledger.UnboundedUsageAttempts)
	}
	if !strings.Contains(err.Error(), "unbounded") {
		t.Fatalf("error = %v, want an unbounded-usage reason", err)
	}
}

func TestReconcileKnownUsageIsExact(t *testing.T) {
	cost := 0.25
	rec := Record{
		RunID: "r", ModelSent: "m", WorkloadID: "w",
		Requests: 3, InputTokens: 100, OutputTokens: 50, UsageReported: true,
		CostUSD: &cost, WallMS: 125,
	}
	ledger, err := Reconcile([]Record{rec}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ledger.KnownInputTokens != 100 || ledger.KnownOutputTokens != 50 {
		t.Fatalf("known tokens = %d/%d", ledger.KnownInputTokens, ledger.KnownOutputTokens)
	}
	if ledger.KnownCostUSD != 0.25 || ledger.CostUpperBoundUSD != 0.25 {
		t.Fatalf("cost = %f/%f, want 0.25/0.25", ledger.KnownCostUSD, ledger.CostUpperBoundUSD)
	}
	if ledger.UnknownUsageAttempts != 0 {
		t.Fatalf("unknown = %d, want 0", ledger.UnknownUsageAttempts)
	}
}

func TestReconcileBudgetUsesUpperBounds(t *testing.T) {
	l := Ledger{
		Attempts: 2, Requests: 10,
		InputTokenUpperBound: 100, OutputTokenUpperBound: 50,
		CostUpperBoundUSD: 0.5, WallClock: time.Second,
	}
	b := l.Budget()
	if b.Executions != 2 || b.Requests != 10 || b.Tokens != 150 || b.CostUSD != 0.5 || b.WallClock != time.Second {
		t.Fatalf("budget = %+v", b)
	}
}

func TestReconcileCorrectionDoesNotAddAttempt(t *testing.T) {
	rec := Record{RunID: "r", ModelSent: "m", WorkloadID: "w", UsageReported: false}
	corr := Correction{RunID: "r", Model: "m", WorkloadID: "w", DispatchedRequests: 8, InputTokenUpperBound: 1, OutputTokenUpperBound: 1, CostUpperBoundUSD: 0.01}
	ledger, err := Reconcile([]Record{rec}, []Correction{corr})
	if err != nil {
		t.Fatal(err)
	}
	if ledger.Attempts != 1 {
		t.Fatalf("attempts = %d, want 1 (a correction must not add an attempt)", ledger.Attempts)
	}
}

func intp(v int) *int { return &v }

func TestReconcileHistoricalEvidence(t *testing.T) {
	base := filepath.Join("..", "..", "docs", "reports", "evidence", "cloud-model-stage1")
	records := append(loadRecordsFile(t, filepath.Join(base, "historical-attempts-smoke.jsonl")),
		loadRecordsFile(t, filepath.Join(base, "attempts-smoke.jsonl"))...)
	records = append(records, loadRecordsFile(t, filepath.Join("..", "..", "docs", "reports", "evidence", "cloud-model-stage1-v2", "attempts-smoke.jsonl"))...)
	corrections, err := LoadCorrections(filepath.Join(base, "corrections.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	ledger, err := Reconcile(records, corrections)
	if err != nil {
		t.Fatal(err)
	}
	if ledger.Attempts != 21 || ledger.Requests != 154 {
		t.Fatalf("attempts=%d requests=%d, want 21/154", ledger.Attempts, ledger.Requests)
	}
	if ledger.KnownInputTokens != 366087 || ledger.KnownOutputTokens != 80424 {
		t.Fatalf("known tokens = %d/%d, want 366087/80424", ledger.KnownInputTokens, ledger.KnownOutputTokens)
	}
	if ledger.UnknownUsageAttempts != 2 || ledger.UnboundedUsageAttempts != 0 {
		t.Fatalf("unknown=%d unbounded=%d, want 2/0", ledger.UnknownUsageAttempts, ledger.UnboundedUsageAttempts)
	}
	if ledger.InputTokenUpperBound != 616087 || ledger.OutputTokenUpperBound != 170424 {
		t.Fatalf("upper tokens = %d/%d, want 616087/170424", ledger.InputTokenUpperBound, ledger.OutputTokenUpperBound)
	}
	if diff := ledger.CostUpperBoundUSD - 0.44380602; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("upper cost = %.9f, want 0.44380602", ledger.CostUpperBoundUSD)
	}
	if ledger.CorrectionsApplied != 3 {
		t.Fatalf("corrections applied = %d, want 3", ledger.CorrectionsApplied)
	}
	if b := ledger.Budget(); b.Tokens != 786511 {
		t.Fatalf("budget tokens = %d, want 786511", b.Tokens)
	}
}

func loadRecordsFile(t *testing.T, path string) []Record {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []Record
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		out = append(out, rec)
	}
	return out
}
