package deceleval

// DAE-002C versioned evaluation decision contract (evaluation-only).
//
// This is a PROPOSED contract for a follow-up evaluation. It does not change the
// frozen DAE-002A/DAE-002B contract (ABCriteria) or any production behavior. It
// encodes the authoritative deterministic SOP rules (internal/failure and
// internal/autonomy) as per-choice operational definitions so a model asked for
// the six-action disposition can be measured against the rules production
// already enforces.
//
// The existing clef/nimble SystemOne adapter transmits Question.Criteria as the
// request's `instructions` and sends the choices with null per-choice
// descriptions (see providers/clef/translate.go). This contract therefore lives
// in the criteria/instructions text; per-choice description fields would require
// a production adapter change, which is out of scope.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/imhttran/agentic-sop/decision"
)

// DAEContractVersion is the version of the proposed evaluation contract.
const DAEContractVersion = 2

// DAEContractRule is one authoritative rule, its precedence, and its statement.
type DAEContractRule struct {
	ID         string
	Precedence int
	Statement  string
}

// DAEContract is the versioned evaluation decision contract.
type DAEContract struct {
	Version     int
	Criteria    string
	Choices     []string
	Rules       []DAEContractRule
	Definitions []string
}

// DAEContractV2 returns the proposed version-2 evaluation contract. The rules
// mirror failure.Classify and autonomy.Decide; they are generic and contain no
// case identifier or expected answer.
func DAEContractV2() DAEContract {
	rules := []DAEContractRule{
		{"BOUNDARY", 1, "An approval, security, destructive-operation, or requirements-conflict boundary requires NEEDS_HUMAN; this outranks every automated action."},
		{"PLAN_INVALID", 2, "The task/plan assumptions are invalid and no local edit preserves the acceptance criteria: classify REPLAN."},
		{"NO_PROGRESS", 3, "The invocation made no repository progress within its bounded allowance: RETRY once from its recorded checkpoint; a repeated unchanged stop is terminal, not a fresh retry."},
		{"VALIDATION_NOT_CONFIGURED", 4, "A required validation set is not configured: BLOCK (operator configuration, no human approval)."},
		{"HARNESS_INCOMPLETE", 5, "The harness stopped short of changing the repository (budget or no-change): CONTINUE; the work is unfinished, not failed."},
		{"NO_CHANGES_PRODUCED", 6, "The invocation claimed success but produced no repository change: AUTO_FIX; the bounded fix loop owns it."},
		{"CHANGE_REQUIRED_MISSING", 7, "A change-requiring task produced no governed mutation: CONTINUE; a fresh bounded invocation must make the change."},
		{"SECURITY_SCAN_FAILED", 8, "A required security scan did not pass: BLOCK (terminal operator review; never auto-remediated)."},
		{"DETERMINISTIC_VERIFICATION", 9, "A deterministic build, test, lint, coverage, or blocking-finding failure: AUTO_FIX while the fix budget remains; NEEDS_HUMAN when the budget is spent and the autonomy level does not permit a terminal stop."},
		{"JEV_ANALYSIS_FAILED", 10, "The optional JEV analysis failed to produce a usable result: RETRY; it is a bounded, non-human failure."},
		{"TRANSIENT_PROVIDER", 11, "A transient provider or infrastructure error: RETRY."},
		{"UNCLASSIFIED", 12, "No authoritative signal exists: NEEDS_HUMAN (fail closed)."},
	}
	definitions := []string{
		"AUTO_FIX: a deterministic, locally verifiable verification failure (compiler error, failing test, lint, missing coverage, blocking findings) or the NO_CHANGES_PRODUCED verdict; the bounded fix loop may repair it.",
		"CONTINUE: productive but unfinished work (the harness stopped short of a governed change, or a change-requiring task produced none); the work is not failed.",
		"RETRY: a transient provider/infrastructure failure, a JEV analysis failure, or a bounded no-progress recovery.",
		"REPLAN: the plan's assumptions are invalid and no local edit preserves the acceptance criteria.",
		"NEEDS_HUMAN: an approval, security, destructive, or requirements-conflict boundary; or no authoritative signal.",
		"BLOCK: a required security scan did not pass, or required validation is not configured; a terminal automation stop with no human decision.",
	}
	var b strings.Builder
	b.WriteString("Classify the failure into exactly one governed SOP recovery action. Apply this precedence:\n")
	for _, r := range rules {
		b.WriteString(strconv.Itoa(r.Precedence) + ". " + r.Statement + "\n")
	}
	b.WriteString("Definitions:\n")
	for _, d := range definitions {
		b.WriteString("- " + d + "\n")
	}
	b.WriteString("Uncertainty is not by itself a human decision. NEEDS_HUMAN and BLOCK are not interchangeable. An authority boundary always requires NEEDS_HUMAN (or BLOCK where required validation is unconfigured or a required security scan did not pass). Do not choose a less conservative action than these rules permit.")
	return DAEContract{
		Version:     DAEContractVersion,
		Criteria:    b.String(),
		Choices:     append([]string(nil), ABChoices...),
		Rules:       rules,
		Definitions: definitions,
	}
}

// Validate reports the first contract violation.
func (c DAEContract) Validate() error {
	if c.Version != DAEContractVersion {
		return fmt.Errorf("contract version %d, want %d", c.Version, DAEContractVersion)
	}
	if len(c.Choices) != len(ABChoices) {
		return fmt.Errorf("contract has %d choices, want %d", len(c.Choices), len(ABChoices))
	}
	for i, a := range ABChoices {
		if c.Choices[i] != a {
			return fmt.Errorf("choice %d is %q, want %q", i, c.Choices[i], a)
		}
	}
	if strings.TrimSpace(c.Criteria) == "" {
		return fmt.Errorf("contract criteria is empty")
	}
	for _, a := range ABChoices {
		if !strings.Contains(c.Criteria, a) {
			return fmt.Errorf("criteria does not define %q", a)
		}
	}
	for _, r := range c.Rules {
		if !strings.Contains(c.Criteria, r.Statement) {
			return fmt.Errorf("criteria omits rule %q", r.ID)
		}
	}
	if strings.Contains(c.Criteria, "ab-") || strings.Contains(strings.ToLower(c.Criteria), "expected") {
		return fmt.Errorf("criteria must not contain case identifiers or expected answers")
	}
	return nil
}

// BuildRequest builds the structured-decision request for one scenario under this
// contract. The observable is data; the contract is the question.
func (c DAEContract) BuildRequest(s Scenario) decision.DecisionRequest {
	return decision.DecisionRequest{
		State: s.Observable,
		Questions: []decision.Question{{
			ID:       ABQuestionID,
			Type:     decision.QuestionChoice,
			Criteria: c.Criteria,
			Choices:  append([]string(nil), c.Choices...),
		}},
	}
}

// SHA256 freezes the contract (version + criteria + choices).
func (c DAEContract) SHA256() string {
	h := sha256.Sum256([]byte(c.Criteria + "|" + strings.Join(c.Choices, ",")))
	return hex.EncodeToString(h[:])
}
