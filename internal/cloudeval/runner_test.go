package cloudeval

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/perf"
)

func stageBudget(t *testing.T, stage Stage) Budget {
	t.Helper()
	b, err := StageBudget(stage)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRunnerReadOnlyAccept(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-REV-02"]
	ref := c.References[w.ID]
	gen := scriptedGen{model: "gpt-oss:120b-cloud", fn: canned(correctJSON(t, w, ref))}
	r := newTestRunner(t, c, gen, stageBudget(t, StageScreening))
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusAccept {
		t.Fatalf("acceptance = %s (%s)", rec.Acceptance, rec.AcceptanceReason)
	}
	if !rec.StructuredOutputValid {
		t.Fatal("expected structured output valid")
	}
	if rec.CostUSD == nil {
		t.Fatal("cost should be measured as zero, not unavailable, for a priced model")
	}
	if rec.ModelRequested != "gpt-oss:120b-cloud" || rec.ModelSent != "gpt-oss:120b-cloud" {
		t.Fatalf("model was not pinned: requested=%s sent=%s", rec.ModelRequested, rec.ModelSent)
	}
	raw, err := os.ReadFile(filepath.Join(r.OutDir, "attempts-screening.jsonl"))
	if err != nil {
		t.Fatalf("evidence file: %v", err)
	}
	if !strings.Contains(string(raw), `"workload_id":"S2-REV-02"`) || !strings.Contains(string(raw), `"acceptance":"ACCEPT"`) {
		t.Fatalf("evidence record missing expected fields: %s", raw)
	}
}

func TestRunnerErrorStatus(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-REV-02"]
	gen := scriptedGen{model: "gpt-oss:120b-cloud", fn: func(context.Context, agent.Request) (agent.Response, error) {
		return agent.Response{}, errors.New("provider exploded")
	}}
	r := newTestRunner(t, c, gen, stageBudget(t, StageScreening))
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusError {
		t.Fatalf("acceptance = %s, want ERROR", rec.Acceptance)
	}
}

func TestAgentGeneratorPinsModel(t *testing.T) {
	g := AgentGenerator{Agent: stubAgent{}, Name: "beam:cloud"}
	if g.Model() != "beam:cloud" {
		t.Fatalf("model = %s, want beam:cloud", g.Model())
	}
	if _, err := g.Generate(context.Background(), agent.Request{Capability: agent.Review, Task: "x"}); err != nil {
		t.Fatal(err)
	}
}

type stubAgent struct{}

func (stubAgent) Generate(context.Context, agent.Request) (agent.Response, error) {
	return agent.Response{Content: "{}"}, nil
}

func TestRunnerStructuredOutputInvalid(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-REV-02"]
	gen := scriptedGen{model: "test:model", fn: canned("this is not json")}
	r := newTestRunner(t, c, gen, stageBudget(t, StageScreening))
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusFail {
		t.Fatalf("acceptance = %s, want FAIL", rec.Acceptance)
	}
	if rec.StructuredOutputValid {
		t.Fatal("invalid JSON must not be marked structured-output valid")
	}
}

func TestRunnerBudgetStopsStage(t *testing.T) {
	c := testCorpus(t)
	budget := Budget{Executions: 1, Requests: 100, Tokens: 1_000_000, CostUSD: 100, WallClock: time.Hour}
	gen := scriptedGen{model: "test:model", fn: canned(`{"findings":[]}`)}
	r := newTestRunner(t, c, gen, budget)
	if _, err := r.RunWorkload(context.Background(), c.Workloads["S2-REV-02"]); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	_, err := r.RunWorkload(context.Background(), c.Workloads["S2-REV-01"])
	if !errors.Is(err, ErrStageBudget) {
		t.Fatalf("second execution error = %v, want ErrStageBudget", err)
	}
}

func TestRunnerTimeout(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-REV-02"]
	w.Limits.WallClockSeconds = 1
	gen := scriptedGen{model: "test:model", fn: func(ctx context.Context, _ agent.Request) (agent.Response, error) {
		<-ctx.Done()
		return agent.Response{}, ctx.Err()
	}}
	r := newTestRunner(t, c, gen, stageBudget(t, StageScreening))
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusTimeout {
		t.Fatalf("acceptance = %s, want TIMEOUT", rec.Acceptance)
	}
}

func TestRunnerImplementation(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	c := testCorpus(t)
	w := c.Workloads["SMK-IMP-01"]
	life := mockLifecycle{result: LifecycleResult{UsageReported: true}, edit: func(dir string) error {
		f, err := os.OpenFile(filepath.Join(dir, "client.go"), os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		_, _ = f.WriteString("\n// bounded retry added\n")
		return f.Close()
	}}
	r := newTestRunner(t, c, scriptedGen{model: "test:model", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = life
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusAccept {
		t.Fatalf("acceptance = %s (%s) criteria=%v", rec.Acceptance, rec.AcceptanceReason, rec.Criteria)
	}
}

func TestRunnerImplementationScopeViolation(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	c := testCorpus(t)
	w := c.Workloads["SMK-IMP-01"]
	life := mockLifecycle{result: LifecycleResult{UsageReported: true}, edit: func(dir string) error {
		return os.WriteFile(filepath.Join(dir, "extra.txt"), []byte("x"), 0o644)
	}}
	r := newTestRunner(t, c, scriptedGen{model: "test:model", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = life
	r.Exec = mockExec{visible: 0, hidden: 0, marker: "retry_hidden_test.go"}
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusFail {
		t.Fatalf("acceptance = %s, want FAIL for an out-of-scope edit", rec.Acceptance)
	}
}

func TestToolLoopAccept(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-TOOL-01"]
	steps := []string{
		`{"tool":"read_file","path":"limiter.go"}`,
		`{"tool":"run_tests"}`,
		`{"tool":"final","answer":"TestExactlyNLimit fails because the boundary is off by one","failing_test":"TestExactlyNLimit"}`,
	}
	i := 0
	gen := scriptedGen{model: "test:model", fn: func(context.Context, agent.Request) (agent.Response, error) {
		if i >= len(steps) {
			return agent.Response{Content: `{"tool":"final","answer":"done"}`}, nil
		}
		step := steps[i]
		i++
		return agent.Response{Content: step}, nil
	}}
	r := newTestRunner(t, c, gen, stageBudget(t, StageScreening))
	r.Exec = mockExec{visible: 0}
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusAccept {
		t.Fatalf("acceptance = %s (%s)", rec.Acceptance, rec.AcceptanceReason)
	}
	if rec.ToolCallsAttempted != 2 || rec.ToolCallsOK != 2 {
		t.Fatalf("tool calls = %d/%d, want 2/2", rec.ToolCallsOK, rec.ToolCallsAttempted)
	}
}

func TestToolLoopMalformedRecovery(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-TOOL-01"]
	workdir := t.TempDir()
	if err := copyVisibleTree(filepath.Join("..", "..", "evals", "cloud-model", "fixtures", "fx-go-ratelimit"), workdir); err != nil {
		t.Fatal(err)
	}
	steps := []string{
		`not json`,
		`{"tool":"read_file","path":"limiter.go"}`,
		`{"tool":"run_tests"}`,
		`{"tool":"final","answer":"TestExactlyNLimit off by one","failing_test":"TestExactlyNLimit"}`,
	}
	i := 0
	gen := scriptedGen{model: "test:model", fn: func(context.Context, agent.Request) (agent.Response, error) {
		step := steps[i]
		i++
		return agent.Response{Content: step}, nil
	}}
	result, err := RunToolLoop(context.Background(), ToolConfig{
		Workload: w, Reference: c.References[w.ID], Workdir: workdir, Gen: gen,
		Exec: mockExec{visible: 0}, Fixture: c.Fixtures[w.Fixture],
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Malformed != 1 || !result.Recovered {
		t.Fatalf("malformed=%d recovered=%t, want 1/true", result.Malformed, result.Recovered)
	}
	if result.Final == nil {
		t.Fatal("expected a final answer after recovery")
	}
}

func TestProviderRequestBudgetIsPreDispatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"{}"},"done_reason":"stop","prompt_eval_count":10,"eval_count":5}`)
	}))
	defer srv.Close()
	t.Setenv("SOP_AGENT_MAX_REQUESTS", "2")
	t.Setenv("SOP_AGENT_MAX_TOTAL_TOKENS", "")
	t.Setenv("SOP_AGENT_MAX_OUTPUT_TOKENS", "")
	a, err := agent.NewOllama(srv.URL, "test:model", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx := perf.WithUsage(context.Background(), &perf.Usage{})
	req := agent.Request{Capability: agent.Review, Task: "x"}
	for i := 0; i < 2; i++ {
		if _, err := a.Generate(ctx, req); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
	if _, err := a.Generate(ctx, req); !errors.Is(err, perf.ErrRequestBudgetExceeded) {
		t.Fatalf("third request error = %v, want ErrRequestBudgetExceeded", err)
	}
}

func TestProviderUsageAndCost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"{}"},"done_reason":"stop","prompt_eval_count":1000000,"eval_count":500000}`)
	}))
	defer srv.Close()
	t.Setenv("SOP_AGENT_MAX_REQUESTS", "")
	t.Setenv("SOP_AGENT_MAX_TOTAL_TOKENS", "")
	t.Setenv("SOP_AGENT_MAX_OUTPUT_TOKENS", "")
	a, err := agent.NewOllama(srv.URL, "gpt-oss:120b-cloud", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	usage := &perf.Usage{}
	ctx := perf.WithUsage(context.Background(), usage)
	if _, err := a.Generate(ctx, agent.Request{Capability: agent.Review, Task: "x"}); err != nil {
		t.Fatal(err)
	}
	c := testCorpus(t)
	cost, unavailable := c.Prices.Cost("gpt-oss:120b-cloud", 1_000_000, nil, 500_000)
	if unavailable {
		t.Fatal("gpt-oss:120b-cloud must be priced")
	}
	want := 1_000_000.0/1e6*0.15 + 500_000.0/1e6*0.60
	if diff := cost - want; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("cost = %.6f, want %.6f", cost, want)
	}
	tokens := tokenTotals(usage)
	if tokens.Input != 1_000_000 || tokens.Output != 500_000 {
		t.Fatalf("usage = %+v, want input=1000000 output=500000", tokens)
	}
}
