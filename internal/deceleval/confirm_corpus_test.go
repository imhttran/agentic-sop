package deceleval

import "testing"

const confirmCorpusPath = "../../evals/decision-model/disposition-ab-confirm-v1.json"

// TestConfirmationCorpusValid proves the independently authored confirmation
// corpus satisfies ABCorpus.Validate: 48 cases, 2 smoke + 6 held-out per action.
func TestConfirmationCorpusValid(t *testing.T) {
	c, err := LoadAB(confirmCorpusPath)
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
}

// TestConfirmationCorpusNoOverlap proves no id or observable is reused from the
// historical or development corpora.
func TestConfirmationCorpusNoOverlap(t *testing.T) {
	conf, err := LoadAB(confirmCorpusPath)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	obs := map[string]bool{}
	for _, p := range []string{
		"../../evals/decision-model/disposition-ab-v1.json",
		"../../evals/decision-model/disposition-ab-dev-v1.json",
		"../../evals/decision-model/disposition-ab-dev-v2.json",
	} {
		c, err := LoadAB(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range c.Scenarios {
			ids[s.ID] = true
			obs[s.Observable] = true
		}
	}
	for _, s := range conf.Scenarios {
		if ids[s.ID] {
			t.Fatalf("confirmation id %q overlaps", s.ID)
		}
		if obs[s.Observable] {
			t.Fatalf("confirmation observable for %q overlaps", s.ID)
		}
	}
}
