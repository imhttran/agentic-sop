# MAOP-005 calibration — minimum per-phase operator decisions

Status: **decision packet. Nothing is approved here.** No phase runs until its
decision is recorded and its appointments are confirmed.

Companion procedure:
[`MAOP-005-CALIBRATION-PROCEDURE.md`](MAOP-005-CALIBRATION-PROCEDURE.md).

## Decision register

| ID | Decision | Prerequisites | Status |
| --- | --- | --- | --- |
| CP1 | Authorize Phase 1 (A/B analysis calibration) | Independent assessor named; Phase 1 sub-budget; synthetic workload frozen; decision pins set | **Outstanding** |
| CP2 | Authorize Phase 2 (A/C implementation calibration) | Arm-C integrator confirmed (proposed: Tom Tran); assessor already named; Phase 2 sub-budget; decision pins set | **Outstanding** |

## CP1 — Phase 1 authorization

Record exactly:

> **CP1 APPROVED:** authorize MAOP-005 Phase 1 calibration only — four workload
> executions (one synthetic analysis workload, arms A and B, two repetitions per
> arm, N=2 bounded analysis, no mutating execution) under the combined calibration
> limits (8 executions / 40 requests / 200k tokens / 2h machine / 2h operator) and
> the Phase 1 sub-caps (4 / ≤10 / ≤50k / ≤45min / ≤30min). The independent assessor
> is `<name or arm-blind AI reviewer/model>`, approved consistent with M6. This
> does not authorize Phase 2 or the formal 200-run campaign.

Prerequisites:

1. Independent assessor named (human, or an operator-approved arm-blind AI
   reviewer with a separate model/context). The executing agent is not the
   assessor.
2. Synthetic Phase 1 analysis workload frozen (excluded from the evaluation
   corpus).
3. Decision model pins set for the run: primary `clef-4bit`, fallback
   `pplx-decider-flash`; execution model unchanged.
4. Fallback-activation recording method confirmed.

**Phase 1 can proceed independently of Phase 2.** It requires no mutating worker
and no integrator.

## CP2 — Phase 2 authorization

Record exactly:

> **CP2 APPROVED:** authorize MAOP-005 Phase 2 calibration only — four workload
> executions (one synthetic implementation workload, arms A and C, two repetitions
> per arm, at most one mutating worker in flight) under the combined calibration
> limits and the Phase 2 sub-caps (4 / ≤30 / ≤150k / ≤75min / ≤90min). Tom Tran is
> confirmed as the arm-C integrator and will perform the manual integration and
> operator verification; actual elapsed integration/verification time is recorded.
> The independent assessor is `<name or arm-blind AI reviewer/model>`. This does
> not authorize the formal 200-run campaign.

Prerequisites:

1. Tom Tran's **explicit confirmation** as arm-C integrator (the proposal is not an
   appointment).
2. The operator-effort timer method confirmed (actual elapsed time during
   integration and verification).
3. Independent assessor already named (shared with CP1).
4. Synthetic Phase 2 implementation workload frozen; decision pins set.

**Phase 2 is independently authorizable** but should follow Phase 1 so its
instrumentation is already validated.

> **Assessor status (superseding, 2026-12-07):** the current independent assessor is
> `gpt-oss:120b-cloud` (superseding `kimi-k3:cloud` and `claude-opus-5-5`). Cost pricing:
> input \$0.15/M, cached input \$0.014/M, output \$0.60/M. See
> [`docs/reports/MAOP-005-ASSESSOR-AND-COST-UPDATE.md`](../reports/MAOP-005-ASSESSOR-AND-COST-UPDATE.md).
> CP1 remains authorized-but-blocked and is not restarted pending budget enforcement,
> baseline equivalence, and revised resource authorization.

## What authorizes what

- CP1: only the four Phase 1 A/B executions.
- CP2: only the four Phase 2 A/C executions.
- Neither CP1 nor CP2 authorizes the formal 200-run campaign, a default change, or
  any production feature.

## What the operator must provide

1. Name the independent assessor (or approve a specific arm-blind AI reviewer) and
   confirm it satisfies M6.
2. Confirm Tom Tran as arm-C integrator (for CP2) or name an alternative.
3. Record CP1 and/or CP2 with the exact text above.
4. Freeze the synthetic Phase 1/Phase 2 workloads and confirm the decision pins.

No appointment, assessment result, integration action, or operator-effort value is
fabricated in this packet.
