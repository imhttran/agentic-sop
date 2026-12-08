package dae

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testAuth() Authorization {
	return Authorization{
		Version:      AuthorizationVersion,
		ID:           "DAE-001",
		AuthorizedBy: "test",
		Limits: Limits{
			Requests:       7,
			TotalTokens:    14336,
			MachineMinutes: 30,
			Concurrency:    1,
		},
		Consumed: Consumed{
			Requests:       2,
			InputTokens:    306,
			MachineSeconds: 1.6,
		},
		Input:       "input.json",
		InputSHA256: strings.Repeat("a", 64),
		Evidence: []Evidence{{
			Path:   "evidence.md",
			SHA256: strings.Repeat("b", 64),
		}},
		Candidates: []Candidate{
			{ID: "clef-4bit", Provider: "clef", Endpoint: "http://127.0.0.1:8000"},
			{ID: "clef-flash-4bit", Provider: "clef", Endpoint: "http://127.0.0.1:8000"},
			{ID: "pplx-decider-flash:latest", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"},
			{ID: "nimble:latest", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"},
			{ID: "nimble-v3:latest", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"},
		},
	}
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestAuthorizationRemaining(t *testing.T) {
	a := testAuth()
	if got := a.RemainingRequests(); got != 5 {
		t.Fatalf("remaining requests = %d, want 5", got)
	}
	if got := a.RemainingTokens(); got != 14030 {
		t.Fatalf("remaining tokens = %d, want 14030", got)
	}
	if got := a.RemainingMachineSeconds(); got != 1798.4 {
		t.Fatalf("remaining machine seconds = %.1f, want 1798.4", got)
	}
}

func TestAuthorizationValidateRejectsOverConsumption(t *testing.T) {
	a := testAuth()
	a.Consumed.Requests = 8
	if err := a.Validate(); err == nil {
		t.Fatal("over-consumed requests validated")
	}
	a = testAuth()
	a.Consumed.InputTokens = 20000
	if err := a.Validate(); err == nil {
		t.Fatal("over-consumed tokens validated")
	}
	a = testAuth()
	a.Consumed.MachineSeconds = 2000
	if err := a.Validate(); err == nil {
		t.Fatal("over-consumed machine time validated")
	}
}

func TestAuthorizationValidateRejectsCandidateOverflow(t *testing.T) {
	a := testAuth()
	a.Consumed.Requests = 2
	a.Candidates = append(a.Candidates, Candidate{ID: "extra", Provider: "nimble", Endpoint: "http://127.0.0.1:11434"})
	if err := a.Validate(); err == nil {
		t.Fatal("six candidates validated against five remaining requests")
	}
}

func TestAuthorizationValidateRejectsUnknownProvider(t *testing.T) {
	a := testAuth()
	a.Candidates[0].Provider = "julia"
	if err := a.Validate(); err == nil {
		t.Fatal("unsupported provider validated")
	}
}

func TestDryRunDoesNotNeedAProvider(t *testing.T) {
	report, err := testAuth().DryRun()
	if err != nil {
		t.Fatal(err)
	}
	if !report.OK || report.PlannedRequests != 5 || report.RemainingRequests != 5 {
		t.Fatalf("unexpected dry run: %+v", report)
	}
	if report.RemainingTokens != 14030 {
		t.Fatalf("remaining tokens = %d, want 14030", report.RemainingTokens)
	}
}

func TestVerifyEvidence(t *testing.T) {
	root := t.TempDir()
	input := []byte(`{"state":"x"}`)
	evidence := []byte("historical evidence")
	if err := os.WriteFile(filepath.Join(root, "input.json"), input, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "evidence.md"), evidence, 0o644); err != nil {
		t.Fatal(err)
	}
	a := testAuth()
	a.InputSHA256 = hashBytes(input)
	a.Evidence[0].SHA256 = hashBytes(evidence)
	if err := a.VerifyEvidence(root); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "evidence.md"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.VerifyEvidence(root); err == nil {
		t.Fatal("tampered evidence verified")
	}
}

func TestVerifyEvidenceRejectsEscape(t *testing.T) {
	a := testAuth()
	a.Input = "../outside.json"
	if err := a.VerifyEvidence(t.TempDir()); err == nil {
		t.Fatal("path traversal accepted")
	}
	a = testAuth()
	a.Input = "/absolute.json"
	if err := a.VerifyEvidence(t.TempDir()); err == nil {
		t.Fatal("absolute path accepted")
	}
}

func TestLoadAuthorizationStrict(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "auth.json")
	valid := `{
	  "version": 1,
	  "authorization": "DAE-001",
	  "authorized_by": "test",
	  "limits": {"requests": 7, "total_tokens": 14336, "machine_minutes": 30, "concurrency": 1},
	  "consumed": {"requests": 2, "input_tokens": 306, "output_tokens": 0, "machine_seconds": 1.6},
	  "input": "input.json",
	  "input_sha256": "` + strings.Repeat("a", 64) + `",
	  "evidence": [{"path": "evidence.md", "sha256": "` + strings.Repeat("b", 64) + `"}],
	  "candidates_remaining": [
	    {"id": "clef-4bit", "provider": "clef", "endpoint": "http://127.0.0.1:8000"},
	    {"id": "clef-flash-4bit", "provider": "clef", "endpoint": "http://127.0.0.1:8000"},
	    {"id": "pplx-decider-flash:latest", "provider": "nimble", "endpoint": "http://127.0.0.1:11434"},
	    {"id": "nimble:latest", "provider": "nimble", "endpoint": "http://127.0.0.1:11434"},
	    {"id": "nimble-v3:latest", "provider": "nimble", "endpoint": "http://127.0.0.1:11434"}
	  ]
	}`
	if err := os.WriteFile(path, []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := LoadAuthorization(path)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "DAE-001" || len(a.Candidates) != 5 {
		t.Fatalf("unexpected authorization: %+v", a)
	}

	unknown := strings.Replace(valid, `"authorized_by": "test",`, `"authorized_by": "test", "unknown": true,`, 1)
	if err := os.WriteFile(path, []byte(unknown), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAuthorization(path); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestMachineLimit(t *testing.T) {
	if got := testAuth().MachineLimit(); got != 30*time.Minute {
		t.Fatalf("machine limit = %v, want 30m", got)
	}
}
