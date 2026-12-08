package deceleval

import (
	"encoding/json"
	"strings"
	"testing"
)

const devCorpusPath = "../../evals/decision-model/disposition-ab-dev-v2.json"

// TestDevelopmentCorpusValid proves the DAE-002C development corpus satisfies the
// existing validator without relaxation: 48 cases, 2 smoke + 6 held-out per action.
func TestDevelopmentCorpusValid(t *testing.T) {
	c, err := LoadAB(devCorpusPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(c.Scenarios) != 48 {
		t.Fatalf("scenarios = %d, want 48", len(c.Scenarios))
	}
	if n := len(c.Split(ABSplitSmoke)); n != 12 {
		t.Fatalf("smoke = %d, want 12", n)
	}
	if n := len(c.Split(ABSplitHeldout)); n != 36 {
		t.Fatalf("heldout = %d, want 36", n)
	}
	seen := map[string]bool{}
	for _, s := range c.Scenarios {
		if seen[s.ID] {
			t.Fatalf("duplicate id %q", s.ID)
		}
		seen[s.ID] = true
	}
}

// TestDevelopmentCorpusNoOverlapWithHistorical proves no case id or observable is
// reused from the exposed historical corpus (no answer leakage).
func TestDevelopmentCorpusNoOverlapWithHistorical(t *testing.T) {
	dev, err := LoadAB(devCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	hist, err := LoadAB("../../evals/decision-model/disposition-ab-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	obs := map[string]bool{}
	for _, s := range hist.Scenarios {
		ids[s.ID] = true
		obs[s.Observable] = true
	}
	for _, s := range dev.Scenarios {
		if ids[s.ID] {
			t.Fatalf("development id %q overlaps historical", s.ID)
		}
		if obs[s.Observable] {
			t.Fatalf("development observable for %q overlaps historical", s.ID)
		}
	}
}

// TestDevelopmentCorpusBothContracts proves every development case builds a valid
// request under both the frozen contract and contract v2, deterministically, with
// no expected rationale transmitted.
func TestDevelopmentCorpusBothContracts(t *testing.T) {
	c, err := LoadAB(devCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	v2 := DAEContractV2()
	for _, s := range c.Scenarios {
		if err := BuildABRequest(s).Validate(); err != nil {
			t.Fatalf("v1 %q: invalid request: %v", s.ID, err)
		}
		if err := v2.BuildRequest(s).Validate(); err != nil {
			t.Fatalf("v2 %q: invalid request: %v", s.ID, err)
		}
	}
	// Deterministic serialization of the v2 request.
	s := c.Scenarios[0]
	a, err := json.Marshal(v2.BuildRequest(s))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(v2.BuildRequest(s))
	if string(a) != string(b) {
		t.Fatal("v2 request serialization is not deterministic")
	}
	// The expected rationale must not appear in the request.
	if s.Expected.Rationale != "" && strings.Contains(string(a), s.Expected.Rationale) {
		t.Fatalf("request leaks the expected rationale for %q", s.ID)
	}
}
