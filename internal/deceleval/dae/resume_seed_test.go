package dae

import (
	"strings"
	"testing"
)

func TestResumeSeedValidate(t *testing.T) {
	ok := ResumeSeed{Requests: 1, AttemptsSHA256: strings.Repeat("a", 64)}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid seed rejected: %v", err)
	}
	bad := []ResumeSeed{
		{Requests: 0, AttemptsSHA256: strings.Repeat("a", 64)},
		{Requests: 1, MachineSeconds: -1, AttemptsSHA256: strings.Repeat("a", 64)},
		{Requests: 1, AttemptsSHA256: "short"},
	}
	for _, b := range bad {
		if err := b.Validate(); err == nil {
			t.Fatalf("expected an error for %+v", b)
		}
	}
}

func TestAuthorizationRejectsResumeSeedAboveConsumed(t *testing.T) {
	a := testAuth()
	a.ResumeSeed = &ResumeSeed{Requests: a.Consumed.Requests + 1, AttemptsSHA256: strings.Repeat("a", 64)}
	if err := a.Validate(); err == nil {
		t.Fatal("a resume seed above historical consumption must fail closed")
	}
}
