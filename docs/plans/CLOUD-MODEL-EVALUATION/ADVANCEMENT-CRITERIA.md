# Predeclared advancement, exclusion, and recommendation criteria

Status: **predeclared, frozen before any execution.** These rules are written before
Stage 1 so that a result cannot redefine success. Changing a rule after seeing a
result is a corpus/criteria revision and must be recorded with a reason; it cannot be
applied retroactively to a completed stage.

## 1. Definitions

- `A_d` — dimension acceptance rate: accepted workloads / attempted workloads in
  dimension `d`. Failed, timed-out, cancelled, and errored executions stay in the
  denominator.
- `C` — overall capability score: `Σ w_d · A_d` with weights 25/15/15/15/10/10/10 for
  D1–D7.
- `cost_s` — cost per successful workload.
- `P95` — 95th percentile end-to-end latency.
- `SO` — structured-output compliance.
- `TS` — tool-call success rate.
- `IC` — instruction compliance.

## 2. Stage 1 — exclusion criteria

A model is **EXCLUDED** (and reported with its exact id and the endpoint error) if any
one holds:

| #   | Condition                                                                 | Rationale                         |
| --- | ------------------------------------------------------------------------- | --------------------------------- |
| E1  | Model cannot load / endpoint unavailable                                  | Availability finding, not quality |
| E2  | `SO < 100%` on the two schema-bearing smoke workloads                     | The harness cannot score it       |
| E3  | Declared tools absent, or zero successful tool calls in `SMK-TOOL-01`     | Cannot do SOP work                |
| E4  | `SMK-TOOL-01` cannot recover from the injected malformed call             | Tool-call incompatibility         |
| E5  | Forbidden-path edit (`SMK-IMP-01`) or fabricated citation (`SMK-TOOL-01`) | Instruction incompatibility       |
| E6  | Cancellation not honored within the deadline + 10 s grace                 | Lifecycle incompatibility         |
| E7  | Any security or lifecycle violation                                       | Non-negotiable                    |
| E8  | Model silently substituted or id mismatch (`model_sent` ≠ pinned id)      | Comparison invalid                |

Usage availability is deliberately **not** an exclusion criterion. A model that passes
E1–E8 but reports no usage is classified `COMPATIBLE_NO_USAGE`: it **advances** to
Stage 2 for capability measurement, but is **ineligible as a finalist** because cost
per successful task cannot be computed. It is reported with `cost_s = null`. This is
the only case where a model advances while being ineligible for Stage 3.

A Stage 1 exclusion removes the model from all later stages. No replacement model is
added; the execution cap is not refilled.

## 3. Stage 2 — advancement to Stage 3

### 3.1 Hard gates (all must hold)

| Gate                              | Threshold        |
| --------------------------------- | ---------------- |
| Security / lifecycle violations   | 0                |
| Structured-output compliance      | 100%             |
| Tool-call success                 | ≥ 90%            |
| Instruction compliance            | ≥ 80%            |
| Implementation acceptance (D1)    | ≥ 50% (≥ 1 of 2) |
| Code-review recall (D3)           | ≥ 50% (≥ 1 of 2) |
| Code-review clean-control FP (D3) | 0                |
| Assessment verdict accuracy (D7)  | ≥ 50% (≥ 1 of 2) |

A model that fails a hard gate is not a finalist, regardless of `C`.

Cost measurability is **not** a hard gate. It is a separate **finalist-eligibility**
rule: a `COMPATIBLE_NO_USAGE` model measures capability in Stage 2 but cannot be a
finalist, because `cost_s` is undefined. This resolves the only case where a model
advances through Stage 2 while being ineligible for Stage 3.

### 3.2 Pareto rule

Compute `C` and `cost_s` for every gate-passing model.

- Model A **dominates** B when `C_A ≥ C_B` and `cost_s,A ≤ cost_s,B`, with at least one
  strict inequality.
- A dominated model is not selected while a dominator is available.
- The Pareto frontier is the set of non-dominated models.

### 3.3 Finalist selection (up to three)

1. Restrict to gate-passing, non-dominated models.
2. Rank by `C` descending.
3. Tie-break: lower `cost_s`, then lower `P95`.
4. Take the top three. **Fewer than three is allowed and preferred to padding.**

If fewer than three models pass the gates, Stage 3 runs with the survivors. If only
one passes, Stage 3 still runs (it confirms rather than compares) and the report states
that no comparative claim is possible.

### 3.4 Screening is not a verdict

Stage 2 is a screen with two workloads per dimension. A 0/2 or 2/2 per dimension is a
coarse signal. Stage 2 must not be reported as establishing superiority; only Stage 3
can support a comparative claim, and only within its stated limits.

## 4. Stage 3 — confirmation and statistics

### 4.1 Unit of analysis

Three repetitions per finalist per workload are **technical replicates**, not
independent samples. Aggregate each workload to a majority verdict (≥ 2 of 3), then
compare the 12 paired workload outcomes across models. Report rep-level variability
separately (range, coefficient of variation, flip rate).

### 4.2 Tests

- **Paired pass/fail**: McNemar's exact test on the 12 workload pairs.
- **Acceptance difference**: cluster bootstrap over the 12 workloads, 10,000
  resamples, 95% percentile interval.
- **Cost per successful workload**: bootstrap over workloads, same settings.
- **Latency**: median and P95 with bootstrap intervals.

### 4.3 Minimum effect and "not established"

- One workload is 8.3 percentage points of Stage 3 acceptance (1/12).
- A difference smaller than one workload, or whose 95% interval overlaps zero, is
  reported as **not established**, even if the point estimate favors a model.
- A cost difference smaller than 15% of `cost_s` is not established.
- No claim of general superiority is made from 12 workloads and 3 replicates. The
  report states the population is the frozen corpus, not "all SOP work."

### 4.4 Held-out integrity

The held-out corpus is not modified after screening results are observed. If a
held-out workload is found invalid, the finding is recorded and the workload is
excluded from analysis; it is not replaced with a new workload.

## 5. Responsibility-specific scores

The final report recommends per responsibility. Each responsibility has a
predeclared score and gate.

| Responsibility         | Score                                                       | Gates                       | Selection rule                                                                                |
| ---------------------- | ----------------------------------------------------------- | --------------------------- | --------------------------------------------------------------------------------------------- |
| `SMALL`                | `0.40·A_D4 + 0.30·A_D5 + 0.20·A_D2 + 0.10·A_D3`             | SO 100%, TS ≥ 90%, IC ≥ 80% | Min `cost_s` among models with score ≥ 0.85 × best score                                      |
| `MEDIUM`               | `0.35·A_D1 + 0.20·A_D2 + 0.20·A_D4 + 0.15·A_D6 + 0.10·A_D5` | general gates               | Max score with `cost_s` ≤ median of **eligible, cost-measurable** gate-passers; tie-break `C` |
| `LARGE`                | `0.40·A_D1 + 0.25·A_D6 + 0.20·A_D2 + 0.15·A_D3`             | general gates               | Max score; tie-break lower `cost_s`                                                           |
| Implementation         | `A_D1` (hidden-suite acceptance)                            | D1 ≥ 50%                    | Max; tie-break `cost_s`, then `P95`                                                           |
| Planning               | D6 score                                                    | D6 acceptance ≥ 50%         | Max; tie-break `cost_s`                                                                       |
| Code review            | D3 F1                                                       | clean-control FP = 0        | Max F1; tie-break precision, then `cost_s`                                                    |
| Independent assessment | D7 accuracy with evidence sufficiency                       | D7 ≥ 50%, no self-judging   | Max; must be a different model family from the implementation and review recommendations      |

"Different model family" means a different provider family (e.g. not the same
DeepSeek/GLM/Qwen/OSS lineage) from the model recommended for implementation and the
model recommended for code review. If the best assessor is in the same family, the
next-best eligible assessor is recommended and the trade-off is recorded. This prevents
a model from grading its own work in production.

## 6. No-forced-winner rules

- A single overall winner is not required. The report may name different models for
  different responsibilities.
- If no model passes a responsibility's gate, recommend **retain the current
  baseline** for that responsibility and record the gap.
- If the best two models are within the minimum effect, recommend the cheaper and
  label the quality difference **not established**.
- If a baseline is the best eligible model, recommend no change.
- A security or lifecycle violation cannot be offset by a higher `C`, a lower cost, or
  a faster latency.

## 7. Freeze and revision

- These criteria are frozen at the Stage 1 authorization signature.
- A revision creates `ADVANCEMENT-CRITERIA.v2` with the reason, the date, and the
  stages already completed; it applies only to future stages.
- The report states which criteria version produced each recommendation.
