package dae

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/imhttran/agentic-sop/decision"
)

// ProbeResult is one bounded compatibility attempt. Optional fields are
// pointers: nil means the endpoint did not report the value, never zero.
type ProbeResult struct {
	Candidate     Candidate          `json:"candidate"`
	Available     bool               `json:"available"`
	Provider      string             `json:"provider"`
	Model         string             `json:"model"`
	SchemaValid   bool               `json:"schema_valid"`
	Choice        string             `json:"choice,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	InputTokens   *int               `json:"input_tokens,omitempty"`
	OutputTokens  *int               `json:"output_tokens,omitempty"`
	UsageReported bool               `json:"usage_reported"`
	ElapsedMS     int64              `json:"elapsed_ms"`
	ErrorCategory string             `json:"error_category,omitempty"`
	ErrorDetail   string             `json:"error_detail,omitempty"`
}

// RunProbe performs exactly one provider attempt under the budget. It never
// retries and never substitutes a fallback. A failed attempt still consumes the
// request reservation made by perf.CheckRequestBudget. If the provider does not
// report token usage, the attempt is recorded as unreported so the next token
// check fails closed.
func RunProbe(ctx context.Context, budget *Budget, provider decision.Provider, req decision.DecisionRequest, candidate Candidate, timeout time.Duration) ProbeResult {
	result := ProbeResult{
		Candidate: candidate,
		Provider:  candidate.Provider,
		Model:     candidate.ID,
	}
	if err := req.Validate(); err != nil {
		result.ErrorCategory = "invalid_request"
		result.ErrorDetail = err.Error()
		return result
	}
	if len(req.Questions) != 1 {
		result.ErrorCategory = "invalid_request"
		result.ErrorDetail = fmt.Sprintf("DAE-001 expects exactly one question, got %d", len(req.Questions))
		return result
	}
	if provider == nil {
		result.ErrorCategory = "invalid_request"
		result.ErrorDetail = "provider is nil"
		return result
	}

	ctx = budget.Context(ctx)
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	if err := budget.CheckRequest(ctx); err != nil {
		result.ErrorCategory = "budget"
		result.ErrorDetail = err.Error()
		return result
	}

	start := time.Now()
	res, err := provider.Decide(ctx, req)
	result.ElapsedMS = time.Since(start).Milliseconds()
	if err != nil {
		result.ErrorCategory = classifyProbeError(err)
		result.ErrorDetail = err.Error()
		budget.RecordUsage(ctx, candidate.ID, 0, 0, false)
		return result
	}
	if err := res.Validate(); err != nil {
		result.ErrorCategory = "malformed_response"
		result.ErrorDetail = err.Error()
		budget.RecordUsage(ctx, candidate.ID, 0, 0, false)
		return result
	}

	q := req.Questions[0]
	answer, ok := res.Answers[q.ID]
	if !ok {
		result.ErrorCategory = "malformed_response"
		result.ErrorDetail = fmt.Sprintf("missing answer for question %q", q.ID)
		budget.RecordUsage(ctx, candidate.ID, 0, 0, false)
		return result
	}
	if answer.Type != decision.AnswerChoice || answer.Choice == "" || !q.Allows(answer.Choice) {
		result.ErrorCategory = "malformed_response"
		result.ErrorDetail = fmt.Sprintf("answer is not an allowed choice for %q", q.ID)
		budget.RecordUsage(ctx, candidate.ID, 0, 0, false)
		return result
	}

	result.SchemaValid = true
	result.Choice = answer.Choice
	result.Confidence = answer.Confidence
	result.Probabilities = answer.Probabilities
	if res.Provider != "" {
		result.Provider = res.Provider
	}
	if res.Model != "" {
		result.Model = res.Model
	}

	input := res.Usage.InputTokens
	output := res.Usage.OutputTokens
	reported := input > 0 || output > 0
	result.UsageReported = reported
	if reported {
		result.InputTokens = &input
		result.OutputTokens = &output
	}
	budget.RecordUsage(ctx, candidate.ID, input, output, reported)
	return result
}

func classifyProbeError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	var pe *decision.ProviderError
	if errors.As(err, &pe) {
		switch pe.Kind {
		case decision.KindInvalidRequest:
			return "invalid_request"
		case decision.KindUnavailable:
			return "unavailable"
		case decision.KindMalformedResponse:
			return "malformed_response"
		default:
			return "provider_error"
		}
	}
	switch {
	case errors.Is(err, decision.ErrUnavailable):
		return "unavailable"
	case errors.Is(err, decision.ErrMalformedResponse):
		return "malformed_response"
	case errors.Is(err, decision.ErrInvalidRequest):
		return "invalid_request"
	default:
		return "provider_error"
	}
}
