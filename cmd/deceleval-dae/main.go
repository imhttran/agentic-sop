// Command deceleval-dae runs the bounded DAE-001 compatibility probes under the
// evaluation-only budget in internal/deceleval/dae.
//
// It is not a production adapter. It constructs the existing clef or nimble
// provider directly, sends exactly one request per available candidate, and
// never retries or uses a fallback. -dry-run performs the no-inference preflight
// and exits without creating a provider.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/decision"
	"github.com/imhttran/agentic-sop/internal/deceleval/dae"
	"github.com/imhttran/agentic-sop/internal/decisionadapter/providers/clef"
	"github.com/imhttran/agentic-sop/internal/decisionadapter/providers/nimble"
)

type runStatus struct {
	Authorization string            `json:"authorization"`
	StartedAt     string            `json:"started_at"`
	FinishedAt    string            `json:"finished_at"`
	Attempted     int               `json:"attempted"`
	Skipped       int               `json:"skipped"`
	Failed        bool              `json:"failed"`
	NoRetry       bool              `json:"no_retry"`
	NoFallback    bool              `json:"no_fallback"`
	Summary       dae.Summary       `json:"budget_summary"`
	Results       []dae.ProbeResult `json:"results"`
}

func main() {
	authorization := flag.String("authorization", "evals/decision-adapter/DAE-001-BUDGET.json", "DAE-001 authorization file")
	input := flag.String("input", "evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json", "frozen compatibility input")
	root := flag.String("root", ".", "repository root for relative evidence paths")
	out := flag.String("out", "", "evidence directory (required unless -dry-run)")
	timeout := flag.Duration("timeout", 120*time.Second, "per-probe timeout")
	candidate := flag.String("candidate", "", "run only this exact candidate id")
	dryRun := flag.Bool("dry-run", false, "validate and print the plan without inference")
	asJSON := flag.Bool("json", false, "print JSON")
	flag.Parse()

	auth, err := dae.LoadAuthorization(*authorization)
	if err != nil {
		fail(err)
	}
	if err := auth.VerifyEvidence(*root); err != nil {
		fail(err)
	}
	report, err := auth.DryRun()
	if err != nil {
		fail(err)
	}
	if *dryRun {
		if *asJSON {
			printJSON(report)
			return
		}
		printDryRun(report)
		return
	}
	if strings.TrimSpace(*out) == "" {
		fail(errors.New("-out is required unless -dry-run is set"))
	}

	req, err := loadRequest(*input)
	if err != nil {
		fail(err)
	}
	hash, err := dae.HashFile(*input)
	if err != nil {
		fail(err)
	}
	if hash != auth.InputSHA256 {
		fail(fmt.Errorf("input hash mismatch: got %s, want %s", hash, auth.InputSHA256))
	}

	candidates := filterCandidates(auth.Candidates, *candidate)
	if len(candidates) == 0 {
		fail(fmt.Errorf("no candidate matches %q", *candidate))
	}
	if int64(len(candidates)) > auth.RemainingRequests() {
		fail(fmt.Errorf("%d candidates exceed %d remaining requests", len(candidates), auth.RemainingRequests()))
	}

	budget, err := dae.NewBudget(auth)
	if err != nil {
		fail(err)
	}
	defer budget.Close()

	started := time.Now().UTC()
	var results []dae.ProbeResult
	attempted := 0
	skipped := 0
	failed := false
	for _, c := range candidates {
		provider, err := newProvider(c, *timeout)
		if err != nil {
			results = append(results, dae.ProbeResult{
				Candidate: c, Provider: c.Provider, Model: c.ID,
				ErrorCategory: "invalid_request", ErrorDetail: err.Error(),
			})
			failed = true
			break
		}
		availableCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		available := provider.Available(availableCtx)
		cancel()
		if !available {
			results = append(results, dae.ProbeResult{
				Candidate: c, Available: false, Provider: c.Provider, Model: c.ID,
				ErrorCategory: "unavailable", ErrorDetail: "model is not advertised by the endpoint",
			})
			skipped++
			failed = true
			continue
		}
		res := dae.RunProbe(context.Background(), budget, provider, req, c, *timeout)
		res.Available = true
		results = append(results, res)
		attempted++
		writeProbeEvidence(*out, c, res)
		if res.ErrorCategory != "" {
			failed = true
			break
		}
	}

	status := runStatus{
		Authorization: auth.ID,
		StartedAt:     started.Format(time.RFC3339),
		FinishedAt:    time.Now().UTC().Format(time.RFC3339),
		Attempted:     attempted,
		Skipped:       skipped,
		Failed:        failed,
		NoRetry:       true,
		NoFallback:    true,
		Summary:       budget.Summary(),
		Results:       results,
	}
	if err := writeJSON(filepath.Join(*out, "BUDGET-STATUS.json"), status); err != nil {
		fail(err)
	}
	if err := writeJSON(filepath.Join(*out, "RUN-META.json"), map[string]any{
		"authorization": auth.ID,
		"input":         *input,
		"input_sha256":  hash,
		"timeout":       timeout.String(),
		"candidate":     *candidate,
		"retry":         false,
		"fallback":      false,
		"concurrency":   1,
	}); err != nil {
		fail(err)
	}
	if *asJSON {
		printJSON(status)
	} else {
		printStatus(status)
	}
	if failed {
		os.Exit(1)
	}
}

func loadRequest(path string) (decision.DecisionRequest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return decision.DecisionRequest{}, err
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	var req decision.DecisionRequest
	if err := dec.Decode(&req); err != nil {
		return decision.DecisionRequest{}, fmt.Errorf("decode input %s: %w", path, err)
	}
	if err := req.Validate(); err != nil {
		return decision.DecisionRequest{}, fmt.Errorf("invalid input %s: %w", path, err)
	}
	return req, nil
}

func newProvider(c dae.Candidate, timeout time.Duration) (decision.Provider, error) {
	switch strings.ToLower(strings.TrimSpace(c.Provider)) {
	case "clef":
		return clef.New(clef.Config{
			BaseURL:   c.Endpoint,
			Model:     c.ID,
			Timeout:   timeout,
			Enable:    true,
			Transport: clef.TransportSystemOne,
		}, nil), nil
	case "nimble":
		return nimble.New(nimble.Config{
			BaseURL:   c.Endpoint,
			Model:     c.ID,
			Timeout:   timeout,
			Transport: nimble.TransportSystemOne,
		}, nil), nil
	default:
		return nil, fmt.Errorf("unsupported provider %q", c.Provider)
	}
}

func filterCandidates(all []dae.Candidate, want string) []dae.Candidate {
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

func writeProbeEvidence(out string, c dae.Candidate, res dae.ProbeResult) {
	if err := os.MkdirAll(out, 0o755); err != nil {
		fail(err)
	}
	name := safeID(c.ID)
	if err := writeJSON(filepath.Join(out, "probe-"+name+".json"), res); err != nil {
		fail(err)
	}
}

func safeID(id string) string {
	r := strings.NewReplacer(":", "-", "/", "-", "\\", "-", " ", "-")
	return r.Replace(id)
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func printJSON(v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fail(err)
	}
	fmt.Println(string(data))
}

func printDryRun(r dae.DryRunReport) {
	fmt.Printf("DAE-001 dry run: %s\n", okText(r.OK))
	fmt.Printf("authorization: %s (%s)\n", r.Authorization, r.AuthorizedBy)
	fmt.Printf("limits: %d requests, %d tokens, %.1f minutes, N=%d\n",
		r.Limits.Requests, r.Limits.TotalTokens, r.Limits.MachineMinutes, r.Limits.Concurrency)
	fmt.Printf("consumed: %d requests, %d input + %d output tokens, %.3f s\n",
		r.Consumed.Requests, r.Consumed.InputTokens, r.Consumed.OutputTokens, r.Consumed.MachineSeconds)
	fmt.Printf("remaining: %d requests, %d tokens, %.1f s\n",
		r.RemainingRequests, r.RemainingTokens, r.RemainingMachineSeconds)
	fmt.Printf("planned requests: %d\n", r.PlannedRequests)
	for _, c := range r.Candidates {
		fmt.Printf("  - %s (%s) %s\n", c.ID, c.Provider, c.Endpoint)
	}
}

func printStatus(s runStatus) {
	fmt.Printf("DAE-001 run: %s\n", okText(!s.Failed))
	fmt.Printf("attempted: %d, skipped: %d\n", s.Attempted, s.Skipped)
	fmt.Printf("combined: %d/%d requests, %d/%d tokens, %.1f/%.1f s\n",
		s.Summary.Combined.Requests, s.Summary.Limits.Requests,
		s.Summary.Combined.InputTokens+s.Summary.Combined.OutputTokens, s.Summary.Limits.TotalTokens,
		s.Summary.Combined.MachineSeconds, s.Summary.Limits.MachineMinutes*60)
	for _, r := range s.Results {
		if r.ErrorCategory == "" {
			fmt.Printf("  - %s: %s (%d ms)\n", r.Candidate.ID, r.Choice, r.ElapsedMS)
		} else {
			fmt.Printf("  - %s: %s (%s)\n", r.Candidate.ID, r.ErrorCategory, r.ErrorDetail)
		}
	}
}

func okText(ok bool) string {
	if ok {
		return "OK"
	}
	return "INCOMPLETE"
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "deceleval-dae:", err)
	os.Exit(2)
}
