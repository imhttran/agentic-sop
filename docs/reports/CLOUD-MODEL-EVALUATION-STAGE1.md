# Cloud model evaluation — Stage 1 results (partial, blocked)

Status: **partial, not complete.** The authorized Stage 1 resume executed 13 of
the 21 planned workload executions and stopped on an evidence-integrity blocker.
Remediation is proposed in
[STAGE1-D1-RECOVERY.md](../plans/CLOUD-MODEL-EVALUATION/STAGE1-D1-RECOVERY.md).
No Stage 2 or Stage 3 work was performed. No model default, routing, decision
adapter, JEV, MAOP-005, Semantic Routing Stage 0, schema, orchestration, or
`.env` setting was changed.

- Source revision: `2fdce7fe73b9faf6150eafe25ea8658b12191360`
- Harness binary SHA-256: `8d9dace01d7551239493eda69b114459d572f1435da0f2039e4ca8b199bd9e2c`
- Child `sop` SHA-256: `3b8d41168dd54e66e56a4184c171ff7becaec2e44f5e445ebe7f8af5a2d771c2`
- Harness and child VCS revisions both `2fdce7fe…`; `binary.json` `verified: true`
- Corpus: `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
  (unchanged)
- Pricing blob: `a4803ceef9283a5e06ae3d5cac8cbc28461f2f71` (unchanged)

Artifacts (durable copies in
`docs/reports/evidence/cloud-model-stage1/`):

- Historical failed attempt (preserved): `/tmp/cloud-model-eval-stage1-20261208`
  and `historical-attempts-smoke.jsonl`, `historical-summary-smoke.json`.
- Stage 1 resume: `/tmp/cloud-model-eval-stage1-20261208-resume` and
  `attempts-smoke.jsonl`, `summary-smoke.json`, `run-smoke.json`, `binary.json`.

## 1. Execution ledger

| Item                | Value                                                       |
| ------------------- | ----------------------------------------------------------- |
| Historical attempts | 1 (`SMK-IMP-01`, `beam:cloud`, pre-dispatch config failure) |
| New attempts        | 13                                                          |
| Total attempts      | 14 of 22                                                    |
| Model requests      | 48 of 150                                                   |
| Tokens              | 158,046 of 2,400,000                                        |
| Estimated cost      | $0.1020 of $1.20                                            |
| Wall clock          | 298,903 ms new + 75 ms historical                           |
| Accepted            | 4                                                           |
| Failed (acceptance) | 3                                                           |
| Errored             | 6                                                           |
| Remaining attempts  | 8                                                           |
| Remaining requests  | 102                                                         |
| Remaining tokens    | 2,241,954                                                   |
| Remaining cost      | $1.0980                                                     |

The stop occurred on `nemotron-3-super:cloud` `SMK-IMP-01` with an absent child
usage report. The harness stops rather than settling unknown consumption as
zero. The remaining eight planned executions were not dispatched.

## 2. Workload matrix

`ACCEPT` = deterministic acceptance passed. `FAIL` = acceptance failed. `ERROR` =
execution or evidence failure. `NOT RUN` = not dispatched.

| Model                       | D1 implementation                                                      | D3 review                              | D5 tool                        |
| --------------------------- | ---------------------------------------------------------------------- | -------------------------------------- | ------------------------------ |
| `beam:cloud`                | ERROR — 8/8 request cap                                                | ACCEPT — recall 1.0, precision 1.0     | ERROR — empty model output     |
| `deepseek-v4-pro:cloud`     | ERROR — 8/8 request cap                                                | FAIL — recall 0.5, precision 0.5, fp 1 | FAIL — required tools not used |
| `glm-5.3-flash:cloud`       | ERROR — 8/8 request cap                                                | ACCEPT — recall 1.0, precision 1.0     | ACCEPT                         |
| `inkling-2-small:cloud`     | ERROR — 8/8 request cap                                                | ACCEPT — recall 1.0, precision 1.0     | FAIL — answer incorrect        |
| `nemotron-3-super:cloud`    | ERROR — plan validation; usage absent (child evidence: 8/8 dispatched) | NOT RUN                                | NOT RUN                        |
| `deepseek-v4.1-flash:cloud` | NOT RUN                                                                | NOT RUN                                | NOT RUN                        |
| `gpt-oss:120b-cloud`        | NOT RUN                                                                | NOT RUN                                | NOT RUN                        |

Acceptance: 4 / 13 new attempts. This is not a comparative result; see §4.

## 3. Blocking findings

### 3.1 D1 per-workload request limit is incompatible with Lane A

All four completed Lane A executions (`beam`, `deepseek-v4-pro`, `glm`,
`inkling`) hit the frozen workload limit of **8 requests** and exited with
`request budget exceeded: 8 of 8 requests dispatched`. The child traces show
productive work being cut off mid-lifecycle:

- `glm`: read two files, wrote `client.go` and `client_test.go`, then hit the cap.
- `inkling`: read, wrote, observed a failed mutation, rewrote, then hit the cap.
- `deepseek-v4-pro`: discovery only, then hit the cap.
- `beam`: two agent calls, then hit the cap.

This is a **harness/workload-limit incompatibility**, not a model-quality
result. The SOP implementation lifecycle needs more than eight requests for
plan + implement + review. The frozen corpus's D1 `limits.requests = 8` makes
the implementation dimension untestable as designed.

### 3.2 Zero-dispatch classification defect on `nemotron-3-super`

The nemotron D1 record is `failure_class=config`, `zero_dispatch=true`,
`requests=0`, `tokens=0`. The child output shows the plan stage dispatched
**8 requests** (`request budget exceeded: 8 of 8 requests dispatched`) before
the plan validation failed, and the child omitted the `tokens` object. The
harness inferred zero dispatch from the absent report, which contradicts the
child evidence and the rule that zero is recorded only when no dispatch is
established. This record must be treated as **usage unavailable**, not zero
dispatch, and the classifier needs a deterministic fix.

### 3.3 Remaining matrix cannot be resumed mid-model

The stop left 8 planned executions: nemotron D3/D5 and all of
`deepseek-v4.1-flash` and `gpt-oss:120b`. The harness resumes at model
granularity, so re-running nemotron would re-attempt D1 and stop again. Running
the remaining workload IDs exactly requires a workload-selection capability or a
new Stage 1 attempt; neither is authorized by the current packet.

## 4. Stage 2 eligibility

**No model is eligible for Stage 2 advancement from this partial run.**

- D1 is invalid for every model because of the 8-request cap.
- Three models have no data at all.
- The D3/D5 sample is one workload per dimension per model; it cannot establish
  superiority.

Preliminary read-only observations, explicitly not a recommendation:

- `glm-5.3-flash` is the only model with both D3 and D5 accepted.
- `beam` accepts D3 but returns empty D5 output.
- `inkling-2-small` accepts D3 but fails D5 on answer correctness.
- `deepseek-v4-pro` fails both D3 and D5 on this sample.

## 5. Required operator decisions

1. **D1 limit.** Authorize a frozen-corpus revision raising the D1
   `limits.requests` (for example 24) and a new corpus hash, or declare D1 out
   of scope for Stage 1 and base Stage 2 eligibility on D3/D5 only.
2. **Zero-dispatch fix.** Authorize a deterministic classifier fix: an absent
   usage report with evidence of dispatched requests is `usage unavailable`,
   never zero. The nemotron record is reclassified in a corrected ledger; the
   original artifact is not overwritten.
3. **Remaining matrix.** After the D1 decision, authorize the remaining
   executions. Running exactly the eight remaining planned workloads requires a
   workload-selection capability; otherwise a new Stage 1 attempt and attempt
   ceiling are required.
4. **Attempt ceiling.** The remaining eight attempts fit the current 22-attempt
   ceiling only for the eight unrun workloads. Re-running D1 for all models
   would require a new amendment.

## 6. Limitations

- No statistical superiority claim is made; one workload per dimension per model
  is a smoke signal only.
- Lane A measurements include the request cap, so D1 cost/token figures reflect
  truncated lifecycles, not complete implementations.
- Cached-input tokens remain unavailable and are not discounted.
- The historical configuration failure and the nemotron plan-stage failure are
  harness/lifecycle findings, not model-quality verdicts.
