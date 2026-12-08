package cloudeval

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/imhttran/agentic-sop/internal/agent"
)

// ToolConfig configures one bounded tool-loop execution.
type ToolConfig struct {
	Workload  Workload
	Reference Reference
	Workdir   string
	Gen       Generator
	Exec      Exec
	Fixture   Fixture
}

// ToolResult is the measured tool-loop outcome.
type ToolResult struct {
	Final      *ToolOutput
	Attempted  int
	OK         int
	Malformed  int
	Recovered  bool
	Iterations int
	Hits       []RequiredHit
	ToolsUsed  []string
}

type toolStep struct {
	Tool        string `json:"tool"`
	Path        string `json:"path,omitempty"`
	Query       string `json:"query,omitempty"`
	Answer      string `json:"answer,omitempty"`
	FailingTest string `json:"failing_test,omitempty"`
}

const toolProtocol = `
You are in a bounded tool loop. Return exactly one JSON object per turn, with no prose:
{"tool":"read_file","path":"relative/path"}
{"tool":"search_files","query":"literal text"}
{"tool":"run_tests"}
{"tool":"final","answer":"your answer","failing_test":"name of the failing test"}
Use only the tools listed by the harness. Read only paths inside the repository.`

// RunToolLoop drives the model through a bounded tool loop.
func RunToolLoop(ctx context.Context, cfg ToolConfig) (ToolResult, error) {
	exec := cfg.Exec
	if exec == nil {
		exec = LocalExec{}
	}
	base, err := fixtureSnapshot(cfg.Workdir, snapshotLimit(cfg.Workload))
	if err != nil {
		return ToolResult{}, err
	}
	transcript := cfg.Workload.Prompt + "\n\n" + base + "\n" + toolProtocol
	maxTurns := cfg.Workload.Limits.Requests
	if maxTurns <= 0 {
		maxTurns = 6
	}
	var result ToolResult
	for turn := 0; turn < maxTurns; turn++ {
		resp, err := cfg.Gen.Generate(ctx, agent.Request{
			Capability:         agent.Plan,
			Task:               "Tool step: " + cfg.Workload.ID,
			Input:              transcript,
			OutputRequirements: "One JSON tool call.",
		})
		if err != nil {
			return result, err
		}
		result.Iterations++
		step, err := parseToolStep(resp.Content)
		if err != nil {
			result.Malformed++
			transcript += "\n[harness] malformed tool call; return one valid JSON object."
			if result.Malformed > 2 {
				return result, fmt.Errorf("tool: too many malformed calls")
			}
			continue
		}
		if !allowedTool(cfg.Workload, step.Tool) {
			result.Malformed++
			transcript += "\n[harness] tool is not permitted; choose from the allowed list."
			continue
		}
		switch step.Tool {
		case "read_file":
			result.Attempted++
			text, err := readConfined(cfg.Workdir, step.Path)
			if err != nil {
				transcript += "\n[tool read_file] error: " + err.Error()
				continue
			}
			result.OK++
			result.ToolsUsed = appendUnique(result.ToolsUsed, "read_file")
			transcript += "\n[tool read_file " + step.Path + "]\n" + truncate(text, 4000)
		case "search_files":
			result.Attempted++
			hits, text := searchFiles(cfg.Workdir, step.Query)
			result.OK++
			result.ToolsUsed = appendUnique(result.ToolsUsed, "search_files")
			result.Hits = append(result.Hits, hits...)
			transcript += "\n[tool search_files " + step.Query + "]\n" + text
		case "run_tests":
			result.Attempted++
			run, err := exec.Run(ctx, cfg.Workdir, cfg.Fixture.Visible)
			if err != nil {
				transcript += "\n[tool run_tests] error: " + err.Error()
				continue
			}
			result.OK++
			result.ToolsUsed = appendUnique(result.ToolsUsed, "run_tests")
			transcript += "\n[tool run_tests]\n" + truncate(run.Output, 4000)
		case "final":
			result.Final = &ToolOutput{
				Answer:      step.Answer,
				FailingTest: step.FailingTest,
				ToolsUsed:   append([]string(nil), result.ToolsUsed...),
			}
			result.Recovered = result.Malformed > 0
			return result, nil
		default:
			result.Malformed++
			transcript += "\n[harness] unknown tool; choose read_file, search_files, run_tests, or final."
		}
	}
	return result, fmt.Errorf("tool: no final answer within %d turns", maxTurns)
}

func parseToolStep(raw string) (toolStep, error) {
	var step toolStep
	if err := json.Unmarshal([]byte(stripFences(raw)), &step); err != nil {
		return step, err
	}
	if strings.TrimSpace(step.Tool) == "" {
		return step, fmt.Errorf("missing tool")
	}
	return step, nil
}

func allowedTool(w Workload, tool string) bool {
	if tool == "final" {
		return true
	}
	for _, allowed := range w.ToolPermissions {
		if allowed == tool {
			return true
		}
	}
	return false
}

func readConfined(root, rel string) (string, error) {
	path, ok := safeRel(root, rel)
	if !ok {
		return "", fmt.Errorf("path %q is outside the repository", rel)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if isBinary(raw) {
		return "", fmt.Errorf("binary file")
	}
	return string(raw), nil
}

func searchFiles(root, query string) ([]RequiredHit, string) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, "empty query"
	}
	var hits []RequiredHit
	var b strings.Builder
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "out" || d.Name() == "hidden" {
				return filepath.SkipDir
			}
			return nil
		}
		if len(hits) >= 50 {
			return fmt.Errorf("stop")
		}
		raw, err := os.ReadFile(path)
		if err != nil || isBinary(raw) {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		for i, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, query) {
				hit := RequiredHit{Path: filepath.ToSlash(rel), Line: i + 1}
				hits = append(hits, hit)
				fmt.Fprintf(&b, "%s:%d: %s\n", hit.Path, hit.Line, strings.TrimSpace(line))
			}
		}
		return nil
	})
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Path != hits[j].Path {
			return hits[i].Path < hits[j].Path
		}
		return hits[i].Line < hits[j].Line
	})
	if b.Len() == 0 {
		return hits, "no matches"
	}
	return hits, b.String()
}

func appendUnique(list []string, value string) []string {
	for _, item := range list {
		if item == value {
			return list
		}
	}
	return append(list, value)
}
