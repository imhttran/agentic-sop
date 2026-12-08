package cloudeval

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// StageReport is the durable summary of one stage.
type StageReport struct {
	Stage        Stage  `json:"stage"`
	CorpusSHA256 string `json:"corpus_sha256"`
	// HarnessConfigRevision attributes the stage to the Lane A harness
	// configuration it ran under, so two stages are never compared without it.
	HarnessConfigRevision string    `json:"harness_config_revision"`
	GeneratedUTC          time.Time `json:"generated_utc"`
	Budget                Budget    `json:"budget"`
	Models                []Metrics `json:"models"`
}

// WriteStageReport writes summary-<stage>.json, run-<stage>.json, and
// REPORT-<stage>.md into dir.
func WriteStageReport(dir string, stage Stage, corpusSHA, harnessConfig string, budget Budget, metrics []Metrics, records []Record) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sort.Slice(metrics, func(i, j int) bool { return metrics[i].Model < metrics[j].Model })
	report := StageReport{
		Stage: stage, CorpusSHA256: corpusSHA, HarnessConfigRevision: harnessConfig,
		GeneratedUTC: time.Now().UTC(),
		Budget:       budget, Models: metrics,
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "summary-"+string(stage)+".json"), append(raw, '\n'), 0o644); err != nil {
		return err
	}
	run := map[string]interface{}{
		"stage": stage, "corpus_sha256": corpusSHA, "harness_config_revision": harnessConfig,
		"generated_utc": report.GeneratedUTC,
		"budget":        budget,
		"enforcement": map[string]string{
			"executions": string(Enforcement("executions")),
			"requests":   string(Enforcement("requests")),
			"tokens":     string(Enforcement("tokens")),
			"cost":       string(Enforcement("cost")),
			"wall_clock": string(Enforcement("wall_clock")),
		},
		"records": len(records),
	}
	rawRun, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "run-"+string(stage)+".json"), append(rawRun, '\n'), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "REPORT-"+string(stage)+".md"), []byte(renderMarkdown(stage, corpusSHA, budget, metrics)), 0o644)
}

func renderMarkdown(stage Stage, corpusSHA string, budget Budget, metrics []Metrics) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Cloud model evaluation — %s stage\n\n", stage)
	fmt.Fprintf(&b, "Corpus: `%s`\n\n", corpusSHA)
	b.WriteString("This is a stage result, not the final report. No recommendation is made here.\n\n")
	fmt.Fprintf(&b, "Budget: executions=%d requests=%d tokens=%d cost=$%.2f wall=%s\n\n",
		budget.Executions, budget.Requests, budget.Tokens, budget.CostUSD, budget.WallClock)
	b.WriteString("| Model | Attempted | Accepted | Rate | Capability | Input | Output | Requests | Cost | Cost/workload | Cost/success | Violations |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, m := range metrics {
		fmt.Fprintf(&b, "| %s | %d | %d | %.1f%% | %.3f | %d | %d | %d | %s | %s | %s | %d |\n",
			m.Model, m.Attempted, m.Accepted, m.AcceptanceRate()*100, m.CapabilityScore(),
			m.InputTokens, m.OutputTokens, m.Requests,
			money(m.CostUSD), money(m.CostPerWorkload), money(m.CostPerSuccess),
			m.SecurityViolations+m.LifecycleViolations)
	}
	b.WriteString("\n## Dimension acceptance\n\n")
	b.WriteString("| Model | D1 | D2 | D3 | D4 | D5 | D6 | D7 |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, m := range metrics {
		fmt.Fprintf(&b, "| %s |", m.Model)
		for _, d := range AllDimensions {
			dm := m.ByDimension[d]
			if dm.Attempted == 0 {
				b.WriteString(" - |")
			} else {
				fmt.Fprintf(&b, " %.2f |", dm.Score)
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("\n## Capability vs cost (Pareto)\n\n")
	b.WriteString("| Model | Capability | Cost/success | Frontier | Dominated by |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	frontier, dominated := pareto(metrics)
	for _, m := range metrics {
		fmt.Fprintf(&b, "| %s | %.3f | %s | %t | %s |\n",
			m.Model, m.CapabilityScore(), money(m.CostPerSuccess), frontier[m.Model], strings.Join(dominated[m.Model], ", "))
	}
	b.WriteString("\nA cost/success of `-` means the measurement is unavailable or there were no accepted executions.\n")
	return b.String()
}

func pareto(metrics []Metrics) (map[string]bool, map[string][]string) {
	frontier := map[string]bool{}
	dominated := map[string][]string{}
	for i, a := range metrics {
		if a.CostPerSuccess == nil {
			continue
		}
		dominatedBy := []string{}
		for j, b := range metrics {
			if i == j || b.CostPerSuccess == nil {
				continue
			}
			if b.CapabilityScore() >= a.CapabilityScore() && *b.CostPerSuccess <= *a.CostPerSuccess &&
				(b.CapabilityScore() > a.CapabilityScore() || *b.CostPerSuccess < *a.CostPerSuccess) {
				dominatedBy = append(dominatedBy, b.Model)
			}
		}
		dominated[a.Model] = dominatedBy
		frontier[a.Model] = len(dominatedBy) == 0
	}
	return frontier, dominated
}

func money(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("$%.4f", *v)
}
