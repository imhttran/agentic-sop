# Proposed final report format

Status: **format proposal.** The report is written only after Stage 3 completes and the
operator authorizes publication. It is filed at
`docs/reports/CLOUD-MODEL-EVALUATION.md`.

Rules for the report:

- Recommend separately for each responsibility. Do not force one overall winner.
- State `not established` wherever the predeclared minimum effect or confidence
  interval is not met.
- Every number is traceable to an artifact path and a corpus hash.
- Failed, excluded, unavailable, and cancelled outcomes are reported, never dropped.
- A security or lifecycle violation is reported prominently and cannot be offset.

## 1. Template

```markdown
# Cloud model evaluation — final report

Status: <complete | partial: stages run>
Base commit: <sha>
Corpus: evals/cloud-model @ sha256:<hash>
Pricing: pricing.json @ sha256:<hash>
Criteria version: <n>
Criteria: docs/plans/CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md
Plan: docs/plans/PLAN-CLOUD-MODEL-EVALUATION.md

## 1. Executive summary

- What was evaluated, under which pinned configuration, for how many executions.
- The per-responsibility recommendations (one line each; link to §7).
- The strongest and weakest evidence.
- What is explicitly _not_ established.

## 2. Method

- Model set with exact ids and digests.
- Stages, execution counts, repetitions.
- Pinned provider, endpoint, harness, decoding, context, budgets.
- Unsupported parameters recorded.
- Corpus freeze and held-out sealing.
- Ordering, counterbalancing, cache conditions.
- Independent assessment procedure and adjudicators.

## 3. Availability and compatibility

- Per model: loaded / unavailable, error text, excluded or compatible.
- Structured output, tools, usage reporting, cached-input reporting.
- Any silent substitution or id mismatch.

## 4. Capability results

Per dimension D1–D7:

| Model | Attempted | Accepted | Acceptance | Score | Notes |
| ----- | --------- | -------- | ---------- | ----- | ----- |

Plus the dimension-specific tables:

- D1: hidden-suite pass rate, regression rate, scope violations.
- D2: facts resolved, citations valid, fabrications.
- D3: recall, precision, F1, false positives, clean-control FP.
- D4: schema compliance, forbidden-path violations, abstention correctness.
- D5: tool-call success, required-sequence completion, loop iterations.
- D6: rubric criteria pass, task count, dependency completeness.
- D7: verdict accuracy, evidence sufficiency, false acceptance/rejection.

## 5. Reliability

- Task acceptance rate with denominator.
- Tool-call success rate.
- Structured-output compliance.
- Retries, fallbacks, cancellations.
- Failure taxonomy counts (timeout, schema, tool, provider, budget, security).
- Any security or lifecycle violation, with the model and workload named.

## 6. Cost and tokens

| Model | Input | Cached input | Output | Requests | Tool loops | Cost/workload | Cost/success |
| ----- | ----- | ------------ | ------ | -------- | ---------- | ------------- | ------------ |

- `cost/success` reported as undefined when there are zero acceptances.
- Unavailable usage reported as `null`, with the count; never as zero.
- Cache applied only where reported; state `cache_applied` per model.
- Price period (peak/off-peak) stated; never blended.

## 7. Latency

| Model | Median | P95 | Slowest workload |
| ----- | ------ | --- | ---------------- |

Provider latency and end-to-end latency reported separately.

## 8. Capability vs cost Pareto

Table and figure. Capability on one axis, cost per successful workload on the other.
Mark the frontier and every dominated model. Do not draw a single ranking line.

| Model | Capability C | Cost/success | Frontier | Dominated by |
| ----- | ------------ | ------------ | -------- | ------------ |

## 9. Stage 3 paired comparisons

For each finalist pair:

| Comparison | Workload wins | Δ acceptance | 95% CI | McNemar p | Established? |
| ---------- | ------------- | ------------ | ------ | --------- | ------------ |

- Rep-level variability: range, coefficient of variation, verdict flips.
- One workload = 8.3 percentage points; state this beside every delta.
- Report `not established` where the interval overlaps zero or the effect is below the
  predeclared minimum.

## 10. Statistical limitations

- 12 held-out workloads, 3 technical replicates; the population is the corpus.
- Technical replicates are not independent samples.
- Coarse per-dimension screening (2 workloads) is not a verdict.
- Served artifacts differ in size and quantization; this is a comparison of served
  models, not of notional base models.
- Decoding was not tuned per model.
- Cloud cache and rate-limit behavior is not fully observable.
- Any other limitation actually encountered.

## 11. Recommendations by responsibility

| Responsibility                 | Recommended model | Evidence | Runner-up | Confidence | Fallback if unavailable |
| ------------------------------ | ----------------- | -------- | --------- | ---------- | ----------------------- |
| SMALL                          |                   |          |           |            |                         |
| MEDIUM                         |                   |          |           |            |                         |
| LARGE                          |                   |          |           |            |                         |
| Implementation                 |                   |          |           |            |                         |
| Planning                       |                   |          |           |            |                         |
| Code review                    |                   |          |           |            |                         |
| Independent quality assessment |                   |          |           |            |                         |

For each row:

- The selection rule applied (ADVANCEMENT-CRITERIA §5).
- The gate that the model met.
- `not established` if the margin is below the minimum effect.
- `retain baseline` if no candidate met the responsibility gate.
- For independent assessment, the family-diversity constraint and the excluded
  same-family alternative.

## 12. Security and governance

- Zero-violation statement or the violations found.
- Isolation, network restriction, no-publication confirmation.
- Confirmation that CLEF, Pplx, routing, JEV, adaptive routing, Semantic Routing
  Stage 0, MAOP-005, schema, and orchestration defaults are unchanged.

## 13. Limitations and open questions

- What the evaluation cannot answer.
- What would need a larger corpus or a longer run.
- Which measurements were unavailable.

## 14. Evidence manifest

| Artifact | Path | sha256 |
| -------- | ---- | ------ |

Include the corpus manifest, pricing file, stage summaries, attempts JSONL, and
adjudication records.

## 15. Change control

- No production model assignment was changed by this evaluation.
- Any adoption is a separate operator decision with its own change and review.
- The evaluation may recommend a model without authorizing its adoption.
```

## 2. Recommendation rules (restated)

The report applies the predeclared rules from
[ADVANCEMENT-CRITERIA.md](ADVANCEMENT-CRITERIA.md) §5:

- `SMALL`: cheapest model that clears the SMALL gate and has `score ≥ 0.85 × best
SMALL score` (equivalent to within 15% of the best).
- `MEDIUM`: best MEDIUM score at or below median cost among gate-passers.
- `LARGE`: best LARGE score, cost as tie-break.
- Implementation: highest hidden-suite acceptance.
- Planning: highest D6 score.
- Code review: highest D3 F1 with zero clean-control false positives.
- Independent assessment: highest D7 accuracy, from a different model family than the
  implementation and review recommendations.

If a responsibility has no eligible model, the report recommends retaining the current
baseline and records the gap. It does not promote a model that failed a gate.

## 3. What the report must not do

- It must not name a single overall winner.
- It must not upgrade a `not established` difference into a recommendation on
  rhetorical grounds.
- It must not present a list price as a measured bill.
- It must not hide an excluded model or a failed execution.
- It must not recommend a model for independent assessment that could be grading its
  own family's work.
- It must not imply that a recommendation changes a default; adoption is separate.
