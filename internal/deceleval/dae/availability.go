package dae

// Evaluation-only availability opt-in.
//
// A cloud model served through Ollama may be resolvable by /api/show yet absent
// from /api/tags (which is what the clef and nimble providers list for
// availability). An explicitly authorized evaluation candidate may therefore be
// dispatched without the listing pre-check; the request itself still fails
// closed if the model cannot serve. This changes no production provider.

import (
	"context"

	"github.com/imhttran/agentic-sop/decision"
)

// CheckAvailability reports whether a candidate should be dispatched. When
// assumeAvailable is true the endpoint's model listing is not consulted; this is
// an evaluation-only opt-in and never disables fail-closed request handling. A
// nil provider is never available.
func CheckAvailability(ctx context.Context, provider decision.Provider, assumeAvailable bool) bool {
	if provider == nil {
		return false
	}
	if assumeAvailable {
		return true
	}
	return provider.Available(ctx)
}
