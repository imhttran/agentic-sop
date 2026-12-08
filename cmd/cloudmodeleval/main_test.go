package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/imhttran/agentic-sop/internal/cloudeval"
)

func TestStageRefusedWithoutAuthorization(t *testing.T) {
	t.Setenv("SOP_CLOUD_EVAL_AUTHORIZED", "")
	if code := run([]string{"-stage", "smoke"}); code != 3 {
		t.Fatalf("exit = %d, want 3 (refused)", code)
	}
	if code := run([]string{"-stage", "smoke", "-allow-live"}); code != 3 {
		t.Fatalf("exit = %d, want 3 without SOP_CLOUD_EVAL_AUTHORIZED", code)
	}
}

func TestVerifyCorpus(t *testing.T) {
	if code := run([]string{"-verify", "-corpus", "../../evals/cloud-model"}); code != 0 {
		t.Fatalf("verify exit = %d, want 0", code)
	}
}

func TestNoModeIsUsageError(t *testing.T) {
	if code := run(nil); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestParseVCSRevision(t *testing.T) {
	out := "/tmp/sop: go1.24.0\n" +
		"\tpath\tgithub.com/imhttran/agentic-sop/cmd/sop\n" +
		"\tmod\tgithub.com/imhttran/agentic-sop\t(devel)\t\n" +
		"\tbuild\tvcs.revision=abc123\n" +
		"\tbuild\tvcs.time=2026-12-08T00:00:00Z\n"
	if got := parseVCSRevision(out); got != "abc123" {
		t.Fatalf("revision = %q, want abc123", got)
	}
	if got := parseVCSRevision("no revision here"); got != "" {
		t.Fatalf("revision = %q, want empty", got)
	}
}

func TestLoadHistoryRecords(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "attempts.jsonl")
	content := `{"requests_forwarded":0,"input_tokens":0,"output_tokens":0,"cost_usd":0,"wall_ms":75}` + "\n" +
		`{"requests_forwarded":3,"input_tokens":100,"output_tokens":50,"cost_usd":0.25,"wall_ms":125}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	records, err := loadHistoryRecords(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
	if records[0].Requests != 0 || records[1].Requests != 3 {
		t.Fatalf("requests = %d/%d, want 0/3", records[0].Requests, records[1].Requests)
	}
	if records[1].InputTokens != 100 || records[1].OutputTokens != 50 {
		t.Fatalf("tokens = %d/%d, want 100/50", records[1].InputTokens, records[1].OutputTokens)
	}
	if records[1].WallMS != 125 {
		t.Fatalf("wall = %d, want 125", records[1].WallMS)
	}
}

func TestParsePairs(t *testing.T) {
	pairs, err := parsePairs("beam:cloud:SMK-IMP-01,gpt-oss:120b-cloud:SMK-REV-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 2 {
		t.Fatalf("pairs = %d, want 2", len(pairs))
	}
	if pairs[0].Model != "beam:cloud" || pairs[0].Workload != "SMK-IMP-01" {
		t.Fatalf("first pair = %+v", pairs[0])
	}
	if pairs[1].Model != "gpt-oss:120b-cloud" || pairs[1].Workload != "SMK-REV-01" {
		t.Fatalf("second pair = %+v", pairs[1])
	}
	if _, err := parsePairs("bad-pair"); err == nil {
		t.Fatal("a pair without a colon must be rejected")
	}
}

func TestCheckDuplicates(t *testing.T) {
	history := []cloudeval.Record{{RunID: "r", ModelSent: "beam:cloud", WorkloadID: "SMK-IMP-01"}}
	plan := []execPair{{Model: "beam:cloud", Workload: "SMK-IMP-01"}}
	if err := checkDuplicates(history, plan, "v2", "v1"); err != nil {
		t.Fatalf("v1 history must not block a v2 execution: %v", err)
	}
	if err := checkDuplicates(history, plan, "v1", "v1"); err == nil {
		t.Fatal("same-corpus duplicate must fail")
	}
	// A record that already carries the current digest blocks that pair even when an
	// unversioned fallback is configured.
	versioned := []cloudeval.Record{{RunID: "r", ModelSent: "gpt-oss:120b-cloud", WorkloadID: "SMK-IMP-01", CorpusDigest: "v2"}}
	if err := checkDuplicates(versioned, []execPair{{Model: "gpt-oss:120b-cloud", Workload: "SMK-IMP-01"}}, "v2", "v1"); err == nil {
		t.Fatal("a pair already executed under the current corpus must be refused")
	}
	// Other pairs under the same corpus are still allowed.
	if err := checkDuplicates(versioned, []execPair{{Model: "gpt-oss:120b-cloud", Workload: "SMK-REV-01"}}, "v2", "v1"); err != nil {
		t.Fatalf("an unexecuted pair must be allowed: %v", err)
	}
	if err := checkDuplicates(nil, []execPair{plan[0], plan[0]}, "v2", "v1"); err == nil {
		t.Fatal("duplicate selection must fail")
	}
}

func TestHistorySeedCanBeDisabledForDuplicateOnlyHistory(t *testing.T) {
	ledger := cloudeval.Ledger{Attempts: 27, Requests: 171, InputTokenUpperBound: 649574, OutputTokenUpperBound: 181302, CostUpperBoundUSD: 0.4603}
	e := cloudeval.NewEnforcer(cloudeval.Budget{Executions: 100, Requests: 1000, Tokens: 20_000_000, CostUSD: 10}, nil)
	if seedHistoricalConsumption(e, ledger, false) {
		t.Fatal("seed must be skipped when disabled")
	}
	if _, committed, _ := e.Snapshot(); committed != (cloudeval.Budget{}) {
		t.Fatalf("committed = %+v, want no transferred consumption", committed)
	}
	if !seedHistoricalConsumption(e, ledger, true) {
		t.Fatal("seed must be applied when enabled")
	}
	if _, committed, _ := e.Snapshot(); committed.Executions != 27 || committed.Requests != 171 {
		t.Fatalf("committed = %+v, want the reconciled history", committed)
	}
}
