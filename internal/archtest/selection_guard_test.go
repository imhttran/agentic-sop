package archtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSelectionPredicateIsShared guards the MAOP-002 requirement that Next,
// NextBatch, HasRunnable and parallel.Select use the one domain predicate. It is
// a source guard: a caller that re-implements dependency/status selection or
// stops calling domain.EligibleTasks fails the check.
func TestSelectionPredicateIsShared(t *testing.T) {
	root := moduleRoot(t)
	scheduler := readSource(t, filepath.Join(root, "internal", "scheduler", "scheduler.go"))
	parallel := readSource(t, filepath.Join(root, "internal", "parallel", "parallel.go"))

	if got := strings.Count(scheduler, "domain.EligibleTasks"); got < 3 {
		t.Errorf("scheduler.go calls domain.EligibleTasks %d times, want at least 3 (Next, NextBatch, HasRunnable)", got)
	}
	if !strings.Contains(parallel, "domain.EligibleTasks") {
		t.Error("parallel.go does not delegate Select to domain.EligibleTasks")
	}
	for name, src := range map[string]string{"scheduler.go": scheduler, "parallel.go": parallel} {
		if strings.Contains(src, ".ResolveDependencies(") {
			t.Errorf("%s re-implements dependency selection; use domain.EligibleTasks", name)
		}
	}
}

func readSource(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}
