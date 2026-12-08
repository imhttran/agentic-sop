# The Claude Code plugin

Agentic SOP ships a native Claude Code plugin. It is a thin adapter over the same
canonical skill tree the rest of SOP uses: capability aliases call
`sop prompt`, and `/sop:sop-end-to-end` delegates to `sop run`. SOP owns routing, provider
validation, the lifecycle, and approval.

The plugin is packaged at [`integrations/claude/`](../../integrations/claude), and the
repository is a marketplace that lists it
([`.claude-plugin/marketplace.json`](../../.claude-plugin/marketplace.json)).

## Install

Claude Code installs plugins from inside Claude Code, so `./install.sh --plugin claude`
prepares and validates the package and prints these steps rather than writing into your
Claude settings. Pick one:

**Load it for one session** (no change to your settings):

```bash
claude --plugin-dir <path-to-checkout>/integrations/claude
```

**Register this checkout as a marketplace**, then install the plugin:

```bash
claude plugin marketplace add <path-to-checkout>
claude plugin install sop@agentic-sop
```

**The same two steps from inside a session:**

```text
/plugin marketplace add <path-to-checkout>
/plugin install sop@agentic-sop
```

Check what loaded:

```bash
claude plugin list
claude plugin details sop     # Component inventory: Skills (24)
```

Remove it again with `claude plugin uninstall sop` (and
`claude plugin marketplace remove agentic-sop` to drop the marketplace).

> The marketplace and plugin namespaces reserved for Anthropic (`claude-plugins-official`
> and `anthropic-skills`) are not used here. Publishing to Anthropic's directory is out
> of scope for this phase; the local package and marketplace are proven instead.

## The commands

Claude Code namespaces every plugin component under the plugin name, so the plugin named
`sop` exposes these. The plugin packages the **full** set (24 commands), so it stays a
full install even though a fresh skills-only install defaults to the core set.

| Command in Claude Code     | Tier     | Capability               | Mutates?         | Use for                                                     |
| -------------------------- | -------- | ------------------------ | ---------------- | ----------------------------------------------------------- |
| `/sop:sop`                 | core     | _general entry_          | no               | route a read-only request to the right capability           |
| `/sop:sop-implement`       | core     | `implement`              | **yes**          | an explicit request to change the repository                |
| `/sop:sop-end-to-end`      | core     | _project execution_      | **yes**          | execute/resume a plan with `sop run`                        |
| `/sop:sop-continue`        | core     | _plan continuation_      | **yes**          | continue an active plan: reconcile first, then `sop run`    |
| `/sop:sop-next-action`     | core     | _next safe action_       | **yes**          | report the next safe action (read-only by default)          |
| `/sop:sop-publish`         | core     | _merge completion_       | **yes**          | complete an authorized merge/publish and clean up safely    |
| `/sop:sop-historicalize`   | core     | _plan disposition_       | **yes**          | historicalize a completed or disposed plan                  |
| `/sop:sop-cleanup`         | core     | _worktree cleanup_       | no               | inspect and propose worktree cleanup                        |
| `/sop:sop-ci-fix`          | core     | _deterministic repair_   | no               | repair formatting drift and moved doc links                 |
| `/sop:sop-fix-conflicts`   | core     | _merge conflicts_        | **yes**          | resolve an in-progress merge conflict when decidable        |
| `/sop:codex-review-triage` | core     | _Codex review triage_    | **working tree** | fix in-scope Codex findings or log them to the backlog      |
| `/sop:sop-prompt`          | full     | _CLI default_            | no               | an ad-hoc request with no capability chosen                 |
| `/sop:sop-plan`            | full     | `plan`                   | no               | plans, designs, approaches, comparisons                     |
| `/sop:sop-review`          | full     | `review`                 | no               | code, architecture, security, design review                 |
| `/sop:sop-diagnose`        | full     | `diagnose_failure`       | no               | build, test, lint, runtime, provider, CI failures           |
| `/sop:sop-test`            | full     | `design_tests`           | no               | test plans, cases, acceptance coverage, edge cases          |
| `/sop:sop-rag-integrate`   | rag      | `plan`                   | no               | assess a project's RAG suitability and plan its integration |
| `/sop:rag-schema`          | rag      | `plan`                   | no               | pgvector schema inspection and a safe dimension change      |
| `/sop:rag-test`            | rag      | `design_tests`           | no               | RAG unit/race/integration/end-to-end test matrix            |
| `/sop:rag-ingest`          | rag      | `plan`                   | no               | design a safe RAG ingestion pipeline                        |
| `/sop:decision-ab`         | optional | _served-model benchmark_ | no               | compare served-model decision quality and latency           |
| `/sop:mcp-live-validation` | optional | _MCP candidate workflow_ | **candidate**    | prepare, deploy, and independently validate an MCP fix      |
| `/sop:sop-browser-test`    | optional | _browser suite_          | no               | run, audit, and maintain the project's Playwright tests     |
| `/sop:sop-security-scan`   | optional | _security evidence_      | no               | report-only Go/Rust/mixed security scan and triage          |

The same names also work unprefixed — `/sop-review`, `/sop-plan`, … — when no other
skill claims them, which is Claude Code's own behaviour for plugin skills. If you install
the skills _and_ the plugin, both installation routes expose the same SOP delegation.

`/sop:sop-implement` runs the ad-hoc governed implementation lifecycle;
`/sop:sop-end-to-end` delegates project execution to `sop run`;
`/sop:sop-continue` reconciles an active plan through `sop continue --check` and
continues it through `sop run`. All three skills set
`disable-model-invocation: true`, the official metadata that hides them from Claude's
autonomous catalog — repository execution is always an explicit operator choice.

## Where the plugin's content comes from

```text
skills/sop-review/SKILL.md                    ← the single source of truth
        │  scripts/packaging/build-claude-plugin.sh     (a verbatim mirror)
        ▼
integrations/claude/skills/sop-review/SKILL.md
```

[`skills/`](../../skills) remains the only place an SOP command is defined. The plugin's
skill files are a **generated mirror**, so the two can never diverge by hand:

```bash
scripts/packaging/build-claude-plugin.sh          # regenerate the mirror
scripts/packaging/build-claude-plugin.sh --check  # fail if it has drifted (also in `make check`)
```

Only `integrations/claude/skills/` and `integrations/claude/README.md` are generated;
`integrations/claude/.claude-plugin/plugin.json` is hand-written metadata. The
validator in [`internal/dist`](../../internal/dist) asserts the mirror is current, the
manifest and marketplace parse, the commands map to their canonical SOP delegation, and
that no packaged file contains provider access, policy settings, model names, or
direct-mutation instructions.

Because the mirror is the canonical text, its skill bodies describe the _skill_
installer (`./install.sh --skills claude`). As a plugin user you already have the
commands; the full contract is
[`skills/sop/SKILL.md`](../../skills/sop/SKILL.md).

## Safety

- **Thin by construction.** The plugin calls `sop prompt` or `sop run`. It
  contains no SMALL/MEDIUM/LARGE policy, no provider or model selection, no JEV or
  approval policy, no lifecycle transitions, and no escalation or recovery rules.
- **No direct access.** No packaged file invokes `ollama`, `llama.cpp`, MLX, OpenRouter,
  or any other provider, and none names a model.
- **Fails closed.** If `sop` is not on `PATH`, every command stops and tells the operator
  to install the SOP CLI; none of them performs the work itself.
- **Prompt text stays data.** What follows the command name is passed to SOP as one
  argument; it is never interpreted as a shell command, a model class, or configuration.
- **Project isolation.** Commands run SOP in the project Claude Code is open on,
  so each project's `.agent-sdlc/` state stays its own.

## Validating

The authoritative check is Claude Code's own validator:

```bash
claude plugin validate --strict integrations/claude
claude plugin validate .            # the marketplace, and the plugin it lists
```

`./install.sh --plugin claude` (and `.\install.ps1 -Plugin claude` on Windows) runs the
strict validation for you when the `claude` CLI is available. That validator is Claude
Code's own command: like any `claude` invocation it may keep its own cache and settings
backup under your home. The installer itself writes nothing into Claude's configuration —
it does not register a marketplace, enable a plugin, or edit a settings file.

Local packaging is proven here; submitting to Anthropic's directory is a later step.
