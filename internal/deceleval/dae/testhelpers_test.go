package dae

import (
	"context"

	"github.com/imhttran/agentic-sop/decision"
)

type fakeProvider struct {
	calls     int
	available bool
	result    decision.DecisionResult
	err       error
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Available(context.Context) bool { return f.available }

func (f *fakeProvider) Decide(context.Context, decision.DecisionRequest) (decision.DecisionResult, error) {
	f.calls++
	return f.result, f.err
}

func testRequest() decision.DecisionRequest {
	return decision.DecisionRequest{
		State: "The build fails with a scoped compiler error.",
		Questions: []decision.Question{{
			ID:       "failure-disposition",
			Type:     decision.QuestionChoice,
			Criteria: "Classify the failure.",
			Choices:  []string{"AUTO_FIX", "BLOCK"},
		}},
	}
}

func testResult(choice string, input, output int) decision.DecisionResult {
	confidence := 0.8
	return decision.DecisionResult{
		Provider: "fake",
		Model:    "fake-model",
		Answers: map[string]decision.Answer{
			"failure-disposition": {
				Type:          decision.AnswerChoice,
				Choice:        choice,
				Confidence:    &confidence,
				Probabilities: map[string]float64{"AUTO_FIX": 0.8, "BLOCK": 0.2},
			},
		},
		Usage: decision.Usage{InputTokens: input, OutputTokens: output},
	}
}
