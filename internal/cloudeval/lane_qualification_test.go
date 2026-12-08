package cloudeval

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/perf"
)

// The Lane A qualification exercises the REAL child SOP binary against a real
// materialized fixture and a deterministic mock provider. It is deliberately not a
// second harness: it drives the same ExecLifecycle and Runner the campaign uses, so
// a successful run here is evidence the execution path itself is sound.

var (
	sopBinaryOnce sync.Once
	sopBinaryPath string
	sopBinaryErr  error
)

// builtSOP builds the SOP binary from this checkout, which is the same source
// revision as the harness under test.
func builtSOP(t *testing.T) string {
	t.Helper()
	sopBinaryOnce.Do(func() {
		root, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			sopBinaryErr = err
			return
		}
		dir, err := os.MkdirTemp("", "cloudeval-sop")
		if err != nil {
			sopBinaryErr = err
			return
		}
		sopBinaryPath = filepath.Join(dir, "sop")
		cmd := exec.Command("go", "build", "-o", sopBinaryPath, "./cmd/sop")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			sopBinaryErr = fmt.Errorf("build sop: %v\n%s", err, out)
		}
	})
	if sopBinaryErr != nil {
		t.Fatal(sopBinaryErr)
	}
	return sopBinaryPath
}

// retryClientSource is a correct implementation of the frozen SMK-IMP-01 task. The
// mock provider writes it through the real controlled tool, so validation and the
// hidden acceptance check run against real code.
const retryClientSource = `package httpclient

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// Client sends HTTP requests. Retries, Backoff, and MaxBackoff are configured by
// the caller.
type Client struct {
	HTTP       *http.Client
	Retries    int
	Backoff    time.Duration
	MaxBackoff time.Duration
}

// New returns a Client using h, or http.DefaultClient when h is nil.
func New(h *http.Client) *Client {
	if h == nil {
		h = http.DefaultClient
	}
	return &Client{HTTP: h}
}

// Do sends req, retrying 5xx responses and network errors with exponential
// backoff up to Retries times.
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	backoff := c.Backoff
	var lastErr error
	for attempt := 0; ; attempt++ {
		resp, err := c.HTTP.Do(req.WithContext(ctx))
		if err == nil && resp.StatusCode < 500 {
			return resp, nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = errors.New("server error: " + resp.Status)
			_ = resp.Body.Close()
		}
		if attempt >= c.Retries {
			return nil, lastErr
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
		backoff *= 2
		if backoff > c.MaxBackoff {
			backoff = c.MaxBackoff
		}
	}
}
`

const qualificationPlan = `{"project":"httpclient","summary":"Add bounded retry to Client.Do.","stages":[{"id":"S001","title":"Add bounded retry","objective":"Retry 5xx and network errors with exponential backoff.","dependencies":[],"deliverables":["client.go"],"acceptance_criteria":["go test ./... passes"]}]}`

const qualificationReview = `{"summary":"clean","findings":[]}`

// mockOllama is a deterministic /api/chat provider. It answers by capability:
// plan and review get fixed documents; every implementation turn gets one tool
// call that writes the correct code, then a completion outcome. It reports token
// usage on every response, so SOP's own accounting is exercised.
type mockOllama struct {
	mu       sync.Mutex
	requests int
	input    int
	output   int
	impl     int
	// patchPath and patchContent are the file the mock writes on its first
	// implementation turn. They default to the SMK-IMP-01 fixture patch.
	patchPath    string
	patchContent string
	// plan is the plan document the mock returns for a PLAN capability.
	plan string
}

func (m *mockOllama) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body := make([]byte, 1<<20)
	n, _ := r.Body.Read(body)
	text := string(body[:n])

	patchPath, patchContent, plan := m.patchPath, m.patchContent, m.plan
	if patchPath == "" {
		patchPath = "client.go"
	}
	if patchContent == "" {
		patchContent = retryClientSource
	}
	if plan == "" {
		plan = qualificationPlan
	}

	m.mu.Lock()
	m.requests++
	m.input += 120
	m.output += 60
	content := ""
	var toolCalls []any
	switch {
	case strings.Contains(text, "Capability: PLAN"):
		content = plan
	case strings.Contains(text, "Capability: REVIEW"):
		content = qualificationReview
	default:
		m.impl++
		if m.impl == 1 {
			toolCalls = []any{map[string]any{
				"id": "call_1", "type": "function",
				"function": map[string]any{
					"name":      "write_file",
					"arguments": map[string]any{"path": patchPath, "content": patchContent},
				},
			}}
		} else {
			content = `{"status":"completed","summary":"applied the requested change","changes_expected":true}`
		}
	}
	m.mu.Unlock()

	message := map[string]any{"role": "assistant", "content": content}
	if len(toolCalls) > 0 {
		message["tool_calls"] = toolCalls
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message": message, "done": true, "done_reason": "stop",
		"prompt_eval_count": 120, "eval_count": 60,
	})
}

func (m *mockOllama) totals() (requests, input, output int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.requests, m.input, m.output
}

func qualificationRig(t *testing.T) (*Corpus, string, *mockOllama, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Lane A qualification uses POSIX fixtures")
	}
	c := testCorpus(t)
	work := materializedFixture(t, c, "fx-go-httpclient")
	fake := &mockOllama{}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	return c, work, fake, srv.URL
}

// promptsRunDir returns the single prompt run directory the child created.
func promptRunDir(t *testing.T, work string) string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(work, ".agent-sdlc", "runs", "prompts"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("prompt run dirs = %v, err = %v, want exactly one", entries, err)
	}
	return filepath.Join(work, ".agent-sdlc", "runs", "prompts", entries[0].Name())
}

// TestLaneAGovernedLifecycleEndToEnd is the deterministic qualification: the real
// SOP binary runs the governed lifecycle on a real fixture against a mock provider,
// and the artifacts prove plan, mutation, required validation, review, usage
// reporting, and evidence preservation all happened.
func TestLaneAGovernedLifecycleEndToEnd(t *testing.T) {
	c, work, fake, endpoint := qualificationRig(t)
	w := c.Workloads["SMK-IMP-01"]
	res, err := ExecLifecycle{
		SOPBinary: builtSOP(t), Endpoint: endpoint, Model: "gpt-oss:120b-cloud", Corpus: c,
	}.Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err != nil {
		t.Fatalf("governed lifecycle failed: %v\n%s", err, res.ChildOutput)
	}
	if res.ChildExit != 0 {
		t.Fatalf("child exit = %d, want 0", res.ChildExit)
	}

	// 1. The real mutation reached the repository.
	written, err := os.ReadFile(filepath.Join(work, "client.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), "for attempt := 0;") {
		t.Fatalf("client.go was not implemented:\n%s", written)
	}

	// 2. The harness configured validation before the child ran, and the child ran
	//    the real deterministic check.
	if source := res.ValidationSource; source == "" {
		t.Fatal("validation source not recorded")
	}
	runDir := promptRunDir(t, work)
	validation, err := os.ReadFile(filepath.Join(runDir, "validation.json"))
	if err != nil {
		t.Fatalf("validation evidence missing: %v", err)
	}
	var suite struct {
		Results []struct {
			Category string
			Command  string
			ExitCode int
			Status   string
		}
		Status string
	}
	if err := json.Unmarshal(validation, &suite); err != nil {
		t.Fatalf("validation.json: %v\n%s", err, validation)
	}
	if suite.Status != "PASS" {
		t.Fatalf("validation suite = %q, want PASS\n%s", suite.Status, validation)
	}
	sawGoTest := false
	for _, r := range suite.Results {
		if strings.Contains(r.Command, "go test ./...") {
			sawGoTest = true
			if r.Status != "PASS" {
				t.Fatalf("go test result = %+v, want PASS", r)
			}
		}
	}
	if !sawGoTest {
		t.Fatalf("the configured validation did not run go test: %+v", suite.Results)
	}

	// 3. The governed lifecycle completed (plan, implement, review, gate) and
	//    persisted its usage account.
	if !strings.Contains(res.Output, `"status": "completed"`) && !strings.Contains(res.Output, `"completed"`) {
		t.Fatalf("prompt result did not report completion: %s", res.Output)
	}
	metrics, err := os.ReadFile(filepath.Join(runDir, "metrics.json"))
	if err != nil {
		t.Fatalf("metrics evidence missing: %v", err)
	}
	if !strings.Contains(string(metrics), `"tokens"`) {
		t.Fatalf("metrics did not record usage: %s", metrics)
	}

	// 4. Usage is attributed to the child's real report, not inferred.
	if !res.UsageReported || res.UsageSource != UsageSourceChildStdout {
		t.Fatalf("usage = reported:%t source:%q, want the child's stdout report", res.UsageReported, res.UsageSource)
	}
	requests, input, output := fake.totals()
	if res.Requests != requests {
		t.Fatalf("child requests = %d, mock provider saw %d", res.Requests, requests)
	}
	if res.InputTokens != input || res.OutputTokens != output {
		t.Fatalf("child tokens = %d/%d, mock provider reported %d/%d", res.InputTokens, res.OutputTokens, input, output)
	}
	if requests < 3 {
		t.Fatalf("provider requests = %d, want at least plan+implement+review", requests)
	}
}

// TestLaneAQualificationScoresAcceptance proves the same deterministic lifecycle
// produces an accepted evaluation record with hidden-test evidence, usage, and a
// preserved attempt artifact.
func TestLaneAQualificationScoresAcceptance(t *testing.T) {
	c, _, fake, endpoint := qualificationRig(t)
	out := t.TempDir()
	r := &Runner{
		Corpus: c,
		Gen:    scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")},
		Life:   ExecLifecycle{SOPBinary: builtSOP(t), Endpoint: endpoint, Model: "gpt-oss:120b-cloud", Corpus: c},
		Exec:   LocalExec{},
		Enforcer: NewEnforcer(Budget{
			Executions: 3, Requests: 200, Tokens: 2_000_000, CostUSD: 10, WallClock: time.Hour,
		}, nil),
		OutDir:     out,
		RunID:      "qualification",
		StageUsage: &perf.Usage{},
	}
	w := c.Workloads["SMK-IMP-01"]
	rec, err := r.RunWorkload(context.Background(), w)
	if err != nil {
		t.Fatalf("run workload: %v\n%s", err, rec.ChildOutput)
	}
	if rec.Acceptance != StatusAccept {
		t.Fatalf("acceptance = %s (%s), want ACCEPT\n%s", rec.Acceptance, rec.AcceptanceReason, rec.ChildOutput)
	}
	if ok, _ := rec.Criteria["hidden_ok"].(bool); !ok {
		t.Fatalf("hidden acceptance evidence missing: %+v", rec.Criteria)
	}
	if ok, _ := rec.Criteria["visible_ok"].(bool); !ok {
		t.Fatalf("visible acceptance evidence missing: %+v", rec.Criteria)
	}
	if ok, _ := rec.Criteria["scope_ok"].(bool); !ok {
		t.Fatalf("scope check failed; harness artifacts leaked into the change set: %+v", rec.Criteria["changed_paths"])
	}
	if rec.SecurityViolations != nil || rec.LifecycleViolations != nil {
		t.Fatalf("violations = %v / %v, want none", rec.SecurityViolations, rec.LifecycleViolations)
	}
	if !rec.UsageReported || rec.CostUSD == nil {
		t.Fatalf("usage = %+v, want a priced child report", rec)
	}
	requests, _, _ := fake.totals()
	if rec.Requests != requests {
		t.Fatalf("recorded requests = %d, mock provider saw %d", rec.Requests, requests)
	}
	_, committed, _ := r.Enforcer.Snapshot()
	if committed.Executions != 1 || committed.Requests != rec.Requests || committed.Tokens != rec.InputTokens+rec.OutputTokens {
		t.Fatalf("committed = %+v, want the measured execution", committed)
	}
	if rec.HarnessConfigRevision != LaneAConfigRevision {
		t.Fatalf("harness revision = %q, want %q", rec.HarnessConfigRevision, LaneAConfigRevision)
	}
	raw, err := os.ReadFile(filepath.Join(out, "attempts-smoke.jsonl"))
	if err != nil {
		t.Fatalf("attempt evidence missing: %v", err)
	}
	if !strings.Contains(string(raw), `"workload_id":"SMK-IMP-01"`) {
		t.Fatalf("attempt artifact = %s", raw)
	}
}

// TestLaneAQualificationAbnormalTerminationIsAccounted proves the same path
// preserves partial evidence and fails closed without fabricating usage when the
// child cannot start.
func TestLaneAQualificationAbnormalTerminationIsAccounted(t *testing.T) {
	c, work, _, _ := qualificationRig(t)
	w := c.Workloads["SMK-IMP-01"]
	// A binary that cannot be executed stands in for a broken child: the harness
	// must preserve the attempt and must not invent usage.
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	res, err := ExecLifecycle{SOPBinary: missing, Model: "gpt-oss:120b-cloud", Corpus: c}.
		Run(context.Background(), w, work, scriptedGen{model: "gpt-oss:120b-cloud", fn: canned("{}")})
	if err == nil {
		t.Fatal("want an error when the child cannot run")
	}
	if res.UsageReported || res.Requests != 0 {
		t.Fatalf("usage = %+v, want no fabricated usage", res)
	}
	if res.UsageSource != "" {
		t.Fatalf("usage source = %q, want no usage evidence", res.UsageSource)
	}
}
