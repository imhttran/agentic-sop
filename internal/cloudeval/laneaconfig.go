package cloudeval

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/imhttran/agentic-sop/internal/config"
	"github.com/imhttran/agentic-sop/internal/perf"
	"github.com/imhttran/agentic-sop/internal/projectdetect"
	"github.com/imhttran/agentic-sop/internal/validate"
)

// LaneAConfigRevision names the Lane A harness configuration a record was produced
// under. A record carries it so results from different harness configurations are
// never silently combined into one comparison.
//
// Revision history:
//   - lanea-validation-v1: deterministic validation policy written from the frozen
//     fixture; usage recovered from the child's persisted metrics; conservative
//     bounds for unknown usage.
//   - lanea-validation-v2: failure classification from the child's persisted typed
//     classification (no free-text substring matching), and usage provenance on
//     every lane. Acceptance, token, and cost accounting are unchanged.
//   - lanea-validation-v3: the assessment output requirement is evidence-neutral, so
//     it no longer instructs a candidate to base a verdict on a diff, test output,
//     or rubric that a task may not supply. Lane A behavior, acceptance, and
//     accounting are unchanged.
const LaneAConfigRevision = "lanea-validation-v3"

// ensureValidationConfig makes the materialized fixture a project SOP can verify.
//
// The governed implementation lifecycle fails closed when a task changes the
// repository and no validation command is configured, so Lane A must supply one.
// The policy is derived from the repository itself, never from the evaluated
// model:
//
//   - The required test command is the fixture's frozen visible check. That check
//     IS the workload's acceptance definition, so the governed gate and the frozen
//     scoring agree, and the same rule works for Go, Rust, Java, and Python.
//   - The build step is a no-op: the frozen check compiles what it tests.
//
// SOP's own project detection is used as confirming evidence: when it proposes
// exactly this test command for the fixture, the source is recorded as the
// detected convention (for the Go smoke fixture it is `go test ./...`). Detection
// is deliberately not used to add its build/lint categories: `gofmt -l` would fail
// a correct implementation for formatting alone, and `cargo build --locked`
// cannot succeed in fixtures without a lockfile, either of which would suppress
// the corpus's own acceptance evidence and break comparability.
//
// The configuration is written through the single template owner in
// internal/config, exactly as `sop init` does. An existing configuration is never
// overwritten; if it has no validation the execution fails closed before dispatch.
func ensureValidationConfig(workdir string, f Fixture) (source string, err error) {
	path := config.Path(workdir)
	if _, statErr := os.Stat(path); statErr == nil {
		cfg, loadErr := config.LoadDir(workdir)
		if loadErr != nil {
			return "", fmt.Errorf("lane A config: existing configuration: %w", loadErr)
		}
		if !validate.Enabled(cfg.Validation) {
			return "", errors.New("lane A config: existing configuration has no validation commands")
		}
		return "existing configuration", nil
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return "", fmt.Errorf("lane A config: %w", statErr)
	}

	policy, source, err := fixtureValidationPolicy(workdir, f)
	if err != nil {
		return "", err
	}
	tmpl := config.TemplateWithValidation(filepath.Base(workdir), policy, "Synthetic evaluation fixture: "+source+".")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("lane A config: %w", err)
	}
	if err := os.WriteFile(path, []byte(tmpl), 0o644); err != nil {
		return "", fmt.Errorf("lane A config: %w", err)
	}
	return source, nil
}

// fixtureValidationPolicy derives the deterministic validation commands.
func fixtureValidationPolicy(workdir string, f Fixture) (config.Validation, string, error) {
	command, err := visibleCommand(f)
	if err != nil {
		return config.Validation{}, "", err
	}
	source := "fixture visible check"
	if d := projectdetect.Detect(workdir); len(d.Validation.Test) == 1 && d.Validation.Test[0] == command {
		source = "fixture visible check, which is also SOP's detected test command for a " + string(d.Kind) + " project"
	}
	return config.Validation{Build: []string{"true"}, Test: []string{command}}, source, nil
}

// visibleCommand renders the fixture's frozen visible check as one shell command.
// The argv and environment are frozen corpus data; no part of the command comes
// from model output.
func visibleCommand(f Fixture) (string, error) {
	if len(f.Visible.Argv) > 0 {
		parts := make([]string, 0, len(f.Visible.Env)+len(f.Visible.Argv))
		keys := make([]string, 0, len(f.Visible.Env))
		for k := range f.Visible.Env {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			parts = append(parts, k+"="+shellQuote(f.Visible.Env[k]))
		}
		for _, arg := range f.Visible.Argv {
			parts = append(parts, shellQuote(arg))
		}
		return strings.Join(parts, " "), nil
	}
	if f.Visible.Builder == "javac" {
		if len(f.Visible.SourceDirs) == 0 || strings.TrimSpace(f.Visible.Main) == "" {
			return "", errors.New("lane A config: javac fixture has no source_dirs and main")
		}
		dirs := make([]string, 0, len(f.Visible.SourceDirs))
		for _, dir := range f.Visible.SourceDirs {
			dirs = append(dirs, shellQuote(dir))
		}
		// Mirrors internal/cloudeval's runJavac: compile every source under the
		// frozen source directories, then run the frozen entry point.
		return strings.Join([]string{
			"mkdir -p out",
			"find " + strings.Join(dirs, " ") + " -name '*.java' | sort > sources.txt",
			"javac -d out @sources.txt",
			"java -cp out " + shellQuote(f.Visible.Main),
		}, " && "), nil
	}
	return "", errors.New("lane A config: fixture has no deterministic visible check")
}

// shellQuote quotes one argument for `sh -c` only when it needs quoting.
func shellQuote(arg string) string {
	if arg == "" {
		return "''"
	}
	safe := true
	for _, r := range arg {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune("-_.=:/@+,%", r):
		default:
			safe = false
		}
		if !safe {
			break
		}
	}
	if safe {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// Usage provenance. Every record carries exactly one of these, so a measured
// value is never confused with a conservative bound or with an absent report.
const (
	// UsageSourceProvider is usage the provider reported for an in-process call.
	UsageSourceProvider = "provider_response"
	// UsageSourceChildStdout is the Lane A child's structured report.
	UsageSourceChildStdout = "child_stdout"
	// UsageSourceChildMetrics is usage recovered from the child's persisted run
	// metrics when its structured document was absent.
	UsageSourceChildMetrics = "child_metrics"
	// UsageSourceConservativeBound is the reserved allowance charged for unknown
	// usage. It is never a measurement.
	UsageSourceConservativeBound = "conservative_bound"
	// UsageSourceZeroDispatch records an established no-dispatch failure.
	UsageSourceZeroDispatch = "zero_dispatch"
	// UsageSourceUnavailable records usage that could neither be measured nor
	// bounded.
	UsageSourceUnavailable = "unavailable"
)

// selectPromptRunDir selects the child prompt run directory for this workdir. The
// materialized workdir is used by exactly one prompt invocation, so the run
// directories belong to this execution; when several exist they are ordered by
// their timestamp-shaped run id and the newest is used, which is deterministic and
// independent of filesystem timestamps. A wanted id always wins when present.
func selectPromptRunDir(workdir, wantRunID string) (string, bool, error) {
	base := filepath.Join(workdir, ".agent-sdlc", "runs", "prompts")
	entries, err := os.ReadDir(base)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dirs = append(dirs, e.Name())
	}
	if len(dirs) == 0 {
		return "", false, nil
	}
	sort.Strings(dirs)
	chosen := dirs[len(dirs)-1]
	if want := strings.TrimSpace(wantRunID); want != "" {
		for _, name := range dirs {
			if name == want {
				chosen = name
				break
			}
		}
	}
	return filepath.Join(base, chosen), true, nil
}

// recoverChildUsage reads the usage the child SOP process persisted beside its run
// artifacts. The child reports usage in the structured stdout document on a normal
// run; when it terminates abnormally that document may be absent or partial, but
// the run's metrics.json is written even on the failure path.
func recoverChildUsage(workdir, wantRunID string) (perf.Tokens, string, bool, error) {
	dir, ok, err := selectPromptRunDir(workdir, wantRunID)
	if err != nil || !ok {
		return perf.Tokens{}, "", false, err
	}
	path := filepath.Join(dir, "metrics.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return perf.Tokens{}, "", false, nil
		}
		return perf.Tokens{}, "", false, err
	}
	var doc struct {
		Tokens map[string]perf.Tokens `json:"tokens"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return perf.Tokens{}, "", false, fmt.Errorf("lane A usage: %s: %w", path, err)
	}
	if len(doc.Tokens) == 0 {
		return perf.Tokens{}, UsageSourceChildMetrics, false, nil
	}
	var total perf.Tokens
	for _, t := range doc.Tokens {
		total.Calls += t.Calls
		total.Input += t.Input
		total.Output += t.Output
		total.UnreportedCalls += t.UnreportedCalls
	}
	return total, UsageSourceChildMetrics, true, nil
}

// childClassification is the child's own typed failure classification, read from
// the run artifact SOP persists on a failed run. It is structured evidence: the
// evaluation never infers a failure class from free-form output text.
type childClassification struct {
	Kind   string
	Reason string
	Found  bool
}

// recoverChildClassification reads the persisted classification artifact. The
// artifact embeds failure.Classification at the top level (kind, disposition,
// confidence, reason), so a small local shape avoids coupling to the autonomy
// section.
func recoverChildClassification(workdir, wantRunID string) (childClassification, error) {
	dir, ok, err := selectPromptRunDir(workdir, wantRunID)
	if err != nil || !ok {
		return childClassification{}, err
	}
	path := filepath.Join(dir, "classification.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return childClassification{}, nil
		}
		return childClassification{}, fmt.Errorf("lane A classification: %w", err)
	}
	var doc struct {
		Kind   string `json:"kind"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return childClassification{}, fmt.Errorf("lane A classification: %s: %w", path, err)
	}
	kind := strings.TrimSpace(doc.Kind)
	return childClassification{Kind: kind, Reason: doc.Reason, Found: kind != ""}, nil
}
