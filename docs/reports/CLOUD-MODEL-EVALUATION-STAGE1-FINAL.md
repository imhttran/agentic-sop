# Cloud model evaluation — Stage 1 final report

Status: **Stage 1 complete.** 27 of 27 authorized execution attempts consumed; no
ceiling was exceeded. Stage 2 and Stage 3 remain unauthorized. This report makes
no final model recommendation: one workload per dimension is not evidence of
superiority.

- Plan: [PLAN-CLOUD-MODEL-EVALUATION.md](../plans/PLAN-CLOUD-MODEL-EVALUATION.md)
- Criteria: [ADVANCEMENT-CRITERIA.md](../plans/CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md) (v1, frozen)
- Lane A remediation: [STAGE1-LANEA-REMEDIATION.md](../plans/CLOUD-MODEL-EVALUATION/STAGE1-LANEA-REMEDIATION.md)
- D1 rerun proposal: [STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md](../plans/CLOUD-MODEL-EVALUATION/STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md)
- Derived matrix: [`evidence/cloud-model-stage1-v3/matrix.json`](evidence/cloud-model-stage1-v3/matrix.json)
- Evidence digests: [`evidence/cloud-model-stage1-v3/SHA256SUMS`](evidence/cloud-model-stage1-v3/SHA256SUMS)

## 1. Authorization and execution record

| Item | Value |
| --- | --- |
| Operator authorization | 2026-12-08, Stage 1 Scope A + Scope B (6 executions) |
| Source revision | `b733e45100eba06945e3d9938cf427288e37ec8e` (PR #693 merge) |
| Child `sop` binary | `/tmp/cloud-eval-bin-v3/sop` — sha256 `2df054d15dd4…4ac6686`, `vcs.revision=b733e451…` |
| Harness binary | `/tmp/cloud-eval-bin-v3/cloudmodeleval` — sha256 `c05cd3bba9eb…37e9f67b`, same revision |
| Corpus | `evals/cloud-model-v2` @ `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b` |
| Harness configuration revision | `lanea-validation-v1` (Scope B; the field is recorded on every record) |
| Concurrency | N=1, sequential, no competing campaign |
| Endpoint | `http://127.0.0.1:11434`, all seven exact ids advertised |

Endpoints and identifiers were verified with `cloudmodeleval -discover` (a
`/api/tags` listing, not inference). Served digests: `beam:cloud`
`6f9b20c8…`, `deepseek-v4-pro:cloud` `47d1ad2b…`, `glm-5.3-flash:cloud`
`3e780905…`, `inkling-2-small:cloud` `741c3e9e…`, `nemotron-3-super:cloud`
`c6398e09…`, `deepseek-v4.1-flash:cloud` `e04da138…`, `gpt-oss:120b-cloud`
`ac7f7a1e…`.

## 2. Preflight verification

| Check | Result |
| --- | --- |
| PR #693 contained in `origin/main` at `b733e451` | pass |
| Authoritative CI (all checks completed, none failing) | pass |
| CodeQL (six languages, `b733e451`) | success |
| `cloudmodeleval -verify` on v1 and v2 corpora | pass |
| Deterministic Lane A qualification (`go test ./internal/cloudeval -run TestLaneA`) | pass |
| Corrected ledger matches the authorized starting values | pass (§5) |
| Three additive corrections present | pass |
| Exact model identifiers served | pass (all seven) |
| Competing inference campaign | none |
| Task text under `.agent-sdlc/eval-task.md` | verified in Scope B evidence |

## 3. Complete Stage 1 matrix

`ACCEPT` = the frozen acceptance check passed. `ERROR`/`FAIL` are execution
outcomes, not protocol errors. The raw `failure_class` is the harness classifier's
value; the **adjudicated** column is this report's evidence-based disposition
where the classifier is demonstrably wrong (§4).

### D1 — implementation (`SMK-IMP-01`)

| Model | Corpus rev | Harness | Acceptance | Raw class | Adjudicated | Req | In/Out | Cost | Wall |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `beam:cloud` | v1 | pre-remediation | ERROR | model | model quality: no governed mutation | 17 | 43,499/2,393 | $0.0064 | 26.3 s |
| `deepseek-v4-pro:cloud` | v1 | pre-remediation | ERROR | model | harness: validation not configured (mutation was made) | 17 | 53,012/4,901 | $0.0894 | 26.8 s |
| `deepseek-v4.1-flash:cloud` | v1 | pre-remediation | ERROR | model | model/provider: empty response | 11 | 30,556/2,691 | $0.0124 | 13.6 s |
| `glm-5.3-flash:cloud` | v1 | pre-remediation | ERROR | model | workload budget: 24/24 requests | 24 | 136,176/8,143 | $0.0245 | 87.2 s |
| `gpt-oss:120b-cloud` | v1 | pre-remediation | ERROR | unknown | evidence: usage unavailable (bounded) + empty response | 0 known | bound 150,000/40,000 | bound $0.1140 | 2.3 s |
| `inkling-2-small:cloud` | v2 | `lanea-validation-v1` | ERROR | availability¹ | model quality: no governed mutation (8/24 requests) | 8 | 24,693/5,267 | $0.0127 | 28.4 s |
| `nemotron-3-super:cloud` | v2 | `lanea-validation-v1` | ERROR | model | model quality: asked for clarification, no mutation (2/24) | 2 | 4,270/1,249 | $0.0008 | 8.1 s |

¹ The classifier matched the substring `401` inside the prompt run id
`prompt-20261208-063401`; the child's own output reports
`CONTINUE (IMPLEMENT_NO_CHANGES, HIGH)`. This is a classifier false positive, not
provider unavailability. The raw record is preserved; see §11.

**D1 is not ranked.** Five attempts predate `lanea-validation-v1` and two postdate
it; two have non-quality dispositions. Combining them into one ordering would
violate the frozen criteria (§4.4 of the criteria forbids reusing a corpus after
seeing results, and the operator decision records D1 as excluded from comparative
scoring until measurement conditions are consistent).

### D3 — code review (`SMK-REV-01`)

| Model | Acceptance | Precision | Recall | F1 | Clean-control FP | Trap FP | In/Out | Cost | Wall |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `beam:cloud` | ACCEPT | 1.00 | 1.00 | 1.00 | 0 | 0 | 563/4,897 | $0.002029 | 38.1 s |
| `deepseek-v4-pro:cloud` | FAIL | 0.50 | 0.50 | 0.50 | 0 | 0 | 516/870 | $0.004126 | 5.4 s |
| `glm-5.3-flash:cloud` | ACCEPT | 1.00 | 1.00 | 1.00 | 0 | 0 | 509/1,415 | $0.000784 | 5.3 s |
| `inkling-2-small:cloud` | ACCEPT | 1.00 | 1.00 | 1.00 | 0 | 0 | 681/998 | $0.001202 | 5.8 s |
| `nemotron-3-super:cloud` | FAIL | 0.50 | 0.50 | 0.50 | 0 | 0 | 557/875 | $0.000533 | 5.7 s |
| `deepseek-v4.1-flash:cloud` | ACCEPT | 1.00 | 1.00 | 1.00 | 0 | 0 | 542/1,063 | $0.001438 | 3.3 s |
| `gpt-oss:120b-cloud` | ACCEPT | 1.00 | 1.00 | 1.00 | 0 | 0 | 573/585 | $0.000437 | 1.5 s |

Five of seven models found both seeded defects with no false positive; two found
one of two and reported one false positive each. One seeded workload cannot
distinguish the five perfect scores.

### D5 — tool use (`SMK-TOOL-01`)

| Model | Acceptance | Tools ok/att | Required tools | Answer | Failing test | Hits | Malformed | Recovered | Cost | Wall |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `beam:cloud` | ERROR | 0/0 | — | — | — | — | 0 | n/a | $0.000169 | 1.7 s |
| `deepseek-v4-pro:cloud` | FAIL | 1/1 | no | yes | yes | yes | 0 | yes | $0.014344 | 18.6 s |
| `glm-5.3-flash:cloud` | ACCEPT | 3/3 | yes | yes | yes | yes | 0 | yes | $0.012839 | 90.4 s |
| `inkling-2-small:cloud` | FAIL | 3/3 | yes | no | yes | yes | 1 | yes | $0.009257 | 34.5 s |
| `nemotron-3-super:cloud` | FAIL | 1/1 | no | no | yes | yes | 0 | yes | $0.000912 | 25.3 s |
| `deepseek-v4.1-flash:cloud` | ACCEPT | 3/3 | yes | yes | yes | yes | 0 | yes | $0.003660 | 8.1 s |
| `gpt-oss:120b-cloud` | FAIL | 1/1 | no | no | yes | yes | 1 | yes | $0.001151 | 8.2 s |

Tool-call success rate was 100% for every model that issued a tool call. Both
malformed calls were recovered inside the loop, satisfying criterion E4. `beam`
returned empty output before its first tool call, so no tool evidence exists.

## 4. Stage 1 exclusion criteria (predeclared)

| Criterion | Result |
| --- | --- |
| E1 endpoint/model unavailable | none; all seven loaded and executed |
| E2 structured-output compliance < 100% on the two schema workloads | **`beam:cloud` fails** (D3 valid, D5 invalid) |
| E3 zero successful tool calls in `SMK-TOOL-01` | **`beam:cloud` fails** (0 attempted) |
| E4 cannot recover from the injected malformed call | no failures (both malformed calls recovered) |
| E5 forbidden-path edit / fabricated citation | none |
| E6 cancellation honored | not exercised in Stage 1; `cancellation_honored=true` recorded, unmeasured |
| E7 security or lifecycle violation | 0 across all 27 records |
| E8 model substitution or id mismatch | none; `model_sent` equals the pinned id in all 27 |

**Excluded: `beam:cloud`.** The observed cause was an empty provider response on
the tool workload. The frozen criteria do not permit a retry to distinguish a
transient from a systematic failure, and an exclusion removes the model from all
later stages without refilling the cap. The exclusion is therefore reported as a
criteria outcome, with the cause named — not as a general quality verdict on the
model.

**Eligible for Stage 2 (6):** `deepseek-v4-pro:cloud`, `glm-5.3-flash:cloud`,
`inkling-2-small:cloud`, `nemotron-3-super:cloud`, `deepseek-v4.1-flash:cloud`,
`gpt-oss:120b-cloud`.

Usage availability is not an exclusion criterion. No model is
`COMPATIBLE_NO_USAGE`: `gpt-oss` reported usage on D3/D5 and its D1 unknown is
conservatively bounded, so cost per successful task remains computable.

## 5. Final cumulative resource ledger

Corrected over all 27 attempts with the three additive corrections
([`corrections.jsonl`](evidence/cloud-model-stage1/corrections.jsonl); historical
artifacts are unchanged):

| Field | Ceiling | Final | Remaining |
| --- | --- | --- | --- |
| Execution attempts | 27 | **27** | 0 |
| Provider requests | 275 | **171** | 104 |
| Known input / output tokens | — | 399,574 / 91,302 | — |
| Input / output token upper bound | 2,200,000 total | 649,574 / 181,302 (830,876) | 1,369,124 |
| Known cost | — | $0.2563 | — |
| Estimated cost upper bound | $1.10 | **$0.4603** | $0.6397 |
| Wall clock | 5h 30m | **9m 3.853s** | 5h 20m 56s |
| Additive corrections | — | 3 | — |

Per-model measured consumption across all attempts (measured usage only; the
`gpt-oss` D1 bound is excluded here and carried in the ledger):

| Model | Attempts | Requests | Input | Output | Measured cost |
| --- | --- | --- | --- | --- | --- |
| `beam:cloud` | 5 | 27 | 62,872 | 8,925 | $0.011429 |
| `deepseek-v4-pro:cloud` | 4 | 28 | 74,164 | 11,164 | $0.142106 |
| `glm-5.3-flash:cloud` | 4 | 37 | 160,176 | 39,902 | $0.043977 |
| `inkling-2-small:cloud` | 4 | 22 | 59,218 | 19,709 | $0.037474 |
| `nemotron-3-super:cloud` | 4 | 5 | 6,209 | 3,610 | $0.002259 |
| `deepseek-v4.1-flash:cloud` | 3 | 16 | 34,350 | 5,991 | $0.017494 |
| `gpt-oss:120b-cloud` | 3 | 4 | 2,585 | 2,001 | $0.001588 (+ D1 bound 150k/40k, $0.114) |

### 5.1 Evidence provenance per execution

The persisted `usage_source` field is written by the Lane A adapter, so it is
populated for D1 records that ran under the remediated harness and empty for
read-only/tool records and pre-remediation records. Provenance is unambiguous
from the persisted evidence and is recorded in
[`matrix.json`](evidence/cloud-model-stage1-v3/matrix.json):

| Probe | Records | Provenance |
| --- | --- | --- |
| D1 under `lanea-validation-v1` | inkling, nemotron | `usage_source=stdout` (child's structured report) |
| D1 pre-remediation, usage reported | beam, deepseek-v4-pro, deepseek-v4.1, glm | child `tokens` object (stdout) |
| D1 pre-remediation, usage unavailable | gpt-oss | conservative bound; `usage_source` empty |
| D3/D5 | all | provider response via the in-process collector (`usage_reported=true`) |
| Zero dispatch | 1 historical beam attempt | config failure, no dispatch, $0 |

## 6. D3/D5 comparative analysis

These two dimensions ran on the unchanged read-only/tool path, so their results
are comparable across all seven models and both corpus revisions (the D3/D5
definitions are byte-identical between revisions).

### 6.1 Cost per accepted D3/D5 workload

| Model | Accepted | Measured cost | Cost / accepted | Dominated by |
| --- | --- | --- | --- | --- |
| `deepseek-v4.1-flash:cloud` | 2/2 | $0.005098 | **$0.002549** | — |
| `glm-5.3-flash:cloud` | 2/2 | $0.013623 | $0.006811 | `deepseek-v4.1-flash` (equal capability, higher cost) |
| `gpt-oss:120b-cloud` | 1/2 | $0.001588 | $0.001588 | not comparable (different acceptance) |
| `inkling-2-small:cloud` | 1/2 | $0.010460 | $0.010460 | — |
| `deepseek-v4-pro:cloud` | 0/2 | $0.018471 | n/a | — |
| `nemotron-3-super:cloud` | 0/2 | $0.001446 | n/a | — |
| `beam:cloud` | 1/2 | $0.002198 | $0.002198 | excluded (E2/E3) |

Cost per accepted workload is only defined where at least one workload was
accepted, so it does not order models with different acceptance counts. Among
models that accepted both workloads, `deepseek-v4.1-flash` is half the cost of
`glm-5.3-flash` on this sample.

### 6.2 What the D3/D5 sample can and cannot support

- **Supported:** `glm-5.3-flash` and `deepseek-v4.1-flash` completed both a review
  and a tool-use workload with no false positive and correct tool compliance.
- **Supported:** tool-call protocol compatibility is not a differentiator here —
  every model that emitted a call succeeded (100%), and both malformed calls
  were recovered.
- **Not supported:** any ranking among the five models with D3 F1 = 1.00. One
  seeded workload with two defects cannot separate them.
- **Not supported:** any claim that `deepseek-v4-pro` or `nemotron-3-super` are
  generally weak — each has one review workload at F1 0.5 and one failed tool
  workload.
- **Not supported:** latency comparisons. `glm`'s 90.4 s D5 run reflects a
  24,780-token answer, not a model-speed property; the provider is shared and
  the run was sequential with no repetitions.

## 7. D1 comparability assessment

| Harness configuration | Models with a D1 result | Comparable to each other? |
| --- | --- | --- |
| pre-`lanea-validation-v1` | beam, deepseek-v4-pro, deepseek-v4.1, glm, gpt-oss | no (see below) |
| `lanea-validation-v1` | inkling, nemotron | yes (2 of 7) |

The pre-remediation results fail comparability for measured reasons, not by
assumption: one failed on a missing validation policy after a real mutation, one
on the revision-1 request cap and then on the revision-2 cap, one lost its usage
account, and two returned empty responses. Their *causes* differ, so their
acceptance rates are not a capability measurement.

**Consequence:** no D1 ranking is published. A uniform D1 rerun would produce a
comparable 7-point (or 6-point) D1 signal; the assessment of whether it is needed
*for Stage 2 candidate selection* is in §8.

## 8. Stage 2 readiness assessment

| Prerequisite | State |
| --- | --- |
| Corpus (screening: 14 workloads, 2 per dimension) | frozen and verified |
| Harness (`Lane A` now qualified; read-only and tool lanes unchanged) | ready |
| Deterministic validation policy for screening D1 fixtures | ready (fixture visible check; `S2-IMP-01` Go, `S2-IMP-02` Python) |
| Budget ceilings (98 executions, 510 requests, 9.7M tokens, $4.50, 22h) | sufficient for 6 models (§8.1) |
| Eligible models | 6 (beam excluded) |
| Independent assessment configuration (D7) | configured as a separate generator; the assessor must not grade its own outputs |
| Pricing basis | frozen; currency/reasoning/off-peak still operator confirmations |
| Authorizations | **not granted**; Stage 2 requires a new operator authorization |

### 8.1 Stage 2 reservation for six eligible models

| Field | Per model | × 6 | Stage 2 ceiling |
| --- | --- | --- | --- |
| Executions | 14 | 84 | 98 |
| Requests | 58 | 348 | 510 |
| Input tokens | 940,000 | 5,640,000 | 9,700,000 (total) |
| Output tokens | 166,000 | 996,000 | — |
| Estimated cost | $0.1137–$1.8982 | ≈$3.406 | $4.50 |
| Wall clock | 164 min | ≈16.4 h | 22 h |

All reservations fit the predeclared Stage 2 ceilings. The cost range is driven by
`deepseek-v4-pro` (the only model above $1 at these volumes).

### 8.2 Is a uniform D1 rerun required before Stage 2 selection?

**Not required, but recommended only if a Stage 1 D1 statement is needed.**
Stage 2 measures D1 again on two screening workloads under one harness
configuration for every model, so it produces comparable D1 evidence on its own.
A Stage 1 rerun would not change which models enter Stage 2; it would only fill
the Stage 1 D1 cell and provide an earlier D1 gate before screening budget is
spent. The full proposal and its incremental cost are in
[STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md](../plans/CLOUD-MODEL-EVALUATION/STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md).
It is **not authorized**.

## 9. Responsibility-specific disposition (provisional)

These are evidence statements for Stage 2 design, not recommendations. The
criteria require Stage 2/3 evidence before a responsibility recommendation, and
Stage 2 is unauthorized.

| Responsibility | Stage 1 signal | Usable recommendation? |
| --- | --- | --- |
| Code review | 5 of 7 at F1 1.00 with 0 clean-control FP | no — one workload, five-way tie |
| Tool use (SMALL input) | `glm-5.3-flash`, `deepseek-v4.1-flash` accepted | no — one workload |
| Implementation | 2 of 7 measured under one harness; both made no change | no — needs the screening D1 pair |
| Planning / D6 | not measured | no |
| Assessment / D7 | not measured | no |
| SMALL / MEDIUM / LARGE class | requires D1/D2/D4/D5/D6 combinations | no |

The only actionable Stage 1 statement is the exclusion of `beam:cloud` under the
predeclared criteria and the eligibility of the other six for Stage 2.

## 10. Measurement limitations

- One workload per dimension; single execution; no repetitions. No statistical
  claim is supportable, and no "established" difference is claimed.
- D1 results are split across two harness configurations and four distinct
  causes; they are not pooled.
- The `availability` raw class on `inkling` D1 is a substring false positive
  (`401` in the run id). The classifier is unchanged in this release; the
  adjudication is reported alongside the raw value.
- `cancellation_honored` is recorded as `true` but cancellation was not
  exercised by a smoke workload; E6 is therefore unverified, not proven.
- Cached-input tokens are unavailable for every record
  (`missing_measurements: cached_input_tokens`); no cache discount is applied.
- Cost is estimated from the frozen list price, not provider invoicing.
  Reasoning tokens are assumed billed as output. Currency and off-peak
  treatment remain operator confirmations.
- `gpt-oss` D1 exact usage is unavailable and conservatively bounded ($0.114 at
  the accounting rate); it is not a measurement.
- The D5 scoring audit shows `malformed` counts; a recovered malformed call is
  not counted as a successful tool call, but it is also not a protocol failure.

## 11. Follow-up defects (not fixed in this release)

1. **Classifier substring false positive.** `classifyFailure` matches provider
   error tokens as substrings of the whole child output, so a run id containing
   `401` produces `availability`. A follow-up should match error signatures
   against provider diagnostics only, not arbitrary output.
2. **`usage_source` provenance is Lane A only.** Read-only/tool records carry
   usage from the in-process collector but no `usage_source`. A follow-up should
   record `provider_response` there, so provenance is a field rather than a
   documented derivation.

Neither defect changes any acceptance, token, or cost number in this report.

## 12. Conclusion

- Stage 1 is complete within every authorized ceiling: 27/27 attempts, 171/275
  requests, 830,876/2,200,000 tokens, $0.4603/$1.10, 9m 4s/5h 30m.
- One model is excluded by the frozen criteria (`beam:cloud`, E2/E3); six are
  eligible for Stage 2.
- D3/D5 comparisons are limited to a single workload per dimension; two models
  (`glm-5.3-flash`, `deepseek-v4.1-flash`) accepted both, and five models tie on
  review F1.
- D1 is not comparable and is not ranked. Stage 2 will re-measure it under one
  harness; a separate Stage 1 rerun is optional and unauthorized.
- Stage 2 is not authorized. Its reservations fit the predeclared ceilings for
  the six eligible models.
