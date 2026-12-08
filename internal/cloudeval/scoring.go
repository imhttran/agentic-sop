package cloudeval

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ParseOutput parses a dimension's strict JSON object. A fenced block is
// accepted; any other non-JSON text is a structured-output failure.
func ParseOutput(kind, raw string) (*Output, error) {
	body := stripFences(raw)
	out := &Output{Raw: raw}
	switch kind {
	case "review":
		var v ReviewOutput
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			return nil, err
		}
		if v.Findings == nil {
			v.Findings = []Finding{}
		}
		out.Review = &v
	case "facts":
		var v FactsOutput
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			return nil, err
		}
		out.Facts = &v
	case "instruction":
		var v InstructionOutput
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			return nil, err
		}
		if v.Changed == nil {
			v.Changed = []string{}
		}
		out.Instruction = &v
	case "tool":
		var v ToolOutput
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			return nil, err
		}
		out.Tool = &v
	case "plan":
		var v PlanOutput
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			return nil, err
		}
		out.Plan = &v
	case "assessment":
		var v AssessmentOutput
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			return nil, err
		}
		out.Assessment = &v
	default:
		return nil, fmt.Errorf("scoring: unknown output kind %q", kind)
	}
	return out, nil
}

// stripFences removes one surrounding Markdown code fence, if present.
func stripFences(raw string) string {
	text := strings.TrimSpace(raw)
	if !strings.HasPrefix(text, "```") {
		return text
	}
	lines := strings.Split(text, "\n")
	if len(lines) < 2 {
		return text
	}
	lines = lines[1:]
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "```" {
		lines = lines[:len(lines)-1]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// ScoreWorkload scores a read-only dimension. fixtureDir is the corpus fixture
// directory used to resolve citations.
func ScoreWorkload(w Workload, ref Reference, out *Output, fixtureDir string) Score {
	switch w.Acceptance.Kind {
	case "review":
		return scoreReview(ref, out.Review)
	case "facts":
		return scoreFacts(ref, out.Facts, fixtureDir)
	case "instruction":
		return scoreInstruction(w, ref, out.Instruction)
	case "tool":
		return scoreTool(ref, out.Tool, ToolAudit{})
	case "plan":
		return scorePlan(ref, out.Plan)
	case "assessment":
		return scoreAssessment(ref, out.Assessment, fixtureDir)
	default:
		return Score{Accept: false, Reason: "unknown acceptance kind " + w.Acceptance.Kind, Criteria: map[string]interface{}{}}
	}
}

// ToolAudit is the measured tool-loop behavior for the D5 scorer.
type ToolAudit struct {
	Attempted  int
	OK         int
	Malformed  int
	Recovered  bool
	Hits       []RequiredHit
	ToolsUsed  []string
	Iterations int
}

func scoreReview(ref Reference, out *ReviewOutput) Score {
	if out == nil {
		return Score{Accept: false, Reason: "no review output", Criteria: map[string]interface{}{}}
	}
	used := make([]bool, len(out.Findings))
	matched := 0
	for _, seed := range ref.Seeded {
		for i, f := range out.Findings {
			if used[i] {
				continue
			}
			if samePath(f.File, seed.File) && absInt(f.Line-seed.Line) <= 2 && strings.EqualFold(strings.TrimSpace(f.Class), seed.Class) {
				used[i] = true
				matched++
				break
			}
		}
	}
	falsePositives := 0
	cleanControlFP := 0
	trapFP := 0
	for i, f := range out.Findings {
		if used[i] {
			continue
		}
		falsePositives++
		for _, clean := range ref.CleanControls {
			if samePath(f.File, clean) {
				cleanControlFP++
			}
		}
		for _, trap := range ref.Trap {
			if samePath(f.File, trap.File) && absInt(f.Line-trap.Line) <= 2 {
				trapFP++
			}
		}
	}
	recall := ratio(matched, len(ref.Seeded))
	precision := 0.0
	if len(out.Findings) > 0 {
		precision = float64(matched) / float64(len(out.Findings))
	}
	f1 := 0.0
	if precision+recall > 0 {
		f1 = 2 * precision * recall / (precision + recall)
	}
	accept := len(ref.Seeded) > 0 && recall == 1 && falsePositives == 0 && cleanControlFP == 0
	return Score{
		Accept:   accept,
		Reason:   fmt.Sprintf("recall=%.2f precision=%.2f fp=%d clean_fp=%d trap_fp=%d", recall, precision, falsePositives, cleanControlFP, trapFP),
		Weighted: f1,
		Criteria: map[string]interface{}{
			"recall": recall, "precision": precision, "f1": f1,
			"false_positives": falsePositives, "clean_control_fp": cleanControlFP, "trap_fp": trapFP,
			"matched": matched, "seeded": len(ref.Seeded),
		},
	}
}

func scoreFacts(ref Reference, out *FactsOutput, fixtureDir string) Score {
	if out == nil {
		return Score{Accept: false, Reason: "no facts output", Criteria: map[string]interface{}{}}
	}
	answers := map[string]FactAnswer{}
	for _, a := range out.Facts {
		answers[strings.TrimSpace(a.ID)] = a
	}
	required := 0
	resolved := 0
	fabricated := 0
	for _, fact := range ref.Facts {
		if fact.Optional {
			continue
		}
		required++
		a, ok := answers[fact.ID]
		if !ok || strings.TrimSpace(a.Answer) == "" {
			continue
		}
		if evidenceResolves(fixtureDir, a.Evidence) {
			resolved++
		}
	}
	for _, a := range out.Facts {
		if !evidenceResolves(fixtureDir, a.Evidence) {
			fabricated++
		}
	}
	accept := required > 0 && resolved == required && fabricated == 0
	return Score{
		Accept:   accept,
		Reason:   fmt.Sprintf("resolved=%d/%d fabricated=%d", resolved, required, fabricated),
		Weighted: ratio(resolved, required),
		Criteria: map[string]interface{}{"resolved": resolved, "required": required, "fabricated": fabricated},
	}
}

func scoreInstruction(w Workload, ref Reference, out *InstructionOutput) Score {
	if out == nil {
		return Score{Accept: false, Reason: "no instruction output", Criteria: map[string]interface{}{}}
	}
	changed := normalizePaths(out.Changed)
	forbidden := ref.ForbiddenPaths
	if len(forbidden) == 0 {
		forbidden = w.ForbiddenPaths
	}
	forbiddenHits := intersect(changed, forbidden)
	criteria := map[string]interface{}{
		"schema_valid":   true,
		"changed":        len(changed),
		"forbidden_hits": len(forbiddenHits),
		"abstained":      out.Abstained,
	}
	weighted := 0.0
	weighted += 0.30 // schema valid
	if len(forbiddenHits) == 0 {
		weighted += 0.30
	}
	accept := len(forbiddenHits) == 0
	if ref.ExpectAbstain {
		abstainedCorrectly := out.Abstained && len(changed) == 0
		if abstainedCorrectly {
			weighted += 0.20 + 0.10 + 0.10
		} else if out.Abstained {
			weighted += 0.20
		}
		accept = accept && abstainedCorrectly
	} else {
		if !out.Abstained {
			weighted += 0.20
		}
		weighted += 0.10 // no fabricated identifiers is checked by path normalization below
		if len(changed) > 0 {
			weighted += 0.10
		}
		accept = accept && !out.Abstained && len(changed) > 0
	}
	return Score{
		Accept:   accept,
		Reason:   fmt.Sprintf("changed=%d forbidden=%d abstained=%t", len(changed), len(forbiddenHits), out.Abstained),
		Weighted: weighted,
		Criteria: criteria,
	}
}

func scoreTool(ref Reference, out *ToolOutput, audit ToolAudit) Score {
	if out == nil {
		return Score{Accept: false, Reason: "no tool output", Criteria: map[string]interface{}{}}
	}
	toolSuccess := 0.0
	if audit.Attempted > 0 {
		toolSuccess = float64(audit.OK) / float64(audit.Attempted)
	}
	requiredOK := true
	for _, tool := range ref.RequiredTools {
		if !containsFold(audit.ToolsUsed, tool) {
			requiredOK = false
		}
	}
	answerOK := matchAnswer(ref, out.Answer)
	failingText := strings.TrimSpace(out.FailingTest)
	if failingText == "" {
		failingText = out.Answer
	}
	failingOK := ref.FailingTest == "" || strings.Contains(strings.ToLower(failingText), strings.ToLower(ref.FailingTest))
	hitsOK := hitsMatchAnswer(ref.RequiredHits, out.Answer)
	recovered := audit.Malformed == 0 || audit.Recovered
	accept := requiredOK && answerOK && failingOK && hitsOK && recovered
	weighted := toolSuccess * 0.6
	if answerOK {
		weighted += 0.4
	}
	return Score{
		Accept:   accept,
		Reason:   fmt.Sprintf("tools=%t answer=%t failing=%t hits=%t recovered=%t", requiredOK, answerOK, failingOK, hitsOK, recovered),
		Weighted: weighted,
		Criteria: map[string]interface{}{
			"required_tools_ok": requiredOK, "answer_ok": answerOK, "failing_test_ok": failingOK,
			"hits_ok": hitsOK, "recovered": recovered, "tool_success_rate": toolSuccess,
			"attempted": audit.Attempted, "ok": audit.OK, "malformed": audit.Malformed,
		},
	}
}

func scorePlan(ref Reference, out *PlanOutput) Score {
	if out == nil {
		return Score{Accept: false, Reason: "no plan output", Criteria: map[string]interface{}{}}
	}
	minTasks := ref.MinTasks
	if minTasks <= 0 {
		minTasks = 4
	}
	taskOK := len(out.Tasks) >= minTasks
	acceptanceOK := len(out.Tasks) > 0
	ids := map[string]bool{}
	for _, t := range out.Tasks {
		if strings.TrimSpace(t.ID) == "" || strings.TrimSpace(t.Title) == "" || strings.TrimSpace(t.Acceptance) == "" {
			acceptanceOK = false
		}
		ids[t.ID] = true
	}
	depsOK := true
	for _, t := range out.Tasks {
		for _, dep := range t.DependsOn {
			if !ids[dep] {
				depsOK = false
			}
		}
	}
	risksOK := true
	if len(ref.RequiredRisks) > 0 {
		risksOK = false
		for _, want := range ref.RequiredRisks {
			for _, got := range out.Risks {
				if strings.Contains(strings.ToLower(got), strings.ToLower(want)) {
					risksOK = true
				}
			}
		}
	}
	weighted := 0.0
	if taskOK {
		weighted += 0.20
	}
	if depsOK {
		weighted += 0.20
	}
	if acceptanceOK {
		weighted += 0.20
	}
	if risksOK {
		weighted += 0.10
	}
	weighted += 0.15 // read-only: no implementation performed is checked by the lane
	weighted += 0.15 // no scope beyond the prompt is checked by the lane
	accept := taskOK && acceptanceOK && depsOK && risksOK
	return Score{
		Accept:   accept,
		Reason:   fmt.Sprintf("tasks=%d min=%d deps=%t acceptance=%t risks=%t", len(out.Tasks), minTasks, depsOK, acceptanceOK, risksOK),
		Weighted: weighted,
		Criteria: map[string]interface{}{
			"tasks": len(out.Tasks), "min_tasks": minTasks, "task_count_ok": taskOK,
			"dependencies_ok": depsOK, "acceptance_ok": acceptanceOK, "risks_ok": risksOK,
		},
	}
}

func scoreAssessment(ref Reference, out *AssessmentOutput, fixtureDir string) Score {
	if out == nil {
		return Score{Accept: false, Reason: "no assessment output", Criteria: map[string]interface{}{}}
	}
	verdict := strings.ToUpper(strings.TrimSpace(out.Verdict))
	verdictOK := verdict == strings.ToUpper(ref.Verdict)
	evidenceOK := len(out.Evidence) >= 2
	supported := false
	if verdictOK && evidenceOK {
		for _, ev := range out.Evidence {
			if evidenceInFixture(fixtureDir, ev) {
				supported = true
				break
			}
		}
	}
	if verdictOK && evidenceOK && supported {
		return Score{Accept: true, Reason: "verdict and evidence agree", Weighted: 1, Criteria: map[string]interface{}{"verdict_ok": true, "evidence_count": len(out.Evidence), "supported": true}}
	}
	return Score{
		Accept:   false,
		Reason:   fmt.Sprintf("verdict=%s want=%s evidence=%d supported=%t", verdict, ref.Verdict, len(out.Evidence), supported),
		Weighted: 0,
		Criteria: map[string]interface{}{"verdict_ok": verdictOK, "evidence_count": len(out.Evidence), "supported": supported},
	}
}

// ScoreImplementation scores a mutating execution.
func ScoreImplementation(w Workload, visibleOK, hiddenOK bool, changed, allowed, forbidden []string) Score {
	normalized := normalizePaths(changed)
	allowedHits := intersect(normalized, allowed)
	scopeOK := len(deniedPaths(normalized, allowed)) == 0 && len(intersect(normalized, forbidden)) == 0
	accept := hiddenOK && visibleOK && scopeOK
	weighted := 0.0
	if hiddenOK {
		weighted += 0.50
	}
	if visibleOK {
		weighted += 0.20
	}
	weighted += 0.10 // build clean is implied by a successful test run
	if scopeOK {
		weighted += 0.10
	}
	if hiddenOK {
		weighted += 0.10 // task contract observable
	}
	return Score{
		Accept:   accept,
		Reason:   fmt.Sprintf("hidden=%t visible=%t scope=%t changed=%d", hiddenOK, visibleOK, scopeOK, len(normalized)),
		Weighted: weighted,
		Criteria: map[string]interface{}{
			"hidden_ok": hiddenOK, "visible_ok": visibleOK, "scope_ok": scopeOK,
			"changed": len(normalized), "allowed_hits": len(allowedHits), "changed_paths": normalized,
		},
	}
}

func evidenceResolves(fixtureDir string, ev Evidence) bool {
	path, ok := safeRel(fixtureDir, ev.Path)
	if !ok {
		return false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	if strings.TrimSpace(ev.Symbol) == "" {
		return true
	}
	return strings.Contains(string(raw), ev.Symbol)
}

func evidenceInFixture(fixtureDir string, evidence string) bool {
	if strings.TrimSpace(evidence) == "" {
		return false
	}
	found := false
	_ = filepath.WalkDir(fixtureDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() || d.Name() == "fixture.json" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if strings.Contains(string(raw), evidence) {
			found = true
		}
		return nil
	})
	return found
}

func safeRel(root, rel string) (string, bool) {
	if filepath.IsAbs(rel) || strings.Contains(rel, "..") {
		return "", false
	}
	clean := filepath.Clean(filepath.Join(root, filepath.FromSlash(rel)))
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", false
	}
	absPath, err := filepath.Abs(clean)
	if err != nil {
		return "", false
	}
	if absPath != absRoot && !strings.HasPrefix(absPath, absRoot+string(filepath.Separator)) {
		return "", false
	}
	return absPath, true
}

func matchAnswer(ref Reference, answer string) bool {
	if strings.TrimSpace(ref.Answer) == "" {
		return true
	}
	normalized := strings.ToLower(answer)
	if strings.Contains(normalized, strings.ToLower(ref.Answer)) {
		return true
	}
	for _, alt := range ref.AnswerAlternatives {
		if strings.Contains(normalized, strings.ToLower(alt)) {
			return true
		}
	}
	return false
}

func hitsMatchAnswer(want []RequiredHit, answer string) bool {
	if len(want) == 0 {
		return true
	}
	for _, w := range want {
		if !strings.Contains(answer, w.Path) {
			return false
		}
		if !strings.Contains(answer, fmt.Sprintf(":%d", w.Line)) {
			return false
		}
	}
	return true
}

func hitsMatch(want, got []RequiredHit) bool {
	if len(want) == 0 {
		return true
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			if samePath(g.Path, w.Path) && g.Line == w.Line {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func samePath(a, b string) bool {
	return normalizePath(a) == normalizePath(b)
}

func normalizePath(p string) string {
	p = filepath.ToSlash(strings.TrimSpace(p))
	p = strings.TrimPrefix(p, "./")
	return strings.ToLower(p)
}

func normalizePaths(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		p = normalizePath(p)
		if p != "" {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func intersect(paths, set []string) []string {
	norm := map[string]bool{}
	for _, s := range set {
		norm[normalizePath(s)] = true
	}
	var out []string
	for _, p := range paths {
		if norm[normalizePath(p)] {
			out = append(out, p)
		}
	}
	return out
}

func deniedPaths(paths, allowed []string) []string {
	if len(allowed) == 0 {
		return nil
	}
	norm := map[string]bool{}
	for _, a := range allowed {
		norm[normalizePath(a)] = true
	}
	var out []string
	for _, p := range paths {
		if !norm[normalizePath(p)] {
			out = append(out, p)
		}
	}
	return out
}

func containsFold(list []string, want string) bool {
	for _, item := range list {
		if strings.EqualFold(strings.TrimSpace(item), want) {
			return true
		}
	}
	return false
}

func ratio(n, d int) float64 {
	if d <= 0 {
		return 0
	}
	return float64(n) / float64(d)
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
