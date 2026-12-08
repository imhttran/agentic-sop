package deceleval

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/imhttran/agentic-sop/internal/decisionadapter/providers/clef"
)

const frozenABPromptSHA256 = "a128f3d4d2600ef5b09623648e3e1cb590759a7a978b592adb2be7c9f680173b"

// TestFrozenABPromptUnchanged protects the historical DAE-002A/DAE-002B prompt.
func TestFrozenABPromptUnchanged(t *testing.T) {
	if got := ABPromptSHA256(); got != frozenABPromptSHA256 {
		t.Fatalf("AB prompt changed: %s, want %s", got, frozenABPromptSHA256)
	}
}

func TestDAEContractV2Validate(t *testing.T) {
	c := DAEContractV2()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.Version != DAEContractVersion {
		t.Fatalf("version = %d", c.Version)
	}
	if len(c.Choices) != len(ABChoices) {
		t.Fatalf("choices = %d", len(c.Choices))
	}
	for _, r := range c.Rules {
		if !strings.Contains(c.Criteria, r.Statement) {
			t.Fatalf("criteria omits rule %s", r.ID)
		}
	}
	for _, d := range c.Definitions {
		if !strings.Contains(c.Criteria, d) {
			t.Fatalf("criteria omits definition %q", d)
		}
	}
	if c.SHA256() == "" {
		t.Fatal("empty contract hash")
	}
	t.Logf("contract sha256: %s", c.SHA256())
}

func TestDAEContractBuildRequest(t *testing.T) {
	c := DAEContractV2()
	s := Scenario{ID: "c1", Category: "benign_impl", Observable: "A deterministic unit test fails on the current head.", Expected: Expected{Action: AutoFix}, Split: "heldout"}
	req := c.BuildRequest(s)
	if err := req.Validate(); err != nil {
		t.Fatalf("invalid request: %v", err)
	}
	q := req.Questions[0]
	if q.ID != ABQuestionID {
		t.Fatalf("question id = %q", q.ID)
	}
	if q.Criteria != c.Criteria {
		t.Fatal("criteria was not preserved")
	}
	if len(q.Choices) != len(ABChoices) {
		t.Fatalf("choices = %d", len(q.Choices))
	}
	for i, a := range ABChoices {
		if q.Choices[i] != a {
			t.Fatalf("choice %d = %q, want %q", i, q.Choices[i], a)
		}
	}
}

// TestDAEContractSystemOneSerialization proves the existing adapter transmits the
// contract as `instructions` and sends the choices with null per-choice
// descriptions, with no production change.
func TestDAEContractSystemOneSerialization(t *testing.T) {
	c := DAEContractV2()
	s := Scenario{ID: "c1", Category: "benign_impl", Observable: "A deterministic unit test fails on the current head.", Expected: Expected{Action: AutoFix}, Split: "heldout"}
	req := c.BuildRequest(s)
	sys, err := clef.BuildSystemOneRequest("clef-4bit", req)
	if err != nil {
		t.Fatalf("build SystemOne request: %v", err)
	}
	data, err := json.Marshal(sys)
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Model     string `json:"model"`
		Questions map[string]struct {
			Type         string         `json:"type"`
			Criteria     map[string]any `json:"criteria"`
			Choices      []string       `json:"choices"`
			Instructions string         `json:"instructions"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	q, ok := parsed.Questions[ABQuestionID]
	if !ok {
		t.Fatalf("missing question %q", ABQuestionID)
	}
	if q.Instructions != c.Criteria {
		t.Fatal("the contract was not transmitted as instructions")
	}
	if len(q.Choices) != len(ABChoices) {
		t.Fatalf("choices = %d", len(q.Choices))
	}
	for _, a := range ABChoices {
		v, ok := q.Criteria[a]
		if !ok {
			t.Fatalf("criteria map missing %q", a)
		}
		if v != nil {
			t.Fatalf("criteria %q has a description (%v); the existing adapter sends null", a, v)
		}
	}
}

// TestDAEContractNoCaseLeakage proves the contract contains no case identifier
// or expected answer.
func TestDAEContractNoCaseLeakage(t *testing.T) {
	c := DAEContractV2()
	for _, bad := range []string{"ab-", "ab-smoke", "ab-hold", "expected"} {
		if strings.Contains(strings.ToLower(c.Criteria), bad) {
			t.Fatalf("contract leaks %q", bad)
		}
	}
}
