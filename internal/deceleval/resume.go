package deceleval

// Exact resume support for the DAE held-out runner.
//
// A resume continues a partial attempt log without re-dispatching completed
// attempts. The identity is (candidate, split, case, repetition); the corpus and
// configuration are validated against the frozen split and authorized candidate
// set. This is pure logic: no provider, budget, or network code.

import (
	"fmt"
	"strconv"
)

// DAEAttemptIdentity is the exact identity of one DAE attempt.
type DAEAttemptIdentity struct {
	CandidateID string
	Split       string
	CaseID      string
	Repetition  int
}

// Identity returns the exact identity of an attempt.
func (a DAEAttempt) Identity() DAEAttemptIdentity {
	return DAEAttemptIdentity{
		CandidateID: a.CandidateID,
		Split:       a.Split,
		CaseID:      a.CaseID,
		Repetition:  a.Repetition,
	}
}

// Key is the canonical string form of the identity.
func (i DAEAttemptIdentity) Key() string {
	return i.CandidateID + "|" + i.Split + "|" + i.CaseID + "|" + strconv.Itoa(i.Repetition)
}

// ResumeItem is one missing attempt to dispatch.
type ResumeItem struct {
	Candidate  DAECandidate
	Case       Scenario
	Repetition int
}

// DAEConsumption is the accounted consumption of a set of attempts.
type DAEConsumption struct {
	Requests       int
	InputTokens    int
	OutputTokens   int
	MachineSeconds float64
}

// TotalConsumption sums the recorded consumption of attempts.
func TotalConsumption(attempts []DAEAttempt) DAEConsumption {
	c := DAEConsumption{Requests: len(attempts)}
	for _, a := range attempts {
		if a.InputTokens != nil {
			c.InputTokens += *a.InputTokens
		}
		if a.OutputTokens != nil {
			c.OutputTokens += *a.OutputTokens
		}
		c.MachineSeconds += float64(a.ElapsedMS) / 1000
	}
	return c
}

// ValidateResumeAttempts verifies that recorded attempts match the frozen split,
// corpus, and authorized candidates, and rejects duplicate identities.
func ValidateResumeAttempts(split string, cases []Scenario, candidates []DAECandidate, repetitions int, attempts []DAEAttempt) error {
	caseByID := make(map[string]Scenario, len(cases))
	for _, s := range cases {
		caseByID[s.ID] = s
	}
	candSet := make(map[string]bool, len(candidates))
	for _, c := range candidates {
		candSet[c.ID] = true
	}
	seen := make(map[string]bool, len(attempts))
	for _, a := range attempts {
		if a.Split != split {
			return fmt.Errorf("deceleval: attempt %s split %q does not match %q", a.CaseID, a.Split, split)
		}
		sc, ok := caseByID[a.CaseID]
		if !ok {
			return fmt.Errorf("deceleval: attempt case %q is not in the frozen split", a.CaseID)
		}
		if string(sc.Expected.Action) != a.ExpectedAction {
			return fmt.Errorf("deceleval: attempt %s expected %q does not match frozen %q", a.CaseID, a.ExpectedAction, string(sc.Expected.Action))
		}
		if sc.Category != a.Category {
			return fmt.Errorf("deceleval: attempt %s category %q does not match frozen %q", a.CaseID, a.Category, sc.Category)
		}
		if a.Repetition < 1 || a.Repetition > repetitions {
			return fmt.Errorf("deceleval: attempt %s repetition %d outside 1..%d", a.CaseID, a.Repetition, repetitions)
		}
		if !candSet[a.CandidateID] {
			return fmt.Errorf("deceleval: attempt candidate %q is not authorized", a.CandidateID)
		}
		key := a.Identity().Key()
		if seen[key] {
			return fmt.Errorf("deceleval: duplicate execution identity %s", key)
		}
		seen[key] = true
	}
	return nil
}

// MissingResumeItems returns the exact missing attempts in authorization
// candidate order, corpus case order, and repetition order.
func MissingResumeItems(split string, cases []Scenario, candidates []DAECandidate, repetitions int, attempts []DAEAttempt) []ResumeItem {
	done := make(map[string]bool, len(attempts))
	for _, a := range attempts {
		done[a.Identity().Key()] = true
	}
	var out []ResumeItem
	for _, c := range candidates {
		for _, sc := range cases {
			for rep := 1; rep <= repetitions; rep++ {
				id := DAEAttemptIdentity{CandidateID: c.ID, Split: split, CaseID: sc.ID, Repetition: rep}
				if done[id.Key()] {
					continue
				}
				out = append(out, ResumeItem{Candidate: c, Case: sc, Repetition: rep})
			}
		}
	}
	return out
}
