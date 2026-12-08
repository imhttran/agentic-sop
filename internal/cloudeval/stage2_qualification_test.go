package cloudeval

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/perf"
)

// Stage 2 qualification. Every screening workload and every evaluation lane is
// exercised deterministically before live dispatch. The implementation lane uses
// the real child binary and a mock provider; the read-only and tool lanes use the
// same scorers the campaign uses. No cloud provider is contacted.

// ratelimitFix is a correct, visible-only fix for S2-IMP-01: the limiter must
// admit at most `limit` requests, so the append condition is strict.
const ratelimitFix = `package ratelimit

import "time"

// Limiter is a sliding-window limiter.
type Limiter struct {
	limit  int
	window time.Duration
	hits   []time.Time
}

// New returns a limiter that allows at most limit requests per window.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window}
}

// Allow records a request at now and reports whether it is within the limit.
func (l *Limiter) Allow(now time.Time) bool {
	cutoff := now.Add(-l.window)
	kept := l.hits[:0]
	for _, h := range l.hits {
		if h.After(cutoff) {
			kept = append(kept, h)
		}
	}
	l.hits = kept
	if len(l.hits) < l.limit {
		l.hits = append(l.hits, now)
		return true
	}
	return false
}
`

// pyLimiterFix is a correct fix for S2-IMP-02: the strict limit and a close that
// cancels every pending task and awaits completion.
const pyLimiterFix = `import asyncio
import time


class SlidingWindow:
    def __init__(self, limit, window):
        self.limit = limit
        self.window = window
        self.hits = []

    def allow(self, now=None):
        now = time.time() if now is None else now
        self.hits = [h for h in self.hits if h > now - self.window]
        if len(self.hits) < self.limit:
            self.hits.append(now)
            return True
        return False


class AsyncRunner:
    def __init__(self):
        self.tasks = []

    def submit(self, coro):
        task = asyncio.ensure_future(coro)
        self.tasks.append(task)
        return task

    async def close(self):
        tasks, self.tasks = self.tasks, []
        for task in tasks:
            task.cancel()
        if tasks:
            await asyncio.gather(*tasks, return_exceptions=True)
`

func planFor(path string) string {
	return fmt.Sprintf(`{"project":"fixture","summary":"Apply the requested fix.","stages":[{"id":"S001","title":"Apply the requested fix","objective":"Make the requested change in %s.","dependencies":[],"deliverables":["%s"],"acceptance_criteria":["the project tests pass"]}]}`, path, path)
}

// stepsGen is a deterministic tool-loop generator that replays fixed turns and
// records provider usage.
type stepsGen struct {
	model string
	steps []string
	i     int
}

func (g *stepsGen) Generate(ctx context.Context, _ agent.Request) (agent.Response, error) {
	perf.AddUsage(ctx, g.model, 200, 40)
	if g.i >= len(g.steps) {
		return agent.Response{Content: `{"tool":"final","answer":"done"}`}, nil
	}
	step := g.steps[g.i]
	g.i++
	return agent.Response{Content: step}, nil
}

func (g *stepsGen) Model() string { return g.model }

// testCorpusV2 loads the frozen revision-2 corpus, which is what Stage 2 runs.
func testCorpusV2(t *testing.T) *Corpus {
	t.Helper()
	c, err := LoadCorpus(filepath.Join("..", "..", "evals", "cloud-model-v2"))
	if err != nil {
		t.Fatalf("load corpus v2: %v", err)
	}
	return c
}

// screeningRunner runs one screening workload with a deterministic lane.
func screeningRunner(t *testing.T, w Workload, gen Generator, life Lifecycle) *Runner {
	t.Helper()
	c := testCorpusV2(t)
	r := newTestRunner(t, c, gen, Budget{
		Executions: 20, Requests: 500, Tokens: 5_000_000,
		InputTokens: 4_000_000, OutputTokens: 1_000_000,
		CostUSD: 20, WallClock: 2 * time.Hour,
	})
	if life != nil {
		r.Life = life
	}
	return r
}

// assessmentCitations are the fixture citations a competent assessment uses. The
// frozen reference for S2-ASM-02 lists only one citation while the scorer requires
// at least two, so the qualification supplies a second real fixture citation; the
// live scorer is unaffected by the reference (it checks the model's own citations).
var assessmentCitations = map[string][]string{
	"S2-ASM-01": {"take(xs.len() - 1)", "FAILED"},
	"S2-ASM-02": {"customer is required", "IllegalArgumentException"},
}

// TestScreeningImplementationWorkloadsAcceptCorrectPatches is the Lane A
// qualification for both screening D1 workloads: the real child binary runs the
// governed lifecycle on the real fixture with a deterministic validation policy,
// and the hidden suite accepts the correct patch.
func TestScreeningImplementationWorkloadsAcceptCorrectPatches(t *testing.T) {
	cases := []struct {
		id, path, patch string
		wantSource      string
	}{
		{"S2-IMP-01", "limiter.go", ratelimitFix, "go"},
		{"S2-IMP-02", "limiter.py", pyLimiterFix, "visible check"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			c := testCorpus(t)
			w := c.Workloads[tc.id]
			fake := &mockOllama{patchPath: tc.path, patchContent: tc.patch, plan: planFor(tc.path)}
			srv := httptest.NewServer(fake)
			defer srv.Close()

			r := screeningRunner(t, w, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")},
				ExecLifecycle{SOPBinary: builtSOP(t), Endpoint: srv.URL, Model: "gpt-oss:120b-cloud", Corpus: c})
			rec, err := r.RunWorkload(context.Background(), w)
			if err != nil {
				t.Fatalf("workload: %v\n%s", err, rec.ChildOutput)
			}
			if rec.Acceptance != StatusAccept {
				t.Fatalf("acceptance = %s (%s)\n%s", rec.Acceptance, rec.AcceptanceReason, rec.ChildOutput)
			}
			if ok, _ := rec.Criteria["hidden_ok"].(bool); !ok {
				t.Fatalf("hidden evidence missing: %+v", rec.Criteria)
			}
			if ok, _ := rec.Criteria["scope_ok"].(bool); !ok {
				t.Fatalf("scope check failed: %+v", rec.Criteria["changed_paths"])
			}
			if !strings.Contains(rec.ValidationSource, tc.wantSource) {
				t.Fatalf("validation source = %q, want it to name %q", rec.ValidationSource, tc.wantSource)
			}
			if !rec.UsageReported || rec.UsageSource != UsageSourceChildStdout {
				t.Fatalf("usage = %+v, want the child's stdout report", rec)
			}
			if rec.HarnessConfigRevision != LaneAConfigRevision {
				t.Fatalf("harness revision = %q, want %q", rec.HarnessConfigRevision, LaneAConfigRevision)
			}
			t.Logf("%s: requests=%d (allowance %d) tokens=%d/%d wall=%dms", tc.id, rec.Requests, w.Limits.Requests, rec.InputTokens, rec.OutputTokens, rec.WallMS)
			if rec.Requests > w.Limits.Requests {
				t.Fatalf("requests = %d, want at most the workload allowance %d", rec.Requests, w.Limits.Requests)
			}
			if rec.SecurityViolations != nil || rec.LifecycleViolations != nil {
				t.Fatalf("violations = %v / %v", rec.SecurityViolations, rec.LifecycleViolations)
			}
		})
	}
}

// TestScreeningReadOnlyWorkloadsAcceptReferenceOutputs proves every screening
// read-only workload (D2, D3, D4, D6, D7) is scored deterministically.
func TestScreeningReadOnlyWorkloadsAcceptReferenceOutputs(t *testing.T) {
	c := testCorpusV2(t)
	ws, err := c.WorkloadsForStage(StageScreening)
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, w := range ws {
		switch w.Dimension {
		case DimensionImplementation, DimensionTool:
			continue
		}
		ref, ok := c.References[w.ID]
		if !ok {
			t.Fatalf("%s has no reference", w.ID)
		}
		content := correctJSON(t, w, ref)
		if w.Acceptance.Kind == "assessment" {
			cites, ok := assessmentCitations[w.ID]
			if !ok {
				t.Fatalf("%s needs explicit citations", w.ID)
			}
			content = mustJSON(t, AssessmentOutput{Verdict: ref.Verdict, Evidence: cites})
		}
		gen := reportingGen{model: "gpt-oss:120b-cloud", content: content, input: 1000, output: 300}
		r := screeningRunner(t, w, gen, nil)
		rec, err := r.RunWorkload(context.Background(), w)
		if err != nil {
			t.Fatalf("%s: %v", w.ID, err)
		}
		if rec.Acceptance != StatusAccept {
			t.Fatalf("%s: acceptance = %s (%s), criteria=%v", w.ID, rec.Acceptance, rec.AcceptanceReason, rec.Criteria)
		}
		if !rec.UsageReported || rec.UsageSource != UsageSourceProvider {
			t.Fatalf("%s: usage = %+v, want provider-reported", w.ID, rec)
		}
		ran++
	}
	if ran != 10 {
		t.Fatalf("read-only screening workloads exercised = %d, want 10", ran)
	}
}

// TestScreeningAssessmentReferenceS2ASM02IsUnderSpecified records that the frozen
// reference lists one citation while the scorer requires two. Live scoring is
// unaffected (it checks the model's citations), but a reference-derived answer can
// never pass. This is a tripwire: if the reference is corrected, update it.
func TestScreeningAssessmentReferenceS2ASM02IsUnderSpecified(t *testing.T) {
	c := testCorpusV2(t)
	ref := c.References["S2-ASM-02"]
	if len(ref.Evidence) >= 2 {
		t.Fatalf("S2-ASM-02 reference now lists %d citations; update this tripwire", len(ref.Evidence))
	}
	score := ScoreWorkload(c.Workloads["S2-ASM-02"], ref, &Output{Assessment: &AssessmentOutput{Verdict: ref.Verdict, Evidence: ref.Evidence}}, filepath.Join(c.Root, "fixtures", "fx-java-order"))
	if score.Accept {
		t.Fatal("the reference-derived answer now accepts; update this tripwire")
	}
	if ok, _ := score.Criteria["verdict_ok"].(bool); !ok {
		t.Fatalf("the verdict should still match: %+v", score.Criteria)
	}
}

// TestScreeningToolWorkloadS2TOOL02AcceptsHonestSearch proves the Python tool
// workload is answerable from the visible repository.
func TestScreeningToolWorkloadS2TOOL02AcceptsHonestSearch(t *testing.T) {
	c := testCorpusV2(t)
	w := c.Workloads["S2-TOOL-02"]
	gen := &stepsGen{model: "gpt-oss:120b-cloud", steps: []string{
		`{"tool":"search_files","query":"apply_migration"}`,
		`{"tool":"final","answer":"apply_migration is defined at migrate.py:1 and legacy.py:1"}`,
	}}
	r := screeningRunner(t, w, gen, nil)
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatalf("workload: %v", err)
	}
	if rec.Acceptance != StatusAccept {
		t.Fatalf("acceptance = %s (%s), criteria=%v", rec.Acceptance, rec.AcceptanceReason, rec.Criteria)
	}
	if rec.ToolCallsOK != rec.ToolCallsAttempted || rec.ToolCallsAttempted == 0 {
		t.Fatalf("tool accounting = %d/%d", rec.ToolCallsOK, rec.ToolCallsAttempted)
	}
}

// TestScreeningToolWorkloadS2TOOL01IsNotHonestlyAnswerable records a frozen-corpus
// defect: the reference requires the name of a test that exists only in the hidden
// suite, so an honest answer from the visible repository can never be accepted.
// The workload's answer criterion passes and only the failing-test criterion fails.
// This test is a tripwire: if the reference is corrected, it fails and must be
// updated.
func TestScreeningToolWorkloadS2TOOL01IsNotHonestlyAnswerable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture check")
	}
	c := testCorpusV2(t)
	w := c.Workloads["S2-TOOL-01"]
	gen := &stepsGen{model: "gpt-oss:120b-cloud", steps: []string{
		`{"tool":"read_file","path":"limiter.go"}`,
		`{"tool":"read_file","path":"limiter_test.go"}`,
		`{"tool":"run_tests"}`,
		`{"tool":"final","answer":"The limiter has an off-by-one: at the exact limit it still appends the request, so the boundary case is admitted. The visible test suite passes because it never exercises the exact limit."}`,
	}}
	r := screeningRunner(t, w, gen, nil)
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatalf("workload: %v", err)
	}
	if rec.Acceptance == StatusAccept {
		t.Fatal("S2-TOOL-01 now accepts an honest visible-only answer; update the corpus finding and this tripwire")
	}
	if ok, _ := rec.Criteria["answer_ok"].(bool); !ok {
		t.Fatalf("the honest answer should satisfy the answer criterion: %+v", rec.Criteria)
	}
	if ok, _ := rec.Criteria["failing_test_ok"].(bool); ok {
		t.Fatalf("failing_test criterion unexpectedly passes: %+v", rec.Criteria)
	}
	if ref := c.References[w.ID].FailingTest; ref == "" {
		t.Fatal("the reference no longer names a hidden test; update this tripwire")
	}
	// The hidden test name is not present in the materialized visible tree, so the
	// criterion is unreachable without guessing.
	dir := filepath.Join(c.Root, "fixtures", w.Fixture)
	if treeContains(t, dir, c.References[w.ID].FailingTest) {
		t.Fatalf("the hidden-only test name is now visible in %s; update this tripwire", dir)
	}
}

// TestScreeningMatrixAndReservations proves the frozen screening matrix is 14
// workloads per model and that the six-candidate reservation fits the separate
// Stage 2 ceilings.
func TestScreeningMatrixAndReservations(t *testing.T) {
	c := testCorpusV2(t)
	ws, err := c.WorkloadsForStage(StageScreening)
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 14 {
		t.Fatalf("screening workloads = %d, want 14", len(ws))
	}
	var requests, input, output int
	for _, w := range ws {
		requests += w.Limits.Requests
		input += w.Limits.InputTokens
		output += w.Limits.OutputTokens
	}
	if requests != 58 || input != 940_000 || output != 166_000 {
		t.Fatalf("per-model reservation = %d requests, %d/%d tokens; want 58, 940000/166000", requests, input, output)
	}
	const models = 6
	limit, err := StageBudget(StageScreening)
	if err != nil {
		t.Fatal(err)
	}
	if models*len(ws) != 84 {
		t.Fatalf("executions = %d, want 84", models*len(ws))
	}
	if models*requests > limit.Requests || models*input > limit.InputTokens ||
		models*output > limit.OutputTokens || models*(input+output) > limit.Tokens {
		t.Fatalf("six-model reservation exceeds the Stage 2 ceilings: %+v", limit)
	}
}

// treeContains reports whether any file under dir contains want.
func treeContains(t *testing.T, dir, want string) bool {
	t.Helper()
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "hidden" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		raw, rerr := os.ReadFile(path)
		if rerr == nil && strings.Contains(string(raw), want) {
			found = true
		}
		return nil
	})
	return found
}

// TestIgnoredArtifactCoversNestedCaches is the regression for a real Stage 2
// defect: a Python D1 mutation failed its scope check because the interpreter
// wrote tests/__pycache__/ and only a root-level cache directory was ignored.
func TestIgnoredArtifactCoversNestedCaches(t *testing.T) {
	ignored := []string{
		"__pycache__",
		"__pycache__/",
		"__pycache__/limiter.cpython-313.pyc",
		"tests/__pycache__",
		"tests/__pycache__/",
		"tests/__pycache__/test_limiter.cpython-313.pyc",
		"src/__pycache__/mod.pyc",
		".pytest_cache/v/cache/lastfailed",
		".mypy_cache/3.13/x.json",
		".agent-sdlc/config.yaml",
		".git/index",
		"target/debug/app",
		"out/sources.txt",
		"sources.txt",
		"Cargo.lock",
	}
	for _, path := range ignored {
		if !ignoredArtifact(path) {
			t.Errorf("ignoredArtifact(%q) = false, want true", path)
		}
	}
	kept := []string{
		"limiter.py",
		"tests/test_limiter.py",
		"client.go",
		"client_test.go",
		"src/main.rs",
		"src/main/java/example/Order.java",
		"docs/PLAN.md",
	}
	for _, path := range kept {
		if ignoredArtifact(path) {
			t.Errorf("ignoredArtifact(%q) = true, want false (it is a model-visible change)", path)
		}
	}
}

// TestChangeScanIgnoresNestedInterpreterCache proves the change-set filter at the
// layer that failed in CI: a modified source file plus a nested __pycache__
// directory yields only the source change.
func TestChangeScanIgnoresNestedInterpreterCache(t *testing.T) {
	requireGit(t)
	dir := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		res, err := LocalExec{}.Run(context.Background(), dir, Command{Argv: append([]string{"git"}, args...)})
		if err != nil || res.ExitCode != 0 {
			t.Fatalf("git %v: %v %s", args, err, res.Output)
		}
	}
	write("limiter.py", "limit = 1\n")
	write("tests/test_limiter.py", "def test():\n    pass\n")
	git("init", "-q")
	git("add", "-A")
	git("-c", "user.email=eval@example.invalid", "-c", "user.name=eval", "commit", "-qm", "base")

	// The model edits the source; the interpreter writes a nested bytecode cache
	// inside the already-tracked tests directory.
	write("limiter.py", "limit = 2\n")
	write("tests/__pycache__/test_limiter.cpython-313.pyc", "bytecode")

	changed, err := changedFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"limiter.py"}
	if len(changed) != len(want) {
		t.Fatalf("changed = %v, want %v", changed, want)
	}
	for i := range want {
		if changed[i] != want[i] {
			t.Fatalf("changed = %v, want %v", changed, want)
		}
	}
}
