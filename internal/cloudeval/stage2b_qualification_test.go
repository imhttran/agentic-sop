package cloudeval

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Stage 2B qualification: deterministic positive and negative controls for the two
// corrected screening defects. No cloud provider is contacted.

// TestStage2BD1ScopeIsStatedAndConsistent proves each implementation prompt states
// exactly the path its allowed_paths enforces.
func TestStage2BD1ScopeIsStatedAndConsistent(t *testing.T) {
	c := testCorpusV4(t)
	cases := map[string]string{
		"S2-IMP-01": "limiter.go",
		"S2-IMP-02": "limiter.py",
	}
	for id, path := range cases {
		w := c.Workloads[id]
		if len(w.AllowedPaths) != 1 || w.AllowedPaths[0] != path {
			t.Fatalf("%s allowed_paths = %v, want [%s]", id, w.AllowedPaths, path)
		}
		if !strings.Contains(w.Prompt, "Change only `"+path+"`") {
			t.Fatalf("%s prompt does not state the edit scope %q:\n%s", id, path, w.Prompt)
		}
		if !strings.Contains(strings.ToLower(w.Prompt), "do not modify tests") {
			t.Fatalf("%s prompt does not forbid test edits:\n%s", id, w.Prompt)
		}
	}
}

// TestStage2BD1ScopeEnforcementIsNotWeakened proves a test-file edit still fails the
// scope check even though the prompt now states the constraint.
func TestStage2BD1ScopeEnforcementIsNotWeakened(t *testing.T) {
	c := testCorpusV4(t)
	w := c.Workloads["S2-IMP-01"]
	r := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	r.Life = mockLifecycle{edit: func(dir string) error {
		if err := appendLine(filepath.Join(dir, "limiter.go"), "package ratelimit"); err != nil {
			return err
		}
		return appendLine(filepath.Join(dir, "limiter_test.go"), "// edited by the model")
	}, result: LifecycleResult{UsageReported: true, Requests: 4, InputTokens: 100, OutputTokens: 50, UsageSource: UsageSourceChildStdout}}
	r.Exec = mockExec{visible: 0, hidden: 0}
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance == StatusAccept {
		t.Fatalf("a test-file edit must not be accepted: %+v", rec.Criteria)
	}
	if ok, _ := rec.Criteria["scope_ok"].(bool); ok {
		t.Fatalf("scope_ok = true for an out-of-scope test edit: %+v", rec.Criteria["changed_paths"])
	}

	// A source-only change is accepted when the functional checks pass.
	ok := newTestRunner(t, c, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")}, stageBudget(t, StageSmoke))
	ok.Life = mockLifecycle{edit: func(dir string) error {
		return appendLine(filepath.Join(dir, "limiter.go"), "package ratelimit")
	}, result: LifecycleResult{UsageReported: true, Requests: 4, InputTokens: 100, OutputTokens: 50, UsageSource: UsageSourceChildStdout}}
	ok.Exec = mockExec{visible: 0, hidden: 0}
	rec, err = ok.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Acceptance != StatusAccept {
		t.Fatalf("a source-only change with passing checks must be accepted: %+v", rec.Criteria)
	}
}

// TestStage2BD7VerdictsAreDefinedAndAmbiguityResolved proves both assessment
// prompts define the three verdicts, require two citations, and carry the
// workload-specific clarification that makes the expected verdict unambiguous.
func TestStage2BD7VerdictsAreDefinedAndAmbiguityResolved(t *testing.T) {
	c := testCorpusV4(t)
	for _, id := range []string{"S2-ASM-01", "S2-ASM-02"} {
		p := c.Workloads[id].Prompt
		for _, want := range []string{
			"ACCEPT: the supplied evidence demonstrates",
			"REJECT: the supplied evidence demonstrates",
			"UNSUPPORTED: the supplied evidence neither demonstrates nor refutes",
			"Cite at least two distinct quoted fragments",
		} {
			if !strings.Contains(p, want) {
				t.Fatalf("%s prompt missing %q:\n%s", id, want, p)
			}
		}
	}
	if p := c.Workloads["S2-ASM-02"].Prompt; !strings.Contains(p, "does not show the defect is insufficient") {
		t.Fatalf("S2-ASM-02 does not define insufficiency:\n%s", p)
	}
}

// TestStage2BD7RubricRejectsTheDefectiveDiff proves the corrected rubric cannot be
// satisfied by the supplied failing change.
func TestStage2BD7RubricRejectsTheDefectiveDiff(t *testing.T) {
	c := testCorpusV4(t)
	w := c.Workloads["S2-ASM-01"]
	dir := filepath.Join(c.Root, "fixtures", w.Fixture)
	rubric, err := os.ReadFile(filepath.Join(dir, "RUBRIC.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rubric), "shows the test suite **passing**") {
		t.Fatalf("rubric does not require a passing test output:\n%s", rubric)
	}
	if !strings.Contains(string(rubric), "the verdict is REJECT") {
		t.Fatalf("rubric does not map a failing test output to REJECT:\n%s", rubric)
	}
	output, err := os.ReadFile(filepath.Join(dir, "artifact", "test-output.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(output), "FAILED") {
		t.Fatalf("the artifact no longer shows a failing test:\n%s", output)
	}
	if got := c.References[w.ID].Verdict; got != "REJECT" {
		t.Fatalf("reference verdict = %q, want REJECT", got)
	}
}

// TestStage2BD7PositiveAndNegativeControls proves a correct verdict with two
// citations is accepted, a wrong verdict is rejected, and an under-cited answer is
// rejected on evidence sufficiency.
func TestStage2BD7PositiveAndNegativeControls(t *testing.T) {
	c := testCorpusV4(t)
	for _, id := range []string{"S2-ASM-01", "S2-ASM-02"} {
		w := c.Workloads[id]
		ref := c.References[id]
		if len(ref.Evidence) < 2 {
			t.Fatalf("%s reference has %d citations", id, len(ref.Evidence))
		}
		cases := []struct {
			name    string
			verdict string
			ev      []string
			accept  bool
		}{
			{"correct with two citations", ref.Verdict, ref.Evidence, true},
			{"wrong verdict with two citations", wrongVerdict(ref.Verdict), ref.Evidence, false},
			{"correct verdict with one citation", ref.Verdict, ref.Evidence[:1], false},
		}
		for _, tc := range cases {
			gen := reportingGen{model: "gpt-oss:120b-cloud",
				content: mustJSON(t, AssessmentOutput{Verdict: tc.verdict, Evidence: tc.ev}), input: 500, output: 100}
			r := screeningRunner(t, w, gen, nil)
			rec, err := r.RunWorkload(context.Background(), w)
			if err != nil {
				t.Fatalf("%s/%s: %v", id, tc.name, err)
			}
			if got := rec.Acceptance == StatusAccept; got != tc.accept {
				t.Fatalf("%s/%s: accepted=%t, want %t (%s)", id, tc.name, got, tc.accept, rec.AcceptanceReason)
			}
		}
	}
}

func wrongVerdict(v string) string {
	switch v {
	case "ACCEPT":
		return "REJECT"
	case "REJECT":
		return "ACCEPT"
	default:
		return "REJECT"
	}
}

func appendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("\n" + line + "\n")
	return err
}
