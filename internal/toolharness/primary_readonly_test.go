package toolharness

// MAOP-004A: primary-root read-only enforcement.
//
// These tests construct a harness whose PRIMARY root is read-only and prove that
// every mutation path refuses, that reads still work, that the default remains
// read-write, and that invalid/unenforceable configurations fail closed. They use
// only synthetic directories; no real repository is touched.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// newPrimaryReadOnly builds a read-only primary root with a small fixture tree.
func newPrimaryReadOnly(t *testing.T, extra Config) (*Harness, string) {
	t.Helper()
	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "a.go"), "package fixture\n\nfunc  A(){}\n")
	writeFixture(t, filepath.Join(root, "keep.txt"), "keep\n")
	cfg := DefaultConfig()
	cfg.CommandTimeout = 60 * time.Second
	cfg.PrimaryRootMode = RootReadOnly
	cfg.Roots = extra.Roots
	h, err := NewChecked(root, cfg, nil)
	if err != nil {
		t.Fatalf("NewChecked(read-only): %v", err)
	}
	return h, root
}

// TestPrimaryRootReadOnlyRefusesFileWrites covers every file mutation tool.
func TestPrimaryRootReadOnlyRefusesFileWrites(t *testing.T) {
	h, root := newPrimaryReadOnly(t, Config{})
	ctx := context.Background()

	cases := []struct {
		name string
		args map[string]any
	}{
		{ToolWriteFile, map[string]any{"path": "new.txt", "content": "x"}},
		{ToolCreateFile, map[string]any{"path": "created.txt", "content": "x"}},
		{ToolDeleteFile, map[string]any{"path": "keep.txt"}},
		{ToolRewriteFile, map[string]any{"path": "keep.txt", "from": "keep", "to": "changed"}},
		{ToolCopyFile, map[string]any{"source": "keep.txt", "dest": "copy.txt"}},
		{ToolRestoreFile, map[string]any{"path": "a.go"}},
	}
	for _, tc := range cases {
		if _, err := h.Run(ctx, tc.name, tc.args); !errors.Is(err, errReadOnlyRoot) {
			t.Errorf("%s: err = %v, want errReadOnlyRoot", tc.name, err)
		}
	}

	if b, err := os.ReadFile(filepath.Join(root, "keep.txt")); err != nil || string(b) != "keep\n" {
		t.Errorf("keep.txt changed: %q, %v", string(b), err)
	}
	for _, name := range []string{"new.txt", "created.txt", "copy.txt"} {
		if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Errorf("%s exists after a refused write", name)
		}
	}
}

// TestPrimaryRootReadOnlyRefusesMutatingCommands proves repository-mutating shell
// commands are refused on a read-only primary root and never execute.
func TestPrimaryRootReadOnlyRefusesMutatingCommands(t *testing.T) {
	h, root := newPrimaryReadOnly(t, Config{})
	ctx := context.Background()
	before, _ := os.ReadFile(filepath.Join(root, "a.go"))

	for _, command := range []string{"gofmt -w a.go", "go fmt ./..."} {
		if _, err := h.Run(ctx, ToolRunCommand, map[string]any{"command": command}); !errors.Is(err, errReadOnlyRoot) {
			t.Errorf("%q: err = %v, want errReadOnlyRoot", command, err)
		}
	}
	after, _ := os.ReadFile(filepath.Join(root, "a.go"))
	if string(before) != string(after) {
		t.Fatal("a refused mutating command modified the read-only tree")
	}
}

// TestPrimaryRootReadOnlyAllowsReads proves reads and inspection still work.
func TestPrimaryRootReadOnlyAllowsReads(t *testing.T) {
	h, _ := newPrimaryReadOnly(t, Config{})
	ctx := context.Background()
	if out, err := h.Run(ctx, ToolReadFile, map[string]any{"path": "keep.txt"}); err != nil || !strings.Contains(out, "keep") {
		t.Errorf("read_file on a read-only root = %q, %v", out, err)
	}
	if _, err := h.Run(ctx, ToolListFiles, map[string]any{"path": "."}); err != nil {
		t.Errorf("list_files on a read-only root: %v", err)
	}
	if _, err := h.Run(ctx, ToolSearchFiles, map[string]any{"pattern": "keep"}); err != nil {
		t.Errorf("search_files on a read-only root: %v", err)
	}
}

// TestPrimaryRootReadOnlyDefaultPreserved proves the default remains read-write.
func TestPrimaryRootReadOnlyDefaultPreserved(t *testing.T) {
	root := t.TempDir()
	h := New(root, DefaultConfig(), nil)
	if got := h.roots[0].mode; got != RootReadWrite {
		t.Fatalf("default primary mode = %q, want %q", got, RootReadWrite)
	}
	if _, err := h.Run(context.Background(), ToolWriteFile, map[string]any{"path": "b.txt", "content": "x"}); err != nil {
		t.Fatalf("default harness refused a write: %v", err)
	}
}

// TestPrimaryRootReadOnlyInvalidModeFailsClosed proves an unknown mode is rejected
// by NewChecked and fails closed (read-only) in New.
func TestPrimaryRootReadOnlyInvalidModeFailsClosed(t *testing.T) {
	root := t.TempDir()
	cfg := DefaultConfig()
	cfg.PrimaryRootMode = RootMode("bogus")

	if _, err := NewChecked(root, cfg, nil); err == nil {
		t.Fatal("NewChecked accepted an unknown primary root mode")
	}

	h := New(root, cfg, nil)
	if got := h.roots[0].mode; got != RootReadOnly {
		t.Fatalf("New with an unknown mode resolved %q, want fail-closed %q", got, RootReadOnly)
	}
	if _, err := h.Run(context.Background(), ToolWriteFile, map[string]any{"path": "x.txt", "content": "y"}); !errors.Is(err, errReadOnlyRoot) {
		t.Fatalf("unknown mode did not fail closed: err = %v", err)
	}
}

// TestPrimaryRootReadOnlyEmptyRootFailsClosed proves a read-only request that
// cannot be established is rejected.
func TestPrimaryRootReadOnlyEmptyRootFailsClosed(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PrimaryRootMode = RootReadOnly
	if _, err := NewChecked("", cfg, nil); err == nil {
		t.Fatal("NewChecked accepted an empty read-only primary root")
	}
}

// TestPrimaryRootReadOnlyAdditionalRoots proves existing additional-root
// authorization is preserved: read-only roots stay read-only and an explicitly
// read-write additional root stays writable.
func TestPrimaryRootReadOnlyAdditionalRoots(t *testing.T) {
	primary := t.TempDir()
	readOnly := t.TempDir()
	readWrite := t.TempDir()
	writeFixture(t, filepath.Join(readOnly, "x.txt"), "ro\n")
	writeFixture(t, filepath.Join(readWrite, "x.txt"), "rw\n")

	cfg := DefaultConfig()
	cfg.PrimaryRootMode = RootReadOnly
	cfg.Roots = []Root{
		{Path: readOnly, Mode: RootReadOnly},
		{Path: readWrite, Mode: RootReadWrite},
	}
	h, err := NewChecked(primary, cfg, nil)
	if err != nil {
		t.Fatalf("NewChecked: %v", err)
	}
	ctx := context.Background()

	if _, err := h.Run(ctx, ToolWriteFile, map[string]any{"path": "x.txt", "content": "z", "root": readOnly}); !errors.Is(err, errReadOnlyRoot) {
		t.Errorf("read-only additional root accepted a write: %v", err)
	}
	if _, err := h.Run(ctx, ToolWriteFile, map[string]any{"path": "x.txt", "content": "z", "root": readWrite}); err != nil {
		t.Errorf("read-write additional root refused a write: %v", err)
	}
	if _, err := h.Run(ctx, ToolReadFile, map[string]any{"path": "x.txt", "root": readOnly}); err != nil {
		t.Errorf("read-only additional root refused a read: %v", err)
	}
}

// TestPrimaryRootReadOnlyRefusesGitMutationCommands proves history-changing Git
// commands are refused on a read-only primary root.
func TestPrimaryRootReadOnlyRefusesGitMutationCommands(t *testing.T) {
	h, _ := newPrimaryReadOnly(t, Config{})
	if _, err := h.Run(context.Background(), ToolRunCommand, map[string]any{"command": "git reset --hard"}); err == nil {
		t.Fatal("git reset --hard was allowed on a read-only primary root")
	}
}
