package dae

import "testing"

// TestNewProviderSelection proves the factory maps each supported provider and
// fails closed for anything else, without contacting an endpoint.
func TestNewProviderSelection(t *testing.T) {
	cases := []struct {
		provider string
		wantName string
		ok       bool
	}{
		{"clef", "clef", true},
		{"CLEF", "clef", true},
		{" nimble ", "nimble", true},
		{"nimble", "nimble", true},
		{"other", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		p, err := NewProvider(Candidate{ID: "exact-model", Provider: c.provider, Endpoint: "http://127.0.0.1:1"}, 0)
		if c.ok {
			if err != nil {
				t.Fatalf("provider %q: %v", c.provider, err)
			}
			if p == nil || p.Name() != c.wantName {
				t.Fatalf("provider %q: got %v, want name %q", c.provider, p, c.wantName)
			}
			continue
		}
		if err == nil {
			t.Fatalf("provider %q must fail closed", c.provider)
		}
	}
}
