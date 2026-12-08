package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/deceleval"
	"github.com/imhttran/agentic-sop/internal/deceleval/dae"
)

func strptr(s string) *string { return &s }
func intptr(v int) *int       { return &v }

func writePartialAttempts(t *testing.T, path string, corpus *deceleval.ABCorpus, cand string, n int) []deceleval.DAEAttempt {
	t.Helper()
	cases := corpus.Split("heldout")
	var out []deceleval.DAEAttempt
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(f)
	for _, sc := range cases {
		for rep := 1; rep <= 3 && len(out) < n; rep++ {
			a := deceleval.DAEAttempt{
				CandidateID: cand, Provider: "clef", CaseID: sc.ID, Split: "heldout",
				Category: sc.Category, Repetition: rep, ExpectedAction: string(sc.Expected.Action),
				SchemaValid: true, ActualAction: strptr(string(sc.Expected.Action)), Correct: true,
				InputTokens: intptr(10), OutputTokens: intptr(0), UsageReported: true,
			}
			if err := enc.Encode(a); err != nil {
				t.Fatal(err)
			}
			out = append(out, a)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestExecuteDAEResumeAppendsOnlyMissing proves a resume preserves the original
// records and dispatches exactly the missing identity.
func TestExecuteDAEResumeAppendsOnlyMissing(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cand := dae.Candidate{ID: "clef-4bit", Provider: "clef", Endpoint: "http://x"}
	dir := t.TempDir()
	path := filepath.Join(dir, "attempts-heldout.jsonl")
	partial := writePartialAttempts(t, path, corpus, cand.ID, 107)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	auth := daeTestAuth([]dae.Candidate{cand}, 108, 1_000_000)
	auth.Consumed = dae.Consumed{Requests: 107}
	auth.ResumeSeed = &dae.ResumeSeed{Requests: 107, AttemptsSHA256: strings.Repeat("a", 64)}
	dcands := []deceleval.DAECandidate{{ID: cand.ID, Provider: cand.Provider, Endpoint: cand.Endpoint}}
	missing := deceleval.MissingResumeItems("heldout", corpus.Split("heldout"), dcands, 3, partial)
	if len(missing) != 1 {
		t.Fatalf("missing = %d, want 1", len(missing))
	}

	mock := &daeMockProvider{name: "clef", result: daeMockResult("AUTO_FIX", 10, 0)}
	status, err := executeDAEResume(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: dir, split: "heldout", repeat: 3, timeout: time.Second},
		"heldout", []dae.Candidate{cand}, missing, daeTestFactory(mock))
	if err != nil {
		t.Fatal(err)
	}
	if mock.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", mock.calls)
	}
	if !status.Completed || !status.Resume {
		t.Fatalf("status = %+v", status)
	}
	if status.Budget.Current.Requests != 1 {
		t.Fatalf("current requests = %d, want 1", status.Budget.Current.Requests)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(after), string(before)) {
		t.Fatal("resume modified the original records")
	}
	if got := countLines(t, path); got != 108 {
		t.Fatalf("attempt lines = %d, want 108", got)
	}
	var summary daeSplitSummary
	data, err := os.ReadFile(filepath.Join(dir, "summary-heldout.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &summary); err != nil {
		t.Fatal(err)
	}
	if len(summary.Summaries) != 1 || summary.Summaries[0].Attempts != 108 || !summary.Summaries[0].Complete {
		t.Fatalf("summary = %+v", summary.Summaries)
	}
	if summary.Summaries[0].FirstAttemptDenominator != 36 {
		t.Fatalf("first-attempt denominator = %d, want 36", summary.Summaries[0].FirstAttemptDenominator)
	}
}

// TestVerifyResumeSeed proves the recorded accounting must match exactly.
func TestVerifyResumeSeed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "attempts-heldout.jsonl")
	a := deceleval.DAEAttempt{CandidateID: "c", Split: "heldout", CaseID: "x", Repetition: 1, ElapsedMS: 1000, InputTokens: intptr(10)}
	data, _ := json.Marshal(a)
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	hash, err := dae.HashFile(path)
	if err != nil {
		t.Fatal(err)
	}
	seed := &dae.ResumeSeed{Requests: 1, InputTokens: 10, MachineSeconds: 1, AttemptsSHA256: hash}
	if err := verifyResumeSeed(path, []deceleval.DAEAttempt{a}, seed); err != nil {
		t.Fatalf("matching seed rejected: %v", err)
	}
	badHash := *seed
	badHash.AttemptsSHA256 = strings.Repeat("b", 64)
	if err := verifyResumeSeed(path, []deceleval.DAEAttempt{a}, &badHash); err == nil {
		t.Fatal("hash mismatch must fail closed")
	}
	badReq := *seed
	badReq.Requests = 2
	if err := verifyResumeSeed(path, []deceleval.DAEAttempt{a}, &badReq); err == nil {
		t.Fatal("request mismatch must fail closed")
	}
	badMachine := *seed
	badMachine.MachineSeconds = 5
	if err := verifyResumeSeed(path, []deceleval.DAEAttempt{a}, &badMachine); err == nil {
		t.Fatal("machine mismatch must fail closed")
	}
}
