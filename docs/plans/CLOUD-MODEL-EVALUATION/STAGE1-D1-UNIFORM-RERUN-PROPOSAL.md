# Stage 1 uniform D1 rerun — proposal

Status: **proposal only. Not authorized. No execution is authorized by this
document.** Stage 2 and Stage 3 remain unauthorized.

## 1. Why this exists

Stage 1 produced seven D1 (`SMK-IMP-01`) outcomes under two incompatible harness
configurations and four distinct failure causes:

| Model | Stage 1 D1 disposition | Comparable? |
| --- | --- | --- |
| `beam:cloud` | no governed mutation (17 requests) | no — pre-`lanea-validation-v1` |
| `deepseek-v4-pro:cloud` | mutation made; gate failed on unconfigured validation | no — harness |
| `deepseek-v4.1-flash:cloud` | empty provider response | no — pre-remediation |
| `glm-5.3-flash:cloud` | revision-2 request cap exhausted (24/24) | no — workload budget |
| `gpt-oss:120b-cloud` | empty response; exact usage unavailable | no — evidence |
| `inkling-2-small:cloud` | no governed mutation (8/24 requests) | yes |
| `nemotron-3-super:cloud` | asked for clarification (2/24 requests) | yes |

No D1 ranking is published. A rerun under one harness configuration would give
every model the same validation policy, the same request allowance, and the same
accounting.

## 2. Is it required before Stage 2 candidate selection?

**No.** Stage 2 measures D1 again on two screening workloads (`S2-IMP-01`,
`S2-IMP-02`) for every model under a single harness configuration, so Stage 2
produces comparable D1 evidence on its own. This rerun would only:

1. fill the Stage 1 D1 cell, and
2. act as a cheap pre-screen if the operator wants a D1 gate before spending
   Stage 2 budget.

It does **not** change which six models are eligible for Stage 2 (that is fixed
by the Stage 1 exclusion criteria: `beam:cloud` is excluded under E2/E3).

## 3. Scope

One execution per eligible model on `SMK-IMP-01`, corpus
`evals/cloud-model-v2` @ `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`,
harness configuration revision `lanea-validation-v1`:

1. `deepseek-v4-pro:cloud`
2. `glm-5.3-flash:cloud`
3. `inkling-2-small:cloud`
4. `nemotron-3-super:cloud`
5. `deepseek-v4.1-flash:cloud`
6. `gpt-oss:120b-cloud`

`beam:cloud` is excluded from all later stages under E2/E3 and is not re-run.

Variants:

- **Seven-model variant** (if the operator wants the excluded model re-measured
  for completeness): add `beam:cloud`. This does not change candidate selection.
- **D1-only rerun of the five pre-remediation models:** smaller
  (5 executions) but leaves `inkling`/`nemotron` measured in a different batch;
  not recommended, because batch/time conditions would differ.

Limits are unchanged from revision 2: 24 requests, 150,000 input tokens, 40,000
output tokens, 1,800 s. Do not raise them.

## 4. Incremental resource requirements

### 4.1 Six-model variant (recommended if authorized)

Per execution: 24 requests, 190,000 tokens, 1,800 s. Cost at the frozen list
price:

| Model | Requests | Tokens | Estimated cost |
| --- | --- | --- | --- |
| `deepseek-v4-pro:cloud` | 24 | 190,000 | $0.3564 |
| `glm-5.3-flash:cloud` | 24 | 190,000 | $0.0425 |
| `inkling-2-small:cloud` | 24 | 190,000 | $0.0850 |
| `nemotron-3-super:cloud` | 24 | 190,000 | $0.0263 |
| `deepseek-v4.1-flash:cloud` | 24 | 190,000 | $0.0930 |
| `gpt-oss:120b-cloud` | 24 | 190,000 | $0.0465 |
| **Incremental** | **144** | **1,140,000** | **$0.6497** |

### 4.2 Cumulative ceilings required

| Field | Stage 1 final | Incremental | Required | Proposed ceiling |
| --- | --- | --- | --- | --- |
| Execution attempts | 27 | 6 | 33 | **33** |
| Provider requests | 171 | 144 | 315 | **320** |
| Tokens | 830,876 | 1,140,000 | 1,970,876 | **2,200,000** (unchanged) |
| Estimated cost | $0.4603 | $0.6497 | $1.1100 | **$1.25** |
| Wall clock | 9m 4s | ≈3h | ≈3h 10m | **5h 30m** (unchanged) |
| Concurrency | N=1 | — | — | **N=1** |

The token and wall-clock ceilings already cover the rerun; the attempt, request,
and cost ceilings must increase. The cost increase is driven by
`deepseek-v4-pro` (57% of the incremental reservation).

### 4.3 Seven-model variant

| Field | Incremental | Required | Proposed ceiling |
| --- | --- | --- | --- |
| Execution attempts | 7 | 34 | 34 |
| Provider requests | 168 | 339 | 345 |
| Tokens | 1,330,000 | 2,160,876 | 2,200,000 |
| Estimated cost | $0.6844 | $1.1447 | $1.30 |
| Wall clock | ≈3.5 h | ≈3h 40m | 5h 30m |

## 5. Execution command (after authorization and merge)

```bash
go build -o /tmp/cloud-eval-bin-v4/cloudmodeleval ./cmd/cloudmodeleval
go build -o /tmp/cloud-eval-bin-v4/sop ./cmd/sop
shasum -a 256 /tmp/cloud-eval-bin-v4/cloudmodeleval /tmp/cloud-eval-bin-v4/sop

SOP_CLOUD_EVAL_AUTHORIZED=1 /tmp/cloud-eval-bin-v4/cloudmodeleval \
  -stage smoke -allow-live \
  -corpus evals/cloud-model-v2 \
  -pricing evals/cloud-model-v2/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -sop-binary /tmp/cloud-eval-bin-v4/sop \
  -source-revision <this-proposal-merge-commit> \
  -execution-limit 33 -request-limit 320 -token-limit 2200000 \
  -cost-limit 1.25 -wall-limit 5h30m \
  -history docs/reports/evidence/cloud-model-stage1/historical-attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v2/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v3/scope-a/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v3/scope-b/attempts-smoke.jsonl \
  -corrections docs/reports/evidence/cloud-model-stage1/corrections.jsonl \
  -history-corpus-digest 4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09 \
  -pairs deepseek-v4-pro:cloud:SMK-IMP-01,glm-5.3-flash:cloud:SMK-IMP-01,inkling-2-small:cloud:SMK-IMP-01,nemotron-3-super:cloud:SMK-IMP-01,deepseek-v4.1-flash:cloud:SMK-IMP-01,gpt-oss:120b-cloud:SMK-IMP-01 \
  -out /tmp/cloud-model-eval-stage1-v4-d1
```

Duplicate detection is digest-scoped. The six pairs already have revision-2
records, so the runner will refuse them unless the rerun is attributed to a new
corpus revision. Two acceptable options, both requiring an explicit operator
decision:

1. **New corpus revision (v3)** that changes only the `SMK-IMP-01` limit
   *identity* — for example documenting the same limits as a revision marker —
   producing a new digest and leaving v1/v2 byte-identical. This keeps the
   duplicate guard meaningful.
2. **An explicit rerun override** in `cloudmodeleval` (a new flag) that permits
   a digest-attributed re-execution and records the rerun reason. This is a code
   change and needs its own review.

The proposal does not choose between them; both preserve the rule that the same
pair is never silently executed twice under one digest. Until one is approved,
the rerun cannot be dispatched, and that is the intended fail-closed behavior.

## 6. Reporting

- Publish the six D1 outcomes as their own batch, attributed to the new corpus
  revision or override reason, under `harness_config_revision =
  lanea-validation-v1`.
- Do **not** replace or delete the Stage 1 D1 records; report them as superseded
  for comparative purposes only.
- Recompute cumulative resource totals; do not reset consumption.
- Publish a D1 comparative table only if all six ran under the same harness
  configuration and the same corpus digest.

## 7. Operator decision required

```text
Stage 1 uniform D1 rerun authorization (optional)

Operator: ______________________   Date: ____________

[ ] Authorize the six-model D1 rerun (33 attempts / 320 requests / 2,200,000 tokens / $1.25 / 5h30m)
[ ] Authorize the seven-model variant   (34 attempts / 345 requests / 2,200,000 tokens / $1.30 / 5h30m)
[ ] Do not authorize; proceed to Stage 2 (Stage 2 re-measures D1 under one harness)

Chosen rerun-attribution mechanism:
[ ] new corpus revision      [ ] explicit rerun override (code change + review)

Signature: ______________________
```

Stage 2 and Stage 3 remain unauthorized.
