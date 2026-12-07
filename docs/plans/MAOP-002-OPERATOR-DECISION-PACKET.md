# MAOP-002 operator decision packet

Status: **decision packet. No decision is approved here. MAOP-002 is not
authorized.** No code has been changed.

This packet asks for the decisions MAOP-002 needs after the read-only
[MAOP-002 readiness assessment](MAOP-002-IMPLEMENTATION-READINESS.md).

**Prerequisite blocker:** PR #648 (MAOP-001) is **open, not merged**. The merged
source at `origin/main` `a0008a32` does not contain the MAOP-001 lease, usage,
run/trace, truncation or redaction foundation. Merge #648, or explicitly
authorize development against its branch, before MAOP-002 implementation.

Sources: the November 25 PRD, plan and architecture revisions (carried by
PR #648; `origin/main` still has the earlier text), the MAOP-001 readiness and
authorization records, and `origin/main` `a0008a32`.

## Decision register

No value is recorded until the operator signs. "Recommended" is a proposal, not
a default.

| ID | Decision | Recommended value | Status | Blocks |
| --- | --- | --- | --- | --- |
| D1 | Operator surface | `sop run --parallel-units N` (default 1); `N>1` requires `orchestration.enabled: true` and `execution.lease: required` | Outstanding | MAOP-002 |
| D11 | Graph seam | Keep the assignment graph inside `sop orchestrate`; `sop run --parallel-units` is a front door, not lifecycle concurrency | Outstanding (reconcile) | MAOP-002 |
| D14 | Non-mutating classification | Confirm the front-door/assignment-graph model; do not add a capability field to `domain.Task` | Outstanding | MAOP-002 |
| D12 | Refill model | Wave barrier: select up to N, run, re-select; driver is the only writer during a wave | Outstanding | MAOP-002 |
| D13 | Bound truth | Clamp `EffectiveActiveWorkers` to `MaxWorkers`; `max_parallel_tasks` aliases `MaxConcurrency`; no fourth limit | Outstanding | MAOP-002 |
| F7 | Lease mode handling | For `N>1`, parse `execution.lease` directly; require `required`; refuse `off` and `advisory` | Outstanding | MAOP-002 |
| D2 | First concurrency scope | Non-mutating analysis/proposal only; mutating units serial | Outstanding | MAOP-002 |
| D3 | Persistence shape | Additive columns on `task_attempts`; `work_unit_id = task_id`; no second attempt table | Confirm resolved | MAOP-002 |
| D4 | Lease model | One process, N in-memory slots; no counted lease | Confirm resolved | MAOP-002 |
| D5 | Patch integration | Claim-only; patch/stale-base deferred | Confirm deferral | MAOP-004 |
| D6 | Adoption | Keep `orchestration.enabled` false by default; gate remains safety/cost | Confirm | MAOP-005 |
| D7 | Evidence archive | Per-work-unit archive identity; legacy per-plan archives readable | Recommend | MAOP-004 |
| D8 | Token budget | Require usage accounting; refuse concurrency rather than run unmeasured | Recommend | MAOP-002 |
| D9 | Per-endpoint capacity | Deferred until a measured saturation incident | Confirm deferral | MAOP-009 |
| D10 | Operator visibility | Ship graph/blocked-predecessor view in MAOP-003; not a MAOP-002 gate | Recommend | MAOP-003 |
| D15 | Migration number | Current main is schema 7; migration 8 is available; re-check immediately before implementation | Recommend | MAOP-002 |
| D16 | `sop orchestrate` compatibility | Keep it as the existing single-task analysis path; no removal in MAOP-002 | Recommend | MAOP-002 |

## D1 — Operator surface and lease gate

Recommended: add `sop run --parallel-units N` with a default of 1. For `N>1`,
require both `orchestration.enabled: true` and `execution.lease: required`.
Refuse `off` and `advisory` rather than silently running serially or unleased.

N=1 must remain behavior- and artifact-identical to today. `--parallel-units` is
concurrency; `--max-tasks` remains graph breadth. Document both to avoid the
existing `--parallel` ambiguity.

## D11 — Graph seam reconciliation

The November 25 D11 resolved concurrency to the **assignment graph inside
`sop orchestrate`** and kept `sop run` serial. The proposed direction moves the
operator surface to `sop run`. These are reconcilable only if:

- `sop run --parallel-units N` is a **front door** to the existing assignment
  graph for non-mutating analysis/proposal units;
- the lifecycle task graph in `sop run` remains serial;
- `sop orchestrate` remains the existing single-task analysis path;
- no `domain.Task` capability field is added in MAOP-002.

If the operator intends parallel **lifecycle implementation** inside `sop run`,
stop: that needs an explicit persisted non-mutating/mutating classification, a
durable dispatch binding and a larger design. It is not MAOP-002 as scoped.

## D14 — Non-mutating unit classification

Recommended: use the front-door model. `NextBatch` selects eligible tasks;
`sop run` maps each to a deterministic non-mutating `DecompositionCandidate`
(for example `agent.Plan`) and dispatches through the existing coordinator.
Do not infer mutability from prose and do not add a capability field to
`domain.Task` in this stage.

If lifecycle concurrency is intended, the operator must authorize a separate
design for a persisted capability/role classification before any concurrency.

## D12 — Wave barrier

Recommended: select up to `N`, run the wave, then re-select. The driver is the
only writer during a wave. This avoids the same-task `Store.Save` versus
`AppendAttempt` interleave. Continuous refill is deferred; it needs an in-flight
exclusion set and a merge-safe save.

## D13 and bounds

Recommended: clamp `EffectiveActiveWorkers` to `MaxWorkers` in addition to the
existing `MaxActiveWorkers`/`MaxConcurrency` minimum. Add
`orchestration.max_parallel_tasks` as an alias for `MaxConcurrency`; a zero value
keeps the existing resolution. No fourth limit and no separate literal cap.

## F7 — Lease mode parsing

`executionLease` returns `(nil, nil)` for both `off` and a contended `advisory`
lease. For `N>1`, `sop run` must parse `execution.lease` directly and require
`required`; `held == nil` must never be read as "lease off." Refuse `off` and
`advisory` for concurrent execution.

## D2 — Non-mutating first

Recommended: bounded concurrency only for non-mutating analysis/proposal units;
mutating implementation remains serial. This is the safe first release and
matches the PRD's D2 recommendation and the `EXECUTION.md` §8 reconciliation
required before MAOP-004.

## D3/D4 — Persistence and lease model

D3: additive, defaulted columns on `task_attempts`; `work_unit_id = task_id` in
v1; keep `(task_id, number)`; use `AppendAttempt`; do not route orchestration
attempts through `Store.Save`. D4: one process with N in-memory slots; no counted
lease.

## D5–D10 — Confirmations

- D5: keep patch application and stale-base detection deferred; claim-only.
- D6: keep `orchestration.enabled` false and the adoption gate as a safety/cost
  gate, not a benefit benchmark.
- D7: per-work-unit evidence archive identity; legacy per-plan archives readable.
- D8: require usage accounting; a configured budget refuses concurrency rather
  than running unmeasured.
- D9: per-endpoint capacity deferred until a measured saturation incident.
- D10: ship the graph/blocked-predecessor view in MAOP-003; it does not block
  MAOP-002 execution.

## D15 — Migration numbering

Verified at `origin/main` `a0008a32`: `internal/store/sqlite.go`
`schemaVersion = 7`. Migration 8 is available. The implementation must re-read
`schemaVersion` on its actual baseline; do not hardcode 8 if another migration
lands first.

## D16 — `sop orchestrate` compatibility

Recommended: keep `sop orchestrate` as the existing single-task analysis path
from MAOP-001. MAOP-002 adds the `sop run --parallel-units` front door; it does
not remove the existing command.

## Risks to record

- Attempt identity and same-task overwrite.
- `Store.Save`/`AppendAttempt` interleaving.
- Cancellation leaving work active or half-written.
- Recovery and unknown outcomes.
- Mid-batch budget exhaustion.
- Lifecycle transitions and the single-authority rule.
- Non-mutating classification for `sop run`.
- Flag ambiguity with `--max-tasks`.
- Lease off/advisory misuse for N>1.
- `MaxWorkers` bound inflation and shared-predicate drift.
- Routing/JEV/adaptive behavior drift.
- MAOP-001 foundation absent from `main`.

## Authorization record template

```md
# Operator decision — MAOP-002

**Status:** <APPROVED | REJECTED | DEFERRED> — decided by <name> on <YYYY-MM-DD>.

- **Prerequisite #648:** <merged | development authorized against branch | not authorized>.
- **D1 — surface:** `sop run --parallel-units N` (default 1); N>1 opt-in + required lease: <approved | rejected | changes: …>.
- **D11 — graph seam:** assignment graph remains; `sop run` is the front door: <approved | rejected | changes: …>.
- **D14 — non-mutating classification:** front-door model; no `domain.Task` capability: <approved | rejected | stop for lifecycle-concurrency design>.
- **D12 — wave barrier:** <approved | continuous refill | changes: …>.
- **D13 — bounds:** <clamp MaxWorkers and alias max_parallel_tasks | changes: …>.
- **F7 — lease modes:** <require required; refuse off/advisory | changes: …>.
- **D2 — scope:** <non-mutating only; mutating serial | changes: …>.
- **D3/D4:** <confirmed resolved | changes: …>.
- **D5–D10:** <confirmed as recommended | changes: …>.
- **D15 — migration:** <schema 8 at current main; re-check | changes: …>.
- **D16 — orchestrate compatibility:** <keep | retire later>.
- **MAOP-002 implementation authorization:** <authorized | not authorized>.
- **Merge PR #648:** <authorized | not authorized>.
- **Expiry / review date:** <…>.
```

## Do not implement

MAOP-002 implementation must not start until this record is signed, PR #648 is
merged (or explicitly bypassed), and the D1/D11/D14 reconciliation is recorded.
Semantic Routing Stage 0 remains independent and pending its own operator and
human-review requirements.
