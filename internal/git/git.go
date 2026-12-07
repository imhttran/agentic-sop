// Package git provides SOP's deterministic Git boundary: a small adapter over
// the installed git CLI. Workflow control decides when Git state may change;
// agents and models never call these operations directly.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/imhttran/agentic-sop/internal/worktreeevidence"
)

// Status describes whether the working tree has changes.
type Status string

const (
	Clean Status = "CLEAN"
	Dirty Status = "DIRTY"
)

var (
	// ErrDetachedHead is returned by CurrentBranch when HEAD is not on a branch.
	ErrDetachedHead = errors.New("git: detached HEAD")
	// ErrBranchExists is returned by CreateBranch when the branch already exists.
	ErrBranchExists = errors.New("git: branch already exists")
	// ErrWorktreeEvidenceNotPreserved is returned when an SOP-managed worktree
	// removal would discard ignored .agent-sdlc lifecycle evidence without a
	// verified archive under the main repository's worktree-evidence directory.
	ErrWorktreeEvidenceNotPreserved = errors.New("git: worktree lifecycle evidence is not preserved")
)

// Adapter performs deterministic Git operations in a working directory.
type Adapter struct {
	dir string
}

// New returns an Adapter that runs Git in dir.
func New(dir string) *Adapter {
	return &Adapter{dir: dir}
}

// ValidateRepository verifies that dir is a Git working tree. It does not
// initialize a repository.
func (a *Adapter) ValidateRepository(ctx context.Context) error {
	out, err := run(ctx, a.dir, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return fmt.Errorf("validate repository: %w", err)
	}
	if strings.TrimSpace(out) != "true" {
		return errors.New("validate repository: not a git working tree")
	}
	return nil
}

// Status reports whether the working tree has changes. Untracked files count.
func (a *Adapter) Status(ctx context.Context) (Status, error) {
	out, err := run(ctx, a.dir, "status", "--porcelain")
	if err != nil {
		return "", fmt.Errorf("status: %w", err)
	}
	if strings.TrimSpace(out) == "" {
		return Clean, nil
	}
	return Dirty, nil
}

// CurrentBranch returns the checked-out branch. A detached HEAD is reported as
// ErrDetachedHead rather than guessing a branch.
func (a *Adapter) CurrentBranch(ctx context.Context) (string, error) {
	out, err := run(ctx, a.dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", fmt.Errorf("current branch: %w", err)
	}
	branch := strings.TrimSpace(out)
	if branch == "" || branch == "HEAD" {
		return "", ErrDetachedHead
	}
	return branch, nil
}

// IsLinkedWorktree reports whether dir is a linked worktree (created by
// `git worktree add`) rather than the repository's primary checkout.
func (a *Adapter) IsLinkedWorktree(ctx context.Context) (bool, error) {
	out, err := run(ctx, a.dir, "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir")
	if err != nil {
		return false, fmt.Errorf("linked worktree: %w", err)
	}
	dirs := strings.Split(strings.TrimSpace(out), "\n")
	if len(dirs) != 2 {
		return false, fmt.Errorf("linked worktree: unexpected rev-parse output %q", out)
	}
	return dirs[0] != dirs[1], nil
}

// UpdateIntegrationBranch fast-forwards the local integration branch from
// origin. It never creates a merge commit or force-updates history.
func (a *Adapter) UpdateIntegrationBranch(ctx context.Context, branch string) error {
	if err := a.validateBranch(ctx, branch); err != nil {
		return err
	}
	if err := a.requireClean(ctx); err != nil {
		return fmt.Errorf("update integration branch %s: %w", branch, err)
	}
	if _, err := run(ctx, a.dir, "fetch", "origin", branch); err != nil {
		return fmt.Errorf("update integration branch %s: %w", branch, err)
	}
	if _, err := run(ctx, a.dir, "checkout", branch); err != nil {
		return fmt.Errorf("update integration branch %s: %w", branch, err)
	}
	if _, err := run(ctx, a.dir, "merge", "--ff-only", "origin/"+branch); err != nil {
		return fmt.Errorf("update integration branch %s: %w", branch, err)
	}
	return nil
}

// BranchExists reports whether a local branch exists.
func (a *Adapter) BranchExists(ctx context.Context, branch string) (bool, error) {
	if err := a.validateBranch(ctx, branch); err != nil {
		return false, err
	}
	_, err := run(ctx, a.dir, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	if err == nil {
		return true, nil
	}
	var cmdErr *CommandError
	if errors.As(err, &cmdErr) && cmdErr.ExitCode == 1 {
		return false, nil
	}
	return false, fmt.Errorf("branch exists %s: %w", branch, err)
}

// CreateBranch creates branch from the current HEAD and switches to it. It
// refuses to reset an existing branch and refuses a dirty working tree.
func (a *Adapter) CreateBranch(ctx context.Context, branch string) error {
	if err := a.validateBranch(ctx, branch); err != nil {
		return err
	}
	if err := a.requireClean(ctx); err != nil {
		return fmt.Errorf("create branch %s: %w", branch, err)
	}
	exists, err := a.BranchExists(ctx, branch)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("create branch %s: %w", branch, ErrBranchExists)
	}
	if _, err := run(ctx, a.dir, "checkout", "-b", branch); err != nil {
		return fmt.Errorf("create branch %s: %w", branch, err)
	}
	current, err := a.CurrentBranch(ctx)
	if err != nil {
		return fmt.Errorf("create branch %s: %w", branch, err)
	}
	if current != branch {
		return fmt.Errorf("create branch %s: ended on %s", branch, current)
	}
	return nil
}

// Checkout switches to an existing branch. It never forces and refuses a dirty
// working tree.
func (a *Adapter) Checkout(ctx context.Context, branch string) error {
	if err := a.validateBranch(ctx, branch); err != nil {
		return err
	}
	if err := a.requireClean(ctx); err != nil {
		return fmt.Errorf("checkout %s: %w", branch, err)
	}
	if _, err := run(ctx, a.dir, "checkout", branch); err != nil {
		return fmt.Errorf("checkout %s: %w", branch, err)
	}
	current, err := a.CurrentBranch(ctx)
	if err != nil {
		return fmt.Errorf("checkout %s: %w", branch, err)
	}
	if current != branch {
		return fmt.Errorf("checkout %s: ended on %s", branch, current)
	}
	return nil
}

// Diff returns the read-only working-tree diff. Paths under excludes are omitted
// with Git pathspec negation, so SOP's own state and output directories (for
// example .agent-sdlc, docs/reports) never appear as part of a task's change —
// including a user-owned config file tracked there. Without excludes the command
// is exactly the plain working-tree diff.
func (a *Adapter) Diff(ctx context.Context, excludes ...string) (string, error) {
	args := []string{"diff"}
	if hasExclude(excludes) {
		args = append(args, "--", ".")
		for _, e := range excludes {
			if e == "" {
				continue
			}
			args = append(args, ":(exclude)"+e)
		}
	}
	out, err := run(ctx, a.dir, args...)
	if err != nil {
		return "", fmt.Errorf("diff: %w", err)
	}
	return out, nil
}

// hasExclude reports whether any non-empty exclude prefix was given.
func hasExclude(excludes []string) bool {
	for _, e := range excludes {
		if e != "" {
			return true
		}
	}
	return false
}

// Untracked returns untracked file paths, excluding any path equal to or under
// one of the given directory prefixes (for example SOP's own output directories).
func (a *Adapter) Untracked(ctx context.Context, excludes ...string) ([]string, error) {
	out, err := run(ctx, a.dir, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return nil, fmt.Errorf("untracked: %w", err)
	}

	var files []string
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "?? ") {
			continue
		}
		path := strings.TrimSpace(strings.TrimPrefix(line, "?? "))
		if path == "" || excluded(path, excludes) {
			continue
		}
		files = append(files, path)
	}
	return files, nil
}

// DiffAll returns the tracked working-tree diff plus a synthetic addition for
// each untracked file, so a new file the agent created counts as a change. Paths
// under excludes are omitted from both the tracked diff and the untracked files.
// Git output remains authoritative; this only widens it to include files Git has
// not been told about yet.
func (a *Adapter) DiffAll(ctx context.Context, excludes ...string) (string, error) {
	diff, err := a.Diff(ctx, excludes...)
	if err != nil {
		return "", err
	}
	files, err := a.Untracked(ctx, excludes...)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return diff, nil
	}

	var b strings.Builder
	b.WriteString(diff)
	for _, path := range files {
		data, err := os.ReadFile(filepath.Join(a.dir, path))
		if err != nil {
			continue // unreadable (binary, symlink, permission): skip
		}
		b.WriteString(untrackedDiff(path, data))
	}
	return b.String(), nil
}

// DiffFiles includes only the exact requested paths, including new files. It is
// used when an explicitly declared report is implementation, rather than SOP's
// generated output. Literal pathspecs cannot widen the caller's path selection.
func (a *Adapter) DiffFiles(ctx context.Context, paths ...string) (string, error) {
	if len(paths) == 0 {
		return "", nil
	}
	diff, err := run(ctx, a.dir, append([]string{"--literal-pathspecs", "diff", "--"}, paths...)...)
	if err != nil {
		return "", fmt.Errorf("diff files: %w", err)
	}
	untracked, err := a.Untracked(ctx)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(a.dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	var b strings.Builder
	b.WriteString(diff)
	for _, file := range untracked {
		for _, path := range paths {
			if file != path {
				continue
			}
			data, err := root.ReadFile(file)
			if err != nil {
				return "", fmt.Errorf("diff file %s: %w", file, err)
			}
			b.WriteString(untrackedDiff(file, data))
			break
		}
	}
	return b.String(), nil
}

// excluded reports whether path equals or is under any exclude prefix.
func excluded(path string, excludes []string) bool {
	for _, e := range excludes {
		if e == "" {
			continue
		}
		if path == e || strings.HasPrefix(path, e+"/") {
			return true
		}
	}
	return false
}

// untrackedDiff renders a new-file diff for an untracked file. A binary file (one
// containing a NUL byte — git's detection heuristic) is summarized rather than
// embedded, so a generated artifact (for example a compiled binary the agent
// produced with a bare `go build`) cannot inflate the diff — and the model context
// that consumes it — with megabytes of raw bytes.
func untrackedDiff(path string, data []byte) string {
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\nnew file mode 100644\n--- /dev/null\n+++ b/%s\n", path, path, path)
	if isBinary(data) {
		fmt.Fprintf(&b, "Binary file %s added\n", path)
		return b.String()
	}
	trimmed := strings.TrimRight(string(data), "\n")
	if trimmed == "" {
		return b.String()
	}
	lines := strings.Split(trimmed, "\n")
	fmt.Fprintf(&b, "@@ -0,0 +1,%d @@\n", len(lines))
	for _, line := range lines {
		b.WriteString("+")
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// isBinary reports whether data looks binary: it contains a NUL byte within its
// first 8000 bytes (git's binary-detection heuristic). An empty file is text.
func isBinary(data []byte) bool {
	n := len(data)
	if n > 8000 {
		n = 8000
	}
	return bytes.IndexByte(data[:n], 0) >= 0
}

// Add stages paths for the next commit. With no paths it stages all changes
// (git add -A). Arguments are structured, never a shell; a leading "--" keeps a
// path from being read as an option.
func (a *Adapter) Add(ctx context.Context, paths ...string) error {
	args := []string{"add"}
	if len(paths) == 0 {
		args = append(args, "-A")
	} else {
		args = append(args, "--")
		args = append(args, paths...)
	}
	if _, err := run(ctx, a.dir, args...); err != nil {
		return fmt.Errorf("add: %w", err)
	}
	return nil
}

// Commit creates a normal commit from staged changes. It returns an error when
// there is nothing to commit, never amends, and never bypasses hooks.
func (a *Adapter) Commit(ctx context.Context, message string) error {
	if strings.TrimSpace(message) == "" {
		return errors.New("commit: message must not be empty")
	}
	if _, err := run(ctx, a.dir, "commit", "-m", message); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// AddWorktree creates a linked worktree at path on a new branch, so parallel
// work can proceed in an isolated directory. It refuses an invalid branch name
// and never forces an existing worktree.
// DeleteBranch deletes a local branch. It is used to clean up the synthetic
// branch a per-worker analysis worktree created; analysis workers never commit,
// so the branch is always merged into HEAD. It validates the name and uses the
// safe (non-forced) delete, so an unexpected commit is preserved rather than
// discarded.
func (a *Adapter) DeleteBranch(ctx context.Context, branch string) error {
	if err := a.validateBranch(ctx, branch); err != nil {
		return err
	}
	if _, err := run(ctx, a.dir, "branch", "-d", branch); err != nil {
		return fmt.Errorf("delete branch %s: %w", branch, err)
	}
	return nil
}

func (a *Adapter) AddWorktree(ctx context.Context, path, branch string) error {
	if err := a.validateBranch(ctx, branch); err != nil {
		return err
	}
	if strings.TrimSpace(path) == "" {
		return errors.New("worktree path is empty")
	}
	if _, err := run(ctx, a.dir, "worktree", "add", "-b", branch, path); err != nil {
		return fmt.Errorf("add worktree %s: %w", branch, err)
	}
	return nil
}

// RemoveWorktree removes a linked worktree. It never forces removal of a
// worktree with uncommitted changes. A relative path is resolved against the
// adapter directory, the working directory Git runs in, so filesystem checks
// and Git operate on the same worktree.
//
// Before removal it verifies that any ignored .agent-sdlc lifecycle evidence in
// the worktree has a byte-identical copy under the main repository's
// .agent-sdlc/archive/worktree-evidence/<plan-id>/ directory. It refuses removal
// when evidence exists but the archive is missing or does not match. This guard
// covers SOP-managed removal through this adapter only; a direct
// `git worktree remove` bypasses it and must preserve evidence itself.
func (a *Adapter) RemoveWorktree(ctx context.Context, path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("worktree path is empty")
	}
	resolved, err := a.resolveWorktreePath(path)
	if err != nil {
		return fmt.Errorf("remove worktree %s: %w", path, err)
	}
	archiveRoot, err := a.worktreeEvidenceRoot(ctx)
	if err != nil {
		return fmt.Errorf("remove worktree %s: %w", resolved, err)
	}
	if err := worktreeevidence.Verify(resolved, archiveRoot); err != nil {
		return fmt.Errorf("remove worktree %s: %w: %v", resolved, ErrWorktreeEvidenceNotPreserved, err)
	}
	if _, err := run(ctx, a.dir, "worktree", "remove", resolved); err != nil {
		return fmt.Errorf("remove worktree %s: %w", resolved, err)
	}
	return nil
}

// resolveWorktreePath returns path as an absolute path. A relative path is
// joined to the adapter directory because that is the working directory Git
// runs in; resolving it against the process working directory instead would let
// the evidence check inspect one location while Git removes another.
func (a *Adapter) resolveWorktreePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	dir, err := filepath.Abs(a.dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, path), nil
}

// worktreeEvidenceRoot derives the existing worktree-evidence archive root from
// the repository's common Git directory, which is the main checkout's .git even
// when the operation runs from a linked worktree.
func (a *Adapter) worktreeEvidenceRoot(ctx context.Context) (string, error) {
	out, err := run(ctx, a.dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", fmt.Errorf("resolve git common dir: %w", err)
	}
	common := strings.TrimSpace(out)
	if common == "" || filepath.Base(common) != ".git" {
		return "", fmt.Errorf("resolve git common dir: unexpected %q", common)
	}
	return filepath.Join(filepath.Dir(common), worktreeevidence.StateDirName, "archive", worktreeevidence.ArchiveDirName), nil
}

func (a *Adapter) requireClean(ctx context.Context) error {
	status, err := a.Status(ctx)
	if err != nil {
		return err
	}
	if status != Clean {
		return errors.New("working tree is dirty; commit or stash changes first")
	}
	return nil
}

// TaskBranchName builds the deterministic task branch name task/<id>-<slug>
// from a task ID and title. It never uses a model. The result is a candidate:
// Git validates the name authoritatively when it is used in an operation.
func TaskBranchName(id, title string) (string, error) {
	if strings.TrimSpace(id) == "" {
		return "", errors.New("task id is empty")
	}
	slug := slugify(title)
	if slug == "" {
		return "", fmt.Errorf("cannot build branch name: title %q has no usable characters", title)
	}
	return "task/" + id + "-" + slug, nil
}

// slugify lowercases s and replaces every run of unsupported characters with a
// single dash, trimming leading and trailing dashes.
func slugify(s string) string {
	var b strings.Builder
	pendingDash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingDash = false
			b.WriteRune(r)
			continue
		}
		pendingDash = true
	}
	return b.String()
}

// validateBranch asks Git whether name is an acceptable branch name. Git is the
// authority for ref syntax; SOP does not reimplement the rules.
func (a *Adapter) validateBranch(ctx context.Context, name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("branch name is empty")
	}
	if _, err := run(ctx, a.dir, "check-ref-format", "--branch", name); err != nil {
		return fmt.Errorf("invalid branch name %q: %w", name, err)
	}
	return nil
}
