# MAOP-005 campaign corpus (proposed, frozen before execution)

Status: **proposal only; the campaign has not run.** The corpus is frozen at
campaign authorization and must not change mid-campaign.

Files:

- Analysis plan: [`evals/maop-005/analysis/PLAN.md`](../../../evals/maop-005/analysis/PLAN.md) (six workloads, S001–S006).
- Implementation tasks: [`evals/maop-005/implementation/`](../../../evals/maop-005/implementation/) (I001–I004).

## Analysis workloads (non-mutating)

| ID | Workload | Deterministic acceptance rubric |
| --- | --- | --- |
| S001 | Off-by-one | Names the function/line, states the skipped element, gives the corrected bound |
| S002 | Duplicate code | Names both functions, the shared behavior, one behavior-preserving refactor |
| S003 | Unhandled error | Names the call site, the consequence, a bounded fix |
| S004 | Module summary | Lists responsibilities, exported symbols, one coupling risk |
| S005 | Performance hotspot | Names the hotspot line, why it dominates, a bounded improvement |
| S006 | Missing tests | Lists ≥3 concrete missing cases and the input class of each |

Arm A-analysis runs each workload **serially** through the single-task analysis
path (`sop orchestrate --task`, read-only, capability `agent.Plan`). Arm B runs the
same six workloads through one bounded parallel analysis run
(`sop run --parallel-units 2`). Both use the same model/provider and the same frozen
rubrics, so the comparison isolates serial vs N=2 analysis.

## Implementation workloads (mutating)

| ID | Workload | Deterministic acceptance |
| --- | --- | --- |
| I001 | Add a bounded `Reverse` helper + tests | New unit tests pass; configured validation passes |
| I002 | Fix an off-by-one bound + regression test | Regression test fails before, passes after; validation passes |
| I003 | Add typed empty-name validation | Both branches tested; validation passes |
| I004 | Replace a deprecated call | Existing tests pass unchanged; validation passes |

Arm A runs the normal serial lifecycle (`orchestration.enabled: false`). Arm C runs
the serial isolated mutating worker (`orchestration.mutating_worktrees: true`),
then the operator integrates manually and verifies. Arm C's end-to-end time
includes manual integration and operator verification; worker wall-clock alone is
never reported as benefit.

## Eligibility and exclusion

Include only workloads with deterministic, reproducible acceptance on a pinned
base commit with configured validation and no external side effects or secrets.
Exclude credentialed, flaky, network-dependent, or non-deterministic checks. A
failed, cancelled, parked, or unknown-outcome run is **reported**, never excluded.

## Pre-campaign equivalence gate

Before the full campaign, run S001 under arm A-analysis and arm B with the same
pinned model/provider and compare the outputs against the frozen rubric. The
assignment construction (`analysisTaskText`) and capability are identical across
arms; concurrency is the only intended difference. If the outputs are not
equivalent under the rubric, stop and report rather than proceed.

## Freezing

At authorization, record the corpus file hashes and the base commit in the
campaign record. Any later edit voids the comparison.
