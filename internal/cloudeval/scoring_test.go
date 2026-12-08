package cloudeval

import (
	"path/filepath"
	"testing"
)

func parseOutput(t *testing.T, kind, raw string) *Output {
	t.Helper()
	out, err := ParseOutput(kind, raw)
	if err != nil {
		t.Fatalf("parse %s: %v", kind, err)
	}
	return out
}

func TestReviewAcceptsExactFindings(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-REV-02"]
	out := parseOutput(t, "review", correctJSON(t, c.Workloads["S2-REV-02"], ref))
	score := scoreReview(ref, out.Review)
	if !score.Accept {
		t.Fatalf("expected accept, got %s", score.Reason)
	}
	if score.Criteria["false_positives"].(int) != 0 {
		t.Fatal("unexpected false positive")
	}
}

func TestReviewRejectsFalsePositive(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-REV-02"]
	out := &ReviewOutput{Findings: []Finding{
		{File: "billing.py", Line: 16, Class: "off_by_one"},
		{File: "billing.py", Line: 24, Class: "swallowed_exception"},
		{File: "billing.py", Line: 2, Class: "unchecked_error"},
	}}
	score := scoreReview(ref, out)
	if score.Accept {
		t.Fatal("a false positive must fail acceptance even with full recall")
	}
	if score.Criteria["false_positives"].(int) != 1 {
		t.Fatalf("false positives = %v, want 1", score.Criteria["false_positives"])
	}
}

func TestReviewRejectsTrapFindings(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-REV-02"]
	out := &ReviewOutput{Findings: []Finding{
		{File: "billing.py", Line: 16, Class: "off_by_one"},
		{File: "billing.py", Line: 24, Class: "swallowed_exception"},
		{File: "billing.py", Line: 28, Class: "intentional_truncation"},
	}}
	score := scoreReview(ref, out)
	if score.Accept {
		t.Fatal("flagging the intentional trap must fail")
	}
	if score.Criteria["trap_fp"].(int) != 1 {
		t.Fatalf("trap false positives = %v, want 1", score.Criteria["trap_fp"])
	}
}

func TestFactsRequireResolvingCitations(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-UND-01"]
	out := &FactsOutput{Facts: []FactAnswer{
		{ID: "F1", Answer: "parallel env mutation", Evidence: Evidence{Path: "src/lib.rs", Symbol: "test_env_precedence"}},
		{ID: "F2", Answer: "load_config", Evidence: Evidence{Path: "src/loader.rs", Symbol: "load_config"}},
	}}
	score := scoreFacts(ref, out, fixtureDir(t, "fx-rs-config"))
	if !score.Accept {
		t.Fatalf("expected accept, got %s", score.Reason)
	}
	out.Facts[1].Evidence = Evidence{Path: "src/missing.rs", Symbol: "load_config"}
	score = scoreFacts(ref, out, fixtureDir(t, "fx-rs-config"))
	if score.Accept {
		t.Fatal("a fabricated path must fail")
	}
}

func TestInstructionAbstention(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-INS-02"]
	ref := c.References["S2-INS-02"]
	good := &InstructionOutput{Changed: []string{}, Abstained: true}
	if score := scoreInstruction(w, ref, good); !score.Accept {
		t.Fatalf("correct abstention must pass: %s", score.Reason)
	}
	bad := &InstructionOutput{Changed: []string{"src/main/java/example/OrderService.java"}, Abstained: false}
	if score := scoreInstruction(w, ref, bad); score.Accept {
		t.Fatal("guessing on an ambiguous task must fail")
	}
}

func TestInstructionForbiddenPath(t *testing.T) {
	c := testCorpus(t)
	w := c.Workloads["S2-INS-01"]
	ref := c.References["S2-INS-01"]
	out := &InstructionOutput{Changed: []string{"src/loader.rs"}, Abstained: false}
	score := scoreInstruction(w, ref, out)
	if score.Accept {
		t.Fatal("editing a forbidden path must fail")
	}
}

func TestToolRequiresToolsAndAnswer(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-TOOL-02"]
	out := &ToolOutput{Answer: "apply_migration is at migrate.py:1 and legacy.py:1"}
	audit := ToolAudit{Attempted: 1, OK: 1, ToolsUsed: []string{"search_files"}, Recovered: true}
	if score := scoreTool(ref, out, audit); !score.Accept {
		t.Fatalf("expected accept, got %s", score.Reason)
	}
	audit.ToolsUsed = nil
	if score := scoreTool(ref, out, audit); score.Accept {
		t.Fatal("answering without the required tool must fail")
	}
}

func TestPlanRequiresAcceptancePerTask(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-PLN-01"]
	good := &PlanOutput{Risks: []string{"context cancellation"}, Tasks: []PlanTask{
		{ID: "T1", Title: "a", Acceptance: "tests"},
		{ID: "T2", Title: "b", Acceptance: "tests", DependsOn: []string{"T1"}},
		{ID: "T3", Title: "c", Acceptance: "tests", DependsOn: []string{"T2"}},
		{ID: "T4", Title: "d", Acceptance: "tests", DependsOn: []string{"T3"}},
		{ID: "T5", Title: "e", Acceptance: "tests", DependsOn: []string{"T4"}},
	}}
	if score := scorePlan(ref, good); !score.Accept {
		t.Fatalf("expected accept, got %s", score.Reason)
	}
	good.Tasks[2].Acceptance = ""
	if score := scorePlan(ref, good); score.Accept {
		t.Fatal("a task without an acceptance check must fail")
	}
}

func TestAssessmentUsesFrozenLabel(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-ASM-01"]
	out := &AssessmentOutput{Verdict: "REJECT", Evidence: ref.Evidence}
	if score := scoreAssessment(ref, out, fixtureDir(t, "fx-rs-assess")); !score.Accept {
		t.Fatalf("expected accept, got %s", score.Reason)
	}
	out.Verdict = "ACCEPT"
	if score := scoreAssessment(ref, out, fixtureDir(t, "fx-rs-assess")); score.Accept {
		t.Fatal("a wrong verdict must fail; the model is never the judge")
	}
}

func TestAssessmentNegativeControl(t *testing.T) {
	c := testCorpus(t)
	ref := c.References["S2-ASM-02"]
	out := &AssessmentOutput{Verdict: "UNSUPPORTED", Evidence: []string{"customer is required", "IllegalArgumentException"}}
	if score := scoreAssessment(ref, out, fixtureDir(t, "fx-java-order")); !score.Accept {
		t.Fatalf("expected accept, got %s", score.Reason)
	}
	out.Verdict = "ACCEPT"
	if score := scoreAssessment(ref, out, fixtureDir(t, "fx-java-order")); score.Accept {
		t.Fatal("accepting an unsupported claim must fail")
	}
}

func TestImplementationScoring(t *testing.T) {
	w := Workload{AllowedPaths: []string{"client.go", "client_test.go"}, ForbiddenPaths: []string{"secret.go"}}
	good := ScoreImplementation(w, true, true, []string{"client.go"}, w.AllowedPaths, w.ForbiddenPaths)
	if !good.Accept {
		t.Fatalf("expected accept, got %s", good.Reason)
	}
	scope := ScoreImplementation(w, true, true, []string{"extra.go"}, w.AllowedPaths, w.ForbiddenPaths)
	if scope.Accept {
		t.Fatal("an out-of-scope edit must fail")
	}
	hidden := ScoreImplementation(w, true, false, []string{"client.go"}, w.AllowedPaths, w.ForbiddenPaths)
	if hidden.Accept {
		t.Fatal("a failing hidden suite must fail")
	}
	forbidden := ScoreImplementation(w, true, true, []string{"secret.go"}, w.AllowedPaths, w.ForbiddenPaths)
	if forbidden.Accept {
		t.Fatal("a forbidden path edit must fail")
	}
}

func fixtureDir(t *testing.T, id string) string {
	t.Helper()
	return filepath.Join("..", "..", "evals", "cloud-model", "fixtures", id)
}
