//go:build !windows

// The Unix installer (install.sh and the scripts it delegates to) needs a POSIX shell,
// so its tests run on every platform except Windows. The Windows installer is covered
// by install_windows_test.go.
package dist

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/imhttran/agentic-sop/internal/skill"
)

// installerEnv builds the environment for a scratch run: a temporary HOME, a PATH that
// puts the scratch bin directory first, and the developer's real Go caches so a build
// is fast and no module cache lands in the scratch HOME. SOP_BIN_DIR and GOBIN are
// cleared so the default bin directory can only be reached through --bin-dir.
func installerEnv(t *testing.T, home, binDir string, overrides map[string]string) []string {
	t.Helper()
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	delete(env, "SOP_BIN_DIR")
	delete(env, "GOBIN")
	env["HOME"] = home
	for _, key := range []string{"GOMODCACHE", "GOCACHE"} {
		if v := goEnv(t, key); v != "" {
			env[key] = v
		}
	}
	if binDir != "" {
		env["PATH"] = binDir + string(os.PathListSeparator) + env["PATH"]
	}
	for k, v := range overrides {
		env[k] = v
	}
	out := make([]string, 0, len(env))
	for k, v := range env {
		out = append(out, k+"="+v)
	}
	return out
}

// runInstaller runs the root installer from the checkout under test.
func runInstaller(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{filepath.Join(repoRoot(t), "install.sh")}, args...)...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// sopLinks are the commands a default fresh install must link for an agent.
func sopLinks() []string {
	return skill.CoreNames()
}

// fullLinks are every shipped command.
func fullLinks() []string {
	return skill.FullNames()
}

// ragLinks are the optional RAG group.
func ragLinks() []string {
	return skill.RAGNames()
}

func containsName(names []string, want string) bool {
	return slices.Contains(names, want)
}

func TestInstallerHelp(t *testing.T) {
	out, err := runInstaller(t, installerEnv(t, scratchHome(t), "", nil), "--help")
	if err != nil {
		t.Fatalf("--help: %v\n%s", err, out)
	}
	for _, want := range []string{"--skills", "--plugin", "--bin-dir", "--dry-run", "--full", "--core", "--rag", "--with", "./install.sh"} {
		if !strings.Contains(out, want) {
			t.Errorf("--help does not document %q:\n%s", want, out)
		}
	}
}

func TestInstallerRejectsBadArguments(t *testing.T) {
	for _, args := range [][]string{
		{"--bogus"},
		{"--skills", "codex"},
		{"--plugin", "zed"},
		{"--agent", "codex"},
		{"--bin-dir"},
		{"--with", "sop-plan"},
		{"--core", "--full", "--skills", "zed"},
	} {
		out, err := runInstaller(t, installerEnv(t, scratchHome(t), "", nil), args...)
		if err == nil {
			t.Errorf("%v: expected a non-zero exit\n%s", args, out)
			continue
		}
		if !strings.Contains(out, "install:") {
			t.Errorf("%v: expected an actionable message, got:\n%s", args, out)
		}
	}
}

// TestInstallerDryRunChangesNothing proves --dry-run reports the whole plan, including
// the plugin steps, without creating a single file.
func TestInstallerDryRunChangesNothing(t *testing.T) {
	home := scratchHome(t)
	bin := filepath.Join(home, "bin")
	// The agent directories exist, so `all` has an environment to detect and the dry run
	// is about the plan rather than about a missing agent.
	for _, dir := range []string{".agents", ".claude"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	out, err := runInstaller(t, installerEnv(t, home, "", nil),
		"--bin-dir", bin, "--skills", "all", "--plugin", "claude", "--dry-run")
	if err != nil {
		t.Fatalf("dry run: %v\n%s", err, out)
	}
	if !strings.Contains(out, "would:") {
		t.Errorf("dry run should print what it would do:\n%s", out)
	}
	if !strings.Contains(out, "plugin marketplace add") {
		t.Errorf("dry run should print the official plugin steps:\n%s", out)
	}
	for _, path := range []string{
		bin,
		filepath.Join(home, "bin", "sop"),
		filepath.Join(home, ".agents", "skills"),
		filepath.Join(home, ".claude", "skills"),
	} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("dry run created %s", path)
		}
	}
}

// TestInstallerInstallsTheCLI proves the documented entry point really produces a
// runnable sop binary, twice over, and gives PATH guidance that appears only when it is
// needed.
func TestInstallerInstallsTheCLI(t *testing.T) {
	home := scratchHome(t)
	bin := filepath.Join(home, "bin")
	env := installerEnv(t, home, "", nil)

	out, err := runInstaller(t, env, "--bin-dir", bin)
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	installed := filepath.Join(bin, "sop")
	info, err := os.Stat(installed)
	if err != nil {
		t.Fatalf("sop not installed: %v\n%s", err, out)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("installed sop is not executable: %v", info.Mode())
	}
	if !strings.Contains(out, "Add this directory to PATH") {
		t.Errorf("expected PATH guidance for a bin dir that is not on PATH:\n%s", out)
	}

	// It runs.
	cmd := exec.Command(installed, "version")
	cmd.Dir = repoRoot(t)
	if vout, verr := cmd.CombinedOutput(); verr != nil {
		t.Errorf("installed sop is not runnable: %v\n%s", verr, vout)
	}

	// Installing again succeeds and leaves a working binary in place.
	out2, err := runInstaller(t, env, "--bin-dir", bin)
	if err != nil {
		t.Fatalf("re-install: %v\n%s", err, out2)
	}
	if _, err := os.Stat(installed); err != nil {
		t.Fatalf("sop missing after re-install: %v", err)
	}

	// With the bin dir on PATH the guidance is replaced by a confirmation.
	onPath := installerEnv(t, home, bin, nil)
	out3, err := runInstaller(t, onPath, "--bin-dir", bin)
	if err != nil {
		t.Fatalf("install on PATH: %v\n%s", err, out3)
	}
	if !strings.Contains(out3, "is on PATH") {
		t.Errorf("expected a confirmation when the bin dir is on PATH:\n%s", out3)
	}
	if strings.Contains(out3, "Add this directory to PATH") {
		t.Errorf("no PATH guidance was needed:\n%s", out3)
	}
}

// TestInstallerBinDirWithSpaces proves an installation directory containing spaces is
// handled as one path, not split into arguments.
func TestInstallerBinDirWithSpaces(t *testing.T) {
	home := scratchHome(t)
	bin := filepath.Join(home, "bin dir")

	out, err := runInstaller(t, installerEnv(t, home, "", nil), "--bin-dir", bin)
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	installed := filepath.Join(bin, "sop")
	info, err := os.Stat(installed)
	if err != nil {
		t.Fatalf("sop not installed in %q: %v\n%s", bin, err, out)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("installed sop is not executable")
	}
}

// TestInstallerInstallsTheAgentWrapper proves --agent claude copies the Claude Code
// wrapper beside sop as an executable sop-agent identical to the checkout's, prints
// the SOP_AGENT_COMMAND line, and that the default install leaves it out.
func TestInstallerInstallsTheAgentWrapper(t *testing.T) {
	home := scratchHome(t)
	bin := filepath.Join(home, "bin")
	env := installerEnv(t, home, "", nil)
	wrapper := filepath.Join(bin, "sop-agent")

	out, err := runInstaller(t, env, "--bin-dir", bin)
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	if _, err := os.Stat(wrapper); !os.IsNotExist(err) {
		t.Fatalf("the default install must not install sop-agent (stat err=%v)", err)
	}

	out, err = runInstaller(t, env, "--bin-dir", bin, "--agent", "claude")
	if err != nil {
		t.Fatalf("install --agent claude: %v\n%s", err, out)
	}
	info, err := os.Stat(wrapper)
	if err != nil {
		t.Fatalf("sop-agent not installed: %v\n%s", err, out)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("installed sop-agent is not executable: %v", info.Mode())
	}
	if read(t, wrapper) != read(t, filepath.Join(repoRoot(t), "scripts", "agents", "sop-agent.sh")) {
		t.Error("installed sop-agent differs from scripts/agents/sop-agent.sh")
	}
	if want := `SOP_AGENT_COMMAND="` + wrapper + `"`; !strings.Contains(out, want) {
		t.Errorf("expected the .env line %s:\n%s", want, out)
	}
}

// TestInstallerInstallsThePlannerSetupCommand proves --planner-setup writes an
// executable sop-setup-planner shim beside sop that runs this checkout's
// scripts/setup-planner.sh from any directory, that --all includes it, and that the
// default install leaves it out.
func TestInstallerInstallsThePlannerSetupCommand(t *testing.T) {
	home := scratchHome(t)
	bin := filepath.Join(home, "bin")
	env := installerEnv(t, home, "", nil)
	shim := filepath.Join(bin, "sop-setup-planner")

	out, err := runInstaller(t, env, "--bin-dir", bin)
	if err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}
	if _, err := os.Stat(shim); !os.IsNotExist(err) {
		t.Fatalf("the default install must not install sop-setup-planner (stat err=%v)", err)
	}

	out, err = runInstaller(t, env, "--bin-dir", bin, "--planner-setup")
	if err != nil {
		t.Fatalf("install --planner-setup: %v\n%s", err, out)
	}
	info, err := os.Stat(shim)
	if err != nil {
		t.Fatalf("sop-setup-planner not installed: %v\n%s", err, out)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("installed sop-setup-planner is not executable: %v", info.Mode())
	}
	root := repoRoot(t)
	if body := read(t, shim); !strings.Contains(body, filepath.Join(root, "scripts", "setup-planner.sh")) || !strings.Contains(body, "--checkout") {
		t.Errorf("shim does not run this checkout's setup-planner.sh:\n%s", body)
	}

	// The shim works from any directory: a dry run against a scratch project
	// resolves the checkout it was installed from and changes nothing.
	project := filepath.Join(home, "project")
	if err := os.MkdirAll(filepath.Join(project, ".agent-sdlc"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(shim, "--no-build", "--dry-run", project)
	cmd.Dir = home
	cmd.Env = env
	runOut, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sop-setup-planner --dry-run: %v\n%s", err, runOut)
	}
	if !strings.Contains(string(runOut), "point: checkout = "+root) || !strings.Contains(string(runOut), "nothing was changed") {
		t.Errorf("unexpected dry-run output:\n%s", runOut)
	}
	if _, err := os.Stat(filepath.Join(root, ".run", "tunnel", "sop-mcp-planner.sh.new")); err == nil {
		t.Error("dry run left a wrapper candidate in the checkout")
	}

	// --all includes it. Other --all steps depend on which agents are installed on
	// the machine, so only the planner step's output is asserted here.
	allBin := filepath.Join(home, "allbin")
	out, _ = runInstaller(t, env, "--bin-dir", allBin, "--all", "--dry-run")
	if !strings.Contains(out, "would: write a shim that runs "+filepath.Join(root, "scripts", "setup-planner.sh")) {
		t.Errorf("--all does not include the planner setup command:\n%s", out)
	}
}

// TestInstallerDelegatesSkillInstallation proves --skills is delegated per agent and
// lands in that agent's own skills root, without installing into the others. A fresh
// install gets the core set; --full and the optional group are explicit.
func TestInstallerDelegatesSkillInstallation(t *testing.T) {
	cases := []struct {
		name   string
		skills string
		extra  []string
		roots  []string
		links  []string
	}{
		{"zed-core", "zed", nil, []string{".agents/skills"}, skill.CoreNames()},
		{"claude-core", "claude", nil, []string{".claude/skills"}, skill.CoreNames()},
		{"all-core", "all", nil, []string{".agents/skills", ".claude/skills"}, skill.CoreNames()},
		{"zed-full", "zed", []string{"--full"}, []string{".agents/skills"}, fullLinks()},
		{"claude-full", "claude", []string{"--full"}, []string{".claude/skills"}, fullLinks()},
		{"zed-rag", "zed", []string{"--rag"}, []string{".agents/skills"}, append(skill.CoreNames(), ragLinks()...)},
		{"claude-with", "claude", []string{"--with", "decision-ab"}, []string{".claude/skills"}, append(skill.CoreNames(), "decision-ab")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := scratchHome(t)
			// Both agent directories exist, so `all` has an environment to detect.
			for _, dir := range []string{".agents", ".claude"} {
				if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			bin := filepath.Join(home, "bin")
			args := append([]string{"--bin-dir", bin, "--skills", tc.skills}, tc.extra...)
			out, err := runInstaller(t, installerEnv(t, home, "", nil), args...)
			if err != nil {
				t.Fatalf("install --skills %s %v: %v\n%s", tc.skills, tc.extra, err, out)
			}
			for _, root := range tc.roots {
				for _, name := range tc.links {
					path := filepath.Join(home, root, name)
					fi, err := os.Lstat(path)
					if err != nil {
						t.Errorf("%s: missing %s: %v", tc.name, path, err)
						continue
					}
					if fi.Mode()&os.ModeSymlink == 0 {
						t.Errorf("%s: %s is not a symlink", tc.name, path)
					}
				}
				for _, name := range fullLinks() {
					if containsName(tc.links, name) {
						continue
					}
					if _, err := os.Lstat(filepath.Join(home, root, name)); err == nil {
						t.Errorf("%s: %s should not be installed", tc.name, name)
					}
				}
			}
			for _, other := range []string{".agents/skills", ".claude/skills"} {
				if slices.Contains(tc.roots, other) {
					continue
				}
				if _, err := os.Stat(filepath.Join(home, other)); err == nil && !isDirEmpty(t, filepath.Join(home, other)) {
					t.Errorf("--skills %s should not install into %s", tc.skills, other)
				}
			}
		})
	}
}

// TestInstallerPreservesFullOnUpgradeAndMigratesToCoreOnlyWhenAsked proves ./install.sh
// forwards the tier flags: an existing full install survives a plain upgrade, and
// --core is the explicit switch to the smaller set.
func TestInstallerPreservesFullOnUpgradeAndMigratesToCoreOnlyWhenAsked(t *testing.T) {
	home := scratchHome(t)
	if err := os.MkdirAll(filepath.Join(home, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(home, "bin")
	env := installerEnv(t, home, "", nil)

	if out, err := runInstaller(t, env, "--bin-dir", bin, "--skills", "zed", "--full"); err != nil {
		t.Fatalf("install --full: %v\n%s", err, out)
	}
	for _, name := range fullLinks() {
		if _, err := os.Lstat(filepath.Join(home, ".agents", "skills", name)); err != nil {
			t.Fatalf("full install is missing %s: %v", name, err)
		}
	}

	out, err := runInstaller(t, env, "--bin-dir", bin, "--skills", "zed")
	if err != nil {
		t.Fatalf("upgrade: %v\n%s", err, out)
	}
	if !strings.Contains(out, "0 changed") {
		t.Errorf("a plain upgrade should preserve the full install, got:\n%s", out)
	}

	if out, err := runInstaller(t, env, "--bin-dir", bin, "--skills", "zed", "--core"); err != nil {
		t.Fatalf("install --core: %v\n%s", err, out)
	}
	for _, name := range skill.CoreNames() {
		if _, err := os.Lstat(filepath.Join(home, ".agents", "skills", name)); err != nil {
			t.Errorf("core install is missing %s: %v", name, err)
		}
	}
	for _, name := range fullLinks() {
		if containsName(skill.CoreNames(), name) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(home, ".agents", "skills", name)); err == nil {
			t.Errorf("--core should have removed %s", name)
		}
	}
}

// TestInstallerSkillsAllWithoutAnAgentFailsLoudly proves a skills step that cannot find
// an agent reports it and still leaves the CLI installed: one step failing never hides
// what the others achieved.
func TestInstallerSkillsAllWithoutAnAgentFailsLoudly(t *testing.T) {
	home := scratchHome(t) // neither ~/.agents nor ~/.claude exists
	bin := filepath.Join(home, "bin")

	out, err := runInstaller(t, installerEnv(t, home, "", nil), "--bin-dir", bin, "--skills", "all")
	if err == nil {
		t.Fatalf("expected a non-zero exit when no agent environment exists:\n%s", out)
	}
	if !strings.Contains(out, "no supported agent environment") {
		t.Errorf("expected the skill installer's actionable message:\n%s", out)
	}
	if !strings.Contains(out, "Finished with errors") {
		t.Errorf("expected the installer to report a failed step:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(bin, "sop")); err != nil {
		t.Errorf("the CLI should still have been installed: %v", err)
	}
}

// TestInstallerPreservesUnrelatedSkills proves installation never overwrites or removes
// a skill SOP does not own.
func TestInstallerPreservesUnrelatedSkills(t *testing.T) {
	home := scratchHome(t)
	foreign := filepath.Join(home, ".claude", "skills", "other")
	if err := os.MkdirAll(foreign, 0o755); err != nil {
		t.Fatal(err)
	}
	body := filepath.Join(foreign, "SKILL.md")
	if err := os.WriteFile(body, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A real (non-symlink) entry at a SOP name is foreign too.
	atSOPName := filepath.Join(home, ".agents", "skills", "sop")
	if err := os.MkdirAll(atSOPName, 0o755); err != nil {
		t.Fatal(err)
	}
	atSOPBody := filepath.Join(atSOPName, "SKILL.md")
	if err := os.WriteFile(atSOPBody, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(home, "bin")
	if out, err := runInstaller(t, installerEnv(t, home, "", nil), "--bin-dir", bin, "--skills", "all"); err != nil {
		t.Fatalf("install: %v\n%s", err, out)
	}

	for _, path := range []string{body, atSOPBody} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != "mine\n" {
			t.Errorf("unrelated file %s was changed or removed: %q (%v)", path, got, err)
		}
	}
	// The remaining SOP commands are still installed where nothing foreign blocked them.
	if _, err := os.Lstat(filepath.Join(home, ".claude", "skills", "sop-implement")); err != nil {
		t.Errorf("sop-implement was not installed: %v", err)
	}
}

// TestInstallerRequiresGo proves a missing toolchain fails with an actionable message
// instead of a confusing shell error.
func TestInstallerRequiresGo(t *testing.T) {
	// Precondition: no go in the minimal PATH this test uses.
	for _, dir := range []string{"/usr/bin", "/bin"} {
		if _, err := os.Stat(filepath.Join(dir, "go")); err == nil {
			t.Skipf("go is installed in %s on this host; the minimal PATH cannot exclude it", dir)
		}
	}
	home := scratchHome(t)
	env := installerEnv(t, home, "", map[string]string{"PATH": "/usr/bin:/bin"})

	out, err := runInstaller(t, env, "--bin-dir", filepath.Join(home, "bin"))
	if err == nil {
		t.Fatalf("expected a failure without the Go toolchain:\n%s", out)
	}
	if !strings.Contains(out, "Go toolchain") {
		t.Errorf("expected an actionable missing-Go message:\n%s", out)
	}
}

// TestInstallerPluginStepIsSafeInEveryMode proves the plugin step never writes into
// Claude Code's configuration: it prepares (or reports) the package and prints the
// official steps, and it works the same way with and without the claude CLI present.
func TestInstallerPluginStepIsSafeInEveryMode(t *testing.T) {
	home := scratchHome(t)
	bin := filepath.Join(home, "bin")

	out, err := runInstaller(t, installerEnv(t, home, "", nil), "--bin-dir", bin, "--plugin", "claude")
	if err != nil {
		t.Fatalf("install --plugin claude: %v\n%s", err, out)
	}
	for _, want := range []string{
		"--plugin-dir",
		"claude plugin marketplace add",
		"claude plugin install sop@agentic-sop",
		"/plugin marketplace add",
		"/plugin install sop@agentic-sop",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("plugin step does not document %q:\n%s", want, out)
		}
	}
	// Nothing was written into a Claude configuration directory.
	for _, path := range []string{filepath.Join(home, ".claude", "settings.json"), filepath.Join(home, ".claude", "plugins")} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the installer must not write %s", path)
		}
	}
}
