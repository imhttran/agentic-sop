package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/normalize"
)

// EnvAgentCommand names the environment variable that configures the
// subprocess-backed agent. Its value is a shell command that reads a JSON
// Request on stdin and writes the model's raw output to stdout.
const EnvAgentCommand = "SOP_AGENT_COMMAND"

// EnvAgentCommandTimeout bounds one command-agent invocation. It uses the same
// duration syntax and default as the provider timeouts, so an external agent
// command cannot run forever when the caller's context has no deadline.
const EnvAgentCommandTimeout = "SOP_AGENT_COMMAND_TIMEOUT"

// legacyEnvAgentCommand is the pre-rename variable name, still accepted so
// existing configurations keep working.
const legacyEnvAgentCommand = "AGENT_SDLC_AGENT_COMMAND"

// CommandAgent is an Agent backed by an external command. It keeps the model
// provider out of the application: any harness that speaks the stdin/stdout
// contract can be configured through the environment.
type CommandAgent struct {
	command string
	// class is the model class routing selected, exported to the command as
	// EnvSelectedClass so one command can vary its settings per class.
	class string
	// timeout bounds one invocation; maxOutput bounds retained stdout.
	timeout   time.Duration
	maxOutput int
	// dir is the command's working directory. Empty keeps the process working
	// directory, which is the historical behavior.
	dir string
}

// EnvSelectedClass names the variable set in the command's environment to the
// model class routing selected (small, medium, large). It is absent when routing
// is inactive.
const EnvSelectedClass = "SOP_SELECTED_CLASS"

// WithClass returns a copy of a that exports class to the command as
// EnvSelectedClass. An empty class exports nothing.
func (a *CommandAgent) WithClass(class string) *CommandAgent {
	c := *a
	c.class = class
	return &c
}

// WithDir returns a copy of a that runs its command in dir. An empty dir keeps
// the process working directory, so existing callers are unchanged. It is how a
// per-worker agent is bound to an isolated workspace.
func (a *CommandAgent) WithDir(dir string) *CommandAgent {
	c := *a
	c.dir = strings.TrimSpace(dir)
	return &c
}

// NewCommandAgent returns a CommandAgent that runs command via the shell.
func NewCommandAgent(command string) *CommandAgent {
	return &CommandAgent{command: command, timeout: defaultProviderTimeout, maxOutput: maxResponseBytes}
}

// Capabilities declares that the command agent serves every capability.
func (a *CommandAgent) Capabilities() Capabilities { return AllCapabilities() }

// NewCommandAgentFromEnv builds a CommandAgent from EnvAgentCommand, falling
// back to the legacy variable name, and returns an error when neither is set.
func NewCommandAgentFromEnv() (Agent, error) {
	command := strings.TrimSpace(os.Getenv(EnvAgentCommand))
	if command == "" {
		command = strings.TrimSpace(os.Getenv(legacyEnvAgentCommand))
	}
	if command == "" {
		return nil, fmt.Errorf("no agent configured: set %s", EnvAgentCommand)
	}
	timeout, err := timeoutFromEnv(EnvAgentCommandTimeout)
	if err != nil {
		return nil, err
	}
	a := NewCommandAgent(command)
	a.timeout = timeout
	return a, nil
}

// Generate validates the request, serialises it as JSON to the command's
// stdin, and returns the command's stdout as the response content. Context
// cancellation terminates the command and returns a distinguishable error.
func (a *CommandAgent) Generate(ctx context.Context, request Request) (Response, error) {
	if err := request.Validate(); err != nil {
		return Response{}, err
	}

	payload, err := json.Marshal(request)
	if err != nil {
		return Response{}, fmt.Errorf("agent %s: encode request: %w", request.Capability, err)
	}

	timeout := a.timeout
	if timeout <= 0 {
		timeout = defaultProviderTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "sh", "-c", a.command)
	if a.dir != "" {
		cmd.Dir = a.dir
	}
	cmd.Stdin = bytes.NewReader(payload)
	cmd.SysProcAttr = sysProcAttrKill()
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		if err := terminateGroup(cmd.Process.Pid); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	// The group kill closes the output pipes with the process; WaitDelay is a
	// teardown bound if a descendant somehow keeps one open.
	cmd.WaitDelay = 2 * time.Second
	if a.class != "" {
		cmd.Env = append(os.Environ(), EnvSelectedClass+"="+a.class)
	}

	maxOutput := a.maxOutput
	if maxOutput <= 0 {
		maxOutput = maxResponseBytes
	}
	stdout := newLimitedBuffer(maxOutput)
	stderr := newLimitedBuffer(maxErrorDetail)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		if ctxErr := runCtx.Err(); ctxErr != nil {
			if errors.Is(ctxErr, context.DeadlineExceeded) {
				return Response{}, fmt.Errorf("agent %s timed out after %s: %w", request.Capability, timeout, ctxErr)
			}
			return Response{}, fmt.Errorf("agent %s canceled: %w", request.Capability, ctxErr)
		}
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return Response{}, fmt.Errorf("agent %s failed: %w: %s", request.Capability, err, detail)
		}
		return Response{}, fmt.Errorf("agent %s failed: %w", request.Capability, err)
	}

	// stderr is diagnostic only and is never merged into successful content.
	content := stdout.String()
	if strings.TrimSpace(content) == "" {
		return Response{}, fmt.Errorf("agent %s returned empty output", request.Capability)
	}

	return Response{Content: content, Outcome: ParseOutcome(content)}, nil
}

// limitedBuffer retains at most limit bytes while counting everything written,
// so a command that streams output cannot make the caller allocate it. It is the
// command-agent counterpart of the tool harness's bounded capture.
type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
	total int
}

func newLimitedBuffer(limit int) *limitedBuffer {
	if limit <= 0 {
		limit = maxResponseBytes
	}
	return &limitedBuffer{limit: limit}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	b.total += len(p)
	if room := b.limit - b.buf.Len(); room > 0 {
		if len(p) > room {
			b.buf.Write(p[:room])
		} else {
			b.buf.Write(p)
		}
	}
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	if b.total > b.limit {
		return b.buf.String() + fmt.Sprintf("\n… [truncated %d bytes]", b.total-b.limit)
	}
	return b.buf.String()
}

// CommandHarness adapts a CommandAgent to the Harness interface, enabling the
// command provider to be used as an engineering-execution layer without blurring
// the provider/harness separation. It delegates every Execute() call to the
// wrapped agent's Generate() method and returns the result directly.
type CommandHarness struct {
	agent *CommandAgent
}

// NewCommandHarness returns a CommandHarness wrapping the given agent.
func NewCommandHarness(agent *CommandAgent) *CommandHarness {
	return &CommandHarness{agent: agent}
}

// Execute delegates to the wrapped agent's Generate method.
func (h *CommandHarness) Execute(ctx context.Context, request Request) (Response, error) {
	return h.agent.Generate(ctx, request)
}

// outcomeWire mirrors the structured execution outcome a command agent may return
// for a mutating capability.
type outcomeWire struct {
	Status          string              `json:"status"`
	Summary         string              `json:"summary"`
	Reason          string              `json:"reason"`
	ChangesExpected *bool               `json:"changes_expected"`
	Completion      string              `json:"completion,omitempty"`
	Evidence        *CompletionEvidence `json:"evidence,omitempty"`
	// Planner carries the structured planner request when status is needs_planner. It
	// is the executor-created question SOP persists before parking the run.
	Planner *PlannerRequest `json:"planner,omitempty"`
}

// ParseOutcome recognizes a structured execution outcome in content. It returns
// nil for a legacy prose response, for content that is not JSON, or for JSON
// without a recognized status, so the protocol change is backward compatible.
// When changes_expected is omitted for a completed outcome it defaults to true
// (the agent intended to change the repository), which is the stricter choice.
// It is exported so the native in-process harness path parses outcomes with
// exactly the same rules as the command provider.
func ParseOutcome(content string) *Outcome {
	data, err := normalize.JSON(content)
	if err != nil || len(data) == 0 || data[0] != '{' {
		return nil
	}

	var wire outcomeWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil
	}

	var status OutcomeStatus
	switch wire.Status {
	case string(OutcomeCompleted):
		status = OutcomeCompleted
	case string(OutcomeNeedsHuman):
		status = OutcomeNeedsHuman
	case string(OutcomeNeedsPlanner):
		status = OutcomeNeedsPlanner
	case string(OutcomeFailed):
		status = OutcomeFailed
	default:
		return nil
	}

	outcome := &Outcome{
		Status:     status,
		Summary:    strings.TrimSpace(wire.Summary),
		Reason:     strings.TrimSpace(wire.Reason),
		Completion: wire.Completion,
		Evidence:   wire.Evidence,
	}
	// Planner is meaningful only for a needs_planner outcome. The executor still
	// validates the request (question text, return stage) before a question is raised.
	if status == OutcomeNeedsPlanner {
		outcome.Planner = wire.Planner
	}
	// ChangesExpected is meaningful only for a completed outcome; a completed
	// outcome without the field intends to change the repository (the stricter
	// default). For needs_human and failed it stays false.
	if status == OutcomeCompleted {
		outcome.ChangesExpected = true
		if wire.ChangesExpected != nil {
			outcome.ChangesExpected = *wire.ChangesExpected
		}
	}
	return outcome
}
