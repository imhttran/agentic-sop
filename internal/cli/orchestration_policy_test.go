package cli

import (
	"testing"

	"github.com/imhttran/agentic-sop/internal/config"
)

func TestOrchestrationExecutionPolicyAliasesMaxParallelTasks(t *testing.T) {
	cfg := config.Config{}
	cfg.Orchestration.MaxParallelTasks = 2
	if got := orchestrationExecutionPolicy(cfg).MaxConcurrency; got != 2 {
		t.Fatalf("max_parallel_tasks alias = %d, want 2", got)
	}
	cfg.Orchestration.MaxConcurrency = 3
	if got := orchestrationExecutionPolicy(cfg).MaxConcurrency; got != 3 {
		t.Fatalf("max_concurrency should be canonical = %d, want 3", got)
	}
}
