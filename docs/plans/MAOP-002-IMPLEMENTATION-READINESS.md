# MAOP-002 — Implementation readiness assessment

Status: **read-only assessment; MAOP-002 implementation unauthorized.** This
document prepares the next stage only. It does not change code, worktrees,
lifecycle evidence or uncommitted files.

**Post-merge status:** PR #647 merged as `a0008a32`; PR #648 (MAOP-001) merged
as `bc50f333`; PR #649 (these documents) merged as `97e3fa70`. MAOP-001 is now
present on `origin/main`. The combined post-merge CI is the run for `97e3fa70`;
#648's own merge run was superseded when #649 landed seconds later. This revision
is the post-merge correction to the pre-merge #649 text.

Sources:

- Requirements: `docs/requirements/PRD-MULTI-AGENT-ORCHESTRATION.md` (the
  November 25 revision, merged via PR #648).
- Plan: `docs/plans/PLAN-MULTI-AGENT-ORCHESTRATION.md` (same revision, merged
  via PR #648).
- Architecture: `docs/architecture/multi-agent-orchestration.md` (same
  revision, merged via PR #648).
- MAOP-001 readiness: `docs/plans/MAOP-001-IMPLEMENTATION-READINESS.md`.
- MAOP-001 authorization: `docs/plans/MAOP-001-OPERATOR-AUTHORIZATION-RECORD.md`.
- Merged source: `origin/main` `97e3fa70` (2026-12-07).
- MAOP-001 source: PR #648 head `473f5b24`, merged as `bc50f333`.

## 1. Post-merge state

| Item | State |
| --- | --- |
| PR #647 (Semantic Routing Stage 0 docs) | **MERGED** as `a0008a32` |
| PR #647 files on `origin/main` | Present: assessment, packet, preparation, template, authorization record |
| PR #647 post-merge CI | **All 19 check runs succeeded** on `a0008a32` |
| PR #648 (MAOP-001 implementation) | **MERGED** as `bc50f333` |
| PR #648 head CI | All required checks passed at `473f5b24` |
| PR #648 post-merge CI | Superseded/cancelled when #649 merged; the combined `97e3fa70` run is authoritative |
| PR #649 (MAOP-002 docs) | **MERGED** as `97e3fa70` |
| MAOP-001 code on `origin/main` | **Present** (`KindOrchestrate`, `writeOrchestrationTrace`, `IterationsTruncated`) |
| MAOP-001 code on #648 head | Present; now merged |
| Primary checkout | Fast-forwarded `a89e5fbb` → `a0008a32` → `97e3fa70`; user-owned changes preserved |
| Backup | `.agent-sdlc/post-merge-backup-20261207/` and `...-2/` (status, diff, hashes, copies) |
| Worktrees | Preserved; none removed |

The primary checkout now matches the merged November 25 MAO revisions. The
unrelated ACP plan edit and the untracked Semantic Routing Stage 0 plan remain
user-owned and preserved. The #647 and #649 documents are tracked on
`origin/main`; the pre-merge copies are in the backups.

## 2. MAOP-001 foundation verification

Verified at `origin/main` `97e3fa70`:

| Foundation element | Merged source |
| --- | --- |
| `KindOrchestrate` | **Present** |
| `writeOrchestrationTrace` | **Present** |
| `IterationsTruncated` / collector drop count | **Present** |
| SQLite `schemaVersion` | **7** |
| `NextBatch` | **Absent** |
| `HasRunnable` | Present |
| `AppendAttempt` | **Absent** |
| `orchestration.max_parallel_tasks` | **Absent** |

Verified at PR #648 head `473f5b24` (merged as `bc50f333`):

- `KindOrchestrate`, lease acquisition/release, usage context and budget
  enforcement, unique orchestration run directory, `trace.json`, truncation
  flag, redaction, and the analysis-only N=1 output are present.
- Focused tests and all required PR checks pass.

**Consequence:** the MAOP-001 foundation is now on merged source. MAOP-002 can
be implemented once the decisions and authorization are recorded; do not fork or
re-implement the #648 foundation.

## 3. Proposed direction and the D1/D11 reconciliation

The proposed direction is:

- operator surface: `sop run --parallel-units N`;
- default `N=1`; orchestration opt-in and an enforced (required) execution lease
  for `N>1`;
- refuse `off` and `advisory` lease modes for concurrent execution;
- one shared task eligibility predicate for `Next`, `NextBatch`, `HasRunnable`
  and `parallel.Select`;
- `NextBatch` is read-only;
- reuse `task_attempts` with an additive migration and `AppendAttempt`;
- wave barrier, single writer, lifecycle authority preserved;
- enforce `MaxWorkers` and all budget/policy bounds;
- bounded parallel execution only for non-mutating units; mutating units serial;
- preserve routing, JEV and adaptive-routing behavior.

**Conflict with the November 25 revision.** D11 currently says multi-unit
execution lives on the **assignment graph inside `sop orchestrate`**, and
`sop run` stays serial. The proposed direction moves the operator surface to
`sop run`. D11 and D1 must be reconciled explicitly; this is not a silent
wording change.

**Recommended reconciliation.** Treat `sop run --parallel-units N` as the
**operator-facing front door** to the existing assignment graph for
non-mutating analysis/proposal units. It is not lifecycle implementation
concurrency:

- `N=1`: `sop run` keeps today's serial lifecycle path, artifacts and behavior.
- `N>1`: `sop run` requires `orchestration.enabled: true` and
  `execution.lease: required`; it selects up to `N` eligible tasks with the
  read-only `NextBatch`, maps each to a deterministic non-mutating
  `DecompositionCandidate`, and runs the existing coordinator. The lifecycle
  graph remains serial; mutating units are never co-selected.
- `sop orchestrate` remains the existing single-task analysis path for backward
  compatibility. It is not removed by MAOP-002.
- D11 remains internally resolved as the assignment-graph seam. The change is
  the **operator surface**, not the graph.

This preserves D11's safety rationale and avoids adding a capability field to
`domain.Task`. If the operator intended **parallel lifecycle implementation**
inside `sop run`, that is a different design: it requires an explicit persisted
non-mutating/mutating classification for plan stages, a durable dispatch
binding, and a new decision. It is not recommended for MAOP-002.

## 4. Decision reconciliation

| ID | Decision | Recommendation | Status |
| --- | --- | --- | --- |
| D1 | Orchestrate input surface | `sop run --parallel-units N` (default 1); no `sop run` lifecycle concurrency; N>1 requires opt-in + required lease | Reopen/resolve |
| D2 | First concurrency scope | Non-mutating analysis/proposal only; mutating units serial | Confirm |
| D3 | Persistence shape | Additive columns on `task_attempts`; `work_unit_id = task_id`; no second attempt table | Resolved; confirm |
| D4 | Lease model | One process, N in-memory slots; no counted lease | Resolved; confirm |
| D5 | Patch integration | Claim-only; patch/stale-base deferred | Confirm deferral |
| D6 | Adoption | Keep `orchestration.enabled` false by default; gate remains safety/cost, not benefit | Confirm |
| D7 | Evidence archive | Per-work-unit archive identity; legacy per-plan archives readable | Recommend |
| D8 | Token budget | Require usage accounting; refuse concurrency rather than run unmeasured | Recommend |
| D9 | Per-endpoint capacity | Deferred until a measured saturation incident | Confirm deferral |
| D10 | Operator visibility | Ship graph/blocked-predecessor view in MAOP-003; not a MAOP-002 gate | Recommend |
| D11 | Graph seam | Keep the assignment graph inside `sop orchestrate`; `sop run --parallel-units` is a front door, not lifecycle concurrency | Reconcile/confirm |
| D12 | Refill model | Wave barrier: select up to N, run, re-select; driver is the only writer during a wave | Recommend |
| D13 | Bound truth | Clamp `EffectiveActiveWorkers` to `MaxWorkers`; `max_parallel_tasks` aliases `MaxConcurrency`; no fourth limit | Recommend |
| F7 | Lease mode handling | For N>1, parse `execution.lease` directly; require `required`; refuse `off` and `advisory` | Recommend |
| D14 (new) | Non-mutating classification | Confirm the front-door model; do not add a capability field to `domain.Task`. If lifecycle concurrency is intended, stop and design an explicit classification. | Recommend |
| D15 (new) | Migration number | Verify current `schemaVersion` immediately before implementation; current main is 7, so migration 8 is available | Recommend |
| D16 (new) | `sop orchestrate` compatibility | Keep it as the existing single-task analysis path; no removal in MAOP-002 | Recommend |

## 5. Migration numbering

Verified `origin/main` `97e3fa70`: `internal/store/sqlite.go`
`schemaVersion = 7`. Migration **8** is therefore available. The proposed shape
is the November 25 additive migration:

- `workflow_id` (derived from `plan_id`), `work_unit_id` (task ID in v1),
  capability/role, provider/model/locality, worktree, outcome, failure code,
  evidence, started/finished timestamps;
- keep the existing `(task_id, number)` primary key;
- add `AppendAttempt` (`INSERT ... ON CONFLICT(task_id, number) DO UPDATE`);
- do not route orchestration attempts through `Store.Save`'s delete-and-reinsert
  path;
- no second attempt table; no new lifecycle status.

**Do not hardcode 8 in implementation.** Re-read `schemaVersion` on the
implementation baseline immediately before writing the migration. If another
migration lands first, use the next number and rebase the additive columns.

## 6. Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| Attempt identity collision or same-task overwrite | Keep `(task_id, number)` for v1; `work_unit_id = task_id`; use `AppendAttempt`; add a discriminator only if two workers on one task are ever authorized. |
| Persistence interleaving (`Store.Save` vs `AppendAttempt`) | Wave barrier: the driver promotes/saves only between waves; no same-task promotion save during an in-flight wave. Test an interleaved N=2 case. |
| Cancellation leaves active or half-written work | `NextBatch` is read-only and promotes nothing; cancelled analysis units stay `PLANNED`/`READY`; record every started outcome; mutating concurrency stays serial until a durable dispatch binding exists. |
| Recovery/unknown outcomes | Reuse `internal/recovery.Decide` and `internal/resume`; unknown maps to `BLOCKED` with a recoverable `BlockedReason`; no new status; no blind retry of a non-idempotent side effect. |
| Budget exhaustion mid-batch | Stop new selection, record each started unit including `unknown`, leave state resumable, never discard a sibling's claim. |
| Lifecycle transitions | Only `internal/domain` transitions; orchestration requests; no new statuses; `BLOCKED` + reason for unknown. |
| Non-mutating classification for `sop run` | Use the front-door/assignment-graph model; do not infer from prose; do not add `domain.Task` capability in MAOP-002. Stop for an explicit design if lifecycle concurrency is intended. |
| Flag ambiguity with `--max-tasks` | `--parallel-units` is concurrency; `--max-tasks` is graph breadth. Default 1. Document both. |
| Lease off/advisory for N>1 | Parse `execution.lease` directly (held==nil is ambiguous); require `required`; refuse `off`/`advisory` rather than silently serializing. |
| Bound inflation | Clamp `EffectiveActiveWorkers` to `MaxWorkers`; `max_parallel_tasks` is an alias, not a fourth limit; add the guard test. |
| Shared predicate drift | `Next`, `NextBatch`, `HasRunnable`, and `parallel.Select` delegate to one pure predicate in `internal/domain`; guard test covers all four. |
| Routing/JEV behavior drift | `N=1` `sop run` routing is unchanged; non-mutating units reuse the existing orchestration routing; no `router.Decide`, `adaptiveroute` or JEV change. |
| MAOP-001 foundation now merged | Use the merged `bc50f333`/`97e3fa70` baseline; do not re-implement or fork the #648 branch. |

## 7. Readiness verdict

**Docs-ready; implementation blocked.**

Ready:

- the proposed direction is coherent if `sop run --parallel-units N` is the
  front door to the existing assignment graph for non-mutating units;
- the decision set is bounded: D1/D11/D14, D12, D13, F7, plus confirmations of
  D2–D10;
- migration 8 is available on current main;
- the shared predicate, `NextBatch`, `AppendAttempt`, wave barrier and bounds
  reuse existing abstractions; no second scheduler, lifecycle authority,
  database writer, or orchestration framework is needed.

Blocked:

1. **D1/D11 reconciliation** must be authorized explicitly: the `sop run` flag is
   a front door to the assignment graph, not lifecycle concurrency.
2. **D14 non-mutating classification** must be confirmed; if the operator wants
   parallel lifecycle implementation, MAOP-002 must stop for a larger design.
3. **D12/D13/F7** and the remaining decision confirmations must be recorded.
4. **MAOP-002 implementation authorization** is separate.

## 8. Remaining authorization requirements

Before any MAOP-002 implementation:

1. Record D1 = `sop run --parallel-units N` (default 1) with opt-in + required
   lease for N>1.
2. Record the D11 reconciliation: assignment graph remains the internal seam;
   `sop run` is the operator surface; no lifecycle concurrency.
3. Record D14: non-mutating front-door model; no `domain.Task` capability; stop
   if lifecycle concurrency is intended.
4. Record D12 wave barrier, D13 `MaxWorkers` clamp, and F7 lease-mode refusal.
5. Confirm D2, D3, D4, D5–D10, D15 and D16.
6. Authorize MAOP-002 implementation in a separate record.
7. Keep Semantic Routing Stage 0 independent; it remains pending its own
   operator and human-review requirements.

## 9. Evidence index

- `docs/requirements/PRD-MULTI-AGENT-ORCHESTRATION.md` (November 25 revision,
  merged via #648).
- `docs/plans/PLAN-MULTI-AGENT-ORCHESTRATION.md` (November 25 revision, merged
  via #648).
- `docs/architecture/multi-agent-orchestration.md` (November 25 revision,
  merged via #648).
- `docs/plans/MAOP-001-IMPLEMENTATION-READINESS.md`.
- `docs/plans/MAOP-001-OPERATOR-AUTHORIZATION-RECORD.md`.
- `origin/main` `97e3fa70`; #648 merge `bc50f333`; #648 head `473f5b24`.
- `internal/cli/orchestrate.go` (merged via #648), `internal/executionlease`,
  `internal/runtrace`, `internal/perf`, `internal/run`.
- `internal/scheduler/scheduler.go` (`Next`, `HasRunnable`),
  `internal/parallel/parallel.go` (`Select`).
- `internal/store/sqlite.go` (`schemaVersion = 7`).
- `docs/specs/EXECUTION.md` §8; `docs/specs/MODEL-ROUTING.md`;
  `docs/specs/OPENJEV.md`.
