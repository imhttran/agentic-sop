package ollamaagent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/imhttran/agentic-sop/internal/agent"
	"github.com/imhttran/agentic-sop/internal/perf"
)

// chatMessage is one message in an Ollama chat conversation. ToolCalls is
// populated on a response when the model used Ollama's native tool calling — in
// that case content is empty. It is never set on a request.
type chatMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	ToolCalls []ollamaToolCall `json:"tool_calls,omitempty"`
	// NativeToolCalls and ToolCallID carry the OpenAI-native transcript used by
	// the opt-in oMLX native-tools protocol. They are not serialized to Ollama.
	NativeToolCalls []toolCall `json:"-"`
	ToolCallID      string     `json:"-"`
}

// ollamaToolCall is one native tool call in a response. Arguments is kept raw
// because Ollama returns it as an object (not the string OpenAI uses).
type ollamaToolCall struct {
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

// toolCall is a normalized tool invocation, whatever protocol expressed it.
type toolCall struct {
	ID   string
	Name string
	Args map[string]any
}

// ollamaChatRequest is the request body for POST /api/chat. Format is either the
// string "json" (a single JSON object, which the tool protocol and the final
// outcome require) or a JSON schema object that constrains the model's output to
// that schema. It is json.RawMessage so both forms serialize identically to how
// Ollama expects them, without a second HTTP implementation. Think disables the
// model's reasoning channel (see chat).
type ollamaChatRequest struct {
	Model    string          `json:"model"`
	Messages []chatMessage   `json:"messages"`
	Stream   bool            `json:"stream"`
	Format   json.RawMessage `json:"format,omitempty"`
	Think    *bool           `json:"think,omitempty"`
	Options  *ollamaOptions  `json:"options,omitempty"`
}

// ollamaOptions carries the operator-owned output-token bound.
type ollamaOptions struct {
	NumPredict int `json:"num_predict,omitempty"`
}

// jsonFormatMode is the generic JSON-object response mode used by normal agent
// traffic: Ollama returns a single JSON object. A structured caller instead
// supplies a JSON schema (see chatStructured), which Ollama enforces.
var jsonFormatMode = json.RawMessage(`"json"`)

type ollamaChatResponse struct {
	Message chatMessage     `json:"message"`
	Error   json.RawMessage `json:"error"`
	// DoneReason is Ollama's stop reason for the turn. "length" means generation
	// stopped at the output-token limit, so the turn is incomplete and must not be
	// accepted as a final answer or used to dispatch a tool call.
	DoneReason string `json:"done_reason"`
	// PromptEvalCount and EvalCount are Ollama's input and output token counts.
	// They are pointers so an absent report is distinguished from a measured zero.
	PromptEvalCount *int `json:"prompt_eval_count"`
	EvalCount       *int `json:"eval_count"`
}

// errEmptyResponse is returned when the model produces no message content. It is
// retry-able: a model can occasionally emit an empty turn, and re-asking usually
// produces the answer. Reasoning is disabled (see chat) so this is rare.
var errEmptyResponse = errors.New("provider returned an empty response")

// maxProviderAttempts bounds the provider-call retry budget for one logical chat
// turn: the initial attempt plus at most two retries. It is small and fixed so a
// transient provider failure is absorbed at the provider boundary instead of
// consuming the task's retry or FIX-cycle budget, and can never become an
// unbounded loop.
const maxProviderAttempts = 3

// defaultProviderRetryDelay is the base delay before a provider retry. The delay
// grows linearly per attempt and is capped by maxProviderAttempts, so total retry
// latency stays small. It is a field on ollamaClient so a caller (or a test) can
// change or eliminate the wait.
const defaultProviderRetryDelay = 200 * time.Millisecond

// ollamaHTTPError is a non-2xx response from a chat provider. It carries the
// status code so the retry boundary decides from the type rather than by parsing
// the message, which is preserved unchanged for compatibility with failure
// classification. provider is empty for the historical Ollama path and "mlx"
// for the oMLX client, so the same retry policy reports the correct identity.
type ollamaHTTPError struct {
	provider   string
	statusCode int
	baseURL    string
	body       string
}

func (e *ollamaHTTPError) Error() string {
	return fmt.Sprintf("%s returned HTTP %d at %s: %s", providerLabel(e.provider), e.statusCode, e.baseURL, truncate(strings.TrimSpace(e.body), 512))
}

// ollamaTimeoutError is a provider call that exceeded the client timeout. It is a
// transient condition and is retried at the provider boundary. env names the
// timeout setting to raise, so an oMLX failure points at SOP_MLX_TIMEOUT rather
// than the Ollama setting.
type ollamaTimeoutError struct {
	provider string
	timeout  time.Duration
	env      string
}

func (e *ollamaTimeoutError) Error() string {
	env := e.env
	if env == "" {
		env = agent.EnvOllamaTimeout
	}
	return fmt.Sprintf("%s timed out after %s; raise %s to wait longer (for example %s=600s)", providerLabel(e.provider), e.timeout, env, env)
}

// ollamaTransportError is a failure to reach the provider (connection refused,
// reset, unavailable). It is transient and retryable, and it wraps the
// underlying error so a caller can still inspect it — in particular a
// context.Canceled that must never be retried.
type ollamaTransportError struct {
	provider string
	baseURL  string
	err      error
}

func (e *ollamaTransportError) Error() string {
	return fmt.Sprintf("%s unavailable at %s: %v", providerLabel(e.provider), e.baseURL, e.err)
}

func (e *ollamaTransportError) Unwrap() error { return e.err }

// providerLabel renders the execution identity for diagnostics. The empty value
// is the historical Ollama path, so existing messages are unchanged.
func providerLabel(provider string) string {
	if p := strings.TrimSpace(provider); p != "" {
		return p
	}
	return "ollama"
}

// chatClient is the single-turn chat entry point the bounded tool loop drives.
// The Ollama client and the oMLX OpenAI-compatible client both satisfy it, so the
// loop, tool executor, permission checks, edit tracking, and iteration limits are
// shared rather than reimplemented per provider.
type chatClient interface {
	chat(ctx context.Context, messages []chatMessage) (string, []toolCall, error)
}

// ollamaClient is a small client for Ollama's /api/chat endpoint. It is
// deliberately independent of SOP's Ollama provider: it needs multi-turn
// messages and a forced JSON format, which the provider's single-prompt boundary
// does not expose.
type ollamaClient struct {
	baseURL string
	model   string
	http    *http.Client
	// maxBytes bounds one response; maxOutputTokens is sent as options.num_predict.
	maxBytes        int
	maxOutputTokens int
	// retryDelay is the base delay between provider retries. It is bounded by
	// maxProviderAttempts, and a non-positive value disables the wait entirely.
	retryDelay time.Duration
}

func newOllamaClient(cfg Config) *ollamaClient {
	return &ollamaClient{
		baseURL:         strings.TrimRight(cfg.BaseURL, "/"),
		model:           cfg.Model,
		http:            &http.Client{Timeout: cfg.Timeout},
		maxBytes:        maxHTTPResponseBytes,
		maxOutputTokens: cfg.MaxOutputTokens,
		retryDelay:      defaultProviderRetryDelay,
	}
}

// chatOptions returns the Ollama options block for the operator-owned
// output-token bound, or nil when no bound was configured.
func (c *ollamaClient) chatOptions() *ollamaOptions {
	if c.maxOutputTokens <= 0 {
		return nil
	}
	return &ollamaOptions{NumPredict: c.maxOutputTokens}
}

// chat sends one non-streaming chat completion in the generic JSON mode,
// retrying transient provider failures at the provider boundary. It returns the
// assistant message's content and any native tool calls. A retry re-sends the
// SAME request/messages and happens before any returned tool call is executed, so
// a transient failure can never duplicate a tool invocation.
func (c *ollamaClient) chat(ctx context.Context, messages []chatMessage) (string, []toolCall, error) {
	return c.chatWithFormat(ctx, messages, jsonFormatMode)
}

// chatStructured sends one non-streaming chat completion constrained to a JSON
// schema, reusing the same transport, timeout, response-size bound, and provider
// retry as chat. It is how a caller that requires a structured contract (for
// example JEV) asks Ollama to enforce the output shape, rather than relying on the
// model to infer it from prose. A nil/empty schema degrades to the generic JSON
// mode rather than sending a malformed request.
func (c *ollamaClient) chatStructured(ctx context.Context, messages []chatMessage, schema json.RawMessage) (string, []toolCall, error) {
	if len(schema) == 0 {
		schema = jsonFormatMode
	}
	return c.chatWithFormat(ctx, messages, schema)
}

// chatWithFormat is the single bounded retry wrapper both chat and
// chatStructured drive: it re-issues the same request with the same format until
// it succeeds or the provider retry budget is exhausted.
func (c *ollamaClient) chatWithFormat(ctx context.Context, messages []chatMessage, format json.RawMessage) (string, []toolCall, error) {
	var lastErr error
	for attempt := 1; attempt <= maxProviderAttempts; attempt++ {
		content, calls, err := c.chatOnce(ctx, messages, format)
		if err == nil {
			return content, calls, nil
		}
		lastErr = err
		if attempt == maxProviderAttempts || !retryableProviderError(err) {
			return "", nil, err
		}
		if err := c.retryBackoff(ctx, attempt); err != nil {
			// The context ended while waiting to retry: stop immediately.
			return "", nil, err
		}
	}
	return "", nil, lastErr
}

// chatOnce performs exactly one HTTP request to Ollama's /api/chat. It never
// retries itself; chat/chatStructured are the bounded retry wrappers. It is a
// single-attempt operation so the retry policy lives in exactly one place.
func (c *ollamaClient) chatOnce(ctx context.Context, messages []chatMessage, format json.RawMessage) (string, []toolCall, error) {
	if len(format) == 0 {
		format = jsonFormatMode
	}
	// Thinking models (for example deepseek-v4.1-flash) emit some turns with an
	// empty content field and the reasoning in "thinking", and split a turn
	// across several tool calls. The harness only consumes content and speaks a
	// one-object-per-turn protocol, so reasoning is disabled: it is discarded
	// anyway and otherwise produces unusable empty turns.
	if err := perf.CheckTokenBudget(ctx); err != nil {
		return "", nil, err
	}
	if err := perf.CheckRequestBudget(ctx); err != nil {
		return "", nil, err
	}
	think := false
	body, err := json.Marshal(ollamaChatRequest{
		Model:    c.model,
		Messages: messages,
		Stream:   false,
		Format:   format,
		Think:    &think,
		Options:  c.chatOptions(),
	})
	if err != nil {
		return "", nil, fmt.Errorf("encode ollama request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", nil, fmt.Errorf("build ollama request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", nil, &ollamaTimeoutError{timeout: c.http.Timeout}
		}
		return "", nil, &ollamaTransportError{baseURL: c.baseURL, err: err}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(c.maxBytes)))
	if err != nil {
		return "", nil, fmt.Errorf("read ollama response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", nil, &ollamaHTTPError{statusCode: resp.StatusCode, baseURL: c.baseURL, body: string(data)}
	}

	var out ollamaChatResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return "", nil, fmt.Errorf("parse ollama response: %w", err)
	}
	if detail := rawErrorMessage(out.Error); detail != "" {
		return "", nil, fmt.Errorf("ollama: %s", detail)
	}
	reported := out.PromptEvalCount != nil && out.EvalCount != nil
	input, output := 0, 0
	if out.PromptEvalCount != nil {
		input = *out.PromptEvalCount
	}
	if out.EvalCount != nil {
		output = *out.EvalCount
	}
	perf.AddUsageWithReport(ctx, c.model, input, output, reported)
	// A turn the provider cut off at its output-token limit is incomplete. It is
	// rejected before normalizeToolCalls, so a partial tool call can never be
	// dispatched and a partial final object can never be accepted as the answer.
	if agent.OutputTokenLimited(out.DoneReason) {
		return "", nil, &agent.TruncationError{
			Provider: agent.ProviderOllama,
			Limit:    c.maxOutputTokens,
			Reason:   out.DoneReason,
		}
	}
	// A native tool call with empty content is a valid turn, never an empty
	// response: only content == "" with no tool calls is errEmptyResponse.
	calls := normalizeToolCalls(out.Message.ToolCalls)
	if strings.TrimSpace(out.Message.Content) == "" && len(calls) == 0 {
		return "", nil, errEmptyResponse
	}
	return out.Message.Content, calls, nil
}

// retryableProviderError reports whether a provider failure is transient and
// worth retrying at the provider boundary. Deterministic failures are never
// retried: a bad request, auth/permission, not-found, a request encoding error,
// invalid configuration, a malformed successful response, or cancellation.
func retryableProviderError(err error) bool {
	if err == nil {
		return false
	}
	// A cancelled or expired context is terminal whatever wrapped it: retrying a
	// request whose context is gone cannot succeed.
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	// A deterministic truncation is never retried: the same request under the same
	// cap reproduces it. The caller routes it through its own bounded recovery.
	var truncated *agent.TruncationError
	if errors.As(err, &truncated) {
		return false
	}
	if errors.Is(err, errEmptyResponse) {
		return true
	}
	var httpErr *ollamaHTTPError
	if errors.As(err, &httpErr) {
		// 429 (rate limited) and 5xx (server) are transient; 4xx other than 429 is
		// a deterministic client/protocol error.
		return httpErr.statusCode == http.StatusTooManyRequests || httpErr.statusCode >= http.StatusInternalServerError
	}
	var timeoutErr *ollamaTimeoutError
	if errors.As(err, &timeoutErr) {
		return true
	}
	var transportErr *ollamaTransportError
	if errors.As(err, &transportErr) {
		return true
	}
	return false
}

// retryBackoff waits before the next provider attempt. It is small and bounded
// (the delay grows linearly and never exceeds maxProviderAttempts steps), and it
// is context-aware: if the context ends first it returns the context error so the
// retry loop stops immediately.
func (c *ollamaClient) retryBackoff(ctx context.Context, attempt int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if delay := c.retryDelay * time.Duration(attempt); delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	return nil
}

// normalizeToolCalls converts Ollama's native tool calls into the harness's
// (name, args) form, dropping any without a name.
func normalizeToolCalls(raw []ollamaToolCall) []toolCall {
	out := make([]toolCall, 0, len(raw))
	for _, rc := range raw {
		name := strings.TrimSpace(rc.Function.Name)
		if name == "" {
			continue
		}
		out = append(out, toolCall{Name: name, Args: toolArguments(rc.Function.Arguments)})
	}
	return out
}

// toolArguments decodes a native call's arguments. The model mirrors the prompt's
// {"tool":...,"args":...} shape, so it often wraps the real arguments under a
// single "args" key; that wrapper is unwrapped here. The wrapper's value and the
// top-level arguments may each be either a JSON object or a JSON string holding
// one, and either form must decode to the same arguments: a shape that loses them
// makes the tool fail with "missing required argument" on a call the model
// believes is correct.
func toolArguments(raw json.RawMessage) map[string]any {
	if len(raw) == 0 {
		return map[string]any{}
	}
	m, err := decodeArgumentsObject(raw)
	if err != nil {
		var s string
		if json.Unmarshal(raw, &s) == nil {
			m, _ = decodeArgumentsObject([]byte(s))
		}
	}
	if m == nil {
		return map[string]any{}
	}
	if inner, ok := m["args"].(map[string]any); ok {
		return inner
	}
	if s, ok := m["args"].(string); ok {
		if inner, derr := decodeArgumentsObject([]byte(s)); derr == nil && inner != nil {
			return inner
		}
	}
	return m
}

// decodeArgumentsObject unmarshals one JSON object, first escaping raw control
// characters inside its strings. A model routinely writes a multi-line file body
// with literal newlines, which strict JSON rejects; the content parser already
// applies this leniency, and the native tool-call path must behave the same or
// those arguments are silently lost.
func decodeArgumentsObject(data []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err == nil {
		return m, nil
	}
	var escaped map[string]any
	if err := json.Unmarshal([]byte(escapeControlChars(string(data))), &escaped); err != nil {
		return nil, err
	}
	return escaped, nil
}

// rawErrorMessage extracts a message from Ollama's "error" field, which may be a
// plain string or an object with a "message".
func rawErrorMessage(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return strings.TrimSpace(s)
	}
	var obj struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil {
		return strings.TrimSpace(obj.Message)
	}
	return ""
}
