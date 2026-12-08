# Stage 1 D1 recovery and revised allocation

Status: **prepared, not authorized.** No live inference is authorized by this
document. It records the reconciliation, the revision-2 corpus, the exact
recovery matrix, and the revised resource ceilings for operator signature.

## 1. Root cause

### 1.1 D1 request allowance

Revision 1 set `SMK-IMP-01` `limits.requests = 8`. That limit counts every
provider request in the mutating lifecycle: PLAN, each IMPLEMENT/tool turn, and
REVIEW. All four Lane A executions that reached the child hit the cap:

| Model | Observed work before the cap | Requests |
| --- | --- | --- |
| `glm-5.3-flash` | read `client.go`, read `client_test.go`, wrote both | 8 |
| `inkling-2-small` | read two files, wrote, observed a failed mutation, rewrote | 8 |
| `deepseek-v4-pro` | discovery only | 8 |
| `beam` | two agent calls | 8 |

These outcomes are **workload-budget-incompatible**, not comparative
model-quality failures. They are excluded from D1 ranking.

### 1.2 Zero-dispatch misclassification

`nemotron-3-super` D1 returned no `tokens` object. The classifier treated the
absent report as zero dispatch, but the child trace is affirmative:

```text
sop-ollama-agent: trace: 7 turns
  PLAN DISCOVERY #1 narrate [ok]
  ... #7 narrate [ok]
run: plan: agent: request budget exceeded: 8 of 8 requests dispatched
```

The corrected accounting is: **8 requests dispatched; tokens and cost
unavailable** (not zero). The classifier now requires affirmative zero-dispatch
evidence; a known dispatch can never be zero, and unknown usage is bounded, not
counted as zero.

## 2. Corrected historical ledger

The original artifacts are unchanged. Corrections are additive
(`docs/reports/evidence/cloud-model-stage1/corrections.jsonl`).

| Item | Corrected value |
| --- | --- |
| Attempts | 14 |
| Requests | 56 (48 measured + 8 corrected) |
| Known input / output tokens | 99,050 / 58,996 |
| Unknown-usage attempts | 1 |
| Input / output token upper bound | 199,050 / 108,996 |
| Known cost | $0.1020 |
| Cost upper bound | $0.1920 |
| Wall clock | 4m 58.978s |
| Corrections applied | 2 |

The correction records:

1. `beam:cloud` original attempt — pre-dispatch configuration failure, zero
   dispatch, zero tokens, zero cost.
2. `nemotron-3-super:cloud` attempt — 8 known requests, token and cost upper
   bounds, zero dispatch false, failure class `model`.

## 3. Revision-2 corpus

Proposal: `evals/cloud-model-v2`, digest
`69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`.

Only `SMK-IMP-01` limits change:

| Limit | Revision 1 | Revision 2 |
| --- | --- | --- |
| Requests | 8 | 24 |
| Input tokens | 100,000 | 150,000 |
| Output tokens | 25,000 | 40,000 |
| Wall clock | 1,200 s | 1,800 s |

Fixtures, references, D3/D5, split, model assignments, acceptance criteria, and
pricing are byte-identical. Revision 1 remains at
`4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`.

The 24-request decomposition is documented in
[`evals/cloud-model-v2/REVISION.md`](../../../evals/cloud-model-v2/REVISION.md):
1 PLAN + 12 IMPLEMENT/tool + 1 REVIEW + 8 FIX/tool + 1 FIX review + 1
contingency. It is a policy bound consistent with the traces and the lifecycle's
own 32/24 iteration defaults, not a measured minimum.

The v2 fixtures path is added to the reviewed `security.exclude` list.

## 4. Exact recovery matrix

Thirteen additional executions; all other pairs are already complete and are
not re-run.

### D1 under revision 2 (7)

`beam:cloud:SMK-IMP-01`,
`deepseek-v4-pro:cloud:SMK-IMP-01`,
`glm-5.3-flash:cloud:SMK-IMP-01`,
`inkling-2-small:cloud:SMK-IMP-01`,
`nemotron-3-super:cloud:SMK-IMP-01`,
`deepseek-v4.1-flash:cloud:SMK-IMP-01`,
`gpt-oss:120b-cloud:SMK-IMP-01`

### D3/D5 unchanged (6)

`nemotron-3-super:cloud:SMK-REV-01`,
`nemotron-3-super:cloud:SMK-TOOL-01`,
`deepseek-v4.1-flash:cloud:SMK-REV-01`,
`deepseek-v4.1-flash:cloud:SMK-TOOL-01`,
`gpt-oss:120b-cloud:SMK-REV-01`,
`gpt-oss:120b-cloud:SMK-TOOL-01`

The v1 D3/D5 results for `beam`, `glm`, `inkling`, and `deepseek-v4-pro` are
preserved. The D3/D5 definitions are identical between revisions.

## 5. Revised resource allocation

### Maximum reserved (the binding ceiling)

| Component | Attempts | Requests | Input | Output | Cost | Wall |
| --- | --- | --- | --- | --- | --- | --- |
| Corrected history | 14 | 56 | 199,050 | 108,996 | $0.1920 | 4m 59s |
| D1 revision 2 (7) | 7 | 168 | 1,050,000 | 280,000 | $0.6844 | 3h 30m |
| D3/D5 (6) | 6 | 27 | 360,000 | 66,000 | $0.1086 | 1h 06m |
| **Total reserved** | **27** | **251** | **1,609,050** | **454,996** | **$0.9850** | **4h 41m** |

### Proposed operator ceilings

| Limit | Maximum reserved | Proposed ceiling | Basis |
| --- | --- | --- | --- |
| Execution attempts | 27 | **27** | exact matrix |
| Provider requests | 251 | **275** | +9.6% |
| Input tokens | 1,609,050 | **1,700,000** | +5.7% |
| Output tokens | 454,996 | **480,000** | +5.5% |
| Total tokens | 2,064,046 | **2,200,000** | +6.6% |
| Estimated cost | $0.9850 | **$1.10** | +11.7% |
| Wall clock | 4h 41m | **5h 30m** | +17.4% |
| Concurrency | — | **N=1** | unchanged |

**Expected consumption (estimate, not a cap):** roughly 140–180 requests,
0.8–1.2M tokens, and $0.35–$0.55, driven by D1 completing rather than truncating.
The maximum-reserved column is the authorization basis; the expected figure is
only a planning estimate.

The previous 150-request and $1.20 ceilings are **not** assumed sufficient.
Requests increase because D1 now has 168 reserved requests; cost rises to $0.985
reserved, below $1.20 but above the previous $0.91 modeled Stage 1 cost.

## 6. Resume command

Build both binaries from the remediation merge commit, then:

```bash
SOP_CLOUD_EVAL_AUTHORIZED=1 /tmp/cloud-eval-bin-v2/cloudmodeleval \
  -stage smoke -allow-live \
  -corpus evals/cloud-model-v2 \
  -pricing evals/cloud-model-v2/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -sop-binary /tmp/cloud-eval-bin-v2/sop \
  -source-revision <remediation-merge-commit> \
  -execution-limit 27 -request-limit 275 -token-limit 2200000 \
  -cost-limit 1.10 -wall-limit 5h30m \
  -history /tmp/cloud-model-eval-stage1-20261208/attempts-smoke.jsonl,/tmp/cloud-model-eval-stage1-20261208-resume/attempts-smoke.jsonl \
  -corrections docs/reports/evidence/cloud-model-stage1/corrections.jsonl \
  -history-corpus-digest 4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09 \
  -pairs beam:cloud:SMK-IMP-01,deepseek-v4-pro:cloud:SMK-IMP-01,glm-5.3-flash:cloud:SMK-IMP-01,inkling-2-small:cloud:SMK-IMP-01,nemotron-3-super:cloud:SMK-IMP-01,deepseek-v4.1-flash:cloud:SMK-IMP-01,gpt-oss:120b-cloud:SMK-IMP-01,nemotron-3-super:cloud:SMK-REV-01,nemotron-3-super:cloud:SMK-TOOL-01,deepseek-v4.1-flash:cloud:SMK-REV-01,deepseek-v4.1-flash:cloud:SMK-TOOL-01,gpt-oss:120b-cloud:SMK-REV-01,gpt-oss:120b-cloud:SMK-TOOL-01 \
  -out /tmp/cloud-model-eval-stage1-v2
```

The runner reconciles the corrected history, rejects duplicate pairs, attributes
each record to the v2 digest, and stops on any budget, security, lifecycle, or
evidence-integrity failure.

## 7. Operator authorization packet

```text
Stage 1 revision 2 (D1 recovery) authorization

Operator: ______________________   Date: ____________
Corpus: evals/cloud-model-v2 @ 69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b
Recovery matrix: 13 executions (7 D1 + 6 D3/D5)
Cumulative ceilings:
  execution attempts: 27
  provider requests:  275
  total tokens:       2,200,000
  estimated cost:     $1.10
  wall clock:         5h 30m
  concurrency:        N=1
Historical corrections: corrections.jsonl (additive; original artifacts preserved)
Signature: ______________________
```

Nothing in this document authorizes execution. Stage 2 and Stage 3 remain
unauthorized. No production model, routing, decision-adapter, JEV, MAOP-005,
Semantic Routing Stage 0, schema, orchestration, or `.env` setting is changed.
