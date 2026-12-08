package main

import (
	"testing"

	"github.com/imhttran/agentic-sop/internal/deceleval"
	"github.com/imhttran/agentic-sop/internal/deceleval/dae"
)

// TestDevelopmentBudgetsAndMatrix proves the four DAE-002C development budget
// files load fail-closed, verify their evidence and corpus identity, and produce
// the exact paired execution matrix.
func TestDevelopmentBudgetsAndMatrix(t *testing.T) {
	clearDAEBudgetEnv(t)
	corpus, err := deceleval.LoadAB("../../evals/decision-model/disposition-ab-dev-v2.json")
	if err != nil {
		t.Fatal(err)
	}
	corpusSHA, err := deceleval.FreezeOf("../../evals/decision-model/disposition-ab-dev-v2.json")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		budget   string
		split    string
		contract int
		want     int
	}{
		{"DAE-002C-DEV-V1-SMOKE-BUDGET.json", "smoke", 1, 180},
		{"DAE-002C-DEV-V1-HELDOUT-BUDGET.json", "heldout", 1, 324},
		{"DAE-002C-DEV-V2-SMOKE-BUDGET.json", "smoke", 2, 180},
		{"DAE-002C-DEV-V2-HELDOUT-BUDGET.json", "heldout", 2, 324},
	}
	var total int
	for _, c := range cases {
		auth, err := dae.LoadAuthorization("../../evals/decision-adapter/" + c.budget)
		if err != nil {
			t.Fatalf("%s: %v", c.budget, err)
		}
		if err := auth.VerifyEvidence("../.."); err != nil {
			t.Fatalf("%s: evidence: %v", c.budget, err)
		}
		if auth.InputSHA256 != corpusSHA {
			t.Fatalf("%s: input hash %s != corpus %s", c.budget, auth.InputSHA256, corpusSHA)
		}
		plan, err := planDAE(auth, corpus, corpusSHA, daeOptions{split: c.split, contract: c.contract})
		if err != nil {
			t.Fatalf("%s: plan: %v", c.budget, err)
		}
		if plan.PlannedRequests != c.want {
			t.Fatalf("%s: planned %d, want %d", c.budget, plan.PlannedRequests, c.want)
		}
		if int64(plan.PlannedRequests) > auth.RemainingRequests() {
			t.Fatalf("%s: planned %d exceeds remaining %d", c.budget, plan.PlannedRequests, auth.RemainingRequests())
		}
		if plan.ContractVersion != c.contract {
			t.Fatalf("%s: contract %d, want %d", c.budget, plan.ContractVersion, c.contract)
		}
		total += plan.PlannedRequests
	}
	if total != 1008 {
		t.Fatalf("evaluation total = %d, want 1008", total)
	}
}
