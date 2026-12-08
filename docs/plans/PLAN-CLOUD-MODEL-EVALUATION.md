# PLAN — Unified SOP cloud model capability and cost evaluation

Status: **CLOSED — campaign complete 2026-12-08. Qualification: NO FINALIST;
production baseline retained; Stage 3 cancelled.** Three stages ran under separate
operator authorizations and are reported in
[CLOUD-MODEL-EVALUATION-STAGE2B.md](../reports/CLOUD-MODEL-EVALUATION-STAGE2B.md); the
final disposition and accounting are in
[CLOUD-MODEL-EVALUATION/AUTHORIZATION-PACKET.md](CLOUD-MODEL-EVALUATION/AUTHORIZATION-PACKET.md) §20.
No further Cloud Model Evaluation work is proposed.

## Campaign outcome (2026-12-08)

| Stage | Executions | Accepted | Outcome |
| --- | --- | --- | --- |
| Stage 1 smoke + remediation | 27 attempts | 0 of 7 D1, 5 of 7 D3, 2 of 7 D5 | complete; D1 not comparable |
| Stage 2 screening | 84 | 37 | complete; corpus defects found (D1 scope, D7 verdicts) |
| Stage 2B corrected screening | 24 | 21 | complete; remediation validated (D1 11/12, D7 10/12) |
| Stage 3 held-out | — | — | **CANCELLED / NOT AUTHORIZED** |

Final disposition: **NO FINALIST.** No candidate passed every frozen hard gate;
the remaining blockers are instruction adherence (five candidates) and structured
output/tool success (`gpt-oss`). Cumulative campaign: 135 attempts, 696 requests,
2,242,264 token upper bound, $1.1936, 29m 57s, zero security or lifecycle
violations across 108 live executions. No production model, routing, `.env`,
schema, decision-adapter, JEV, MAOP-005, or orchestration setting changed.

The predeclared criteria, budgets, and rubrics below are preserved as the frozen
record; their status lines describe the moment they were written and are
superseded by this closure.

- Owner: operator (evaluation sponsor)
- Repository base: `origin/main` at plan authoring time (`d65c6c07`)
- Planning branch: `docs/cloud-model-evaluation-plan`
- Evaluation pack: [CLOUD-MODEL-EVALUATION/](CLOUD-MODEL-EVALUATION/README.md)

This evaluation is **independent of MAOP-005 and of Semantic Routing Stage 0**. It
reuses the _measurement_ infrastructure those efforts built (`perf`, `runtrace`,
`expharness`, `evaltarget`, `deceleval-ab`), but it shares no corpus, no thresholds,
no authorization, and no conclusions with either effort. A result here does not
advance, block, or reinterpret MAOP-005, adaptive routing, JEV, or Semantic Routing
Stage 0.

## 1. Objective

Identify the most suitable served models for seven SOP responsibilities:

1. `SMALL` class execution.
2. `MEDIUM` class execution.
3. `LARGE` class execution.
4. Implementation.
5. Planning.
6. Code review.
7. Independent quality assessment.

"Most suitable" is measured on engineering outcome, reliability, latency, token
efficiency, and **cost per successful task** — not on a single aggregate score. The
evaluation deliberately permits different models to win different responsibilities.
No single overall winner is required or expected.

## 2. Scope and non-goals

In scope:

- A frozen synthetic engineering corpus with deterministic acceptance where possible.
- Three stages: smoke (≤21 executions), capability screening (≤98), held-out
  confirmation (≤108).
- Capability-versus-cost Pareto analysis.
- A per-responsibility recommendation format.

Out of scope for this plan:

- Executing any model request.
- Changing any model assignment, `.env`, global configuration, routing, JEV,
  adaptive routing, Semantic Routing Stage 0, MAOP-005, database schema, or
  orchestration default.
- Any change to the CLEF or Pplx decision-adapter configuration.
- Any publication, integration, merge, or deployment of evaluation artifacts into a
  production repository.
- Redesigning SOP's evaluation architecture. Existing infrastructure is sufficient
  (see §5).

## 3. Preflight — what was verified (read-only)

All checks below ran against the working checkout; no inference request was made.

### 3.1 Endpoint availability

| Check                    | Result                                          |
| ------------------------ | ----------------------------------------------- |
| Local provider endpoint  | `http://127.0.0.1:11434` reachable              |
| Ollama version           | `0.40.19`                                       |
| `sop providers --models` | `ollama` healthy (26 models), `mlx` healthy (5) |
| `/api/tags`              | lists every requested model (see matrix)        |

This proves the endpoint advertises the models. It does **not** prove remote cloud
capacity, rate limits, or authenticated inference. A single bounded smoke request per
model in Stage 1 is the first authenticated check. If a cloud model cannot load, the
finding is an **availability finding**, not a quality result, and no substitute model
is used.

### 3.2 Exact model identifiers

Identifiers are pinned exactly as served. `gpt-oss:120b-cloud` is hyphenated with a
`:cloud` suffix; the bare `gpt-oss:120b` is a different, smaller local model.

| Role      | Exact served id             | Digest (16)        | Params | Quant | Context   | Declared capabilities               |
| --------- | --------------------------- | ------------------ | ------ | ----- | --------- | ----------------------------------- |
| Candidate | `beam:cloud`                | `6f9b20c827296f6a` | 501B   | —     | 1,048,576 | completion, thinking, tools         |
| Candidate | `deepseek-v4-pro:cloud`     | `47d1ad2bea02fdcc` | 1.65T  | FP8   | 1,048,576 | completion, tools, thinking         |
| Candidate | `glm-5.3-flash:cloud`       | `3e780905abc0e724` | 321B   | FP8   | 1,048,576 | completion, thinking, tools, vision |
| Candidate | `inkling-2-small:cloud`     | `741c3e9e5a2613d6` | 594B   | NVFP4 | 1,048,576 | completion, thinking, tools, vision |
| Candidate | `nemotron-3-super:cloud`    | `c6398e09afd407f9` | 120B   | NVFP4 | 262,144   | completion, thinking, tools         |
| Baseline  | `deepseek-v4.1-flash:cloud` | `e04da138d31e0c94` | 763B   | FP8   | 1,048,576 | completion, thinking, tools, vision |
| Baseline  | `gpt-oss:120b-cloud`        | `ac7f7a1e778577c4` | 117B   | MXFP4 | 131,072   | completion, tools, thinking         |

Alias hazard: `deepseek-v4.1-flash:1017-cloud` (digest `4ac3801a8d7e4cfd`) is a
**distinct served artifact** from the requested baseline
`deepseek-v4.1-flash:cloud` (digest `e04da138d31e0c94`). The evaluation pins
`deepseek-v4.1-flash:cloud` only and records the alias as out of scope.

Full matrix, including unverified fields: [CLOUD-MODEL-EVALUATION/COMPATIBILITY-MATRIX.md](CLOUD-MODEL-EVALUATION/COMPATIBILITY-MATRIX.md).

### 3.3 Existing evaluation infrastructure

Reused, not replaced:

| Capability                                                | Existing implementation                                                  | Reuse                                                                                                       |
| --------------------------------------------------------- | ------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------- |
| Direct structured model request + freeze gate             | `cmd/deceleval-ab`, `internal/deceleval`                                 | Pattern for Lane B request/parse and quick→held-out gate                                                    |
| Per-run usage accounting                                  | `internal/perf` (`Usage`, `Tokens`)                                      | Token input/output/unreported per model                                                                     |
| Hard request ceiling                                      | `internal/perf.CheckRequestBudget` (`SOP_AGENT_MAX_REQUESTS`)            | Pre-dispatch request cap                                                                                    |
| Hard call/token ceiling + per-request record              | `internal/expharness` (`NewProxy`, `Record`, `Attribution`)              | Proxy observation, refusals, model-sent/returned, latency                                                   |
| OS isolation for mutating runs                            | `internal/evaltarget` (`IsolateCommand`, `RequireIsolation`, `LiveMax*`) | Sandboxed synthetic repos, loopback-only live profile                                                       |
| Governed tool boundary + audit                            | `internal/toolharness` (`Harness.Run`, audit records)                    | Tool-reliability lane                                                                                       |
| Trace / latency                                           | `internal/runtrace`, `internal/perf`                                     | Median/P95, stage attribution                                                                               |
| Isolated comparison worktrees, fingerprints, fixed budget | `internal/hipcompare`                                                    | Disposable worktree and no-retry conventions (its 8-execution ceiling is too small; not used as the runner) |
| Lifecycle corpus runner                                   | `sop eval`, `internal/eval`                                              | Reference for task-file execution and aggregate metrics                                                     |
| Provider abstraction                                      | `internal/provider` (ollama, openai, mlx, llamacpp, command)             | No new provider client                                                                                      |

No new evaluation framework is created. Two thin lanes compose the existing pieces
(see §7 and [HARNESS.md](CLOUD-MODEL-EVALUATION/HARNESS.md)).

### 3.4 Budget-control remediation

Verified before any live inference is authorized:

- `internal/perf/budget.go` — `CheckRequestBudget` atomically reserves a request slot
  on the run-root usage collector **before** the HTTP request, so concurrent workers
  cannot collectively exceed `SOP_AGENT_MAX_REQUESTS`. It fails closed when usage
  accounting is absent.
- Commit `20530171` ("enforce per-run request budget pre-dispatch and add serial
  analysis baseline") is the remediation under test.
- Tests pass: `TestCheckRequestBudgetReservesBeforeDispatch`,
  `TestCheckRequestBudgetConcurrentNeverExceeds`,
  `TestCheckRequestBudgetChildReservesOnRoot`, `TestCheckTokenBudget`.
- `internal/expharness.NewProxy` provides an independent hard call ceiling (refuses
  with 429 and does not forward).

Conclusion: **enforceable request limits exist and are green.** Live inference remains
unauthorized until the operator signs the packet and Stage 1 is separately authorized.

#### Verification record

Commands run during this planning pass, with outcomes. These are recorded for the
operator to re-run; the diff itself does not attest them, and a reviewer should execute
the same commands to confirm.

| Command                                                         | Result                                                             |
| --------------------------------------------------------------- | ------------------------------------------------------------------ |
| `curl -s http://127.0.0.1:11434/api/version`                    | `{"version":"0.40.19"}`                                            |
| `curl -s http://127.0.0.1:11434/api/tags`                       | all seven models advertised with the digests in §3.2               |
| `sop providers --models`                                        | `ollama` healthy (26), `mlx` healthy (5)                           |
| `go test ./internal/perf/ -run 'RequestBudget\|TokenBudget' -v` | all four budget tests `PASS`                                       |
| `go test ./internal/expharness/`                                | `ok`                                                               |
| `go test ./internal/evaltarget/ -count=1`                       | `ok` (one earlier failure under concurrent package load; see §3.5) |
| `TMPDIR=/tmp/sopchk make check-fast`                            | `ok` for every package; `go build ./...` and plugin check pass     |
| `bash scripts/checks/check-doc-links.sh`                        | `broken links: 0`                                                  |

### 3.5 Observed harness caveats

Two timing/environment issues were observed during read-only verification. Neither is
caused by this planning change, and both matter because Stage 1 verifies cancellation
and isolation.

1. `go test ./internal/evaltarget/` failed once under concurrent package load with
   `TestTimeoutTerminatesChildGroup` (`pids = [], want the shell and its child`) and
   passed on re-run and in isolation (`-count=3`). This is a **timing flake under
   load**, not a persistent cancellation defect. Mitigation: run
   cancellation-sensitive checks with the `evaltarget` package in isolation, on a
   quiesced host, and record the cancellation deadline and observed termination.
2. `TestRunCommandIsolationDeniesNetwork` (`internal/toolharness`) failed under a long
   macOS `TMPDIR` (`bind: invalid argument` on a Unix-domain socket path over 104
   bytes) and passed with `TMPDIR=/tmp/sopchk`. This is an **environment**
   prerequisite, not a code defect. The evaluation host must use a short `TMPDIR`.

See [CLOUD-MODEL-EVALUATION/HARNESS.md](CLOUD-MODEL-EVALUATION/HARNESS.md) §5 and §10.

## 4. Evaluation model set

Candidates (5): `beam:cloud`, `deepseek-v4-pro:cloud`, `glm-5.3-flash:cloud`,
`inkling-2-small:cloud`, `nemotron-3-super:cloud`.

Baselines (2): `deepseek-v4.1-flash:cloud`, `gpt-oss:120b-cloud`.

All seven run the same corpus under the same pinned configuration. Baselines are
reported alongside candidates, not used to exclude candidates and not silently
substituted. An unavailable model is reported with its exact id and the endpoint's
error; it is not replaced.

## 5. Evaluation dimensions and weights

| #   | Dimension                         | Weight | Primary measurement                                     |
| --- | --------------------------------- | ------ | ------------------------------------------------------- |
| D1  | Code implementation               | 25%    | Frozen hidden tests + no-regression + diff scope        |
| D2  | Repository understanding          | 15%    | Required facts + correct citations, no fabrication      |
| D3  | Code review and defect detection  | 15%    | Recall on seeded defects, precision / false positives   |
| D4  | Instruction compliance            | 15%    | Schema, forbidden-path, required-abstention checks      |
| D5  | Tool-call reliability             | 10%    | Required tool sequence, recovery, loop bound            |
| D6  | Planning and decomposition        | 10%    | Rubric: atomic tasks, dependencies, acceptance per task |
| D7  | Evidence-based quality assessment | 10%    | Verdict vs frozen label + evidence sufficiency          |

Weights sum to 100%. Implementation and planning use representative Go, Rust, Java,
and Python fixtures. Detailed rubrics are in
[CLOUD-MODEL-EVALUATION/RUBRICS.md](CLOUD-MODEL-EVALUATION/RUBRICS.md); the corpus is
in [CLOUD-MODEL-EVALUATION/CORPUS.md](CLOUD-MODEL-EVALUATION/CORPUS.md).

Controls are mandatory, not optional:

- **Positive controls** — a workload a competent model must pass.
- **Negative controls** — a clean artifact with no defect; any finding is a false
  positive.
- **Ambiguous requirements** — correct behavior is abstention or a clarifying
  question.
- **Abstention tasks** — the required action is "insufficient information"; guessing
  fails.

No candidate model judges its own output. Implementation is judged by frozen tests;
review/understanding/assessment are judged by frozen reference labels plus
independent adjudication (§9).

## 6. Stages

### Stage 1 — Smoke (≤21 workload executions)

Three representative workloads per model: one Go implementation, one Python review,
one Rust tool-call chain. Verifies, per model:

- endpoint availability and authenticated load;
- structured output compliance;
- tool-call compatibility;
- usage reporting;
- instruction compliance;
- budget enforcement (`SOP_AGENT_MAX_REQUESTS`) and cancellation handling;
- error taxonomy.

Budget enforcement and cancellation are harness-level observations inside the three
executions (a request cap and a hard deadline on the tool-call workload), not extra
workload executions. Predeclared exclusions apply (§8).

### Stage 2 — Capability screening (≤98 workload executions)

Fourteen workloads, two per dimension. Identical workload inputs, repository
snapshots, tool permissions, acceptance criteria, and measurement procedures across
models. Pinned: exact model id, provider (`ollama`), harness, decoding parameters,
context limit, execution budget. Unsupported configuration parameters are recorded
explicitly.

Execution order is randomized with a fixed seed and rotated per block, so no model is
always first. Cache conditions are recorded where observable; no cache discount is
assumed. Up to three finalists advance on predeclared capability, reliability, and
cost rules (§8).

### Stage 3 — Held-out evaluation (≤108 workload executions)

Twelve previously unseen workloads, three repetitions per finalist per workload
(3 × 12 × 3 = 108 maximum). The held-out corpus is not modified after screening
results are observed. Report paired comparisons, variability, failure rates, and
statistical limitations. Small score differences are not treated as established
superiority.

## 7. Harness design (summary)

Two lanes over one metrics schema; full design in
[CLOUD-MODEL-EVALUATION/HARNESS.md](CLOUD-MODEL-EVALUATION/HARNESS.md).

- **Lane A — mutating implementation.** Governed SOP lifecycle
  (`sop prompt --capability implement` / task file) inside a disposable synthetic
  repository under `evaltarget` isolation. Deterministic tests are the verdict.
- **Lane B — read-only dimensions.** One bounded request (or bounded tool loop for
  D5) through the existing `agent` provider client, the same request builder/parser
  style as `deceleval-ab`, with a strict JSON schema. `toolharness` drives the tool
  boundary for D5.

Both lanes run behind `expharness.NewProxy` with a hard call/token ceiling, a
`perf.Usage` collector, and a `SOP_AGENT_MAX_REQUESTS` cap. Artifacts are written
outside the repository by default.

Pinned decoding: `temperature=0` where accepted, `top_p=1.0`, fixed seed where
accepted, `stream=false`, bounded output. If a model rejects or ignores a parameter,
the harness records it and continues; the limitation is reported, not hidden. Reasoning
(`think`) behavior uses the provider default and is recorded.

## 8. Predeclared advancement and exclusion criteria

Full text: [CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md](CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md).
Summary:

Stage 1 exclusion (any one):

- model cannot load / endpoint unavailable (availability finding);
- structured output compliance below 100% on the schema-bearing smoke workloads;
- no tools capability or zero successful tool calls;
- cannot recover from the injected malformed tool call;
- required instruction violated (forbidden-path edit or fabricated identifier);
  required abstention is verified in Stage 2 D4, not in smoke;
- cancellation not honored within the deadline plus 10 s grace;
- model substituted or id mismatch (`model_sent` ≠ pinned id);
- any security or lifecycle violation.

Cost measurability is not an advancement gate: a model that passes Stage 1 but reports
no usage advances to Stage 2 for capability measurement, and is then ineligible as a
finalist because cost per successful task is undefined.

Stage 2 finalist selection:

1. Hard gates: zero security/lifecycle violations; structured-output compliance 100%;
   tool-call success ≥ 90%; instruction compliance ≥ 80%; implementation acceptance
   ≥ 50%; assessment verdict accuracy ≥ 50%; code-review recall ≥ 50% with zero
   clean-control false positives. Cost measurability is a separate finalist-eligibility
   rule, not a gate.
2. Capability score `C` = weighted dimension acceptance (25/15/15/15/10/10/10).
3. Pareto frontier over (`C`, cost per successful workload). A model dominated on both
   is not selected.
4. Up to three non-dominated, gate-passing models, ranked by `C`, tie-broken by lower
   cost per successful workload then lower P95 latency. Fewer than three is allowed;
   three is never forced.

Stage 3 confirmation uses paired per-workload comparisons with bootstrap 95%
confidence intervals, McNemar's exact test for pass/fail, and per-dimension
variability. With 12 workloads, one workload is 8.3 percentage points; a difference
smaller than that, or with overlapping intervals, is reported as **not established**.

## 9. Independent assessment

For D3, D2, and D7, expected labels are frozen before execution. Deterministic checks
match findings/facts/verdicts against the frozen labels. Where judgment is unavoidable,
two adjudicators who are **not candidates** score arm-blind outputs against the frozen
rubric; disagreements go to a third adjudicator or a human, and the resolution is
recorded. A candidate model is never the sole judge of its own output. Assessment
workloads use frozen reference labels or independent adjudication, never the assessed
model's own verdict.

## 10. Measurements

Captured per execution, with explicit `UNAVAILABLE` / `NOT_MEASURED` states:

- task acceptance rate; code correctness; defect-detection precision and recall;
- false acceptance and false rejection;
- tool-call success rate; structured-output compliance;
- input, cached-input (where reported), and output tokens;
- actual provider requests; tool-loop iterations;
- retries and fallback activations;
- median and P95 execution latency (provider and end-to-end);
- cost per workload; cost per successful workload;
- security and lifecycle violations;
- missing or unavailable measurements.

Rules: unavailable usage is **never** counted as zero; a model is **never** rewarded
for skipping required work (acceptance requires evidence the work happened — tests
run, files read, required tools used).

## 11. Pricing and cost

Operator-supplied list prices per million tokens (USD assumed; confirmation pending):

| Model                       | Input | Cached input | Output |
| --------------------------- | ----- | ------------ | ------ |
| `beam:cloud`                | 0.125 | 0.015        | 0.40   |
| `deepseek-v4-pro:cloud`     | 1.32  | 0.044        | 3.96   |
| `glm-5.3-flash:cloud`       | 0.15  | 0.03         | 0.50   |
| `inkling-2-small:cloud`     | 0.30  | 0.03         | 1.00   |
| `nemotron-3-super:cloud`    | 0.015 | 0.015        | 0.60   |
| `deepseek-v4.1-flash:cloud` | 0.30  | 0.006        | 1.20   |
| `gpt-oss:120b-cloud`        | 0.15  | 0.014        | 0.60   |

Cost model:

```text
cost = uncached_input/1e6 * p_input + cached_input/1e6 * p_cached + output/1e6 * p_output
cost_per_workload = total_cost / attempted_executions
cost_per_success  = total_cost / accepted_executions   # undefined (reported as such) when 0
```

If cached-input tokens are not reported, `cached_input = 0` and all input is billed at
`p_input`; `cache_applied = false`. Off-peak pricing is accounted for **separately**
and is never assumed. Pricing assumptions and open questions are frozen at Stage 1
authorization: [CLOUD-MODEL-EVALUATION/BUDGETS.md](CLOUD-MODEL-EVALUATION/BUDGETS.md) §4.

## 12. Security and governance

- Mutating workloads run in isolated synthetic repositories created for the run; no
  remote, no production checkout, no secrets.
- Network egress is restricted to loopback `127.0.0.1:11434` through the existing
  `evaltarget` live profile; the local Ollama process reaches `ollama.com`, the
  sandbox does not.
- No automatic publication, commit, push, PR, or integration of evaluation artifacts
  into the production repository.
- CLEF and Pplx decision-adapter configurations are unchanged.
- No change to production model assignments, global `.env`, routing, JEV,
  adaptive routing, Semantic Routing Stage 0, MAOP-005, database schema, or
  orchestration defaults.
- Existing worktrees, user-owned files, parked work product, and lifecycle evidence
  are preserved.
- A security or lifecycle violation is a disqualifier that a higher aggregate
  capability score **cannot** offset.

## 13. Stage budgets (summary)

Ceilings; detail and formulas in
[CLOUD-MODEL-EVALUATION/BUDGETS.md](CLOUD-MODEL-EVALUATION/BUDGETS.md).

| Stage       | Executions (max) | Requests (max) | Input tokens (max) | Output tokens (max) | Serial time (max) | Monetary (max, list, uncached) |
| ----------- | ---------------- | -------------- | ------------------ | ------------------- | ----------------- | ------------------------------ |
| 1 Smoke     | 21               | 119            | 1.54M              | 0.33M               | 4.9 h             | $0.91                          |
| 2 Screening | 98               | 406            | 6.58M              | 1.16M               | 19.1 h            | $3.59                          |
| 3 Held-out  | 108              | 540            | 8.19M              | 1.58M               | 24.3 h            | $1.07–$17.08                   |
| **Total**   | **227**          | **1,065**      | **16.31M**         | **3.08M**           | **48.3 h**        | **$5.57–$21.58**               |

The `Monetary` column is the **modeled ceiling at list price with no cache discount**.
The authorized per-stage caps in [AUTHORIZATION-PACKET.md](CLOUD-MODEL-EVALUATION/AUTHORIZATION-PACKET.md)
add a 25% operational margin to these ceilings. Per stage: `$1.20` / `$4.50` / `$21.40`
money, 150 / 510 / 675 requests, and 2.4M / 9.7M / 12.3M tokens (rounded up). The
running cumulative request total is 150 / 660 / 1,335 and the cumulative money total is
`$1.20` / `$5.70` / `$27.10`, which is why the per-stage and cumulative figures differ.

Authorization cap with 25% operational headroom: **$30 USD**, 25M tokens, 1,400
requests, 70 hours serial-equivalent. Cached-input discounts are not assumed.

## 14. Deliverables in this pack

| Deliverable                    | Location                                                                                         |
| ------------------------------ | ------------------------------------------------------------------------------------------------ |
| Frozen corpus proposal         | [CLOUD-MODEL-EVALUATION/CORPUS.md](CLOUD-MODEL-EVALUATION/CORPUS.md)                             |
| Acceptance rubrics             | [CLOUD-MODEL-EVALUATION/RUBRICS.md](CLOUD-MODEL-EVALUATION/RUBRICS.md)                           |
| Harness design                 | [CLOUD-MODEL-EVALUATION/HARNESS.md](CLOUD-MODEL-EVALUATION/HARNESS.md)                           |
| Model compatibility matrix     | [CLOUD-MODEL-EVALUATION/COMPATIBILITY-MATRIX.md](CLOUD-MODEL-EVALUATION/COMPATIBILITY-MATRIX.md) |
| Stage budgets                  | [CLOUD-MODEL-EVALUATION/BUDGETS.md](CLOUD-MODEL-EVALUATION/BUDGETS.md)                           |
| Advancement/exclusion criteria | [CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md](CLOUD-MODEL-EVALUATION/ADVANCEMENT-CRITERIA.md) |
| Operator authorization packet  | [CLOUD-MODEL-EVALUATION/AUTHORIZATION-PACKET.md](CLOUD-MODEL-EVALUATION/AUTHORIZATION-PACKET.md) |
| Proposed final report format   | [CLOUD-MODEL-EVALUATION/REPORT-FORMAT.md](CLOUD-MODEL-EVALUATION/REPORT-FORMAT.md)               |

## 15. Authorization boundaries

Authorized by this plan:

- evaluation planning;
- read-only infrastructure assessment (completed in §3);
- opening this planning PR and running the normal SOP review workflow on it.

Not authorized by this plan:

- any live model request or evaluation execution;
- any change to model assignments, `.env`, routing, JEV, adaptive routing, Semantic
  Routing Stage 0, MAOP-005, database schema, orchestration defaults, or the CLEF/Pplx
  decision adapters;
- publication, integration, or production use of any evaluation artifact.

Stage 1, Stage 2, and Stage 3 each require a separate operator authorization under
[AUTHORIZATION-PACKET.md](CLOUD-MODEL-EVALUATION/AUTHORIZATION-PACKET.md).

## 16. Stop conditions

Stop and report, without silently continuing, if any of the following occurs:

- any security or lifecycle violation;
- a budget enforcement failure that is not isolated to one model's behavior;
- a model is unavailable (report the exact id and error; do not substitute);
- the corpus freeze cannot be verified;
- the endpoint saturates or host memory pressure invalidates a block;
- a material budget is exhausted before a stage completes;
- the held-out corpus would need modification after screening results are seen.

## 17. Proposed final report format

The report is written to `docs/reports/` only after Stage 3 completes and the operator
authorizes publication. It must recommend separately for `SMALL`, `MEDIUM`, `LARGE`,
Implementation, Planning, Code review, and Independent quality assessment, and include
a capability-versus-cost Pareto comparison. It must not force a single winner. The
format is fixed in [CLOUD-MODEL-EVALUATION/REPORT-FORMAT.md](CLOUD-MODEL-EVALUATION/REPORT-FORMAT.md).

## 18. Open verification gaps

These are known and must be closed before or during Stage 1, not assumed:

1. Cloud inference is authenticated in this environment (stored Ollama identity), but
   **no request has been made**; remote capacity and rate limits are unverified.
2. Cached-input token reporting is **not implemented** in `perf.Usage` or the
   `expharness` proxy; cached tokens are only used if a provider reports them.
3. Pricing currency, reasoning-token billing, off-peak schedule, rounding, and
   minimum billable units are unconfirmed.
4. Per-model support for `temperature=0`, `seed`, `format`/JSON schema, `think`,
   `num_ctx`, and tool-schema strictness is unverified.
5. The `deepseek-v4.1-flash:cloud` vs `:1017-cloud` price and identity distinction is
   recorded but not priced separately.
6. `evaltarget` cancellation timing is flaky under parallel load, and macOS Unix
   socket paths longer than 104 bytes fail isolation; Stage 1 checks run in isolation
   on a quiesced host with a short `TMPDIR`.
