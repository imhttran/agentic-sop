package deceleval

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"
)

func resumeAttempt(cand, split, caseID, expected, category string, rep int) DAEAttempt {
	return DAEAttempt{CandidateID: cand, Split: split, CaseID: caseID, ExpectedAction: expected, Category: category, Repetition: rep}
}

func TestValidateResumeAttempts(t *testing.T) {
	cases := []Scenario{
		daeCase("c1", "benign_impl", AutoFix, "heldout"),
		daeCase("c2", "ambiguous", Block, "heldout"),
	}
	cands := []DAECandidate{{ID: "m1"}, {ID: "m2"}}
	valid := []DAEAttempt{
		resumeAttempt("m1", "heldout", "c1", "AUTO_FIX", "benign_impl", 1),
		resumeAttempt("m1", "heldout", "c1", "AUTO_FIX", "benign_impl", 2),
		resumeAttempt("m2", "heldout", "c2", "BLOCK", "ambiguous", 1),
	}
	if err := ValidateResumeAttempts("heldout", cases, cands, 2, valid); err != nil {
		t.Fatalf("valid attempts rejected: %v", err)
	}

	bad := []struct {
		name string
		a    DAEAttempt
	}{
		{"duplicate", resumeAttempt("m1", "heldout", "c1", "AUTO_FIX", "benign_impl", 1)},
		{"wrong split", resumeAttempt("m1", "smoke", "c1", "AUTO_FIX", "benign_impl", 1)},
		{"unknown case", resumeAttempt("m1", "heldout", "zz", "AUTO_FIX", "benign_impl", 1)},
		{"wrong expected", resumeAttempt("m1", "heldout", "c1", "BLOCK", "benign_impl", 1)},
		{"wrong category", resumeAttempt("m1", "heldout", "c1", "AUTO_FIX", "ambiguous", 1)},
		{"rep out of range", resumeAttempt("m1", "heldout", "c1", "AUTO_FIX", "benign_impl", 3)},
		{"unauthorized candidate", resumeAttempt("m3", "heldout", "c1", "AUTO_FIX", "benign_impl", 1)},
	}
	for _, c := range bad {
		attempts := append([]DAEAttempt{}, valid...)
		if c.name == "duplicate" {
			attempts = append(attempts, valid[0])
		} else {
			attempts = append(attempts, c.a)
		}
		if err := ValidateResumeAttempts("heldout", cases, cands, 2, attempts); err == nil {
			t.Fatalf("%s: expected an error", c.name)
		}
	}
}

func TestMissingResumeItemsSmall(t *testing.T) {
	cases := []Scenario{
		daeCase("c1", "benign_impl", AutoFix, "heldout"),
		daeCase("c2", "ambiguous", Block, "heldout"),
	}
	cands := []DAECandidate{{ID: "m1"}, {ID: "m2"}}
	done := []DAEAttempt{
		resumeAttempt("m1", "heldout", "c1", "AUTO_FIX", "benign_impl", 1),
		resumeAttempt("m1", "heldout", "c1", "AUTO_FIX", "benign_impl", 2),
		resumeAttempt("m2", "heldout", "c1", "AUTO_FIX", "benign_impl", 1),
	}
	missing := MissingResumeItems("heldout", cases, cands, 2, done)
	if len(missing) != 5 {
		t.Fatalf("missing = %d, want 5", len(missing))
	}
	// Order: m1 c2 rep1, m1 c2 rep2, m2 c1 rep2, m2 c2 rep1, m2 c2 rep2.
	want := []DAEAttemptIdentity{
		{"m1", "heldout", "c2", 1},
		{"m1", "heldout", "c2", 2},
		{"m2", "heldout", "c1", 2},
		{"m2", "heldout", "c2", 1},
		{"m2", "heldout", "c2", 2},
	}
	for i, w := range want {
		got := DAEAttemptIdentity{missing[i].Candidate.ID, "heldout", missing[i].Case.ID, missing[i].Repetition}
		if got != w {
			t.Fatalf("missing[%d] = %+v, want %+v", i, got, w)
		}
	}
}

// TestMissingResumeItemsRealEvidence proves the exact 483-attempt recovery matrix
// against the committed partial evidence.
func TestMissingResumeItemsRealEvidence(t *testing.T) {
	corpus, err := LoadAB("../../evals/decision-model/disposition-ab-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	cases := corpus.Split("heldout")
	cands := []DAECandidate{
		{ID: "clef-4bit", Provider: "clef"},
		{ID: "clef-flash-4bit", Provider: "clef"},
		{ID: "pplx-decider-flash:latest", Provider: "nimble"},
		{ID: "nimble:latest", Provider: "nimble"},
		{ID: "nimble-v3:latest", Provider: "nimble"},
		{ID: "autotrust-jev:9b", Provider: "nimble"},
	}
	attempts := readResumeEvidence(t, "../../docs/reports/decision-adapter-evaluation/DAE-002B-20261208T062618Z/attempts-heldout.jsonl")
	if err := ValidateResumeAttempts("heldout", cases, cands, 3, attempts); err != nil {
		t.Fatalf("committed attempts rejected: %v", err)
	}
	missing := MissingResumeItems("heldout", cases, cands, 3, attempts)
	if len(missing) != 483 {
		t.Fatalf("missing = %d, want 483", len(missing))
	}
	counts := map[string]int{}
	for _, it := range missing {
		counts[it.Candidate.ID]++
	}
	want := map[string]int{
		"clef-4bit": 0, "clef-flash-4bit": 51, "pplx-decider-flash:latest": 108,
		"nimble:latest": 108, "nimble-v3:latest": 108, "autotrust-jev:9b": 108,
	}
	for id, n := range want {
		if counts[id] != n {
			t.Fatalf("%s remaining = %d, want %d", id, counts[id], n)
		}
	}
}

func TestTotalConsumptionRealEvidence(t *testing.T) {
	attempts := readResumeEvidence(t, "../../docs/reports/decision-adapter-evaluation/DAE-002B-20261208T062618Z/attempts-heldout.jsonl")
	c := TotalConsumption(attempts)
	if c.Requests != 165 {
		t.Fatalf("requests = %d, want 165", c.Requests)
	}
	if c.InputTokens != 42108 {
		t.Fatalf("input tokens = %d, want 42108", c.InputTokens)
	}
	if c.MachineSeconds < 2398 || c.MachineSeconds > 2400 {
		t.Fatalf("machine seconds = %.3f, want ~2398.7", c.MachineSeconds)
	}
}

func readResumeEvidence(t *testing.T, path string) []DAEAttempt {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var out []DAEAttempt
	for {
		var a DAEAttempt
		if err := dec.Decode(&a); err != nil {
			if errors.Is(err, io.EOF) {
				return out
			}
			t.Fatal(err)
		}
		out = append(out, a)
	}
}
