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
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/cloudeval"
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

	if *stageName == "" {
		fmt.Fprintln(os.Stderr, "cloudmodeleval: choose -freeze, -verify, -discover, or -stage")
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

	enforcer := cloudeval.NewEnforcer(budget, nil)
	usage := &perf.Usage{}
	runID := fmt.Sprintf("%s-%s", stage, time.Now().UTC().Format("20060102T150405Z"))
	ctx := context.Background()
	var all []cloudeval.Metrics
	var records []cloudeval.Record
	stop := false
	for _, model := range models {
		if stop {
			break
		}
		a, err := agent.NewOllama(*endpoint, model, *timeout)
		if err != nil {
			fail("provider "+model, err)
			return 1
		}
		runner := &cloudeval.Runner{
			Corpus:     corpus,
			Gen:        cloudeval.AgentGenerator{Agent: a, Name: model},
			Life:       cloudeval.ExecLifecycle{Endpoint: *endpoint, Model: model},
			Exec:       cloudeval.LocalExec{},
			Enforcer:   enforcer,
			OutDir:     *outDir,
			RunID:      runID,
			StageUsage: usage,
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
	if err := cloudeval.WriteStageReport(*outDir, stage, corpusSHA(*corpusDir), limit, all, records); err != nil {
		fail("report", err)
		return 1
	}
	fmt.Printf("stage %s complete: %d executions, %d accepted, committed requests=%d tokens=%d cost=$%.4f\n",
		stage, committed.Executions, countAccepted(all), committed.Requests, committed.Tokens, committed.CostUSD)
	fmt.Printf("artifacts: %s\n", *outDir)
	return 0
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
