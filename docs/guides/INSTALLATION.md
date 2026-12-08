# Installation

Agentic SOP installs with one script from a checkout. No root, no Make, and no edit to
your shell startup files:

```bash
git clone https://github.com/imhttran/agentic-sop.git
cd agentic-sop
./install.sh
sop version
```

`./install.sh` builds the `sop` CLI from the checkout and writes it to a user-writable
bin directory. The agent integrations are opt-in, so nothing is added to an agent you
do not use:

```bash
./install.sh --skills zed      # the core /sop* commands in Zed (11 commands)
./install.sh --skills zed --full # every shipped command, including aliases
./install.sh --skills zed --rag  # the core set + the four RAG skills
./install.sh --skills zed --with decision-ab # core + one optional skill
./install.sh --skills claude   # the same commands in Claude Code
./install.sh --plugin claude   # the Claude Code plugin package
./install.sh --agent claude    # the Claude Code agent wrapper (sop-agent)
./install.sh --planner-setup   # sop-setup-planner, the planner MCP setup command
./install.sh --all             # the CLI + every present agent's core skills + the plugin + sop-agent + sop-setup-planner
```

A fresh skill install gets the **core** set: `sop`, `sop-implement`,
`sop-end-to-end`, `sop-continue`, `sop-next-action`, `sop-publish`,
`sop-historicalize`, `sop-cleanup`, `sop-ci-fix`, `sop-fix-conflicts`, and
`codex-review-triage`. The single-capability aliases (`sop-prompt`, `sop-plan`,
`sop-review`, `sop-diagnose`, `sop-test`), the RAG group, and the individually
installable skills are opt-in. An existing SOP-owned install is preserved on
upgrade; `--core` switches it to the core set explicitly.

## Windows

Windows uses a native PowerShell installer — no WSL, Git Bash, Make, or administrator
rights, and no PowerShell profile is edited:

```powershell
git clone https://github.com/imhttran/agentic-sop.git
cd agentic-sop
.\install.ps1
sop version
```

It builds the same `sop` CLI as `sop.exe`, installs it under `<home>\.local\bin`
unless `-BinDir` (or `SOP_BIN_DIR`) says otherwise, and prints the PATH line to add
instead of changing PATH for you. The agent skills are **copied** rather than
symlinked, because symlinks on Windows need Developer Mode or elevation, and each
copied skill carries a `.sop-managed` marker so a later install can update it and an
uninstall can remove it without ever touching a skill SOP does not own.

```powershell
.\install.ps1 -Skills zed       # -Skills claude, -Skills all
.\install.ps1 -Skills zed -SkillProfile full
.\install.ps1 -Skills zed -Rag -With decision-ab
.\install.ps1 -Plugin claude
.\install.ps1 -All              # the CLI + every present agent's core skills + the plugin
.\install.ps1 -UninstallSkills all
.\install.ps1 -DryRun
```

Full detail, including the ownership marker and what the installer never does:
[WINDOWS-INSTALLATION.md](WINDOWS-INSTALLATION.md).

## Options

| Option                              | Meaning                                                                                                                            |
| ----------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `--skills <none\|zed\|claude\|all>` | Link the SOP commands for those agents (default: `none`; fresh installs get the core set).                                         |
| `--core`                            | Install exactly the 11 core commands; on an existing install this switches it to core.                                             |
| `--full`                            | Install every shipped skill (24), including the capability aliases.                                                                |
| `--rag`                             | Add the four RAG skills to the selected set.                                                                                       |
| `--with <skill>`                    | Add one optional skill: `decision-ab`, `mcp-live-validation`, `sop-browser-test`, or `sop-security-scan`.                          |
| `--plugin <none\|claude>`           | Prepare the Claude Code plugin package (default: `none`).                                                                          |
| `--agent <none\|claude>`            | Install the Claude Code agent wrapper as `sop-agent` beside `sop` (default: `none`).                                               |
| `--planner-setup`                   | Install `sop-setup-planner` beside `sop`; see [Setting up the planner](../reference/CLI.md#setting-up-the-planner) (default: off). |
| `--all`                             | `--skills all --plugin claude --agent claude --planner-setup` (core skills unless `--full` is also given).                         |
| `--bin-dir <path>`                  | Where to install the `sop` binary.                                                                                                 |
| `--dry-run`                         | Print what would happen and change nothing.                                                                                        |
| `-h`, `--help`                      | Show the usage.                                                                                                                    |

Every step is idempotent: running `./install.sh` twice is safe, and each run reports
what it did. A step that cannot do its work fails loudly and leaves the others' results
in place — the exit status is non-zero, and the CLI is still installed.

## Where the binary goes

The bin directory is the first of: `--bin-dir`, `$SOP_BIN_DIR`, `$GOBIN`, the Go
toolchain's own bin directory (`go env GOPATH`/bin, where `go install ./cmd/sop` would
put it), then `~/.local/bin`. Whichever it is, it is user-writable and needs no root.

If that directory is not on `PATH`, the installer says so and prints the line to add —
it never edits `~/.zshrc`, `~/.bashrc`, or `~/.profile` for you:

```text
SOP installed to:

  ~/.local/bin/sop

Add this directory to PATH:

  export PATH="$HOME/.local/bin:$PATH"
```

If a *different* `sop` is already on `PATH`, the installer names it, so a stale binary
is never silently preferred — use `--bin-dir` to install over it.

## Agent skills

`--skills` delegates to [`scripts/install/install-skills.sh`](../../scripts/install/install-skills.sh),
which owns skill installation for every supported agent. It links the canonical skill
folders from [`skills/`](../../skills) into the agent's skills root, so the checkout
stays the single source of truth and an edit to a `SKILL.md` takes effect without
reinstalling:

| Agent       | User scope          | Project scope               |
| ----------- | ------------------- | --------------------------- |
| Zed         | `~/.agents/skills/` | `<project>/.agents/skills/` |
| Claude Code | `~/.claude/skills/` | `<project>/.claude/skills/` |

`--skills all` installs only the agents actually present on the machine, so it never
creates configuration for an agent you do not have; name an agent explicitly to install
it regardless. The guides are [ZED-SKILLS.md](ZED-SKILLS.md) and
[CLAUDE-SKILLS.md](CLAUDE-SKILLS.md).

Use the script directly for a project-local install, a dry run, or removal:

```bash
scripts/install/install-skills.sh zed --project          # ./.agents/skills
scripts/install/install-skills.sh claude --project ~/work/api
scripts/install/install-skills.sh all --dry-run
scripts/install/install-skills.sh zed --full             # every shipped command
scripts/install/install-skills.sh zed --core             # switch an existing install to core
scripts/install/install-skills.sh zed --rag
scripts/install/install-skills.sh zed --with decision-ab
scripts/install/install-skills.sh zed --uninstall
```

The install sets are owned by [`scripts/install/skill-catalog.txt`](../../scripts/install/skill-catalog.txt):
core (11), alias (5, full installs only), rag (4), and optional (4). The shared
installer reconciles only symlinks that point into this checkout's `skills/` tree;
foreign symlinks and user-owned files are never removed or replaced.

## The Claude Code plugin

`--plugin claude` prepares the plugin package under
[`integrations/claude/`](../../integrations/claude) and prints the official steps to
register it. Claude Code installs plugins from inside Claude Code, so the installer does
not write into Claude's settings; see [CLAUDE-PLUGIN.md](CLAUDE-PLUGIN.md).

## Make is optional

`make` targets still work and delegate to the same implementation:

```bash
make install             # ./install.sh
make install-all         # ./install.sh --all
make install-skills      # the core skill set, without rebuilding the CLI
make install-skills-full # every shipped skill (24)
make install-plugin      # prepare the Claude plugin package
make check               # fmt, vet, test, build, plugin package current
make check-fast          # the same gates, with the RAM-backed fast test runner
make install-ollama-agent # gates, then install the pinned sop-ollama-agent
make plugin              # regenerate the plugin package from skills/
```

The `make install-ollama-agent` gate runs the ordinary, disk-backed test suite by
default. Use `make install-ollama-agent TEST_MODE=fast` to run the same full suite
through `scripts/checks/test-fast.sh` instead. Any other `TEST_MODE` value is
rejected before the gates and the installer run. On Linux the fast runner uses
RAM-backed `/dev/shm` when it has enough free space and falls back to the system
temp directory with a logged reason otherwise; on macOS it uses the system temp
directory. See [DEVELOPMENT.md](DEVELOPMENT.md#fast-test-runs-make-test-fast) for
the storage, parallelism, and timeout details.

`scripts/install.sh` remains a thin wrapper around `./install.sh`, so an older workflow
that calls it keeps working.

## Safety

- **No root.** Everything is per-user; the installer warns if it is run as root.
- **Only SOP-owned files.** It writes the `sop` binary and SOP-owned skill entries. It
  never overwrites or deletes an unrelated skill, plugin, or file, and it never edits a
  shell startup file.
- **Idempotent.** Repeated installs report what was already in place.
- **Failures are actionable and local.** A missing Go toolchain, a missing agent
  environment, or a missing plugin package is reported with what to do about it.
- **Paths are handled as data.** A bin directory containing spaces works; no user input
  is passed through `eval` or string-interpolated into a command.
- **Project isolation is untouched.** Installing global skills makes the commands
  available in every project, but each invocation runs `sop` in the project you are in,
  so `.agent-sdlc/` state stays per-project.

## Uninstall

```bash
scripts/install/install-skills.sh all --uninstall   # remove the SOP skill links
claude plugin uninstall sop                 # remove the plugin (from Claude Code)
rm "$(command -v sop)"                      # remove the CLI
```

Uninstall removes every SOP-owned entry, including skills from the full, RAG, and
optional sets: a symlink pointing at this checkout's `skills/` tree, or the plugin
SOP packaged.

## Verifying an install

```bash
sop version
./install.sh --dry-run          # show, without changing, what a run would do
scripts/packaging/build-claude-plugin.sh --check   # the plugin package is current
```

The installer and the plugin package are covered by
[`internal/dist`](../../internal/dist) (temporary HOME and bin directories, idempotency,
unrelated-file preservation, dry runs, missing prerequisites) and by
[`.github/workflows/ci.yml`](../../.github/workflows/ci.yml).

## Troubleshooting

| Symptom                                     | Cause and fix                                                              |
| ------------------------------------------- | -------------------------------------------------------------------------- |
| `the Go toolchain ('go') is required`       | Install Go, then re-run `./install.sh`.                                    |
| `command not found: sop`                    | The bin directory is not on `PATH`; the installer printed the line to add. |
| A `sop` that is not the one just installed  | Another `sop` earlier on `PATH`; re-run with `--bin-dir <that directory>`. |
| `no supported agent environment found`      | `--skills all` found no agent directory; name one, or install that agent.  |
| A command is missing from the `/` menu      | The skills are not linked: `./install.sh --skills zed` (or `claude`).      |
| The plugin is not in Claude Code's `/` menu | Register it as in [CLAUDE-PLUGIN.md](CLAUDE-PLUGIN.md).                    |

## See also

- [CLAUDE-PLUGIN.md](CLAUDE-PLUGIN.md) — the Claude Code plugin package.
- [ZED-SKILLS.md](ZED-SKILLS.md) and [CLAUDE-SKILLS.md](CLAUDE-SKILLS.md) — the agent
  command surfaces.
- [GETTING-STARTED.md](GETTING-STARTED.md) — running SOP against a project.
- [../reference/CLI.md](../reference/CLI.md) — the command reference.
