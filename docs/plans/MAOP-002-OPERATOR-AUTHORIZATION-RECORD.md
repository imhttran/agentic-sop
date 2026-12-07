# MAOP-002 operator authorization record

**Status: APPROVED — MAOP-002 ONLY. MAOP-003–MAOP-005 remain unauthorized.**
Authorized by the operator (Tom Tran, the project's designated approver in
`.agent-sdlc/config.yaml`) on 2026-12-07.

This record authorizes the bounded implementation described in
[`PLAN-MULTI-AGENT-ORCHESTRATION.md`](PLAN-MULTI-AGENT-ORCHESTRATION.md)
§ MAOP-002, reconciled to the approved D1/D11/D14 boundaries. It does not
authorize lifecycle concurrency, concurrent mutation, or any later stage.

## 1. Authorization evidence

| Item | Value |
| --- | --- |
| Baseline | `origin/main` `97e3fa70`, 2026-12-07 |
| MAOP-001 merge | `bc50f333`; foundation present on `main` |
| Decision mechanism | `sop memory add`, scope `architecture` |
| Decision memory source | `operator:maop-002-2026-12-07` |
| Decision memory id | `b7fa7c04203244117bcc31bc2cc6b298c2aa03203fc3efb3fbf5227cc54d293c` |
| Decision memory storage | Machine-local `.agent-sdlc/context/decisions.json`; not committed |
| Post-merge docs correction | PR #650 remains open; the merged #649 readiness text is stale but the operator decisions above govern this work |

## 2. Approved decisions

| ID | Decision |
| --- | --- |
| D1 | `sop run --parallel-units N`, default `N=1`. |
| D2 | Non-mutating analysis/proposal concurrency only. |
| D3 | Additive `task_attempts` attribution columns. |
| D4 | One process with N in-memory slots; no counted lease. |
| D5 | Patch integration and stale-base detection deferred. |
| D6 | Preserve default-off orchestration and the existing adoption gate. |
| D7 | Per-work-unit archive identity for its designated stage. |
| D8 | Require usage accounting; fail closed when a configured budget cannot be enforced. |
| D9 | Per-endpoint capacity controls deferred. |
| D10 | Operator graph visibility deferred to MAOP-003. |
| D11 | Retain the existing assignment graph as the concurrency seam. |
| D12 | Wave barrier and single-writer model. |
| D13 | Clamp `EffectiveActiveWorkers` to `MaxWorkers` and applicable policy limits; `max_parallel_tasks` is an alias for `MaxConcurrency`. |
| D14 | Deterministic non-mutating assignment classification; no new `domain.Task` capability field. |
| D15 | Verify the current migration number immediately before implementation. Current main is schema 7; migration 8 is available. |
| D16 | Preserve `sop orchestrate` compatibility. |
| F7 | Require `execution.lease: required` for `N>1`; refuse `off` and `advisory`. |

## 3. Authorized implementation

1. Add durable attempt attribution using an additive schema migration and
   `AppendAttempt`, including the redacted/bounded analysis body.
2. Preserve existing attempt records across `Store.Save`.
3. Add one shared eligibility predicate used by `Next`, `NextBatch`,
   `HasRunnable` and `parallel.Select`.
4. Keep `NextBatch` read-only.
5. Implement bounded wave-based analysis execution through the existing
   assignment graph.
6. Enforce orchestration opt-in, required lease mode, worker bounds and usage
   budgets.
7. Preserve `N=1` behavior, artifacts and exit codes.
8. Record cancellation, failure, budget exhaustion and unknown outcomes
   accurately.
9. Preserve single-writer persistence and lifecycle authority.
10. Update applicable documentation and focused regression tests.

## 4. Reconciliation: D1, D11 and D14

`N=1` keeps today's serial lifecycle path. `N>1` is an **analysis-only front
door** to the existing assignment graph:

- requires `orchestration.enabled: true` and `execution.lease: required`;
- selects up to N eligible tasks with the read-only `NextBatch`;
- maps each to a deterministic non-mutating `DecompositionCandidate`
  (`agent.Plan`) and runs the existing coordinator;
- records attributed attempts but never marks an implementation task complete
  and never advances lifecycle state;
- does not run implementation tasks concurrently and does not mutate the
  repository;
- keeps `sop orchestrate` as the existing single-task analysis path.

If `N>1` cannot be honored within the worker/budget bounds, the command refuses
rather than silently serializing. If the operator intended parallel lifecycle
implementation, this record does not authorize it.

## 5. Mandatory invariants

- Analysis completion never marks an implementation task completed.
- Analysis results do not advance lifecycle state without the existing
  authorized transition mechanism.
- Re-selection does not repeatedly dispatch already-processed analysis units in
  the same execution.
- Attempt identity is unambiguous across retries, waves and cancellation.
- No concurrent mutating execution.
- No second scheduler, lifecycle authority or database writer.
- No router, `adaptiveroute`, JEV or semantic-routing behavior change.
- No MAOP-003–MAOP-005 implementation.
- No default-on concurrency.
- No bypass of SOP lifecycle or verification gates.

## 6. Verification obligations

- Focused regression tests for migration 7→8, `AppendAttempt`, `Save`
  preservation, shared selection, `NextBatch` read-only, wave re-selection,
  cancellation, budget exhaustion, lease refusal and `N=1` equivalence.
- Required repository gates: build, tests, vet, security scan.
- A focused implementation PR with the established review workflow.
- No merge without separate operator approval.

## 7. Signature

```md
Operator: Tom Tran (designated approver)
Date: 2026-12-07
Scope: MAOP-002 only
Authorized: yes
MAOP-003–MAOP-005: not authorized
Decision memory id: b7fa7c04203244117bcc31bc2cc6b298c2aa03203fc3efb3fbf5227cc54d293c
```
