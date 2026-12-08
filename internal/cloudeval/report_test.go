package cloudeval

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func floatp(v float64) *float64 { return &v }

func TestReportWritesPareto(t *testing.T) {
	metrics := []Metrics{
		{
			Model: "A", Attempted: 1, Accepted: 1, CostPerSuccess: floatp(1.0),
			ByDimension: map[Dimension]DimMetrics{DimensionImplementation: {Attempted: 1, Accepted: 1, Score: 1.0}},
		},
		{
			Model: "B", Attempted: 1, Accepted: 1, CostPerSuccess: floatp(0.5),
			ByDimension: map[Dimension]DimMetrics{DimensionImplementation: {Attempted: 1, Accepted: 1, Score: 0.8}},
		},
		{
			Model: "C", Attempted: 1, Accepted: 1, CostPerSuccess: floatp(2.0),
			ByDimension: map[Dimension]DimMetrics{DimensionImplementation: {Attempted: 1, Accepted: 1, Score: 0.5}},
		},
	}
	frontier, dominated := pareto(metrics)
	if !frontier["A"] || !frontier["B"] || frontier["C"] {
		t.Fatalf("frontier = %v, want A and B only", frontier)
	}
	if !contains(dominated["C"], "B") {
		t.Fatalf("C dominated by %v, want B", dominated["C"])
	}
	dir := t.TempDir()
	if err := WriteStageReport(dir, StageSmoke, "abc123", LaneAConfigRevision, ProgramBudget(), metrics, nil); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"summary-smoke.json", "run-smoke.json", "REPORT-smoke.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s missing: %v", name, err)
		}
	}
	md, err := os.ReadFile(filepath.Join(dir, "REPORT-smoke.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "Frontier") || !strings.Contains(string(md), "Capability vs cost") {
		t.Fatalf("report missing Pareto section:\n%s", md)
	}
	if !strings.Contains(string(md), "No recommendation is made here") {
		t.Fatal("stage report must not make a final recommendation")
	}
	run, err := os.ReadFile(filepath.Join(dir, "run-smoke.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(run), "harness_config_revision") || !strings.Contains(string(run), LaneAConfigRevision) {
		t.Fatalf("run evidence does not attribute the harness configuration:\n%s", run)
	}
}

func TestReportUnmeasuredCostIsNotZero(t *testing.T) {
	metrics := []Metrics{{Model: "A", Attempted: 1, Accepted: 0, UnmeasuredCost: 1, ByDimension: map[Dimension]DimMetrics{}}}
	md := renderMarkdown(StageSmoke, "abc", ProgramBudget(), metrics)
	if strings.Contains(md, "$0.0000") {
		t.Fatal("unmeasured cost must render as -, not $0.0000")
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
