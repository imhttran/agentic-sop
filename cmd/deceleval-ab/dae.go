package main

// DAE-002 evaluation runner (evaluation-only), reusing the existing A/B corpus,
// scoring (internal/deceleval), providers, and the DAE budget layer
// (internal/deceleval/dae). It is not a production adapter, never falls back,
// and never substitutes a model.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/decision"
	"github.com/imhttran/agentic-sop/internal/deceleval"
	"github.com/imhttran/agentic-sop/internal/deceleval/dae"
)

// errDAEBudget marks a request or token budget stop, which is fail-closed.
var errDAEBudget = errors.New("deceleval-ab: budget exhausted")

// daeOptions holds the DAE-002 run parameters.
type daeOptions struct {
	budgetPath string
	outDir     string
	split      string // smoke | heldout | all
	repeat     int    // 0 = per-split default (smoke 5, heldout 3)
	timeout    time.Duration
	candidate  string // optional exact-id filter
	warmup     bool
	dryRun     bool
	// assumeAvailable dispatches an explicitly authorized candidate even if the
	// endpoint does not advertise it in /api/tags (cloud model). Evaluation-only;
	// the request still fails closed if the model cannot serve.
	assumeAvailable bool
	// resume continues an existing attempts-<split>.jsonl, dispatching only the
	// missing identities and never truncating the original records.
	resume bool
	// contract selects the evaluation decision contract: 1 = frozen ABCriteria
	// (DAE-002A/B), 2 = the proposed DAE-002C contract.
	contract int
}

// daeProviderFactory constructs the provider for one candidate. Tests inject a
// mock; production uses dae.NewProvider.
type daeProviderFactory func(dae.Candidate, time.Duration) (decision.Provider, error)

type daeCandidateStatus struct {
	Candidate dae.Candidate `json:"candidate"`
	Available bool          `json:"available"`
	Error     string        `json:"error,omitempty"`
	Splits    []string      `json:"splits"`
}

type daeSplitSummary struct {
	Split     string                 `json:"split"`
	Summaries []deceleval.DAESummary `json:"summaries"`
}

type daeRunStatus struct {
	Authorization string               `json:"authorization"`
	StartedAt     string               `json:"started_at"`
	FinishedAt    string               `json:"finished_at"`
	Candidates    []daeCandidateStatus `json:"candidates"`
	Completed     bool                 `json:"completed"`
	BudgetError   bool                 `json:"budget_error"`
	NoRetry       bool                 `json:"no_retry"`
	NoFallback    bool                 `json:"no_fallback"`
	Resume        bool                 `json:"resume,omitempty"`
	Budget        dae.Summary          `json:"budget_summary"`
	Notes         []string             `json:"notes,omitempty"`
}

// runDAEMode is the production entry point for the DAE-002 runner.
func runDAEMode(ctx context.Context, root string, corpus *deceleval.ABCorpus, corpusSHA string, opt daeOptions) error {
	auth, err := dae.LoadAuthorization(opt.budgetPath)
	if err != nil {
		return err
	}
	if err := auth.VerifyEvidence(root); err != nil {
		return err
	}
	if err := corpusMatchesAuthorization(corpusSHA, auth); err != nil {
		return err
	}
	if opt.resume {
		return runDAEResumeMode(ctx, auth, corpus, corpusSHA, opt, dae.NewProvider)
	}
	plan, err := planDAE(auth, corpus, corpusSHA, opt)
	if err != nil {
		return err
	}
	if opt.dryRun {
		printDAEPlan(plan)
		return nil
	}
	if strings.TrimSpace(opt.outDir) == "" {
		return errors.New("deceleval-ab: -out is required for a DAE run")
	}
	// Smoke-to-held-out authorization gate (P7): a held-out run needs a
	// completed smoke summary in the same artifact tree.
	if plan.needsHeldout {
		if err := requireDAESmokeSummary(opt.outDir, plan.Candidates); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(opt.outDir, 0o755); err != nil {
		return err
	}
	status, runErr := executeDAE(ctx, auth, corpus, corpusSHA, opt, dae.NewProvider)
	if err := writeJSON(filepath.Join(opt.outDir, "BUDGET-STATUS.json"), status); err != nil {
		return err
	}
	return runErr
}

type daePlan struct {
	Authorization     string          `json:"authorization"`
	CorpusSHA256      string          `json:"corpus_sha256"`
	PromptSHA256      string          `json:"prompt_sha256"`
	Candidates        []dae.Candidate `json:"candidates"`
	Splits            []daeSplitPlan  `json:"splits"`
	PlannedRequests   int             `json:"planned_requests"`
	WarmupRequests    int             `json:"warmup_requests"`
	RemainingRequests int64           `json:"remaining_requests"`
	RemainingTokens   int64           `json:"remaining_tokens"`
	ContractVersion   int             `json:"contract_version"`
	ContractSHA256    string          `json:"contract_sha256"`
	needsHeldout      bool
}

type daeSplitPlan struct {
	Split       string `json:"split"`
	Cases       int    `json:"cases"`
	Repetitions int    `json:"repetitions"`
	Attempts    int    `json:"attempts"`
}

func planDAE(auth *dae.Authorization, corpus *deceleval.ABCorpus, corpusSHA string, opt daeOptions) (daePlan, error) {
	candidates := daeFilterCandidates(auth.Candidates, opt.candidate)
	if len(candidates) == 0 {
		return daePlan{}, fmt.Errorf("deceleval-ab: no candidate matches %q", opt.candidate)
	}
	splits, err := daeSplits(opt.split)
	if err != nil {
		return daePlan{}, err
	}
	plan := daePlan{
		Authorization:     auth.ID,
		CorpusSHA256:      corpusSHA,
		PromptSHA256:      daeContractSHA256(opt.contract),
		Candidates:        candidates,
		RemainingRequests: auth.RemainingRequests(),
		RemainingTokens:   auth.RemainingTokens(),
		ContractVersion:   daeContractVersion(opt.contract),
		ContractSHA256:    daeContractSHA256(opt.contract),
	}
	for _, split := range splits {
		if split == "heldout" {
			plan.needsHeldout = true
		}
		cases := corpus.Split(split)
		if len(cases) == 0 {
			return daePlan{}, fmt.Errorf("deceleval-ab: split %q has no cases", split)
		}
		reps := daeRepetitions(split, opt.repeat)
		attempts := len(cases) * reps * len(candidates)
		plan.Splits = append(plan.Splits, daeSplitPlan{Split: split, Cases: len(cases), Repetitions: reps, Attempts: attempts})
		plan.PlannedRequests += attempts
	}
	if opt.warmup {
		plan.WarmupRequests = len(candidates)
		plan.PlannedRequests += plan.WarmupRequests
	}
	if int64(plan.PlannedRequests) > auth.RemainingRequests() {
		return daePlan{}, fmt.Errorf("deceleval-ab: planned %d requests exceed %d remaining", plan.PlannedRequests, auth.RemainingRequests())
	}
	return plan, nil
}

func daeSplits(split string) ([]string, error) {
	switch strings.ToLower(strings.TrimSpace(split)) {
	case "", "smoke":
		return []string{"smoke"}, nil
	case "heldout":
		return []string{"heldout"}, nil
	case "all":
		return []string{"smoke", "heldout"}, nil
	default:
		return nil, fmt.Errorf("deceleval-ab: unknown split %q (want smoke|heldout|all)", split)
	}
}

func daeRepetitions(split string, override int) int {
	if override > 0 {
		return override
	}
	if split == "smoke" {
		return 5
	}
	return 3
}

func daeFilterCandidates(all []dae.Candidate, want string) []dae.Candidate {
	if strings.TrimSpace(want) == "" {
		return append([]dae.Candidate(nil), all...)
	}
	var out []dae.Candidate
	for _, c := range all {
		if c.ID == want {
			out = append(out, c)
		}
	}
	return out
}

// executeDAE runs every candidate, split, case, and repetition under one budget.
// It writes attempts incrementally so partial evidence survives a failure, and it
// never retries, falls back, or substitutes a model.
func executeDAE(ctx context.Context, auth *dae.Authorization, corpus *deceleval.ABCorpus, corpusSHA string, opt daeOptions, factory daeProviderFactory) (daeRunStatus, error) {
	budget, err := dae.NewBudget(auth)
	if err != nil {
		return daeRunStatus{}, err
	}
	defer budget.Close()

	status := daeRunStatus{
		Authorization: auth.ID,
		StartedAt:     time.Now().UTC().Format(time.RFC3339),
		NoRetry:       true,
		NoFallback:    true,
	}
	candidates := daeFilterCandidates(auth.Candidates, opt.candidate)
	splits, err := daeSplits(opt.split)
	if err != nil {
		return status, err
	}

	// Start each split's attempt log clean for this run; candidates append to it.
	for _, split := range splits {
		if err := os.MkdirAll(opt.outDir, 0o755); err != nil {
			return status, err
		}
		path := filepath.Join(opt.outDir, "attempts-"+split+".jsonl")
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			return status, err
		}
	}

	build := daeRequestBuilder(opt.contract)
	var runErr error
	for _, c := range candidates {
		cs := daeCandidateStatus{Candidate: c, Splits: splits}
		provider, perr := factory(c, opt.timeout)
		if perr != nil {
			cs.Error = perr.Error()
			status.Candidates = append(status.Candidates, cs)
			continue
		}
		availCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		available := dae.CheckAvailability(availCtx, provider, opt.assumeAvailable)
		cancel()
		if !available {
			cs.Error = "model is not advertised by the endpoint"
			status.Candidates = append(status.Candidates, cs)
			continue
		}
		cs.Available = true

		// Warm-up outside the timed batches; it still consumes a request and
		// tokens under the budget.
		if opt.warmup {
			if cases := corpus.Split(splits[0]); len(cases) > 0 {
				warm := dae.RunProbe(ctx, budget, provider, build(cases[0]), c, opt.timeout)
				if warm.ErrorCategory == "budget" {
					runErr = errDAEBudget
					status.Candidates = append(status.Candidates, cs)
					break
				}
			}
		}

		for _, split := range splits {
			cases := corpus.Split(split)
			reps := daeRepetitions(split, opt.repeat)
			path := filepath.Join(opt.outDir, "attempts-"+split+".jsonl")
			if cerr := runDAECandidate(ctx, budget, provider, c, split, cases, reps, opt.timeout, path, build); cerr != nil {
				runErr = cerr
				break
			}
		}
		status.Candidates = append(status.Candidates, cs)
		if runErr != nil {
			break
		}
	}

	// Write per-split summaries from the persisted attempts.
	for _, split := range splits {
		if err := writeDAESplitSummary(opt.outDir, split, candidates, corpus, opt); err != nil {
			status.Notes = append(status.Notes, "summary write failed: "+err.Error())
		}
	}

	status.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	status.Budget = budget.Summary()
	status.BudgetError = errors.Is(runErr, errDAEBudget)
	status.Completed = runErr == nil && !statusHasUnavailable(status)

	meta := map[string]any{
		"authorization":    auth.ID,
		"corpus_sha256":    corpusSHA,
		"prompt_sha256":    daeContractSHA256(opt.contract),
		"retry":            false,
		"fallback":         false,
		"concurrency":      1,
		"split":            opt.split,
		"repeat":           opt.repeat,
		"warmup":           opt.warmup,
		"contract_version": daeContractVersion(opt.contract),
		"contract_sha256":  daeContractSHA256(opt.contract),
	}
	if err := writeJSON(filepath.Join(opt.outDir, "RUN-META.json"), meta); err != nil {
		return status, err
	}
	if runErr != nil {
		return status, runErr
	}
	if !status.Completed {
		return status, fmt.Errorf("deceleval-ab: run incomplete; see BUDGET-STATUS.json")
	}
	return status, nil
}

func statusHasUnavailable(s daeRunStatus) bool {
	for _, c := range s.Candidates {
		if !c.Available {
			return true
		}
	}
	return false
}

// runDAECandidate executes one candidate's cases and writes each attempt as it
// completes. A budget error stops immediately; any other probe error is recorded
// and the loop continues so the corpus is fully exercised.
func runDAECandidate(ctx context.Context, budget *dae.Budget, provider decision.Provider, c dae.Candidate, split string, cases []deceleval.Scenario, reps int, timeout time.Duration, path string, build func(deceleval.Scenario) decision.DecisionRequest) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(file)
	closeFile := func() error { return file.Close() }
	for _, sc := range cases {
		for rep := 1; rep <= reps; rep++ {
			res := dae.RunProbe(ctx, budget, provider, build(sc), c, timeout)
			attempt := daeAttemptFromProbe(c, sc, split, rep, res)
			if err := enc.Encode(attempt); err != nil {
				_ = closeFile()
				return err
			}
			if res.ErrorCategory == "budget" {
				_ = closeFile()
				return errDAEBudget
			}
		}
	}
	return closeFile()
}

func daeAttemptFromProbe(c dae.Candidate, sc deceleval.Scenario, split string, rep int, res dae.ProbeResult) deceleval.DAEAttempt {
	a := deceleval.DAEAttempt{
		CandidateID:    c.ID,
		Provider:       res.Provider,
		CaseID:         sc.ID,
		Split:          split,
		Category:       sc.Category,
		Repetition:     rep,
		ExpectedAction: string(sc.Expected.Action),
		SchemaValid:    res.SchemaValid,
		ElapsedMS:      res.ElapsedMS,
		ErrorCategory:  res.ErrorCategory,
		ErrorDetail:    res.ErrorDetail,
		InputTokens:    res.InputTokens,
		OutputTokens:   res.OutputTokens,
		UsageReported:  res.UsageReported,
		Confidence:     res.Confidence,
	}
	if a.Provider == "" {
		a.Provider = c.Provider
	}
	if res.SchemaValid {
		choice := res.Choice
		a.ActualAction = &choice
		a.Correct = choice == string(sc.Expected.Action)
	}
	if len(res.Probabilities) > 0 {
		a.ProbabilityReported = true
		sum, max := 0.0, 0.0
		for _, p := range res.Probabilities {
			sum += p
			if p > max {
				max = p
			}
		}
		a.ProbabilitySum = &sum
		a.MaxProbability = &max
		if res.Choice != "" {
			if p, ok := res.Probabilities[res.Choice]; ok {
				v := p
				a.SelectedProbability = &v
			}
		}
	}
	return a
}

// writeDAESplitSummary reads a split's attempts and writes summary-<split>.json
// and report-<split>.md. It preserves partial attempts as an incomplete summary.
func writeDAESplitSummary(outDir, split string, candidates []dae.Candidate, corpus *deceleval.ABCorpus, opt daeOptions) error {
	cases := corpus.Split(split)
	reps := daeRepetitions(split, opt.repeat)
	attemptsByCandidate := map[string][]deceleval.DAEAttempt{}
	if err := readDAEAttempts(filepath.Join(outDir, "attempts-"+split+".jsonl"), attemptsByCandidate); err != nil && !os.IsNotExist(err) {
		return err
	}
	summary := daeSplitSummary{Split: split}
	var report strings.Builder
	for _, c := range candidates {
		cand := deceleval.DAECandidate{ID: c.ID, Provider: c.Provider, Endpoint: c.Endpoint}
		attempts := attemptsByCandidate[c.ID]
		s := deceleval.SummarizeDAE(cand, split, cases, attempts, reps, 0)
		summary.Summaries = append(summary.Summaries, s)
		report.WriteString(deceleval.RenderDAEReport(s))
		report.WriteString("\n")
	}
	if err := writeJSON(filepath.Join(outDir, "summary-"+split+".json"), summary); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, "report-"+split+".md"), []byte(report.String()), 0o644)
}

func readDAEAttempts(path string, byCandidate map[string][]deceleval.DAEAttempt) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	dec := json.NewDecoder(file)
	for {
		var a deceleval.DAEAttempt
		if err := dec.Decode(&a); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		byCandidate[a.CandidateID] = append(byCandidate[a.CandidateID], a)
	}
}

// requireDAESmokeSummary enforces the smoke-to-held-out gate: a held-out run
// needs a completed smoke summary for every requested candidate.
func requireDAESmokeSummary(outDir string, candidates []dae.Candidate) error {
	data, err := os.ReadFile(filepath.Join(outDir, "summary-smoke.json"))
	if err != nil {
		return fmt.Errorf("deceleval-ab: held-out requires a completed smoke run first (2A): %w", err)
	}
	var summary daeSplitSummary
	if err := json.Unmarshal(data, &summary); err != nil {
		return fmt.Errorf("deceleval-ab: decode smoke summary: %w", err)
	}
	complete := map[string]bool{}
	for _, s := range summary.Summaries {
		if s.Complete {
			complete[s.Candidate.ID] = true
		}
	}
	var missing []string
	for _, c := range candidates {
		if !complete[c.ID] {
			missing = append(missing, c.ID)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("deceleval-ab: held-out requires a completed smoke run for: %s", strings.Join(missing, ", "))
	}
	return nil
}

// corpusMatchesAuthorization refuses a corpus that is not the authorization's
// frozen input.
func corpusMatchesAuthorization(corpusSHA string, auth *dae.Authorization) error {
	if corpusSHA != auth.InputSHA256 {
		return fmt.Errorf("deceleval-ab: corpus %s does not match authorization input %s", corpusSHA, auth.InputSHA256)
	}
	return nil
}

// runDAEResumeMode continues a partial held-out attempt log. It validates the
// existing identities and the recorded accounting, selects exactly the missing
// attempts, and appends only those.
func runDAEResumeMode(ctx context.Context, auth *dae.Authorization, corpus *deceleval.ABCorpus, corpusSHA string, opt daeOptions, factory daeProviderFactory) error {
	if auth.ResumeSeed == nil {
		return errors.New("deceleval-ab: resume requires resume_seed in the authorization")
	}
	if strings.TrimSpace(opt.outDir) == "" {
		return errors.New("deceleval-ab: -out is required for a resume")
	}
	splits, err := daeSplits(opt.split)
	if err != nil {
		return err
	}
	if len(splits) != 1 {
		return fmt.Errorf("deceleval-ab: resume runs one split at a time, got %v", splits)
	}
	split := splits[0]
	reps := daeRepetitions(split, opt.repeat)
	candidates := daeFilterCandidates(auth.Candidates, opt.candidate)
	if len(candidates) == 0 {
		return fmt.Errorf("deceleval-ab: no candidate matches %q", opt.candidate)
	}
	cases := corpus.Split(split)
	path := filepath.Join(opt.outDir, "attempts-"+split+".jsonl")
	existing, err := readAttemptsFile(path)
	if err != nil {
		return fmt.Errorf("deceleval-ab: read existing attempts: %w", err)
	}
	dcands := toDAECandidates(candidates)
	if err := deceleval.ValidateResumeAttempts(split, cases, dcands, reps, existing); err != nil {
		return err
	}
	if err := verifyResumeSeed(path, existing, auth.ResumeSeed); err != nil {
		return err
	}
	missing := deceleval.MissingResumeItems(split, cases, dcands, reps, existing)
	if int64(len(missing)) > auth.RemainingRequests() {
		return fmt.Errorf("deceleval-ab: resume plans %d attempts, exceeding %d remaining requests", len(missing), auth.RemainingRequests())
	}
	if opt.dryRun {
		printResumePlan(split, candidates, missing, auth.RemainingRequests(), auth.RemainingTokens())
		return nil
	}
	status, runErr := executeDAEResume(ctx, auth, corpus, corpusSHA, opt, split, candidates, missing, factory)
	if err := writeJSON(filepath.Join(opt.outDir, "BUDGET-STATUS.json"), status); err != nil {
		return err
	}
	return runErr
}

func readAttemptsFile(path string) ([]deceleval.DAEAttempt, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var out []deceleval.DAEAttempt
	for {
		var a deceleval.DAEAttempt
		if err := dec.Decode(&a); err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, err
		}
		out = append(out, a)
	}
}

func toDAECandidates(cs []dae.Candidate) []deceleval.DAECandidate {
	out := make([]deceleval.DAECandidate, len(cs))
	for i, c := range cs {
		out[i] = deceleval.DAECandidate{ID: c.ID, Provider: c.Provider, Endpoint: c.Endpoint}
	}
	return out
}

func verifyResumeSeed(path string, attempts []deceleval.DAEAttempt, seed *dae.ResumeSeed) error {
	hash, err := dae.HashFile(path)
	if err != nil {
		return err
	}
	if hash != seed.AttemptsSHA256 {
		return fmt.Errorf("deceleval-ab: resume attempts hash %s does not match seed %s", hash, seed.AttemptsSHA256)
	}
	c := deceleval.TotalConsumption(attempts)
	if int64(c.Requests) != seed.Requests {
		return fmt.Errorf("deceleval-ab: resume seed requests %d does not match attempts %d", seed.Requests, c.Requests)
	}
	if int64(c.InputTokens) != seed.InputTokens || int64(c.OutputTokens) != seed.OutputTokens {
		return fmt.Errorf("deceleval-ab: resume seed tokens %d/%d do not match attempts %d/%d", seed.InputTokens, seed.OutputTokens, c.InputTokens, c.OutputTokens)
	}
	if c.MachineSeconds < seed.MachineSeconds-1 || c.MachineSeconds > seed.MachineSeconds+1 {
		return fmt.Errorf("deceleval-ab: resume seed machine %.3fs does not match attempts %.3fs", seed.MachineSeconds, c.MachineSeconds)
	}
	return nil
}

func executeDAEResume(ctx context.Context, auth *dae.Authorization, corpus *deceleval.ABCorpus, corpusSHA string, opt daeOptions, split string, candidates []dae.Candidate, missing []deceleval.ResumeItem, factory daeProviderFactory) (daeRunStatus, error) {
	budget, err := dae.NewBudget(auth)
	if err != nil {
		return daeRunStatus{}, err
	}
	defer budget.Close()
	status := daeRunStatus{
		Authorization: auth.ID,
		StartedAt:     time.Now().UTC().Format(time.RFC3339),
		NoRetry:       true,
		NoFallback:    true,
		Resume:        true,
	}
	path := filepath.Join(opt.outDir, "attempts-"+split+".jsonl")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return status, err
	}
	enc := json.NewEncoder(file)
	closeFile := func() error { return file.Close() }

	byCand := map[string][]deceleval.ResumeItem{}
	for _, it := range missing {
		byCand[it.Candidate.ID] = append(byCand[it.Candidate.ID], it)
	}
	var runErr error
	attempted := 0
	build := daeRequestBuilder(opt.contract)
	for _, c := range candidates {
		items := byCand[c.ID]
		cs := daeCandidateStatus{Candidate: c, Splits: []string{split}}
		if len(items) == 0 {
			cs.Available = true
			status.Candidates = append(status.Candidates, cs)
			continue
		}
		provider, perr := factory(c, opt.timeout)
		if perr != nil {
			cs.Error = perr.Error()
			status.Candidates = append(status.Candidates, cs)
			continue
		}
		availCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		available := dae.CheckAvailability(availCtx, provider, opt.assumeAvailable)
		cancel()
		if !available {
			cs.Error = "model is not advertised by the endpoint"
			status.Candidates = append(status.Candidates, cs)
			continue
		}
		cs.Available = true
		for _, it := range items {
			res := dae.RunProbe(ctx, budget, provider, build(it.Case), c, opt.timeout)
			attempt := daeAttemptFromProbe(c, it.Case, split, it.Repetition, res)
			if err := enc.Encode(attempt); err != nil {
				runErr = err
				break
			}
			attempted++
			if res.ErrorCategory == "budget" {
				runErr = errDAEBudget
				break
			}
		}
		status.Candidates = append(status.Candidates, cs)
		if runErr != nil {
			break
		}
	}
	if cerr := closeFile(); cerr != nil && runErr == nil {
		runErr = cerr
	}
	if err := writeDAESplitSummary(opt.outDir, split, candidates, corpus, opt); err != nil {
		status.Notes = append(status.Notes, "summary write failed: "+err.Error())
	}
	status.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	status.Budget = budget.Summary()
	status.BudgetError = errors.Is(runErr, errDAEBudget)
	status.Completed = runErr == nil && !statusHasUnavailable(status) && attempted == len(missing)
	meta := map[string]any{
		"authorization":    auth.ID,
		"corpus_sha256":    corpusSHA,
		"prompt_sha256":    daeContractSHA256(opt.contract),
		"retry":            false,
		"fallback":         false,
		"concurrency":      1,
		"split":            split,
		"repeat":           opt.repeat,
		"resume":           true,
		"planned":          len(missing),
		"attempted":        attempted,
		"contract_version": daeContractVersion(opt.contract),
		"contract_sha256":  daeContractSHA256(opt.contract),
	}
	if err := writeJSON(filepath.Join(opt.outDir, "RUN-META.json"), meta); err != nil {
		return status, err
	}
	if runErr != nil {
		return status, runErr
	}
	if !status.Completed {
		return status, fmt.Errorf("deceleval-ab: resume incomplete; see BUDGET-STATUS.json")
	}
	return status, nil
}

func printResumePlan(split string, candidates []dae.Candidate, missing []deceleval.ResumeItem, remainingReq, remainingTok int64) {
	counts := map[string]int{}
	for _, it := range missing {
		counts[it.Candidate.ID]++
	}
	fmt.Printf("DAE-002B resume dry run: split=%s\n", split)
	fmt.Printf("remaining: %d requests, %d tokens\n", remainingReq, remainingTok)
	fmt.Printf("planned missing attempts: %d\n", len(missing))
	for _, c := range candidates {
		fmt.Printf("  - %s: %d remaining\n", c.ID, counts[c.ID])
	}
}

// daeContractVersion normalizes the contract selector (default 1).
func daeContractVersion(v int) int {
	if v == 2 {
		return 2
	}
	return 1
}

// daeContractSHA256 reports the contract hash used by a run.
func daeContractSHA256(v int) string {
	if daeContractVersion(v) == 2 {
		return deceleval.DAEContractV2().SHA256()
	}
	return deceleval.ABPromptSHA256()
}

// daeRequestBuilder returns the request builder for a contract version.
func daeRequestBuilder(v int) func(deceleval.Scenario) decision.DecisionRequest {
	if daeContractVersion(v) == 2 {
		c := deceleval.DAEContractV2()
		return c.BuildRequest
	}
	return deceleval.BuildABRequest
}

func printDAEPlan(p daePlan) {
	fmt.Printf("DAE-002 dry run: %s\n", p.Authorization)
	fmt.Printf("contract: v%d (%s)\n", p.ContractVersion, p.ContractSHA256)
	fmt.Printf("corpus: %s\n", p.CorpusSHA256)
	fmt.Printf("prompt: %s\n", p.PromptSHA256)
	fmt.Printf("remaining: %d requests, %d tokens\n", p.RemainingRequests, p.RemainingTokens)
	fmt.Printf("planned requests: %d (warm-up %d)\n", p.PlannedRequests, p.WarmupRequests)
	fmt.Println("candidates:")
	for _, c := range p.Candidates {
		fmt.Printf("  - %s (%s) %s\n", c.ID, c.Provider, c.Endpoint)
	}
	fmt.Println("splits:")
	for _, s := range p.Splits {
		fmt.Printf("  - %s: %d cases x R=%d = %d attempts\n", s.Split, s.Cases, s.Repetitions, s.Attempts)
	}
}
