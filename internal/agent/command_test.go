package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// validRequest returns a minimal, valid request for a capability.
func validRequest(cap Capability) Request {
	return Request{Capability: cap, Task: "do the thing"}
}

func TestCommandAgentReturnsStdout(t *testing.T) {
	resp, err := NewCommandAgent("printf '%s' 'ok'").Generate(context.Background(), validRequest(Implement))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if resp.Content != "ok" {
		t.Errorf("Content = %q, want ok", resp.Content)
	}
}

// TestCommandAgentExportsSelectedClass proves the selected class reaches the
// command's environment, and that without a class nothing is exported (an
// inherited value is left as it was).
func TestCommandAgentExportsSelectedClass(t *testing.T) {
	t.Setenv(EnvSelectedClass, "inherited")
	cmd := `printf '%s' "$` + EnvSelectedClass + `"`
	for _, tc := range []struct{ class, want string }{
		{"medium", "medium"},
		{"", "inherited"},
	} {
		resp, err := NewCommandAgent(cmd).WithClass(tc.class).Generate(context.Background(), validRequest(Implement))
		if err != nil {
			t.Fatalf("class %q: Generate failed: %v", tc.class, err)
		}
		if resp.Content != tc.want {
			t.Errorf("class %q: command saw %q, want %q", tc.class, resp.Content, tc.want)
		}
	}
}

func TestCommandAgentSerializesCapability(t *testing.T) {
	req := Request{Capability: DesignTests, Task: "add feature", Input: "prd", OutputRequirements: "json"}
	resp, err := NewCommandAgent("cat").Generate(context.Background(), req)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	var got Request
	if err := json.Unmarshal([]byte(resp.Content), &got); err != nil {
		t.Fatalf("stdin was not the JSON request: %v (%q)", err, resp.Content)
	}
	if !reflect.DeepEqual(got, req) {
		t.Errorf("round-tripped request = %+v, want %+v", got, req)
	}
	if got.Capability != DesignTests {
		t.Errorf("capability = %q, want DESIGN_TESTS", got.Capability)
	}
}

func TestCommandAgentAcceptsAllCapabilities(t *testing.T) {
	caps := []Capability{DesignTests, Implement, DiagnoseFailure, Fix, Review, Plan}
	for _, cap := range caps {
		if _, err := NewCommandAgent("printf '%s' 'ok'").Generate(context.Background(), validRequest(cap)); err != nil {
			t.Errorf("capability %s rejected: %v", cap, err)
		}
	}
}

func TestCommandAgentRejectsUnknownCapabilityWithoutInvokingHarness(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "invoked")
	harness := NewCommandAgent("touch " + marker)

	_, err := harness.Generate(context.Background(), validRequest(Capability("DO_ANYTHING")))
	if err == nil {
		t.Fatal("expected error for unknown capability")
	}
	if !strings.Contains(err.Error(), "invalid agent capability") {
		t.Errorf("error = %q, want invalid-capability message", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Error("harness was invoked for an invalid capability")
	}
}

func TestCommandAgentRejectsBlankCapability(t *testing.T) {
	_, err := NewCommandAgent("printf '%s' 'ok'").Generate(context.Background(), Request{Task: "x"})
	if err == nil {
		t.Fatal("expected error for blank capability")
	}
}

func TestCommandAgentRejectsBlankTask(t *testing.T) {
	_, err := NewCommandAgent("printf '%s' 'ok'").Generate(context.Background(), Request{Capability: Implement, Task: "   "})
	if err == nil {
		t.Fatal("expected error for blank task")
	}
	if !strings.Contains(err.Error(), "blank task") {
		t.Errorf("error = %q, want blank-task message", err)
	}
}

func TestCommandAgentErrorOmitsStderrMergeOnSuccess(t *testing.T) {
	// Writes a warning to stderr and a real response to stdout.
	resp, err := NewCommandAgent("echo warn >&2; printf '%s' 'ok'").Generate(context.Background(), validRequest(Review))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if resp.Content != "ok" {
		t.Errorf("Content = %q, want only stdout 'ok'", resp.Content)
	}
}

func TestCommandAgentFailureIncludesDiagnostics(t *testing.T) {
	_, err := NewCommandAgent("echo boom >&2; exit 3").Generate(context.Background(), validRequest(Fix))
	if err == nil {
		t.Fatal("expected error for a failing harness")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error = %q, want it to include stderr diagnostics", err)
	}
	if !strings.Contains(err.Error(), "FIX") {
		t.Errorf("error = %q, want it to identify the capability", err)
	}
}

func TestCommandAgentRejectsEmptyOutput(t *testing.T) {
	_, err := NewCommandAgent("true").Generate(context.Background(), validRequest(Implement))
	if err == nil {
		t.Fatal("expected error for empty successful output")
	}
	if !strings.Contains(err.Error(), "empty output") {
		t.Errorf("error = %q, want empty-output message", err)
	}
}

func TestCommandAgentRespectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewCommandAgent("sleep 5").Generate(ctx, validRequest(Implement))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

// TestCommandAgentTimeoutBoundsInvocation proves the command agent has a
// configured deadline even when the caller's context has none.
func TestCommandAgentTimeoutBoundsInvocation(t *testing.T) {
	t.Setenv(EnvAgentCommand, "sleep 5")
	t.Setenv(EnvAgentCommandTimeout, "100ms")
	a, err := NewCommandAgentFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = a.Generate(context.Background(), validRequest(Implement))
	if err == nil {
		t.Fatal("expected a timeout")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), "timed out") {
		t.Errorf("err = %v, want a timeout", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Errorf("timeout took %s, want the 100ms bound", time.Since(start))
	}
}

// TestCommandAgentBoundsStdout proves the command agent retains at most its
// configured output bound and marks the cut.
func TestCommandAgentBoundsStdout(t *testing.T) {
	a := &CommandAgent{command: "printf '%0200d' 0", timeout: time.Second, maxOutput: 64}
	resp, err := a.Generate(context.Background(), validRequest(Review))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Content) > 128 {
		t.Errorf("content length = %d, want at most 128", len(resp.Content))
	}
	if !strings.Contains(resp.Content, "truncated 136 bytes") {
		t.Errorf("content missing the exact truncation marker: %q", resp.Content)
	}
}

// TestCommandAgentRejectsInvalidTimeoutEnv proves a malformed timeout is
// reported rather than silently disabling the bound.
func TestCommandAgentRejectsInvalidTimeoutEnv(t *testing.T) {
	t.Setenv(EnvAgentCommand, "true")
	t.Setenv(EnvAgentCommandTimeout, "soon")
	if _, err := NewCommandAgentFromEnv(); err == nil {
		t.Fatal("expected an invalid-duration error")
	}
}

func TestNewCommandAgentFromEnv(t *testing.T) {
	t.Setenv(EnvAgentCommand, "")
	t.Setenv(legacyEnvAgentCommand, "")
	if _, err := NewCommandAgentFromEnv(); err == nil {
		t.Error("expected error when the command is unset")
	}

	t.Setenv(EnvAgentCommand, "  printf '%s' 'ok'  ")
	a, err := NewCommandAgentFromEnv()
	if err != nil {
		t.Fatalf("NewCommandAgentFromEnv failed: %v", err)
	}
	resp, err := a.Generate(context.Background(), validRequest(Plan))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if strings.TrimSpace(resp.Content) != "ok" {
		t.Errorf("Content = %q, want ok", resp.Content)
	}
}

func TestNewCommandAgentFromEnvFallsBackToLegacy(t *testing.T) {
	t.Setenv(EnvAgentCommand, "")
	t.Setenv(legacyEnvAgentCommand, "printf '%s' 'legacy'")

	a, err := NewCommandAgentFromEnv()
	if err != nil {
		t.Fatalf("NewCommandAgentFromEnv failed: %v", err)
	}
	resp, err := a.Generate(context.Background(), validRequest(Implement))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if strings.TrimSpace(resp.Content) != "legacy" {
		t.Errorf("Content = %q, want legacy", resp.Content)
	}
}

func TestParseOutcome(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    *Outcome
	}{
		{"prose is not an outcome", "I need permission to proceed. Would you like me to?", nil},
		{"empty", "", nil},
		{"not json", "{ not really json", nil},
		{"unknown status", `{"status":"maybe"}`, nil},
		{"completed defaults changes_expected true", `{"status":"completed","summary":"done"}`, &Outcome{Status: OutcomeCompleted, Summary: "done", ChangesExpected: true}},
		{"completed no changes", `{"status":"completed","changes_expected":false}`, &Outcome{Status: OutcomeCompleted, ChangesExpected: false}},
		{"needs human", `{"status":"needs_human","reason":"needs auth"}`, &Outcome{Status: OutcomeNeedsHuman, Reason: "needs auth"}},
		{"failed", `{"status":"failed","reason":"boom"}`, &Outcome{Status: OutcomeFailed, Reason: "boom"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseOutcome(tc.content)
			if tc.want == nil {
				if got != nil {
					t.Errorf("got %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("got nil, want %+v", tc.want)
			}
			if *got != *tc.want {
				t.Errorf("got %+v, want %+v", *got, *tc.want)
			}
		})
	}
}

func TestCommandAgentReturnsOutcome(t *testing.T) {
	harness := NewCommandAgent(`printf '%s' '{"status":"needs_human","reason":"needs auth"}'`)
	resp, err := harness.Generate(context.Background(), validRequest(Implement))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if resp.Outcome == nil || resp.Outcome.Status != OutcomeNeedsHuman || resp.Outcome.Reason != "needs auth" {
		t.Errorf("Outcome = %+v", resp.Outcome)
	}
}

// TestParseOutcomeNeedsPlanner proves a structured planner request parses from the
// executor's output, so a real provider can raise an executor-created question through
// the actual lifecycle. It compares fields manually because Outcome carries a pointer.
func TestParseOutcomeNeedsPlanner(t *testing.T) {
	got := ParseOutcome(`{"status":"needs_planner","planner":{"question":"Which format?","options":["Markdown","plain text"],"return_stage":"IMPLEMENTING"}}`)
	if got == nil {
		t.Fatal("got nil, want a needs_planner outcome")
	}
	if got.Status != OutcomeNeedsPlanner {
		t.Fatalf("Status = %q, want %q", got.Status, OutcomeNeedsPlanner)
	}
	if got.Planner == nil {
		t.Fatal("Planner = nil, want a structured request")
	}
	if got.Planner.Question != "Which format?" {
		t.Errorf("Question = %q", got.Planner.Question)
	}
	if len(got.Planner.Options) != 2 || got.Planner.Options[0] != "Markdown" || got.Planner.Options[1] != "plain text" {
		t.Errorf("Options = %v", got.Planner.Options)
	}
	if got.Planner.ReturnStage != "IMPLEMENTING" {
		t.Errorf("ReturnStage = %q", got.Planner.ReturnStage)
	}
}

func TestCommandAgentProseHasNoOutcome(t *testing.T) {
	resp, err := NewCommandAgent(`printf '%s' 'ok'`).Generate(context.Background(), validRequest(Implement))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if resp.Outcome != nil {
		t.Errorf("Outcome = %+v, want nil for prose", resp.Outcome)
	}
}

func TestRequestValidate(t *testing.T) {
	cases := []struct {
		name    string
		request Request
		wantErr bool
	}{
		{"valid", validRequest(DesignTests), false},
		{"blank capability", Request{Task: "x"}, true},
		{"unknown capability", validRequest(Capability("NOPE")), true},
		{"blank task", Request{Capability: Implement, Task: ""}, true},
		{"whitespace task", Request{Capability: Implement, Task: "  "}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.request.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestCommandHarnessSatisfiesHarnessInterface(t *testing.T) {
	agent := NewCommandAgent("printf '%s' 'ok'")
	harness := NewCommandHarness(agent)

	var _ Harness = harness
}

func TestCommandHarnessExecuteDelegates(t *testing.T) {
	agent := NewCommandAgent("printf '%s' 'response'")
	harness := NewCommandHarness(agent)

	resp, err := harness.Execute(context.Background(), validRequest(Implement))
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if resp.Content != "response" {
		t.Errorf("Content = %q, want response", resp.Content)
	}
}

func TestCommandHarnessExecutePreservesOutcome(t *testing.T) {
	agent := NewCommandAgent(`printf '%s' '{"status":"completed","summary":"done"}'`)
	harness := NewCommandHarness(agent)

	resp, err := harness.Execute(context.Background(), validRequest(Implement))
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	if resp.Outcome == nil || resp.Outcome.Status != OutcomeCompleted {
		t.Errorf("Outcome = %+v, want completed", resp.Outcome)
	}
	if resp.Outcome.Summary != "done" {
		t.Errorf("Summary = %q, want done", resp.Outcome.Summary)
	}
}

func TestCommandAlreadySatisfiedClaimIsNotVerified(t *testing.T) {
	content := `{"status":"completed","completion":"ALREADY_SATISFIED","changes_expected":false,"evidence":{"acceptance":[{"criterion":"works","paths":["a.go"]}],"validation_commands":["go test ./..."]}}`
	response, err := NewCommandAgent("printf '%s' '"+content+"'").Generate(context.Background(), Request{Capability: Implement, Task: "verify"})
	if err != nil {
		t.Fatal(err)
	}
	// The parser preserves diagnostics but cannot create trusted execution proof.
	outcome := response.Outcome
	if outcome == nil || outcome.Completion != AlreadySatisfied || outcome.Evidence == nil {
		t.Fatalf("outcome=%+v", outcome)
	}
	if response.VerifiedAlreadySatisfied {
		t.Fatal("command provider manufactured verification")
	}
}

// TestCommandAgentRunsInConfiguredDir proves a bound command agent runs in the
// configured directory, not the process working directory. This is how a
// per-worker agent is isolated to its worktree.
func TestCommandAgentRunsInConfiguredDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "marker.txt"), []byte("bound"), 0o644); err != nil {
		t.Fatal(err)
	}
	resp, err := NewCommandAgent("cat marker.txt").WithDir(dir).Generate(context.Background(), validRequest(Implement))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if resp.Content != "bound" {
		t.Fatalf("command output = %q, want the marker file from the configured dir", resp.Content)
	}
}
