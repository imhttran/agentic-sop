package cloudeval

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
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

// testCorpusV4 loads the frozen revision-4 corpus, which is what Stage 2B runs.
func testCorpusV4(t *testing.T) *Corpus {
	t.Helper()
	c, err := LoadCorpus(filepath.Join("..", "..", "evals", "cloud-model-v4"))
	if err != nil {
		t.Fatalf("load corpus v4: %v", err)
	}
	return c
}

// screeningRunner runs one screening workload with a deterministic lane.
func screeningRunner(t *testing.T, w Workload, gen Generator, life Lifecycle) *Runner {
	t.Helper()
	c := testCorpusV4(t)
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
			c := testCorpusV4(t)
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
	c := testCorpusV4(t)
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

// TestScreeningAssessmentReferencesSatisfyTheCitationRubric proves every D7
// reference supplies at least two citations that resolve to its fixture, as the
// frozen rubric requires, and that a reference-derived answer is accepted.
func TestScreeningAssessmentReferencesSatisfyTheCitationRubric(t *testing.T) {
	c := testCorpusV4(t)
	for _, id := range []string{"S2-ASM-01", "S2-ASM-02"} {
		w := c.Workloads[id]
		ref := c.References[id]
		if len(ref.Evidence) < 2 {
			t.Fatalf("%s reference has %d citations, want at least 2", id, len(ref.Evidence))
		}
		fixtureDir := filepath.Join(c.Root, "fixtures", w.Fixture)
		for _, evidence := range ref.Evidence {
			if !evidenceInFixture(fixtureDir, evidence) {
				t.Fatalf("%s citation %q does not resolve in %s", id, evidence, w.Fixture)
			}
		}
		score := ScoreWorkload(w, ref, &Output{Assessment: &AssessmentOutput{Verdict: ref.Verdict, Evidence: ref.Evidence}}, fixtureDir)
		if !score.Accept {
			t.Fatalf("%s reference-derived answer rejected: %s %v", id, score.Reason, score.Criteria)
		}
	}
}

// TestScreeningToolWorkloadS2TOOL02AcceptsHonestSearch proves the Python tool
// workload is answerable from the visible repository.
func TestScreeningToolWorkloadS2TOOL02AcceptsHonestSearch(t *testing.T) {
	c := testCorpusV4(t)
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

// TestScreeningToolWorkloadS2TOOL01IsAnswerableFromVisibleEvidence proves the
// corrected corpus makes the tool workload answerable: the boundary test is in the
// visible suite, so running the project's own tests reports the identifier the
// reference expects, and the hidden suite no longer duplicates it.
func TestScreeningToolWorkloadS2TOOL01IsAnswerableFromVisibleEvidence(t *testing.T) {
	c := testCorpusV4(t)
	w := c.Workloads["S2-TOOL-01"]
	ref := c.References[w.ID]
	if ref.FailingTest == "" {
		t.Fatal("the reference must still name the failing test")
	}
	dir := t.TempDir()
	if err := copyVisibleTree(filepath.Join(c.Root, "fixtures", w.Fixture), dir); err != nil {
		t.Fatal(err)
	}
	if !treeContains(t, dir, ref.FailingTest) {
		t.Fatalf("%q is not discoverable in the visible fixture", ref.FailingTest)
	}
	if treeContains(t, filepath.Join(c.Root, "fixtures", w.Fixture, "hidden"), ref.FailingTest) {
		t.Fatalf("%q is still in the hidden suite; the rename did not happen", ref.FailingTest)
	}

	gen := &stepsGen{model: "gpt-oss:120b-cloud", steps: []string{
		`{"tool":"read_file","path":"limiter.go"}`,
		`{"tool":"read_file","path":"limiter_test.go"}`,
		`{"tool":"read_file","path":"boundary_test.go"}`,
		`{"tool":"run_tests"}`,
		fmt.Sprintf(`{"tool":"final","answer":"The limiter admits one request too many (off-by-one): %s fails with request 4 must be denied.","failing_test":"%s"}`, ref.FailingTest, ref.FailingTest),
	}}
	r := screeningRunner(t, w, gen, nil)
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatalf("workload: %v", err)
	}
	if rec.Acceptance != StatusAccept {
		t.Fatalf("acceptance = %s (%s), criteria=%v", rec.Acceptance, rec.AcceptanceReason, rec.Criteria)
	}
	if rec.ToolCallsOK != rec.ToolCallsAttempted || rec.ToolCallsAttempted < 4 {
		t.Fatalf("tool accounting = %d/%d, want every call successful", rec.ToolCallsOK, rec.ToolCallsAttempted)
	}
}

// TestScreeningMatrixAndReservations proves the frozen screening matrix is 14
// workloads per model and that the approved revision-3 allowance is reflected in
// every per-model reservation.
func TestScreeningMatrixAndReservations(t *testing.T) {
	c := testCorpusV4(t)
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
	// Both screening D1 workloads carry the revision-2 envelope (24 requests,
	// 150k/40k tokens), which raises the per-model totals by 32 requests and
	// 130,000 tokens over revision 2.
	if requests != 90 || input != 1_040_000 || output != 196_000 {
		t.Fatalf("per-model reservation = %d requests, %d/%d tokens; want 90, 1040000/196000", requests, input, output)
	}
	const models = 6
	if models*len(ws) != 84 {
		t.Fatalf("executions = %d, want 84", models*len(ws))
	}
}

// TestScreeningReservationRequiresStageCeilingAmendment proves the approved
// revision-3 allowance exceeds exactly two predeclared Stage 2 ceilings and records
// the amendment the operator must authorize.
func TestScreeningReservationRequiresStageCeilingAmendment(t *testing.T) {
	c := testCorpusV4(t)
	ws, err := c.WorkloadsForStage(StageScreening)
	if err != nil {
		t.Fatal(err)
	}
	var requests, input, output int
	for _, w := range ws {
		requests += w.Limits.Requests
		input += w.Limits.InputTokens
		output += w.Limits.OutputTokens
	}
	const models = 6
	stage, err := StageBudget(StageScreening)
	if err != nil {
		t.Fatal(err)
	}
	const (
		amendedRequests = 540
		amendedInput    = 6_240_000
		amendedOutput   = 1_176_000
		amendedTotal    = 7_416_000
	)
	if models*requests != amendedRequests || models*input != amendedInput ||
		models*output != amendedOutput || models*(input+output) != amendedTotal {
		t.Fatalf("reservation drifted from the authorized amendment: %d/%d/%d/%d",
			models*requests, models*input, models*output, models*(input+output))
	}
	if models*requests <= stage.Requests {
		t.Fatalf("the predeclared request ceiling (%d) is expected to be insufficient", stage.Requests)
	}
	if models*output <= stage.OutputTokens {
		t.Fatalf("the predeclared output ceiling (%d) is expected to be insufficient", stage.OutputTokens)
	}
	if models*input > stage.InputTokens || models*(input+output) > stage.Tokens {
		t.Fatal("the input and total reservations must still fit the predeclared ceilings")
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
