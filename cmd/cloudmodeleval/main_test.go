package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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

func TestLoadHistory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "attempts.jsonl")
	content := `{"requests_forwarded":0,"input_tokens":0,"output_tokens":0,"cost_usd":0,"wall_ms":75}` + "\n" +
		`{"requests_forwarded":3,"input_tokens":100,"output_tokens":50,"cost_usd":0.25,"wall_ms":125}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	budget, attempts, err := loadHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 2 || budget.Executions != 2 {
		t.Fatalf("attempts = %d executions = %d, want 2/2", attempts, budget.Executions)
	}
	if budget.Requests != 3 || budget.Tokens != 150 {
		t.Fatalf("requests = %d tokens = %d, want 3/150", budget.Requests, budget.Tokens)
	}
	if budget.CostUSD != 0.25 {
		t.Fatalf("cost = %.4f, want 0.25", budget.CostUSD)
	}
	if budget.WallClock != 200*time.Millisecond {
		t.Fatalf("wall = %s, want 200ms", budget.WallClock)
	}
}
