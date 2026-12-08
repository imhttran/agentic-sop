package cli

// MAOP-005 M14: persist analysis-path perf metrics and a compatible run trace.
//
// The analysis wave path previously attached an in-memory perf.Usage and wrote
// neither run metrics nor a trace. This file records, per analysis run:
//   - a perf.Run aggregate (per-workload wall-clock and per-worker token usage),
//   - a standard runtrace.Trace (schema-compatible, so `sop eval` fixtures and
//     the existing evaluator can consume it).
//
// It is observation-only: a write failure is diagnostic and never changes the
// analysis outcome. Measured zero usage stays distinct from unavailable usage
// (an absent per-worker entry), and partial measurements are preserved on
// cancellation, failure, or budget exhaustion because the caller writes them on
// every return path.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/model"
	"github.com/imhttran/agentic-sop/internal/orchestration"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/runtrace"
)

// analysisRunID returns a unique, path-safe run identity for one analysis run.
func analysisRunID(planID string) string {
	base := sanitizeRunID(planID)
	if base == "" {
		base = "analysis"
	}
	return base + "-analysis-" + strconv.FormatInt(time.Now().UnixNano(), 10)
}

// sanitizeRunID keeps run identities safe for a single path element.
func sanitizeRunID(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-.")
}

// mergeRunTokens adds one worker's usage to the run aggregate without
// double-counting: the analysis workers carry their own usage collectors, so this
// is the single place the per-worker records are summed.
func mergeRunTokens(run *perf.Run, byModel map[string]perf.Tokens) {
	if run == nil || len(byModel) == 0 {
		return
	}
	if run.Tokens == nil {
		run.Tokens = map[string]perf.Tokens{}
	}
	for m, t := range byModel {
		run.Tokens[m] = addTokenRecord(run.Tokens[m], t)
	}
}

func addTokenRecord(a, b perf.Tokens) perf.Tokens {
	a.Calls += b.Calls
	a.Input += b.Input
	a.Output += b.Output
	a.UnreportedCalls += b.UnreportedCalls
	return a
}

// analysisWaveEvents composes the observation-only orchestration events for one
// analysis wave, reusing the existing producer.
func analysisWaveEvents(ev orchestration.OrchestrateEvidence, cfg config.Config, started, finished time.Time) []runtrace.OrchestrationEvent {
	outcomes := make(map[string]orchestration.AssignmentOutcome, len(ev.Report.Outcomes))
	for _, o := range ev.Report.Outcomes {
		outcomes[o.AssignmentID] = o
	}
	workers := make([]runtrace.WorkerRun, 0, len(ev.Assignments))
	for i, asn := range ev.Assignments {
		class := ""
		if i < len(ev.Routes) {
			class = string(ev.Routes[i].Class)
		}
		out, found := outcomes[asn.AssignmentID]
		accepted := found && out.OK()
		acceptedReason, rejectedReason := "", ""
		if accepted {
			acceptedReason = string(out.Result.Status)
		} else if found {
			if out.Failure != orchestration.FailureNone {
				rejectedReason = string(out.Failure)
			} else {
				rejectedReason = string(out.Result.Status)
			}
		} else {
			rejectedReason = "missing outcome"
		}
		workers = append(workers, runtrace.WorkerRun{
			AssignmentID:   asn.AssignmentID,
			TaskID:         asn.TaskID,
			WorkerID:       asn.AssignmentID,
			ModelClass:     class,
			RoutingSource:  "policy",
			Provider:       cfg.Agent.Provider,
			Model:          cfg.Agent.Model,
			Started:        started,
			Completed:      finished,
			Accepted:       accepted,
			AcceptedReason: acceptedReason,
			RejectedReason: rejectedReason,
		})
	}
	term := orchestrationTermination(ev, nil)
	return runtrace.ComposeOrchestrationEvents(runtrace.OrchestrationRun{
		Workers: workers,
		Termination: runtrace.TerminationRun{
			Stage:       term.Stage,
			Kind:        term.Kind,
			Disposition: term.Disposition,
			Action:      term.Action,
			Reason:      term.Reason,
			Timestamp:   finished,
		},
	})
}

// writeAnalysisTrace persists a standard run trace for the analysis run. A
// failure is ignored (diagnostic only). Measured-zero versus unavailable usage is
// carried by the perf metrics, not invented here.
func writeAnalysisTrace(dir, runID string, cfg config.Config, started, completed time.Time, events []runtrace.OrchestrationEvent, runErr error) {
	runDir := filepath.Join(dir, stateDirName, "runs", runID)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return
	}
	execution := runtrace.Execution{
		Capability:    "plan",
		ModelClass:    string(model.ClassMedium),
		RoutingSource: "policy",
		Provider:      cfg.Agent.Provider,
		Model:         cfg.Agent.Model,
	}
	termination := runtrace.Termination{
		Stage:       "ANALYSIS",
		Kind:        "ANALYSIS_ONLY",
		Disposition: "PASSED",
	}
	if runErr != nil {
		termination.Disposition = "FAILED"
		termination.Reason = runtrace.OneLine(runErr.Error())
	}
	in := runtrace.Inputs{
		RunID:               runID,
		StartedAt:           started,
		CompletedAt:         completed,
		Execution:           execution,
		OrchestrationEvents: events,
		Termination:         termination,
		Budgets:             traceBudgets(),
	}
	_ = runtrace.Write(runDir, runtrace.Build(in))
}
