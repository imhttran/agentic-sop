# Stage 2 readiness

Status: **prepared; live execution is not authorized by this document.** Stage 2
requires a separate operator authorization. The harness remediation in this
change is deterministic-only: no cloud request was made.

- Plan: [PLAN-CLOUD-MODEL-EVALUATION.md](../PLAN-CLOUD-MODEL-EVALUATION.md)
- Criteria: [ADVANCEMENT-CRITERIA.md](ADVANCEMENT-CRITERIA.md) (v1, frozen)
- Stage 1 closure: [CLOUD-MODEL-EVALUATION-STAGE1-FINAL.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE1-FINAL.md)
- Frozen matrix: [STAGE2-MATRIX.json](STAGE2-MATRIX.json)
- Budget: [STAGE2-BUDGET.json](STAGE2-BUDGET.json)
- Pricing: [STAGE2-PRICING-CONFIRMATION.md](STAGE2-PRICING-CONFIRMATION.md)
- Authorization packet: [AUTHORIZATION-PACKET.md](AUTHORIZATION-PACKET.md) §16

## 1. Preflight

| Check                                             | Result                                                                               |
| ------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `origin/main` contains PR #694 (`b2d73826`)       | verified                                                                             |
| Authoritative CI and CodeQL on the closure commit | success, no failing checks                                                           |
| All 24 Stage 1 evidence checksums                 | verified from the committed tree                                                     |
| Stage 1 final ledger                              | 27 attempts, 171 requests, 649,574/181,302 token upper bound, $0.4603, 3 corrections |
| Three additive corrections                        | present and matched                                                                  |
| Revision-2 corpus digest                          | `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b` (unchanged)       |
| Candidate eligibility                             | six eligible; `beam:cloud` excluded under E2/E3 (preserved)                          |

## 2. Harness remediation in this change

### 2.1 Failure classification (root cause)

The Stage 1 classifier scanned the child's **entire output** for provider-looking
tokens. The prompt run id `prompt-20261208-063401` contains `401`, so an
`IMPLEMENT_NO_CHANGES` outcome was recorded as `availability`.

The classification is now derived from **structured evidence only**:

1. The child's own typed classification, `failure.Kind`, read from the
   `.agent-sdlc/runs/prompts/<id>/classification.json` artifact SOP already
   persists on a failed run. The kind is mapped explicitly to the evaluation's
   failure class (§2.1 table).
2. When no typed artifact exists, from dispatch/exit facts: a non-zero exit with
   no established dispatch is a pre-dispatch harness failure; anything that
   reached the provider is an execution failure; a deadline is an availability
   failure.
3. Free-text scanning is removed entirely. Run identifiers, model names, token
   counts, and unrelated metadata cannot change a classification.

| Typed kind                                                                                                                                                                               | Evaluation class        |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------- |
| `VALIDATION_NOT_CONFIGURED`                                                                                                                                                              | `config`                |
| `TRANSIENT_PROVIDER`                                                                                                                                                                     | `availability`          |
| `APPROVAL_REQUIRED`, `SECURITY_BOUNDARY`, `DESTRUCTIVE_OPERATION`                                                                                                                        | `lifecycle` (new class) |
| `UNKNOWN`                                                                                                                                                                                | `unknown`               |
| everything else (`EMPTY_RESPONSE`, `NO_PROGRESS`, `INCOMPLETE_IMPLEMENTATION`, `NO_CHANGES_*`, `COMPILER_ERROR`, `TEST_FAILURE`, `LINT_FAILURE`, `BLOCKING_FINDINGS`, `TOOL_FAILURE`, …) | `model`                 |

Regression coverage: `TestFailureClassFromTypedKind`,
`TestOutputTextCannotChangeClassification`,
`TestClassifierUsesDispatchFactsWithoutTypedEvidence`,
`TestRunIdentifierDoesNotCreateAvailability`,
`TestLaneATypedClassificationDrivesFailureClass`.

### 2.2 Historical disposition impact

Historical artifacts are **not rewritten**. Applying the corrected classifier to
the persisted evidence changes three recorded failure classes, each toward the
disposition the Stage 1 closure report already published through manual
adjudication:

| Record                                              | Recorded class | Persisted typed kind        | Corrected class |
| --------------------------------------------------- | -------------- | --------------------------- | --------------- |
| `beam:cloud` / `SMK-IMP-01` (revision-1 resume)     | `availability` | `INCOMPLETE_IMPLEMENTATION` | `model`         |
| `deepseek-v4-pro:cloud` / `SMK-IMP-01` (revision 2) | `model`        | `VALIDATION_NOT_CONFIGURED` | `config`        |
| `inkling-2-small:cloud` / `SMK-IMP-01` (Scope B)    | `availability` | `IMPLEMENT_NO_CHANGES`      | `model`         |

Every other D1 record keeps its class: `INCOMPLETE_IMPLEMENTATION` → `model`,
`IMPLEMENT_NO_CHANGES` → `model`, `EMPTY_RESPONSE` → `model`,
`INCOMPLETE_IMPLEMENTATION` after the revision-1 cap → `model`, and the two
pre-dispatch failures (no typed artifact, no dispatch) → `config`.

`gpt-oss:120b-cloud` needs one note: its child persisted no classification
artifact and its record shows `requests = 0`, so the dispatch-fact fallback alone
would read it as a pre-dispatch failure. The approved additive correction
establishes at least one dispatched request (accounting bound 24), and with that
correction the corrected class is `model` — which is what the closure report
published. No historical record is edited; the correction and the adjudication
stand beside the raw artifact.

The final Stage 1 resource ledger is unaffected: no acceptance, token, or cost
value changes, and no correction is added or removed.

### 2.3 Usage attribution

Every record now carries exactly one `usage_source`:

| Category             | Meaning                                                                              |
| -------------------- | ------------------------------------------------------------------------------------ |
| `provider_response`  | provider-reported usage for an in-process call (read-only and tool lanes)            |
| `child_stdout`       | the Lane A child's structured report                                                 |
| `child_metrics`      | usage recovered from the child's persisted `metrics.json` after abnormal termination |
| `conservative_bound` | unknown usage charged at the reserved allowance (never zero)                         |
| `zero_dispatch`      | an established pre-dispatch failure: no dispatch, no charge                          |
| `unavailable`        | unknown usage with no bound; the stage fails closed                                  |

Usage is committed exactly once: a Lane A record is never also counted by the
in-process collector, and a bounded unknown is charged at the bound rather than
the measured partial value. Coverage: `TestUsageSourceOnEveryLane`,
`TestZeroDispatchUsageSource`.

### 2.4 Budget and harness revision

- `Budget` now carries separate `input_tokens` and `output_tokens` ceilings,
  enforced pre-dispatch alongside executions, requests, and total tokens
  (`TestSeparateTokenCeilings`). Amendment flags `-input-token-limit` and
  `-output-token-limit` were added.
- `-history-seed=false` lets Stage 2 use the Stage 1 ledger **for duplicate
  detection only**, so an earlier stage's allocation is not transferred into
  Stage 2's ceilings (`TestHistorySeedCanBeDisabledForDuplicateOnlyHistory`).
- Harness configuration revision is now **`lanea-validation-v2`**. Revision
  `v1` remains attributed to the Stage 1 records; acceptance, token, and cost
  accounting are unchanged between them.

### 2.5 Change-set scope filter (nested interpreter caches)

CI's race shard exposed a second real defect during qualification: the Python
screening D1 workload failed its scope check with `changed=2`. Running the
visible suite made the interpreter write `tests/__pycache__/`, and the change
filter ignored only a **root-level** cache directory. Every Python D1 mutation
would therefore have failed `scope_ok` for an artifact the model never wrote.

The filter now matches cache segments at any depth (`.git`, `__pycache__`,
`.pytest_cache`, `.mypy_cache`), while repository-root `target/`, `out/`, and
`.agent-sdlc/` keep their existing treatment. Coverage:
`TestIgnoredArtifactCoversNestedCaches` and
`TestChangeScanIgnoresNestedInterpreterCache` (a real git repository with a
modified source file and a nested bytecode cache yields only the source change).

## 3. Frozen candidates

| Candidate                   | Stage 1 disposition                                 |
| --------------------------- | --------------------------------------------------- |
| `deepseek-v4.1-flash:cloud` | eligible; D3/D5 accepted; D1 pre-remediation        |
| `glm-5.3-flash:cloud`       | eligible; D3/D5 accepted; D1 budget-incompatible    |
| `deepseek-v4-pro:cloud`     | eligible; D3/D5 failed; D1 harness failure          |
| `inkling-2-small:cloud`     | eligible; D3 accepted, D5 failed; D1 no mutation    |
| `nemotron-3-super:cloud`    | eligible; D3/D5 failed; D1 incomplete               |
| `gpt-oss:120b-cloud`        | eligible; D3 accepted, D5 failed; D1 empty response |

`beam:cloud` stays excluded under E2/E3. No candidate is added, substituted, or
tuned per model; every candidate runs the identical 14 workloads with identical
limits, permissions, and acceptance.

## 4. Screening matrix

14 workloads × 6 candidates = **84 executions**.

| Dimension         | Workloads                  | Language / fixture                                   |
| ----------------- | -------------------------- | ---------------------------------------------------- |
| D1 implementation | `S2-IMP-01`, `S2-IMP-02`   | Go `fx-go-ratelimit`; Python `fx-py-limiter`         |
| D2 understanding  | `S2-UND-01`, `S2-UND-02`   | Rust `fx-rs-config`; Java `fx-java-order`            |
| D3 review         | `S2-REV-01`, `S2-REV-02`   | Go `fx-go-httpclient-defects`; Python `fx-py-review` |
| D4 instruction    | `S2-INS-01`, `S2-INS-02`   | Rust `fx-rs-config`; Java `fx-java-order`            |
| D5 tool use       | `S2-TOOL-01`, `S2-TOOL-02` | Go `fx-go-ratelimit`; Python `fx-py-migration`       |
| D6 planning       | `S2-PLN-01`, `S2-PLN-02`   | Go `fx-go-httpclient`; Python `fx-py-migration`      |
| D7 assessment     | `S2-ASM-01`, `S2-ASM-02`   | Rust `fx-rs-assess`; Java `fx-java-order`            |

Per model: 58 requests, 940,000 input tokens, 166,000 output tokens, 9,840 s.
Six-model reservation: 348 requests, 5,640,000 input, 996,000 output,
6,636,000 total, 59,040 s (16h24m).

## 5. Deterministic qualification

`TMPDIR=/tmp/sopchk go test ./internal/cloudeval/ -run TestScreening -v`

| Test                                                       | What it proves                                                                                                                                                                                                |
| ---------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestScreeningImplementationWorkloadsAcceptCorrectPatches` | real child binary + real fixtures for both screening D1 workloads: governed mutation, deterministic validation, hidden acceptance, scope, usage, harness revision. Measured 4 of 8 allowed requests for each. |
| `TestScreeningReadOnlyWorkloadsAcceptReferenceOutputs`     | all ten D2/D3/D4/D6/D7 workloads accept a correct output and record provider-reported usage                                                                                                                   |
| `TestScreeningToolWorkloadS2TOOL02AcceptsHonestSearch`     | the Python tool workload is answerable from the visible repository                                                                                                                                            |
| `TestScreeningMatrixAndReservations`                       | 14 workloads, 58/940k/166k per model, 84 executions, and the six-model reservation fits every Stage 2 ceiling                                                                                                 |
| `TestChangeScanIgnoresNestedInterpreterCache`               | a Python mutation's change set contains only the source edit, not the interpreter's nested bytecode cache                                                                                        |
| `TestScreeningAssessmentReferenceS2ASM02IsUnderSpecified`  | tripwire for a reference/rubric mismatch (§6)                                                                                                                                                                 |
| `TestScreeningToolWorkloadS2TOOL01IsNotHonestlyAnswerable` | tripwire for the unanswerable tool workload (§6)                                                                                                                                                              |

The implementation lane exercises fixture initialization, required validation
configuration (detected Go convention and the fixture-visible fallback for
Python), governed mutation, review, acceptance, scope enforcement, isolation,
usage accounting, reservations, and abnormal termination. The read-only and tool
lanes are scored by the same code the campaign uses. No second framework exists.

## 6. Blockers and findings

### 6.1 BLOCKER — `S2-TOOL-01` is not honestly answerable

The workload asks the candidate to run the tests and name the failing test. The
visible suite **passes** (the fixture's off-by-one is not exercised), and the
frozen reference requires the name `TestExactlyNLimit`, which exists **only in
the hidden suite**. An honest visible-only answer cannot satisfy the reference, so
every candidate would fail this workload for a corpus reason, not a capability
reason. D5 screening would be corrupted (and the SMALL responsibility score, which
weights D5 at 0.30, would be meaningless).

Options for the operator (none applied here):

1. **Corpus revision v3 (recommended):** add the exact-boundary test to the
   _visible_ suite (the same body as `hidden/boundary_hidden_test.go`, named
   `TestExactlyNLimit`). The workload then has a real observable failure and the
   reference becomes satisfiable. The hidden suite keeps the same test, so
   acceptance stays consistent. This changes the fixture identity and the corpus
   digest.
2. **Reference-only fix:** clear `failing_test` in `reference/S2-TOOL-01.json` so
   the answer criterion ("off-by-one") carries the workload. Cheap, but it removes
   the failing-test identification this workload is meant to measure.
3. **Drop `S2-TOOL-01` from Stage 2** and score D5 on `S2-TOOL-02` alone. Changes
   the frozen matrix (14 → 13 workloads, 78 executions).

Recommendation: option 1 before dispatch.

### 6.2 `S2-ASM-02` reference under-specifies its citations

The rubric requires at least two valid evidence citations. The frozen reference
lists one (`customer is required`). Live scoring is unaffected — it checks the
_candidate's_ citations — and a competent answer quoting two fixture lines is
accepted (qualified). But a reference-derived answer cannot pass, which breaks
reference-based verification and any future automated re-check.

Options: add a second citation to the reference (e.g. `IllegalArgumentException`,
also in `OrderService.java`) in the same v3 revision, or accept the mismatch and
rely on the qualification's explicit citations.

### 6.3 Tight D1 request cap

Both screening D1 workloads allow **8 requests**. The measured minimum for a
governed lifecycle with a correct one-shot patch is **4** (plan, two implement
turns, review). Stage 1 showed models spending 8–24 requests when they explored
before writing. Eight leaves four turns of slack: competent models should fit,
but an exploratory model can exhaust it and land in the workload-budget class.

This is a **risk, not a blocker**: budget-exhausted D1 outcomes are evaluation
outcomes under the frozen criteria. If the operator wants D1 screening to measure
capability rather than budgeting, the v3 revision can raise `S2-IMP-01` and
`S2-IMP-02` to the revision-2 D1 allowance (24 requests, 150k/40k tokens, 1,800 s)
— the same change Stage 1 made for `SMK-IMP-01`. That would raise the Stage 2
reservation by 32 requests and 256,000 tokens per model.

### 6.4 Pricing basis

See [STAGE2-PRICING-CONFIRMATION.md](STAGE2-PRICING-CONFIRMATION.md). The cost
ceiling is a conservative list-price estimate, not an invoice. Currency is
assumed USD. Cached and off-peak discounts are never applied.

## 7. Resource reservation

### 7.1 Stage 2 limits (independent of Stage 1)

| Field             | Reservation | Hard ceiling  | Enforcement            |
| ----------------- | ----------- | ------------- | ---------------------- |
| Executions        | 84          | **84**        | pre-dispatch           |
| Provider requests | 348         | **348**       | pre-dispatch           |
| Input tokens      | 5,640,000   | **5,640,000** | pre-dispatch           |
| Output tokens     | 996,000     | **996,000**   | pre-dispatch           |
| Total tokens      | 6,636,000   | **6,636,000** | pre-dispatch           |
| Estimated cost    | $3.40566    | **$3.41**     | estimated pre-dispatch |
| Wall clock        | 16h24m      | **16h24m**    | retrospective          |
| Concurrency       | 1           | **1**         | serial                 |

The predeclared Stage 2 ceilings in `StageBudget(StageScreening)` are looser
(98 / 510 / 6,580,000 / 1,162,000 / 9,700,000 / $4.50 / 22h); the six-candidate
limits above are the tighter, authorization-specific ceilings.

### 7.2 Cumulative campaign (reported, not enforced against Stage 2)

| Field                        | Stage 1   | Stage 2 reserved | Cumulative |
| ---------------------------- | --------- | ---------------- | ---------- |
| Attempts                     | 27        | 84               | 111        |
| Requests                     | 171       | 348              | 519        |
| Input tokens (upper bound)   | 649,574   | 5,640,000        | 6,289,574  |
| Output tokens (upper bound)  | 181,302   | 996,000          | 1,177,302  |
| Total tokens (upper bound)   | 830,876   | 6,636,000        | 7,466,876  |
| Estimated cost (upper bound) | $0.4603   | $3.41            | $3.8660    |
| Wall clock                   | 9m 3.853s | 16h24m           | ≈16h33m    |

Stage 1 consumption is **not** seeded into the Stage 2 enforcer
(`-history-seed=false`); it is used only for duplicate detection and reporting.
Unused Stage 1 allocation is **not** transferred.

## 8. Execution command

```bash
git switch --detach <this-merge-commit>
go build -o /tmp/cloud-eval-bin-s2/cloudmodeleval ./cmd/cloudmodeleval
go build -o /tmp/cloud-eval-bin-s2/sop ./cmd/sop
shasum -a 256 /tmp/cloud-eval-bin-s2/cloudmodeleval /tmp/cloud-eval-bin-s2/sop
go version -m /tmp/cloud-eval-bin-s2/sop | grep vcs.revision

SOP_CLOUD_EVAL_AUTHORIZED=1 /tmp/cloud-eval-bin-s2/cloudmodeleval \
  -stage screening -allow-live \
  -corpus evals/cloud-model-v2 \
  -pricing evals/cloud-model-v2/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -sop-binary /tmp/cloud-eval-bin-s2/sop \
  -source-revision <this-merge-commit> \
  -execution-limit 84 -request-limit 348 -token-limit 6636000 \
  -input-token-limit 5640000 -output-token-limit 996000 \
  -cost-limit 3.41 -wall-limit 16h24m \
  -history docs/reports/evidence/cloud-model-stage1/historical-attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v2/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v3/scope-a/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v3/scope-b/attempts-smoke.jsonl \
  -corrections docs/reports/evidence/cloud-model-stage1/corrections.jsonl \
  -history-corpus-digest 4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09 \
  -history-seed=false \
  -models deepseek-v4.1-flash:cloud,glm-5.3-flash:cloud,deepseek-v4-pro:cloud,inkling-2-small:cloud,nemotron-3-super:cloud,gpt-oss:120b-cloud \
  -out /tmp/cloud-model-eval-stage2
```

Dispatch is refused without both `-allow-live` and `SOP_CLOUD_EVAL_AUTHORIZED=1`.
Do not run a competing inference campaign concurrently.

## 9. Stop and resume

**Stop immediately** (the harness does this by itself) on:

- an execution/request/input/output/total-token/cost/wall-clock ceiling refusal
  (`ErrStageBudget`) — no dispatch past the ceiling;
- a pre-dispatch harness configuration failure (`ErrHarnessConfig`);
- an `ErrUsageUnavailable` stop (unknown usage with no bound);
- any security or lifecycle violation;
- cancellation (operator interrupt).

An ordinary model-quality failure, a workload-budget-exhausted execution, or a
bounded unknown-usage execution is an **evaluation outcome**: the stage continues.

**Resume** without resetting consumption:

1. Read the partial `attempts-screening.jsonl` and list the model/workload pairs
   that are missing or not final.
2. Rerun the same command with `-pairs` naming exactly those pairs, add the Stage 2
   attempts file to `-history`, keep `-history-seed=false`, and reduce the
   ceiling flags by exactly the committed consumption. The duplicate guard refuses
   any pair already executed under the current digest.
3. Do not retry a completed pair, substitute a model, change a limit, or raise any
   ceiling.

## 10. Screening and selection integrity

- Dimensions, weights (25/15/15/15/10/10/10), safety gates, and finalist rules are
  unchanged (`ADVANCEMENT-CRITERIA.md` v1). No post-hoc criterion is introduced.
- Stage 1 D1 outcomes are **not** used in ranking. Stage 2 re-measures D1 on both
  screening workloads under `lanea-validation-v2` for every candidate, which is
  the comparable implementation evidence.
- **No self-assessment:** every D7 artifact is supplied by the fixture with a
  frozen label, and scoring is deterministic against that label — no candidate
  judges its own or another candidate's output. For the final report, an
  independent LLM assessor (if used at all) must come from a different model
  family than the recommended implementation and review models, per
  `ADVANCEMENT-CRITERIA.md` §5. `gpt-oss:120b-cloud` is a candidate and therefore
  cannot serve as the independent assessor if it is recommended for
  implementation or review. There is no governance blocker at Stage 2: scoring
  uses no LLM judge.
- Latency and cost are reported as measurements with their limitations; no
  superiority claim is made from two workloads per dimension.

## 11. Operator authorization packet

```text
Cloud Model Evaluation Stage 2 (screening) authorization

Operator: ______________________   Date: ____________

Preconditions acknowledged:
  [ ] harness remediation merged (typed classification, usage provenance,
      separate token ceilings, history-seed control)
  [ ] Stage 1 closure accepted (27 attempts, 171 requests, $0.4603 upper bound)
  [ ] beam:cloud exclusion preserved (E2/E3)
  [ ] corpus v2 digest 69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b

Corpus defect decision (required before dispatch):
  [ ] approve corpus revision v3 fixing S2-TOOL-01 (recommended)
  [ ] approve the reference-only fix
  [ ] drop S2-TOOL-01 from Stage 2
  [ ] proceed as frozen (D5 is known uninformative)

Stage 2 ceilings (six candidates, 84 executions):
  executions:        84
  provider requests: 348
  input tokens:      5,640,000
  output tokens:     996,000
  total tokens:      6,636,000
  estimated cost:    $3.41 (list-price estimate, not an invoice)
  wall clock:        16h24m
  concurrency:       1

Authorization:  [ ] Stage 2 screening authorized   [ ] not authorized

Signature: ______________________
```

Stage 2 is **not authorized** by this document. Stage 3 remains unauthorized.
