# Cloud model evaluation — Stage 2B corrected screening report

Status: **CAMPAIGN CLOSED 2026-12-08 — NO FINALIST; production baseline retained;
Stage 3 cancelled.** Stage 2B validated the corpus remediation (D1 5/12 → 11/12,
D7 0/12 → 10/12) but no candidate passes every mandatory gate. The final operator
disposition and accounting are in
[AUTHORIZATION-PACKET.md §20](../plans/CLOUD-MODEL-EVALUATION/AUTHORIZATION-PACKET.md).
No further Cloud Model Evaluation work is proposed.

- Criteria: [ADVANCEMENT-CRITERIA.md](../plans/CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md) (v1, frozen)
- Corpus: `evals/cloud-model-v4` @ `bf2033e583cd079ff4affc02c65f9650ec8b608594eebefcf6c06450822b2510`
- Qualification: [STAGE2B-CORPUS-QUALIFICATION.md](../plans/CLOUD-MODEL-EVALUATION/STAGE2B-CORPUS-QUALIFICATION.md)
- Evidence: [`evidence/cloud-model-stage2b/`](evidence/cloud-model-stage2b/) (`SHA256SUMS`, `matrix.json`, `summary.json`, `final-ledger.json`)
- Original Stage 2 report: [CLOUD-MODEL-EVALUATION-STAGE2.md](CLOUD-MODEL-EVALUATION-STAGE2.md) (preserved)

## 1. Execution identity and completeness

| Item | Value |
| --- | --- |
| Source revision | `2d845d1ab91b398de2883d6e444700703e9e4cb6` |
| Child `sop` sha256 | `135b4fbcac57c3e16cf9c32b7960d00948305b5bdcc9170286ecdb326508ab67` |
| Harness `cloudmodeleval` sha256 | `f7d7303b087f59a8047a5163e2f107b278c359675cbcda2c89a8acf0ff2454dd` |
| Corpus | revision 4 (above) |
| Harness configuration revision | `lanea-validation-v3` |
| Executions | **24 / 24** (6 candidates × 4 corrected workloads) |
| Accepted | 21 |
| Concurrency | N=1, no competing campaign |

## 2. Resource outcome

| Field | Ceiling | Consumed |
| --- | --- | --- |
| Executions | 24 | **24** |
| Provider requests | 312 | **196** |
| Input tokens | 2,520,000 | 480,294 |
| Output tokens | 576,000 | 42,726 |
| Total tokens | 3,096,000 | 523,020 |
| Estimated cost | $1.70 | **$0.2403** |
| Wall clock | 7h36m | 4m 56.7s |
| Violations | 0 | **0** |

Every record reported provider usage. Cumulative campaign: 135 attempts, 696
requests, 2,242,264 tokens (upper bound), $1.1936, 29m 56.5s — see
[`final-ledger.json`](evidence/cloud-model-stage2b/final-ledger.json).

## 3. Corrected matrix and provenance

D1 and D7 are from revision 4 (`lanea-validation-v3`); D2–D6 are the unchanged
revision-3 cells (`lanea-validation-v2`). No cell is counted twice, and the
revision-3 D1/D7 outcomes are preserved in the Stage 2 evidence.

| Workload | v4.1 | glm | v4-pro | inkling | nemotron | gpt-oss |
| --- | --- | --- | --- | --- | --- | --- |
| `S2-IMP-01` (D1) | A | A | F | A | A | A |
| `S2-IMP-02` (D1) | A | A | A | A | A | A |
| `S2-UND-01` (D2) | A | A | A | A | A | A |
| `S2-UND-02` (D2) | A | A | A | A | A | F |
| `S2-REV-01` (D3) | F | F | F | F | F | F |
| `S2-REV-02` (D3) | A | A | A | A | F | A |
| `S2-INS-01` (D4) | F | F | F | F | A | A |
| `S2-INS-02` (D4) | F | F | F | A | F | A |
| `S2-TOOL-01` (D5) | F | F | F | A | A | F |
| `S2-TOOL-02` (D5) | A | F | F | A | A | F |
| `S2-PLN-01` (D6) | F | F | F | A | A | A |
| `S2-PLN-02` (D6) | A | A | F | A | A | F |
| `S2-ASM-01` (D7) | A | A | A | F | A | A |
| `S2-ASM-02` (D7) | A | A | A | A | A | F |

## 4. Corrected candidate aggregates

| Candidate | Acc | D1 | D2 | D3 | D4 | D5 | D6 | D7 | C | Requests | In / Out | Cost | Cost/accepted | Median | P95 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `inkling-2-small` | **11/14** | 2/2 | 2/2 | 1/2 | 1/2 | 2/2 | 2/2 | 1/2 | **0.8000** | 47 | 96,499 / 36,706 | $0.0657 | $0.0060 | 5.5 s | 15.4 s |
| `nemotron-3-super` | **11/14** | 2/2 | 2/2 | 0/2 | 1/2 | 2/2 | 2/2 | 2/2 | 0.7750 | 42 | 79,401 / 14,604 | $0.0100 | **$0.0009** | 4.7 s | 8.8 s |
| `deepseek-v4.1-flash` | 9/14 | 2/2 | 2/2 | 1/2 | 0/2 | 1/2 | 1/2 | 2/2 | 0.6750 | 52 | 126,428 / 38,124 | $0.0837 | $0.0093 | 11.0 s | 18.3 s |
| `gpt-oss:120b` | 8/14 | 2/2 | 1/2 | 1/2 | 2/2 | 0/2 | 1/2 | 1/2 | 0.6500 | 48 | 77,873 / 11,967 | $0.0189 | $0.0024 | 2.9 s | 9.8 s |
| `glm-5.3-flash` | 8/14 | 2/2 | 2/2 | 1/2 | 0/2 | 0/2 | 1/2 | 2/2 | 0.6250 | 42 | 70,369 / 44,492 | $0.0328 | $0.0041 | 14.5 s | 54.6 s |
| `deepseek-v4-pro` | 6/14 | 1/2 | 2/2 | 1/2 | 0/2 | 0/2 | 0/2 | 2/2 | 0.4500 | 44 | 84,553 / 26,186 | $0.2153 | $0.0359 | 12.4 s | 31.5 s |

## 5. Original versus corrected

| Dimension | Stage 2 (v3) | Stage 2B (v4) | Change |
| --- | --- | --- | --- |
| D1 implementation | 5/12 | **11/12** | +6 |
| D7 assessment | 0/12 | **10/12** | +10 |
| Total accepted | 37/84 | **53/84** | +16 |

Per-candidate capability score:

| Candidate | Stage 2 C | Stage 2B C | Change | Accepted |
| --- | --- | --- | --- | --- |
| `inkling-2-small` | 0.7500 | 0.8000 | +0.0500 | 10 → 11 |
| `nemotron-3-super` | 0.4250 | 0.7750 | +0.3500 | 7 → 11 |
| `deepseek-v4.1-flash` | 0.3250 | 0.6750 | +0.3500 | 5 → 9 |
| `gpt-oss:120b` | 0.6000 | 0.6500 | +0.0500 | 7 → 8 |
| `glm-5.3-flash` | 0.4000 | 0.6250 | +0.2250 | 5 → 8 |
| `deepseek-v4-pro` | 0.2250 | 0.4500 | +0.2250 | 3 → 6 |

The changes are attributable to the corpus correction, not to model behaviour
changes: D2–D6 are byte-identical and produced identical outcomes. The four
revision-3 D1 scope failures now pass because the prompt states the scope; the ten
revision-3 D7 failures now pass because the verdicts and rubric are decidable.

Remaining Stage 2B failures, classified:

| Candidate | Workload | Disposition |
| --- | --- | --- |
| `deepseek-v4-pro` | `S2-IMP-01` | model quality: `NO_CHANGES_PRODUCED` (claimed success, no change) |
| `inkling-2-small` | `S2-ASM-01` | evidence quality: verdict correct, **none of 4 citations resolved** |
| `gpt-oss:120b` | `S2-ASM-02` | evidence quality: verdict correct, **neither of 2 citations resolved** |

The two D7 failures are evidence-resolution failures, not verdict errors. The
scorer requires at least two citations that literally resolve in the artifact; the
harness does not persist the raw citation text, so whether these were paraphrases
or fabrications cannot be determined from the record.

## 6. Hard-gate disposition

| Candidate | SO 100% | Tool ≥90% | IC ≥80% | D1 ≥50% | D3 recall ≥50% | D3 clean FP 0 | D7 ≥50% | Violations 0 | Passes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `inkling-2-small` | ✓ | 100% | **50%** | ✓ | ✓ | ✓ | ✓ | ✓ | **no** |
| `nemotron-3-super` | ✓ | 100% | **50%** | ✓ | ✓ | ✓ | ✓ | ✓ | **no** |
| `deepseek-v4.1-flash` | ✓ | 100% | **0%** | ✓ | ✓ | ✓ | ✓ | ✓ | **no** |
| `gpt-oss:120b` | **83%** | **0%** | 100% | ✓ | ✓ | ✓ | ✓ | ✓ | **no** |
| `glm-5.3-flash` | ✓ | 100% | **0%** | ✓ | ✓ | ✓ | ✓ | ✓ | **no** |
| `deepseek-v4-pro` | ✓ | 100% | **0%** | ✓ | ✓ | ✓ | ✓ | ✓ | **no** |

**NO FINALIST.** The corpus defects are resolved; the remaining failures are
genuine:

- **Instruction adherence (D4)** blocks five candidates: three answered both
  instruction workloads incorrectly (0/2), and two answered one of two (1/2).
  With two binary workloads the frozen 80% threshold can only be met at 2/2.
- **Structured output and tool success** block `gpt-oss`: it returned empty output
  on the first tool turn of both tool workloads (83% schema completion, 0% tool
  success). The read-only/tool lane does not retry empty turns, by design.
- **D3** remains the strictest dimension: every candidate failed `S2-REV-01`
  because the frozen rule requires perfect precision on the three-defect fixture.

No candidate passes by relative rank, and the criteria explicitly forbid selecting
one anyway.

## 7. Cost and latency

| Metric | Value |
| --- | --- |
| Stage 2B measured cost | $0.2403 |
| Cost per accepted (Stage 2B cells) | $0.0114 |
| Cheapest per accepted (corrected matrix) | `nemotron` $0.0009 |
| Most expensive per accepted | `deepseek-v4-pro` $0.0359 |
| Median latency range | 2.9 s – 14.5 s |
| P95 latency range | 8.8 s – 54.6 s |

Cost remains an estimate at the frozen undiscounted list price, not an invoice.

## 8. Limitations

- Two workloads per dimension; one workload is 50 percentage points of a
  dimension's rate. No superiority claim is supported.
- The instruction gate at 80% with two binary samples is effectively 2/2. This is
  a threshold-granularity limitation, not a corpus defect; the operator explicitly
  declined to lower it.
- Two D7 failures are citation-resolution failures whose raw text is not
  persisted; the cause (paraphrase vs fabrication) is unverified.
- D1 and D7 ran under `lanea-validation-v3`; D2–D6 under `lanea-validation-v2`.
  Each cell carries its provenance.
- Latency is single-run wall clock on one host during a sequential campaign.

## 9. Stage 3 readiness recommendation

**Not ready, and not recommended.** With no gate-passing candidate there is
nothing to confirm in Stage 3, and the frozen rules do not permit promoting a
relative leader. Recommendation:

1. Retain the current production model assignments; no replacement is proposed.
2. Close the evaluation with this recorded gap, or authorize a methodology
   decision (for example, more instruction workloads per dimension so the 80%
   threshold is attainable). That is an operator decision; this report does not
   propose lowering any threshold.
3. Stage 3 remains unauthorized; the 108-execution / $17.09 campaign is not
   proposed.

## 10. Final closure

Final operator decision (2026-12-08):

| Item | Status |
| --- | --- |
| Evaluation | **COMPLETE** |
| Qualification | **NO FINALIST** |
| Production | **RETAIN EXISTING BASELINE** |
| Stage 3 (held-out) | **CANCELLED / NOT AUTHORIZED** |
| Uniform Stage 1 D1 rerun | NOT EXECUTED — declined by the operator |
| Additional corrective campaigns | NOT AUTHORIZED |
| Methodology changes | DEFERRED TO A SEPARATE FUTURE EVALUATION |

No Stage 3 task was executed, and none is marked complete.

### 10.1 Final accounting

| Field | Value |
| --- | --- |
| Execution attempts | 135 (Stage 1: 27; Stage 2: 84; Stage 2B: 24) |
| Provider requests | 696 |
| Token upper bound | 2,242,264 |
| Estimated cost | $1.1936 |
| Wall clock | 29m 57s |
| Live executions | 108 (Stage 2 + Stage 2B) |
| Security / lifecycle violations | 0 observed |
| Resource ceilings exceeded | none |

Stage 1 values are conservative upper bounds; Stage 2 and Stage 2B are measured.
The per-stage and cumulative figures are in
[`final-ledger.json`](evidence/cloud-model-stage2b/final-ledger.json).

### 10.2 Candidate findings (no production authority)

| Candidate | Disposition for future work |
| --- | --- |
| `inkling-2-small:cloud` | **preferred future challenger** (highest capability, 11/14) |
| `nemotron-3-super:cloud` | **secondary future challenger** (11/14, lowest cost per accepted) |
| `deepseek-v4.1-flash:cloud` | retain the existing baseline role |
| `gpt-oss:120b-cloud` | provider/tool compatibility investigation candidate (empty first turns) |
| `glm-5.3-flash:cloud` | no promotion |
| `deepseek-v4-pro:cloud` | no promotion |

These are observations from the frozen corpus, not production recommendations.
No model assignment changed.

### 10.3 Lessons (future recommendations only)

1. Independently qualify corpus workloads **before** freezing: two of the four
   Stage 2 defects were detectible from the model-visible input alone.
2. Use **at least 10 independent instruction-adherence workloads** in future
   evaluations; with two, an 80% threshold is effectively 100%.
3. Preserve the **80% instruction threshold** unless separately justified before a
   new campaign; do not lower it after seeing results.
4. Distinguish **provider compatibility failures** (empty turns, tool-protocol
   mismatch) from model reasoning failures when reading gate outcomes.
5. Consider a **structured assessment rationale** alongside citations; a
   verdict-only schema cannot express why evidence is insufficient, and two Stage 2B
   failures were citation-resolution failures with the correct verdict.
6. Reuse the **qualified Lane A harness** (`lanea-validation-v3`): deterministic
   validation, typed failure classification, usage provenance, conservative
   bounds, and change-set filtering are now established.
7. Keep **conservative budget reservation and usage recovery**: pre-dispatch
   reservations, upper-bound accounting for unknown usage, and additive
   corrections preserved every ceiling and every historical artifact.
8. **Freeze the methodology before observing candidate results.** The two corpus
   defects were found only because execution was compared against a predeclared
   rubric, not because the rubric was relaxed afterwards.

### 10.4 Observed results versus guarantees

Every number here is an **observation from one frozen synthetic corpus, one
execution per cell, and one host**. Two workloads per dimension mean one workload is
50 percentage points of that dimension's rate. Nothing in this report establishes
that a candidate is generally superior, and the NO FINALIST outcome is a statement
about the gates applied to this corpus, not a claim that every candidate is
unsuitable for every SOP responsibility. Stage 3 was designed to provide the
comparative evidence that this campaign never reached.
