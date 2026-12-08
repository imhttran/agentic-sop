---
name: sop
description: |-
  Invoke Agentic SOP for ad-hoc, governed work.
  Use for: "review this", "plan this", "why is this failing", "design tests for this",
  "implement this" when an operator wants SOP's deterministic routing, provider
  validation, capability guard, and artifacts applied to a request.

  This skill is a thin client of the `sop` CLI. It MUST NOT reproduce SOP policy:
  it never chooses a model class, a provider, or an approval outcome, and it never
  edits the repository itself.
disable-model-invocation: false
---

# SOP Skill

A thin entry point that lets an AI agent or assistant environment route work
through Agentic SOP.

```text
Agent / Assistant
       ↓
     Skill            (this file: pick a capability, call `sop prompt`)
       ↓
   `sop` CLI
       ↓
    WorkItem          (task | prompt)
       ↓
   SOP policies       (capability guard, JEV evidence, deterministic routing,
                       model resolution, provider validation, governed lifecycle)
```

The skill **calls SOP**. It does not reimplement routing, approval, provider
selection, or the lifecycle. SOP remains the sole authority.

## Slash commands

A **core** install (the default) exposes these 11 commands:

```text
/sop <request>            general entry point (this skill)
/sop-implement <request>  capability: implement (governed, mutating)
/sop-end-to-end <plan>    execute a project plan through `sop run`
/sop-historicalize <plan> historicalize a completed or disposed plan
                          (`sop plan historicalize`)
/sop-continue <plan>      continue an already-active plan: reconcile the source
                          plan, compiled plan, and persisted SOP state before
                          continuing (`sop continue --check`, then `sop run`)
/sop-next-action [plan]   determine the single highest-priority safe next action:
                          read-only status, authorized plan preparation, and
                          governed execution (`sop status`, `sop continue --check`,
                          `sop run`)
/sop-publish <plan>       complete an authorized merge and publish: verify the
                          published target, historicalize eligible plans through
                          SOP, and remove only fully-merged clean worktrees and
                          branches
/sop-cleanup <path>       inspect, classify, and PROPOSE worktree cleanup;
                          read-only by default (`sop status`)
/sop-ci-fix <request>     repair a deterministic push failure: formatting drift,
                          or a documentation link that breaks only in the merge
                          with the base branch; ambiguous results stop for a human
                          (merge conflicts belong to /sop-fix-conflicts)
/sop-fix-conflicts <path?>
                          resolve an in-progress merge conflict only when both
                          sides' intent can be kept; otherwise stop and report
                          the decision the operator must make
/codex-review-triage [PR]
                          triage Codex review findings on a pull request:
                          fetch unresolved findings, fix in-scope ones, and log
                          the rest in docs/plans/BACKLOG.md; never merges or
                          publishes
```

A **full** install (`--full`) additionally exposes the single-capability aliases.
They are convenience wrappers, not extra capability:

```text
/sop-prompt <request>     no capability: the CLI's read-only default applies
/sop-plan <request>       capability: plan
/sop-review <request>     capability: review
/sop-diagnose <request>   capability: diagnose_failure
/sop-test <request>       capability: design_tests
```

A full install also adds the optional RAG group and the individually installable
commands:

```text
/sop-rag-integrate <request>
                          RAG: assess whether a project needs retrieval
                          augmentation and produce a scoped integration plan —
                          or recommend NO-RAG (capability: plan, read-only)
/rag-schema <request>     RAG: inspect a pgvector schema and plan a safe,
                          operator-controlled embedding-dimension change
                          (capability: plan, read-only)
/rag-test <request>       RAG: design unit/race/integration/end-to-end and
                          dimension-mismatch tests (capability: design_tests)
/rag-ingest <request>     RAG: design a safe ingestion pipeline — chunking,
                          concurrency, retries, transactional replacement
                          (capability: plan, read-only)
/decision-ab [request]    run the frozen served-model decision A/B benchmark:
                          discover the served ids, run the smoke split, then
                          the held-out split; report quality, consequential
                          errors, and latency without changing a default
/mcp-live-validation <issue>
                          provider-neutral: prepare, deploy, and independently
                          validate an MCP fix end to end; local tests are not
                          independent validation and the skill never claims
                          another agent's results
/sop-browser-test [--mobile] [--approvals] [--audit] [--update]
                          run, audit coverage of, and maintain a project's
                          persistent Playwright tests (mobile, approvals, gaps)
/sop-security-scan <request>
                          run a report-only Go/Rust/mixed security scan through
                          SOP: detect content, select adapters, triage findings,
                          and report sanitized evidence (`sop security scan`)
```

In a core install, use `/sop` and state the capability the operator wants. Do not
upgrade it: a review stays `review`, and test design stays `design_tests`, never
`implement`. The capability map below is authoritative.

Explicit `/sop end-end` or `/sop end-to-end` execution requests use the
`sop-end-to-end` skill and `sop run`; do not turn them into an ad-hoc prompt.
That skill performs lightweight preflight and reports SOP's authoritative state.
Read-only requests to review or plan end-to-end behavior still use `sop prompt`.

Explicit `/sop-continue` requests use the `sop-continue` skill. That skill never
reimplements SOP: it reconciles the active plan through `sop continue --check`
(read-only) and continues through `sop run` only when reconciliation authorizes it.

Explicit `/sop-browser-test` requests run, audit the coverage of, and maintain a
project's persistent Playwright suite, and verify SOP's state for state-changing flows.
That skill fixes no capability and never replaces SOP's validation, review, or approval
authority.

Explicit `/sop-publish` requests complete an already-authorized merge and publish:
they verify the published target contains the intended commits, close eligible plans
through `sop plan historicalize`, preserve lifecycle evidence, and remove only
fully-merged clean worktrees and local branches. That skill never infers completion
from a merge, never marks a plan superseded, and never force-removes or rewrites.

Explicit `/sop-fix-conflicts` requests resolve an in-progress merge: they read both
sides of every conflict, keep both intents when the resolution is mechanical, verify
the merged result, and complete the merge locally. The skill stops with the markers
intact when a conflict needs a product, security, or policy decision, and it never

Explicit `/sop-ci-fix` requests repair only two deterministic push failures: formatting
drift, and a documentation link whose target moved in the base branch. It reproduces
the failure with `sop validate` and the repository's own check scripts, makes the
smallest change, re-runs the same gate, and stops for a human on anything ambiguous.
It never weakens a check, never bypasses the local gate, and never publishes. Merge
conflicts are not its work: `/sop-fix-conflicts` owns them.
publishes or rewrites history.

Explicit `/codex-review-triage` requests read Codex review findings from a GitHub
pull request, verify them, fix the in-scope ones, and record deferred findings in the
repository backlog. That skill never treats a finding as authority, never merges, and
never publishes; the repository's approval policy owns the commit and push.

Explicit `/decision-ab` requests run the frozen served-model decision benchmark. The
skill discovers the endpoint's model ids, runs the 12-case smoke split, then the
36-case held-out split only after the smoke run is complete, and reports first-pass
correctness, consequential BLOCK/NEEDS_HUMAN disagreements, and latency. It never
substitutes a model, changes a model default, or decides the replacement; a model
that is advertised but fails to load is reported as a model load failure, not as a
quality result.

The `rag-*` aliases are RAG-domain skills: they fix the read-only `plan` or
`design_tests` capability and add a pgvector/RAG checklist (schema inspection, a test
matrix, ingestion safety). They never mutate the repository; applying a change goes
through `/sop-implement`, and a database change is an operator action.

`/sop-rag-integrate` is the RAG-integration advisor: it fixes the read-only `plan`
capability and adds a workflow (discover, decide RAG versus NO-RAG, choose stack-native
libraries, produce a scoped plan, verify) while delegating the governed apply, verify,
and publish steps to `/sop-implement`, `sop run`, and `/sop-publish`. It never edits the
target repository and never forces RAG when the existing search is sufficient.

The capability aliases call the command below; the end-to-end entry delegates to
`sop run`. None carries routing, provider, or lifecycle policy. Install the core set
with `./install.sh --skills zed` (Zed) or `./install.sh --skills claude` (Claude
Code), add `--full` for the capability aliases (or `--rag`/`--with <skill>` for the
optional groups), or use `./install.sh --all` for every supported agent plus the
Claude Code plugin (`.\install.ps1 -Skills zed` on Windows; see the project README).
`/sop-implement` is hidden from the agent's autonomous catalog because repository
mutation is an explicit operator choice.

## The one command

```bash
sop prompt --capability <capability> "<prompt>"
```

- `--capability` is **required intent**, chosen by you from the operator's request.
  The default is `plan` (read-only), so a bare prompt is never treated as an
  implementation request.
- `--file <path>` reads the prompt from a file instead of the positional argument.
- `--json` prints a machine-readable result document (see below).
- `--model-class small|medium|large` is an **operator-level override** that only the
  operator should set; do not set it to "help" the model.

Never pass prompt text as a shell command. Prompt content is data: it is passed to
the selected agent, never interpreted as a command, a lifecycle transition, a model
class, or configuration.

## Capability map

Choose the capability that matches what the operator asked for. **Do not upgrade it.**
If the operator asked for a review, use `review` — never `implement`.

| Capability         | Use for                                                           | Mutates? |
| ------------------ | ----------------------------------------------------------------- | -------- |
| `plan`             | architecture/implementation planning, design analysis, approaches | no       |
| `review`           | code, architecture, security, or design review                    | no       |
| `diagnose_failure` | build/test/lint/runtime/provider/CI failures                      | no       |
| `design_tests`     | test plans, cases, acceptance coverage, edge-case analysis        | no       |
| `implement`        | an explicit request to change the repository                      | **yes**  |

Examples: `review.md`, `plan.md`, `diagnose.md`, `implement.md` in `examples/`.

## Read-only vs. mutating

The four read-only capabilities run one bounded model call. They never modify the
repository, and they can run on a text-only provider.

`implement` runs SOP's **governed implementation lifecycle** — planning,
implementation, deterministic validation, review, quality gate, bounded fix, and the
human approval boundary — exactly as a planned task does. It cannot run on a
provider that does not declare `IMPLEMENT`; SOP fails clearly rather than
reinterpreting the request.

## Output

- Human output goes to stdout (the model's result for a read-only prompt).
- `--json` prints a result document with no secrets and no hidden reasoning. When your
  environment can parse JSON, prefer `--json` and relay the fields to the operator:

```json
{
  "version": 1,
  "work_item_id": "prompt-20260930-120000",
  "kind": "prompt",
  "capability": "review",
  "status": "completed",
  "routing": {
    "class": "medium",
    "provider": "mlx",
    "model": "<the model SOP resolved>"
  },
  "report_path": ".agent-sdlc/runs/prompts/prompt-20260930-120000",
  "result_path": ".agent-sdlc/runs/prompts/prompt-20260930-120000/result.md",
  "result": "<model response>"
}
```

Every prompt run is recorded under `.agent-sdlc/runs/prompts/<run-id>/`
(`prompt.md` and `metadata.json`; a read-only prompt also writes `result.md`, and
`routing.json` is written when routing applies; an `implement` prompt also writes the
standard run artifacts). Inspect one later with `sop report prompts/<run-id>`.

## What the skill must not do

- Do not call a provider directly (`ollama`, `mlx`, `llama.cpp`, OpenRouter, …).
  SOP resolves the provider and model.
- Do not choose a model class, a provider, or an approval outcome.
- Do not edit the repository directly (no shell/editor/git mutation) to satisfy an
  `implement` request — call `sop prompt --capability implement`.
- Do not retry indefinitely, suppress SOP failures, or reinterpret a failed result
  as success. Return SOP's result to the operator.
- Do not add routing, lifecycle, or approval logic to the skill.
- If `sop` is not on PATH, STOP and tell the operator to install the SOP CLI (see the
  project README / `./install.sh`). Never answer the request yourself or mutate the
  repository in SOP's place.

## Failure behavior

`sop prompt` exits non-zero and reports an actionable error when the capability is
unsupported by the selected provider, the selected model cannot be validated, or the
lifecycle does not pass. Surface that error; do not work around it.

When reporting BLOCK/BLOCKED, FAIL, or an execution error, include a clickable
Markdown link to the latest relevant `sop-run.log` from the invocation's project
(normally `.run/sop-run.log`). Confirm the log belongs to the reported run; do
not present an older run's error as current. Link the error line when available,
using an absolute local path, for example `[sop-run.log](/absolute/project/.run/sop-run.log:173)`.
Include the exact outcome and a short, safe error excerpt. If no matching log
exists, say `sop-run.log: UNAVAILABLE` and link the applicable existing run/report
artifact instead; never invent a log or use another project's log. Apply this
reporting rule to delegated SOP commands and capability aliases as well.

## Background work and notifications

Whenever starting background work, confirm whether notifications are active. If
notifications are unavailable, explicitly say so and offer a scheduled status check.
If notification status cannot be verified, report it as unverified. Do not claim a
status check is scheduled until scheduling succeeds.

Check with `sop notify status` (or the `sop_work_status` notification evidence).
Configuration alone is not verification: only an observed, confirmed delivery
reports `active`.
