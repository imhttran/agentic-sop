package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/failure"
	"github.com/imhttran/agentic-sop/internal/model"
	"github.com/imhttran/agentic-sop/internal/outcome"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/quality"
	"github.com/imhttran/agentic-sop/internal/review"
	runpkg "github.com/imhttran/agentic-sop/internal/run"
)

// runReport prints a concise, CI-friendly summary of a completed run from its
// persisted report.json. With no argument it reports the most recent run. This
// is the informational PR output: build/test results, review findings by
// severity, and the final gate.
func runReport(args []string, stdout, stderr io.Writer, getwd func() (string, error)) int {
	detailed := false
	decisions := false
	format := "text"
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--detailed":
			detailed = true
		case a == "--decisions":
			decisions = true
		case a == "--format":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "usage: sop report [run-id] [--detailed] | sop report --decisions [--format text|json]")
				return exitUsage
			}
			i++
			format = args[i]
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		default:
			rest = append(rest, a)
		}
	}
	if format != "text" && format != "json" {
		fmt.Fprintln(stderr, "report: unknown --format (want text or json)")
		return exitUsage
	}

	// Decision telemetry (TEL-006): an opt-in, project-wide, read-only aggregate of
	// the decisions SOP recorded. It takes no run id and never touches execution.
	if decisions {
		if len(rest) > 0 {
			fmt.Fprintln(stderr, "usage: sop report --decisions [--format text|json]")
			return exitUsage
		}
		dir, ok := projectDir(getwd, stderr)
		if !ok {
			return exitError
		}
		return runReportDecisions(dir, format == "json", stdout, stderr)
	}

	if len(rest) > 1 {
		fmt.Fprintln(stderr, "usage: sop report [run-id] [--detailed]")
		return exitUsage
	}

	dir, ok := projectDir(getwd, stderr)
	if !ok {
		return exitError
	}

	// The response shape: the explicit --detailed flag wins; otherwise the configured
	// default (concise unless output.responses: detailed). A missing or unreadable
	// configuration leaves the concise default.
	if !detailed {
		if cfg, err := loadConfigOrDefault(dir); err == nil {
			detailed = cfg.ResponsesDetailed()
		}
	}

	runsRoot := filepath.Join(dir, stateDirName, "runs")
	id := ""
	if len(rest) == 1 {
		id = rest[0]
	} else {
		latest, err := latestRun(runsRoot)
		if err != nil {
			fmt.Fprintf(stderr, "report: %v\n", err)
			return exitError
		}
		id = latest
	}
	if id == "" {
		fmt.Fprintln(stderr, "report: no runs found")
		return exitError
	}

	// A NOT_REQUIRED disposition supersedes any earlier run report for the task, so it
	// is rendered first and stands alone for a task skipped before it ever ran.
	disposed := writeNotRequiredReport(stdout, filepath.Join(runsRoot, id))

	data, err := os.ReadFile(filepath.Join(runsRoot, id, "report.json"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if disposed {
				return exitOK
			}
			// A read-only prompt run writes metadata.json (not report.json). Render it
			// through the same prompt result document so `sop report <prompt-run-id>`
			// inspects a prompt without a second reporting system.
			if writePromptReport(stdout, filepath.Join(runsRoot, id)) {
				return exitOK
			}
			// The opt-in `sop orchestrate` path persists trace.json but no report.json.
			// Render its read-only trace and orchestration graph rather than reporting a
			// missing lifecycle report.
			if writeOrchestrationTraceReport(stdout, filepath.Join(runsRoot, id)) {
				return exitOK
			}
			fmt.Fprintf(stderr, "report: no report for run %s\n", id)
			return exitError
		}
		fmt.Fprintf(stderr, "report: %v\n", err)
		return exitError
	}

	var doc runReportDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		fmt.Fprintf(stderr, "report: parse %s/report.json: %v\n", id, err)
		return exitError
	}

	writeReport(stdout, doc, detailed)
	// Execution attempts (Phase 5): when bounded escalation is enabled, the task's
	// initial routing attempt and each escalated retry are rendered from the run's
	// persisted attempt records, so the initial class is distinguishable from the
	// attempts SOP actually made. Nothing is rendered when no attempts were recorded.
	writeAttemptsReport(stdout, filepath.Join(runsRoot, id))
	// Early JEV checkpoint evidence (TRIAGE / PRE_EXECUTION) is rendered from the
	// run's persisted artifact. It renders nothing when no early checkpoint ran, so
	// a disabled JEV adds no noise. It is human-readable only.
	writeEarlyReport(stdout, filepath.Join(runsRoot, id))
	writeApprovalReport(stdout, dir, id)
	writeWaiverReport(stdout, dir, id)
	writePerformance(stdout, dir, doc)
	// Read-only reuse-decision surfacing (VER-003). It renders the recorded
	// evidence key, the reuse-vs-run decision, the answering store, the prior run,
	// and the invalidation reason by reading the run's append-only decision record.
	// It never rewrites the record or any archive and transitions no state, and it
	// degrades to an "unknown" line when no readable decision exists.
	writeReuseDecisionSummary(stdout, dir, id)
	// Structured run trace summary, when the run persisted one. It renders nothing
	// for an older run with no trace, so existing behavior is unchanged.
	writeTraceReport(stdout, filepath.Join(runsRoot, id))
	return exitOK
}

// writeApprovalReport renders the task's approval boundary (SOP's explicit
// request and any decision) by reading the same run artifact the approval
// application boundary owns, so `sop report` shows the human gate and its
// outcome. It renders nothing when SOP recorded no request, and never derives a
// gate from the report's own status.
func writeApprovalReport(w io.Writer, dir, taskID string) {
	req, ok := runpkg.At(runpkg.Dir(dir, taskID)).Approval()
	if !ok {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Approval:")
	fmt.Fprintf(w, "  %-12s %s\n", "Status:", req.Status)
	fmt.Fprintf(w, "  %-12s %s\n", "Kind:", req.Kind)
	if req.Reason != "" {
		fmt.Fprintf(w, "  %-12s %s\n", "Reason:", req.Reason)
	}
	if d := req.Decision; d != nil {
		fmt.Fprintf(w, "  %-12s %s\n", "Decided:", d.DecidedAt.Format(time.RFC3339))
		if d.DecidedBy != "" {
			fmt.Fprintf(w, "  %-12s %s\n", "Decided by:", d.DecidedBy)
		}
		if d.LifecycleAction != "" {
			fmt.Fprintf(w, "  %-12s %s\n", "Lifecycle:", d.LifecycleAction)
		}
	}
}

// writeWaiverReport renders any designated-approver waivers recorded for the task
// (SOP-HARD-04) from the durable append-only audit, so a waived required criterion is
// surfaced. It renders nothing when no waiver was recorded.
func writeWaiverReport(w io.Writer, dir, taskID string) {
	recs, err := readWaiverRecords(dir, taskID)
	if err != nil || len(recs) == 0 {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Waivers:")
	for _, r := range recs {
		fmt.Fprintf(w, "  %-12s %s\n", "Criterion:", r.CriterionID)
		fmt.Fprintf(w, "  %-12s %s\n", "Approver:", r.Approver)
		fmt.Fprintf(w, "  %-12s %s\n", "Recorded:", r.RecordedAt)
		fmt.Fprintf(w, "  %-12s %s\n", "Reason:", r.Reason)
		if r.Scope != "" {
			fmt.Fprintf(w, "  %-12s %s\n", "Scope:", r.Scope)
		}
	}
}

// writePerformance renders where time was spent: the plan-level run summary when
// one is available, otherwise the reported task's own record, otherwise a clear
// "unavailable" line rather than a fabricated value.
func writePerformance(w io.Writer, dir string, doc runReportDoc) {
	fmt.Fprintln(w)
	if run, ok := loadRunMetrics(dir, activePlanID(dir)); ok {
		perf.WriteRun(w, run)
		return
	}
	if doc.Performance.Measured() {
		fmt.Fprintf(w, "Performance (task %s)\n\n", doc.ID)
		perf.WriteTask(w, doc.Performance)
		return
	}
	fmt.Fprintln(w, "Performance")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "No timing was recorded for this run.")
}

// activePlanID reads the plan identity SOP is currently executing, or "" when
// none is recorded.
func activePlanID(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, stateDirName, "plan.meta.json"))
	if err != nil {
		return ""
	}
	var meta struct {
		PlanID string `json:"plan_id"`
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return ""
	}
	return strings.TrimSpace(meta.PlanID)
}

// loadRunMetrics reads the plan-level run aggregate, if any.
func loadRunMetrics(dir, planID string) (perf.Run, bool) {
	if planID == "" {
		return perf.Run{}, false
	}
	data, err := os.ReadFile(filepath.Join(dir, stateDirName, "runs", planID, "metrics.json"))
	if err != nil {
		return perf.Run{}, false
	}
	var run perf.Run
	if err := json.Unmarshal(data, &run); err != nil {
		return perf.Run{}, false
	}
	return run, true
}

// runCandidate is one run directory considered by latestRun: its id (relative to
// the runs root, so a prompt run is "prompts/<id>") and the modification time of
// the file that proves the run is reportable.
type runCandidate struct {
	id  string
	mod int64
}

// latestRun returns the run id whose report was written most recently. It considers
// both task runs (a report.json directly under runs/) and prompt runs (a
// metadata.json under runs/prompts/<id>/), so `sop report` with no argument reports
// the newest run of either kind.
func latestRun(runsRoot string) (string, error) {
	entries, err := os.ReadDir(runsRoot)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}

	var found []runCandidate
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if info, err := os.Stat(filepath.Join(runsRoot, name, "report.json")); err == nil {
			found = append(found, runCandidate{id: name, mod: info.ModTime().UnixNano()})
			continue
		}
		if name == promptsDirName {
			found = append(found, promptRunCandidates(filepath.Join(runsRoot, promptsDirName))...)
		}
	}
	if len(found) == 0 {
		return "", nil
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].mod != found[j].mod {
			return found[i].mod > found[j].mod
		}
		return found[i].id < found[j].id
	})
	return found[0].id, nil
}

// promptRunCandidates lists the reportable prompt runs under a runs/prompts root:
// each is a directory holding a metadata.json (the prompt result document).
func promptRunCandidates(promptsRoot string) []runCandidate {
	entries, err := os.ReadDir(promptsRoot)
	if err != nil {
		return nil
	}
	var out []runCandidate
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := os.Stat(filepath.Join(promptsRoot, entry.Name(), "metadata.json"))
		if err != nil {
			continue
		}
		out = append(out, runCandidate{
			id:  filepath.Join(promptsDirName, entry.Name()),
			mod: info.ModTime().UnixNano(),
		})
	}
	return out
}

// writeReport renders the concise summary. With detailed set it additionally renders
// each review finding in full and the per-command validation detail that the concise
// default summarizes; the default shape is otherwise unchanged.
func writeReport(w io.Writer, doc runReportDoc, detailed bool) {
	fmt.Fprintf(w, "Run: %s\n", doc.ID)
	fmt.Fprintf(w, "Stage: %s\n", doc.Stage)
	fmt.Fprintf(w, "Provider: %s\n", doc.Provider)
	fmt.Fprintf(w, "Review: %s\n", doc.Engine)
	fmt.Fprintf(w, "Fix cycles: %d\n", doc.FixCycles)
	fmt.Fprintf(w, "Gate: %s\n\n", doc.Decision)
	writeModelSelectionSummary(w, doc.ModelSelection)
	writeRoutingSummary(w, doc.Routing)

	fmt.Fprintln(w, "Validation:")
	if len(doc.Validation) == 0 {
		fmt.Fprintln(w, "  (none)")
	}
	for _, r := range doc.Validation {
		fmt.Fprintf(w, "  %-6s %-12s %s\n", r.Status, r.Category, r.Command)
	}

	counts := findingsBySeverity(doc.Findings)
	fmt.Fprintf(w, "\nReview findings: %d\n", len(doc.Findings))
	for _, severity := range []review.Severity{review.Critical, review.High, review.Medium, review.Low, review.Info} {
		if counts[severity] > 0 {
			fmt.Fprintf(w, "  %-8s %d\n", severity, counts[severity])
		}
	}

	writeJEVSummary(w, doc.JEV)
	writeClassificationSummary(w, doc.Classification)
	writeOutcomeVerdict(w, doc.Outcome, detailed)

	if detailed {
		writeFindingsDetail(w, doc.Findings)
	}

	fmt.Fprintf(w, "\nNext action: %s\n", nextAction(doc))
}

// writeOutcomeVerdict renders the objective-level acceptance verdict from the run's
// recorded artifact, so the concise report preserves the verification evidence it
// must retain. It renders nothing when the task declared no objective (a nil
// artifact), so a PASS report without acceptance checks is unchanged.
//
// The concise shape lists only the required criteria that were not met (the
// failures) plus the recorded reasons. The detailed shape lists every criterion with
// its recorded evidence. It is presentation only: it reads the recorded verdict and
// never re-derives or changes it.
func writeOutcomeVerdict(w io.Writer, res *outcomeArtifact, detailed bool) {
	if res == nil {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Outcome:")
	fmt.Fprintf(w, "  %-12s %s\n", "Status:", res.Status)
	if res.Lifecycle != "" {
		fmt.Fprintf(w, "  %-12s %s\n", "Lifecycle:", res.Lifecycle)
	}
	if res.WaiverDenied {
		fmt.Fprintf(w, "  %-12s %s\n", "Waiver:", "denied — a required deliverable/check is unmet and no valid designated-approver waiver exists")
	}
	for _, cr := range res.Criteria {
		if !detailed && (cr.Met || !cr.Required) {
			continue
		}
		label := cr.Description
		if cr.Command != "" {
			label = cr.Command
		}
		fmt.Fprintf(w, "  %-8s %s — %s (%s)\n", outcomeCriterionState(cr), cr.ID, label, cr.Evidence)
	}
	for _, r := range res.Reasons {
		fmt.Fprintf(w, "  - %s\n", r)
	}
}

// outcomeCriterionState labels a criterion the way the report renders it: a met
// criterion is "met", a non-required unmet criterion is informational, and a
// required unmet criterion is "not met".
func outcomeCriterionState(cr outcome.CriterionResult) string {
	switch {
	case cr.Met:
		return "met"
	case !cr.Required:
		return "informational"
	default:
		return "not met"
	}
}

// nextAction derives the single next operator action from the run's recorded outcome.
// It is presentation only: it reads the gate verdict and stage and never changes task
// state or manufactures an approval.
func nextAction(doc runReportDoc) string {
	switch doc.Decision {
	case quality.Pass:
		if doc.Stage == runpkg.Passed {
			return "commit when ready (`sop commit`); no further validation is required"
		}
		return "none"
	case quality.Fail:
		return "review the blocking findings and retry (`sop retry " + doc.ID + "`)"
	case quality.NeedsHuman:
		return "resolve the human gate (`sop approvals --json`, then `sop approve`/`sop decline " + doc.ID + "`)"
	default:
		return "none"
	}
}

// writeFindingsDetail renders each review finding in full (severity, location, title)
// for `sop report --detailed`. The concise default shows only per-severity counts.
func writeFindingsDetail(w io.Writer, findings []review.Finding) {
	if len(findings) == 0 {
		return
	}
	fmt.Fprintln(w, "\nFindings (detail):")
	for _, f := range findings {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		if strings.TrimSpace(loc) == "" {
			loc = "-"
		}
		fmt.Fprintf(w, "  %-8s %-30s %s\n", f.Severity, loc, f.Title)
	}
}

// writeModelSelectionSummary renders the run's resolved model-routing evidence
// (class, provider, model, locality, layer, reason) in `sop report`, so the model
// choice is auditable. It renders nothing when model routing was inactive.
func writeModelSelectionSummary(w io.Writer, sel *model.Selection) {
	if sel == nil {
		return
	}
	fmt.Fprintln(w, "Model selection:")
	fmt.Fprintf(w, "  %-9s %s\n", "Class:", sel.Class)
	fmt.Fprintf(w, "  %-9s %s\n", "Provider:", sel.Provider)
	fmt.Fprintf(w, "  %-9s %s\n", "Model:", sel.Model)
	fmt.Fprintf(w, "  %-9s %s\n", "Locality:", sel.Locality)
	if sel.LocalitySource != "" {
		fmt.Fprintf(w, "  %-9s %s\n", "Loc. source:", sel.LocalitySource)
	}
	fmt.Fprintf(w, "  %-9s %s\n", "Source:", sel.Source)
	if sel.Reason != "" {
		fmt.Fprintf(w, "  %-9s %s\n", "Reason:", sel.Reason)
	}
	if sel.Fallback {
		fmt.Fprintf(w, "  %-9s %s\n", "Fallback:", "true")
	}
	fmt.Fprintln(w)
}

// writeClassificationSummary renders the failure classification of a run that did
// not pass, so `sop report` shows the kind, the disposition SOP applied, and the
// reason. It renders nothing for a passing run (a nil classification).
func writeClassificationSummary(w io.Writer, cls *failure.Classification) {
	if cls == nil {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Classification:")
	fmt.Fprintf(w, "  %-12s %s\n", "Kind:", cls.Kind)
	fmt.Fprintf(w, "  %-12s %s\n", "Disposition:", cls.Disposition)
	fmt.Fprintf(w, "  %-12s %s\n", "Confidence:", cls.Confidence)
	if reason := strings.TrimSpace(cls.Reason); reason != "" {
		fmt.Fprintf(w, "  %-12s %s\n", "Reason:", reason)
	}
}

// writeJEVSummary renders the JEV section of `sop report`, reusing the single
// JEV section renderer (renderJEVSection) so the report and the run's report.md
// can never drift. It renders nothing when JEV did not run. The JEV evidence is
// diagnostic and read-only; it never restates validation or review findings as
// JEV and never feeds a decision.
func writeJEVSummary(w io.Writer, jev *jevReportDoc) {
	if jev == nil {
		return
	}
	section := renderJEVSection(&jevRunDoc{
		TaskID:     jev.TaskID,
		RunID:      jev.RunID,
		Status:     jev.Status,
		FailClosed: jev.FailClosed,
		Reason:     jev.Reason,
		Findings:   jev.Findings,
		Metrics:    jev.Metrics,
	}, jev.ArtifactPath)
	if section == "" {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprint(w, section)
}

// findingsBySeverity counts findings per severity.
func findingsBySeverity(findings []review.Finding) map[review.Severity]int {
	counts := make(map[review.Severity]int, len(findings))
	for _, f := range findings {
		counts[f.Severity]++
	}
	return counts
}

// writeNotRequiredReport renders the task's NOT_REQUIRED disposition record, if one
// exists, and reports whether it rendered anything.
func writeNotRequiredReport(w io.Writer, runDir string) bool {
	data, err := os.ReadFile(filepath.Join(runDir, runpkg.NotRequiredFile))
	if err != nil {
		return false
	}
	var rec runpkg.NotRequired
	if err := json.Unmarshal(data, &rec); err != nil {
		return false
	}
	fmt.Fprintln(w, "Disposition: NOT_REQUIRED (no implementation ran; not a completion)")
	fmt.Fprintf(w, "  previous status: %s\n", rec.PreviousStatus)
	fmt.Fprintf(w, "  reason:          %s\n", rec.Reason)
	for _, e := range rec.Evidence {
		fmt.Fprintf(w, "  evidence:        %s (sha256 %s)\n", e.Path, e.SHA256)
	}
	fmt.Fprintf(w, "  recorded:        %s by %s\n", rec.RecordedAt.Format(time.RFC3339), rec.RecordedBy)
	fmt.Fprintln(w)
	return true
}
