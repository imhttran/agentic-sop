package dae

// Provider construction for the DAE-002 evaluation runner.
//
// This is evaluation-only. It constructs the existing clef or nimble provider
// for one candidate using the transport DAE-001 verified (SystemOne) and never
// falls back to another provider or model. It is not a production adapter and
// registers no provider.

import (
	"fmt"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/decision"
	"github.com/imhttran/agentic-sop/internal/decisionadapter/providers/clef"
	"github.com/imhttran/agentic-sop/internal/decisionadapter/providers/nimble"
)

// NewProvider builds the existing provider for one candidate. The provider and
// endpoint come from the candidate; the transport is the SystemOne transport
// DAE-001 verified. An unsupported provider fails closed.
func NewProvider(c Candidate, timeout time.Duration) (decision.Provider, error) {
	switch strings.ToLower(strings.TrimSpace(c.Provider)) {
	case "clef":
		return clef.New(clef.Config{
			BaseURL:   c.Endpoint,
			Model:     c.ID,
			Timeout:   timeout,
			Enable:    true,
			Transport: clef.TransportSystemOne,
		}, nil), nil
	case "nimble":
		return nimble.New(nimble.Config{
			BaseURL:   c.Endpoint,
			Model:     c.ID,
			Timeout:   timeout,
			Transport: nimble.TransportSystemOne,
		}, nil), nil
	default:
		return nil, fmt.Errorf("dae: unsupported provider %q for candidate %q", c.Provider, c.ID)
	}
}
