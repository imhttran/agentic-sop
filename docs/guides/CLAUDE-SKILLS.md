# Using SOP from Claude Code

This guide shows how to install the SOP skills so Claude Code exposes the commands.
A fresh install gets the **core** set of 11 commands — `/sop`, `/sop-implement`,
`/sop-end-to-end`, `/sop-continue`, `/sop-next-action`, `/sop-publish`,
`/sop-historicalize`, `/sop-cleanup`, `/sop-ci-fix`, `/sop-fix-conflicts`, and
`/codex-review-triage` — and how each one calls SOP. A `--full` install adds the
single-capability aliases `/sop-prompt`, `/sop-plan`, `/sop-review`, `/sop-diagnose`,
and `/sop-test`; `--rag` adds the four RAG skills; `--with` installs one of
`decision-ab`, `mcp-live-validation`, `sop-browser-test`, or `sop-security-scan`.

The commands are **thin adapters**. `/sop` routes a read-only request to `plan`,
`review`, `diagnose_failure`, or `design_tests`; `/sop-end-to-end` delegates project
execution to `sop run`; `/sop-continue` reconciles through `sop continue --check` and
continues through `sop run`. SOP still owns routing, provider selection, validation,
the lifecycle, and approval. The normative behavior is in
[`../specs/PROMPT-EXECUTION.md`](../specs/PROMPT-EXECUTION.md); the skill contract is in
[`../../skills/sop/SKILL.md`](../../skills/sop/SKILL.md). The Zed integration is
described in [`ZED-SKILLS.md`](ZED-SKILLS.md); both platforms install the **same**
canonical skill tree, so the commands and their capabilities are identical.

## How Claude Code discovers skills

A Claude Code **skill** is a folder containing a `SKILL.md`. Claude Code exposes each
skill as a slash command — named by the folder or its frontmatter `name` — and can
also load it automatically when its description matches the conversation (unless the
skill sets `disable-model-invocation: true`). Skills load from several scopes; the two
this installer uses are:

| Scope    | Path                               | Applies to    |
| -------- | ---------------------------------- | ------------- |
| Personal | `~/.claude/skills/<name>/SKILL.md` | every project |
| Project  | `<project>/.claude/skills/<name>/` | that project  |

Consequences that matter here:

- **Flat layout.** Each command is a _direct child_ of the skills root.
- **Frontmatter.** Claude Code reads the YAML frontmatter only when the opening `---`
  is the file's first line; the folder name and `name:` must match.
- **Symlinked folders work.** A skill folder may be a symlink to a directory
  elsewhere on disk, which is exactly how the installer keeps the checkout as the
  single source of truth.
- **`disable-model-invocation`.** Set on a skill, it keeps the `/command` but removes
  the skill from Claude's autonomous catalog. `/sop-implement` uses it, so Claude
  cannot start a repository change on its own.
- **Live reload.** Claude Code watches `~/.claude/skills/` and the project's
  `.claude/skills/`; editing a `SKILL.md` takes effect without restarting (run
  `/reload-skills` after creating a skills directory that did not exist at startup).

## Install the commands

The SOP skills live in this repository's [`skills/`](../../skills) tree, which is the
single source of truth. Install links them into Claude Code's skills root:

```bash
git clone https://github.com/imhttran/agentic-sop.git
cd agentic-sop
./install.sh --skills claude   # the sop CLI + the core SOP skills in ~/.claude/skills
```

`./install.sh --skills claude` delegates to `scripts/install/install-skills.sh`, which links
each skill folder into `~/.claude/skills/`, so the commands are available in **every**
project you open Claude Code in. The skills stay
live against your checkout: editing a `SKILL.md` takes effect without reinstalling.

Add the aliases or optional groups explicitly:

```bash
./install.sh --skills claude --full  # every shipped command (24)
./install.sh --skills claude --rag   # core + the four RAG skills
./install.sh --skills claude --with decision-ab
./install.sh --skills claude --core  # switch an existing install to core
```

Use the script directly for more control:

```bash
scripts/install/install-claude-skills.sh           # personal scope (same as ./install.sh --skills claude)
scripts/install/install-skills.sh claude --full    # every shipped command
scripts/install/install-skills.sh claude --project # project scope: ./.claude/skills
scripts/install/install-skills.sh claude --project ~/work/api
scripts/install/install-skills.sh claude --dry-run # print what would change
scripts/install/install-skills.sh claude --force   # replace a SOP-named symlink that points elsewhere
```

Uninstall (also safe and idempotent). It removes every SOP-owned entry, including
skills from a `--full`, `--rag`, or `--with` install:

```bash
scripts/install/install-skills.sh claude --uninstall
# make uninstall-skills-claude runs the same thing
```

`./install.sh --skills all` installs every supported agent whose directory is present;
`./install.sh --skills claude` installs Claude Code specifically. To package the same
commands as a Claude Code **plugin** instead of (or as well as) personal skills, see
[CLAUDE-PLUGIN.md](CLAUDE-PLUGIN.md).

## The commands

| Command                | Tier     | Capability               | Mutates?         | Use for                                                                              |
| ---------------------- | -------- | ------------------------ | ---------------- | ------------------------------------------------------------------------------------ |
| `/sop`                 | core     | _general entry_          | no\*             | route a read-only request to the right capability                                    |
| `/sop-implement`       | core     | `implement`              | **yes**          | an explicit request to change the repository                                         |
| `/sop-end-to-end`      | core     | _project execution_      | **yes**          | execute/resume a plan with `sop run`                                                 |
| `/sop-continue`        | core     | _plan continuation_      | **yes**          | continue an active plan: reconcile first, then `sop run`                             |
| `/sop-next-action`     | core     | _next safe action_       | **yes**          | report the next safe action (read-only by default); `execute` delegates to `sop run` |
| `/sop-publish`         | core     | _merge completion_       | **yes**          | complete an authorized merge/publish and clean up safely                             |
| `/sop-historicalize`   | core     | _plan disposition_       | **yes**          | historicalize a completed or disposed plan                                           |
| `/sop-cleanup`         | core     | _worktree cleanup_       | no               | inspect and propose worktree cleanup                                                 |
| `/sop-ci-fix`          | core     | _deterministic repair_   | no               | repair formatting drift and moved doc links                                          |
| `/sop-fix-conflicts`   | core     | _merge conflicts_        | **yes**          | resolve an in-progress merge conflict when decidable                                 |
| `/codex-review-triage` | core     | _Codex review triage_    | **working tree** | fix in-scope Codex findings or log them to the backlog                               |
| `/sop-prompt`          | full     | _CLI default_            | no\*             | an ad-hoc request with no capability chosen                                          |
| `/sop-plan`            | full     | `plan`                   | no               | plans, designs, approaches, comparisons                                              |
| `/sop-review`          | full     | `review`                 | no               | code, architecture, security, design review                                          |
| `/sop-diagnose`        | full     | `diagnose_failure`       | no               | build, test, lint, runtime, provider, CI failures                                    |
| `/sop-test`            | full     | `design_tests`           | no               | test plans, cases, acceptance coverage, edge cases                                   |
| `/sop-rag-integrate`   | rag      | `plan`                   | no               | assess a project's RAG suitability and plan its integration                          |
| `/rag-schema`          | rag      | `plan`                   | no               | pgvector schema inspection and a safe dimension change                               |
| `/rag-test`            | rag      | `design_tests`           | no               | RAG unit/race/integration/end-to-end test matrix                                     |
| `/rag-ingest`          | rag      | `plan`                   | no               | design a safe RAG ingestion pipeline                                                 |
| `/decision-ab`         | optional | _served-model benchmark_ | no               | compare served-model decision quality and latency                                    |
| `/mcp-live-validation` | optional | _MCP candidate workflow_ | **candidate**    | prepare, deploy, and independently validate an MCP fix                               |
| `/sop-browser-test`    | optional | _browser suite_          | no               | run, audit, and maintain the project's Playwright tests                              |
| `/sop-security-scan`   | optional | _security evidence_      | no               | report-only Go/Rust/mixed security scan and triage                                   |

A fresh install is the **core** tier. The **full** aliases, the **rag** group, and
the **optional** commands are opt-in as described above.

`/sop-fix-conflicts` resolves an in-progress merge only when both sides' intent can
be kept mechanically. It verifies the merged result and completes the merge locally,
and it stops with the conflict markers intact when a resolution needs a product,
security, or policy decision. It never publishes or rewrites history.

`/mcp-live-validation` prepares an isolated candidate and, after approval, stops the
verified baseline and starts the candidate. It never replaces the production binary or
merges; local tests are not independent validation.

`/codex-review-triage` reads unresolved Codex review findings from a pull request,
verifies each finding against the code, fixes only small in-scope issues with tests, and
records deferred findings in `docs/plans/BACKLOG.md`. It never treats a finding as
authority and never merges or publishes. The scheduled
`.github/workflows/codex-review-watch.yml` maintains a GitHub issue dashboard of
unresolved findings; see [`CODEX-REVIEW-WATCH.md`](CODEX-REVIEW-WATCH.md).

It writes a portable `validation-handoff.json`. See
[MCP-LIVE-VALIDATION-PROVIDERS.md](MCP-LIVE-VALIDATION-PROVIDERS.md) for ChatGPT, Claude,
and DeepSeek-compatible harness setup.

\* `/sop` fixes no capability, so the CLI's conservative read-only default (`plan`)
applies to ad-hoc prompts. In a core install, state the read-only capability the
operator wants to `/sop`; do not upgrade it. Explicit `/sop end-end` or
`/sop end-to-end` project-execution requests use `/sop-end-to-end` instead.

The `rag-*` commands are **rag**-tier skills: they fix the read-only `plan` or
`design_tests` capability and add a pgvector/RAG checklist. They never mutate
the repository; see [`RAG-SKILLS.md`](RAG-SKILLS.md). `/sop-rag-integrate` follows the
same boundary: it fixes `plan`, advises on whether a project needs retrieval
augmentation at all (including a NO-RAG outcome), and hands implementation to the
governed `/sop-implement` lifecycle.

Example, from the Claude Code prompt, in a core install:

```text
/sop review internal/provider for architectural problems

/sop diagnose why the latest provider validation test failed

/sop plan a cache layer for provider model discovery

/sop design tests for provider fallback prevention

/sop-implement add caching to provider model discovery

/sop end-end docs/plans/PLAN-Example.md
```

In a `--full` install the same requests can use the single-capability aliases
`/sop-review`, `/sop-diagnose`, `/sop-plan`, and `/sop-test`. The alias and
`/sop` routes select the same read-only capability; test design stays
`design_tests` and is never treated as an implementation.

`/sop-implement` handles ad-hoc mutation requests. It enters SOP's governed
implementation lifecycle (plan → implement → deterministic validation → review →
quality gate → bounded fix → human approval boundary) exactly as a planned task does,
and it is hidden from Claude's autonomous catalog so Claude cannot start it on its
own — you invoke it explicitly.

Claude Code also lets **Claude** invoke a skill automatically when the description
matches. When it does, the same rules apply: capability aliases must call `sop prompt` and return
SOP's result, not perform the work itself.

`/sop-end-to-end` also requires explicit operator intent. It performs lightweight
preflight, invokes `sop run` once, observes its state, and reports genuine human
boundaries. It adds no lifecycle or retry loop. Its contract is
[the tracked skill](../../skills/sop-end-to-end/SKILL.md), with deterministic
scenarios in [the evaluation specification](../testing/SOP-END-TO-END.md).

`/sop-continue` continues an **already-active** plan. Before any execution it
reconciles the source plan, the compiled plan, and persisted state through
`sop continue --check` (read-only), and it continues through `sop run` only when
reconciliation authorizes it. It stops for human review on any semantic change,
nondeterminism, unsafe state, or pending approval, and never commits or pushes by
default. Its contract is
[the tracked skill](../../skills/sop-continue/SKILL.md).

`/sop-browser-test` runs and maintains a project's **persistent Playwright tests** — the
smoke, mobile-layout, and approval suites — and verifies SOP's state for state-changing
flows. With `--audit` it reports coverage gaps for a UI change; with `--update` it brings
the tests in step with changed UI behavior. It fixes no capability and never replaces
SOP's validation, review, or approval authority.

`/sop-security-scan` runs a **report-only** security scan through SOP for Go, Rust, or
mixed repositories. It detects languages, manifests, Cargo workspaces, and actual
lockfiles; selects Gitleaks, Semgrep, and cargo-audit from repository content; triages
findings against source and dependency evidence; and reports sanitized evidence. Scanner
execution stays in SOP's adapters. The skill never installs tools, suppresses findings,
invents owners/expiry dates, enables required mode, or launches fixes. Its contract is
[the tracked skill](../../skills/sop-security-scan/SKILL.md).

For capability aliases, everything after the command name is prompt data. They place it in SOP's
`$ARGUMENTS` position and pass it to `sop prompt` as a single argument — it is never
interpreted as a shell command, a lifecycle transition, or configuration. See
[Prompt text is untrusted](#prompt-text-is-untrusted).

## Where the work goes

Capability aliases run `sop prompt` in the project Claude Code is open on, so:

- runs are recorded under that project's `.agent-sdlc/runs/prompts/<run-id>/`;
- inspect one with `sop report prompts/<run-id>`, or `sop report` for the latest run;
- a blocked run in one project never affects another project.

End-to-end execution uses that project's existing plan/task state and standard
`.agent-sdlc/runs/` reports. Supplied plan paths are passed as data with proper
argument escaping.

The provider and model are chosen by SOP (see
[`../specs/MODEL-ROUTING.md`](../specs/MODEL-ROUTING.md) and
[`../specs/PROVIDERS.md`](../specs/PROVIDERS.md)). No skill names a provider or a model
class.

## Prompt text is untrusted

Prompt input stays data. Passing `; rm -rf .` or `$(whoami)` as a request does not
execute anything — the text is sent to the selected agent, and a repository mutation
requires an `implement` request through SOP's tool/harness authorization path. No skill
interprets prompt text as a shell command, an approval, a model class, or a provider.

## When `sop` is not installed

The skills drive the `sop` CLI, so every one of them tells the agent: if `sop` is not
on `PATH`, stop and report it (install it with `./install.sh`), and do **not** answer
the request yourself or mutate the repository in SOP's place. Missing SOP fails closed;
this matters most for `/sop-implement`.

## Safety of the installer

- **No root.** Skills are per-user; the script warns if it is run as root.
- **Only SOP-owned entries.** It links the SOP commands and never deletes or
  overwrites an unrelated file or skill. Reconciliation under `--core`/`--full`
  removes only symlinks that point into this checkout's `skills/` tree.
- **Idempotent.** Re-running reports `ok` for entries already linked.
- **Upgrades preserve the existing set.** A plain re-install keeps an existing full,
  RAG, or optional selection. Switching to the core set is explicit: `--core`.
- **Conflicts are refused, not clobbered.** If a SOP name already exists as a real
  file or directory, the script skips it and tells you; `--force` replaces only a
  SOP-named _symlink_ that points somewhere else.
- **Uninstall removes only what it installed** (symlinks pointing into this
  repository's `skills/`).

If `~/.claude/skills/sop` already exists as a real directory, move it aside before
installing so the `/sop` command can be linked. Claude Code reserves the folder names
`synced` and `anthropic-skills`; the SOP skills do not use them.

## Troubleshooting

| Symptom                                | Cause                                                                                                                                  |
| -------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| A command is missing from the `/` menu | The skill is not installed — run `./install.sh --skills claude`, then `/reload-skills`.                                                |
| The command runs but fails immediately | `sop` is not on `PATH` — run `./install.sh` and check `sop version`.                                                                   |
| Claude uses a SOP skill unprompted     | That is the model-invocable default; set `disable-model-invocation` or a `skillOverrides` entry to stop it (as `/sop-implement` does). |
| "provider cannot IMPLEMENT"            | The selected provider cannot mutate the repository; see [`../specs/AGENT-PROVIDER.md`](../specs/AGENT-PROVIDER.md).                    |

## See also

- [`../specs/PROMPT-EXECUTION.md`](../specs/PROMPT-EXECUTION.md) — the normative behavior of `sop prompt`.
- [`../../skills/sop/SKILL.md`](../../skills/sop/SKILL.md) — the canonical skill contract and capability map.
- [`ZED-SKILLS.md`](ZED-SKILLS.md) — the same commands for Zed.
- [`../reference/CLI.md`](../reference/CLI.md) — the CLI surface, including `sop prompt`.
- [`PLAN-Phase-5.4-Unified-Work-Items.md`](../plans/PLAN-Phase-5.4-Unified-Work-Items.md) — where the skills came from.
