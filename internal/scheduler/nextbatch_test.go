package scheduler

import (
	"context"
	"testing"

	"github.com/imhttran/agentic-sop/internal/domain"
)

func TestNextBatchIsReadOnlyAndSelectsIndependentEligibleTasks(t *testing.T) {
	store := &fakeStore{tasks: []*domain.Task{
		task("A", domain.PLANNED),
		task("B", domain.PLANNED, "A"),
		task("C", domain.READY),
		task("D", domain.DONE),
	}}
	got, err := New(store).NextBatch(context.Background(), 10)
	if err != nil {
		t.Fatalf("NextBatch failed: %v", err)
	}
	if len(got) != 2 || got[0].ID != "A" || got[1].ID != "C" {
		t.Fatalf("NextBatch = %v, want [A C]", []string{got[0].ID, got[1].ID})
	}
	if store.saves != 0 {
		t.Errorf("NextBatch wrote %d times; it must be read-only", store.saves)
	}
	if store.tasks[0].Status != domain.PLANNED || store.tasks[2].Status != domain.READY {
		t.Errorf("NextBatch changed a task status: %v", []domain.TaskStatus{store.tasks[0].Status, store.tasks[2].Status})
	}
}

func TestNextBatchIgnoresActiveAndBlockedTasks(t *testing.T) {
	store := &fakeStore{tasks: []*domain.Task{
		task("A", domain.IMPLEMENTING),
		task("B", domain.PLANNED),
		task("C", domain.BLOCKED),
	}}
	got, err := New(store).NextBatch(context.Background(), 5)
	if err != nil {
		t.Fatalf("NextBatch failed: %v", err)
	}
	if len(got) != 1 || got[0].ID != "B" {
		t.Fatalf("NextBatch = %+v, want only B", got)
	}
	if store.saves != 0 {
		t.Errorf("NextBatch saved; it must not promote or requeue")
	}
}

func TestNextBatchNonPositiveReturnsNothing(t *testing.T) {
	store := &fakeStore{tasks: []*domain.Task{task("A", domain.PLANNED)}}
	for _, n := range []int{0, -1} {
		got, err := New(store).NextBatch(context.Background(), n)
		if err != nil || len(got) != 0 {
			t.Errorf("NextBatch(%d) = %v, %v; want empty", n, got, err)
		}
	}
}
