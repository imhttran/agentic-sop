package orchestration

import "testing"

func TestEffectiveActiveWorkersClampsToMaxWorkers(t *testing.T) {
	budget := OrchestrationBudget{MaxWorkers: 2, MaxActiveWorkers: 4, MaxAssignments: 8}
	policy := ExecutionPolicy{Mode: ExecutionParallel, MaxConcurrency: 4}
	if got := EffectiveActiveWorkers(budget, policy); got != 2 {
		t.Fatalf("EffectiveActiveWorkers = %d, want 2 (MaxWorkers clamp)", got)
	}
	policy.MaxConcurrency = 1
	if got := EffectiveActiveWorkers(budget, policy); got != 1 {
		t.Fatalf("EffectiveActiveWorkers = %d, want 1 (MaxConcurrency tighter)", got)
	}
}
