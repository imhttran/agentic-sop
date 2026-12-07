# MAOP-001 — Implementation readiness assessment

Status: **pre-authorization assessment; MAOP-001 is now authorized for implementation only.** See
[`MAOP-001-OPERATOR-AUTHORIZATION-RECORD.md`](MAOP-001-OPERATOR-AUTHORIZATION-RECORD.md).
This report remains the read-only readiness evidence; it does not authorize any
later MAO stage.

**Authorization update (2026-12-07).** The operator authorized MAOP-001 only. The
implementation baseline is refreshed to `origin/main` `7dcc544b`, and the
November 25 PRD, plan and architecture revisions are carried into the
implementation branch. MAOP-002–MAOP-005, D1, D2, D5–D10, D12 and D13 remain
unauthorized or unresolved.

Sources:

- Requirements: `docs/requirements/PRD-MULTI-AGENT-ORCHESTRATION.md`
  (November 23 inventory, with the uncommitted November 25 EGM corrections in the
  working tree).
- Plan: `docs/plans/PLAN-MULTI-AGENT-ORCHESTRATION.md` (same uncommitted
  corrections).
- Architecture: `docs/architecture/multi-agent-orchestration.md` (same
  uncommitted corrections).
- Source: `origin/main` = `7dcc544b` (refreshed 2026-12-07); local `HEAD` =
  `a89e5fbb`; plan baseline = `2462bdc1` (2026-11-23).

Important source fact: **no code in the MAO-relevant paths changed between
`2462bdc1` and `origin/main`.** A path-scoped diff is empty for
`internal/orchestration`, `internal/parallel`, `internal/scheduler`,
`internal/executionlease`, `internal/store`, `internal/runtrace`, `internal/perf`,
`internal/orchadopt`, `internal/cli/orchestrate.go`, `internal/cli/drive.go`,
`internal/cli/run.go`, `internal/cli/status.go`, `internal/domain/task.go`,
`internal/toolharness` and `internal/config`. The November 23 inventory therefore
still describes current code; the docs are ahead of `main`, the code is not.

The three MAO documents are **modified but uncommitted** relative to
`origin/main` (`git diff --stat`: 3 files, 229 insertions, 92 deletions). This
assessment uses the local latest versions because they contain the November 25
EGM corrections (D11–D13, F2–F7). Whether those edits must be committed before
implementation is an authorization/governance question in §8.

## 1. MAOP-001 scope (from the plan)

Make `sop orchestrate` participate in the same exclusion, evidence and accounting
boundaries as `sop run`, without enabling new concurrency:

- acquire and release the project execution lease (new `KindOrchestrate`);
- attach per-call token-usage accounting;
- create a durable run directory and write `trace.json`;
- keep effective concurrency at 1 and print an explicit "analysis only, N=1" note;
- surface collector truncation as an explicit trace flag;
- document the analysis-only limit.

Out of scope for MAOP-001: `NextBatch`, multi-unit selection, attempt-attribution
columns, per-worker isolation, operator graph view, patch integration,
per-endpoint capacity, benefit measurement, dynamic expansion, and any change to
the deterministic model-class router or JEV.

## 2. Verified current baseline

`internal/cli/orchestrate.go` (`runOrchestrate`):

- refuses unless `orchestration.enabled` is true (default false);
- loads one task file, builds one `DecompositionCandidate` with `agent.Plan` and
  an empty deny-all `Scope`, and runs `orchestration.Orchestrate`;
- builds **one** `agent.Agent` and shares it across the coordinator's workers;
- passes `context.Background()`: no `perf.WithUsage`, so a configured
  `SOP_AGENT_MAX_TOTAL_TOKENS` fails closed in `perf.CheckTokenBudget`;
- acquires no execution lease and creates no `run.Run`/`trace.json`;
- prints assignment IDs, capability, class, claim status and integration summary,
  but no "analysis only" note;
- does not redact worker-supplied text at this print boundary (the print surface is
  currently narrow: assignment ID, capability, class, status, failure code).

Reusable primitives that already exist:

| Primitive                                                                   | Evidence                                                                               | State                                                                          |
| --------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| Execution lease, one owner, modes off/advisory/required, stale release      | `internal/executionlease/lease.go`; `internal/cli/execution_lease.go`                  | Exists; callers are `sop run` and `sop resume`, not `sop orchestrate`          |
| `BusyError` / actionable refusal                                            | `internal/executionlease/lease.go`; `internal/cli/execution_lease.go`                  | Exists                                                                         |
| Usage context and token budget                                              | `internal/perf/usage.go` (`WithUsage`), `internal/perf/budget.go` (`CheckTokenBudget`) | Exists; `sop run` gets it through `beginActivity` (`internal/cli/activity.go`) |
| Run directory and state                                                     | `internal/run/run.go` (`New`, `Open`, `SetStageOnExisting`)                            | Exists; `sop orchestrate` does not use it                                      |
| Structured trace                                                            | `internal/runtrace` (`Build`, `Write`, `Collector`, `WithCollector`)                   | Exists; only `internal/cli/trace.go` writes it on the `sop run` path           |
| Redaction                                                                   | `internal/redact`; trace sanitizer                                                     | Exists                                                                         |
| Default-off switch                                                          | `internal/config/config.go` `Orchestration.Enabled`                                    | Exists and false by default                                                    |
| Opt-in analysis-only orchestration                                          | `internal/orchestration/orchestrate.go`; `internal/cli/orchestrate.go`                 | Exists; one candidate, one agent, empty scope                                  |
| Lifecycle authority / dependency / ownership / conflict / claim integration | `internal/domain`, `internal/orchestration`                                            | Exists; tests pass                                                             |

Focused verification: `go test ./internal/orchadopt/... ./internal/orchestration/...
./internal/scheduler/... ./internal/executionlease/...` passes.

## 3. November 23 capability inventory reconciliation

Legend: **Verified** = still true against current source; **Corrected** = the
inventory is incomplete or the plan's wording overstates the code; **Missing** =
the plan lists it as missing and it is still missing.

| Inventory row                                  | November 23 status     | Current verification                                                                                                                                | Delta                                                                                                                                                                                                 |
| ---------------------------------------------- | ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Single lifecycle authority                     | EXISTS                 | `internal/domain/task.go`; `internal/orchestration/lifecycle_guard_test.go`                                                                         | Verified unchanged.                                                                                                                                                                                   |
| Dependency resolution and cycle rejection      | EXISTS                 | `Task.ResolveDependencies`; `taskbuilder.ValidateDAG`; `scheduler.Next`; `parallel.Select`                                                          | **Corrected:** `scheduler.HasRunnable` duplicates the Tier-1 predicate (`internal/scheduler/scheduler.go` L318–337). The "one shared predicate" is not true yet; MAOP-002 must include `HasRunnable`. |
| Provider-neutral worker contract               | EXISTS                 | `internal/orchestration/assignment.go` (`WorkAssignment`, `WorkResult`, `Scope`, `ValidateAssignment`, `Role`)                                      | Verified unchanged.                                                                                                                                                                                   |
| Deterministic decomposition and budgets        | EXISTS                 | `internal/orchestration/decompose.go`, `budget.go`                                                                                                  | Verified unchanged.                                                                                                                                                                                   |
| Write ownership and conflict detection         | EXISTS                 | `internal/orchestration/ownership.go`, `conflict.go` (`AdmitWriteOwnership`, `DetectConflicts`)                                                     | Verified unchanged.                                                                                                                                                                                   |
| Claim-only integration                         | EXISTS                 | `internal/orchestration/integrate.go` (`Integrate`, `IntegrateAgainst`)                                                                             | Verified unchanged.                                                                                                                                                                                   |
| End-to-end opt-in orchestration                | EXISTS (analysis-only) | `internal/orchestration/orchestrate.go`; `internal/cli/orchestrate.go`                                                                              | Verified; one candidate, one shared agent, no durable evidence.                                                                                                                                       |
| Adoption gate                                  | EXISTS (REJECT)        | `internal/orchadopt`; `sop gate orchestration`; tests assert `Reject`                                                                               | Verified; it remains a safety/cost gate, not a benefit benchmark.                                                                                                                                     |
| Serial dependency-aware graph driver           | EXISTS                 | `internal/cli/drive.go` (`driveGraph`); `internal/scheduler`                                                                                        | Verified; `sop run` is serial.                                                                                                                                                                        |
| Bounded per-task worktree runner               | PARTIAL (unwired)      | `internal/parallel/parallel.go`; no non-test importer (only `internal/e2e/dogfood_test.go`)                                                         | Verified; still unwired.                                                                                                                                                                              |
| Execution lease                                | EXISTS (default off)   | `internal/executionlease`; `internal/cli/drive.go` L83, `internal/cli/run.go` L199                                                                  | Verified; **no `KindOrchestrate`**, and `sop orchestrate` does not call the helper.                                                                                                                   |
| Durable run and trace                          | PARTIAL                | `internal/run`; `internal/runtrace`; only `internal/cli/trace.go` writes a trace, on the `sop run` path                                             | Verified; orchestration producers still have no production caller.                                                                                                                                    |
| Per-worker usage accounting on the opt-in path | MISSING                | `internal/cli/orchestrate.go` passes `context.Background()`; `perf.CheckTokenBudget` fails closed without a collector                               | Verified.                                                                                                                                                                                             |
| Per-work-unit attempt identity                 | PARTIAL                | `internal/store/sqlite.go` schema v7; `task_attempts` primary key `(task_id, number)`; no worker/role/provider/worktree columns; no `AppendAttempt` | Verified.                                                                                                                                                                                             |
| Per-endpoint concurrency bound                 | DEFERRED               | `internal/config` `Providers` carries endpoints; no per-endpoint limiter                                                                            | Verified; no measured saturation incident.                                                                                                                                                            |
| Task-graph operator view                       | MISSING                | `internal/cli/status.go` `--detailed` shows dependencies and attempt count; no graph or blocked predecessor                                         | Verified.                                                                                                                                                                                             |

Additional findings that are not in the inventory table but materially affect
readiness:

| Finding                                                                            | Evidence                                                                             | Effect                                                                                                                                                                                          |
| ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| F2 — `EffectiveActiveWorkers` does not clamp to `MaxWorkers`                       | `internal/orchestration/budget.go` uses only `MaxActiveWorkers` and `MaxConcurrency` | The PRD/plan bound statement is aspirational until MAOP-002/D13. Not a MAOP-001 blocker.                                                                                                        |
| F3 — `HasRunnable` duplicates the selection predicate                              | `internal/scheduler/scheduler.go` L318–337                                           | MAOP-002 must include it in the shared predicate and guard test.                                                                                                                                |
| F4 — `Store.Save` replaces only the saved task's attempts                          | `internal/store/sqlite.go` `replaceAttempts`                                         | Cross-task saves are safe; the same-task promotion/append interleave needs the D12 wave barrier + `AppendAttempt` in MAOP-002.                                                                  |
| F5 — `EXECUTION.md` §8 implementation-concurrency default conflicts with D2        | `docs/specs/EXECUTION.md` §8; PRD D2                                                 | Reconcile before MAOP-004; not a MAOP-001 blocker.                                                                                                                                              |
| F6 — `sop orchestrate` cannot express N units                                      | `internal/cli/orchestrate.go` one candidate                                          | MAOP-002 input-surface work; not MAOP-001.                                                                                                                                                      |
| F7 — `executionLease` returns `(nil, nil)` for both `off` and contended `advisory` | `internal/cli/execution_lease.go`                                                    | MAOP-001's `N = 1` path can reuse the helper unchanged: it already logs advisory contention. The ambiguity matters for MAOP-002's `N > 1` refusal, which must parse `execution.lease` directly. |
| Orchestration uses CTX-011 `adaptiveroute`                                         | `internal/orchestration/context_routing.go` `RouteWorker`                            | The opt-in path already routes workers through the live adaptive policy with a fixed `model.ClassMedium` baseline. It does not use `internal/router` or any Semantic Routing Stage 0 artifact.  |

## 4. Already-satisfied MAOP-001 requirements

These are reusable; do not rebuild them:

- one-owner execution lease with modes, heartbeat, stale inspection and release;
- `executionLease` helper and `BusyError` refusal text;
- `perf.WithUsage` and fail-closed token-budget enforcement;
- `run.New`/`run.Open` run directories and `runtrace.Build`/`Write`/`Collector`;
- `internal/redact` and trace sanitization;
- default-off orchestration configuration;
- the single-task, analysis-only orchestration pipeline and its non-authoritative
  claim output;
- the lifecycle, dependency, ownership, conflict and integration primitives;
- existing tests for orchestration, scheduler, lease and adoption gate.

## 5. Remaining MAOP-001 implementation gaps

| ID  | Gap                                                                                      | Files                                                                                                                                   | Notes                                                                                                                                                                                                                         |
| --- | ---------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| G1  | Add `KindOrchestrate` and acquire/release the lease on every exit path                   | `internal/executionlease/lease.go`; `internal/cli/orchestrate.go`                                                                       | Reuse `executionLease`; do not reuse `KindRun`. `sop resume` must name the orchestrate holder.                                                                                                                                |
| G2  | Attach usage accounting and enforce/refuse the token budget                              | `internal/cli/orchestrate.go`                                                                                                           | Use `perf.WithUsage`; reuse `beginActivity` patterns where practical. A configured budget must never fail every worker call for lack of a collector.                                                                          |
| G3  | Create a durable run directory and write `trace.json` on success, error and cancellation | `internal/cli/orchestrate.go`; `internal/runtrace`                                                                                      | **Design detail to confirm:** use a distinct orchestrate run ID (for example `taskID-orchestrate`) because `run.New` clears `attempts/` for an existing run directory and must not erase a prior `sop run` for the same task. |
| G4  | Surface collector truncation explicitly                                                  | `internal/runtrace/collector.go`; `internal/runtrace/trace.go`                                                                          | `Collector` silently drops events beyond `maxIterations` (2000); add a dropped counter and a trace field. `Trace.Context.Truncated` is context-only and is not a substitute.                                                  |
| G5  | Redact worker-supplied text before persistence and stdout                                | `internal/cli/orchestrate.go`; `internal/runtrace`                                                                                      | The current print surface is narrow, but the trace will carry more; use the existing redaction chokepoint.                                                                                                                    |
| G6  | Print the explicit "analysis only, N=1" note and document the limit                      | `internal/cli/orchestrate.go`; `docs/reference/PROJECT-STATUS.md`; `docs/plans/BACKLOG.md`                                              | No concurrency flag in MAOP-001.                                                                                                                                                                                              |
| G7  | Add focused tests                                                                        | `internal/cli/orchestrate_test.go`; `internal/cli/orchestrate_concurrency_test.go`; `internal/cli/resume_lease_test.go`; runtrace tests | Lease refusal/release, run+trace on failure, usage attribution, budget refusal, disabled unchanged, redaction, truncation.                                                                                                    |
| G8  | Verify (do not rebuild) `N = 1` advisory logging                                         | `internal/cli/execution_lease.go`                                                                                                       | The existing helper already logs advisory contention and returns `nil,nil`. MAOP-001 reuses it; F7's mode ambiguity is a MAOP-002 concern.                                                                                    |
| G9  | Keep MAOP-002+ work out                                                                  | —                                                                                                                                       | No `NextBatch`, no attempt-attribution migration, no `AppendAttempt`, no multi-unit input, no per-worker isolation.                                                                                                           |

## 6. Dependencies and prerequisites

Technical dependencies (all exist; no new package/framework):

- `internal/executionlease`, `internal/cli/execution_lease.go`;
- `internal/perf` usage and budget;
- `internal/run`, `internal/runtrace`;
- `internal/redact`;
- `internal/orchestration` and the existing `agent.Agent` seam;
- `internal/config` orchestration switch.

Governance dependencies:

- The three MAO documents are uncommitted and ahead of `origin/main`; the plan's
  baseline is `2462bdc1`, not current `main` `7dcc544b`. The code paths are
  unchanged, but the plan should be refreshed or the operator should explicitly
  authorize implementation against the working-tree versions.
- The plan says MAOP-001 "may proceed without any operator decision" and
  "Operator gate: none." That is a technical statement. The operator's explicit
  implementation authorization is still required (and is requested in §8).

Not MAOP-001 prerequisites:

- D1, D12 and D13 (MAOP-002); D2, D5–D10 (later phases); F5 (before MAOP-004);
  D9 (deferred); MAO-012 benefit measurement (later).
- Semantic Routing Stage 0 decisions and artifacts (see §7).

## 7. Independence from Semantic Routing Stage 0

**MAOP-001 can proceed independently of Semantic Routing Stage 0.**

Reasons:

- MAOP-001 changes `sop orchestrate`'s lease, usage, run and trace wiring. It does
  not call `internal/router`, `router.Decide`, the Stage 0 sample, the label
  corpus, the scorer or the Stage 0 gate.
- The orchestration pipeline already routes workers through
  `internal/orchestration/context_routing.go` → `adaptiveroute.Route` with a
  fixed `model.ClassMedium` baseline. That is the live CTX-011 adaptive path,
  which Semantic Routing Stage 0 explicitly keeps out of scope. MAOP-001 does not
  change it.
- The only shared concept is the model-class vocabulary. There is no data,
  sequencing, artifact or authorization dependency between the two efforts.
- If a later Stage 1 changes routing, MAOP-001's trace fields remain compatible;
  recording the new decision would be a follow-up, not a prerequisite.

One caveat: if the operator wants `sop orchestrate` to use the deterministic
`router.Decide` baseline instead of the existing `adaptiveroute` call, that is a
new design decision and would create a dependency. MAOP-001 as written does not
require it.

## 8. Remaining authorization requirements

Before MAOP-001 implementation:

1. **Explicit implementation authorization** from the operator, scoped to
   MAOP-001 only (N=1, analysis-only, no new concurrency).
2. **Documentation baseline decision:** commit/merge the November 25 local edits to
   the PRD, plan and architecture, or explicitly authorize implementation against
   the working-tree versions. Do not silently implement against uncommitted
   requirements.
3. **Baseline refresh:** record current `main` (`7dcc544b`) in the plan, or state
   that the path-scoped no-change verification above is the basis.
4. **Run-identity decision:** confirm the orchestrate run directory identity (for
   example `taskID-orchestrate`) so `run.New` cannot erase a prior `sop run`'s
   attempts.
5. **Advisory-lease scope:** confirm that MAOP-001 reuses the existing helper
   (which logs advisory contention) and leaves the F7 mode-parsing fix to
   MAOP-002.
6. **Scope confirmation:** no `NextBatch`, no attempt-attribution migration, no
   multi-unit input, no `adaptiveroute`/router change, no JEV change, no spec
   change, no default flip.
7. **Review/merge path:** a focused implementation PR, normal review, no merge
   without separate approval.

Not required for MAOP-001: D1, D12, D13, D2, D5–D10, F5, D9, MAO-012. Those
remain for later phases.

## 9. Readiness verdict

**Technically ready, governance-blocked.** MAOP-001 is a bounded correctness fix
with all required primitives already present. The work is four focused code edits
(orchestrate wiring, lease kind, collector truncation, trace field) plus docs and
tests. The main risk is run-identity collision, resolvable during implementation
without new architecture. The later-stage F7 ambiguity is deferred to MAOP-002.
The blockers are the explicit operator authorization and the uncommitted-document
baseline, not missing code or a dependency on Semantic Routing Stage 0.

Do not begin MAOP-001 implementation until §8 items 1–3 are recorded.

## 10. Evidence index

- `docs/requirements/PRD-MULTI-AGENT-ORCHESTRATION.md` §3, §7 (MAO-001), §12,
  §15.
- `docs/plans/PLAN-MULTI-AGENT-ORCHESTRATION.md` capability inventory, MAOP-001,
  MAOP-002 findings.
- `docs/architecture/multi-agent-orchestration.md` §1, §4, §4.1, §11.
- `internal/cli/orchestrate.go` — `runOrchestrate`, `orchestrateRequest`.
- `internal/executionlease/lease.go`; `internal/cli/execution_lease.go`.
- `internal/perf/usage.go`, `internal/perf/budget.go`.
- `internal/run/run.go`; `internal/runtrace/collector.go`, `trace.go`.
- `internal/orchestration/orchestrate.go`, `context_routing.go`.
- `internal/scheduler/scheduler.go`; `internal/parallel/parallel.go`.
- `internal/store/sqlite.go`; `internal/orchadopt/orchadopt.go`.
- `docs/specs/EXECUTION.md` §8.
- Focused tests run: `go test ./internal/orchadopt/...
./internal/orchestration/... ./internal/scheduler/...
./internal/executionlease/...` — pass.
