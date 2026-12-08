package cloudeval

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/validate"
)

// materializedFixture materializes a frozen fixture into a temp dir, which is what
// the Runner does before it hands the workdir to the Lane A adapter.
func materializedFixture(t *testing.T, c *Corpus, id string) string {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()
	if _, err := Materialize(c.Root, id, dir); err != nil {
		t.Fatalf("materialize %s: %v", id, err)
	}
	return dir
}

// TestEnsureValidationConfigUsesGoTestCommand proves the Go smoke fixture's
// required validation command is exactly the project convention's `go test ./...`,
// supplied from the frozen fixture so the model cannot decide it.
func TestEnsureValidationConfigUsesGoTestCommand(t *testing.T) {
	c := laneAValidationCorpus(t)
	dir := materializedFixture(t, c, "fx-go-httpclient")
	source, err := ensureValidationConfig(dir, c.Fixtures["fx-go-httpclient"])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(source, "go") {
		t.Fatalf("validation source = %q, want it to name the detected Go test command", source)
	}
	cfg, err := config.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !validate.Enabled(cfg.Validation) {
		t.Fatal("validation is not enabled after configuration")
	}
	if len(cfg.Validation.Test) != 1 || cfg.Validation.Test[0] != "go test ./..." {
		t.Fatalf("test = %v, want exactly [go test ./...]", cfg.Validation.Test)
	}
	if len(cfg.Validation.Build) != 1 || cfg.Validation.Build[0] != "true" {
		t.Fatalf("build = %v, want the no-op build step", cfg.Validation.Build)
	}
	if len(cfg.Validation.Lint) != 0 {
		t.Fatalf("lint = %v, want none: the corpus acceptance does not define a style gate", cfg.Validation.Lint)
	}
}

// TestEnsureValidationConfigFallsBackToFrozenCheck proves a fixture whose project
// type SOP does not detect still gets its frozen visible check as required
// validation. The command comes from corpus data only.
func TestEnsureValidationConfigFallsBackToFrozenCheck(t *testing.T) {
	c := laneAValidationCorpus(t)
	dir := materializedFixture(t, c, "fx-py-async")
	source, err := ensureValidationConfig(dir, c.Fixtures["fx-py-async"])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(source, "visible check") {
		t.Fatalf("validation source = %q, want the frozen visible check", source)
	}
	cfg, err := config.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join(c.Fixtures["fx-py-async"].Visible.Argv, " ")
	if !containsString(cfg.Validation.Test, want) {
		t.Fatalf("test = %v, want %q", cfg.Validation.Test, want)
	}
	if !containsString(cfg.Validation.Build, "true") {
		t.Fatalf("build = %v, want the no-op build step", cfg.Validation.Build)
	}
}

// TestEnsureValidationConfigNeverOverwritesAnOperatorPolicy proves an existing
// configuration is authoritative, and an existing configuration without validation
// fails closed rather than being silently replaced.
func TestEnsureValidationConfigNeverOverwritesAnOperatorPolicy(t *testing.T) {
	c := laneAValidationCorpus(t)
	dir := materializedFixture(t, c, "fx-go-httpclient")
	if err := os.MkdirAll(filepath.Join(dir, ".agent-sdlc"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := config.Path(dir)
	original := "version: 1\nproject:\n  name: operator\nvalidation:\n  test:\n    - \"true\"\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	source, err := ensureValidationConfig(dir, c.Fixtures["fx-go-httpclient"])
	if err != nil {
		t.Fatal(err)
	}
	if source != "existing configuration" {
		t.Fatalf("source = %q, want the existing configuration", source)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != original {
		t.Fatal("an existing configuration was overwritten")
	}

	empty := "version: 1\nproject:\n  name: operator\n"
	if err := os.WriteFile(path, []byte(empty), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureValidationConfig(dir, c.Fixtures["fx-go-httpclient"]); err == nil {
		t.Fatal("a configuration without validation must fail closed")
	}
}

// TestExecLifecycleConfiguresValidationBeforeChild proves the harness establishes
// the validation policy before it starts the child, so the child can never run an
// unverifiable governed implementation.
func TestExecLifecycleConfiguresValidationBeforeChild(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	c := laneAValidationCorpus(t)
	work := materializedFixture(t, c, "fx-go-httpclient")
	bin := filepath.Join(t.TempDir(), "fake-sop")
	script := "#!/bin/sh\n" +
		"ok=no\n" +
		"if [ -f .agent-sdlc/config.yaml ] && grep -q 'go test ./...' .agent-sdlc/config.yaml; then ok=yes; fi\n" +
		"printf '{\"tokens\":{\"m\":{\"calls\":1,\"input\":10,\"output\":5}},\"output\":\"CONFIG=%s\"}' \"$ok\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	w := c.Workloads["SMK-IMP-01"]
	res, err := ExecLifecycle{SOPBinary: bin, Model: "gpt-oss:120b-cloud", Corpus: c}.
		Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Output, "CONFIG=yes") {
		t.Fatalf("child did not see the validation policy: %q", res.Output)
	}
	if res.ValidationSource == "" {
		t.Fatal("validation source not recorded")
	}
	if res.UsageSource != UsageSourceChildStdout {
		t.Fatalf("usage source = %q, want stdout", res.UsageSource)
	}
}

// TestExecLifecycleRecoversUsageFromMetrics proves that a child which terminates
// before printing its document still has its dispatch and usage attributed from
// the run metrics it persisted.
func TestExecLifecycleRecoversUsageFromMetrics(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	c := laneAValidationCorpus(t)
	work := materializedFixture(t, c, "fx-go-httpclient")
	bin := filepath.Join(t.TempDir(), "fake-sop")
	script := "#!/bin/sh\n" +
		"mkdir -p .agent-sdlc/runs/prompts/prompt-20260101T000000Z\n" +
		"printf '{\"id\":\"prompt-20260101T000000Z\",\"tokens\":{\"m\":{\"calls\":3,\"input\":300,\"output\":120}}}' " +
		"> .agent-sdlc/runs/prompts/prompt-20260101T000000Z/metrics.json\n" +
		"printf 'run: plan: agent: provider returned an empty response\\n' 1>&2\n" +
		"exit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	w := c.Workloads["SMK-IMP-01"]
	res, err := ExecLifecycle{SOPBinary: bin, Model: "gpt-oss:120b-cloud", Corpus: c}.
		Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err == nil {
		t.Fatal("want an error for a non-zero child exit")
	}
	if res.UsageSource != UsageSourceChildMetrics {
		t.Fatalf("usage source = %q, want metrics.json", res.UsageSource)
	}
	if res.Requests != 3 || res.InputTokens != 300 || res.OutputTokens != 120 {
		t.Fatalf("recovered usage = %+v, want the persisted metrics", res)
	}
	if !res.UsageReported {
		t.Fatal("recovered metrics reported every call, want usage reported")
	}
}

// TestExecLifecyclePrefersStdoutUsage proves the child's structured document wins
// over persisted metrics when both are present.
func TestExecLifecyclePrefersStdoutUsage(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	c := laneAValidationCorpus(t)
	work := materializedFixture(t, c, "fx-go-httpclient")
	bin := filepath.Join(t.TempDir(), "fake-sop")
	script := "#!/bin/sh\n" +
		"mkdir -p .agent-sdlc/runs/prompts/prompt-20260101T000000Z\n" +
		"printf '{\"tokens\":{\"m\":{\"calls\":9,\"input\":999,\"output\":999}}}' " +
		"> .agent-sdlc/runs/prompts/prompt-20260101T000000Z/metrics.json\n" +
		"printf '{\"tokens\":{\"m\":{\"calls\":1,\"input\":10,\"output\":5}},\"output\":\"x\"}'\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	w := c.Workloads["SMK-IMP-01"]
	res, err := ExecLifecycle{SOPBinary: bin, Model: "gpt-oss:120b-cloud", Corpus: c}.
		Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err != nil {
		t.Fatal(err)
	}
	if res.UsageSource != UsageSourceChildStdout || res.Requests != 1 || res.InputTokens != 10 {
		t.Fatalf("usage = %+v source=%q, want the stdout document", res, res.UsageSource)
	}
}

// TestKnownDispatchIsNeverZeroDispatch proves a failure that dispatched requests is
// never recorded as a pre-dispatch configuration failure, even when the child's
// diagnostic text looks like a configuration error.
func TestKnownDispatchIsNeverZeroDispatch(t *testing.T) {
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = mockLifecycle{result: LifecycleResult{
		UsageReported: false,
		Requests:      4,
		ChildExit:     1,
		ChildOutput:   "prompt: config invalid",
	}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	rec, err := r.RunWorkload(context.Background(), c.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatalf("bounded unknown dispatch must not stop the stage: %v", err)
	}
	if rec.ZeroDispatch {
		t.Fatal("a known dispatch was classified as zero dispatch")
	}
	if rec.FailureClass != string(FailureModel) {
		t.Fatalf("failure class = %q, want model", rec.FailureClass)
	}
	if rec.Requests != 4 {
		t.Fatalf("known dispatch = %d, want 4 preserved", rec.Requests)
	}
}

// TestZeroDispatchRequiresNoDispatchEvidence proves zero dispatch is recorded only
// when the child left no dispatch evidence, and that it consumes an attempt without
// charging any resource.
func TestZeroDispatchRequiresNoDispatchEvidence(t *testing.T) {
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	r := newTestRunner(t, c, scriptedGen{model: "beam:cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = mockLifecycle{result: LifecycleResult{
		ChildExit:   1,
		ChildOutput: `prompt: model locality: cannot resolve locality for class "medium"`,
	}}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	_, records, err := r.RunStage(context.Background(), StageSmoke)
	if !errors.Is(err, ErrHarnessConfig) {
		t.Fatalf("error = %v, want ErrHarnessConfig", err)
	}
	if len(records) != 1 || !records[0].ZeroDispatch {
		t.Fatalf("records = %+v, want one zero-dispatch attempt preserved", records)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Executions != 1 || committed.Requests != 0 || committed.Tokens != 0 || committed.CostUSD != 0 {
		t.Fatalf("committed = %+v, want an attempt with no charged resources", committed)
	}
}

// TestHarnessRevisionIsRecorded proves every record names the harness
// configuration it ran under, so a pre-remediation result cannot be silently
// ranked against a post-remediation one.
func TestHarnessRevisionIsRecorded(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["SMK-REV-01"]
	ref := c.References[w.ID]
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned(correctJSON(t, w, ref))}, stageBudget(t, StageSmoke))
	r.HarnessConfigRevision = "lanea-test-revision"
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.HarnessConfigRevision != "lanea-test-revision" {
		t.Fatalf("harness revision = %q, want the configured value", rec.HarnessConfigRevision)
	}
	def := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned(correctJSON(t, w, ref))}, stageBudget(t, StageSmoke))
	rec, err = def.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.HarnessConfigRevision != LaneAConfigRevision {
		t.Fatalf("default harness revision = %q, want %q", rec.HarnessConfigRevision, LaneAConfigRevision)
	}
}

// TestUnstartableChildIsHarnessConfigFailure proves a child that cannot start is
// recorded as a harness fault that stops the stage, not as a model failure that
// would silently charge every remaining workload.
func TestUnstartableChildIsHarnessConfigFailure(t *testing.T) {
	c := oneWorkloadCorpus(t, "SMK-IMP-01")
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	startErr := errors.New("fork/exec /tmp/sop: no such file or directory")
	r.Life = mockLifecycle{
		result: LifecycleResult{ChildExit: -1},
		err:    startErr,
	}
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	rec, err := r.RunWorkload(context.Background(), c.Workloads["SMK-IMP-01"])
	if !errors.Is(err, ErrHarnessConfig) {
		t.Fatalf("error = %v, want ErrHarnessConfig", err)
	}
	if rec.FailureClass != string(FailureConfig) {
		t.Fatalf("failure class = %q, want config", rec.FailureClass)
	}
	if !rec.ZeroDispatch {
		t.Fatal("a child that never started dispatched no request; zero dispatch is expected")
	}
}

// TestReconcileChargesUnknownUsageRequestBound proves the ledger charges an
// unknown-usage record at its conservative request bound while keeping the known
// dispatch as evidence.
func TestReconcileChargesUnknownUsageRequestBound(t *testing.T) {
	rec := Record{
		RunID: "r", ModelSent: "gpt-oss:120b-cloud", WorkloadID: "SMK-IMP-01",
		UsageReported: false, Requests: 2, RequestUpperBound: 24,
		InputTokenUpperBound: 150000, OutputTokenUpperBound: 40000, CostUpperBoundUSD: 0.114,
	}
	ledger, err := Reconcile([]Record{rec}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ledger.Requests != 24 {
		t.Fatalf("requests = %d, want the conservative bound 24", ledger.Requests)
	}
	if ledger.InputTokenUpperBound != 150000 || ledger.OutputTokenUpperBound != 40000 {
		t.Fatalf("upper tokens = %d/%d", ledger.InputTokenUpperBound, ledger.OutputTokenUpperBound)
	}
	if ledger.CostUpperBoundUSD != 0.114 {
		t.Fatalf("cost upper = %f, want 0.114", ledger.CostUpperBoundUSD)
	}
	if b := ledger.Budget(); b.Tokens != 190000 {
		t.Fatalf("budget tokens = %d, want 190000", b.Tokens)
	}
}

// TestLaneATypedClassificationDrivesFailureClass proves the evaluation reads the
// child's persisted typed classification and that a provider-looking run id in the
// child's output cannot change the resulting failure class.
func TestLaneATypedClassificationDrivesFailureClass(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh script")
	}
	c := laneAValidationCorpus(t)
	bin := filepath.Join(t.TempDir(), "fake-sop")
	script := "#!/bin/sh\n" +
		"mkdir -p .agent-sdlc/runs/prompts/prompt-20261208-063401\n" +
		"printf '{\"kind\":\"VALIDATION_NOT_CONFIGURED\",\"disposition\":\"BLOCK\",\"confidence\":\"HIGH\",\"reason\":\"no validation configured\"}' " +
		"> .agent-sdlc/runs/prompts/prompt-20261208-063401/classification.json\n" +
		"printf '{\"work_item_id\":\"prompt-20261208-063401\",\"tokens\":{\"m\":{\"calls\":3,\"input\":300,\"output\":120}}}'\n" +
		"exit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	life := ExecLifecycle{SOPBinary: bin, Model: "gpt-oss:120b-cloud", Corpus: c}
	work := materializedFixture(t, c, "fx-go-httpclient")
	res, err := life.Run(context.Background(), c.Workloads["SMK-IMP-01"], work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err == nil {
		t.Fatal("want an error for a non-zero child exit")
	}
	if res.ClassificationKind != "VALIDATION_NOT_CONFIGURED" {
		t.Fatalf("classification kind = %q, want the child's typed kind", res.ClassificationKind)
	}
	if res.UsageSource != UsageSourceChildStdout {
		t.Fatalf("usage source = %q, want %q", res.UsageSource, UsageSourceChildStdout)
	}

	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = life
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	rec, err := r.RunWorkload(context.Background(), c.Workloads["SMK-IMP-01"])
	if err != nil {
		t.Fatalf("dispatched failure must not stop the stage: %v", err)
	}
	if rec.FailureClass != string(FailureConfig) {
		t.Fatalf("failure class = %q, want config (not availability from the run id)", rec.FailureClass)
	}
	if rec.ZeroDispatch {
		t.Fatal("a dispatched execution must not be zero dispatch")
	}
	if rec.ClassificationKind != "VALIDATION_NOT_CONFIGURED" {
		t.Fatalf("record classification kind = %q", rec.ClassificationKind)
	}
}
