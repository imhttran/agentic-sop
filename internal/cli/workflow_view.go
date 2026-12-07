package cli

// MAOP-003 operator visibility.
//
// This file renders the orchestration workflow view from persisted records. It is
// strictly read-only: it reads the task store (through the caller) and the run
// trace artifact and never mutates a task, attempt, lifecycle state, run
// directory, or routing decision. It also never re-runs anything.
//
// Two distinct things are rendered separately and must never be confused:
//
//   - the authoritative internal/domain task status (the lifecycle verdict), and
//   - the analysis/worker attempt outcome (what an orchestrated analysis pass
//     observed), which never grants lifecycle authority.
//
// The orchestration graph itself is reconstructed by the existing
// runtrace.ReconstructOrchestrationGraph; this file adds no second graph
// implementation and no graph engine.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/domain"
	"github.com/imhttran/agentic-sop/internal/redact"
	"github.com/imhttran/agentic-sop/internal/runtrace"
)

// writeStatusTaskDetail renders the per-task workflow detail that the concise
// status line omits: dependencies, total attempts, workflow identity, work units,
// the blocked reason and its blocking predecessor, and per-analysis-attempt
// attribution. It prints only rows that apply, so a task with no orchestration
// history renders exactly as before.
func writeStatusTaskDetail(w io.Writer, task *domain.Task, tasks map[string]*domain.Task) {
	analysis := analysisAttempts(task)
	workers := mutatingWorkerAttempts(task)

	if len(task.DependencyIDs) > 0 {
		fmt.Fprintf(w, "  depends on: %s\n", strings.Join(task.DependencyIDs, ", "))
	}
	if n := len(task.Attempts); n > 0 {
		fmt.Fprintf(w, "  attempts: %d\n", n)
	}

	// Workflow identity comes from the durable attribution recorded on an attempt.
	// When analysis attempts exist but carry no workflow identity (a legacy record),
	// say so explicitly rather than invent one.
	if wf := taskWorkflowID(task); wf != "" {
		fmt.Fprintf(w, "  workflow: %s\n", redactText(wf))
	} else if len(analysis) > 0 || len(workers) > 0 {
		fmt.Fprintln(w, "  workflow: unavailable")
	}

	// The authoritative blocked reason and its recorded detail, when the domain
	// marked the task blocked. This is the lifecycle verdict, not an attempt outcome.
	if task.BlockedReason != domain.NO_REASON {
		fmt.Fprintf(w, "  blocked: %s\n", task.BlockedReason)
		if detail := strings.TrimSpace(task.BlockedDetail); detail != "" {
			fmt.Fprintf(w, "  blocked detail: %s\n", redactText(detail))
		}
	}

	// Blocking predecessors are resolved through the existing domain dependency
	// semantics; this is the same authority the scheduler consults, never a second
	// graph or a hand-computed guess.
	if task.Status == domain.BLOCKED || task.BlockedReason == domain.DEPENDENCIES_INCOMPLETE {
		if unmet, _ := task.ResolveDependencies(tasks); len(unmet) > 0 {
			for _, dep := range unmet {
				fmt.Fprintf(w, "  blocking: %s (requires %s)\n", dep.TaskID, dep.RequiredStatus)
			}
		}
	}

	if len(analysis) == 0 && len(workers) == 0 {
		return
	}
	lifecycle := len(task.Attempts) - len(analysis) - len(workers)
	line := fmt.Sprintf("  attempt breakdown: lifecycle=%d analysis=%d", lifecycle, len(analysis))
	if len(workers) > 0 {
		line += fmt.Sprintf(" worker=%d", len(workers))
	}
	fmt.Fprintln(w, line)
	units := workUnitIDs(append(append([]domain.Attempt(nil), analysis...), workers...))
	if len(units) > 0 {
		fmt.Fprintf(w, "  work units: %s\n", strings.Join(units, ", "))
	}
	for _, a := range analysis {
		writeAnalysisAttempt(w, a)
	}
	for _, a := range workers {
		writeWorkerAttempt(w, a)
	}
}

// analysisAttempts returns the attempts recorded in the reserved analysis
// namespace: an explicit work-unit identity or an attempt number at or above
// analysisAttemptBase. Lifecycle attempts (empty work unit, low number) are
// excluded, so the two kinds stay distinguishable.
func analysisAttempts(task *domain.Task) []domain.Attempt {
	var out []domain.Attempt
	for _, a := range task.Attempts {
		if a.Number >= workerAttemptBase {
			continue
		}
		if a.WorkUnitID != "" || a.Number >= analysisAttemptBase {
			out = append(out, a)
		}
	}
	return out
}

// taskWorkflowID returns the first durable workflow identity recorded on any
// attempt, or the empty string when none was attributed.
func taskWorkflowID(task *domain.Task) string {
	for _, a := range task.Attempts {
		if wf := strings.TrimSpace(a.WorkflowID); wf != "" {
			return wf
		}
	}
	return ""
}

// workUnitIDs returns the distinct, sorted work-unit identities across attempts.
func workUnitIDs(attempts []domain.Attempt) []string {
	seen := make(map[string]bool, len(attempts))
	var out []string
	for _, a := range attempts {
		id := strings.TrimSpace(a.WorkUnitID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// mutatingWorkerAttempts returns the attempts recorded by the MAOP-004C mutating
// worker namespace. They are claims, never lifecycle transitions.
func mutatingWorkerAttempts(task *domain.Task) []domain.Attempt {
	var out []domain.Attempt
	for _, a := range task.Attempts {
		if a.Number >= workerAttemptBase {
			out = append(out, a)
		}
	}
	return out
}

// writeWorkerAttempt renders a mutating worker claim and its workspace.
func writeWorkerAttempt(w io.Writer, a domain.Attempt) {
	outcome := strings.TrimSpace(a.Outcome)
	if outcome == "" {
		outcome = "unknown"
	}
	fmt.Fprintf(w, "  worker attempt %d: %s", a.Number, outcome)
	if ws := strings.TrimSpace(a.Worktree); ws != "" {
		fmt.Fprintf(w, " workspace=%s", redactText(ws))
	}
	if code := strings.TrimSpace(a.FailureCode); code != "" {
		fmt.Fprintf(w, " failure=%s", code)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "    timing: started=%s finished=%s duration=%s\n",
		timeOrUnavailable(a.StartedAt), timeOrUnavailable(a.FinishedAt), durationOrUnavailable(a))
	if reason := strings.TrimSpace(a.Reason); reason != "" {
		fmt.Fprintf(w, "    reason: %s\n", redactText(reason))
	}
	if len(a.Evidence) > 0 {
		ev := make([]string, 0, len(a.Evidence))
		for _, e := range a.Evidence {
			ev = append(ev, redactText(e))
		}
		fmt.Fprintf(w, "    evidence: %s\n", strings.Join(ev, ", "))
	}
}

// writeAnalysisAttempt renders one analysis attempt's outcome and attribution.
// Missing attribution (legacy rows, empty fields, zero times) renders explicit
// "unavailable"/"unknown" markers; nothing is synthesized.
func writeAnalysisAttempt(w io.Writer, a domain.Attempt) {
	outcome := strings.TrimSpace(a.Outcome)
	if outcome == "" {
		outcome = "unknown"
	}
	fmt.Fprintf(w, "  analysis attempt %d: %s", a.Number, outcome)
	for _, field := range []struct{ name, value string }{
		{"role", a.Role},
		{"capability", a.Capability},
		{"provider", a.Provider},
		{"model", a.Model},
		{"locality", a.Locality},
		{"unit", a.WorkUnitID},
		{"worktree", a.Worktree},
	} {
		if v := strings.TrimSpace(field.value); v != "" {
			fmt.Fprintf(w, " %s=%s", field.name, redactText(v))
		}
	}
	if code := strings.TrimSpace(a.FailureCode); code != "" {
		fmt.Fprintf(w, " failure=%s", code)
	}
	fmt.Fprintln(w)

	fmt.Fprintf(w, "    timing: started=%s finished=%s duration=%s\n",
		timeOrUnavailable(a.StartedAt), timeOrUnavailable(a.FinishedAt), durationOrUnavailable(a))
	if reason := strings.TrimSpace(a.Reason); reason != "" {
		fmt.Fprintf(w, "    reason: %s\n", redactText(reason))
	}
	if len(a.Evidence) > 0 {
		ev := make([]string, 0, len(a.Evidence))
		for _, e := range a.Evidence {
			ev = append(ev, redactText(e))
		}
		fmt.Fprintf(w, "    evidence: %s\n", strings.Join(ev, ", "))
	}
}

// writeOrchestrationGraph reconstructs and renders the orchestration graph from an
// already-parsed trace. It renders nothing when the trace carries no orchestration
// events, so a serial (non-orchestrated) run's report is byte-for-byte unchanged.
// It reuses runtrace.ReconstructOrchestrationGraph and adds no graph engine.
func writeOrchestrationGraph(w io.Writer, t runtrace.Trace) {
	if len(t.OrchestrationEvents) == 0 {
		return
	}
	g := runtrace.ReconstructOrchestrationGraph(t)
	if len(g.Nodes) == 0 {
		return
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Orchestration graph:")
	fmt.Fprintf(w, "  %-14s %d (%s)\n", "Nodes:", len(g.Nodes), graphKindSummary(g.Nodes))
	fmt.Fprintf(w, "  %-14s %d\n", "Edges:", len(g.Edges))

	for _, n := range g.Nodes {
		if n.Label != "" {
			fmt.Fprintf(w, "  %s (%s)\n", n.ID, redactText(n.Label))
		} else {
			fmt.Fprintf(w, "  %s\n", n.ID)
		}
	}
	if len(g.Edges) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "  Edges:")
		for _, e := range g.Edges {
			if e.Kind != "" {
				fmt.Fprintf(w, "    %s -> %s [%s]\n", e.From, e.To, e.Kind)
				continue
			}
			fmt.Fprintf(w, "    %s -> %s\n", e.From, e.To)
		}
	}
}

// graphKindSummary renders the node counts by kind in a stable order.
func graphKindSummary(nodes []runtrace.GraphNode) string {
	counts := map[runtrace.GraphNodeKind]int{}
	for _, n := range nodes {
		counts[n.Kind]++
	}
	var parts []string
	for _, k := range []runtrace.GraphNodeKind{
		runtrace.NodeTask,
		runtrace.NodeAssignment,
		runtrace.NodeWorker,
		runtrace.NodeModelClass,
		runtrace.NodeProviderModel,
		runtrace.NodeResult,
		runtrace.NodeIntegration,
		runtrace.NodeVerification,
		runtrace.NodeTermination,
	} {
		if n := counts[k]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s=%d", k, n))
		}
	}
	return strings.Join(parts, " ")
}

// redactText applies the existing model-input redaction chokepoint before any
// persisted free text reaches stdout.
func redactText(s string) string { return redact.ModelInput(s, os.Environ()) }

// timeOrUnavailable renders a timestamp or the explicit "unavailable" marker when
// the record carries none, so a missing value is never shown as a real time.
func timeOrUnavailable(t time.Time) string {
	if t.IsZero() {
		return "unavailable"
	}
	return t.UTC().Format(time.RFC3339)
}

// durationOrUnavailable renders the recorded duration, or derives it from the
// timestamps when they exist, or reports "unavailable" when neither is present.
func durationOrUnavailable(a domain.Attempt) string {
	if !a.StartedAt.IsZero() && !a.FinishedAt.IsZero() {
		return a.FinishedAt.Sub(a.StartedAt).String()
	}
	if a.Duration > 0 {
		return a.Duration.String()
	}
	return "unavailable"
}

// writeOrchestrationTraceReport renders a reportable orchestration run that has no
// report.json (the `sop orchestrate` path persists state.json and trace.json only).
// It is a read-only fallback: it renders the existing trace and graph and returns
// true only when the run actually carries orchestration events, so a run with no
// report and no orchestration evidence still reports "no report" as before.
func writeOrchestrationTraceReport(w io.Writer, runDir string) bool {
	data, err := os.ReadFile(filepath.Join(runDir, runtrace.FileName))
	if err != nil {
		return false
	}
	var t runtrace.Trace
	if err := json.Unmarshal(data, &t); err != nil {
		return false
	}
	if len(t.OrchestrationEvents) == 0 {
		return false
	}
	writeTraceReport(w, runDir)
	return true
}
