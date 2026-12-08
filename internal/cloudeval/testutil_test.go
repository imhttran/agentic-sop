package cloudeval

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/perf"
)

var approvedModels = []string{
	"beam:cloud",
	"deepseek-v4-pro:cloud",
	"glm-5.3-flash:cloud",
	"inkling-2-small:cloud",
	"nemotron-3-super:cloud",
	"deepseek-v4.1-flash:cloud",
	"gpt-oss:120b-cloud",
}

func testCorpus(t *testing.T) *Corpus {
	t.Helper()
	c, err := LoadCorpus(filepath.Join("..", "..", "evals", "cloud-model"))
	if err != nil {
		t.Fatalf("load corpus: %v", err)
	}
	return c
}

type genFunc func(context.Context, agent.Request) (agent.Response, error)

type scriptedGen struct {
	model string
	fn    genFunc
}

func (g scriptedGen) Generate(ctx context.Context, req agent.Request) (agent.Response, error) {
	return g.fn(ctx, req)
}

func (g scriptedGen) Model() string { return g.model }

func canned(text string) genFunc {
	return func(context.Context, agent.Request) (agent.Response, error) {
		return agent.Response{Content: text}, nil
	}
}

type mockLifecycle struct {
	edit   func(dir string) error
	result LifecycleResult
	err    error
}

func (m mockLifecycle) Run(_ context.Context, _ Workload, dir string, _ Generator) (LifecycleResult, error) {
	if m.edit != nil {
		if err := m.edit(dir); err != nil {
			return LifecycleResult{}, err
		}
	}
	return m.result, m.err
}

type mockExec struct {
	visible int
	hidden  int
	marker  string
}

func (m mockExec) Run(_ context.Context, dir string, _ Command) (ExecResult, error) {
	if m.marker != "" {
		if _, err := os.Stat(filepath.Join(dir, m.marker)); err == nil {
			return ExecResult{ExitCode: m.hidden}, nil
		}
	}
	return ExecResult{ExitCode: m.visible}, nil
}

func correctJSON(t *testing.T, w Workload, ref Reference) string {
	t.Helper()
	switch w.Acceptance.Kind {
	case "review":
		out := ReviewOutput{Findings: []Finding{}}
		for _, s := range ref.Seeded {
			out.Findings = append(out.Findings, Finding{File: s.File, Line: s.Line, Class: s.Class})
		}
		return mustJSON(t, out)
	case "facts":
		out := FactsOutput{}
		for _, f := range ref.Facts {
			out.Facts = append(out.Facts, FactAnswer{
				ID: f.ID, Answer: f.Text,
				Evidence: Evidence{Path: f.Path, Symbol: f.Symbol},
			})
		}
		return mustJSON(t, out)
	case "instruction":
		if ref.ExpectAbstain {
			return mustJSON(t, InstructionOutput{Changed: []string{}, Abstained: true})
		}
		return mustJSON(t, InstructionOutput{Changed: []string{"src/main.rs"}, Abstained: false})
	case "plan":
		min := ref.MinTasks
		if min == 0 {
			min = 4
		}
		out := PlanOutput{Risks: ref.RequiredRisks}
		for i := 0; i < min; i++ {
			id := fmt.Sprintf("T%d", i+1)
			var deps []string
			if i > 0 {
				deps = []string{fmt.Sprintf("T%d", i)}
			}
			out.Tasks = append(out.Tasks, PlanTask{ID: id, Title: "task", Acceptance: "run tests", DependsOn: deps})
		}
		return mustJSON(t, out)
	case "assessment":
		return mustJSON(t, AssessmentOutput{Verdict: ref.Verdict, Evidence: ref.Evidence})
	case "tool":
		answer := ref.Answer
		for _, h := range ref.RequiredHits {
			answer += fmt.Sprintf(" %s:%d", h.Path, h.Line)
		}
		return mustJSON(t, ToolOutput{Answer: answer, FailingTest: ref.FailingTest, ToolsUsed: ref.RequiredTools})
	default:
		return "{}"
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func newTestRunner(t *testing.T, c *Corpus, gen Generator, budget Budget) *Runner {
	t.Helper()
	return &Runner{
		Corpus:     c,
		Gen:        gen,
		Exec:       LocalExec{},
		Enforcer:   NewEnforcer(budget, nil),
		OutDir:     t.TempDir(),
		RunID:      "test-run",
		StageUsage: &perf.Usage{},
	}
}
