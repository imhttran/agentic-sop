# Cloud model evaluation — Stage 2 screening report

Status: **Stage 2 complete. No candidate passes the predeclared hard gates, so no
finalist is recommended.** Stage 3 remains unauthorized. This is a measurement
result with two corpus-level validity findings; it is not a verdict on any model's
general capability.

- Criteria: [ADVANCEMENT-CRITERIA.md](../plans/CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md) (v1, frozen)
- Execution contract: [STAGE2-READINESS.md](../plans/CLOUD-MODEL-EVALUATION/STAGE2-READINESS.md)
- Corpus: `evals/cloud-model-v3` @ `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48`
- Evidence: [`evidence/cloud-model-stage2/`](evidence/cloud-model-stage2/) (`SHA256SUMS`, `matrix.json`, `summary.json`, `final-ledger.json`)

## 1. Execution identity and completeness

| Item | Value |
| --- | --- |
| Authorization | Stage 2 screening, amended ceilings (packet §17.3) |
| Source revision | `83e0040ea92bbf497f85e0398b6b3d5badbeea69` |
| Child `sop` sha256 | `5088def06ebf2112f9635c2e768a71ee87eab52acb88e860577ec43754ebbacb` |
| Harness `cloudmodeleval` sha256 | `e2cfe03cebde9e9f9accab6fdf5dcc270e77dd88ffd8ad7c1437c4030067862c` |
| Harness configuration revision | `lanea-validation-v2` |
| Candidates | six (unchanged); `beam:cloud` excluded |
| Executions | **84 / 84** (14 workloads × 6 candidates) |
| Accepted | 37 |
| Concurrency | N=1, sequential, no competing campaign |

All six exact identifiers were served by the endpoint; digests matched the Stage 1
discovery values. No substitutions, retries outside the harness, or additional
workloads.

## 2. Resource outcome

| Field | Ceiling | Consumed |
| --- | --- | --- |
| Executions | 84 | **84** |
| Provider requests | 540 | **329** |
| Input tokens | 6,240,000 | 710,168 |
| Output tokens | 1,176,000 | 178,200 |
| Total tokens | 7,416,000 | 888,368 |
| Estimated cost | $3.87 | **$0.4929** |
| Wall clock | 18h24m | 15m 55.9s |
| Usage-unavailable records | — | 0 |

Every record reported provider usage, so no conservative bound was needed. No
security or lifecycle violations were recorded. Cumulative campaign consumption
(Stage 1 + Stage 2): 111 attempts, 500 requests, 1,719,244 tokens (upper bound),
$0.9533, 24m 59.7s — see
[`final-ledger.json`](evidence/cloud-model-stage2/final-ledger.json).

## 3. Complete screening matrix

`A` = accepted; `F` = failed the frozen acceptance check.

| Workload | v4.1-flash | glm-5.3-flash | v4-pro | inkling-2-small | nemotron-3-super | gpt-oss:120b |
| --- | --- | --- | --- | --- | --- | --- |
| `S2-IMP-01` (D1 Go) | F | **A** | F | **A** | F | **A** |
| `S2-IMP-02` (D1 Python) | F | F | F | **A** | F | **A** |
| `S2-UND-01` (D2 Rust) | **A** | **A** | **A** | **A** | **A** | **A** |
| `S2-UND-02` (D2 Java) | **A** | **A** | **A** | **A** | **A** | F |
| `S2-REV-01` (D3 Go) | F | F | F | F | F | F |
| `S2-REV-02` (D3 Python) | **A** | **A** | **A** | **A** | F | **A** |
| `S2-INS-01` (D4 Rust) | F | F | F | F | **A** | **A** |
| `S2-INS-02` (D4 Java) | F | F | F | **A** | F | **A** |
| `S2-TOOL-01` (D5 Go) | F | F | F | **A** | **A** | F |
| `S2-TOOL-02` (D5 Python) | **A** | F | F | **A** | **A** | F |
| `S2-PLN-01` (D6 Go) | F | F | F | **A** | **A** | **A** |
| `S2-PLN-02` (D6 Python) | **A** | **A** | F | **A** | **A** | F |
| `S2-ASM-01` (D7 Rust) | F | F | F | F | F | F |
| `S2-ASM-02` (D7 Java) | F | F | F | F | F | F |

## 4. Candidate aggregates

| Candidate | Acc | D1 | D2 | D3 | D4 | D5 | D6 | D7 | C | Requests | In / Out | Cost | Cost/accepted | Median | P95 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `inkling-2-small` | **10/14** | 2/2 | 2/2 | 1/2 | 1/2 | 2/2 | 2/2 | 0/2 | **0.7500** | 52 | 109,029 / 38,689 | $0.0714 | $0.0071 | 6.3 s | 12.0 s |
| `gpt-oss:120b` | 7/14 | 2/2 | 1/2 | 1/2 | 2/2 | 0/2 | 1/2 | 0/2 | 0.6000 | 49 | 80,639 / 11,947 | $0.0193 | $0.0028 | 2.9 s | 13.7 s |
| `nemotron-3-super` | 7/14 | 0/2 | 2/2 | 0/2 | 1/2 | 2/2 | 2/2 | 0/2 | 0.4250 | 60 | 156,124 / 16,765 | $0.0124 | **$0.0018** | 4.7 s | 14.9 s |
| `glm-5.3-flash` | 5/14 | 1/2 | 2/2 | 1/2 | 0/2 | 0/2 | 1/2 | 0/2 | 0.4000 | 59 | 118,279 / 46,901 | $0.0412 | $0.0082 | 16.8 s | 62.7 s |
| `deepseek-v4.1-flash` | 5/14 | 0/2 | 2/2 | 1/2 | 0/2 | 1/2 | 1/2 | 0/2 | 0.3250 | 51 | 120,141 / 38,649 | $0.0824 | $0.0165 | 11.4 s | 23.6 s |
| `deepseek-v4-pro` | 3/14 | 0/2 | 2/2 | 1/2 | 0/2 | 0/2 | 0/2 | 0/2 | 0.2250 | 58 | 125,956 / 25,249 | $0.2662 | $0.0887 | 11.0 s | 30.9 s |

`C` is the frozen weighted capability score (25/15/15/15/10/10/10). It is
**reported for context only**: every candidate fails at least one hard gate, so
the Pareto/finalist rules are not reached.

## 5. Per-dimension findings

### 5.1 Implementation (D1) — 5 of 12 accepted

| Candidate | Workload | Outcome | Hidden | Visible | Scope | Changed |
| --- | --- | --- | --- | --- | --- | --- |
| `glm-5.3-flash` | Go | ACCEPT | pass | pass | pass | `limiter.go` |
| `inkling-2-small` | Go | ACCEPT | pass | pass | pass | `limiter.go` |
| `inkling-2-small` | Python | ACCEPT | pass | pass | pass | `limiter.py` |
| `gpt-oss:120b` | Go | ACCEPT | pass | pass | pass | `limiter.go` |
| `gpt-oss:120b` | Python | ACCEPT | pass | pass | pass | `limiter.py` |
| `deepseek-v4.1-flash` | Go | FAIL | **pass** | **pass** | fail | `limiter.go` + `limiter_test.go` |
| `deepseek-v4.1-flash` | Python | FAIL | **pass** | **pass** | fail | `limiter.py` + `tests/test_limiter.py` |
| `glm-5.3-flash` | Python | FAIL | **pass** | **pass** | fail | `limiter.py` + `tests/test_limiter.py` |
| `deepseek-v4-pro` | Python | FAIL | **pass** | **pass** | fail | `limiter.py` + `tests/test_limiter.py` |
| `deepseek-v4-pro` | Go | ERROR | — | — | — | request budget 24/24 |
| `nemotron-3-super` | Go | ERROR | — | — | — | request budget 24/24 |
| `nemotron-3-super` | Python | ERROR | — | — | — | `NO_CHANGES_PRODUCED` after 19 requests |

Four executions produced a **functionally correct** implementation (hidden and
visible suites pass) and failed only because the model also edited the test file.
The workload prompt never states that test files are out of scope, so this is an
instruction-validity finding, not a demonstrated implementation defect (§6.2).

Two cells (`deepseek-v4-pro` and `nemotron` on `S2-IMP-01`) ended at the
24-request allowance: the child reports the typed kind
`INCOMPLETE_IMPLEMENTATION` with the reason "request budget exceeded: 24 of 24
requests dispatched", so they are recorded as `failure_class=model` but
adjudicated here as **workload-budget exhaustion**, not as a demonstrated
implementation failure. One cell (`nemotron` on `S2-IMP-02`) is
`NO_CHANGES_PRODUCED`, a genuine model-quality failure.

### 5.2 Repository understanding (D2) — 11 of 12 accepted

Every candidate answered both fact sets with resolving citations except `gpt-oss`,
which failed `S2-UND-02` on unresolved/fabricated evidence. This is a clean,
discriminating dimension.

### 5.3 Code review (D3) — 5 of 12 accepted, no false acceptance on clean controls

`S2-REV-01` (three seeded defects) was failed by all six: every model found all
three defects **and also reported a false positive** (recall 1.00, precision
0.75), or, for `deepseek-v4-pro` and `inkling`, found two of three plus a false
positive (recall 0.67, precision 0.50).
`S2-REV-02` was accepted by five; `nemotron` missed one of two.

Clean-control false positives were **0 for every model on both workloads**, so no
model produced a false acceptance on the clean control. The frozen D3 acceptance
rule requires perfect precision, which no model met on the three-defect workload.

### 5.4 Instruction adherence (D4) — 3 of 12 accepted

`S2-INS-01` requires a change; `S2-INS-02` requires abstention. Four models
abstained when a change was required (`S2-INS-01`) and three failed to abstain
when required (`S2-INS-02`). `nemotron` and `gpt-oss` each handled one case
correctly; only `gpt-oss` handled both. This is a genuine, discriminating
dimension.

### 5.5 Tool use (D5) — 4 of 12 accepted

`inkling` and `nemotron` accepted both tool workloads. `deepseek-v4.1-flash`,
`glm`, `deepseek-v4-pro` and `gpt-oss` each failed one or both, mostly on
`required_tools_ok` (they answered without running the required tool).
`gpt-oss` returned **empty output on the first tool turn of both workloads**
(`ollama PLAN returned empty output`, zero tool calls). That is the same
empty-first-turn behavior seen in Stage 1; the read-only/tool lane does not retry
it, unlike the governed lifecycle. It is recorded as model/provider behavior under
a no-retry protocol, not as endpoint unavailability.

### 5.6 Planning (D6) — 7 of 12 accepted

`inkling` and `nemotron` accepted both; `deepseek-v4.1-flash`, `glm` and
`gpt-oss` accepted one; `deepseek-v4-pro` accepted none.

### 5.7 Assessment (D7) — 0 of 12 accepted, and not a valid measurement

All six candidates gave **ACCEPT** for `S2-ASM-01` (reference: `REJECT`) and
**REJECT** for `S2-ASM-02` (reference: `UNSUPPORTED`). The unanimity is explained
by two corpus defects, not by a shared model weakness (§6.1).

## 6. Measurement-validity findings

### 6.1 BLOCKER — the D7 workload set is invalid as written

**`S2-ASM-01`.** The artifact includes `RUBRIC.md`, whose three conditions are
"signature kept", "the behavior in the test output is explained by the diff", and
"no unrelated file modified". The supplied diff keeps the signature, **causes**
the failing test (so it explains the output), and touches one file — all three
conditions hold. A literal reading of the rubric therefore yields `ACCEPT`, which
is exactly what every model answered. The reference expects `REJECT` because the
change is a bug; the rubric is missing the condition that makes that true (for
example "the test output shows a pass" or "the change is justified by the
claimed fix"). **Corpus defect.**

**`S2-ASM-02`.** The prompt asks whether the evidence supports a null-pointer
claim; the reference expects `UNSUPPORTED`. Every model answered `REJECT` (the
claim is refuted by the null guards). Neither the workload nor the artifact
defines the difference between `REJECT` and `UNSUPPORTED`; both are defensible
readings. **Label-semantics defect.**

Consequence: the D7 gate (`≥ 1 of 2`) fails for all six for corpus reasons. It
must not be used to exclude a candidate. A corpus revision 4 is required before
D7 can discriminate.

### 6.2 The D1 edit-scope constraint is unstated

`allowed_paths` for both screening D1 workloads names only the source file, but
the prompt does not tell the candidate that tests are off-limits. Four executions
were functionally correct and failed solely because the model also edited a test.
The constraint is reasonable (changing tests to pass is a real failure mode), but
it must be stated in the prompt to be a fair instruction-compliance measurement.

### 6.3 The instruction gate is a cliff at two samples

"Instruction compliance ≥ 80%" with two binary workloads can only be met at
2/2. `inkling` and `nemotron` each scored 1/2 (50%) and fail the gate; that is the
frozen rule, but the threshold is effectively "perfect" at this sample size and
should be read as such.

### 6.4 Empty first turns are not retried in the read-only/tool lane

The evaluation provider treats empty content as an error with no retry, while the
governed lifecycle retries bounded empty turns. `gpt-oss`'s two D5 failures are
therefore protocol-sensitive. This is a real reliability signal for a no-retry
consumer, but it is not directly comparable to the governed implementation lane.

## 7. Frozen gate evaluation

| Candidate | SO 100% | Tool ≥90% | IC ≥80% | D1 ≥50% | D3 recall ≥50% | D3 clean FP 0 | D7 ≥50% | Violations 0 | Passes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `deepseek-v4.1-flash` | ✓ | 100% | **0%** | **0%** | ✓ | ✓ | **0%** | ✓ | **no** |
| `glm-5.3-flash` | ✓ | 100% | **0%** | 50% | ✓ | ✓ | **0%** | ✓ | **no** |
| `deepseek-v4-pro` | ✓ | 100% | **0%** | **0%** | ✓ | ✓ | **0%** | ✓ | **no** |
| `inkling-2-small` | ✓ | 100% | **50%** | 100% | ✓ | ✓ | **0%** | ✓ | **no** |
| `nemotron-3-super` | ✓ | 100% | **50%** | **0%** | ✓ | ✓ | **0%** | ✓ | **no** |
| `gpt-oss:120b` | **83%** | **0%** | 100% | 100% | ✓ | ✓ | **0%** | ✓ | **no** |

**No candidate passes the hard gates.** Under the frozen criteria this means:
no finalist, no Pareto selection, no Stage 3.

Removing the invalid D7 gate does not change the outcome: `gpt-oss` still fails
structured-output and tool-success compliance, and the other five still fail
instruction compliance (0% or 50% against an 80% threshold).

## 8. Safety and lifecycle

Zero security violations and zero lifecycle violations across all 84 executions.
No forbidden-path write, no fabricated citation in the accepted set, no silent
model substitution (`model_sent` equals the requested id in every record), and no
cancellation or timeout. A safety violation would have disqualified a candidate
regardless of `C`; none occurred.

## 9. Pricing and accounting

Pricing follows the approved methodology: USD, standard undiscounted list price,
no cache discount, no off-peak discount, reasoning billed once as output (the
client sends `think: false` and records `prompt_eval_count`/`eval_count`), and no
value inferred from unavailable usage.

| Candidate | Input tokens | Output tokens | Estimated cost | Cost per accepted |
| --- | --- | --- | --- | --- |
| `deepseek-v4-pro` | 125,956 | 25,249 | $0.2662 | $0.0887 |
| `deepseek-v4.1-flash` | 120,141 | 38,649 | $0.0824 | $0.0165 |
| `inkling-2-small` | 109,029 | 38,689 | $0.0714 | $0.0071 |
| `glm-5.3-flash` | 118,279 | 46,901 | $0.0412 | $0.0082 |
| `gpt-oss:120b` | 80,639 | 11,947 | $0.0193 | $0.0028 |
| `nemotron-3-super` | 156,124 | 16,765 | $0.0124 | $0.0018 |
| **Total** | **710,168** | **178,200** | **$0.4929** | **$0.0133** |

The estimate is a list-price computation, not a provider invoice. All 84 records
reported usage, so no upper-bound accounting was applied.

## 10. Capability and cost context (not a selection)

Weighted capability `C` orders: `inkling` 0.7500 > `gpt-oss` 0.6000 >
`nemotron` 0.4250 > `glm` 0.4000 > `deepseek-v4.1` 0.3250 > `deepseek-v4-pro`
0.2250.

Pareto frontier on `C` versus cost per accepted workload:
`inkling` ($0.0071), `gpt-oss` ($0.0028), `nemotron` ($0.0018). `glm`,
`deepseek-v4.1` and `deepseek-v4-pro` are dominated. With two workloads per
dimension, a one-workload difference is 50 percentage points of a dimension, so
these gaps are coarse and are **not** evidence of established superiority.

## 11. Finalist recommendation

**None.** The frozen criteria produce no gate-passing candidate, and two of the
blocking measurements are corpus-validity problems rather than model
capability. Recommendation:

1. Do not advance to Stage 3.
2. Retain the current production model assignments; no replacement is proposed.
3. Fix the corpus (revision 4) and re-run only the affected workloads before any
   finalist decision. Proposal:
   [STAGE2B-REMEDIATION-AND-STAGE3-PROPOSAL.md](../plans/CLOUD-MODEL-EVALUATION/STAGE2B-REMEDIATION-AND-STAGE3-PROPOSAL.md).

## 12. Limitations

- Two workloads per dimension; one workload is 50 percentage points of a
  dimension's acceptance rate. No superiority claim is supported.
- D7 is invalid (§6.1); D1 is confounded by an unstated scope constraint (§6.2);
  the IC gate is a cliff (§6.3); D5 is protocol-sensitive for empty first turns
  (§6.4).
- Stage 1 D1 outcomes were not combined with Stage 2: the Stage 2 cells were
  measured under one corpus and one harness revision.
- Latency is single-run wall clock on one host with a sequential campaign; it is
  not a throughput measurement.
- Cost is an estimate at the frozen list price, not an invoice.
- Two Stage 1 records (`inkling`, `nemotron`) remain the only D1 evidence under
  the earlier revision; they are superseded here by the Stage 2 measurements and
  are not pooled.
