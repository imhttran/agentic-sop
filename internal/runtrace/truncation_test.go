package runtrace

import (
	"testing"
	"time"

	"github.com/imhttran/agentic-sop/internal/activity"
)

func TestCollectorRecordsDroppedIterations(t *testing.T) {
	c := NewCollector(time.Now)
	for i := 0; i < maxIterations+3; i++ {
		c.Emit(activity.Event{Stage: activity.StageDiscover, Action: "read"})
	}
	if got := len(c.Iterations()); got != maxIterations {
		t.Errorf("recorded iterations = %d, want the %d-event bound", got, maxIterations)
	}
	if got := c.Dropped(); got != 3 {
		t.Errorf("dropped iterations = %d, want 3", got)
	}
}

func TestBuildCarriesIterationsTruncated(t *testing.T) {
	tr := Build(Inputs{IterationsTruncated: true})
	if tr.SchemaVersion != SchemaVersion {
		t.Errorf("schema version = %d, want %d", tr.SchemaVersion, SchemaVersion)
	}
	if !tr.IterationsTruncated {
		t.Error("Build dropped the explicit iteration-truncation flag")
	}
}

func TestNilCollectorIsSafe(t *testing.T) {
	var c *Collector
	if c.Dropped() != 0 || len(c.Iterations()) != 0 || c.Mutations() != 0 {
		t.Error("nil collector must be a safe zero")
	}
}
