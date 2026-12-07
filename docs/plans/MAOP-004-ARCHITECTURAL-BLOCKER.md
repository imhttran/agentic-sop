# MAOP-004 — Architectural blocker report

Status: **BLOCKED — implementation stopped at the operator-authorized stop
condition.** No production code has been changed. No worktree, evidence, or
lifecycle artifact has been removed.

Baseline: `origin/main` `efff5e1b`, 2026-12-07. Worktree:
`.agent-sdlc/worktrees/maop-004-impl` (branch `maop-004-implementation`).

## 1. Authorization recorded

The operator decisions for MAOP-004 were recorded through the existing SOP
decision mechanism (`sop memory add`, scope `architecture`, source
`operator:maop-004-2026-12-07`). Twelve applicable decisions are recorded:
D2, D7, D2a, D2b, D2c, D2d, D2e, D5, D12, D6, S1, and the MAOP-004
implementation authorization.

## 2. Stop condition

The authorization states:

> If the existing execution path cannot support serial mutating workers without
> introducing a new lifecycle dispatch mechanism, stop and report the
> architectural blocker. Do not expand the scope.

Two hard blockers, plus one dependent gap, meet that condition. Each is
reproduced from merged source.

## 3. B1 — `RootReadOnly` cannot be enforced on a worker's own root

MAOP-004 requires a non-mutating analysis worker to run under enforced
`RootReadOnly`, refusing write tools and repository-mutating shell commands.

That is not possible with the existing abstractions:

- `internal/toolharness/harness.go` hardcodes the **primary** root as
  read-write:
  `roots: []authorizedRoot{{path: canonical, mode: RootReadWrite, primary: true}}`
  (`harness.go` around line 231).
- `RootReadOnly` is honored only for **additional** roots supplied through
  `Config.Roots`, and those must be disjoint from the primary root
  (`harness.go` around lines 232–245).
- The harness even documents the constraint: “the primary (read-write) root is
  unaffected” (`harness.go` around line 805).
- The native agent binds its root to the process working directory:
  `root, err := os.Getwd()` (`internal/ollamaagent/bridge.go`, in both
  `NativeAgentFromEnvWithPolicy` and `NativeAgentFromOMLXEnvWithPolicy`).
- The agent-composition seam carries no root or mode:
  `newAgent func(harness, provider, model, class string)` (`internal/cli/cli.go`).
- `agent.Capability` is a label, not an enforcement boundary; `guardCapability`
  only rejects a provider that cannot *serve* a capability (`internal/cli/drive.go`).

Consequence: a worker cannot be made to refuse writes to its own authorized
root without either adding a primary-root mode to the security-sensitive
harness or introducing a new read-only agent constructor and threading a
per-worker root/mode through the composition root. Neither exists today, and
neither is a “reuse” of an existing abstraction.

## 4. B2 — There is no mutating worker dispatch to isolate

MAOP-004 requires mutating workers to run in dedicated Git worktrees with
declared write scopes. The existing execution path has no mutating worker at all:

- The orchestration path dispatches **analysis only**: `Capability: agent.Plan`
  in `internal/cli/analysis_waves.go` and `internal/cli/orchestrate.go`.
- `sop run` executes the lifecycle **in place** in the primary checkout:
  `internal/cli/drive.go` contains no worktree code (`grep -c 'worktree'
  internal/cli/drive.go` is `0`).
- `internal/parallel` defines `Executor` and `Runner`, but there is **no
  implementation** of `parallel.Executor` and **no production caller** of
  `parallel.New` / `NewGitWorkspaces`.
- `internal/completion` also defines an `Executor`, but it is unwired and uses a
  different signature (`Execute(ctx, task)`, not `Execute(ctx, task, dir)`), so
  it cannot be reused with `parallel.Runner` as-is.

Consequence: “wire dedicated Git workspaces into authorized mutating worker
execution” would require first creating a mutating worker execution path
(selecting a task, running `agent.Implement` against a worktree, validating the
claim, recording the attempt, and preserving evidence) without granting
lifecycle authority. That is a new lifecycle dispatch mechanism, which the stop
clause forbids.

## 5. B3 — D7's per-work-unit archive is inert without B2

The per-work-unit evidence archive identity (D7) is implementable in
`internal/worktreeevidence` in isolation. However, the archive is only exercised
when a worktree is removed, and no production path creates or removes a worker
worktree (B2). Implementing D7 alone would add an unused identity scheme and
would not satisfy any MAOP-004 acceptance criterion.

## 6. Why the feasible remainder is not sufficient

These items are implementable with existing abstractions:

- a `WorkerFactory` so each assignment gets a distinct `agent.Agent`;
- worker-boundary panic recovery and cancellation handling;
- populating the existing schema-8 `worktree`/`evidence` attribution fields;
- an additive per-work-unit archive identity.

Shipping them would still fail the mandatory invariants and acceptance
criteria that define the stage:

- no enforced read-only profile for the worker's own root (B1);
- no worktree, write-scope isolation, or evidence-preserving removal (B2);
- therefore no “two concurrent workers cannot observe or undo each other's
  changes”, and no read-only write-refusal test that proves the boundary.

A partial change would present a security boundary that does not actually
exist. That is worse than stopping, and it would misrepresent MAOP-004 as
implemented.

## 7. What would unblock MAOP-004

The operator would need to authorize one of the following, each a scope
extension that the current authorization does not cover:

1. **Primary-root read-only support (B1).** Add an additive,
   default-preserving primary-root mode to `toolharness` (or an enforced
   read-only agent constructor) with a focused security review, and thread a
   per-worker root/mode through `internal/cli`'s agent factory.
2. **Per-worker workspace binding (B1/B2).** Give the agent composition seam a
   root/workspace parameter so a worker can target a specific worktree or root
   instead of `os.Getwd()`.
3. **An authorized mutating worker executor (B2).** Either implement a
   `parallel.Executor` that runs one mutating unit in a worktree with claim-only
   results and attempt attribution, or explicitly authorize extending `sop run`
   to execute serial lifecycle tasks in worktrees. This must preserve
   `resumeActiveTask`, the single-writer store, and the domain authority.

Until then, MAOP-004 cannot be implemented without violating the mandatory
invariants or expanding scope.

## 8. State preserved

- No production code, routing, JEV, adaptive routing, or Semantic Routing
  Stage 0 change.
- No database migration.
- No worktree removed; `maop-004-impl` and all prior worktrees retained.
- Operator decisions recorded machine-locally (`.agent-sdlc/context/decisions.json`).
- User-owned files in the primary checkout untouched
  (`PLAN-ACP-EXECUTION-LEASE-WIRING.md` modified, `PLAN-SEMANTIC-ROUTING-STAGE-0.md`
  untracked).

## 9. Requested operator action

1. Choose whether to authorize the prerequisites in §7, or to narrow MAOP-004 to
   a scope that the current abstractions can satisfy (which changes its stated
   acceptance criteria and requires a revised plan).
2. Do not treat MAOP-004 as implemented. It is blocked, not complete.
3. MAOP-005 remains unauthorized.
