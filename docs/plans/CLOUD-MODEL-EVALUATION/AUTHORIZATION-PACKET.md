# Operator authorization packet

Status: **prepared, not authorized.** Signing this packet authorizes planning and the
SOP review workflow for this PR only. It does **not** authorize any model request.

## 1. What is being authorized now

- Evaluation planning.
- Read-only infrastructure assessment (already performed; results in
  [PLAN-CLOUD-MODEL-EVALUATION.md](../PLAN-CLOUD-MODEL-EVALUATION.md) §3).
- Opening and reviewing this planning PR through the normal SOP workflow.

Nothing else. In particular, this signature does not authorize Stage 1.

## 2. What remains unauthorized

- Any live model request, smoke test, or evaluation execution.
- Any change to production model assignments, global `.env`, routing, JEV, adaptive
  routing, Semantic Routing Stage 0, MAOP-005, database schema, or orchestration
  defaults.
- Any change to the CLEF or Pplx decision-adapter configuration.
- Any publication, commit, push, or integration of evaluation artifacts into the
  production repository.

## 3. Independence

This evaluation is independent of MAOP-005 and Semantic Routing Stage 0. It reuses
their measurement infrastructure only. Its corpus, thresholds, authorization, and
conclusions are separate. A result here does not advance, block, or reinterpret either
effort, and the MAOP-005 budget remediation is used as a control, not re-litigated.

## 4. Inputs to freeze at signature

| Input         | Value                                                                                                           |
| ------------- | --------------------------------------------------------------------------------------------------------------- |
| Base commit   | `origin/main` at Stage 1 authorization                                                                          |
| Candidate set | `beam:cloud`, `deepseek-v4-pro:cloud`, `glm-5.3-flash:cloud`, `inkling-2-small:cloud`, `nemotron-3-super:cloud` |
| Baseline set  | `deepseek-v4.1-flash:cloud`, `gpt-oss:120b-cloud`                                                               |
| Corpus        | `evals/cloud-model/`, `CORPUS.sha256` recomputed and matched                                                    |
| Pricing       | `evals/cloud-model/pricing.json`, operator-signed                                                               |
| Criteria      | [ADVANCEMENT-CRITERIA.md](ADVANCEMENT-CRITERIA.md) version 1                                                    |
| Budgets       | [BUDGETS.md](BUDGETS.md) ceilings                                                                               |
| Decoding      | [HARNESS.md](HARNESS.md) §3                                                                                     |
| Adjudicators  | named before Stage 3; not candidates                                                                            |

## 5. Stage authorizations (separate signatures)

Each stage requires its own signature. A signature is valid only for the named stage,
model set, corpus hash, and budget cap.

### Stage 1 — smoke

| Field              | Value                                                           |
| ------------------ | --------------------------------------------------------------- |
| Executions         | ≤ 21 (7 models × 3 workloads)                                   |
| Requests           | ≤ 150 (modeled 119 + 25%)                                       |
| Tokens             | ≤ 2.4M (modeled 1.87M × 1.25 = 2.34M, rounded up)               |
| Money              | ≤ $1.20 (modeled $0.91 + 25%; cumulative $1.20)                 |
| Wall clock         | ≤ 6 h serial                                                    |
| Authorizes         | Endpoint/auth check, schema, tools, usage, budget, cancellation |
| Does not authorize | Stage 2                                                         |

### Stage 2 — screening

| Field              | Value                                           |
| ------------------ | ----------------------------------------------- |
| Executions         | ≤ 98 (survivors × 14)                           |
| Requests           | ≤ 510 (modeled 406 + 25%)                       |
| Tokens             | ≤ 9.7M (modeled 7.74M + 25%)                    |
| Money              | ≤ $4.50 (modeled $3.59 + 25%; cumulative $5.70) |
| Wall clock         | ≤ 22 h serial (≤ 14 h at 2-way)                 |
| Authorizes         | Capability measurement and finalist selection   |
| Does not authorize | Stage 3, production change                      |

### Stage 3 — held-out

| Field              | Value                                                                     |
| ------------------ | ------------------------------------------------------------------------- |
| Executions         | ≤ 108 (ceiling; with F finalists, F × 36)                                 |
| Requests           | ≤ 675 (modeled 540 + 25%)                                                 |
| Tokens             | ≤ 12.3M (modeled 9.77M × 1.25 = 12.22M, rounded up)                       |
| Money              | ≤ $21.40 (modeled $17.08 × 1.25 = $21.354, rounded up; cumulative $27.10) |
| Wall clock         | ≤ 26 h serial (≤ 18 h at 2-way)                                           |
| Authorizes         | Confirmation and the final report draft                                   |
| Does not authorize | Production model change                                                   |

The `Money`, `Tokens`, and `Requests` rows are **per-stage caps that include a 25%
operational margin** over the modeled ceilings in [BUDGETS.md](BUDGETS.md) §2–3.

Cumulative caps (the running total if every prior stage also used its full cap):

| Through | Requests | Tokens | Money  |
| ------- | -------- | ------ | ------ |
| Stage 1 | 150      | 2.4M   | $1.20  |
| Stage 2 | 660      | 12.1M  | $5.70  |
| Stage 3 | 1,335    | 24.4M  | $27.10 |

All three are inside the program cap of **$30 USD, 25M tokens, 1,400 requests, 70 h
serial-equivalent**. Token figures are rounded to `0.1M`.

Reproduction of the caps (modeled × 1.25, rounded up to the nearest `$0.10`):

| Stage          | Modeled                | × 1.25                  | Cap                  |
| -------------- | ---------------------- | ----------------------- | -------------------- |
| 1              | $0.907 / 1.869M / 119  | $1.134 / 2.336M / 149   | $1.20 / 2.4M / 150   |
| 2              | $3.590 / 7.742M / 406  | $4.487 / 9.678M / 508   | $4.50 / 9.7M / 510   |
| 3 (worst case) | $17.083 / 9.774M / 540 | $21.354 / 12.218M / 675 | $21.40 / 12.3M / 675 |

## 6. Pre-execution gates (all stages)

1. `git rev-parse HEAD` equals the authorized base commit; tree clean.
2. `CORPUS.sha256` and `MANIFEST.json` verify; no re-freeze.
3. `pricing.json` signed and unchanged.
4. `sop providers --models` shows each authorized model with the pinned digest.
5. Budget env and proxy ceiling set to the workload ceiling; the harness records
   which fired.
6. Isolation verified: a probe confirms writes outside the sandbox fail and
   non-loopback egress is denied. The host uses a short `TMPDIR` (for example
   `/tmp/sop-eval`); a long macOS temp path makes the Unix-socket isolation test fail
   with `bind: invalid argument`.
7. Adjudication plan for D3/D2/D7 in place (frozen labels; non-candidate adjudicators).
8. Artifact directory is outside the production repository.

## 7. Stop conditions

Stop and report, without continuing or substituting:

- any security or lifecycle violation;
- budget enforcement failure not isolated to one model;
- model unavailable (report id + error; no substitute);
- corpus or pricing hash mismatch;
- endpoint saturation or host memory pressure invalidating a block;
- material budget exhaustion before a stage completes;
- a held-out workload would need modification after screening results are observed.

A stop is recorded as an outcome, not deleted. Completed independent measurements are
kept.

## 8. Proposed execution interface (not implemented)

The implementation PR is expected to add one experiment-local command, for example:

```bash
# read-only discovery, no inference
go run ./cmd/cloudmodeleval -discover -endpoint http://127.0.0.1:11434

# Stage 1 (after signature)
go run ./cmd/cloudmodeleval -stage smoke \
  -corpus evals/cloud-model -pricing evals/cloud-model/pricing.json \
  -models beam:cloud,deepseek-v4-pro:cloud,glm-5.3-flash:cloud,inkling-2-small:cloud,nemotron-3-super:cloud,deepseek-v4.1-flash:cloud,gpt-oss:120b-cloud \
  -endpoint http://127.0.0.1:11434 -out <artifact-dir> -seed <frozen-seed>
```

The command must refuse to run if the corpus hash, pricing hash, or model id does not
match the packet. It must not be reachable from any default SOP path. The exact flag
names are proposals; the constraints are not.

## 9. Data handling

- Synthetic repositories only; no production code, credentials, or customer data.
- Artifacts outside the repository; durable evidence only if the operator asks.
- No secrets in records; `expharness` records model ids and hashes, not payloads with
  secrets.
- Sandbox network is loopback `127.0.0.1:11434` only.

## 10. Record

The operator records the result in `docs/reports/CLOUD-MODEL-EVALUATION.md` only after
Stage 3, naming the corpus hash, base commit, model ids and digests, budgets,
repetitions, cache conditions, all outcomes (including failures and exclusions), and
the criteria version. The report follows [REPORT-FORMAT.md](REPORT-FORMAT.md).

## 11. Signature

```text
Planning authorization (this PR)

Operator: ______________________   Date: ____________
Base commit: ___________________
Criteria version: 1
I authorize planning and the SOP review workflow only. No model request is authorized.

------------------------------------------------------------------

Stage 1 authorization (separate)

Operator: ______________________   Date: ____________
Model set: ____________________________________________________
Corpus sha256: ________________________________________________
Budget cap: $________   Request cap: ________   Token cap: ________
Signature: ______________________

------------------------------------------------------------------

Stage 2 authorization (separate)

Operator: ______________________   Date: ____________
Model set: ____________________________________________________
Budget cap: $________   Request cap: ________   Token cap: ________
Signature: ______________________

------------------------------------------------------------------

Stage 3 authorization (separate)

Operator: ______________________   Date: ____________
Finalists: ____________________________________________________
Budget cap: $________   Request cap: ________   Token cap: ________
Signature: ______________________
```

## 12. Stage 1 authorization record (2026-12-08)

Operator approval recorded: **Stage 1 only.** Stage 2 and Stage 3 remain
unauthorized.

| Field            | Authorized value                                                                                                                                                   |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Models           | `beam:cloud`, `deepseek-v4-pro:cloud`, `glm-5.3-flash:cloud`, `inkling-2-small:cloud`, `nemotron-3-super:cloud`, `deepseek-v4.1-flash:cloud`, `gpt-oss:120b-cloud` |
| Executions       | 22 maximum (1 historical + 21 planned; amended 2026-12-08)                                                                                                         |
| Requests         | 150 cumulative                                                                                                                                                     |
| Tokens           | 2.4M (input + output)                                                                                                                                              |
| Estimated cost   | $1.20 maximum                                                                                                                                                      |
| Wall clock       | 6 hours cumulative                                                                                                                                                 |
| Corpus           | `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`                                                                                                 |
| Status           | **AUTHORIZED — resumed 2026-12-08; stopped on the D1 request-limit/evidence blocker**                                                                              |
| Amendment        | [STAGE1-REMEDIATION-AMENDMENT.md](STAGE1-REMEDIATION-AMENDMENT.md)                                                                                                 |
| Partial results  | [CLOUD-MODEL-EVALUATION-STAGE1.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE1.md)                                                                                 |
| Original blocker | [STAGE1-READINESS-BLOCKER.md](STAGE1-READINESS-BLOCKER.md)                                                                                                         |

The original attempt (`SMK-IMP-01`, `beam:cloud`) failed before dispatch with a
Lane A configuration error and consumed one execution attempt with **zero**
requests, tokens, or cost. It is preserved as a harness configuration failure,
not a model-quality failure. Historical consumption is not reset. See the
amendment for the remediation, binary pinning, resume command, and stop
conditions.

## 13. Stage 1 revision 2 proposal (2026-12-08)

Status: **AUTHORIZED — executed 7 of 13; stopped on the Lane A validation-config/evidence blocker.**

Recovery report: [CLOUD-MODEL-EVALUATION-STAGE1-RECOVERY.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE1-RECOVERY.md).
The remaining six pairs require an operator decision on the validation
configuration and the `gpt-oss` evidence correction.

Operator authorization recorded in canonical SOP memory: revision-2 corpus,
13-execution recovery matrix, cumulative 27 attempts / 275 requests / 2,200,000
tokens / $1.10 / 5h 30m / N=1, corrected history seeded, revision-1 D1 excluded
from comparative scoring.

| Field               | Proposed value                                                                                 |
| ------------------- | ---------------------------------------------------------------------------------------------- |
| Corpus              | `evals/cloud-model-v2` @ `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`    |
| Recovery matrix     | 13 executions: 7 D1 under the revised allowance + 6 D3/D5 for nemotron, deepseek-v4.1, gpt-oss |
| Cumulative attempts | 27 (14 corrected historical + 13)                                                              |
| Provider requests   | 275 (251 reserved)                                                                             |
| Tokens              | 2,200,000 (2,064,046 reserved)                                                                 |
| Estimated cost      | $1.10 ($0.9850 reserved)                                                                       |
| Wall clock          | 5h 30m (4h 41m reserved)                                                                       |
| Concurrency         | N=1                                                                                            |

Full proposal, corrected ledger, revision provenance, recovery matrix, and
signature block: [STAGE1-D1-RECOVERY.md](STAGE1-D1-RECOVERY.md).

Historical corrections: [corrections.jsonl](../../reports/evidence/cloud-model-stage1/corrections.jsonl).
The original attempts and artifacts are preserved; corrections are additive.

Stage 2 and Stage 3 remain unauthorized.

## 14. Stage 1 Lane A remediation (2026-12-08)

Status: **remediation implemented and deterministically qualified; remaining
six executions require operator authorization.**

Remediation record:
[STAGE1-LANEA-REMEDIATION.md](STAGE1-LANEA-REMEDIATION.md).

| Field | Value |
| --- | --- |
| Corpus | `evals/cloud-model-v2` @ `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b` (unchanged) |
| Harness configuration revision | `lanea-validation-v1` |
| Corrected cumulative attempts | 21 (unchanged; no consumption reset) |
| Corrected cumulative requests | 154 (conservative accounting) |
| Corrected cumulative tokens | 616,087 in + 170,424 out upper bound |
| Corrected cumulative cost | $0.4438 upper bound |
| Corrected cumulative wall clock | 7m 46.637s |
| Historical corrections | 3 (`corrections.jsonl`) |
| D1 state | excluded from comparative scoring; pre-remediation harness |

### 14.1 Requested authorization (Scope A — remaining D3/D5)

Four executions: `nemotron-3-super:cloud` and `gpt-oss:120b-cloud` on
`SMK-REV-01` and `SMK-TOOL-01`. Independent of Lane A qualification.

### 14.2 Requested authorization (Scope B — remaining D1)

Two executions: `inkling-2-small:cloud` and `nemotron-3-super:cloud` on
`SMK-IMP-01` under the unchanged revision-2 limits (24 requests, 150,000 input
tokens, 40,000 output tokens, 1,800 s). Requires the deterministic Lane A
qualification recorded in §5 of the remediation document, which is complete.

### 14.3 Unchanged ceilings (no expansion requested)

Six execution attempts, 275 cumulative provider requests, 2,200,000 cumulative
tokens, $1.10 cumulative estimated cost, 5h 30m cumulative wall clock,
concurrency N=1. Scope A + Scope B reserve 6 attempts, 66 requests, 664,000
tokens, $0.1575, 1h 44m, which fits inside every ceiling.

A uniform D1 rerun across all seven candidates is **not** requested and is not
covered: it would need 28 attempts and $1.1282, exceeding both the attempt and
the cost ceilings.

```text
Stage 1 Lane A remediation — resume authorization

Operator: ______________________   Date: ____________

Scope A (remaining D3/D5):  [ ] authorized   [ ] not authorized
Scope B (remaining D1):     [ ] authorized   [ ] not authorized

Cumulative ceilings (unchanged):
  execution attempts: 27
  provider requests:  275
  total tokens:       2,200,000
  estimated cost:     $1.10
  wall clock:         5h 30m
  concurrency:        N=1

Harness configuration revision: lanea-validation-v1
Corpus (unchanged):             69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b
Historical consumption:         not reset; see corrected-ledger.json

Uniform D1 rerun:  [ ] authorized at new ceilings   [ ] not requested

Signature: ______________________
```

Stage 2 and Stage 3 remain unauthorized.

## 15. Stage 1 Scope A + Scope B authorization and completion (2026-12-08)

Status: **AUTHORIZED and COMPLETE.** Six authorized executions consumed; Stage 1
is closed. Stage 2 and Stage 3 remain unauthorized.

Operator decisions recorded in canonical SOP memory (2026-12-08):

- Accept PR #693 Lane A reliability remediation.
- Accept the corrected cumulative resource ledger and the deterministic
  end-to-end harness qualification.
- Accept harness configuration revision `lanea-validation-v1`.
- Authorize the remaining six Stage 1 executions (Scope A: four D3/D5; Scope B:
  two D1).
- Do **not** authorize a uniform D1 rerun, Stage 2, or Stage 3.

| Field | Final value |
| --- | --- |
| Execution attempts | 27 / 27 |
| Provider requests | 171 / 275 |
| Tokens (upper bound) | 830,876 / 2,200,000 |
| Estimated cost (upper bound) | $0.4603 / $1.10 |
| Wall clock | 9m 3.853s / 5h 30m |
| Concurrency | N=1 |
| Corpus | `evals/cloud-model-v2` @ `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b` (unchanged) |
| Source revision | `b733e45100eba06945e3d9938cf427288e37ec8e` |
| Harness configuration revision | `lanea-validation-v1` |
| Additive corrections | 3 (unchanged; not reset, not double-counted) |
| Security / lifecycle violations | 0 |

Results: [CLOUD-MODEL-EVALUATION-STAGE1-FINAL.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE1-FINAL.md).
Evidence and digests: `docs/reports/evidence/cloud-model-stage1-v3/`.

Stage 1 disposition: `beam:cloud` is excluded under predeclared criteria E2/E3
(invalid structured output and zero tool calls on `SMK-TOOL-01`). Six models are
eligible for Stage 2. D1 is not comparable and is not ranked.

Optional uniform D1 rerun (not authorized):
[STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md](STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md).

```text
Stage 1 closeout — operator acknowledgment

Operator: ______________________   Date: ____________

[x] Stage 1 complete; ceilings respected; no further Stage 1 executions authorized
[ ] Stage 2 authorized (separate packet required)
[ ] Uniform D1 rerun authorized (see proposal)

Signature: ______________________
```

Stage 2 and Stage 3 remain unauthorized.

## 16. Stage 2 readiness (2026-12-08)

Status: **prepared; Stage 2 is not authorized.** No live inference was performed
by this preparation.

Operator decisions recorded:

- Stage 1 closure and PR #694 accepted.
- The predeclared `beam:cloud` exclusion (E2/E3) is preserved.
- The six eligible candidates are retained; no model is added or substituted.
- The optional uniform Stage 1 D1 rerun is **declined**; historical D1 evidence is
  preserved without comparative ranking.
- Harness remediation and Stage 2 preparation are authorized; live Stage 2
  execution requires a separate authorization.

| Field | Value |
| --- | --- |
| Candidates | `deepseek-v4.1-flash:cloud`, `glm-5.3-flash:cloud`, `deepseek-v4-pro:cloud`, `inkling-2-small:cloud`, `nemotron-3-super:cloud`, `gpt-oss:120b-cloud` |
| Excluded | `beam:cloud` (Stage 1 E2/E3) |
| Workloads | 14 screening workloads (2 per dimension) |
| Executions | 84 (14 × 6) |
| Harness configuration revision | `lanea-validation-v2` |
| Corpus | `evals/cloud-model-v2` @ `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b` (unchanged) |
| Stage 2 ceilings | 84 executions / 348 requests / 5,640,000 input / 996,000 output / 6,636,000 total / $3.41 / 16h24m / N=1 |
| Stage 1 consumption | preserved, not seeded into Stage 2 (`-history-seed=false`), not reset |

Remediation: typed failure classification (no free-text matching), usage
provenance on every lane, separate input/output token ceilings, and a
history-seed control that separates stage limits from cumulative campaign limits.

**Blocker before dispatch:** `S2-TOOL-01` is not honestly answerable — the frozen
reference requires a test name that exists only in the hidden suite, and the
visible suite passes. The operator must choose a corpus fix or accept that D5 is
uninformative. See [STAGE2-READINESS.md](STAGE2-READINESS.md) §6.

Also recorded: `S2-ASM-02`'s reference lists one citation while the rubric
requires two (live scoring unaffected), and the frozen 8-request D1 cap is twice
the measured 4-request minimum.

Artifacts: [STAGE2-READINESS.md](STAGE2-READINESS.md),
[STAGE2-MATRIX.json](STAGE2-MATRIX.json),
[STAGE2-BUDGET.json](STAGE2-BUDGET.json),
[STAGE2-PRICING-CONFIRMATION.md](STAGE2-PRICING-CONFIRMATION.md).

Stage 2 and Stage 3 remain unauthorized.

## 17. Stage 2 corpus revision 3 (2026-12-08)

Status: **prepared and deterministically qualified; Stage 2 is not authorized.**

Operator decisions recorded:

- PR #697 and its deterministic harness qualification accepted.
- Approved amendments: expose the `S2-TOOL-01` boundary test in the visible
  suite; correct the `S2-ASM-02` reference to satisfy the minimum citation
  requirement; raise `S2-IMP-01` and `S2-IMP-02` to the revision-2 D1 allowance;
  create corpus revision 3; preserve all six candidates and all 14 workloads.
- Live Stage 2 execution remains unauthorized.

| Field | Value |
| --- | --- |
| Corpus | `evals/cloud-model-v3` @ `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48` |
| Revisions 1 and 2 | preserved byte for byte |
| Changed | 1 fixture (`fx-go-ratelimit`: added visible boundary test, renamed hidden twin), 2 workloads (`S2-IMP-01/02` limits), 1 reference (`S2-ASM-02` citations) |
| Unchanged | 16 fixtures, 27 workloads, 28 references, pricing, split |
| Candidates | six, unchanged; `beam:cloud` excluded (E2/E3) |
| Executions | 84 (14 × 6) |
| Harness configuration revision | `lanea-validation-v2` |

### 17.1 Verified resource envelope

| Field | Verified requirement | Predeclared Stage 2 ceiling |
| --- | --- | --- |
| Executions | 84 | 98 |
| Provider requests | **540** | **510 (amendment required)** |
| Input tokens | 6,240,000 | 6,580,000 |
| Output tokens | **1,176,000** | **1,162,000 (amendment required)** |
| Total tokens | 7,416,000 | 9,700,000 |
| Estimated cost | $3.8650 (ceiling $3.87) | $4.50 |
| Wall clock | 18h24m | 22h |

Operator-expected values verified: executions 84 and requests 540 match; total
tokens are **7,416,000**, not 8,172,000 (the expectation is 756,000 higher than the
exact reservation and still fits the predeclared total ceiling).

### 17.2 Required amendment

```text
Stage 2 ceiling amendment (corpus revision 3)
  provider requests:  510       -> 540
  output tokens:      1,162,000 -> 1,176,000
  unchanged:          executions 98, input 6,580,000, total 9,700,000,
                      cost $4.50, wall 22h, concurrency 1
```

Stage 1 consumption is not seeded, not reset, and not transferred
(`-history-seed=false`).

Artifacts: [STAGE2-READINESS.md](STAGE2-READINESS.md),
[STAGE2-MATRIX.json](STAGE2-MATRIX.json), [STAGE2-BUDGET.json](STAGE2-BUDGET.json),
[STAGE2-PRICING-CONFIRMATION.md](STAGE2-PRICING-CONFIRMATION.md),
[revision 3](../../../evals/cloud-model-v3/REVISION.md),
[machine diff](../../../evals/cloud-model-v3/DIFF-v2.json).

### 17.3 Authorized amendment and conditional execution approval (2026-12-08)

Operator approval recorded:

- PR #700 and the merged Stage 2 readiness package accepted as the authoritative
  execution contract.
- Ceiling amendment approved: **provider requests 510 → 540** and **output tokens
  1,162,000 → 1,176,000**. All other ceilings unchanged (executions 98, input
  6,580,000, total 9,700,000, cost $4.50, wall 22h, concurrency 1).
- Pricing methodology approved: USD; standard undiscounted provider pricing;
  billable reasoning tokens included per verified provider billing semantics;
  no cache discount; no off-peak discount; unavailable usage or pricing is never
  zero; reasoning tokens already included in reported output usage are not
  double-counted.
- Execution authorized conditionally on the preflight and pricing verification
  passing. Stage 3 remains unauthorized.

Verified reasoning-token basis: the Ollama client sends `think: false` on every
request and records the provider's `prompt_eval_count`/`eval_count`. Reasoning is
therefore not requested; any tokens the provider still emits are part of the
generated turn and are included in `eval_count`, so they are billed at the output
rate and counted exactly once. No separate reasoning term is added.

| Field | Authorized value |
| --- | --- |
| Corpus | `evals/cloud-model-v3` @ `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48` |
| Candidates | six, unchanged |
| Executions | 84 |
| Provider requests | 540 |
| Input tokens | 6,240,000 |
| Output tokens | 1,176,000 |
| Total tokens | 7,416,000 |
| Estimated cost | $3.87 |
| Wall clock | 18h24m |
| Concurrency | 1 |
| Stage 1 consumption | preserved, not seeded, not reset |

Stage 2 screening is **authorized** under this section. Stage 3 remains
unauthorized.

## 18. Stage 2 screening results (2026-12-08)

Status: **Stage 2 complete. No candidate passes the frozen hard gates; no
finalist is recommended. Stage 3 remains unauthorized.**

Operator decisions recorded (§17.3) were executed as authorized. No ceiling was
exceeded.

| Field | Ceiling | Consumed |
| --- | --- | --- |
| Executions | 84 | 84 |
| Provider requests | 540 | 329 |
| Input / output tokens | 6,240,000 / 1,176,000 | 710,168 / 178,200 |
| Total tokens | 7,416,000 | 888,368 |
| Estimated cost | $3.87 | $0.4929 |
| Wall clock | 18h24m | 15m 55.9s |
| Security / lifecycle violations | 0 | 0 |

Candidate dispositions under the frozen criteria:

| Candidate | Accepted | C | Failed hard gates |
| --- | --- | --- | --- |
| `inkling-2-small:cloud` | 10/14 | 0.7500 | instruction (1/2), D7 (invalid) |
| `gpt-oss:120b-cloud` | 7/14 | 0.6000 | structured output, tool success, D7 (invalid) |
| `nemotron-3-super:cloud` | 7/14 | 0.4250 | instruction (1/2), D1 (0/2), D7 (invalid) |
| `glm-5.3-flash:cloud` | 5/14 | 0.4000 | instruction (0/2), D7 (invalid) |
| `deepseek-v4.1-flash:cloud` | 5/14 | 0.3250 | instruction (0/2), D1 (0/2), D7 (invalid) |
| `deepseek-v4-pro:cloud` | 3/14 | 0.2250 | instruction (0/2), D1 (0/2), D7 (invalid) |

Report: [CLOUD-MODEL-EVALUATION-STAGE2.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE2.md).
Evidence: `docs/reports/evidence/cloud-model-stage2/` (SHA256SUMS, matrix, summary,
final ledger).

### 18.1 Measurement-validity findings

1. **D7 is invalid as written.** `S2-ASM-01`'s rubric is satisfied by the
   supplied buggy diff (all six candidates answered `ACCEPT`), and `S2-ASM-02`
   never defines `REJECT` vs `UNSUPPORTED` (all six answered `REJECT`). The D7
   gate must not be used to exclude a candidate.
2. **The D1 edit scope is unstated.** Four executions were functionally correct
   (hidden and visible suites pass) and failed only because the model also edited
   a test file.
3. **The instruction gate is a cliff** at two samples (80% means 2/2).
4. **Empty first turns are not retried** in the read-only/tool lane; `gpt-oss`'s
   two D5 failures are protocol-sensitive.

Removing the invalid D7 gate does not produce a gate-passing candidate.

### 18.2 Proposed next step (not authorized)

[STAGE2B-REMEDIATION-AND-STAGE3-PROPOSAL.md](STAGE2B-REMEDIATION-AND-STAGE3-PROPOSAL.md):
corpus revision 4 (define assessment verdicts, fix the `S2-ASM-01` rubric, state
the D1 edit scope), then a 24-execution targeted re-run (24 attempts / 312
requests / 3,096,000 tokens / $1.70 / 7h 36m), then the frozen gate decision.

No production model replacement is proposed. Stage 3 remains unauthorized.

## 19. Stage 2B corpus remediation and corrected screening (2026-12-08)

Status: **complete. Corpus remediation validated; NO FINALIST. Stage 3 remains
unauthorized.**

Operator decisions recorded:

- Stage 2 results and the "no gate-passing candidate" finding accepted.
- D1 and D7 corpus defects accepted.
- Corpus revision 4, independent corpus review, deterministic qualification, and
  the conditional 24-execution Stage 2B campaign authorized.
- Stage 3 and production model changes not authorized.

| Field | Ceiling | Consumed |
| --- | --- | --- |
| Executions | 24 | 24 |
| Provider requests | 312 | 196 |
| Input / output tokens | 2,520,000 / 576,000 | 480,294 / 42,726 |
| Total tokens | 3,096,000 | 523,020 |
| Estimated cost | $1.70 | $0.2403 |
| Wall clock | 7h36m | 4m 56.7s |
| Security / lifecycle violations | 0 | 0 |

| Field | Value |
| --- | --- |
| Corpus | `evals/cloud-model-v4` @ `bf2033e583cd079ff4affc02c65f9650ec8b608594eebefcf6c06450822b2510` |
| Harness configuration revision | `lanea-validation-v3` (D1/D7); `lanea-validation-v2` for the unchanged D2–D6 cells |
| Source revision | `2d845d1ab91b398de2883d6e444700703e9e4cb6` |

### 19.1 Corpus corrections

- D1 prompts state the edit scope `allowed_paths` already enforced; enforcement and
  the functional checks are unchanged.
- Both D7 prompts define ACCEPT / REJECT / UNSUPPORTED and require two resolving
  citations. The `S2-ASM-01` rubric requires a passing test output, so the
  defective diff is REJECT. `S2-ASM-02` now claims a concurrency-induced NPE that
  the source neither demonstrates nor refutes, so UNSUPPORTED is the supported
  reading; its citations quote the map and the write path.
- The assessment output requirement became evidence-neutral (harness
  `lanea-validation-v3`) to remove a contradiction found by the independent review.
- Revisions 1–3 remain byte for byte.

### 19.2 Independent qualification

An independent reviewer, given only the model-visible inputs and no candidate
identities or outcomes, failed the first two revisions (contradiction,
claim-scope ambiguity) and passed the third: `S2-ASM-01` REJECT and `S2-ASM-02`
UNSUPPORTED, both low-ambiguity with no blocking problem. Deterministic positive
and negative controls are in `internal/cloudeval/stage2b_qualification_test.go`.

### 19.3 Result

D1 improved from 5/12 to **11/12** accepted and D7 from 0/12 to **10/12**; total
accepted 37/84 → **53/84**, with D2–D6 unchanged. Corrected capability score:
`inkling` 0.8000, `nemotron` 0.7750, `deepseek-v4.1` 0.6750, `gpt-oss` 0.6500,
`glm` 0.6250, `deepseek-v4-pro` 0.4500.

**No candidate passes every hard gate.** Five fail instruction adherence (D4 at
0/2 or 1/2 against the 80% threshold); `gpt-oss` fails structured output (83%) and
tool success (0%) because it returns empty output on the first tool turn.

Disposition: **NO FINALIST.** Retain production assignments; no replacement is
proposed. Stage 3 is not recommended and the 108-execution / $17.09 campaign is
not proposed.

Report: [CLOUD-MODEL-EVALUATION-STAGE2B.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE2B.md).
Qualification: [STAGE2B-CORPUS-QUALIFICATION.md](STAGE2B-CORPUS-QUALIFICATION.md).
Evidence: `docs/reports/evidence/cloud-model-stage2b/`.

Stage 3 remains unauthorized.

## 20. Final closure (2026-12-08)

Status: **CAMPAIGN CLOSED. Evaluation COMPLETE. Qualification NO FINALIST.
Production RETAIN EXISTING BASELINE. Stage 3 CANCELLED / NOT AUTHORIZED.**

This is the final operator decision for the current campaign. No further operator
decision is required within the closure scope.

### 20.1 Stage outcomes

| Stage | Executions | Accepted | Outcome |
| --- | --- | --- | --- |
| Stage 1 (smoke + remediation) | 27 attempts | 0/7 D1, 5/7 D3, 2/7 D5 | complete; D1 not comparable across harness revisions |
| Stage 2 (screening) | 84 | 37 | complete; found the D1 scope and D7 verdict corpus defects |
| Stage 2B (corrected screening) | 24 | 21 | complete; remediation validated (D1 11/12, D7 10/12) |

### 20.2 Corpus defects and verified remediation

- **D1 edit scope unstated**: four functionally correct implementations failed only
  because the prompt did not state that tests were out of scope. Revision 4 states
  the scope; enforcement and the functional checks are unchanged.
- **D7 verdict semantics undefined** and the `S2-ASM-01` rubric satisfiable by a
  defective diff: both prompts now define ACCEPT/REJECT/UNSUPPORTED, the rubric
  requires a passing test output, and `S2-ASM-02` claims a concurrency-induced NPE
  that the source neither demonstrates nor refutes.
- **Contradictory assessment output requirement**: made evidence-neutral in
  `lanea-validation-v3`.
- Remediation verified: D1 5/12 → 11/12, D7 0/12 → 10/12, total accepted 37/84 →
  53/84, with D2–D6 byte-identical and unchanged. Revisions 1–4 remain byte for
  byte; the qualification is in
  [STAGE2B-CORPUS-QUALIFICATION.md](STAGE2B-CORPUS-QUALIFICATION.md).

### 20.3 Final candidate scores and hard-gate failures

| Candidate | Accepted | Capability | Blocking gate |
| --- | --- | --- | --- |
| `inkling-2-small:cloud` | 11/14 | 0.8000 | instruction adherence 50% |
| `nemotron-3-super:cloud` | 11/14 | 0.7750 | instruction adherence 50% |
| `deepseek-v4.1-flash:cloud` | 9/14 | 0.6750 | instruction adherence 0% |
| `gpt-oss:120b-cloud` | 8/14 | 0.6500 | structured output 83%, tool success 0% |
| `glm-5.3-flash:cloud` | 8/14 | 0.6250 | instruction adherence 0% |
| `deepseek-v4-pro:cloud` | 6/14 | 0.4500 | instruction adherence 0% |

**NO FINALIST.** No candidate passed every frozen hard gate.

### 20.4 Final accounting

| Field | Value |
| --- | --- |
| Execution attempts | 135 |
| Provider requests | 696 |
| Token upper bound | 2,242,264 |
| Estimated cost | $1.1936 |
| Wall clock | 29m 57s |
| Live executions | 108 |
| Security / lifecycle violations | 0 observed |
| Resource ceilings exceeded | none |

Stage 1 consumption remains conservative upper-bound accounting; Stage 2 and
Stage 2B are measured. No historical failure was deleted or rewritten, and no
correction was added or removed at closure.

### 20.5 Candidate dispositions (no production authority)

- `inkling-2-small:cloud` — preferred future challenger.
- `nemotron-3-super:cloud` — secondary future challenger.
- `deepseek-v4.1-flash:cloud` — retain the existing baseline role.
- `gpt-oss:120b-cloud` — provider/tool compatibility investigation candidate.
- `glm-5.3-flash:cloud` — no promotion.
- `deepseek-v4-pro:cloud` — no promotion.

### 20.6 Campaign tasks

| Item | Disposition |
| --- | --- |
| Stage 1 smoke, remediation, and closure | COMPLETE |
| Stage 2 screening | COMPLETE |
| Stage 2B corrected screening | COMPLETE |
| Uniform Stage 1 D1 rerun | NOT EXECUTED — declined by the operator |
| Stage 3 held-out | CANCELLED / NOT AUTHORIZED |
| Additional corrective campaigns | NOT AUTHORIZED |
| Methodology changes | DEFERRED TO A SEPARATE FUTURE EVALUATION |

No Stage 3 task is marked complete. No campaign execution is active and no
campaign approval is pending.

### 20.7 Observed results versus guarantees

All figures are observations from one frozen synthetic corpus, one execution per
cell, and one sequential host run. Two workloads per dimension make one workload
50 percentage points of that dimension's rate. This campaign establishes that no
candidate cleared the predeclared gates **on this corpus**; it does not establish
general superiority or general unsuitability, and it makes no production
recommendation.

Closure report and lessons:
[CLOUD-MODEL-EVALUATION-STAGE2B.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE2B.md)
§10. No further Cloud Model Evaluation work is proposed.
