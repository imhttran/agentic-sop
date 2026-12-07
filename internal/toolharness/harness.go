// Package toolharness is SOP's controlled tool harness: the single place where a
// model may read and modify repository files, run policy-checked commands, and
// inspect Git state. It is an execution adapter, never a workflow authority:
// SOP keeps ownership of task state, validation, review, retries, and human
// gates, and this harness never touches .agent-sdlc/state.db, never commits,
// pushes, merges, resets, or cleans, and reports a structured outcome for
// IMPLEMENT and FIX.
//
// The harness exposes exactly eight tools — read_file, write_file, create_file,
// list_files, search_files, run_command, git_status, and git_diff — and every
// invocation is policy checked and audited.
package toolharness

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/imhttran/agentic-sop/internal/commandpolicy"
)

// Tool names, kept in one place so the registry and the prompt cannot drift.
const (
	ToolReadFile    = "read_file"
	ToolWriteFile   = "write_file"
	ToolCreateFile  = "create_file"
	ToolDeleteFile  = "delete_file"
	ToolRestoreFile = "restore_file"
	ToolCopyFile    = "copy_file"
	ToolRewriteFile = "rewrite_file"
	ToolListFiles   = "list_files"
	ToolSearchFiles = "search_files"
	ToolRunCommand  = "run_command"
	ToolGitStatus   = "git_status"
	ToolGitDiff     = "git_diff"
)

// Tools returns the canonical tool names in a stable order. This is the harness's
// advertised surface; a request for any other tool is refused.
func Tools() []string {
	return []string{
		ToolReadFile, ToolWriteFile, ToolCreateFile, ToolDeleteFile, ToolRestoreFile,
		ToolCopyFile, ToolRewriteFile, ToolListFiles, ToolSearchFiles, ToolRunCommand, ToolGitStatus, ToolGitDiff,
	}
}

// Bounds keep a single tool call from exhausting memory or producing an
// unbounded result.
const (
	maxListEntries     = 500
	maxSearchMatches   = 200
	maxSearchFileBytes = 512 << 10
)

// RootMode is an authorized root's write policy.
type RootMode string

const (
	// RootReadWrite permits a root's files to be read and modified.
	RootReadWrite RootMode = "read-write"
	// RootReadOnly permits a root's files to be read only; every write tool is
	// refused there and never counts as repository progress.
	RootReadOnly RootMode = "read"
)

// Root is one task-authorized repository root beyond the primary root. Roots are
// supplied from trusted configuration/input state; model output can only select
// an authorized root by its exact canonical path, never create one.
type Root struct {
	Path string
	Mode RootMode
}

// Config is the harness's execution settings.
type Config struct {
	// CommandTimeout bounds a single run_command execution.
	CommandTimeout time.Duration
	// MaxOutputBytes bounds the output kept from a tool call.
	MaxOutputBytes int
	// Roots are additional task-authorized repository roots. Any root that is not
	// disjoint from the primary root is ignored, so an accidental overlap cannot
	// widen the primary boundary.
	Roots []Root
	// PrimaryRootMode selects the write policy of the primary repository root.
	// The zero value and RootReadWrite preserve the historical read-write primary
	// root, so existing callers are unchanged. RootReadOnly makes the primary root
	// read-only: every mutation tool and repository-mutating shell command is
	// refused there. Any other value fails closed to RootReadOnly in New and is
	// rejected by NewChecked, so a misconfiguration can never widen the boundary.
	PrimaryRootMode RootMode
	// CargoAgentToolEnabled, when true, lets a supported Cargo command (build,
	// test, check, clippy, fmt --check) run through internal/commandpolicy.
	// It is off by default and independent of the acceptance-check permission.
	CargoAgentToolEnabled bool
	// EvidenceSink, when set, receives each executed command's captured evidence
	// (command, cwd, exit code, and the exact output the harness captured, already
	// bounded and truncation-marked). It is how a caller that opts a task into raw
	// output owns that evidence; it never changes the tool result.
	EvidenceSink func(CommandEvidence)
	// IsolateCommands is deprecated and has no effect: isolation is mandatory for
	// every model-reachable execution (M1 + G3 + G4). It is retained so existing
	// construction sites keep compiling; there is no value that disables the sandbox.
	IsolateCommands bool
}

// CommandEvidence is one executed command's captured evidence for a task that
// requires raw output. Output is the harness's exact captured stdout+stderr,
// bounded by MaxOutputBytes and marked when truncated.
type CommandEvidence struct {
	Command string
	Cwd     string
	Exit    int
	Output  string
}

// DefaultConfig returns the built-in execution bounds.
func DefaultConfig() Config {
	return Config{
		CommandTimeout: 120 * time.Second,
		MaxOutputBytes: 256 << 10,
	}
}

// Sentinel errors, so callers can classify a refusal without matching on an
// error message. Policy denials (a disallowed command, a protected path) are
// distinguishable from an execution failure, which is what the audit uses to
// record an allow/deny decision.
var (
	// errCommandNotAllowed is the sentinel for a command-policy refusal.
	errCommandNotAllowed = errors.New("command not allowed")
	// ErrProtectedPath is the sentinel for a refusal to touch SOP's state
	// database. It is exported so adapters and tests can classify a denial with
	// errors.Is instead of string matching.
	ErrProtectedPath = errors.New("refusing to access SOP state")
	// ErrSensitivePath is the sentinel for a refusal to read, search, or copy a
	// credential-bearing path under the approved model-input policy. It is a
	// policy denial, not an execution failure, so the audit classifies it as one.
	ErrSensitivePath = errors.New("refusing to expose a credential-bearing path")
	// errUnauthorizedRoot is the sentinel for a root selector that does not name
	// an authorized root: a model-supplied absolute path is never trusted on its
	// own.
	errUnauthorizedRoot = errors.New("unauthorized repository root")
	// errReadOnlyRoot is the sentinel for a write refused because the selected
	// authorized root is read-only.
	errReadOnlyRoot = errors.New("repository root is read-only")
)

// Harness dispatches controlled tool calls inside a repository root. It is safe
// for sequential use by one agent loop; it is not designed for concurrent calls.
type Harness struct {
	root    string           // canonical primary repository root
	roots   []authorizedRoot // primary root first, then authorized external roots
	cfg     Config
	auditor Auditor
	// isolation is the sandbox detail of the current run_command, for the audit.
	isolation string

	// identity is the bounded protected-inode registry used by the content
	// tools to deny ordinary-name hardlink aliases. It is built lazily once per
	// harness and merged after content writes.
	identity *identityRegistry

	// snaps holds each file's content from just before the current invocation
	// first changed it, keyed by absolute path, so restore_file undoes only this
	// invocation's edits (see BeginInvocation).
	snapMu sync.Mutex
	snaps  map[string]fileSnap
}

// fileSnap is a file's state before an invocation first changed it.
type fileSnap struct {
	exists bool
	data   []byte
	mode   os.FileMode
}

// BeginInvocation starts a new undo scope: restore_file can then return a file
// only to the content it had when this invocation began. A harness is shared by
// every task of a run, so the scope must start per invocation; restoring to the
// last commit instead would discard earlier tasks' uncommitted work.
func (h *Harness) BeginInvocation() {
	h.snapMu.Lock()
	h.snaps = nil
	h.snapMu.Unlock()
}

// snapshot records path's current state if this invocation has not changed it yet.
func (h *Harness) snapshot(path string) {
	h.snapMu.Lock()
	defer h.snapMu.Unlock()
	if _, done := h.snaps[path]; done {
		return
	}
	if h.snaps == nil {
		h.snaps = map[string]fileSnap{}
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		h.snaps[path] = fileSnap{}
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return // unreadable: leave it unrecorded, so restore cannot guess
	}
	h.snaps[path] = fileSnap{exists: true, data: data, mode: info.Mode().Perm()}
}

// authorizedRoot is a resolved, authorized execution root.
type authorizedRoot struct {
	path    string // canonical absolute path
	mode    RootMode
	primary bool
}

// New returns a Harness rooted at root, using cfg and auditing through auditor.
// A nil auditor discards audit records.
func New(root string, cfg Config, auditor Auditor) *Harness {
	canonical := canonicalDir(root)
	if cfg.MaxOutputBytes <= 0 {
		// A missing or malformed output bound must never disable the bound; the
		// built-in default keeps every capture finite.
		cfg.MaxOutputBytes = DefaultConfig().MaxOutputBytes
	}
	// Resolve once and store the enforced value, so the harness and its recorded
	// configuration cannot diverge (an unknown mode fails closed to read-only).
	primaryMode := resolvePrimaryRootMode(cfg)
	cfg.PrimaryRootMode = primaryMode
	h := &Harness{
		root:     canonical,
		cfg:      cfg,
		auditor:  auditor,
		identity: &identityRegistry{},
		roots:    []authorizedRoot{{path: canonical, mode: primaryMode, primary: true}},
	}
	for _, r := range cfg.Roots {
		p := canonicalDir(strings.TrimSpace(r.Path))
		if p == "" || pathWithin(p, canonical) || pathWithin(canonical, p) {
			continue // empty, or overlapping the primary root: never widen the boundary
		}
		mode := r.Mode
		if mode != RootReadOnly && mode != RootReadWrite {
			mode = RootReadOnly
		}
		h.roots = append(h.roots, authorizedRoot{path: p, mode: mode})
	}
	return h
}

// NewChecked is New with explicit validation and fails closed. An unknown
// PrimaryRootMode, or a read-only request that cannot be established (for example
// an empty primary root), returns an error instead of constructing a harness.
// It never silently downgrades a read-only request to read-write, and it does not
// depend on the caller invoking Config.Validate: validation happens here.
func NewChecked(root string, cfg Config, auditor Auditor) (*Harness, error) {
	if err := validatePrimaryRootMode(cfg.PrimaryRootMode); err != nil {
		return nil, err
	}
	if cfg.PrimaryRootMode == RootReadOnly && canonicalDir(root) == "" {
		return nil, fmt.Errorf("toolharness: cannot establish a read-only primary root from an empty path")
	}
	h := New(root, cfg, auditor)
	// Defensive assertion: the constructed primary root must honor the requested
	// mode. New resolves the same value, so this can only fail if a future change
	// reintroduces a silent downgrade.
	want := resolvePrimaryRootMode(cfg)
	if h.roots[0].mode != want {
		return nil, fmt.Errorf("toolharness: primary root mode %q is not enforceable", cfg.PrimaryRootMode)
	}
	return h, nil
}

// resolvePrimaryRootMode returns the enforced primary-root write policy. An
// omitted or RootReadWrite mode is read-write; RootReadOnly stays read-only; any
// other value fails closed to RootReadOnly so a typo can never widen the
// boundary. Callers that want a validation error use NewChecked.
func resolvePrimaryRootMode(cfg Config) RootMode {
	switch cfg.PrimaryRootMode {
	case "", RootReadWrite:
		return RootReadWrite
	case RootReadOnly:
		return RootReadOnly
	default:
		return RootReadOnly
	}
}

// validatePrimaryRootMode reports whether mode is a supported primary-root mode.
func validatePrimaryRootMode(mode RootMode) error {
	switch mode {
	case "", RootReadWrite, RootReadOnly:
		return nil
	default:
		return fmt.Errorf("toolharness: unknown primary root mode %q (want %q or %q)", mode, RootReadWrite, RootReadOnly)
	}
}

// canonicalDir returns an absolute, symlink-resolved form of p, or "" for empty.
func canonicalDir(p string) string {
	if strings.TrimSpace(p) == "" {
		return ""
	}
	c, err := filepath.EvalSymlinks(p)
	if err != nil {
		c = p
	}
	if abs, err := filepath.Abs(c); err == nil {
		c = abs
	}
	return c
}

// pathWithin reports whether child is parent or lies under it.
func pathWithin(child, parent string) bool {
	if child == "" || parent == "" {
		return false
	}
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// selectRoot resolves a root selector (an absolute path naming an authorized
// root) to that root. An empty selector is the primary root. A selector that does
// not exactly match an authorized root is refused.
func (h *Harness) selectRoot(selector string) (authorizedRoot, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return h.roots[0], nil
	}
	canonical := canonicalDir(selector)
	for _, r := range h.roots {
		if r.path == canonical {
			return r, nil
		}
	}
	return authorizedRoot{}, fmt.Errorf("%w: %q is not an authorized repository root", errUnauthorizedRoot, selector)
}

// rootSelector returns the optional root/cwd selector from args. run_command uses
// "cwd"; file tools use "root".
func rootSelector(args map[string]any) string {
	for _, key := range []string{"cwd", "root"} {
		if v, ok := args[key].(string); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// AuthorizedRoots returns the primary root followed by the authorized external
// roots, as canonical path strings. It is for prompt construction and tests.
func (h *Harness) AuthorizedRoots() []string {
	out := make([]string, 0, len(h.roots))
	for _, r := range h.roots {
		out = append(out, r.path)
	}
	return out
}

// Root returns the canonical repository root the harness works in.
func (h *Harness) Root() string { return h.root }

// Run dispatches one tool call by name and records an audit entry for the
// decision and the outcome. A policy denial is returned as an error but is
// audited as a denial, so refusals are as visible as executions.
func (h *Harness) Run(ctx context.Context, name string, args map[string]any) (string, error) {
	h.isolation = ""
	result, err := h.dispatch(ctx, name, args)
	h.audit(name, args, result, err)
	return result, err
}

// dispatch routes a tool call to its implementation.
func (h *Harness) dispatch(ctx context.Context, name string, args map[string]any) (string, error) {
	switch name {
	case ToolReadFile:
		return h.readFile(args)
	case ToolWriteFile:
		return h.writeFile(args, false)
	case ToolCreateFile:
		return h.writeFile(args, true)
	case ToolDeleteFile:
		return h.deleteFile(args)
	case ToolRestoreFile:
		return h.restoreFile(ctx, args)
	case ToolCopyFile:
		return h.copyFile(args)
	case ToolRewriteFile:
		return h.rewriteFile(args)
	case ToolListFiles:
		return h.listFiles(args)
	case ToolSearchFiles:
		return h.searchFiles(args)
	case ToolRunCommand:
		return h.runCommand(ctx, args)
	case ToolGitStatus:
		return h.git(ctx, "status", "--short", "--branch")
	case ToolGitDiff:
		return h.git(ctx, "diff")
	default:
		return "", fmt.Errorf("unsupported tool %q", name)
	}
}

// audit records one tool decision/outcome. A denied or unsupported tool is
// recorded with Action=deny so the audit answers "what was refused", not only
// "what ran". Denials are recognized by sentinel error, so rewording a message
// cannot silently reclassify them.
func (h *Harness) audit(name string, args map[string]any, result string, err error) {
	if h.auditor == nil {
		return
	}
	rec := AuditRecord{Tool: name, Action: ActionAllow, Request: SummarizeRequest(name, args)}
	switch {
	case err == nil:
		rec.Outcome = OutcomeOK
		rec.Detail = h.isolation
	case isDenial(err):
		rec.Action = ActionDeny
		rec.Outcome = OutcomeDenied
		rec.Detail = err.Error()
	default:
		rec.Outcome = OutcomeError
		rec.Detail = err.Error()
	}
	_ = result // result content is not audited: it can be large and sensitive
	h.auditor.Record(rec)
}

// isDenial reports whether err is a policy refusal rather than an execution
// failure, using sentinel errors so classification does not depend on wording.
func isDenial(err error) bool {
	return errors.Is(err, errCommandNotAllowed) || errors.Is(err, ErrProtectedPath) ||
		errors.Is(err, ErrSensitivePath) || errors.Is(err, ErrIdentityRegistryUnavailable) ||
		errors.Is(err, errUnauthorizedRoot) || errors.Is(err, errReadOnlyRoot) ||
		errors.Is(err, errIsolationUnavailable)
}

// RecordDenied records a refusal the caller decided (for example a
// capability-level tool restriction applied above this harness), so the audit
// reports every refusal, not only the ones this harness makes itself. It never
// records file content.
func (h *Harness) RecordDenied(name string, args map[string]any, detail string) {
	if h.auditor == nil {
		return
	}
	h.auditor.Record(AuditRecord{
		Tool:    name,
		Action:  ActionDeny,
		Outcome: OutcomeDenied,
		Request: SummarizeRequest(name, args),
		Detail:  detail,
	})
}

// SummarizeRequest renders the request arguments that matter for audit and
// diagnostics, never including file content.
func SummarizeRequest(name string, args map[string]any) string {
	switch name {
	case ToolCopyFile:
		var parts []string
		for _, key := range []string{"source", "source_root", "dest"} {
			if v, ok := args[key].(string); ok && strings.TrimSpace(v) != "" {
				parts = append(parts, key+"="+strings.TrimSpace(v))
			}
		}
		return strings.Join(parts, " ")
	case ToolRunCommand:
		command, _ := args["command"].(string)
		if cwd, ok := args["cwd"].(string); ok && strings.TrimSpace(cwd) != "" {
			return "cwd=" + strings.TrimSpace(cwd) + " " + strings.TrimSpace(command)
		}
		return strings.TrimSpace(command)
	default:
		var parts []string
		for _, key := range []string{"path", "pattern", "root"} {
			if v, ok := args[key].(string); ok && strings.TrimSpace(v) != "" {
				parts = append(parts, key+"="+strings.TrimSpace(v))
			}
		}
		return strings.Join(parts, " ")
	}
}

// git runs a fixed, read-only git command. The subcommand is allow-listed by
// construction, so git inspection cannot be turned into a destructive operation.
// The argv is hardened (git_integrity.go) so the repository cannot make git
// launch a program, and the whole call runs inside the OS sandbox (G3): a
// repository-configured helper therefore cannot reach the host even when the
// hardening does not know about it. A result a filter could have transformed is
// labelled rather than trusted (git_filter_policy.go).
func (h *Harness) git(ctx context.Context, args ...string) (string, error) {
	result, succeeded, _, _, detail, err := h.execIsolated(ctx, h.root,
		append([]string{"git"}, hardenedGitArgs(args)...), filterGitInjectionEnv)
	h.isolation = detail
	if err != nil {
		return result, err
	}
	if !succeeded {
		return result, nil
	}
	paths := gitTouchedPaths(result)
	return result + gitOutputNote(h.gitOutputIntegrityOf(ctx, paths)), nil
}

// restoreFile returns one file to the content it had when this invocation first
// changed it (or removes it, when this invocation created it), so the model can
// undo a mistaken edit. It never reads from Git: in a multi-task run the earlier
// tasks' work is usually uncommitted, and restoring from HEAD reverted all of it
// (a later refactor task silently undid three earlier tasks). A file this
// invocation has not changed is left alone.
func (h *Harness) restoreFile(_ context.Context, args map[string]any) (string, error) {
	p, err := h.resolveArg(args, "path", true, accessWrite)
	if err != nil {
		return "", err
	}
	h.snapMu.Lock()
	snap, ok := h.snaps[p.abs]
	h.snapMu.Unlock()
	if !ok {
		return fmt.Sprintf("%s was not changed by this invocation; nothing to restore", p.rel), nil
	}
	if err := h.ensureIdentityRegistry(); err != nil {
		return "", err
	}
	if !snap.exists {
		if err := os.Remove(p.abs); err != nil && !os.IsNotExist(err) {
			return "", fmt.Errorf("restore_file: %w", err)
		}
		return fmt.Sprintf("restored %s: removed, since it did not exist before this invocation", p.rel), nil
	}
	if err := os.WriteFile(p.abs, snap.data, snap.mode); err != nil {
		return "", fmt.Errorf("restore_file: %w", err)
	}
	h.refreshIdentity(p)
	return fmt.Sprintf("restored %s to its content before this invocation", p.rel), nil
}

// WorkingTreeChanged reports whether the repository working tree differs from
// HEAD — a modified, staged, deleted, or untracked path — ignoring SOP's own state
// directory. It runs a fixed, read-only `git status --porcelain`, so it reports
// the source tree the model actually touched rather than trusting a claim the
// model makes about its own work. A failure to inspect (for example outside a git
// repository) is returned as an error, so a caller can decline to act on it.
//
// WorkingTreeChanged compares against HEAD only, so in a pre-dirty working tree
// it reports true even when this invocation changed nothing. Callers that need
// to attribute a change to one invocation use WorkingTreeFingerprint/ChangedSince
// instead.
func (h *Harness) WorkingTreeChanged(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, h.cfg.CommandTimeout)
	defer cancel()

	_, succeeded, output, _, _, err := h.execIsolated(ctx, h.root,
		append([]string{"git"}, hardenedGitArgs([]string{"status", "--porcelain"})...), filterGitInjectionEnv)
	if err != nil {
		if errors.Is(err, errIsolationUnavailable) {
			// No usable sandbox on this host: the tree cannot be inspected at all, so
			// report the stricter answer instead of claiming nothing changed.
			return true, nil
		}
		return false, fmt.Errorf("git status: %w", err)
	}
	if !succeeded {
		return false, fmt.Errorf("git status: non-zero exit: %s", strings.TrimSpace(output))
	}
	// Fail closed: a filter SOP cannot verify may hide a change, so report the
	// stricter answer rather than claiming nothing changed.
	if unverified := h.unverifiedFilterDrivers(ctx); len(unverified) > 0 {
		return true, nil
	}
	return hasSourceChange(output), nil
}

// maxFingerprintFileBytes bounds how much of an untracked file's content feeds
// the working-tree fingerprint; the file size is recorded alongside the digest,
// so a change past the cap still changes the fingerprint.
const maxFingerprintFileBytes = 8 << 20

// WorkingTreeFingerprint returns a content-sensitive identity of the working
// tree's divergence from HEAD: tracked modifications (content hash of the diff),
// untracked paths (content hash of their files), staged or renamed work — all
// excluding SOP's state directory. Capturing it at the start of one invocation
// and comparing with ChangedSince afterwards attributes repository changes to
// that invocation instead of to pre-existing (pre-dirty) work.
func (h *Harness) WorkingTreeFingerprint(ctx context.Context) (string, error) {
	porcelain, err := h.execFingerprintCmd(ctx, "status", "--porcelain")
	if err != nil {
		return "", err
	}
	// Fail closed before hashing. A repository-configured filter that is not a
	// verified git-lfs configuration can transform the reported diff and can hide a
	// change from porcelain, so the decision is repository-wide and does not depend
	// on the paths porcelain happened to report.
	if unverified := h.unverifiedFilterDrivers(ctx); len(unverified) > 0 {
		return "", fmt.Errorf("%w: driver(s) %s", errGitOutputUntrusted, strings.Join(unverified, ", "))
	}
	diff, err := h.execFingerprintCmd(ctx, "diff", "HEAD", "--", ".", ":(exclude)"+stateDirRel+"/")
	if err != nil {
		return "", err
	}

	sum := sha256.New()
	io.WriteString(sum, "porcelain\x00")
	io.WriteString(sum, porcelain)
	io.WriteString(sum, "\x00diff\x00")
	io.WriteString(sum, diff)
	// Untracked files appear in porcelain by name only; hash a bounded prefix of
	// their content plus the size so edits to an already-untracked file still
	// change the fingerprint.
	for _, line := range strings.Split(porcelain, "\n") {
		path := porcelainPath(line)
		if path == "" || !strings.HasPrefix(strings.TrimRight(line, "\r"), "??") {
			continue
		}
		if path == stateDirRel || strings.HasPrefix(path, stateDirRel+"/") {
			continue
		}
		hashUntracked(sum, filepath.Join(h.root, path))
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), nil
}

// ChangedSince reports whether the working tree's divergence from HEAD differs
// from baseline, i.e. whether the repository changed after the baseline
// fingerprint was taken. Pre-existing changes captured in baseline are not
// attributed to the intervening work; an identical tree reports false. A blank
// baseline (no fingerprint could be taken) is treated as "unknown" and reports
// true, the stricter choice for a mutating capability's completed outcome.
//
// When the fingerprint is untrusted because a repository-configured filter cannot
// be verified, the result is also true: a filter can hide a change, so SOP must
// never claim a task changed nothing on evidence it cannot establish.
func (h *Harness) ChangedSince(ctx context.Context, baseline string) (bool, error) {
	if strings.TrimSpace(baseline) == "" {
		return true, nil
	}
	now, err := h.WorkingTreeFingerprint(ctx)
	if errors.Is(err, errGitOutputUntrusted) || errors.Is(err, errIsolationUnavailable) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return now != baseline, nil
}

// execFingerprintCmd runs a fixed read-only git subcommand and returns its
// output for fingerprinting. The arguments are allow-listed by construction.
func (h *Harness) execFingerprintCmd(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, h.cfg.CommandTimeout)
	defer cancel()

	_, _, output, _, _, err := h.execIsolated(ctx, h.root,
		append([]string{"git"}, hardenedGitArgs(args)...), filterGitInjectionEnv)
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return output, nil
}

// hashUntracked folds one untracked path's size and bounded content prefix into
// sum. A path that cannot be read (deleted between status and read, or a
// directory) contributes its name only.
func hashUntracked(sum io.Writer, abs string) {
	io.WriteString(sum, "\x00untracked\x00")
	io.WriteString(sum, abs)
	info, err := os.Stat(abs)
	if err != nil || info.IsDir() {
		return
	}
	fmt.Fprintf(sum, "\x00%d\x00", info.Size())
	f, err := os.Open(abs)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = io.Copy(sum, io.LimitReader(f, maxFingerprintFileBytes))
}

// hasSourceChange reports whether porcelain output names any path outside SOP's
// state directory.
func hasSourceChange(porcelain string) bool {
	for _, line := range strings.Split(porcelain, "\n") {
		path := porcelainPath(line)
		if path == "" {
			continue
		}
		if path == stateDirRel || strings.HasPrefix(path, stateDirRel+"/") {
			continue
		}
		return true
	}
	return false
}

// porcelainPath extracts the path from one `git status --porcelain` line, or ""
// for a blank line. A rename entry ("R  old -> new") reports its new path.
func porcelainPath(line string) string {
	line = strings.TrimRight(line, "\r")
	if len(line) < 4 {
		return ""
	}
	rest := line[3:] // two status columns and the separating space
	if i := strings.Index(rest, " -> "); i >= 0 {
		rest = rest[i+len(" -> "):]
	}
	return strings.Trim(rest, `"`)
}

// runCommand tokenizes and policy-checks a command before executing it.
func (h *Harness) runCommand(ctx context.Context, args map[string]any) (string, error) {
	result, _, err := h.runCommandWithStatus(ctx, args)
	return result, err
}

func (h *Harness) runCommandWithStatus(ctx context.Context, args map[string]any) (string, bool, error) {
	command, _ := args["command"].(string)
	command = strings.TrimSpace(command)
	if command == "" {
		return "", false, errors.New(`missing required argument "command"`)
	}
	argv, err := SplitCommand(command)
	if err != nil {
		return "", false, err
	}
	root, err := h.selectRoot(rootSelector(args))
	if err != nil {
		return "", false, err
	}
	if err := h.checkCommandIn(root, argv); err != nil {
		return "", false, err
	}
	result, succeeded, raw, exit, detail, err := h.execIsolated(ctx, root.path, argv, nil)
	h.isolation = detail
	if err == nil && noTestsMatched(argv, result) {
		result += "\n" + noTestMatchDiagnostic
	}
	if h.cfg.EvidenceSink != nil {
		h.cfg.EvidenceSink(CommandEvidence{Command: strings.Join(argv, " "), Cwd: root.path, Exit: exit, Output: raw})
	}
	return result, succeeded, err
}

// noTestMatchDiagnostic is surfaced when a targeted `go test -run ...` invocation
// matched no tests, so a zero exit status cannot be read as "the selected tests ran
// and passed". It is derived from the command's own output, never agent prose.
const noTestMatchDiagnostic = "[no-test-match] the go test -run selection matched no tests; a zero exit status does not establish that the selected tests executed"

// noTestsMatched reports whether argv is a targeted `go test -run ...` whose output
// shows no matching test actually ran. A full `go test ./...` is unaffected: the
// stricter check applies only to a named test selection.
func noTestsMatched(argv []string, output string) bool {
	if len(argv) < 3 || filepath.Base(argv[0]) != "go" || argv[1] != "test" {
		return false
	}
	targeted := false
	for _, a := range argv[2:] {
		if a == "-run" || strings.HasPrefix(a, "-run=") {
			targeted = true
			break
		}
	}
	if !targeted {
		return false
	}
	if strings.Contains(output, "no tests to run") {
		return true
	}
	return !strings.Contains(output, "=== RUN")
}

// SplitCommand tokenizes a command string, rejecting shell metacharacters and
// globs so nothing can be reinterpreted by a shell. It is deliberately small: no
// variable expansion, no redirection, no command substitution.
func SplitCommand(s string) ([]string, error) {
	if strings.ContainsAny(s, ";&|<>$`\n\r*?[]{}()~") {
		return nil, fmt.Errorf("%w: shell metacharacters or globs are not allowed in %q", errCommandNotAllowed, s)
	}

	var argv []string
	var cur strings.Builder
	var quote rune
	flush := func() {
		if cur.Len() > 0 {
			argv = append(argv, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote = r
		case r == ' ' || r == '\t':
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("%w: unterminated quote", errCommandNotAllowed)
	}
	flush()
	if len(argv) == 0 {
		return nil, errors.New("command is empty")
	}
	return argv, nil
}

// CheckCommand applies SOP's existing command policy. It refuses repository
// location overrides, absolute paths outside the repository, commands that touch
// the state database, and any command SOP does not classify SAFE. Destructive Git
// operations (commit, push, merge, reset, clean, and the rest) are not SAFE, so
// they are denied unless an SOP-controlled workflow explicitly authorizes them
// elsewhere; this harness never authorizes them.
func (h *Harness) CheckCommand(argv []string) error {
	return h.checkCommandIn(h.roots[0], argv)
}

// checkCommandIn applies the command policy with absolute-path arguments resolved
// against the selected authorized root, so a command run in an authorized
// external root may name files inside it, while an absolute path outside every
// authorized root is still refused.
func (h *Harness) checkCommandIn(root authorizedRoot, argv []string) error {
	if len(argv) == 0 {
		return errors.New("command is empty")
	}
	if hasDirOverride(argv) {
		return fmt.Errorf("%w: -C/--git-dir/--work-tree overrides are not allowed", errCommandNotAllowed)
	}
	for _, a := range argv {
		if namesStateDB(a) {
			return fmt.Errorf("%w: %s is protected", ErrProtectedPath, stateDBRel)
		}
	}
	// Confine every path-like argument — relative and absolute alike — to the
	// selected authorized root, reusing the canonical, symlink-aware resolver.
	// Flags, package patterns without a separator, and bare identifiers are not
	// treated as paths.
	for _, argPath := range commandPathArgs(argv) {
		if _, err := h.resolveIn(root, argPath, accessRead); err != nil {
			return fmt.Errorf("%w: %v", errCommandNotAllowed, err)
		}
	}
	// A read-only root must not be writable through command execution. A command
	// that can intentionally modify repository contents is refused there, the same
	// way the mutation tools are. This applies to every read-only root, including
	// the primary root when Config.PrimaryRootMode is RootReadOnly.
	if root.mode != RootReadWrite && CommandMutatesRepository(argv) {
		return fmt.Errorf("%w: %q may modify a read-only repository root", errReadOnlyRoot, strings.Join(argv, " "))
	}

	if filepath.Base(argv[0]) == "gofmt" {
		return nil
	}
	if filepath.Base(argv[0]) == "cargo" {
		// Cargo runs only when the agent-tool permission is on, and only when the
		// Cargo classifier admits the exact form. The manifest-path boundary is the
		// PRIMARY repository root, not the selected authorized root: an authorized
		// sub-root or external root may be the command's working directory, but it
		// must not widen where --manifest-path may point.
		class, err := commandpolicy.CargoClassify(argv, h.cfg.CargoAgentToolEnabled, h.root)
		if err != nil {
			return fmt.Errorf("%w: %v", errCommandNotAllowed, err)
		}
		if class != commandpolicy.Safe {
			return fmt.Errorf("%w: %q is %s", errCommandNotAllowed, strings.Join(argv, " "), class)
		}
		return nil
	}
	class, err := commandpolicy.Classify(argv)
	if err != nil {
		return err
	}
	if class != commandpolicy.Safe {
		return fmt.Errorf("%w: %q is %s", errCommandNotAllowed, strings.Join(argv, " "), class)
	}
	return nil
}

// CommandMutatesRepository reports whether argv can intentionally modify tracked
// repository contents. It is a name-and-flag analysis, not a general safety
// guarantee: gofmt in write mode and "go fmt" mutate; the read-only inspection
// commands (go test/build/vet/list and read-only git) do not.
func CommandMutatesRepository(argv []string) bool {
	if len(argv) == 0 {
		return false
	}
	switch filepath.Base(argv[0]) {
	case "gofmt":
		return gofmtWrites(argv[1:])
	case "go":
		return len(argv) > 1 && argv[1] == "fmt"
	}
	return false
}

// gofmtWrites reports whether gofmt arguments request in-place formatting. Any
// "-w" form other than an explicit "false" is treated as a write, so an
// unrecognized variant fails closed rather than being assumed read-only.
func gofmtWrites(args []string) bool {
	for _, a := range args {
		switch {
		case a == "-w":
			return true
		case strings.HasPrefix(a, "-w="):
			return strings.TrimSpace(strings.TrimPrefix(a, "-w=")) != "false"
		}
	}
	return false
}

// commandPathArgs returns the arguments of argv that name a filesystem path and
// must be confined to the authorized root. The program name is skipped; a flag is
// skipped unless it carries an inline "=value" (for example
// "-coverprofile=../x"); a bare token is treated as a path only when it looks
// like one, so package patterns and regexes are not mistaken for paths.
func commandPathArgs(argv []string) []string {
	var out []string
	for i, a := range argv {
		if i == 0 {
			continue
		}
		if strings.HasPrefix(a, "-") {
			eq := strings.IndexByte(a, '=')
			if eq < 0 {
				continue
			}
			a = a[eq+1:]
		}
		if looksLikePath(a) {
			out = append(out, a)
		}
	}
	return out
}

// looksLikePath reports whether a bare argument names a filesystem path rather
// than a flag value, package pattern, or identifier.
func looksLikePath(a string) bool {
	if a == "" {
		return false
	}
	if a == "." || a == ".." || strings.HasPrefix(a, "./") || strings.HasPrefix(a, "../") || strings.HasPrefix(a, "~/") {
		return true
	}
	return strings.ContainsRune(a, os.PathSeparator) || strings.ContainsRune(a, '/')
}

// namesStateDB reports whether an argument references the state database by a
// path variant (with either separator or an absolute reference).
func namesStateDB(arg string) bool {
	normalized := strings.ReplaceAll(arg, "\\", "/")
	normalized = strings.TrimPrefix(normalized, "./")
	return normalized == stateDBRel || strings.HasSuffix(normalized, "/"+stateDBRel)
}

// hasDirOverride reports whether argv would make a command operate outside the
// repository root.
func hasDirOverride(argv []string) bool {
	for _, a := range argv {
		switch a {
		case "-C", "--git-dir", "--work-tree", "--exec-path", "--namespace":
			return true
		}
		if strings.HasPrefix(a, "--git-dir=") || strings.HasPrefix(a, "--work-tree=") ||
			strings.HasPrefix(a, "--exec-path=") || strings.HasPrefix(a, "--namespace=") {
			return true
		}
	}
	return false
}

// execIsolated runs argv inside the OS sandbox and returns the captured result.
// Every model-reachable execution path uses it: run_command, the git tools, and
// the per-turn fingerprint calls. A host without a usable backend refuses here —
// the caller reports the refusal and nothing runs. filterEnv, when set, narrows
// the sandbox's scrubbed environment further (used to drop git injection
// variables); it can only remove entries.
func (h *Harness) execIsolated(ctx context.Context, dir string, argv []string, filterEnv func([]string) []string) (result string, succeeded bool, output string, exit int, detail string, err error) {
	wrapped, env, detail, cleanup, err := isolate(dir, argv)
	if err != nil {
		return "", false, "", -1, "", err
	}
	defer cleanup()
	if filterEnv != nil {
		env = filterEnv(env)
	}
	result, succeeded, output, exit, err = h.execCaptured(ctx, dir, wrapped, env)
	return result, succeeded, output, exit, detail, err
}

// exec runs argv in the repository root with a bounded timeout, capturing stdout
// and stderr. A non-zero exit is reported in the result (the model should see
// failing tests); only a timeout is a tool error.
func (h *Harness) exec(ctx context.Context, argv []string) (string, error) {
	result, _, err := h.execWithStatus(ctx, h.root, argv, nil)
	return result, err
}

func (h *Harness) execWithStatus(ctx context.Context, dir string, argv, env []string) (string, bool, error) {
	result, succeeded, _, _, err := h.execCaptured(ctx, dir, argv, env)
	return result, succeeded, err
}

// execCaptured runs argv and returns the display result plus the exact captured
// output and exit code, so an evidence sink can own the raw evidence.
// env, when non-nil, replaces the inherited environment.
func (h *Harness) execCaptured(ctx context.Context, dir string, argv, env []string) (result string, succeeded bool, output string, exit int, err error) {
	runCtx, cancel := context.WithTimeout(ctx, h.cfg.CommandTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = env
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
	// The context cancellation kills the whole group; WaitDelay bounds the wait
	// for the output pipes if a descendant somehow keeps one open.
	cmd.WaitDelay = 2 * time.Second
	cap := newBoundedCapture(h.cfg.MaxOutputBytes)
	cmd.Stdout = cap
	cmd.Stderr = cap

	runErr := cmd.Run()
	out := cap.String()
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return out, false, out, -1, fmt.Errorf("command timed out after %s", h.cfg.CommandTimeout)
	}
	return fmt.Sprintf("%s\n%s", exitStatus(runErr), out), runErr == nil, out, processExitCode(runErr), nil
}

// processExitCode returns a command's exit code, or 0 on success.
func processExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// exitStatus renders a command's exit state for the model.
func exitStatus(err error) string {
	if err == nil {
		return "exit 0"
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return fmt.Sprintf("exit %d", ee.ExitCode())
	}
	return fmt.Sprintf("error: %v", err)
}
