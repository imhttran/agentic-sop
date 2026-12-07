package domain

import "sort"

// IsBlockedSelectable reports whether a BLOCKED task is a candidate for
// recovery selection: it is BLOCKED, still recoverable through the existing
// requeue path (IsBlockedRecoverable, i.e. it has retry budget left), and every
// dependency it declares is satisfied. It is the single definition of "safe to
// re-evaluate" for recovery: the scheduler may only pick a BLOCKED task up again
// when doing so cannot bypass dependency ordering and cannot loop forever, and
// the pick is always executed through the existing Requeue path, so this
// predicate neither changes, duplicates, nor bypasses Requeue's budget
// accounting.
//
// A BLOCKED task with an unsatisfied dependency is not selectable, and neither
// is a terminally exhausted BLOCKED task (IsTerminalBlocked). Non-BLOCKED
// statuses are never selectable this way.
func (t *Task) IsBlockedSelectable(tasks map[string]*Task) bool {
	if !t.IsBlockedRecoverable() {
		return false
	}
	_, satisfied := t.ResolveDependencies(tasks)
	return satisfied
}

// EligibleTask reports whether task may be selected for execution: it is
// PLANNED or READY, and every dependency is satisfied. It is a pure predicate
// over caller-supplied task data; it performs no I/O and changes no state.
//
// Next adds its own promotion constraints (PLANNED and CanTransitionTo(READY))
// on top of this predicate, and NextBatch deliberately does not promote.
func EligibleTask(task *Task, byID map[string]*Task) bool {
	if task == nil {
		return false
	}
	switch task.Status {
	case PLANNED, READY:
	default:
		return false
	}
	if _, satisfied := task.ResolveDependencies(byID); !satisfied {
		return false
	}
	return true
}

// EligibleTasks returns the eligible tasks in deterministic lowest-ID order. A
// max of 0 returns every eligible task; a positive max bounds the result. A
// negative max is treated as 0 (no limit), so callers that require a strict
// lower bound must reject it before calling.
//
// This is the single selection predicate used by the scheduler's Next,
// NextBatch, HasRunnable, and the parallel package's Select. Keeping it here
// avoids a parallel -> scheduler import and prevents the four callers from
// drifting.
func EligibleTasks(tasks []*Task, max int) []*Task {
	byID := make(map[string]*Task, len(tasks))
	for _, task := range tasks {
		if task != nil {
			byID[task.ID] = task
		}
	}

	eligible := make([]*Task, 0, len(tasks))
	for _, task := range tasks {
		if EligibleTask(task, byID) {
			eligible = append(eligible, task)
		}
	}
	sort.Slice(eligible, func(i, j int) bool { return eligible[i].ID < eligible[j].ID })

	if max > 0 && len(eligible) > max {
		eligible = eligible[:max]
	}
	return eligible
}
