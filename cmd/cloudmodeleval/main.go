// Command cloudmodeleval is the experiment-local runner for the cloud model
// capability and cost evaluation (docs/plans/PLAN-CLOUD-MODEL-EVALUATION.md).
//
// It is not wired into any SOP command or default path. Offline modes (-freeze,
// -verify, -discover) make no model request. Stage execution fails closed unless
// the operator passes -allow-live and sets SOP_CLOUD_EVAL_AUTHORIZED=1.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/cloudeval"
	"github.com/imhttran/agentic-sop/internal/evaltarget"
	"github.com/imhttran/agentic-sop/internal/perf"
)

const defaultModels = "beam:cloud,deepseek-v4-pro:cloud,glm-5.3-flash:cloud,inkling-2-small:cloud,nemotron-3-super:cloud,deepseek-v4.1-flash:cloud,gpt-oss:120b-cloud"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("cloudmodeleval", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	corpusDir := fs.String("corpus", "evals/cloud-model", "corpus root")
	stageName := fs.String("stage", "", "smoke|screening|heldout")
	modelList := fs.String("models", defaultModels, "comma-separated exact model ids")
	endpoint := fs.String("endpoint", "http://127.0.0.1:11434", "provider endpoint")
	outDir := fs.String("out", "", "artifact directory")
	pricingPath := fs.String("pricing", "", "pricing file (default <corpus>/pricing.json)")
	seed := fs.Int64("seed", 20261207, "execution-order seed")
	freeze := fs.Bool("freeze", false, "write manifest.json and CORPUS.sha256")
	verify := fs.Bool("verify", false, "verify corpus hashes and repository identities")
	discover := fs.Bool("discover", false, "list served models without inference")
	allowLive := fs.Bool("allow-live", false, "permit stage execution")
	timeout := fs.Duration("timeout", 20*time.Minute, "per-request provider timeout")
	executionLimit := fs.Int("execution-limit", 0, "override the stage execution-attempt ceiling (amendment only)")
	requestLimit := fs.Int("request-limit", 0, "override the stage request ceiling (amendment only)")
	tokenLimit := fs.Int("token-limit", 0, "override the stage total-token ceiling (amendment only)")
	inputTokenLimit := fs.Int("input-token-limit", 0, "override the stage input-token ceiling (amendment only)")
	outputTokenLimit := fs.Int("output-token-limit", 0, "override the stage output-token ceiling (amendment only)")
	costLimit := fs.Float64("cost-limit", 0, "override the stage estimated-cost ceiling (amendment only)")
	wallLimit := fs.Duration("wall-limit", 0, "override the stage wall-clock ceiling (amendment only)")
	historyPath := fs.String("history", "", "JSONL ledger of prior attempts to reconcile before dispatch")
	historySeed := fs.Bool("history-seed", true, "commit -history consumption to the stage enforcer (false: use -history only for duplicate detection)")
	sopBinary := fs.String("sop-binary", "", "absolute path to the SOP child binary")
	sourceRevision := fs.String("source-revision", "", "expected VCS revision for the harness and child binary")
	workloadsFlag := fs.String("workloads", "", "comma-separated workload IDs (Cartesian with -models)")
	pairsFlag := fs.String("pairs", "", "comma-separated model:workload pairs (exact selection)")
	correctionsPath := fs.String("corrections", "", "JSONL additive corrections for -history")
	reconcile := fs.Bool("reconcile", false, "reconcile -history + -corrections into corrected-ledger.json (no inference)")
	historyCorpusDigest := fs.String("history-corpus-digest", "", "corpus digest to attribute to history records without one")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	_ = seed
	if *freeze {
		m, err := cloudeval.WriteFreeze(*corpusDir)
		if err != nil {
			fail("freeze", err)
			return 1
		}
		raw, _ := json.MarshalIndent(m, "", "  ")
		fmt.Printf("frozen %d fixtures, %d workloads, %d references\n", len(m.Fixtures), len(m.Workloads), len(m.References))
		fmt.Printf("corpus sha256: %s\n", cloudeval.HashBytes(append(raw, '\n')))
		return 0
	}
	if *verify {
		if _, err := cloudeval.VerifyCorpus(*corpusDir); err != nil {
			fail("verify", err)
			return 1
		}
		if err := cloudeval.VerifyMaterialization(*corpusDir); err != nil {
			fail("verify materialization", err)
			return 1
		}
		fmt.Println("corpus verified: hashes, splits, and repository identities match")
		return 0
	}
	if *discover {
		if err := discoverModels(*endpoint, os.Stdout); err != nil {
			fail("discover", err)
			return 1
		}
		return 0
	}

	if *reconcile {
		records, err := loadHistoryRecords(*historyPath)
		if err != nil {
			fail("history", err)
			return 1
		}
		corrections, err := loadCorrectionsFile(*correctionsPath)
		if err != nil {
			fail("corrections", err)
			return 1
		}
		ledger, err := cloudeval.Reconcile(records, corrections)
		printLedger(ledger)
		if err != nil {
			fail("reconcile", err)
			return 1
		}
		if err := writeLedger(*outDir, ledger); err != nil {
			fail("ledger", err)
			return 1
		}
		fmt.Printf("corrected ledger written under %s\n", *outDir)
		return 0
	}

	if *stageName == "" {
		fmt.Fprintln(os.Stderr, "cloudmodeleval: choose -freeze, -verify, -discover, -reconcile, or -stage")
		return 2
	}
	if !*allowLive || os.Getenv("SOP_CLOUD_EVAL_AUTHORIZED") != "1" {
		fmt.Fprintln(os.Stderr, "cloudmodeleval: stage execution refused: live inference is unauthorized")
		fmt.Fprintln(os.Stderr, "  require -allow-live and SOP_CLOUD_EVAL_AUTHORIZED=1, plus a signed stage packet")
		fmt.Fprintf(os.Stderr, "  planned: -stage %s -models %s -endpoint %s\n", *stageName, *modelList, *endpoint)
		return 3
	}
	stage := cloudeval.Stage(*stageName)
	budget, err := cloudeval.StageBudget(stage)
	if err != nil {
		fail("budget", err)
		return 2
	}
	// Amendment flags only: the operator signs the revised allocation in the
	// packet; the binary never invents a limit on its own.
	if *executionLimit > 0 {
		budget.Executions = *executionLimit
	}
	if *requestLimit > 0 {
		budget.Requests = *requestLimit
	}
	if *tokenLimit > 0 {
		budget.Tokens = *tokenLimit
	}
	if *inputTokenLimit > 0 {
		budget.InputTokens = *inputTokenLimit
	}
	if *outputTokenLimit > 0 {
		budget.OutputTokens = *outputTokenLimit
	}
	if *costLimit > 0 {
		budget.CostUSD = *costLimit
	}
	if *wallLimit > 0 {
		budget.WallClock = *wallLimit
	}
	corpus, err := cloudeval.LoadCorpus(*corpusDir)
	if err != nil {
		fail("load corpus", err)
		return 1
	}
	if *pricingPath != "" {
		prices, err := cloudeval.LoadPrices(*pricingPath)
		if err != nil {
			fail("pricing", err)
			return 1
		}
		corpus.Prices = prices
	}
	models := splitModels(*modelList)
	for _, model := range models {
		if _, ok := corpus.Prices.PriceFor(model); !ok {
			fmt.Fprintf(os.Stderr, "cloudmodeleval: warning: no price row for %s; cost will be unavailable\n", model)
		}
	}
	if *outDir == "" {
		tmp, err := os.MkdirTemp("", "cloudmodeleval-*")
		if err != nil {
			fail("artifact dir", err)
			return 1
		}
		*outDir = tmp
	}
	restore := applyEnv(budget.PerfEnv())
	defer restore()
	_ = os.Setenv("SOP_AGENT_MAX_OUTPUT_TOKENS", "25000")

	resolvedBinary := strings.TrimSpace(*sopBinary)
	if resolvedBinary == "" {
		found, err := exec.LookPath("sop")
		if err != nil {
			fail("sop binary", err)
			return 1
		}
		resolvedBinary = found
	}
	if abs, err := filepath.Abs(resolvedBinary); err == nil {
		resolvedBinary = abs
	}
	meta, err := verifyBinaries(resolvedBinary, *sourceRevision)
	if err != nil {
		fail("binary verification", err)
		return 1
	}
	if err := writeBinaryRecord(*outDir, meta); err != nil {
		fail("binary record", err)
		return 1
	}
	fmt.Printf("binary: %s sha256=%s child_revision=%s harness_revision=%s\n", meta.SOPBinary, meta.SOPSHA256, meta.ChildRevision, meta.HarnessRevision)

	enforcer := cloudeval.NewEnforcer(budget, nil)
	historyRecords, err := loadHistoryRecords(*historyPath)
	if err != nil {
		fail("history", err)
		return 1
	}
	corrections, err := loadCorrectionsFile(*correctionsPath)
	if err != nil {
		fail("corrections", err)
		return 1
	}
	ledger, err := cloudeval.Reconcile(historyRecords, corrections)
	printLedger(ledger)
	if err != nil {
		fail("history reconcile", err)
		return 1
	}
	if seedHistoricalConsumption(enforcer, ledger, *historySeed) {
		fmt.Printf("history seeded: attempts=%d requests=%d tokens=%d cost=$%.4f\n",
			ledger.Attempts, ledger.Requests, ledger.InputTokenUpperBound+ledger.OutputTokenUpperBound, ledger.CostUpperBoundUSD)
	} else {
		fmt.Println("history not seeded: prior consumption is used for duplicate detection only")
	}

	plan, err := parsePairs(*pairsFlag)
	if err != nil {
		fail("pairs", err)
		return 1
	}
	byModel := map[string][]string{}
	modelOrder := append([]string(nil), models...)
	if len(plan) > 0 {
		for _, p := range plan {
			byModel[p.Model] = append(byModel[p.Model], p.Workload)
		}
		modelOrder = modelOrder[:0]
		for m := range byModel {
			modelOrder = append(modelOrder, m)
		}
		sort.Strings(modelOrder)
		if err := checkDuplicates(historyRecords, plan, corpus.Digest, *historyCorpusDigest); err != nil {
			fail("duplicate", err)
			return 1
		}
	} else {
		cartesian, err := buildCartesian(modelOrder, splitModels(*workloadsFlag), corpus, stage)
		if err != nil {
			fail("selection", err)
			return 1
		}
		if err := checkDuplicates(historyRecords, cartesian, corpus.Digest, *historyCorpusDigest); err != nil {
			fail("duplicate", err)
			return 1
		}
	}

	usage := &perf.Usage{}
	runID := fmt.Sprintf("%s-%s", stage, time.Now().UTC().Format("20060102T150405Z"))
	ctx := context.Background()
	var all []cloudeval.Metrics
	var records []cloudeval.Record
	stop := false
	for _, model := range modelOrder {
		if stop {
			break
		}
		a, err := agent.NewOllama(*endpoint, model, *timeout)
		if err != nil {
			fail("provider "+model, err)
			return 1
		}
		workloadIDs := byModel[model]
		if len(plan) == 0 {
			workloadIDs = splitModels(*workloadsFlag)
		}
		runner := &cloudeval.Runner{
			Corpus:      corpus,
			Gen:         cloudeval.AgentGenerator{Agent: a, Name: model},
			Life:        cloudeval.ExecLifecycle{SOPBinary: resolvedBinary, Endpoint: *endpoint, Model: model, Corpus: corpus},
			Exec:        cloudeval.LocalExec{},
			Enforcer:    enforcer,
			OutDir:      *outDir,
			RunID:       runID,
			StageUsage:  usage,
			WorkloadIDs: workloadIDs,
		}
		metrics, recs, err := runner.RunStage(ctx, stage)
		if err != nil && err != cloudeval.ErrStageBudget {
			fmt.Fprintf(os.Stderr, "cloudmodeleval: %s: %v\n", model, err)
		}
		all = append(all, metrics)
		records = append(records, recs...)
		if err != nil {
			stop = true
		}
	}
	limit, committed, _ := enforcer.Snapshot()
	if err := cloudeval.WriteStageReport(*outDir, stage, corpusSHA(*corpusDir), cloudeval.LaneAConfigRevision, limit, all, records); err != nil {
		fail("report", err)
		return 1
	}
	fmt.Printf("stage %s complete: %d executions, %d accepted, committed requests=%d tokens=%d cost=$%.4f\n",
		stage, committed.Executions, countAccepted(all), committed.Requests, committed.Tokens, committed.CostUSD)
	fmt.Printf("artifacts: %s\n", *outDir)
	return 0
}

type binaryMeta struct {
	SourceRevision  string `json:"source_revision"`
	HarnessRevision string `json:"harness_revision"`
	ChildRevision   string `json:"child_revision"`
	SOPBinary       string `json:"sop_binary"`
	SOPSHA256       string `json:"sop_sha256"`
	GoVersion       string `json:"go_version"`
	SOPVersion      string `json:"sop_version"`
	BuildInfo       string `json:"build_info"`
	Verified        bool   `json:"verified"`
}

func verifyBinaries(binary, want string) (binaryMeta, error) {
	sha, err := cloudeval.HashFile(binary)
	if err != nil {
		return binaryMeta{}, err
	}
	childRev, buildInfo := childRevision(binary)
	harnessRev := harnessRevision()
	sopVersion, _ := runBinary(binary, "version")
	sopVersion = strings.TrimSpace(strings.SplitN(sopVersion, "\n", 2)[0])
	meta := binaryMeta{
		SourceRevision:  want,
		HarnessRevision: harnessRev,
		ChildRevision:   childRev,
		SOPBinary:       binary,
		SOPSHA256:       sha,
		GoVersion:       runtime.Version(),
		SOPVersion:      sopVersion,
		BuildInfo:       buildInfo,
	}
	if want != "" {
		if harnessRev != want {
			return meta, fmt.Errorf("harness revision %q != authorized %q; build the harness from the evaluation source", harnessRev, want)
		}
		if childRev != want {
			return meta, fmt.Errorf("child revision %q != authorized %q; build sop from the same source", childRev, want)
		}
		meta.Verified = true
		return meta, nil
	}
	if harnessRev != "" && childRev != "" {
		if harnessRev != childRev {
			return meta, fmt.Errorf("harness revision %q != child revision %q", harnessRev, childRev)
		}
		meta.Verified = true
	}
	return meta, nil
}

func harnessRevision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			return setting.Value
		}
	}
	return ""
}

func childRevision(binary string) (string, string) {
	out, err := runBinary("go", "version", "-m", binary)
	if err != nil {
		return "", out
	}
	return parseVCSRevision(out), out
}

func parseVCSRevision(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if idx := strings.Index(line, "vcs.revision="); idx >= 0 {
			return strings.TrimSpace(line[idx+len("vcs.revision="):])
		}
	}
	return ""
}

func runBinary(binary string, args ...string) (string, error) {
	res, err := evaltarget.RunChild(context.Background(), evaltarget.CommandRequest{
		Argv: append([]string{binary}, args...),
		Dir:  os.TempDir(),
		Root: os.TempDir(),
		Env:  os.Environ(),
	})
	if err != nil || res.Exit != 0 {
		return res.Output, fmt.Errorf("%s %v: exit %d: %s", binary, args, res.Exit, strings.TrimSpace(res.Output))
	}
	return res.Output, nil
}

func writeBinaryRecord(dir string, meta binaryMeta) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "binary.json"), append(raw, '\n'), 0o644)
}

type execPair struct {
	Model    string
	Workload string
}

// parsePairs parses exact model:workload pairs. Model ids contain colons, so the
// split is on the last colon.
func parsePairs(csv string) ([]execPair, error) {
	var out []execPair
	for _, entry := range strings.Split(csv, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		idx := strings.LastIndex(entry, ":")
		if idx <= 0 || idx == len(entry)-1 {
			return nil, fmt.Errorf("invalid pair %q (want model:workload)", entry)
		}
		out = append(out, execPair{Model: entry[:idx], Workload: entry[idx+1:]})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Model != out[j].Model {
			return out[i].Model < out[j].Model
		}
		return out[i].Workload < out[j].Workload
	})
	return out, nil
}

func buildCartesian(models, workloads []string, corpus *cloudeval.Corpus, stage cloudeval.Stage) ([]execPair, error) {
	if len(workloads) == 0 {
		ws, err := corpus.WorkloadsForStage(stage)
		if err != nil {
			return nil, err
		}
		for _, w := range ws {
			workloads = append(workloads, w.ID)
		}
	}
	var out []execPair
	for _, model := range models {
		for _, workload := range workloads {
			out = append(out, execPair{Model: model, Workload: workload})
		}
	}
	return out, nil
}

// checkDuplicates fails when a selected pair was already executed under the same
// corpus digest. Unversioned historical records are attributed to
// unversionedDigest when supplied.
func checkDuplicates(history []cloudeval.Record, plan []execPair, currentDigest, unversionedDigest string) error {
	if strings.TrimSpace(currentDigest) == "" {
		return fmt.Errorf("current corpus digest is unavailable")
	}
	seen := map[string]bool{}
	for _, rec := range history {
		digest := rec.CorpusDigest
		if digest == "" {
			digest = unversionedDigest
		}
		if digest == "" {
			continue
		}
		seen[digest+"\x00"+rec.ModelSent+"\x00"+rec.WorkloadID] = true
	}
	planned := map[string]bool{}
	for _, p := range plan {
		key := currentDigest + "\x00" + p.Model + "\x00" + p.Workload
		if seen[key] {
			return fmt.Errorf("duplicate execution: %s/%s under corpus %s", p.Model, p.Workload, currentDigest)
		}
		if planned[key] {
			return fmt.Errorf("duplicate selection: %s/%s", p.Model, p.Workload)
		}
		planned[key] = true
	}
	return nil
}

// seedHistoricalConsumption commits a prior stage's reconciled consumption to the
// current stage enforcer. It is skipped when -history-seed=false, so history can
// be used only for duplicate detection without transferring an earlier stage's
// allocation into this stage's ceilings. Stage limits and cumulative campaign
// limits are therefore independent.
func seedHistoricalConsumption(e *cloudeval.Enforcer, l cloudeval.Ledger, seed bool) bool {
	if !seed {
		return false
	}
	e.Seed(l.Budget())
	return true
}

func loadHistoryRecords(csv string) ([]cloudeval.Record, error) {
	var out []cloudeval.Record
	for _, path := range splitModels(csv) {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		for i, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var rec cloudeval.Record
			if err := json.Unmarshal([]byte(line), &rec); err != nil {
				return nil, fmt.Errorf("%s line %d: %w", path, i+1, err)
			}
			out = append(out, rec)
		}
	}
	return out, nil
}

func loadCorrectionsFile(path string) ([]cloudeval.Correction, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	return cloudeval.LoadCorrections(path)
}

func writeLedger(dir string, ledger cloudeval.Ledger) error {
	if strings.TrimSpace(dir) == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "corrected-ledger.json"), append(raw, '\n'), 0o644)
}

func printLedger(l cloudeval.Ledger) {
	fmt.Printf("corrected ledger: attempts=%d requests=%d known_tokens=%d+%d unknown_usage=%d upper_tokens=%d+%d known_cost=$%.4f upper_cost=$%.4f wall=%s\n",
		l.Attempts, l.Requests, l.KnownInputTokens, l.KnownOutputTokens, l.UnknownUsageAttempts,
		l.InputTokenUpperBound, l.OutputTokenUpperBound, l.KnownCostUSD, l.CostUpperBoundUSD, l.WallClock)
	if len(l.Problems) > 0 {
		fmt.Printf("ledger problems: %s\n", strings.Join(l.Problems, "; "))
	}
}

func corpusSHA(root string) string {
	raw, err := os.ReadFile(root + "/" + cloudeval.CorpusHashFile)
	if err != nil {
		return "unavailable"
	}
	return strings.TrimSpace(string(raw))
}

func countAccepted(all []cloudeval.Metrics) int {
	n := 0
	for _, m := range all {
		n += m.Accepted
	}
	return n
}

func splitModels(list string) []string {
	var out []string
	for _, item := range strings.Split(list, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func applyEnv(env map[string]string) func() {
	old := map[string]string{}
	present := map[string]bool{}
	for key, value := range env {
		if prev, ok := os.LookupEnv(key); ok {
			old[key] = prev
			present[key] = true
		}
		_ = os.Setenv(key, value)
	}
	return func() {
		for key := range env {
			if present[key] {
				_ = os.Setenv(key, old[key])
			} else {
				_ = os.Unsetenv(key)
			}
		}
	}
}

type servedModel struct {
	Name         string   `json:"name"`
	Digest       string   `json:"digest"`
	Capabilities []string `json:"capabilities"`
	Details      struct {
		ParameterSize string `json:"parameter_size"`
		Quantization  string `json:"quantization_level"`
		ContextLength int    `json:"context_length"`
	} `json:"details"`
}

func discoverModels(endpoint string, w io.Writer) error {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(strings.TrimRight(endpoint, "/") + "/api/tags")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("discover: status %d", resp.StatusCode)
	}
	var doc struct {
		Models []servedModel `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}
	want := map[string]bool{}
	for _, m := range strings.Split(defaultModels, ",") {
		want[m] = true
	}
	for _, m := range doc.Models {
		if !want[m.Name] {
			continue
		}
		fmt.Fprintf(w, "%s digest=%s params=%s quant=%s ctx=%d caps=%s\n",
			m.Name, m.Digest, m.Details.ParameterSize, m.Details.Quantization,
			m.Details.ContextLength, strings.Join(m.Capabilities, ","))
	}
	return nil
}

func fail(what string, err error) {
	fmt.Fprintf(os.Stderr, "cloudmodeleval: %s: %v\n", what, err)
}
