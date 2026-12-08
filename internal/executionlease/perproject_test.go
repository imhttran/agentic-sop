package executionlease

import "testing"

// TestExecutionLeaseIsPerProject proves the lease is project-relative and never
// global: two projects execute independently, and releasing one leaves the other
// untouched (proposal section 6 test 7). The lease lives at
// <project>/.agent-sdlc/state.exec.lock, so the exclusion scope is one checkout.
func TestExecutionLeaseIsPerProject(t *testing.T) {
	projectA := newProject(t)
	projectB := newProject(t)

	heldA, err := Acquire(projectA, Owner{Kind: KindRun, TaskID: "A"})
	if err != nil {
		t.Fatalf("acquire A: %v", err)
	}
	defer heldA.Release()

	heldB, err := Acquire(projectB, Owner{Kind: KindRun, TaskID: "B"})
	if err != nil {
		t.Fatalf("acquire B while A is held = %v, want independence", err)
	}
	defer heldB.Release()

	stateA, err := Read(projectA)
	if err != nil || !stateA.Present || stateA.Owner.TaskID != "A" {
		t.Fatalf("project A lease = %+v, %v; want A unaffected by B", stateA, err)
	}
	stateB, err := Read(projectB)
	if err != nil || !stateB.Present || stateB.Owner.TaskID != "B" {
		t.Fatalf("project B lease = %+v, %v; want B", stateB, err)
	}

	heldA.Release()
	if _, err := Acquire(projectA, Owner{Kind: KindRun, TaskID: "A2"}); err != nil {
		t.Fatalf("re-acquire A after release = %v, want a free project", err)
	}
	stateB, err = Read(projectB)
	if err != nil || !stateB.Present || stateB.Owner.TaskID != "B" {
		t.Fatalf("project B lease after A release = %+v, %v; want B still held", stateB, err)
	}
}
