# MAOP-005 operator decision packet

Status: **decision packet. No decision is approved here. MAOP-005 is not
authorized and the evaluation has not run.** No production code has changed.

Baseline: `origin/main` `4ff0f1df`, 2026-12-08.

Companion assessment:
[`MAOP-005-IMPLEMENTATION-READINESS.md`](MAOP-005-IMPLEMENTATION-READINESS.md).

## Decision register

No value is recorded until the operator signs. "Recommended" is a proposal.

| ID | Decision | Recommended value | Status |
| --- | --- | --- | --- |
| M1 | Evaluation corpus | Frozen, synthetic or explicitly authorized; deterministic acceptance checks; predeclared inclusion/exclusion | Outstanding |
| M2 | Arms and comparisons | A (serial), B (bounded analysis), C (serial isolated mutating); report A/B and A/C separately; never treat B and C as equivalent | Outstanding |
| M3 | Models/providers/base | Pin provider, model, locality, class and a base commit; identical across the compared arms | Outstanding |
| M4 | Repetitions and conditions | R ≥ 5 per task per arm; fixed N; separate warm and cold cache runs | Outstanding |
| M5 | Budgets | Predeclared token, wall-clock, and compute budgets; exhaustion is an outcome | Outstanding |
| M6 | Independent quality assessment | Frozen criteria scored by a human/independent procedure blind to arm; worker self-report never the verdict | Outstanding |
| M7 | Arm-C operator effort | Record manual integration and operator verification time as part of end-to-end completion | Outstanding |
| M8 | Cost and saturation | Dated per-provider/model cost table; record endpoint latency/errors and host memory | Outstanding |
| M9 | Benefit/adoption thresholds | Predeclare before running (see §Thresholds) | Outstanding |
| M10 | Measurement record | Operator-owned `docs/reports/MAO-BENEFIT-MEASUREMENT.md`, naming workload/provider/model/budget/repetitions | Outstanding |
| M11 | Gate and default | Keep the deterministic gate as a safety/cost gate; keep `orchestration.enabled` false until a recorded decision | Confirm D6 |
| M12 | Measurement tooling | Allow a non-production harness/worksheet under `docs/`/scripts; no production change | Recommend |
| M13 | Implementation boundary | MAOP-005 implementation beyond the recorded measurement is not authorized | Confirm |
| M14 | Arm-B token/trace capture | Either authorize a small analysis-path instrumentation change (persist `perf.Run` + trace) or record arm-B token/trace as **not measured** and compare only wall-clock/quality | Outstanding |

## M1 — Corpus and eligibility

Recommended: freeze a small representative corpus before running. Arm A/B uses
non-mutating analysis tasks with frozen expectations; arm A/C uses small
implementation tasks with deterministic tests. Predeclare inclusion/exclusion
(configured validation, no external side effects, reproducible base commit; exclude
credentialed, flaky, or non-deterministic checks). Synthetic or explicitly
authorized workloads only.

## M2 — Arms and separate comparisons

Recommended: A = serial `orchestration.enabled: false`; B =
`orchestration.enabled: true` + `sop run --parallel-units N` (analysis); C =
`orchestration.enabled: true` + `orchestration.mutating_worktrees: true` (serial
isolated mutating, park-and-report). Report A/B and A/C separately. B is
analysis-only and never completes implementation; C produces an unintegrated claim.
They are not equivalent outcomes.

## M3 — Models, providers, and base

Recommended: pin provider/model/locality/class and the base commit; record them from
`perf`/`runtrace`; keep them identical across the compared arms so the comparison
isolates concurrency.

## M4 — Repetitions and cache conditions

Recommended: R ≥ 5 per task per arm; fixed N per arm; run warm and cold caches
separately and record the condition. Report ranges, not a single point.

## M5 — Budgets

Recommended: predeclare token, wall-clock, and compute budgets per run. Record
exhaustion as an outcome; never discard it.

## M6 — Independent quality assessment

Recommended: score every result against the frozen acceptance criteria by a human or
an independent reviewer procedure blind to the arm. The worker's own summary is not
the quality verdict.

## M7 — Arm-C operator effort

Recommended: measure time-to-authoritative-completion including manual integration
and operator verification. Worker wall-clock alone is not operational benefit.

## M8 — Cost and saturation

Recommended: supply a dated cost table per provider/model and record observed
endpoint latency/errors and host memory. Note any saturation.

## M9 — Thresholds

Illustrative, to be fixed before running:

- A/B: no analysis-quality regression; wall-clock and/or token improvement with
  non-overlapping ranges across repetitions.
- A/C: authoritative completion rate no worse; end-to-end time (including operator
  effort) improved or a clear containment benefit; false completion stays zero.
- Adoption: keep orchestration default-off unless a recorded operator decision
  accepts a measured benefit for a named workload.

## M11 — Gate and default

Confirm D6: `sop gate orchestration` remains a safety/cost gate and reports
unmeasured dimensions; `orchestration.enabled` stays false until a recorded
decision. No default flips on an unmeasured dimension.

## M12 — Measurement tooling

Recommended: allow a non-production measurement harness/worksheet under `docs/` or
scripts to run arms and emit a comparable record. No production code change is
required; if production instrumentation is later desired, that is a separate
decision.

## M14 — Arm-B token and trace capture

The analysis path attaches an in-memory `perf.Usage` but never exports it, writes
run metrics, or writes a trace; persisted analysis attempts carry outcomes and
wave-level timings only. Arm-B token comparison and `sop eval` scoring therefore
cannot be recovered by a worksheet.

Recommended: choose one explicitly. **(a)** Authorize a separately scoped
instrumentation change to persist `perf.Run` and a trace on the analysis path
(production change, separate decision), or **(b)** record arm-B token/trace as
**not measured** for the first study and compare only wall-clock and quality.
Do not claim a token benefit for arm B without (a) or an equivalent alternative
capture (for example provider-side usage logs).

## M13 — Implementation boundary

Recommended: authorize the recorded measurement only. MAOP-005 implementation
beyond it (for example a new benchmark subsystem) needs a separate authorization.

## Authorization boundary

Recording M1–M13 authorizes the **evaluation design and the operator-run measurement**
under the stated procedure. It does not authorize MAOP-005 production
implementation, default-on orchestration, MAO-008, concurrent mutating execution,
automatic integration, durable dispatch binding, multi-active resume, or any
routing/JEV/adaptive-routing/Semantic Routing Stage 0/schema change.

## What the operator must provide

1. Record M1–M13, or state alternatives.
2. Supply the frozen corpus, provider/model access, cost table, and a base commit.
3. Provide or approve the independent quality assessor and the arm-C operator-effort
   protocol.
4. Separately authorize running the evaluation (M12 as scoped).
5. Keep `orchestration.enabled` false until the recorded measurement is accepted.

MAOP-005 remains unauthorized until these decisions are recorded and the run is
separately authorized.
