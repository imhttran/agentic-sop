# Stage 2 readiness (corpus revision 3)

Status: **prepared; live Stage 2 execution is not authorized by this document.**
Revision 3 and its deterministic qualification are complete. No cloud request was
made.

- Plan: [PLAN-CLOUD-MODEL-EVALUATION.md](../PLAN-CLOUD-MODEL-EVALUATION.md)
- Criteria: [ADVANCEMENT-CRITERIA.md](ADVANCEMENT-CRITERIA.md) (v1, frozen)
- Revision 3: [evals/cloud-model-v3/REVISION.md](../../../evals/cloud-model-v3/REVISION.md)
- Machine diff: [evals/cloud-model-v3/DIFF-v2.json](../../../evals/cloud-model-v3/DIFF-v2.json)
- Frozen matrix: [STAGE2-MATRIX.json](STAGE2-MATRIX.json)
- Budget: [STAGE2-BUDGET.json](STAGE2-BUDGET.json)
- Pricing: [STAGE2-PRICING-CONFIRMATION.md](STAGE2-PRICING-CONFIRMATION.md)
- Packet: [AUTHORIZATION-PACKET.md](AUTHORIZATION-PACKET.md) §17

## 1. Preflight

| Check                                                                     | Result                                                                               |
| ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `origin/main` contains PR #697 (`3ae3cf64`)                               | verified                                                                             |
| Authoritative CI and CodeQL on that commit                                | success, no failing checks                                                           |
| Stage 1 ledger                                                            | 27 attempts, 171 requests, 649,574/181,302 token upper bound, $0.4603, 3 corrections |
| Revision-2 corpus                                                         | `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`, unchanged        |
| Stage 2 artifacts from PR #697                                            | present                                                                              |
| Typed classification, usage provenance, token ceilings, change-set filter | reused unchanged; no re-implementation                                               |

## 2. Corpus revision 3

Digest: `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48`
(`evals/cloud-model-v3/CORPUS.sha256`; `-freeze` wrote it, `-verify` passes).

| Approved amendment           | File                                                      | Change                                                                                     |
| ---------------------------- | --------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| Expose the boundary test     | `fixtures/fx-go-ratelimit/boundary_test.go`               | **added** visible `TestExactlyNLimit` (identical assertions to the protected hidden check) |
| Hidden disambiguation        | `fixtures/fx-go-ratelimit/hidden/boundary_hidden_test.go` | `TestExactlyNLimit` → `TestHiddenExactLimit`; **assertions unchanged**                     |
| Correct assessment citations | `reference/S2-ASM-02.json`                                | `["customer is required"]` → `["customer is required", "IllegalArgumentException"]`        |
| D1 allowance (Go)            | `workloads/S2-IMP-01.json`                                | 8 / 100k / 25k / 1,200 s → **24 / 150k / 40k / 1,800 s**                                   |
| D1 allowance (Python)        | `workloads/S2-IMP-02.json`                                | 8 / 100k / 25k / 1,200 s → **24 / 150k / 40k / 1,800 s**                                   |

The hidden rename is required because the hidden file is copied beside the visible
suite in the same Go package; keeping the name would be a duplicate declaration.
The assertions are byte-for-byte the same, the hidden suite remains the
acceptance authority, and no other hidden test is exposed.

### 2.1 Unchanged, verified by the machine diff

`DIFF-v2.json` records exactly one changed fixture, two changed workloads, and
one changed reference. Everything else is identical:

- 16 of 17 fixture trees and their materialized commits (only `fx-go-ratelimit`
  changes, in the two test files above);
- 27 of 29 workloads (all held-out and smoke definitions);
- 28 of 29 references (all held-out and smoke labels);
- `pricing.json` and the stage split (byte-identical hashes);
- no candidate-specific tuning, no new workload, no new candidate.

Revisions 1 and 2 are preserved byte for byte.

## 3. Deterministic qualification (revision 3)

`TMPDIR=/tmp/sopchk go test ./internal/cloudeval/ -run TestScreening -v`

| Test                                                               | Result                                                                                                                                                                         |
| ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `TestScreeningImplementationWorkloadsAcceptCorrectPatches`         | both D1 workloads ACCEPT through the real child binary; governed mutation, `go test ./...` validation, hidden suite, scope, usage, harness revision. **4 of 24** requests used |
| `TestScreeningReadOnlyWorkloadsAcceptReferenceOutputs`             | all ten D2/D3/D4/D6/D7 workloads ACCEPT with provider-reported usage                                                                                                           |
| `TestScreeningAssessmentReferencesSatisfyTheCitationRubric`        | both D7 references provide ≥2 citations that resolve in the fixture, and a reference-derived answer ACCEPTS                                                                    |
| `TestScreeningToolWorkloadS2TOOL01IsAnswerableFromVisibleEvidence` | the identifier is present in the materialized visible tree and **absent from the hidden suite**; an honest read→run→final sequence ACCEPTs                                     |
| `TestScreeningToolWorkloadS2TOOL02AcceptsHonestSearch`             | the Python tool workload remains answerable                                                                                                                                    |
| `TestScreeningMatrixAndReservations`                               | 14 workloads; per model 90 requests, 1,040,000/196,000 tokens                                                                                                                  |
| `TestScreeningReservationRequiresStageCeilingAmendment`            | the revised reservation exceeds exactly two predeclared ceilings (§5.3)                                                                                                        |

Also verified: hidden acceptance evidence stays protected (the visible tree is
copied without `hidden/`), resource accounting is committed exactly once, failure
classification is typed, and the change-set filter still ignores nested interpreter
caches.

Pre-fix/post-fix behavior of the new visible test was checked directly: it fails
with `--- FAIL: TestExactlyNLimit` before the fix, passes after, and compiles
beside the renamed hidden test.

## 4. Candidate freeze and matrix

Six candidates (unchanged): `deepseek-v4.1-flash:cloud`, `glm-5.3-flash:cloud`,
`deepseek-v4-pro:cloud`, `inkling-2-small:cloud`, `nemotron-3-super:cloud`,
`gpt-oss:120b-cloud`. `beam:cloud` remains excluded under E2/E3.

14 screening workloads (2 per dimension) × 6 = **84 executions**. Workload
prompts, allowed paths, acceptance kinds, fixtures (other than the two approved
test files), and hidden suites are unchanged.

## 5. Revised resource allocation

### 5.1 Verified per-workload and per-model reservation

| Dimension          | Workloads                  | Requests | Input         | Output        |
| ------------------ | -------------------------- | -------- | ------------- | ------------- |
| D1                 | `S2-IMP-01`, `S2-IMP-02`   | 48       | 300,000       | 80,000        |
| D2                 | `S2-UND-01`, `S2-UND-02`   | 8        | 160,000       | 16,000        |
| D3                 | `S2-REV-01`, `S2-REV-02`   | 6        | 120,000       | 20,000        |
| D4                 | `S2-INS-01`, `S2-INS-02`   | 6        | 100,000       | 16,000        |
| D5                 | `S2-TOOL-01`, `S2-TOOL-02` | 12       | 120,000       | 24,000        |
| D6                 | `S2-PLN-01`, `S2-PLN-02`   | 6        | 120,000       | 24,000        |
| D7                 | `S2-ASM-01`, `S2-ASM-02`   | 4        | 120,000       | 16,000        |
| **Per model**      | 14                         | **90**   | **1,040,000** | **196,000**   |
| **× 6 candidates** | 84                         | **540**  | **6,240,000** | **1,176,000** |

Wall clock: 11,040 s per model, 66,240 s (18h24m) for six. Total tokens:
1,236,000 per model, **7,416,000** for six.

### 5.2 Operator-expected values, verified

| Field             | Operator expectation | Verified      | Note                                                  |
| ----------------- | -------------------- | ------------- | ----------------------------------------------------- |
| Executions        | 84                   | **84**        | matches                                               |
| Provider requests | 540                  | **540**       | matches                                               |
| Total tokens      | 8,172,000            | **7,416,000** | **756,000 (10.2%) higher than the exact reservation** |
| Concurrency       | 1                    | **1**         | matches                                               |

The token expectation is not derivable from the approved amendment: replacing two
8-request/100k/25k D1 allowances with two 24-request/150k/40k allowances adds
130,000 tokens per model, giving 1,236,000 per model and 7,416,000 for six. The
expectation is a conservative overshoot, not an error that blocks dispatch — it
still fits the predeclared total-token ceiling. The enforcement uses the exact
reservation, so the higher figure is not consumed unless models actually use it.

### 5.3 Ceilings and the required amendment

| Field             | Predeclared Stage 2 ceiling | Verified requirement | Amendment                           |
| ----------------- | --------------------------- | -------------------- | ----------------------------------- |
| Executions        | 98                          | 84                   | none                                |
| Provider requests | 510                         | **540**              | **required: 510 → 540**             |
| Input tokens      | 6,580,000                   | 6,240,000            | none                                |
| Output tokens     | 1,162,000                   | **1,176,000**        | **required: 1,162,000 → 1,176,000** |
| Total tokens      | 9,700,000                   | 7,416,000            | none                                |
| Estimated cost    | $4.50                       | $3.86496             | none                                |
| Wall clock        | 22h                         | 18h24m               | none                                |
| Concurrency       | 1                           | 1                    | none                                |

The approved revision-3 D1 allowance raises the screening demand above two
predeclared ceilings. The exact authorization amendment is:

```text
Stage 2 ceiling amendment (corpus revision 3)
  provider requests:  510       -> 540
  output tokens:      1,162,000 -> 1,176,000
  unchanged:          executions 98, input 6,580,000, total 9,700,000,
                      cost $4.50, wall 22h, concurrency 1
  rationale: two screening D1 workloads now carry the 24-request / 150k / 40k
             revision-2 allowance, adding 32 requests and 30,000 output tokens
             per candidate.
```

The run command below passes these as amendment flags; without them the enforcer
refuses the request past the predeclared ceiling and the run stops.

### 5.4 Recommended Stage 2 ceilings and cost

| Field             | Value                                                   |
| ----------------- | ------------------------------------------------------- |
| Executions        | 84                                                      |
| Provider requests | 540                                                     |
| Input tokens      | 6,240,000                                               |
| Output tokens     | 1,176,000                                               |
| Total tokens      | 7,416,000                                               |
| Estimated cost    | **$3.87** (list-price estimate, § pricing confirmation) |
| Wall clock        | 18h24m                                                  |
| Concurrency       | 1                                                       |

Per-model estimated cost: `deepseek-v4-pro` $2.1490, `deepseek-v4.1-flash`
$0.5472, `inkling-2-small` $0.5080, `gpt-oss:120b` $0.2736, `glm-5.3-flash`
$0.2540, `nemotron-3-super` $0.1332; total **$3.8650**.

### 5.5 Cumulative campaign (reported, not enforced against Stage 2)

| Field                        | Stage 1   | Stage 2 reserved | Cumulative |
| ---------------------------- | --------- | ---------------- | ---------- |
| Attempts                     | 27        | 84               | 111        |
| Requests                     | 171       | 540              | 711        |
| Input tokens (upper bound)   | 649,574   | 6,240,000        | 6,889,574  |
| Output tokens (upper bound)  | 181,302   | 1,176,000        | 1,357,302  |
| Total tokens (upper bound)   | 830,876   | 7,416,000        | 8,246,876  |
| Estimated cost (upper bound) | $0.4603   | $3.8650          | $4.3253    |
| Wall clock                   | 9m 3.853s | 18h24m           | ≈18h33m    |

Stage 1 consumption is **not** seeded into the Stage 2 enforcer
(`-history-seed=false`); it is used only for duplicate detection and reporting.
Unused Stage 1 allocation is not transferred.

## 6. Assessment independence

- Every D7 artifact is supplied by the fixture (or named in the prompt) with a
  frozen label; **no candidate produces the artifact under assessment**, so no
  model can assess its own output.
- Scoring is deterministic against the frozen label and the rubric (verdict +
  ≥2 resolving citations); no LLM judge is used in Stage 2. There is therefore no
  self-assessment path and **no governance blocker**.
- `gpt-oss:120b-cloud` is a candidate and **cannot** serve as the final report's
  independent assessor if it is recommended for implementation or review. The
  independent assessor, if one is used for the production recommendation, must be
  from a different model family (`ADVANCEMENT-CRITERIA.md` §5); no assessor is
  selected here.

## 7. Execution command

```bash
git switch --detach <this-merge-commit>
go build -o /tmp/cloud-eval-bin-s2/cloudmodeleval ./cmd/cloudmodeleval
go build -o /tmp/cloud-eval-bin-s2/sop ./cmd/sop
shasum -a 256 /tmp/cloud-eval-bin-s2/cloudmodeleval /tmp/cloud-eval-bin-s2/sop
go version -m /tmp/cloud-eval-bin-s2/sop | grep vcs.revision

SOP_CLOUD_EVAL_AUTHORIZED=1 /tmp/cloud-eval-bin-s2/cloudmodeleval \
  -stage screening -allow-live \
  -corpus evals/cloud-model-v3 \
  -pricing evals/cloud-model-v3/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -sop-binary /tmp/cloud-eval-bin-s2/sop \
  -source-revision <this-merge-commit> \
  -execution-limit 84 -request-limit 540 -token-limit 7416000 \
  -input-token-limit 6240000 -output-token-limit 1176000 \
  -cost-limit 3.87 -wall-limit 18h24m \
  -history docs/reports/evidence/cloud-model-stage1/historical-attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v2/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v3/scope-a/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v3/scope-b/attempts-smoke.jsonl \
  -corrections docs/reports/evidence/cloud-model-stage1/corrections.jsonl \
  -history-corpus-digest 4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09 \
  -history-seed=false \
  -models deepseek-v4.1-flash:cloud,glm-5.3-flash:cloud,deepseek-v4-pro:cloud,inkling-2-small:cloud,nemotron-3-super:cloud,gpt-oss:120b-cloud \
  -out /tmp/cloud-model-eval-stage2
```

Dispatch is refused without both `-allow-live` and `SOP_CLOUD_EVAL_AUTHORIZED=1`.
Do not run a competing inference campaign concurrently.

## 8. Stop and resume

**Stop** (the harness does this by itself) on a ceiling refusal, a pre-dispatch
harness configuration failure, an unbounded-usage stop, a security or lifecycle
violation, or cancellation.

An ordinary model-quality failure, a workload-budget-exhausted execution, or a
bounded unknown-usage execution is an **evaluation outcome**; the stage continues.

**Resume** without resetting consumption:

1. Read `attempts-screening.jsonl` and list the missing or non-final pairs.
2. Rerun the same command with `-pairs` naming exactly those pairs, append the
   Stage 2 attempts file to `-history`, keep `-history-seed=false`, and reduce the
   ceiling flags by exactly the committed consumption.
3. The duplicate guard refuses any pair already executed under the current digest.
   Do not retry a completed pair, substitute a model, change a limit, or raise a
   ceiling.

## 9. Remaining risks

| Risk                                  | State                                                                                                                                         |
| ------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| D1 exploration may exceed 24 requests | measured minimum 4; revision-2 evidence shows exploratory models using 8–24. A budget-exhausted D1 execution is a recorded evaluation outcome |
| Pricing is a list-price estimate      | currency assumed USD; no cache or off-peak discount; not an invoice                                                                           |
| Two dimension cells per model         | a 2-workload cell is coarse; no superiority claim is made from it                                                                             |
| Cancellation path                     | not exercised by screening workloads; `cancellation_honored` is recorded but E6 remains unverified                                            |

## 10. Operator authorization packet

```text
Cloud Model Evaluation Stage 2 (screening) authorization — corpus revision 3

Operator: ______________________   Date: ____________

Preconditions acknowledged:
  [ ] corpus revision 3 frozen at 149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48
  [ ] revisions 1 and 2 preserved byte for byte
  [ ] six candidates retained; beam:cloud exclusion preserved
  [ ] deterministic qualification of all 14 screening workloads passed
  [ ] no self-assessment path; D7 labels frozen and scored deterministically

Required ceiling amendment (approved revision-3 allowance):
  provider requests:  510       -> 540
  output tokens:      1,162,000 -> 1,176,000

Stage 2 ceilings:
  executions:        84
  provider requests: 540
  input tokens:      6,240,000
  output tokens:     1,176,000
  total tokens:      7,416,000
  estimated cost:    $3.87 (list-price estimate)
  wall clock:        18h24m
  concurrency:       1

Confirmation: all 84 executions can proceed under this envelope.
  [ ] confirmed

Authorization:  [ ] Stage 2 screening authorized   [ ] not authorized

Signature: ______________________
```

Stage 2 is **not authorized** by this document. Stage 3 remains unauthorized.
