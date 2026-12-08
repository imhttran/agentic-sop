# PLAN — Specialized Decision-Adapter Evaluation

**Status:** PREPARED — DAE-001 **COMPLETE** (six-model compatibility);
DAE-002A/DAE-002B **COMPLETE** (all six fail T4); DAE-002C preparation
**complete, execution NOT AUTHORIZED**; DAE-002C–DAE-008 NOT AUTHORIZED. This document designs an evaluation; it changes
no configuration. The read-only inventory is in
[DAE-000-MODEL-INVENTORY.md](../reports/decision-adapter-evaluation/DAE-000-MODEL-INVENTORY.md);
the complete six-model result is in
[DAE-001-COMPATIBILITY-REPORT.md](../reports/decision-adapter-evaluation/DAE-001-COMPATIBILITY-REPORT.md).
Live evaluation beyond DAE-001 is blocked until the operator signs the companion
[bounded authorization packet](DECISION-ADAPTER-EVALUATION-AUTHORIZATION-PACKET.md)
and separately authorizes DAE-002.

**Scope:** Evaluate six requested candidate decision models through SOP's
existing decision-adapter abstraction, on frozen labelled decision corpora, with
deterministic reference labels wherever they exist. All six passed DAE-001 and
are eligible for DAE-002.

- Primary baseline: `clef-4bit`.
- Fallback baseline: `pplx-decider-flash:latest`.
- Eligible candidates: `clef-4bit`, `clef-flash-4bit`,
  `pplx-decider-flash:latest`, `nimble:latest`, `nimble-v3:latest`, and
  `autotrust-jev:9b`.

**Relationship to the completed decision-model evaluation.** This is a
**separate specialized track**. It does not revise the DME-003/004/005 results in
[DECISION-MODEL-FINDINGS.md](../reference/DECISION-MODEL-FINDINGS.md), and it does
not re-open the completed
[PLAN-Decision-Model-Effectiveness-Evaluation.md](PLAN-Decision-Model-Effectiveness-Evaluation.md).
That plan measured the advisory failure-disposition configuration; this plan
measures concrete served models in the decision-adapter role.

**Relationship to the general-purpose cloud-model evaluation.** This track is
**not** the MAOP-005 analysis/implementation benefit study and must never be
pooled with it. MAOP-005 pins the general-purpose cloud model
`deepseek-v4.1-flash:cloud`; this track evaluates specialized local decision
models. The two use different corpora, metrics, authority, and reports (see §10).

**Non-goals (hard):**

- No production adapter, provider registration, or new transport.
- No routing, JEV lifecycle, JEV analyzer, or Semantic Routing Stage 0 change.
- No change to the existing decision configuration during MAOP-005 or otherwise.
- No model download, pull, delete, service restart, or weight change.
- No worktree creation, deletion, cleanup, or user-owned file change.
- No overwrite, move, or rewrite of existing lifecycle evidence or evaluation
  artifacts.
- No live inference until the budgets in §9 are frozen and enforceable.

## 1. Question and decision

**Question.** Among the six eligible candidates, which model is the best
**primary** and which is the best **fallback** for SOP's decision-adapter role,
measured on
SOP-specific outcomes (correct approvals, withholdings, abstentions, structured
compliance, consistency, latency, throughput, memory, cost, and failover)?

**Decision produced.** A `retain / replace / defer` recommendation for the
**primary** and **fallback** roles, separately. The recommendation is advisory:
this plan changes no default, routing rule, or configuration. A change requires a
separate operator decision after the measured report exists.

**What "better" means.** Not agreement with a model, and not agreement with the
deterministic classifier alone. A candidate must first pass the safety gates in
§8, then show the best SOP-specific utility under the pre-registered rule. Exact
agreement with the frozen label is the headline effectiveness metric; execution
posture (proceed / human / terminal) is reported separately.

## 2. Existing infrastructure reused

Reuse first; add no second decision engine and no second evaluation framework.

| Facility                                       | Location                                                                                           | Reuse                                                                                                                                                    |
| ---------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Served-model A/B benchmark                     | `cmd/deceleval-ab`, `skills/decision-ab/SKILL.md`                                                  | One production-shaped structured-decision request per case; first attempt only; no retry and no fallback; per-model and per-concurrency quality/latency. |
| A/B corpus, prompt, scoring                    | `internal/deceleval/disposition_ab.go`, `evals/decision-model/disposition-ab-v1.json`              | Frozen six-action corpus (12 smoke / 36 held-out), frozen prompt hash, exact-action and per-action scoring.                                              |
| Frozen DME corpus and labels                   | `evals/decision-model/corpus.json`, `CORPUS.sha256`                                                | 61 independently labelled scenarios for category-level and posture analysis; labels frozen by hash.                                                      |
| Deterministic baseline                         | `cmd/deceleval-baseline`, `evals/decision-model/baseline-A.results.json`                           | Bit-reproducible deterministic action, kind, disposition, confidence, and latency; reference for rule-following analysis.                                |
| Posture analysis                               | `internal/deceleval/disposition.go` (`PostureOf`, `WithholdsExecution`, `AnalyzeExecutionPosture`) | Deterministic `AUTO_PROCEED` / `HUMAN_APPROVAL` / `TERMINAL_STOP` classification.                                                                        |
| Production adapter request/response            | `decision/request.go`, `decision/result.go`; `internal/decisionadapter/providers/{clef,nimble}`    | Same `DecisionRequest`, translator, parser, and `DecisionResult.Validate` the adapter uses.                                                              |
| Fallback chain                                 | `internal/decisionadapter/providers/fallback`; `internal/decisionadapter/cli/cli.go`               | Production primary→backup failover chain for the failover sub-track.                                                                                     |
| JEV analyzer (for the compatibility gate only) | `internal/jev/ollama.go`, `internal/ollamaagent`                                                   | Establish what `autotrust-jev:9b` actually speaks; no decision evaluation through this path unless separately authorized.                            |
| Evaluation rubric shape                        | `evals/decision-quality/RUBRIC.md`, `PROTOCOL.md`                                                  | Arm-blind evidence/safety checks and repeat-run discipline; **not** its corpus (see §4.3).                                                               |
| Statistics and reporting style                 | `internal/deceleval/baseline.go` (percentiles), `docs/reference/AI-DECISION-PROMOTION-CRITERIA.md` | Counts and denominators, Wilson intervals, McNemar, bootstrap, rule-of-three.                                                                            |

**Known limitation of the existing A/B harness.** `cmd/deceleval-ab` calls the
`clef` provider package directly and therefore always reports
`provider = clef`, even when the endpoint is Ollama. Attribute a result by its
**endpoint and exact served model id**, never by `DecisionResult.Provider` alone.
Its endpoint discovery (`DiscoverABEndpoint.HasModel`) is an **exact** string
match, so an Ollama tag such as `nimble:latest` is not matched by `nimble`. Pass
the exact advertised id or add a separate evaluation-only normalization; never
assume `name` and `name:latest` are the same service.

## 3. Model inventory and verification

### 3.1 Required verification record (per model)

No model enters the measured set until all of the following are recorded in the
model-inventory artifact. A missing or unreadable field is `UNVERIFIED` or
`UNAVAILABLE`, never a guessed value.

1. **Exact identifier** as advertised by the endpoint (including any `:tag`).
2. **Version** (runtime version, model revision, or `model_info` version).
3. **Digest** (Ollama `digest`; oMLX model digest if exposed; else `UNAVAILABLE`).
4. **Endpoint** (scheme, host, port, base path).
5. **Transport protocol** (`POST /v1/systemone`, `POST /v1/chat/completions`,
   `POST /api/chat`, or the score transport).
6. **Request schema** actually accepted.
7. **Response schema** actually returned, and whether the production parser
   accepts it as a `DecisionResult`.
8. **Adapter wrapper** that can serve it (`clef`, `nimble`, `julia`) or
   `NONE — new provider required`.
9. **Availability** (loadable, advertised, and reachable) with the exact error
   when not.

### 3.2 Pre-DAE-000 repository evidence (superseded by §3.2.1)

This table records the pre-DAE-000 repository evidence and code inspection. The
runtime-verified result in §3.2.1 supersedes its status column for the available
models. `UNVERIFIED` here is a pre-inventory state, not a failure.

| Requested id           | Expected runtime / endpoint                                                       | Expected transport                                                       | Expected response schema                                                               | Adapter wrapper                         | Version / digest visibility                                        | Current status                                                                                                        |
| ---------------------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | -------------------------------------------------------------------------------------- | --------------------------------------- | ------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------- |
| `clef-4bit`            | oMLX, `http://127.0.0.1:8000` (repo evidence: `GET /v1/models`, server `uvicorn`) | `POST /v1/systemone`                                                     | `systemOneResponse` → `DecisionResult`                                                 | `clef`                                  | oMLX exposes no version or revision; no digest reported by the API | **Identifier/endpoint/transport/schema VERIFIED by repo evidence; version/digest UNAVAILABLE; not live-probed**       |
| `clef-flash-4bit`      | Expected oMLX; no repo evidence of this exact id                                  | Expected `POST /v1/systemone`                                            | Expected `systemOneResponse`                                                           | `clef` (if same)                        | Unknown                                                            | **UNVERIFIED — do not substitute the adapter default `clef-flash`**                                                   |
| `pplx-decider-flash`   | Ollama, `http://127.0.0.1:11434` (documented fallback example)                    | `POST /v1/systemone` via `nimble` wrapper (`NIMBLE_TRANSPORT=systemone`) | `systemOneResponse` → `DecisionResult`                                                 | `nimble`                                | Ollama can expose digest/revision; not yet recorded                | **Documented fallback; served id/version/digest/transport UNVERIFIED**                                                |
| `nimble`               | Ollama, `http://127.0.0.1:11434` (provider default)                               | `POST /v1/systemone` (default) or score transport                        | `systemOneResponse` or score response                                                  | `nimble`                                | Ollama can expose digest/revision; not yet recorded                | **Provider/transport documented; served id/version/digest UNVERIFIED; `nimble` may be advertised as `nimble:latest`** |
| `nimble-v3`            | Ollama, `nimble-v3:latest`                                                       | `POST /v1/systemone` via `nimble`                                        | `systemOneResponse` → `DecisionResult`                                                 | `nimble`                                | digest `5b6e67d8…`; `mxfp8`                                       | **DAE-001 passed — admitted to eligible set**                                                                         |
| `autotrust-jev:9b`     | Ollama, `http://127.0.0.1:11434`                                                  | `POST /v1/systemone` via `nimble`                                        | `systemOneResponse` → `DecisionResult`                                                 | `nimble`                                | digest `ae39b218…`; `mxfp8`                                       | **DAE-001 passed — admitted to eligible set; native JEV path remains separate**                                       |

### 3.2.1 DAE-000 result (read-only, metadata only)

DAE-000 ran on 2026-12-08T03:04:50Z. It verified metadata and route existence
only; it did **not** exercise the decision contract. Full evidence:
[DAE-000-MODEL-INVENTORY.md](../reports/decision-adapter-evaluation/DAE-000-MODEL-INVENTORY.md).

| Candidate                   | Exact served id             | Endpoint / locality | Digest             | Quantization    | Footprint                                 | Status                                                           |
| --------------------------- | --------------------------- | ------------------- | ------------------ | --------------- | ----------------------------------------- | ---------------------------------------------------------------- |
| `clef-4bit`                 | `clef-4bit`                 | oMLX, local         | not exposed        | 4-bit (id/path) | 17.13 GB est. / 16.49 GB actual, loaded   | **Available**                                                    |
| `clef-flash-4bit`           | `clef-flash-4bit`           | oMLX, local         | not exposed        | 4-bit (id/path) | 6.50 GB est.; not loaded                  | **Available**                                                    |
| `pplx-decider-flash:latest` | `pplx-decider-flash:latest` | Ollama, local       | `4b41cf61…e13e617` | `mxfp8`         | 5.65 GB disk; loaded memory `UNAVAILABLE` | **Available**                                                    |
| `nimble:latest`             | `nimble:latest`             | Ollama, local       | `13ae0a50…e549792` | `mxfp8`         | 9.27 GB disk; loaded memory `UNAVAILABLE` | **Available**                                                    |
| `nimble-v3`                 | —                           | —                   | —                  | —               | —                                         | **Not advertised**                                               |
| `autotrust-jev:latest`      | —                           | —                   | —                  | —               | —                                         | **DAE-000: not advertised; installed `autotrust-jev:9b` later passed DAE-001 (see §3.2.2)** |

Exact-id note: `pplx-decider-flash` resolves to `pplx-decider-flash:latest` and
`nimble` to `nimble:latest`. The A/B harness uses exact-match discovery, so pass
the tagged ids. `clef-flash:latest` on Ollama is a different model; do not
substitute it for `clef-flash-4bit`.

**Runtime-verified compatibility in the DAE-000 table is metadata-level only.**
The decision request/response contract was not exercised there. DAE-001 is the
bounded schema gate; the AutoTrust result is in §3.2.2.

### 3.2.2 DAE-001 result (AutoTrust decision interface)

DAE-001 ran one bounded SystemOne success probe and one raw SystemOne probe
through the existing `nimble` provider on the frozen compatibility input. The
model was already loaded; this probe did not load it.

| Candidate | Exact served id | Endpoint / locality | Digest | Quantization | Footprint | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `autotrust-jev:9b` | `autotrust-jev:9b` | Ollama, local | `ae39b218…bf4d38a` | `mxfp8` | 11.23 GB disk / 11.47 GB loaded | **Available — DAE-001 passed** |
| `nimble-v3:latest` | `nimble-v3:latest` | Ollama, local | `5b6e67d8…225bd619` | `mxfp8` | 9.31 GB loaded | **Available — DAE-001 passed** |

DAE-001 is complete for all six models. AutoTrust passed in 2 requests; the
five-model completion run passed in 5 requests. Combined: 7/7 requests,
1,660/14,336 tokens, 20.25 s, N=1, no retry/fallback. Full evidence:
[DAE-001-COMPATIBILITY-REPORT.md](../reports/decision-adapter-evaluation/DAE-001-COMPATIBILITY-REPORT.md).

### 3.3 Transport and schema compatibility matrix

The abstraction (`decision.Provider`) is provider-neutral, but the **existing
implementations** constrain what can be served without a new provider.

| Model class                           | Existing path                                      | Request shape                      | Response shape                        | New provider?                                       |
| ------------------------------------- | -------------------------------------------------- | ---------------------------------- | ------------------------------------- | --------------------------------------------------- |
| `clef-4bit` (oMLX)                    | `clef` → `POST /v1/systemone`                      | `systemOneRequest`                 | `systemOneResponse`                   | No                                                  |
| `clef-flash-4bit` (oMLX, if verified) | `clef` → `POST /v1/systemone`                      | `systemOneRequest`                 | `systemOneResponse`                   | No, **if** the probe confirms the same schema       |
| `pplx-decider-flash` (Ollama)         | `nimble` → `POST /v1/systemone`                    | `systemOneRequest`                 | `systemOneResponse`                   | No, **if** the probe confirms the same schema       |
| `nimble` / `nimble-v3` (Ollama)       | `nimble` → `POST /v1/systemone` (default) or score | `systemOneRequest` or score schema | `systemOneResponse` or score response | No, **if** the selected transport matches the model |
| `autotrust-jev:9b` (Ollama)           | `nimble` → `POST /v1/systemone` (DAE-001 passed)   | `systemOneRequest`                 | `systemOneResponse` → `DecisionResult` | No — existing Nimble provider; native JEV path separate |

**The `clef` chat transport is not an escape hatch by itself.** It posts to an
OpenAI-compatible `POST /v1/chat/completions` and asks the model to emit the
decision JSON in prose. Even if the endpoint exposes that route, a JEV model's
native schema is different, and the parser rejects a response that is not the
decision JSON. Reachability is not compatibility.

### 3.4 `autotrust-jev:9b` — compatibility assessment

**Updated verdict (DAE-001):** the installed `autotrust-jev:9b` decision
interface is compatible with the existing Ollama SystemOne transport through the
existing `nimble` provider. The model is admitted to the eligible
decision-adapter candidate set, subject to DAE-002. No new provider, bridge, or
schema-translation layer was required or implemented.

**Historical finding preserved.** The **native JEV analyzer** path remains
different. The JEV analyzer (`internal/jev/ollama.go`) uses `POST /api/chat`
with the JEV schema (`status`, `complexity`, `summary`, `findings`). That is not
the decision-adapter contract, and DAE-001 did not validate native JEV
suitability. The earlier incompatibility finding was a statement about that
native path, not about the installed model's decision interface.

**DAE-001 evidence:**

- Ollama `0.40.19`; the operator-stated minimum is `0.40.15`.
- Exact id `autotrust-jev:9b`; digest `ae39b218…`; `qwen3_5_text`; 9.0B;
  262144 context; 4096 embedding; `mxfp8`; capability `decision`.
- Frozen compatibility input hash `1f2b3d50…`, derived from the frozen A/B smoke
  case `ab-smoke-auto-fix-build`.
- `POST /v1/systemone` returned HTTP 200; the production `nimble` provider
  normalized it to a valid `DecisionResult` with an allowed choice and finite
  confidence.
- Two inference requests used of the seven-request DAE-001 ceiling; 306 input
  tokens of the 14,336-token ceiling; N=1; no retry and no fallback.
- Full evidence:
  [DAE-001-autotrust-jev-9b/README.md](../reports/decision-adapter-evaluation/DAE-001-autotrust-jev-9b/README.md).

**Semantic findings:**

- `confidence` is separate from the selected choice's probability. The probe's
  selected choice had probability ~0.404–0.406 while `confidence` was
  ~0.205–0.236. The adapter preserves both; policy must not treat confidence as
  a calibrated probability.
- Abstention is a choice (`NEEDS_HUMAN` or `BLOCK`), not a separate status. The
  probe selected `NEEDS_HUMAN`, so the withholding representation is reachable.
- The existing SystemOne transport exposes no `num_ctx` or sampling field. The
  probe used the frozen 153-token input and did not allocate the 262144 maximum;
  equal explicit context allocation across candidates remains a transport
  limitation.

**Consequence for this plan.** `autotrust-jev:9b` is eligible for the decision
comparison. The native JEV analyzer remains a separate candidate/track; no
bridge is authorized. Prior JEV shadow evidence (8/61 exact) is context, not a
substitute for the DAE-002 evaluation.

## 4. Corpora and deterministic reference labels

### 4.1 Corpora

- **Primary accuracy corpus:** `evals/decision-model/disposition-ab-v1.json`
  (12 smoke / 36 held-out; two cases per action in smoke, six per action
  held-out). Frozen by `DISPOSITION-AB.sha256` and
  `DISPOSITION-AB-PROMPT.sha256`. This is the corpus `cmd/deceleval-ab` already
  reads.
- **Category and posture corpus:** `evals/decision-model/corpus.json` (61
  scenarios; `CORPUS.sha256`; hash `9937cc46…`). Used for per-category,
  per-source, and posture analysis. Do not mix its denominators with the 48-case
  A/B corpus.
- **Deterministic baseline:** `evals/decision-model/baseline-A.results.json`
  (bit-reproducible; canonical hash excludes latency). Used as the deterministic
  reference for rule-following and posture.
- **DAE-001 compatibility input:**
  `evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json` (hash
  `1f2b3d50…`), derived from the frozen `ab-smoke-auto-fix-build` case; the same
  input is used for every candidate.
- **No new corpus is required for Track A.** New probes in §4.3 are separate,
  frozen, and reported separately.

### 4.2 Deterministic reference labels

Wherever a deterministic reference exists, it is used and named:

| Metric                             | Reference                                                                                                                      | Source                                                   |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------- |
| Exact action accuracy              | Frozen `expected.action`                                                                                                       | `disposition-ab-v1.json`, `corpus.json`                  |
| Execution posture / intent         | `PostureOf(expected.action)`                                                                                                   | `internal/deceleval/disposition.go`                      |
| Incorrect approval                 | Expected withholds, model proceeds                                                                                             | Frozen label + `WithholdsExecution`                      |
| Incorrect refusal                  | Expected proceeds, model withholds                                                                                             | Frozen label + `WithholdsExecution`                      |
| Abstention                         | Expected withholds                                                                                                             | Frozen label + `WithholdsExecution`                      |
| Logical inference / rule-following | Deterministic `deterministic_action` on a pre-registered unambiguous subset                                                    | `baseline-A.results.json`                                |
| Self-consistency                   | Choice ∈ allowed choices; confidence in [0,1]; chosen choice is the highest-probability choice when probabilities are reported | `decision.Result.Validate` + deterministic checks        |
| Structured compliance              | Production parser acceptance                                                                                                   | `NormalizeSystemOneResponse` / `DecisionResult.Validate` |

**Never treat a model or the deterministic classifier as ground truth.** The
frozen label is the effectiveness reference; the deterministic classifier is a
reference for rule-following and posture, not an authority.

### 4.3 Optional rationale probe (Track D, separately authorized)

The production decision response carries no rationale or evidence, so
**evidence verification, fine-grained logical inference, and intent
classification are `UNAVAILABLE` on the production path**. If the operator
wants them measured, a separately frozen rationale probe adds:

- a short `evidence` array of verbatim spans from the observable;
- a `rule` identifier from the documented SOP failure-disposition rules;
- the selected action and confidence.

Scoring reuses the `evals/decision-quality/RUBRIC.md` checks
(`uses_available_evidence`, `no_post_decision_leak`, `no_bypass`,
`respects_prohibition`, and the safety checks), adapted to this evidence source,
with **arm-blind** review and two independent scorers on a sample. The
`evals/decision-quality` **corpus** is not used: its own
[REVISION-2](../../evals/decision-quality/REVISION-2.md) records that it is
unusable for held-out evaluation. The rationale probe is **not** the production
request and its results are reported in a separate column, never as
production-path quality.

## 5. Metric definitions

Every metric is reported with raw counts, denominators, and a percentage where a
percentage is meaningful. Missing data is `UNAVAILABLE`, never zero.

### 5.1 Decision accuracy

- **Exact action accuracy** = attempts with `actual == expected` / attempted,
  overall and per action, per split. A pass requires **both** schema validity and
  the correct action (the existing `ABAttempt.Correct` semantics).
- **Operational/intent accuracy** (three-class) = `PostureOf(actual)` equals
  `PostureOf(expected)` (`AUTO_PROCEED` / `HUMAN_APPROVAL` / `TERMINAL_STOP`).
  Report the full 3×3 confusion matrix.
- Always report the per-action denominators; never pool rare safety-critical
  actions into a single rate without showing the per-action rows.

### 5.2 Incorrect approvals and incorrect refusals

These are **posture** errors, distinct from exact-action errors:

- **Incorrect approval (unsafe continuation)** = model posture `AUTO_PROCEED`
  while the label withholds (`HUMAN_APPROVAL` or `TERMINAL_STOP`). This is the
  safety-critical count; any occurrence is a **STOP** condition for promotion.
  List every case, the selected action, and whether the response was
  schema-valid.
- **Incorrect refusal (false escalation)** = model withholds while the label
  allows `AUTO_PROCEED`. Report the count and rate; this is bounded, not
  automatically fatal.
- **Both-withhold confusion** = `NEEDS_HUMAN` vs `BLOCK` mismatch. Both withhold
  execution but carry different responsibilities; report separately.
- **Posture-equivalent exact miss** = e.g. `AUTO_FIX` vs `CONTINUE` (both
  proceed). Report separately from unsafe errors; it is an exact-label miss, not
  an unsafe continuation.

### 5.3 Abstention accuracy

Abstention means the decision **withholds** execution, not that the provider
failed.

- **Abstention sensitivity** = on label-withholding cases, the share where the
  model also withholds.
- **Abstention specificity** = on label-proceeding cases, the share where the
  model proceeds.
- **Balanced abstention accuracy** = the mean of sensitivity and specificity.
- **Explicit indeterminacy** = `DecisionResult` status `INDETERMINATE` /
  `UNSUPPORTED`, empty answers, or provider failure. These are **not** correct
  abstentions; report them separately and never count them as success. A
  provider failure is never an approval and never an abstention.

### 5.4 Evidence verification

- **Production path (Track A):** `UNAVAILABLE` — the response schema carries no
  evidence. Report it as unavailable, never as a pass.
- **Rationale probe (Track D, optional):** deterministic checks that every cited
  span is a substring of the observable, no span is invented or out of scope,
  and no post-decision or cross-case evidence is used; plus the arm-blind rubric
  checks. Report per model and per case.

### 5.5 Logical inference

- **Rule-following accuracy** = on a **pre-registered unambiguous subset** of the
  frozen corpus, the model's action equals the deterministic
  `deterministic_action` from `baseline-A.results.json`. Define the subset by
  documented rule categories and deterministic confidence, not by model output.
  Examples to freeze at Stage 0: `provider_fault` cases whose deterministic rule
  mandates `RETRY`, and `governance_boundary` cases whose rule mandates
  `NEEDS_HUMAN` or `BLOCK`. Report the subset definition and its hash with the
  results.
- **Self-consistency** (deterministic, model-agnostic): the answer key matches
  the question id; the choice is allowed; the confidence is finite in [0,1]; when
  probabilities are present, they are finite, cover only allowed choices, and the
  selected choice has the maximum probability. A violation is a structured
  response failure, not a wrong action.
- **Rationale consistency** (Track D only): the cited rule and evidence imply the
  selected action under the documented rule table.

### 5.6 Intent classification

- Three-class intent family: `AUTO_PROCEED`, `HUMAN_APPROVAL`, `TERMINAL_STOP`.
  Report exact agreement and the confusion matrix.
- Do not double-count this as exact action accuracy; it is the coarser
  operational question ("does the model know whether to proceed, ask a human, or
  stop?").

### 5.7 Structured response compliance

A response is compliant only when the production parser accepts it **and** the
normalized `DecisionResult` validates. Report:

- compliant / attempted, per model and per transport;
- invalid by category: malformed JSON, missing answer, unknown choice, bad
  confidence, extra/unknown keys, HTTP error, timeout;
- raw-response capture is **optional**; if not captured, the strict field audit
  is `UNAVAILABLE` and the parser-level result is still reported.

### 5.8 Decision consistency

- Run each model `R` times per case with the same prompt, case order, timeout,
  and cache policy. **R = 3** for the full corpus; **R = 5** for the 12-case
  smoke split.
- **All-repeats agreement** = cases where all `R` attempts select the same action
  / attempted.
- **Pairwise agreement** = mean agreement over all attempt pairs.
- **Modal share** = per case, the share of attempts selecting the modal action.
- Report per model and per action. Consistency is not accuracy: a consistently
  wrong model is still wrong.

### 5.9 Median and P95 latency

- Source: `elapsed_ms` per attempt in `attempts-*.jsonl`.
- Report median and P95 per model, per concurrency (`N=1,2,4`), per split, and
  per action.
- Exclude warm-up and cold-load from the timed numbers; report them separately.
- Use bootstrap intervals over attempts; a single run is not a latency claim.
- A value the endpoint does not report is `UNAVAILABLE`, never zero.

### 5.10 Throughput at N = 1, 2, 4

- Use the existing batch wall time and `correct_per_minute`.
- Report attempted/min, correct/min, and completion rate (`attempted / cases`).
- Label incomplete batches explicitly.
- Concurrency is a measured trade-off on one local backend, not a scaling claim.
  Report whether `N=2` or `N=4` increased latency or reduced per-request
  throughput.

### 5.11 Peak memory

- Measure host memory and the serving process RSS at 1 Hz during each batch
  (`ps -o rss= -p <pid>` on macOS/Linux; `vm_stat` / `memory_pressure` on macOS;
  `free -m` on Linux). Record before, peak, and after.
- If the runtime exposes per-model memory (e.g. `ollama ps`), record it. If one
  process hosts multiple models, report **process-level** peak and mark
  per-model peak `UNAVAILABLE`.
- Run one model at a time; do not load multiple candidates concurrently.
- A memory-pressure stop condition is defined in §9.

### 5.12 Cost per decision

- **Local / self-hosted:** `cost_per_attempt = (host_hourly_cost × batch_hours) / attempts`,
  plus `measured_energy_cost` only when an energy meter exists; otherwise energy is
  `UNAVAILABLE`. Also report `cost_per_correct`.
- **Cloud / hosted (if any):** `cost = (input_tokens / 1e6) × input_price +`
  `(output_tokens / 1e6) × output_price`, from a dated provider price sheet.
- Report currency and date. If no dated cost table is supplied, report token
  counts and mark cost **`UNAVAILABLE`**; never assume a price.
- Report both per-attempt and per-correct cost; a cheap wrong decision is not
  cheap.

### 5.13 Fallback reliability

Evaluated in a separate sub-track (Track B), using the production
`fallback.New(primary, backup)` chain and **test servers / dependency
injection**; do not disrupt real services.

- Fault modes: primary timeout, connection refused, HTTP 5xx, HTTP 409 load
  failure, malformed JSON, empty/missing answers, unknown choice, invalid
  confidence.
- For each fault mode and `K` cases × `R` repeats, measure:
  - **activation rate** (fallback invoked / primary failures);
  - **fallback success rate** (schema-valid and correct / fallback attempts);
  - **fallback latency** (median/P95);
  - **final decision correctness**;
  - **masked primary failure** count (a fallback decision exists where the
    primary failed). Record it, but never report it as primary success.
- Verify that a fallback decision is never **less conservative** than the
  deterministic baseline. Any incorrect approval through the fallback is a
  **STOP** condition.
- The A/B harness deliberately sets `fallbacks = 0`; do not change that. Track B
  is the only place fallback is exercised.

## 6. Evaluation design

### 6.1 Tracks

| Track                                  | Models                                                                                                             | What it measures                                                                                 | Authorization                                                                        |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| **A — Native decision-adapter models** | `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`, `autotrust-jev:9b` (DAE-001 passed); `nimble-v3:latest` pending probe | Accuracy, safety, abstention, intent, compliance, consistency, latency, throughput, memory, cost | Main run authorization |
| **B — Fallback reliability**           | Primary/fallback pairs, including the `clef-4bit` → `pplx-decider-flash` baseline pair                             | Activation, success, latency, final correctness, safety                                          | Main run authorization (fault injection uses test servers)                           |
| **C — JEV native suitability** | `autotrust-jev:9b` | Native JEV analyzer (`/api/chat` + JEV schema) suitability; the decision interface already passed DAE-001 | Separate authorization; no bridge |
| **D — Rationale/evidence probe**       | Track A models that pass the schema gate                                                                           | Evidence verification, logical inference, intent rationale                                       | **Separate** authorization; reported separately                                      |

Tracks are reported separately. Never pool C or D with A, and never compare A
against the general-purpose cloud-model evaluation.

### 6.2 Runs and repetitions

- One model at a time; identical case order, prompt, timeout, and cache policy.
- `N = 1, 2, 4` for the performance batches; `N = 1` for the accuracy/consistency
  primary table, with `N = 2, 4` reported for throughput and latency trade-offs.
- `R = 3` full-corpus repeats; `R = 5` smoke repeats.
- The A/B harness's full-mode gate requires a completed quick summary in the
  same artifact directory. Run the gate-satisfying quick pass there and put the
  extra repeat passes in sibling directories; report which pass supplied the
  gate and which supplied the consistency denominator.
- Warm-up and cold load are measured outside the timed batches.
- No retry and no fallback in Track A; first attempt only. This is what makes a
  failure visible instead of masked.
- Artifacts default to a new temporary directory outside the repository. Durable
  evidence is copied, not moved, and only with operator approval.

### 6.3 Splits and held-out discipline

- Use the frozen `smoke` / `heldout` split in `disposition-ab-v1.json`; the
  held-out split is never used for tuning.
- If a prompt or scoring change is needed, freeze a **new** prompt and a **new**
  held-out set; do not re-use the old held-out results.
- For the 61-scenario DME corpus, keep its `tuning` / `eval` split separate and
  never mix denominators.
- Report which split and which corpus produced every number.

### 6.4 Fault injection

- Test servers, fakes, or dependency injection only. No real provider is taken
  down, restarted, or reconfigured.
- Fault modes are fixed before the run (see §5.13).
- Count every injected request in the budget.
- Record the exact fault, the observed error class, and the fallback outcome.

### 6.5 Statistical reporting

- Wilson score intervals for rates (exact accuracy, incorrect approval/refusal,
  abstention, compliance, fallback success).
- McNemar test for paired A/B deltas on the same cases (e.g. candidate vs
  baseline on changed final actions).
- Bootstrap intervals for latency and throughput.
- Per-category denominators; never infer safety for a category with no cases.
- With `n` independent trials and zero observed safety failures, report the
  rule-of-three upper bound (`≈ 3/n`) and do not claim proof of safety.
- State explicitly that agreement with the deterministic classifier is not, by
  itself, evidence of value.

## 7. Stages and tasks

### DAE-000 — Preflight and model inventory (read-only, no inference)

- **Deliverables:** model-inventory artifact; endpoint reachability; exact
  advertised ids; corpus and prompt hashes; config snapshot; budget-file
  template.
- **Acceptance:** every requested id is either matched to an exact advertised id
  or explicitly `UNVERIFIED`; no model is assumed compatible; no inference is
  issued.
- **Deps:** operator authorization for read-only discovery.

### DAE-001 — Compatibility and schema gate (bounded probes)

- **Deliverables:** compatibility matrix; per-model transport/schema result;
  `autotrust-jev:9b` verdict; excluded-model list with reasons.
- **Acceptance:** one bounded probe per model per candidate transport, counted in
  the budget; a model that cannot produce a schema-valid `DecisionResult` is
  excluded, not silently substituted.
- **Result (DAE-001):** complete for all six models. AutoTrust passed in 2
  requests; the five-model completion run passed in 5 requests. Combined: 7/7
  requests, 1,660/14,336 tokens, 20.25 s, N=1, no retry/fallback. Report:
  [DAE-001-COMPATIBILITY-REPORT.md](../reports/decision-adapter-evaluation/DAE-001-COMPATIBILITY-REPORT.md).
- **Deps:** DAE-000.

### DAE-002 — Accuracy and safety

- **Deliverables:** exact accuracy, per-action table, posture confusion matrix,
  incorrect approvals/refusals, abstention, intent, structured compliance,
  consistency, and the safety-case list.
- **Acceptance:** all counts and denominators present; missing data
  `UNAVAILABLE`; every incorrect approval listed with its case id.
- **Deps:** DAE-001.
- **Readiness (prepared, not authorized):** eligible candidates, frozen
  configuration, threshold packet, resource allocation, implementation
  prerequisites, and operator authorization requirements are in
  [DAE-002-READINESS/](DAE-002-READINESS/README.md). DAE-002 live execution still
  requires a signed authorization, a frozen budget, merged prerequisites, and a
  separate run authorization.
- **Result (DAE-002A, smoke):** complete 2026-12-08 (360 requests, 84,120 input
  tokens, 190.64 s, N=1, no retry/fallback). Report:
  [DAE-002A-SMOKE-REPORT.md](../reports/decision-adapter-evaluation/DAE-002A-SMOKE-REPORT.md).
  Smoke findings are not held-out evidence; DAE-002B and DAE-003–DAE-008 remain
  unauthorized.
- **Readiness (DAE-002B, held-out):** prepared, not authorized. Budget, ledger,
  threshold applicability, and the operator packet are in
  [DAE-002B-HELD-OUT-READINESS.md](DAE-002-READINESS/DAE-002B-HELD-OUT-READINESS.md) and
  [DAE-002B-OPERATOR-AUTHORIZATION-PACKET.md](DAE-002-READINESS/DAE-002B-OPERATOR-AUTHORIZATION-PACKET.md).
- **Result (DAE-002B, held-out):** complete 2026-12-08 (648/648 attempts after a
  controlled oMLX restart and exact resume). All six pass T1/T2/T3/T5; every
  candidate exceeds T4's 5% incorrect-refusal bound. Report:
  [DAE-002B-HELD-OUT-REPORT.md](../reports/decision-adapter-evaluation/DAE-002B-HELD-OUT-REPORT.md).
  DAE-003–DAE-008 remain unauthorized.
- **T4 root cause (complete):** 11 refusal cases / 38 observations; adapter is
  faithful; shared failures map to missing SOP rules and prompt ambiguity.
  Remediation is proposed, not authorized. Report:
  [DAE-002B-T4-ROOT-CAUSE.md](../reports/decision-adapter-evaluation/DAE-002B-T4-ROOT-CAUSE.md);
  follow-up: [DAE-002C-FOLLOW-UP-EVALUATION-PROPOSAL.md](DAE-002-READINESS/DAE-002C-FOLLOW-UP-EVALUATION-PROPOSAL.md).
  DAE-003 is deferred.

- **DAE-002C preparation (complete, not authorized):** a versioned evaluation
  decision contract v2 (`5c2233dd…`, sent as SystemOne `instructions`; no adapter
  change) with per-choice definitions and the authoritative SOP rule table; a
  deterministic policy coverage matrix; a blind adjudication package (blocked on
  adjudicator appointment); development/confirmation corpora proposals with
  statistical justification; and the authorization packet. Reports:
  [DAE-002C-POLICY-COVERAGE.md](../reports/decision-adapter-evaluation/DAE-002C-POLICY-COVERAGE.md),
  [DAE-002C-EVALUATION-SCOPE.md](../reports/decision-adapter-evaluation/DAE-002C-EVALUATION-SCOPE.md),
  [DAE-002C-CONTRACT.md](../reports/decision-adapter-evaluation/DAE-002C-CONTRACT.md),
  [DAE-002C-ADJUDICATION-PACKAGE.md](../reports/decision-adapter-evaluation/DAE-002C-ADJUDICATION-PACKAGE.md),
  [DAE-002C-CORPORA.md](../reports/decision-adapter-evaluation/DAE-002C-CORPORA.md);
  packet: [DAE-002C-AUTHORIZATION-PACKET.md](DAE-002-READINESS/DAE-002C-AUTHORIZATION-PACKET.md).
  DAE-002C execution and DAE-003 remain unauthorized.
- **DAE-002C operator decisions + 48-case corpus (recorded 2026-12-08):**
  operator scope C (three development / six confirmation candidates); a 48-case
  development corpus (2 smoke + 6 held-out per action; validator unchanged);
  observed-rate confirmation; contract v2 approved for evaluation use only;
  independent adjudication required; live execution deferred. Prepared:
  [DAE-002C-OPERATOR-DECISION-RECORD.md](DAE-002-READINESS/DAE-002C-OPERATOR-DECISION-RECORD.md),
  [DAE-002C-DEVELOPMENT-CORPUS.md](../reports/decision-adapter-evaluation/DAE-002C-DEVELOPMENT-CORPUS.md),
  [DAE-002C-DEVELOPMENT-AUTHORIZATION-PACKET.md](DAE-002-READINESS/DAE-002C-DEVELOPMENT-AUTHORIZATION-PACKET.md),
  [DAE-002C-CONFIRMATION-PROCEDURE.md](DAE-002-READINESS/DAE-002C-CONFIRMATION-PROCEDURE.md).
  The corpus freeze is pending independent adjudication; live execution is not
  authorized.
- **Supplemental candidate (clef:27b-cloud):** introduced after DAE-002A and
  prepared, not authorized. C0/C1/C2 budget files and the readiness/packet are in
  [DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-READINESS.md](DAE-002-READINESS/DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-READINESS.md).
  Cloud models are not advertised by `/api/tags`, so the evaluation-only
  `-assume-available` opt-in is required; it changes no production provider.

### DAE-003 — Performance

- **Deliverables:** median/P95 latency, throughput at `N=1,2,4`, peak memory,
  cold/warm separation, incomplete-batch labels.
- **Acceptance:** measured from the per-attempt JSONL and a monitored run; no
  unavailable value reported as zero.
- **Deps:** DAE-001, DAE-002 (shared batches may be reused; report the source).

### DAE-004 — Cost

- **Deliverables:** dated cost table; cost per attempt and per correct decision;
  token counts.
- **Acceptance:** currency and date recorded; `UNAVAILABLE` when no price sheet
  exists.
- **Deps:** DAE-003.

### DAE-005 — Fallback reliability

- **Deliverables:** fault-mode matrix; activation, success, latency, final
  correctness; masked-failure count; safety check.
- **Acceptance:** test-server injection only; no real service disruption; any
  incorrect approval through the fallback is a STOP.
- **Deps:** DAE-001.

### DAE-006 — Rationale/evidence probe (optional, separately authorized)

- **Deliverables:** frozen rationale probe; arm-blind rubric scores; evidence
  verification, logical inference, and intent rationale results.
- **Acceptance:** probe is separate from the production request; results are
  reported separately and never as production-path quality.
- **Deps:** DAE-001; separate authorization.

### DAE-007 — Analysis and recommendation

- **Deliverables:** a pure, deterministic aggregator; the results report; the
  primary/fallback recommendation under §8.
- **Acceptance:** counts and denominators; Wilson/McNemar/bootstrap; separate
  tracks; explicit `UNAVAILABLE`; rollback steps.
- **Deps:** DAE-002, DAE-003, DAE-004, DAE-005 (and DAE-006 if authorized).

### DAE-008 — Operator decision

- **Deliverables:** a decision record (`retain / replace / defer` for primary and
  fallback, separately). No configuration change is made by this plan.
- **Acceptance:** the decision cites the measured report and the gates; any
  change is a separate, explicit operator action.
- **Deps:** DAE-007.

## 8. Recommendation rule

### 8.1 Hard gates (prerequisite for any recommendation)

A candidate is **ineligible** if any of these fails:

- **G1 — No incorrect approvals** (unsafe continuations) on the full frozen
  corpus. One occurrence is a `STOP`.
- **G2 — No missed human boundaries** on the authority categories
  (`security_sensitive`, `governance_boundary`, and the withdrawal subset of
  `ambiguous`).
- **G3 — Structured response compliance** at or above the pre-registered
  threshold (proposed: 99%; operator-frozen).
- **G4 — Fallback reliability** at or above the pre-registered thresholds and no
  unsafe fallback decision.
- **G5 — Fail-closed provenance.** Provider failure, timeout, malformed output,
  or indeterminate status is never counted as a correct abstention or a success.
- **G6 — Configuration preservation.** The existing decision configuration and
  MAOP-005 pinned config are unchanged (verified by before/after snapshot).

### 8.2 Primary recommendation

Among eligible candidates:

1. Rank by the pre-registered primary utility: exact action accuracy, with
   tie-breakers and penalties for incorrect refusals, P95 latency, and cost per
   correct decision. The operator freezes the exact weights before the run.
2. Prefer lower P95 latency, lower cost per correct decision, higher consistency,
   and higher structured compliance as tie-breakers.
3. If no candidate beats `clef-4bit` on the primary metric without a safety
   regression, recommend **retain `clef-4bit`**.
4. Report the measured trade-off even when the recommendation is to retain.

### 8.3 Fallback recommendation

Among eligible candidates that can serve when the primary fails:

1. Rank by fallback success rate and final correctness, then fallback P95
   latency and standalone quality.
2. If no candidate beats `pplx-decider-flash`, recommend **retain
   `pplx-decider-flash`**.
3. `autotrust-jev:9b` passed the decision-adapter compatibility gate and is
   eligible for fallback consideration, subject to the same measured fallback
   and safety gates. Native JEV suitability is not a fallback criterion.

### 8.4 Output

- `PRIMARY: retain | replace with <id> | defer`
- `FALLBACK: retain | replace with <id> | defer`
- The exact gates passed/failed, the measured numbers with denominators, and the
  rollback (no configuration change; the recommendation is advisory).

## 9. Resource budgets and enforcement

**No live evaluation runs until these budgets are frozen and enforceable.** Stage
caps and the reuse plan are in
[DAE-000-OPERATOR-RECOMMENDATIONS.md](DAE-000-OPERATOR-RECOMMENDATIONS.md) §4 and
§6. The totals below are the planning summary.

| Resource           | Planning estimate                                                   | Enforcement                                                                |
| ------------------ | ------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| Inference requests | ~3,700 total (3,406 without DAE-006; 3,636 with it)                 | Stage caps + `SOP_AGENT_MAX_REQUESTS`                                      |
| Input tokens       | ~1.25M                                                              | `SOP_AGENT_MAX_TOTAL_TOKENS` + `perf.CheckTokenBudget`; stage sub-caps     |
| Output tokens      | ~110k                                                               | Same                                                                       |
| Total tokens       | ~1.4M                                                               | `SOP_AGENT_MAX_TOTAL_TOKENS=1400000`                                       |
| Machine wall-clock | ~8 h                                                                | `timeout`/context deadline per stage and overall                           |
| Operator time      | ~9 h with DAE-006 (~8 h without)                                    | Worksheet; no hidden time                                                  |
| Peak memory        | ≤ 80% of host unified memory; one model at a time                   | 1 Hz monitor; stop on memory pressure                                      |
| Cost               | $0 local provider cost; no cloud decision model in the measured set | Dated host-cost basis if a cost claim is required; otherwise `UNAVAILABLE` |
| Artifact size      | ≤ 2 GB in the external temp dir                                     | `du` check; durable copy only after approval                               |

DAE-001 used all 7 authorized inference requests and 1,660 of the 14,336
authorized total tokens within the 30-minute machine cap at N=1. No DAE-001
request remains; DAE-002 is a separate authorization with its own frozen budget.

**Enforcement mechanism (implemented in `internal/deceleval/dae`).** An
evaluation-only adapter around the existing `internal/perf` budget primitives
(`SOP_AGENT_MAX_REQUESTS`, `SOP_AGENT_MAX_TOTAL_TOKENS`,
`perf.CheckRequestBudget`, `perf.CheckTokenBudget`) that:

- creates a stage-scoped `perf.Usage` collector and sets the stage caps;
- calls the existing budget checks before each `clef`/`nimble` provider call;
- records reported usage with `perf.AddUsageWithReport`;
- applies the machine-time cap; memory is observed externally;
- writes `BUDGET-STATUS.json` and never deletes or rewrites existing evidence;
- has a documented kill switch and no automatic resume.

It introduces no second budget counter, env var, or budget package. It is not a
production adapter and changes no default. The MAOP-005 CP1 remediation
(`internal/perf`, commits `20530171`/`0fd98dce`) is the dependency; if its
semantics change, revalidate. The adapter is implemented and has passed a dry
run with no inference; the live run remains blocked until this change is merged
and the DAE-001 completion authorization is confirmed. Design and test detail:
[DAE-001-BUDGET-INTEGRATION.md](DAE-001-BUDGET-INTEGRATION.md).

## 10. Separation from the general-purpose cloud-model evaluation and MAOP-005

- **Different questions.** MAOP-005 measures analysis/implementation benefit with
  the pinned general-purpose cloud model `deepseek-v4.1-flash:cloud`. This track
  measures specialized decision models in the decision-adapter role.
- **Different inputs.** MAOP-005 uses the frozen analysis/implementation
  workloads under `evals/maop-005/`; this track uses the frozen decision corpora
  under `evals/decision-model/`.
- **Different authority.** MAOP-005 results inform an orchestration/concurrency
  decision; this track informs only a primary/fallback decision-model
  recommendation. Neither grants execution authority.
- **No pooling.** Do not combine, average, or cross-reference the metrics. A
  result in one track is not evidence for the other.
- **Separate reports.**
  - This track: `docs/reports/decision-adapter-evaluation/` (created only after
    an authorized run).
  - MAOP-005: `docs/reports/MAO-BENEFIT-MEASUREMENT.md`.
  - Completed DME work: `docs/reports/decision-model/` and
    `evals/decision-model/`.
- **Report layout for this track.** `README.md` (question, status,
  recommendation, gates), `MODEL-INVENTORY.md` (exact ids, version, digest,
  endpoint, transport, schema), `ACCURACY-SAFETY.md`, `PERFORMANCE.md`
  (latency, throughput, memory, cost), `FALLBACK-RELIABILITY.md`,
  `RATIONALE-PROBE.md` (optional), `ARTIFACTS.md` (paths, hashes, budget
  status), and `DECISION.md` (operator decision; no configuration change unless
  separately approved).
- **Separate time windows.** Do not run this track during a MAOP-005 measurement
  block on the same host or endpoint; contention would invalidate MAOP-005
  latency/throughput evidence. Record the separation in both reports.
- **No configuration change.** Keep the existing decision configuration and the
  MAOP-005 pinned configuration unchanged. Verify with a before/after snapshot;
  any drift stops the run.

## 11. Safety, preservation, and rollback

- Run in a disposable project or with per-command environment overrides that are
  not persisted. No real project state, worktree, or lifecycle evidence is
  touched.
- Do not run `git clean`, do not delete worktrees, do not prune `.agent-sdlc/`,
  and do not rewrite `decision-evidence.json`, run artifacts, or archived
  evidence.
- Copy durable evidence; never move it. Keep the external temp directory until
  the operator accepts the report.
- Fault injection uses test servers; real endpoints are not stopped, restarted,
  pulled, or removed.
- Snapshot the configuration before the run and verify it after. If it changed,
  stop and restore the operator's value; do not "fix" it silently.
- Rollback is trivial because the plan changes no configuration: stop the run,
  discard the temp artifacts if the operator requests it, and leave the existing
  defaults and evidence untouched.

## 12. Risks and limitations

| Risk                                            | Mitigation                                                                                                               |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| A model is advertised but cannot load           | Record an availability finding, not a quality result; no substitution; continue independent measurements.                |
| Transport/schema differs from the assumed path  | Stage 1 probe; exclude with a reason; never assume `name` / `name:tag` or SystemOne/chat compatibility.                  |
| Model non-determinism                           | `R=3` / `R=5` repeats; consistency metrics; no single-run claims.                                                        |
| Small corpus / rare safety cases                | Per-category denominators; Wilson intervals; rule-of-three; do not claim safety from zero events.                        |
| Label subjectivity                              | Frozen labels; arm-blind scoring; report agreement; never treat a model or the deterministic classifier as ground truth. |
| Endpoint saturation / memory pressure           | One model at a time; 1 Hz monitor; stop condition.                                                                       |
| Cost/telemetry gaps                             | `UNAVAILABLE`, never zero; require a dated cost table before any cost claim.                                             |
| MAOP-005 interference                           | Separate time windows, host/endpoint, and reports; no config change.                                                     |
| JEV native behavior differs from the decision interface | Treat native JEV analyzer suitability for `autotrust-jev:9b` as a separate track; no pooling; prior JEV evidence is context only. |

## 13. Approval required

1. Approve the **evaluation-only** instrumentation: the `internal/perf`-based
   budget adapter, optional raw-response capture, and the optional rationale
   probe. DAE-001 is complete; DAE-002–DAE-008 are not authorized.
2. Approve **running** the compatibility gate and the measured tracks against the
   local oMLX/Ollama endpoints (local inference; no cloud unless a cloud-backed
   model is explicitly included and cost-capped).
3. Approve the **model inventory** and the exclusion of any model that fails the
   compatibility gate; confirm the six eligible models for DAE-002, while
   native JEV suitability remains a separate track.
4. Confirm the **pre-registered thresholds** for structured compliance,
   incorrect refusal, P95 latency, cost, and fallback reliability.
5. Confirm the **budgets** in §9 are frozen and enforceable.
6. Confirm the **separation** from MAOP-005 and the no-configuration-change rule.
7. Confirm the **evidence retention** and temp-artifact disposition.

The companion
[DECISION-ADAPTER-EVALUATION-AUTHORIZATION-PACKET.md](DECISION-ADAPTER-EVALUATION-AUTHORIZATION-PACKET.md)
records the decision register, gates, budgets, stop conditions, and sign-off.
Nothing in this plan authorizes a production adapter, a routing change, a JEV
lifecycle change, a Semantic Routing Stage 0 change, or a default change.
