# MAOP-005 campaign authorization packet

Status: **prepared, not authorized.** This packet does not authorize execution.
Nothing runs until the operator signs it and the campaign is separately
authorized.

## Scope

A measured benefit study comparing:

- **A/B (analysis):** serial single-task analysis (A-analysis) vs bounded parallel
  analysis at N=2 (B), over the six frozen analysis workloads.
- **A/C (implementation):** serial lifecycle (A) vs serial isolated mutating worker
  with park-and-report, manual integration, and operator verification (C), over the
  four frozen implementation workloads.

A/B and A/C are reported separately. B and C are never treated as equivalent
outcomes; C's end-to-end time includes manual integration and operator
verification.

## Inputs

- Corpus: `evals/maop-005/analysis/PLAN.md`, `evals/maop-005/implementation/*.md`.
- Pinned config: `PINNED-CONFIG.md` (tool/ollama/deepseek-v4.1-flash:cloud; base
  commit recorded at authorization).
- Worksheet: `MEASUREMENT-WORKSHEET.md` (see the file for columns/formulas).
- Independent assessment: `INDEPENDENT-ASSESSMENT.md`.
- Resource estimates: `RESOURCE-ESTIMATES.md`.

## Provisional items to freeze before execution

- **M5 (provisional):** exact token, wall-clock, and compute budgets.
- **M9 (provisional):** exact numerical thresholds (the operator's proposed
  thresholds below are the starting point).

## Proposed thresholds

- Zero observed security violations.
- Zero observed false lifecycle completions.
- Zero lost work product or evidence.
- A/B: no observed quality regression.
- A/B: at least 20% median wall-clock improvement.
- A/B: no more than 10% median token overhead.
- A/C: no observed authoritative completion-rate regression.
- A/C: at least 15% median end-to-end improvement or independently verified
  containment benefit.

## Pre-execution gates

1. M14 instrumentation merged and its metrics/trace verified on a sample.
2. Pre-campaign equivalence gate passes (S001 serial vs parallel outputs equivalent
   under the rubric).
3. Corpus hashes and base commit frozen.
4. Budgets (M5) and thresholds (M9) frozen.
5. Independent assessor and arm-C integration timer designated.

## Stop conditions

Stop and report if: any security violation, false completion, or work-product loss
is observed; the equivalence gate fails; the endpoint saturates or memory pressure
invalidates the block; or a material budget is exhausted before the block completes.

## Record

The operator writes the result to `docs/reports/MAO-BENEFIT-MEASUREMENT.md`,
naming the workload, provider, model, budget, repetitions, cache conditions, and
all outcomes (including failed, cancelled, parked, and unknown).

## What this packet does not authorize

MAOP-005 production implementation, default-on orchestration, MAO-008, concurrent
mutating execution, automatic integration, durable dispatch binding, multi-active
resume, or any routing/JEV/adaptive-routing/Semantic Routing Stage 0/schema change.
