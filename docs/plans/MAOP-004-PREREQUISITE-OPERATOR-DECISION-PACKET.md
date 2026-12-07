# MAOP-004 prerequisite operator decision packet

Status: **decision packet. No decision is approved here. No production
implementation is authorized.** This packet asks for the decisions the four
MAOP-004 prerequisite stages need.

Baseline: `origin/main` `f40cdbd8`, 2026-12-07.

Companion plan:
[`PLAN-MAOP-004-ARCHITECTURAL-PREREQUISITES.md`](PLAN-MAOP-004-ARCHITECTURAL-PREREQUISITES.md).

Previously recorded decisions (D2, D7, D2a–D2e, D5, D12, D6, S1) remain in force
and are not reopened.

## Decision register

No value is recorded until the operator signs. "Recommended" is a proposal.

| ID | Decision | Recommended value | Stage | Status |
| --- | --- | --- | --- | --- |
| PA1 | Primary-root read-only API | Additive `Config.PrimaryRootMode` plus an error-returning `NewChecked`; `""` preserves read-write | 004A | Outstanding |
| PA1a | Enforcement scope | Cover file tools, shell, git mutations, `.git/`, snapshots/restore, additional roots, and sandbox | 004A | Outstanding |
| PA1b | Fail-closed behavior | Invalid or unprovable read-only is a construction error; never a silent read-write harness | 004A | Outstanding |
| PA2 | Worker composition | `AgentFactory` seam + `NewCoordinatorWithFactory`; `NewCoordinator(a)` stays a fixed-agent adapter; per-worker root/mode via an additive `newWorkerAgent` seam; `FailurePanic` | 004B | Outstanding |
| PA2a | Analysis workspace | Each concurrent analysis worker gets a **distinct read-only worktree** via a `WorkspaceProvider` reusing `parallel.GitWorkspaces`; not the shared primary root | 004B | Outstanding |
| S2 | Architecture §6 text | Amend “shared root under `RootReadOnly`” for non-mutating analysis to a distinct per-worker read-only workspace | 004B | Outstanding |
| PA3 | Mutating executor | Implement `parallel.Executor` and call it serially from the existing driver; do not use `parallel.Runner` as a scheduler; driver keeps lifecycle/lease/store authority | 004C | Outstanding |
| PA4 | Evidence identity | Per-work-unit archive identity with legacy per-plan fallback; populate schema 8 attribution; separate non-authoritative evidence-error signal | 004D | Outstanding |
| PS1 | Delivery model | Four separate implementation PRs, one per stage, independently verifiable | All | Confirm |
| PS2 | Security review | A written security review is required for 004A and a boundary review for 004B/004C/004D | All | Confirm |

## PA1 — Primary-root read-only API

Recommended: add `Config.PrimaryRootMode RootMode` (additive) and a new
`toolharness.NewChecked(root, cfg, auditor) (*Harness, error)`.

- `""` and `RootReadWrite` keep today's read-write primary root exactly.
- `RootReadOnly` creates a read-only primary root.
- Any other value, or a read-only request whose enforcement cannot be proven,
  returns an error.

`toolharness.New` keeps its signature. It must never silently downgrade a
read-only request; if a caller passes `PrimaryRootMode: RootReadOnly` to `New`,
that is an error condition surfaced by `Config.Validate`.

Rationale: `harness.go` currently hardcodes
`{path: canonical, mode: RootReadWrite, primary: true}`. `RootReadOnly` is only
reachable for additional disjoint roots, so a worker cannot be made to refuse
writes to its own root. An additive option is the smallest change that preserves
every existing caller.

## PA1a — Enforcement scope

Recommended: cover every mutation path in one place, including:

- file mutation tools (`internal/toolharness/files.go`);
- `run_command` repository-mutating shell commands;
- git working-tree mutations (history-changing commands stay prohibited);
- writes under `.git/`;
- snapshot/restore and fingerprint paths;
- additional roots (read-only unless explicitly disjoint and read-write);
- sandboxed execution (must not bypass the mode).

Rationale: a read-only profile that covers only the file tools is a false
boundary. The security review must enumerate each path and prove refusal.

## PA1b — Fail-closed behavior

Recommended: an explicit read-only configuration that cannot be established is a
**construction error**. It is never downgraded to read-write, and a mutation
attempt under a valid read-only root returns the existing `errReadOnlyRoot`
refusal. No partial write is possible.

## PA2 — Worker composition and workspace binding

Recommended:

- Add `orchestration.AgentFactory` (`New(ctx, unit) (agent.Agent, error)`) and
  `NewCoordinatorWithFactory`.
- Keep `NewCoordinator(a agent.Agent)` as a compatibility adapter wrapping a
  fixed agent, so existing callers and tests are unchanged.
- Add a stable `FailurePanic` code.
- Add an additive `internal/cli` `newWorkerAgent(harness, provider, model, class,
  root, mode)` seam; when `root == ""` it falls back to the existing `newAgent`.
- In `runOne`, derive a per-worker cancellation context and a panic boundary that
  records `FailurePanic` without discarding sibling outcomes.
- In `analysis_waves.go`, build a factory that returns a fresh read-only agent per
  assignment, bound to that unit's distinct workspace (see PA2a).

Rationale: `Coordinator.agent` is one shared `agent.Agent`; `runParallel` already
runs non-mutating assignments concurrently through it. A factory is the smallest
seam that gives each worker its own agent/harness/undo registry and root.

## PA2a — Analysis workspace (distinct working directories)

The parent MAOP-004 acceptance criterion is literal: two concurrent units never
share a working directory. A read-only profile on the shared primary root still
leaves them sharing that directory, and the PRD requires each worker to have “its
own authorized root”.

Recommended: a `WorkspaceProvider` seam that provisions a **distinct read-only
worktree** per concurrent analysis unit, reusing `parallel.NewGitWorkspaces`.
Apply the 004A read-only primary mode to that worktree. Removal is
evidence-preserving (004D). A worker that never opens a working directory (a
text-only provider) has no directory to share and needs no worktree.

This conflicts with architecture §6, which lists non-mutating analysis as a
“shared root under `RootReadOnly`”. Amend the architecture text (S2) rather than
weaken the acceptance criterion.

## PA3 — Serial mutating worker executor

Recommended: implement the existing `internal/parallel.Executor` contract for one
mutating task in a supplied worktree, and call it serially from the existing
driver. Do **not** use `internal/parallel.Runner` as a scheduler.

- The driver provisions via `parallel.GitWorkspaces`, invokes the executor once,
  removes with evidence preservation, and records the attempt/outcome.
- The executor returns a claim/error and performs no transition.
- The driver keeps lifecycle authority, the lease, the single-writer store,
  budgets, and verification gates.
- Mutating execution stays serial; no multi-active resume, durable dispatch
  binding, patch application, merge, or publication.

Rationale: `internal/parallel.Executor` has no implementation and
`parallel.New` no production caller. Implementing the contract reuses
`GitWorkspaces` and keeps the driver (not a second authority) in control.
Extending `drive.go` directly would duplicate workspace logic and increase
regression risk.

## PA4 — Evidence identity and attribution

Recommended:

- Add a per-work-unit identity source (e.g. `work_unit_id` in the worktree's
  `plan.meta.json`, or a dedicated marker). `archiveIdentity` prefers it, then
  falls back to the legacy `plan_id`, then the directory name.
- Keep `Preserve`/`Verify` matching; legacy per-plan archives remain readable and
  are never overwritten.
- Populate schema 8 `worktree` and `evidence` attribution via `AppendAttempt`.
- Add a separate, non-authoritative evidence-error signal so preservation failure
  is reported without rewriting the authoritative task outcome.

Rationale: the current `archiveIdentity` is per-plan, which collides on multiple
worktree removals for one plan. A per-work-unit identity avoids the collision and
preserves legacy readability. No migration is needed.

## S2 — Architecture §6 amendment

Recommended: amend architecture §6's non-mutating row from “shared root under
`RootReadOnly`” to “distinct per-worker read-only workspace (worktree)”, matching
the parent plan/PRD criterion. Behavior-neutral text change; requires approval
because it is a governing-architecture document.

## PS1 — Delivery model

Recommended: four separate implementation PRs (004A, 004B, 004C, 004D), each with
its own focused tests and authorization. 004A must merge before 004B; 004C
depends on 004A and 004B; 004D depends on 004C. Do not combine stages in one PR.

## PS2 — Security review

Recommended: require a written security review for 004A (the read-only boundary)
and a boundary/lifecycle review for 004B–004D. The review enumerates every
mutation path and confirms fail-closed behavior.

## Authorization boundary

Recording PA1–PA4, PA2a, S2, PS1, and PS2 authorizes **design and planning
only**. It does
not authorize any production implementation. Each stage additionally requires its
own implementation authorization naming the isolated worktree and the stage's
acceptance criteria.

It does not authorize: concurrent mutating execution, multi-active resume, a
durable dispatch binding, patch application, merge, or publication; any routing,
`adaptiveroute`, JEV, or Semantic Routing Stage 0 change; any database migration;
MAOP-005 or later.

## What the operator must provide

1. Record PA1, PA1a, PA1b, PA2, PA2a, PA3, PA4, S2, PS1, PS2, or state
   alternatives.
2. Authorize 004A implementation separately (first).
3. Authorize 004B, 004C, and 004D after their dependencies merge, each
   separately.

MAOP-004 remains blocked until the original acceptance criteria are satisfied.
MAOP-005 remains unauthorized.
