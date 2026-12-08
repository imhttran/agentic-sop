// Package dae is the evaluation-only budget and probe layer for DAE-001.
//
// It does not define a second budget system. Request and token enforcement use
// the existing internal/perf primitives:
//
//   - perf.CheckRequestBudget reserves a request before dispatch, so concurrent
//     or sequential probes cannot exceed the remaining request cap.
//   - perf.CheckTokenBudget refuses a request when reported token usage has
//     reached the remaining token cap and fails closed when usage is unreported.
//   - perf.Usage and perf.AddUsageWithReport account for the current run.
//
// This package adds only what an evaluation authorization needs on top:
// historical consumption, a machine-time cap, evidence verification, and a
// fail-closed preflight. It never selects, mutates, or falls back to a provider.
package dae

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AuthorizationVersion is the only supported authorization schema version.
const AuthorizationVersion = 1

// Limits is the operator-frozen DAE-001 ceiling.
type Limits struct {
	Requests       int64   `json:"requests"`
	TotalTokens    int64   `json:"total_tokens"`
	MachineMinutes float64 `json:"machine_minutes"`
	Concurrency    int     `json:"concurrency"`
}

// Consumed is historical or current consumption.
type Consumed struct {
	Requests       int64   `json:"requests"`
	InputTokens    int64   `json:"input_tokens"`
	OutputTokens   int64   `json:"output_tokens"`
	MachineSeconds float64 `json:"machine_seconds"`
}

// Evidence is one historical artifact and its expected SHA-256.
type Evidence struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// ResumeSeed records the partial execution a resume must continue. It is
// optional. When present, the resume runner verifies the existing attempts file
// matches this seed (hash and consumption) before dispatching missing attempts.
type ResumeSeed struct {
	Requests       int64   `json:"requests"`
	InputTokens    int64   `json:"input_tokens"`
	OutputTokens   int64   `json:"output_tokens"`
	MachineSeconds float64 `json:"machine_seconds"`
	AttemptsSHA256 string  `json:"attempts_sha256"`
}

// Candidate is one remaining compatibility probe.
type Candidate struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	Endpoint string `json:"endpoint"`
}

// Authorization is the recorded DAE-001 authorization and historical state.
type Authorization struct {
	Version      int         `json:"version"`
	ID           string      `json:"authorization"`
	AuthorizedBy string      `json:"authorized_by"`
	Limits       Limits      `json:"limits"`
	Consumed     Consumed    `json:"consumed"`
	Input        string      `json:"input"`
	InputSHA256  string      `json:"input_sha256"`
	Evidence     []Evidence  `json:"evidence"`
	Candidates   []Candidate `json:"candidates_remaining"`
	ResumeSeed   *ResumeSeed `json:"resume_seed,omitempty"`
}

// DryRunReport is the no-inference preflight result.
type DryRunReport struct {
	Authorization           string      `json:"authorization"`
	AuthorizedBy            string      `json:"authorized_by"`
	Limits                  Limits      `json:"limits"`
	Consumed                Consumed    `json:"consumed"`
	RemainingRequests       int64       `json:"remaining_requests"`
	RemainingTokens         int64       `json:"remaining_tokens"`
	RemainingMachineSeconds float64     `json:"remaining_machine_seconds"`
	Candidates              []Candidate `json:"candidates_remaining"`
	PlannedRequests         int         `json:"planned_requests"`
	Input                   string      `json:"input"`
	InputSHA256             string      `json:"input_sha256"`
	Evidence                []Evidence  `json:"evidence"`
	OK                      bool        `json:"ok"`
}

// LoadAuthorization strictly decodes and validates an authorization file.
func LoadAuthorization(path string) (*Authorization, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	var a Authorization
	if err := dec.Decode(&a); err != nil {
		return nil, fmt.Errorf("dae: decode authorization: %w", err)
	}
	if err := a.Validate(); err != nil {
		return nil, err
	}
	return &a, nil
}

// Validate reports the first authorization contract violation.
func (a Authorization) Validate() error {
	if a.Version != AuthorizationVersion {
		return fmt.Errorf("dae: unsupported authorization version %d", a.Version)
	}
	if strings.TrimSpace(a.ID) == "" {
		return fmt.Errorf("dae: authorization id is required")
	}
	if a.Limits.Requests <= 0 {
		return fmt.Errorf("dae: request limit must be positive")
	}
	if a.Limits.TotalTokens <= 0 {
		return fmt.Errorf("dae: token limit must be positive")
	}
	if a.Limits.MachineMinutes <= 0 {
		return fmt.Errorf("dae: machine limit must be positive")
	}
	if a.Limits.Concurrency != 1 {
		return fmt.Errorf("dae: DAE-001 requires concurrency 1, got %d", a.Limits.Concurrency)
	}
	if a.Consumed.Requests < 0 || a.Consumed.InputTokens < 0 || a.Consumed.OutputTokens < 0 || a.Consumed.MachineSeconds < 0 {
		return fmt.Errorf("dae: consumed values must be non-negative")
	}
	if a.Consumed.Requests > a.Limits.Requests {
		return fmt.Errorf("dae: historical requests %d exceed limit %d", a.Consumed.Requests, a.Limits.Requests)
	}
	if used := a.Consumed.InputTokens + a.Consumed.OutputTokens; used > a.Limits.TotalTokens {
		return fmt.Errorf("dae: historical tokens %d exceed limit %d", used, a.Limits.TotalTokens)
	}
	if a.Consumed.MachineSeconds > a.Limits.MachineMinutes*60 {
		return fmt.Errorf("dae: historical machine seconds %.1f exceed limit %.1f", a.Consumed.MachineSeconds, a.Limits.MachineMinutes*60)
	}
	if strings.TrimSpace(a.Input) == "" {
		return fmt.Errorf("dae: input path is required")
	}
	if err := validSHA256(a.InputSHA256); err != nil {
		return fmt.Errorf("dae: input hash: %w", err)
	}
	if len(a.Evidence) == 0 {
		return fmt.Errorf("dae: at least one historical evidence artifact is required")
	}
	seenEvidence := map[string]bool{}
	for i, e := range a.Evidence {
		if strings.TrimSpace(e.Path) == "" {
			return fmt.Errorf("dae: evidence %d has no path", i)
		}
		if seenEvidence[e.Path] {
			return fmt.Errorf("dae: duplicate evidence path %q", e.Path)
		}
		seenEvidence[e.Path] = true
		if err := validSHA256(e.SHA256); err != nil {
			return fmt.Errorf("dae: evidence %q: %w", e.Path, err)
		}
	}
	if len(a.Candidates) == 0 {
		return fmt.Errorf("dae: at least one remaining candidate is required")
	}
	seen := map[string]bool{}
	for i, c := range a.Candidates {
		if strings.TrimSpace(c.ID) == "" {
			return fmt.Errorf("dae: candidate %d has no id", i)
		}
		if seen[c.ID] {
			return fmt.Errorf("dae: duplicate candidate id %q", c.ID)
		}
		seen[c.ID] = true
		switch strings.ToLower(strings.TrimSpace(c.Provider)) {
		case "clef", "nimble":
		default:
			return fmt.Errorf("dae: candidate %q has unsupported provider %q", c.ID, c.Provider)
		}
		if strings.TrimSpace(c.Endpoint) == "" {
			return fmt.Errorf("dae: candidate %q has no endpoint", c.ID)
		}
	}
	if int64(len(a.Candidates)) > a.RemainingRequests() {
		return fmt.Errorf("dae: %d candidates exceed %d remaining requests", len(a.Candidates), a.RemainingRequests())
	}
	if a.ResumeSeed != nil {
		if err := a.ResumeSeed.Validate(); err != nil {
			return fmt.Errorf("dae: resume_seed: %w", err)
		}
		if a.ResumeSeed.Requests > a.Consumed.Requests {
			return fmt.Errorf("dae: resume_seed requests %d exceed consumed %d", a.ResumeSeed.Requests, a.Consumed.Requests)
		}
		if used := a.ResumeSeed.InputTokens + a.ResumeSeed.OutputTokens; used > a.Consumed.InputTokens+a.Consumed.OutputTokens {
			return fmt.Errorf("dae: resume_seed tokens %d exceed consumed %d", used, a.Consumed.InputTokens+a.Consumed.OutputTokens)
		}
		if a.ResumeSeed.MachineSeconds > a.Consumed.MachineSeconds+1e-6 {
			return fmt.Errorf("dae: resume_seed machine seconds %.3f exceed consumed %.3f", a.ResumeSeed.MachineSeconds, a.Consumed.MachineSeconds)
		}
	}
	return nil
}

// RemainingRequests is the request capacity left after historical consumption.
func (a Authorization) RemainingRequests() int64 { return a.Limits.Requests - a.Consumed.Requests }

// RemainingTokens is the token capacity left after historical consumption.
func (a Authorization) RemainingTokens() int64 {
	return a.Limits.TotalTokens - a.Consumed.InputTokens - a.Consumed.OutputTokens
}

// RemainingMachineSeconds is the machine-time capacity left after historical
// consumption.
func (a Authorization) RemainingMachineSeconds() float64 {
	return a.Limits.MachineMinutes*60 - a.Consumed.MachineSeconds
}

// VerifyEvidence checks that every historical artifact and the frozen input
// still match their recorded hashes. It rejects paths outside root.
func (a Authorization) VerifyEvidence(root string) error {
	root = filepath.Clean(root)
	if err := verifyOne(root, a.Input, a.InputSHA256); err != nil {
		return fmt.Errorf("dae: input: %w", err)
	}
	for _, e := range a.Evidence {
		if err := verifyOne(root, e.Path, e.SHA256); err != nil {
			return fmt.Errorf("dae: evidence %q: %w", e.Path, err)
		}
	}
	return nil
}

func verifyOne(root, path, want string) error {
	if filepath.IsAbs(path) {
		return fmt.Errorf("absolute path %q is not allowed", path)
	}
	resolved := filepath.Join(root, filepath.Clean(path))
	rel, err := filepath.Rel(root, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path %q escapes the repository root", path)
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return fmt.Errorf("sha256 mismatch: got %s, want %s", got, want)
	}
	return nil
}

func validSHA256(s string) error {
	if len(s) != 64 {
		return fmt.Errorf("sha256 must be 64 hex characters")
	}
	if _, err := hex.DecodeString(s); err != nil {
		return fmt.Errorf("sha256 is not valid hex: %w", err)
	}
	return nil
}

// DryRun validates the authorization and returns the no-inference plan. It
// never creates a provider and never sends a request.
func (a Authorization) DryRun() (DryRunReport, error) {
	if err := a.Validate(); err != nil {
		return DryRunReport{}, err
	}
	if a.RemainingRequests() <= 0 {
		return DryRunReport{}, fmt.Errorf("dae: no requests remaining")
	}
	if a.RemainingTokens() <= 0 {
		return DryRunReport{}, fmt.Errorf("dae: no tokens remaining")
	}
	if a.RemainingMachineSeconds() <= 0 {
		return DryRunReport{}, fmt.Errorf("dae: no machine time remaining")
	}
	return DryRunReport{
		Authorization:           a.ID,
		AuthorizedBy:            a.AuthorizedBy,
		Limits:                  a.Limits,
		Consumed:                a.Consumed,
		RemainingRequests:       a.RemainingRequests(),
		RemainingTokens:         a.RemainingTokens(),
		RemainingMachineSeconds: a.RemainingMachineSeconds(),
		Candidates:              append([]Candidate(nil), a.Candidates...),
		PlannedRequests:         len(a.Candidates),
		Input:                   a.Input,
		InputSHA256:             a.InputSHA256,
		Evidence:                append([]Evidence(nil), a.Evidence...),
		OK:                      true,
	}, nil
}

// MachineLimit is the total machine-time ceiling as a duration.
func (a Authorization) MachineLimit() time.Duration {
	return time.Duration(a.Limits.MachineMinutes * float64(time.Minute))
}

// HashFile returns the lowercase hex SHA-256 of a file's bytes.
func HashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Validate reports the first resume-seed contract violation.
func (r ResumeSeed) Validate() error {
	if r.Requests <= 0 {
		return fmt.Errorf("requests must be positive")
	}
	if r.InputTokens < 0 || r.OutputTokens < 0 || r.MachineSeconds < 0 {
		return fmt.Errorf("values must be non-negative")
	}
	if err := validSHA256(r.AttemptsSHA256); err != nil {
		return fmt.Errorf("attempts hash: %w", err)
	}
	return nil
}
