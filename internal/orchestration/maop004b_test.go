package orchestration

// MAOP-004B: worker composition. These tests prove the AgentFactory seam builds
// a distinct agent per assignment, that a factory failure is an explicit no-agent
// outcome with no fallback, and that a panic or cancellation at one worker is
// recorded without discarding sibling outcomes.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/imhttran/agentic-sop/internal/agent"
)

// factoryAgent is a minimal agent whose behavior is selected per test.
type factoryAgent struct {
	status agent.OutcomeStatus
	panic  bool
	err    error
	calls  *int
	mu     *sync.Mutex
}

func (a *factoryAgent) Generate(_ context.Context, _ agent.Request) (agent.Response, error) {
	if a.mu != nil && a.calls != nil {
		a.mu.Lock()
		*a.calls++
		a.mu.Unlock()
	}
	if a.panic {
		panic("worker exploded")
	}
	if a.err != nil {
		return agent.Response{}, a.err
	}
	return agent.Response{Outcome: &agent.Outcome{Status: a.status}}, nil
}

// recordingFactory builds a fresh agent per unit and records the units.
type recordingFactory struct {
	mu     sync.Mutex
	units  []WorkUnit
	agents []agent.Agent
	build  func(unit WorkUnit) (agent.Agent, error)
}

func (f *recordingFactory) New(_ context.Context, unit WorkUnit) (agent.Agent, error) {
	f.mu.Lock()
	f.units = append(f.units, unit)
	f.mu.Unlock()
	if f.build != nil {
		return f.build(unit)
	}
	a := &factoryAgent{status: agent.OutcomeCompleted}
	f.mu.Lock()
	f.agents = append(f.agents, a)
	f.mu.Unlock()
	return a, nil
}

func TestAgentFactoryBuildsDistinctWorkers(t *testing.T) {
	f := &recordingFactory{}
	c := NewCoordinatorWithFactory(f)
	assignments := []WorkAssignment{
		validAssignment("a1", agent.Plan),
		validAssignment("a2", agent.Plan),
		validAssignment("a3", agent.Plan),
	}
	r := c.Run(context.Background(), ExecutionPolicy{Mode: ExecutionParallel, MaxConcurrency: 3}, assignments)
	if r.Completed != 3 {
		t.Fatalf("completed = %d, want 3 (%+v)", r.Completed, r.Outcomes)
	}
	if len(f.agents) != 3 {
		t.Fatalf("factory built %d agents, want one per assignment", len(f.agents))
	}
	seen := map[agent.Agent]bool{}
	for _, a := range f.agents {
		if seen[a] {
			t.Fatalf("factory returned a shared agent instance")
		}
		seen[a] = true
	}
}

func TestAgentFactoryErrorIsNoAgentAndDoesNotInvokeAnAgent(t *testing.T) {
	f := &recordingFactory{build: func(WorkUnit) (agent.Agent, error) {
		return nil, errors.New("workspace unavailable")
	}}
	c := NewCoordinatorWithFactory(f)
	r := c.Run(context.Background(), ExecutionPolicy{}, []WorkAssignment{validAssignment("a1", agent.Plan)})
	if len(r.Outcomes) != 1 || r.Outcomes[0].Failure != FailureNoAgent {
		t.Fatalf("outcome = %+v, want FailureNoAgent", r.Outcomes)
	}
	if r.Outcomes[0].Err == nil || !strings.Contains(r.Outcomes[0].Err.Error(), "workspace unavailable") {
		t.Fatalf("factory error not preserved: %v", r.Outcomes[0].Err)
	}
}

func TestWorkerPanicIsIsolated(t *testing.T) {
	f := &recordingFactory{build: func(unit WorkUnit) (agent.Agent, error) {
		if unit.TaskID == "task-a1" {
			return &factoryAgent{panic: true}, nil
		}
		return &factoryAgent{status: agent.OutcomeCompleted}, nil
	}}
	c := NewCoordinatorWithFactory(f)
	assignments := []WorkAssignment{
		validAssignment("a1", agent.Plan),
		validAssignment("a2", agent.Plan),
	}
	r := c.Run(context.Background(), ExecutionPolicy{Mode: ExecutionParallel, MaxConcurrency: 2}, assignments)
	if len(r.Outcomes) != 2 {
		t.Fatalf("outcomes = %d, want 2", len(r.Outcomes))
	}
	if r.Outcomes[0].Failure != FailurePanic {
		t.Errorf("panicking worker = %q, want %q", r.Outcomes[0].Failure, FailurePanic)
	}
	if r.Outcomes[1].Failure != FailureNone || r.Outcomes[1].Result.Status != agent.OutcomeCompleted {
		t.Errorf("sibling outcome = %+v, want a completed result", r.Outcomes[1])
	}
}

func TestWorkerCancellationIsRecorded(t *testing.T) {
	f := &recordingFactory{build: func(WorkUnit) (agent.Agent, error) {
		return &factoryAgent{err: context.Canceled}, nil
	}}
	c := NewCoordinatorWithFactory(f)
	r := c.Run(context.Background(), ExecutionPolicy{}, []WorkAssignment{validAssignment("a1", agent.Plan)})
	if len(r.Outcomes) != 1 || r.Outcomes[0].Failure != FailureCancelled {
		t.Fatalf("outcome = %+v, want FailureCancelled", r.Outcomes)
	}
}

func TestNewCoordinatorFixedAgentStillWorks(t *testing.T) {
	c := NewCoordinator(&factoryAgent{status: agent.OutcomeCompleted})
	r := c.Run(context.Background(), ExecutionPolicy{}, []WorkAssignment{validAssignment("a1", agent.Plan)})
	if r.Completed != 1 {
		t.Fatalf("fixed-agent compatibility path failed: %+v", r.Outcomes)
	}
}
