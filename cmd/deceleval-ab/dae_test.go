package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/decision"
	"github.com/imhttran/agentic-sop/internal/deceleval"
	"github.com/imhttran/agentic-sop/internal/deceleval/dae"
	"github.com/imhttran/agentic-sop/internal/perf"
)

const daeTestCorpus = "../../evals/decision-model/disposition-ab-v1.json"

func loadDAETestCorpus(t *testing.T) *deceleval.ABCorpus {
	t.Helper()
	c, err := deceleval.LoadAB(daeTestCorpus)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func daeTestCandidates() []dae.Candidate {
	return []dae.Candidate{
		{ID: "clef-4bit", Provider: "clef", Endpoint: "http://127.0.0.1:8000"},
		{ID: "clef-flash-4bit", Provider: "clef", Endpoint: "http://127.0.0.1:8000"},
		{ID: "pplx-decider-flash:latest", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"},
		{ID: "nimble:latest", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"},
		{ID: "nimble-v3:latest", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"},
		{ID: "autotrust-jev:9b", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"},
	}
}

func daeTestAuth(candidates []dae.Candidate, requests, tokens int64) *dae.Authorization {
	return &dae.Authorization{
		Version:      dae.AuthorizationVersion,
		ID:           "DAE-TEST",
		AuthorizedBy: "test",
		Limits:       dae.Limits{Requests: requests, TotalTokens: tokens, MachineMinutes: 60, Concurrency: 1},
		Consumed:     dae.Consumed{},
		Input:        "input.json",
		InputSHA256:  strings.Repeat("a", 64),
		Evidence:     []dae.Evidence{{Path: "evidence.md", SHA256: strings.Repeat("b", 64)}},
		Candidates:   candidates,
	}
}

func clearDAEBudgetEnv(t *testing.T) {
	t.Helper()
	t.Setenv(perf.EnvMaxRequests, "")
	t.Setenv(perf.EnvMaxTotalTokens, "")
}

type daeMockProvider struct {
	name   string
	calls  int
	reqs   []decision.DecisionRequest
	result decision.DecisionResult
	err    error
}

func (m *daeMockProvider) Name() string                   { return m.name }
func (m *daeMockProvider) Available(context.Context) bool { return true }
func (m *daeMockProvider) Decide(_ context.Context, req decision.DecisionRequest) (decision.DecisionResult, error) {
	m.calls++
	m.reqs = append(m.reqs, req)
	if m.err != nil {
		return decision.DecisionResult{}, m.err
	}
	return m.result, nil
}

func daeMockResult(choice string, input, output int) decision.DecisionResult {
	conf := 0.8
	return decision.DecisionResult{
		Provider: "mock",
		Model:    "mock",
		Answers: map[string]decision.Answer{
			deceleval.ABQuestionID: {
				Type:          decision.AnswerChoice,
				Choice:        choice,
				Confidence:    &conf,
				Probabilities: map[string]float64{choice: 0.8},
			},
		},
		Usage: decision.Usage{InputTokens: input, OutputTokens: output},
	}
}

func daeTestFactory(mock *daeMockProvider) daeProviderFactory {
	return func(dae.Candidate, time.Duration) (decision.Provider, error) { return mock, nil }
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// TestPlanDAECounts proves the planned request counts and the over-budget refusal.
func TestPlanDAECounts(t *testing.T) {
	corpus := loadDAETestCorpus(t)
	auth := daeTestAuth(daeTestCandidates(), 5000, 1_000_000)

	cases := []struct {
		opt  daeOptions
		want int
	}{
		{daeOptions{split: "smoke"}, 360},               // 12 x 5 x 6
		{daeOptions{split: "heldout"}, 648},             // 36 x 3 x 6
		{daeOptions{split: "all"}, 1008},                // 360 + 648
		{daeOptions{split: "smoke", warmup: true}, 366}, // 360 + 6 warm-ups
		{daeOptions{split: "all", repeat: 1}, 288},      // 48 x 1 x 6
	}
	for _, c := range cases {
		plan, err := planDAE(auth, corpus, "hash", c.opt)
		if err != nil {
			t.Fatalf("%+v: %v", c.opt, err)
		}
		if plan.PlannedRequests != c.want {
			t.Fatalf("%+v: planned %d, want %d", c.opt, plan.PlannedRequests, c.want)
		}
	}

	small := daeTestAuth(daeTestCandidates(), 10, 1_000_000)
	if _, err := planDAE(small, corpus, "hash", daeOptions{split: "smoke"}); err == nil {
		t.Fatal("a plan above the remaining request budget must fail closed")
	}
}

// TestExecuteDAERepeatsAndArtifacts proves the repetition count, the first-attempt
// denominator, the cumulative accounting, and the persisted artifacts.
func TestExecuteDAERepeatsAndArtifacts(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cand := dae.Candidate{ID: "nimble:latest", Provider: "nimble", Endpoint: "http://x"}
	auth := daeTestAuth([]dae.Candidate{cand}, 1000, 1_000_000)
	mock := &daeMockProvider{name: "nimble", result: daeMockResult("AUTO_FIX", 10, 0)}
	out := t.TempDir()

	status, err := executeDAE(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: out, split: "smoke", repeat: 1, timeout: time.Second}, daeTestFactory(mock))
	if err != nil {
		t.Fatal(err)
	}
	if mock.calls != 12 {
		t.Fatalf("provider calls = %d, want 12", mock.calls)
	}
	if status.Budget.Current.Requests != 12 {
		t.Fatalf("current requests = %d, want 12", status.Budget.Current.Requests)
	}
	lines := countLines(t, filepath.Join(out, "attempts-smoke.jsonl"))
	if lines != 12 {
		t.Fatalf("attempt lines = %d, want 12", lines)
	}
	var summary daeSplitSummary
	data, err := os.ReadFile(filepath.Join(out, "summary-smoke.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &summary); err != nil {
		t.Fatal(err)
	}
	if len(summary.Summaries) != 1 {
		t.Fatalf("summaries = %d, want 1", len(summary.Summaries))
	}
	s := summary.Summaries[0]
	if s.Attempts != 12 || !s.Complete {
		t.Fatalf("summary attempts/complete = %d/%t", s.Attempts, s.Complete)
	}
	if s.FirstAttemptDenominator != 12 {
		t.Fatalf("first-attempt denominator = %d, want 12", s.FirstAttemptDenominator)
	}
}

// TestExecuteDAERequestBudgetPreDispatch proves the request cap is enforced
// before dispatch and that partial evidence survives.
func TestExecuteDAERequestBudgetPreDispatch(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cand := dae.Candidate{ID: "nimble:latest", Provider: "nimble", Endpoint: "http://x"}
	auth := daeTestAuth([]dae.Candidate{cand}, 2, 1_000_000)
	mock := &daeMockProvider{name: "nimble", result: daeMockResult("AUTO_FIX", 10, 0)}
	out := t.TempDir()

	status, err := executeDAE(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: out, split: "smoke", repeat: 5, timeout: time.Second}, daeTestFactory(mock))
	if err == nil {
		t.Fatal("expected a budget failure")
	}
	if mock.calls != 2 {
		t.Fatalf("provider calls = %d, want 2 (third refused pre-dispatch)", mock.calls)
	}
	if !status.BudgetError {
		t.Fatal("status must record the budget error")
	}
	// Two dispatched attempts plus the refused budget record are preserved.
	if got := countLines(t, filepath.Join(out, "attempts-smoke.jsonl")); got != 3 {
		t.Fatalf("attempt lines = %d, want 3", got)
	}
	var summary daeSplitSummary
	data, err := os.ReadFile(filepath.Join(out, "summary-smoke.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &summary); err != nil {
		t.Fatal(err)
	}
	if summary.Summaries[0].Complete {
		t.Fatal("a stopped run must be incomplete")
	}
}

// TestExecuteDAETokenFailClosed proves unreported usage refuses the next request.
func TestExecuteDAETokenFailClosed(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cand := dae.Candidate{ID: "nimble:latest", Provider: "nimble", Endpoint: "http://x"}
	auth := daeTestAuth([]dae.Candidate{cand}, 1000, 1_000_000)
	mock := &daeMockProvider{name: "nimble", result: daeMockResult("AUTO_FIX", 0, 0)}
	out := t.TempDir()

	status, err := executeDAE(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: out, split: "smoke", repeat: 5, timeout: time.Second}, daeTestFactory(mock))
	if err == nil {
		t.Fatal("unreported usage must fail closed")
	}
	if mock.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", mock.calls)
	}
	if !status.BudgetError {
		t.Fatal("status must record the budget error")
	}
}

// TestExecuteDAENoSubstitution proves the factory constructs exactly one
// provider per candidate and no fallback or substitute is used.
func TestExecuteDAENoSubstitution(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cands := []dae.Candidate{
		{ID: "clef-4bit", Provider: "clef", Endpoint: "http://x"},
		{ID: "pplx-decider-flash:latest", Provider: "nimble", Endpoint: "http://y"},
	}
	auth := daeTestAuth(cands, 1000, 1_000_000)
	mocks := map[string]*daeMockProvider{}
	factory := func(c dae.Candidate, _ time.Duration) (decision.Provider, error) {
		m := &daeMockProvider{name: c.Provider, result: daeMockResult("AUTO_FIX", 10, 0)}
		mocks[c.ID] = m
		return m, nil
	}
	out := t.TempDir()

	if _, err := executeDAE(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: out, split: "smoke", repeat: 1, timeout: time.Second}, factory); err != nil {
		t.Fatal(err)
	}
	if len(mocks) != len(cands) {
		t.Fatalf("factory called %d times, want %d (one per candidate)", len(mocks), len(cands))
	}
	for id, m := range mocks {
		if m.calls != 12 {
			t.Fatalf("candidate %s: %d calls, want 12", id, m.calls)
		}
	}
}

// TestExecuteDAEInvalidFailsClosed proves an invalid response is recorded and
// then fails closed on the next request.
func TestExecuteDAEInvalidFailsClosed(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cand := dae.Candidate{ID: "nimble:latest", Provider: "nimble", Endpoint: "http://x"}
	auth := daeTestAuth([]dae.Candidate{cand}, 1000, 1_000_000)
	mock := &daeMockProvider{name: "nimble", result: daeMockResult("NOT_A_CHOICE", 10, 0)}
	out := t.TempDir()

	status, err := executeDAE(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: out, split: "smoke", repeat: 5, timeout: time.Second}, daeTestFactory(mock))
	if err == nil {
		t.Fatal("an invalid response must fail closed")
	}
	if mock.calls != 1 {
		t.Fatalf("provider calls = %d, want 1", mock.calls)
	}
	if !status.BudgetError {
		t.Fatal("status must record the fail-closed stop")
	}
	recs := readAttempts(t, filepath.Join(out, "attempts-smoke.jsonl"))
	if len(recs) == 0 || recs[0].SchemaValid || recs[0].ErrorCategory != "malformed_response" {
		t.Fatalf("first record = %+v", recs)
	}
}

// TestDaeAttemptFromProbeUsageUnavailable proves missing usage is UNAVAILABLE,
// never zero, and that the selected probability is read from the map.
func TestDaeAttemptFromProbeUsageUnavailable(t *testing.T) {
	conf := 0.5
	res := dae.ProbeResult{
		SchemaValid:   true,
		Choice:        "AUTO_FIX",
		Confidence:    &conf,
		Probabilities: map[string]float64{"AUTO_FIX": 0.6, "BLOCK": 0.4},
		UsageReported: false,
	}
	sc := deceleval.Scenario{ID: "c", Expected: deceleval.Expected{Action: deceleval.AutoFix}}
	a := daeAttemptFromProbe(dae.Candidate{ID: "m", Provider: "nimble"}, sc, "smoke", 1, res)
	if a.InputTokens != nil || a.OutputTokens != nil || a.UsageReported {
		t.Fatalf("missing usage must be nil/false, got %+v", a)
	}
	if a.SelectedProbability == nil || *a.SelectedProbability != 0.6 {
		t.Fatalf("selected probability = %v, want 0.6", a.SelectedProbability)
	}
	if a.MaxProbability == nil || *a.MaxProbability != 0.6 {
		t.Fatalf("max probability = %v, want 0.6", a.MaxProbability)
	}
	if a.ProbabilitySum == nil || *a.ProbabilitySum < 0.999 || *a.ProbabilitySum > 1.001 {
		t.Fatalf("probability sum = %v, want 1.0", a.ProbabilitySum)
	}
}

// TestRequireDAESmokeSummaryGate covers the smoke-to-held-out gate.
func TestRequireDAESmokeSummaryGate(t *testing.T) {
	dir := t.TempDir()
	cands := []dae.Candidate{{ID: "a", Provider: "nimble", Endpoint: "x"}}

	if err := requireDAESmokeSummary(dir, cands); err == nil {
		t.Fatal("held-out must fail without a smoke summary")
	}
	write := func(complete bool) {
		summary := daeSplitSummary{Split: "smoke", Summaries: []deceleval.DAESummary{{
			Candidate: deceleval.DAECandidate{ID: "a"}, Complete: complete,
		}}}
		data, _ := json.Marshal(summary)
		if err := os.WriteFile(filepath.Join(dir, "summary-smoke.json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(false)
	if err := requireDAESmokeSummary(dir, cands); err == nil {
		t.Fatal("an incomplete smoke summary must not authorize held-out")
	}
	write(true)
	if err := requireDAESmokeSummary(dir, cands); err != nil {
		t.Fatalf("a complete smoke summary must pass: %v", err)
	}
	if err := requireDAESmokeSummary(dir, []dae.Candidate{{ID: "b"}}); err == nil {
		t.Fatal("a candidate missing from the smoke summary must block held-out")
	}
}

// TestRunDAEModeCorpusMismatchAndHeldoutGate proves the corpus hash is checked and
// held-out cannot start from the production entry point without the smoke gate.
func TestRunDAEModeCorpusMismatchAndHeldoutGate(t *testing.T) {
	root := t.TempDir()
	input := []byte("corpus")
	evidence := []byte("evidence")
	if err := os.WriteFile(filepath.Join(root, "input.json"), input, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "evidence.md"), evidence, 0o644); err != nil {
		t.Fatal(err)
	}
	auth := &dae.Authorization{
		Version:      dae.AuthorizationVersion,
		ID:           "DAE-TEST",
		AuthorizedBy: "test",
		Limits:       dae.Limits{Requests: 1000, TotalTokens: 1_000_000, MachineMinutes: 60, Concurrency: 1},
		Input:        "input.json",
		InputSHA256:  sha256Hex(input),
		Evidence:     []dae.Evidence{{Path: "evidence.md", SHA256: sha256Hex(evidence)}},
		Candidates:   []dae.Candidate{{ID: "a", Provider: "nimble", Endpoint: "x"}},
	}
	budgetPath := filepath.Join(root, "budget.json")
	data, _ := json.Marshal(auth)
	if err := os.WriteFile(budgetPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	corpus := loadDAETestCorpus(t)
	ctx := context.Background()

	if err := runDAEMode(ctx, root, corpus, "deadbeef", daeOptions{budgetPath: budgetPath, split: "smoke", dryRun: true}); err == nil {
		t.Fatal("a mismatched corpus must be refused")
	}
	if err := runDAEMode(ctx, root, corpus, sha256Hex(input), daeOptions{budgetPath: budgetPath, outDir: filepath.Join(root, "out"), split: "heldout"}); err == nil {
		t.Fatal("held-out must be refused without a completed smoke summary")
	}
}

// TestExecuteDAECumulativeAccounting proves historical DAE-001 consumption is
// combined with the current run across candidates.
func TestExecuteDAECumulativeAccounting(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cand := dae.Candidate{ID: "nimble:latest", Provider: "nimble", Endpoint: "http://x"}
	auth := daeTestAuth([]dae.Candidate{cand}, 19, 1_000_000)
	auth.Consumed = dae.Consumed{Requests: 7, InputTokens: 1660, OutputTokens: 0, MachineSeconds: 20.25}
	mock := &daeMockProvider{name: "nimble", result: daeMockResult("AUTO_FIX", 10, 0)}
	out := t.TempDir()

	status, err := executeDAE(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: out, split: "smoke", repeat: 1, timeout: time.Second}, daeTestFactory(mock))
	if err != nil {
		t.Fatal(err)
	}
	if status.Budget.Historical.Requests != 7 || status.Budget.Current.Requests != 12 || status.Budget.Combined.Requests != 19 {
		t.Fatalf("historical/current/combined = %d/%d/%d", status.Budget.Historical.Requests, status.Budget.Current.Requests, status.Budget.Combined.Requests)
	}
	if status.Budget.RemainingRequests != 0 {
		t.Fatalf("remaining = %d, want 0", status.Budget.RemainingRequests)
	}
}

// TestExecuteDAEIdenticalInputs proves every candidate receives byte-identical
// decision requests for the same case order.
func TestExecuteDAEIdenticalInputs(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cands := []dae.Candidate{
		{ID: "clef-4bit", Provider: "clef", Endpoint: "http://x"},
		{ID: "pplx-decider-flash:latest", Provider: "nimble", Endpoint: "http://y"},
	}
	auth := daeTestAuth(cands, 1000, 1_000_000)
	mocks := map[string]*daeMockProvider{}
	factory := func(c dae.Candidate, _ time.Duration) (decision.Provider, error) {
		m := &daeMockProvider{name: c.Provider, result: daeMockResult("AUTO_FIX", 10, 0)}
		mocks[c.ID] = m
		return m, nil
	}
	out := t.TempDir()
	if _, err := executeDAE(context.Background(), auth, corpus, "hash",
		daeOptions{outDir: out, split: "smoke", repeat: 1, timeout: time.Second}, factory); err != nil {
		t.Fatal(err)
	}
	a, b := mocks["clef-4bit"], mocks["pplx-decider-flash:latest"]
	if len(a.reqs) == 0 || len(a.reqs) != len(b.reqs) {
		t.Fatalf("request counts = %d/%d", len(a.reqs), len(b.reqs))
	}
	if !reflect.DeepEqual(a.reqs, b.reqs) {
		t.Fatal("candidates received different decision requests")
	}
}

// TestExecuteDAEContractSelection proves -contract selects the evaluation
// decision contract without changing DAE-002A/B behavior (default = frozen).
// Contract 1 sends ABCriteria; contract 2 sends the DAE-002C contract criteria;
// RUN-META records the version and hash actually used.
func TestExecuteDAEContractSelection(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus := loadDAETestCorpus(t)
	cands := []dae.Candidate{{ID: "clef-4bit", Provider: "clef", Endpoint: "http://x"}}
	v2 := deceleval.DAEContractV2()

	cases := []struct {
		contract int
		want     string
	}{
		{0, deceleval.ABCriteria}, // zero value normalizes to the frozen contract
		{1, deceleval.ABCriteria},
		{2, v2.Criteria},
	}
	for _, tc := range cases {
		auth := daeTestAuth(cands, 1000, 1_000_000)
		mock := &daeMockProvider{name: "clef", result: daeMockResult("AUTO_FIX", 10, 0)}
		out := t.TempDir()
		if _, err := executeDAE(context.Background(), auth, corpus, "hash",
			daeOptions{outDir: out, split: "smoke", repeat: 1, timeout: time.Second, contract: tc.contract},
			daeTestFactory(mock)); err != nil {
			t.Fatalf("contract %d: %v", tc.contract, err)
		}
		if len(mock.reqs) == 0 {
			t.Fatalf("contract %d: no requests dispatched", tc.contract)
		}
		for _, r := range mock.reqs {
			if got := r.Questions[0].Criteria; got != tc.want {
				t.Fatalf("contract %d: criteria mismatch (got %d bytes, want %d)", tc.contract, len(got), len(tc.want))
			}
		}
		data, err := os.ReadFile(filepath.Join(out, "RUN-META.json"))
		if err != nil {
			t.Fatal(err)
		}
		var meta map[string]any
		if err := json.Unmarshal(data, &meta); err != nil {
			t.Fatal(err)
		}
		wantVer := daeContractVersion(tc.contract)
		if got, _ := meta["contract_version"].(float64); int(got) != wantVer {
			t.Fatalf("contract %d: RUN-META version %v, want %d", tc.contract, meta["contract_version"], wantVer)
		}
		if got, _ := meta["contract_sha256"].(string); got != daeContractSHA256(tc.contract) {
			t.Fatalf("contract %d: RUN-META hash %q, want %q", tc.contract, got, daeContractSHA256(tc.contract))
		}
		if got, _ := meta["prompt_sha256"].(string); got != daeContractSHA256(tc.contract) {
			t.Fatalf("contract %d: RUN-META prompt_sha256 %q, want %q", tc.contract, got, daeContractSHA256(tc.contract))
		}
	}
}

func countLines(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			n++
		}
	}
	return n
}

func readAttempts(t *testing.T, path string) []deceleval.DAEAttempt {
	t.Helper()
	var byCandidate map[string][]deceleval.DAEAttempt = map[string][]deceleval.DAEAttempt{}
	if err := readDAEAttempts(path, byCandidate); err != nil {
		t.Fatal(err)
	}
	var out []deceleval.DAEAttempt
	for _, v := range byCandidate {
		out = append(out, v...)
	}
	return out
}
