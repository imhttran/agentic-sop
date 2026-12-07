// Package ollamaagent is a minimal, temporary coding-agent harness that lets
// SOP's command provider use a local Ollama model
// (deepseek-v4.1-flash:cloud) as its implementation agent.
//
// It is an implementation adapter, not a workflow authority. It reads and writes
// repository files and runs bounded, allow-listed commands through the shared
// toolharness controlled tools, then reports a structured outcome. SOP keeps
// ownership of task state, dependencies, retries, validation, review, quality
// gates, and human approval; this harness never touches .agent-sdlc/state.db and
// never commits, pushes, or rewrites history.
//
// The whole package is intentionally narrow: it exists only so an existing
// command-agent path can drive a plan, and is expected to be superseded by the
// Agent Harness V2 work. All repository access and command policy live in
// internal/toolharness, so there is one policy implementation, not two.
package ollamaagent

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/budget"
	"github.com/imhttran/agentic-sop/internal/redact"
	"github.com/imhttran/agentic-sop/internal/toolharness"
)

// Defaults for the bootstrap harness. The model settings (base URL, model,
// timeout) are configurable through the shared SOP_OLLAMA_* variables; the
// per-capability loop bounds live in PolicyFor, not in configuration, so the
// agent cannot run away and no single number governs every capability.
const (
	// DefaultModel is the model this bootstrap harness targets.
	DefaultModel = "deepseek-v4.1-flash:cloud"
	// DefaultBaseURL is Ollama's default local address.
	DefaultBaseURL = "http://127.0.0.1:11434"

	defaultTimeout        = 120 * time.Second
	defaultCommandTimeout = 120 * time.Second
	// defaultMaxToolCalls is a secondary bound on tool executions, independent of
	// the per-capability iteration budget. It mirrors the canonical budget default
	// so the two cannot drift.
	defaultMaxToolCalls   = budget.DefaultToolCalls
	defaultMaxOutputBytes = 256 << 10 // 256 KiB of tool output kept per call

	// defaultMaxAuditRecords bounds the in-memory audit trail kept per run.
	defaultMaxAuditRecords = 2048
	// defaultMaxTraceRecords bounds the in-memory per-turn trace kept per run.
	defaultMaxTraceRecords = 2048

	maxHTTPResponseBytes = 1 << 20

	// envToolAuditLog optionally names a file to append the durable tool audit
	// trail to. It is set by the operator and must not be SOP's state database:
	// the file is opened separately, so inspecting the audit never touches
	// .agent-sdlc/state.db.
	envToolAuditLog = "SOP_TOOL_AUDIT_LOG"
	// envToolTraceLog optionally names a file to append the per-turn trace to on a
	// failed run. SOP's command provider discards the harness's stderr, so without
	// this the turn history that explains a failure is lost; setting it gives every
	// failure a durable, inspectable trail. Like the audit sink it is operator-set
	// and never SOP's state database.
	envToolTraceLog = "SOP_OLLAMA_TRACE_LOG"
	// envWorkspaceRoots optionally declares additional task-authorized repository
	// roots as a JSON array of {"path":"<abs>","mode":"read"|"read-write"}. It is
	// trusted operator input, not model output: the model can only select an
	// authorized root by its exact canonical path.
	envWorkspaceRoots = "SOP_WORKSPACE_ROOTS"
	// envCommandEvidence optionally names a file to append each executed command's
	// captured evidence (JSONL: command, cwd, exit, output) to, so a task that
	// requires raw output has SOP-owned evidence. It is operator/SOP-set; like the
	// audit sink it is opened separately and is never SOP's state database.
	envCommandEvidence = "SOP_COMMAND_EVIDENCE_LOG"
)

// lookupEnv is indirected so tests can supply environment values without
// touching the process environment.
var lookupEnv = os.Getenv

// Config is the harness's settings.
type Config struct {
	// BaseURL and Model identify the Ollama endpoint and model.
	BaseURL string
	Model   string
	// Timeout bounds a single model/API call.
	Timeout time.Duration
	// MaxToolCalls bounds tool executions across the whole run.
	MaxToolCalls int
	// Budget is the canonical deterministic execution budget (iteration and
	// tool-call limits). It is resolved from the environment; a Config built
	// directly may leave it zero, and EffectiveBudget then supplies the defaults.
	Budget budget.Budget
	// CommandTimeout bounds a single run_command execution.
	CommandTimeout time.Duration
	// MaxOutputBytes bounds the output kept from a tool call.
	MaxOutputBytes int
	// MaxOutputTokens is the output-token bound sent to the model before dispatch
	// (Ollama's options.num_predict). ConfigFromEnv sets the operator value or
	// agent.DefaultMaxOutputTokens; zero (a hand-built Config) sends no cap.
	MaxOutputTokens int
	// Roots are additional task-authorized repository roots (read-only unless a
	// root is explicitly read-write). They come from trusted configuration/input.
	Roots []toolharness.Root
	// PrimaryRootMode selects the write policy of the primary root. The zero value
	// preserves the historical read-write root; RootReadOnly makes it read-only for
	// an analysis worker bound to its own workspace.
	PrimaryRootMode toolharness.RootMode
	// CommandEvidencePath, when set, receives captured command evidence as JSONL.
	CommandEvidencePath string
	// CargoAgentToolEnabled carries the project's cargo.agent_tool permission into
	// the shared tool harness. It is off unless the project explicitly enables it;
	// the harness still classifies every Cargo command before execution.
	CargoAgentToolEnabled bool
	// Redaction is the optional LLM02 C1 model-input policy. The zero value
	// preserves the previous behavior; a loaded policy is passed by the
	// composition root from the project configuration and external inventory.
	Redaction redact.Policy
	// Provider labels the execution identity in diagnostics and failure text.
	// Empty keeps the historical Ollama wording; "mlx" selects the oMLX
	// wording, so an oMLX failure never reports itself as an Ollama failure.
	Provider string
	// ModelEnv names the environment variable that supplied the model, for the
	// runtime visibility line. Empty keeps SOP_OLLAMA_MODEL.
	ModelEnv string
	// APIKey is the optional bearer token for an OpenAI-compatible endpoint. It
	// is never logged or recorded.
	APIKey string
	// EnableThinking allows the oMLX client to request a model's reasoning
	// channel. It is off by default: reasoning consumes the bounded output
	// budget and can leave a turn with no content or tool call.
	EnableThinking bool
	// NativeTools opts the governed oMLX loop into the provider's native tool
	// protocol. It is off by default; the existing JSON-in-content protocol is
	// unchanged unless an operator explicitly enables it.
	NativeTools bool
}

// EffectiveBudget returns the budget this harness enforces. A Config that was
// built directly and carries no budget uses the built-in defaults, with its
// explicit MaxToolCalls preserved, so nothing silently resets.
func (c Config) EffectiveBudget() budget.Budget {
	b := c.Budget
	if b == (budget.Budget{}) {
		b = budget.Defaults()
	}
	if c.MaxToolCalls > 0 {
		b.ToolCalls = c.MaxToolCalls
	}
	return b
}

// ConfigFromEnv reads the harness configuration from the environment. It reuses
// the same SOP_OLLAMA_* variables the Ollama provider uses, so a project already
// configured for Ollama needs no extra setup.
func ConfigFromEnv() (Config, error) {
	cfg := Config{
		BaseURL:        DefaultBaseURL,
		Model:          DefaultModel,
		Timeout:        defaultTimeout,
		MaxToolCalls:   defaultMaxToolCalls,
		CommandTimeout: defaultCommandTimeout,
		MaxOutputBytes: defaultMaxOutputBytes,
		ModelEnv:       agent.EnvOllamaModel,
	}
	if v := strings.TrimSpace(os.Getenv(agent.EnvOllamaBaseURL)); v != "" {
		cfg.BaseURL = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(os.Getenv(agent.EnvOllamaModel)); v != "" {
		cfg.Model = v
	}
	if v := strings.TrimSpace(os.Getenv(agent.EnvOllamaTimeout)); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("invalid %s %q: want a positive duration (for example 2m)", agent.EnvOllamaTimeout, v)
		}
		cfg.Timeout = d
	}
	// Resolve the canonical budget (iteration/tool-call limits) from the
	// environment. A non-positive value keeps the built-in default, so a malformed
	// override never disables a limit.
	cfg.Budget = budget.Resolve(os.Getenv, budget.Defaults())
	cfg.MaxToolCalls = cfg.Budget.ToolCalls
	maxOutputTokens, err := agent.MaxOutputTokensFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.MaxOutputTokens = maxOutputTokens
	cfg.CommandEvidencePath = strings.TrimSpace(os.Getenv(envCommandEvidence))
	if v := strings.TrimSpace(os.Getenv(envWorkspaceRoots)); v != "" {
		roots, err := parseWorkspaceRoots(v)
		if err != nil {
			return Config{}, err
		}
		cfg.Roots = roots
	}
	return cfg, nil
}

// parseWorkspaceRoots parses envWorkspaceRoots. An unrecognized mode defaults to
// read-only, so a malformed entry can only narrow access, never widen it.
func parseWorkspaceRoots(v string) ([]toolharness.Root, error) {
	var raw []struct {
		Path string `json:"path"`
		Mode string `json:"mode"`
	}
	if err := json.Unmarshal([]byte(v), &raw); err != nil {
		return nil, fmt.Errorf("invalid %s: want a JSON array of {\"path\":\"<abs>\",\"mode\":\"read\"|\"read-write\"}", envWorkspaceRoots)
	}
	var roots []toolharness.Root
	for _, r := range raw {
		path := strings.TrimSpace(r.Path)
		if path == "" {
			continue
		}
		mode := toolharness.RootMode(strings.ToLower(strings.TrimSpace(r.Mode)))
		if mode != toolharness.RootReadWrite {
			mode = toolharness.RootReadOnly
		}
		roots = append(roots, toolharness.Root{Path: path, Mode: mode})
	}
	return roots, nil
}

// configSource determines whether a configuration value came from an environment
// variable or is a hardcoded default.
func configSource(envVar string) string {
	if strings.TrimSpace(os.Getenv(envVar)) != "" {
		return "environment"
	}
	return "configuration"
}
