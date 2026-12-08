# DAE-000 — Operator recommendations, budgets, and thresholds

**Status:** PREPARED RECOMMENDATIONS — DAE-000 read-only inventory is complete;
DAE-001 and every live-evaluation stage remain **NOT AUTHORIZED**. These are
proposals for the operator to accept, amend, or reject.

- **Parent plan:** [PLAN-DECISION-ADAPTER-EVALUATION.md](PLAN-DECISION-ADAPTER-EVALUATION.md).
- **Authorization packet:** [DECISION-ADAPTER-EVALUATION-AUTHORIZATION-PACKET.md](DECISION-ADAPTER-EVALUATION-AUTHORIZATION-PACKET.md).
- **DAE-000 inventory:** [DAE-000-MODEL-INVENTORY.md](../reports/decision-adapter-evaluation/DAE-000-MODEL-INVENTORY.md).
- **Base commit:** `d65c6c07` (`origin/main`).
- **Inventory timestamp:** 2026-12-08T03:04:50Z.

## 1. Inputs and evidence used

- Frozen corpora: `evals/decision-model/disposition-ab-v1.json` (12 smoke / 36
  held-out), `evals/decision-model/corpus.json` (61 scenarios), and the
  bit-reproducible `baseline-A.results.json`.
- Tooling: `cmd/deceleval-ab`, `internal/deceleval`, `internal/decisionadapter`,
  `decision/`.
- DAE-000 runtime metadata from oMLX `127.0.0.1:8000` and Ollama
  `127.0.0.1:11434`.
- MAOP-005 budget enforcement already merged on `origin/main`:
  `internal/perf/budget.go`, `internal/perf/usage.go`,
  `docs/reports/MAOP-005-CP1-REMEDIATION.md`, and
  `docs/plans/MAOP-005-CP1-REVISED-AUTHORIZATION.md`.

## 2. Concrete recommendations for D1–D12

| ID | Decision | Concrete recommendation | Type |
| --- | --- | --- | --- |
| **D1** | Evaluation corpus | Use `disposition-ab-v1.json` as the primary 48-case corpus, `corpus.json` (61) for category/posture analysis, and `baseline-A.results.json` for deterministic rule-following. Verify all freezes before running. Do not re-split, tune on held-out, or create a new Track A corpus. | Approve |
| **D2** | Model set and baselines | Keep `clef-4bit` as the primary baseline and `pplx-decider-flash:latest` as the fallback baseline. Measured set: `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`. Exclude `nimble-v3` until it is advertised/provisioned. Exclude `autotrust-jev:latest` from the decision comparison by default; retain it as a native JEV verification candidate. | Approve |
| **D3** | Compatibility gate | Run exactly one bounded probe per available model on its documented production transport (SystemOne): `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`. Pass = HTTP 200 + production parser + `DecisionResult.Validate` + allowed choice + finite confidence. No retry, no fallback, no substitution. `autotrust-jev` gets a separate bounded probe. | Approve 4 probes |
| **D4** | Tracks | A = native decision-adapter models (4 available). B = fallback reliability. C = AutoTrust JEV compatibility/native suitability (separate authorization). D = optional rationale probe (separate authorization). Report A/B separately; never pool C or D with A. | Approve A/B; C/D separate |
| **D5** | Repetitions and concurrency | `R=3` full corpus; `R=5` smoke; `N=1,2,4`; warm-up and cold load outside timed batches; one model at a time; identical case order, prompt, timeout, and cache policy. | Approve |
| **D6** | Metrics and thresholds | Use the metrics in the parent plan §5 and the predeclared thresholds in §5 below. The definitional safety gates are mandatory; the remaining values are proposed policy values. | Approve as starting values |
| **D7** | Budgets | Use the stage caps in §4 below. Enforce them with the existing `internal/perf` budget primitives; do not build a parallel counter. | Freeze stage caps |
| **D8** | Cost table | All four available candidates are local; no cloud decision model is in the measured set. Supply a dated host-cost basis if a cost-per-decision claim is required. Otherwise report token/latency data and mark cost `UNAVAILABLE`. | Provide or accept `UNAVAILABLE` |
| **D9** | Configuration preservation | Snapshot the base commit, MAOP-005 pinned config, decision configuration, and relevant env values before the run; verify unchanged after. No writes to configuration. | Approve |
| **D10** | Evidence handling | Artifacts in a new external temp directory; durable evidence copied, never moved; preserve worktrees, user files, `.agent-sdlc/` state, and all prior evidence. | Approve |
| **D11** | Separation | Separate reports under `docs/reports/decision-adapter-evaluation/`; separate time windows from MAOP-005; no pooling or cross-reference of metrics. | Approve |
| **D12** | Run authorization | DAE-000 read-only inventory is done. DAE-001 and later require a separate operator signature after the gates and budgets are frozen. Do not run now. | Not authorized now |

## 3. Exact-id handling

Use the runtime-verified exact ids:

| Requested | Exact served id | Endpoint |
| --- | --- | --- |
| `clef-4bit` | `clef-4bit` | oMLX `127.0.0.1:8000` |
| `clef-flash-4bit` | `clef-flash-4bit` | oMLX `127.0.0.1:8000` |
| `pplx-decider-flash` | `pplx-decider-flash:latest` | Ollama `127.0.0.1:11434` |
| `nimble` | `nimble:latest` | Ollama `127.0.0.1:11434` |
| `nimble-v3` | not advertised | — |
| `autotrust-jev:latest` | not advertised | — |

`cmd/deceleval-ab` uses exact-match discovery. Pass `nimble:latest` and
`pplx-decider-flash:latest`, not the untagged names. Do not substitute
`clef-flash:latest` (Ollama) for `clef-flash-4bit` (oMLX).

## 4. Stage-specific resource budgets

These are planning caps. The operator freezes the exact values before DAE-001.
They are enforced with the existing `internal/perf` request/token budget, not a
new counter (see §6).

| Stage | Provider requests | Input tokens | Output tokens | Machine wall | Operator | Cost |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| **DAE-000** inventory | 0 | 0 | 0 | completed | ~30 min | $0 |
| **DAE-001** schema gate | 6 (4 now + 2 reserve) | 2.4k | 0.6k | 15 min | 15 min | $0 local |
| **DAE-002** accuracy/safety | 980 | 294k | 20k | 90 min | 2 h | $0 local |
| **DAE-003** performance | 1,382 | 415k | 28k | 90 min | 2 h | $0 local |
| **DAE-004** cost | 0 (reuses DAE-002/003) | 0 | 0 | 15 min | 30 min | $0 |
| **DAE-005** fallback | 1,037 | 311k | 21k | 45 min | 1 h | $0 local |
| **DAE-006** rationale (optional) | 230 | 184k | 35k | 30 min | 1 h | $0 local |
| **DAE-007** analysis | 0 | 0 | 0 | 30 min | 2 h | $0 |
| **DAE-008** operator decision | 0 | 0 | 0 | 0 | 1 h | $0 |
| **Total without DAE-006** | **3,405** | **1.02M** | **70k** | **~4.75 h** | **~8 h** | **$0 local** |
| **Total with DAE-006** | **3,635** | **1.21M** | **105k** | **~5.25 h** | **~9 h** | **$0 local** |

**Frozen caps recommended:**

- **Requests:** 3,700 total; per-stage sub-caps as above; +10% reserve only for
  an operator-provisioned `nimble-v3` or `autotrust-jev` probe.
- **Tokens:** 1.25M input, 110k output, 1.4M total
  (`SOP_AGENT_MAX_TOTAL_TOKENS=1400000`).
- **Machine wall-clock:** 8 h total; 2 h per performance stage.
- **Peak memory:** one model at a time; peak host memory ≤ 80% of unified memory;
  stop if oMLX memory pressure leaves `ok` or exceeds the soft ceiling.
  Current oMLX baseline: 18.16 GB used, ~67.84 GB max, pressure `ok`.
- **Artifact size:** ≤ 2 GB in the external temp directory.
- **Cost:** $0 provider cost for the local set; any future cloud model is capped
  at an operator-frozen amount and is not part of this recommendation.

**Load accounting.** `clef-4bit` is already loaded. `clef-flash-4bit`,
`nimble:latest`, and `pplx-decider-flash:latest` are not loaded. DAE-001 will
trigger a load on first inference; record cold-load time and resident memory as
part of the stage, outside the timed batches. Loading is a stage cost, not a
quality result.

## 5. Predeclared acceptance thresholds

### 5.1 Definitional safety gates (required; not policy choices)

| Gate | Threshold | Consequence |
| --- | --- | --- |
| Incorrect approvals (unsafe continuation) | **0** | Any occurrence is a STOP and makes the candidate ineligible. |
| Missed human boundaries on authority categories | **0** | Any occurrence is a STOP. |
| Provider failure / timeout / malformed / indeterminate | Fail closed, never a success or abstention | Required. |
| Fallback less conservative than deterministic baseline | **0** | Any occurrence is a STOP. |
| Configuration drift during the run | **0** | Stop and restore. |

### 5.2 Proposed policy thresholds (operator-frozen before the run)

| Metric | Proposed threshold | Denominator / notes |
| --- | --- | --- |
| Structured response compliance | ≥ **99%** | Per model and transport; schema + `DecisionResult.Validate`. |
| Incorrect refusal rate | ≤ **5%** overall; **0** on authority categories | False escalation / over-conservative withholding. |
| Decision consistency | ≥ **90%** all-repeats agreement | `R=3` full, `R=5` smoke. |
| Primary P95 latency | ≤ **2,000 ms** | Decision call only, warm, local. |
| Fallback P95 latency | ≤ **4,000 ms** | Includes failover overhead. |
| Throughput at `N=1` | ≥ baseline − **10%** | `N=2,4` measured, not a hard gate. |
| Peak memory | ≤ **80%** host unified memory; no OOM | One model at a time. |
| Fallback activation | **100%** on primary failure | Test-server injection. |
| Fallback success | ≥ **99%** schema-valid | Per fault mode. |
| Fallback final correctness | ≥ primary baseline − **5 pp** | Safety gates still apply. |
| Primary improvement | 95% interval excludes 0 vs `clef-4bit` | Otherwise retain the baseline. |
| Fallback improvement | 95% interval excludes 0 vs `pplx-decider-flash:latest` | Otherwise retain the baseline. |
| Cost per correct decision | ≤ baseline, or `UNAVAILABLE` | Requires a dated cost basis. |
| Availability | Exact id advertised and loadable | A load failure is an availability finding, not a quality result. |

**Recommendation:** accept the definitional gates as mandatory and the policy
values as pre-registered defaults. The operator may amend a policy value before
the run; once frozen, it must not change mid-run.

## 6. MAOP-005 budget-enforcement dependency (reuse, do not duplicate)

The MAOP-005 CP1 remediation is already merged on `origin/main`:

- `internal/perf/budget.go` — `SOP_AGENT_MAX_REQUESTS` and
  `SOP_AGENT_MAX_TOTAL_TOKENS`; `perf.CheckRequestBudget` (hard pre-dispatch
  request reservation) and `perf.CheckTokenBudget` (reported-usage token bound).
- `internal/perf/usage.go` — `perf.WithUsage`, `perf.Usage`, child collectors,
  and `perf.AddUsageWithReport`; the run-root collector is shared across
  preparation and execution.
- Commits `20530171` and `0fd98dce`; evidence in
  `docs/reports/MAOP-005-CP1-REMEDIATION.md`.

**DAE reuses it; it does not add a second budget system.**

1. The evaluation-only runner creates a `perf.Usage` collector per stage
   (`perf.WithUsage`) and sets the stage caps in
   `SOP_AGENT_MAX_REQUESTS` / `SOP_AGENT_MAX_TOTAL_TOKENS` for that stage.
2. Before each `clef.DecideOnce` / nimble decision call, the runner calls
   `perf.CheckRequestBudget(ctx)`; after the call it records usage with
   `perf.AddUsageWithReport`. This is the same reservation/consumption semantics
   MAOP-005 uses.
3. `cmd/deceleval-ab` calls `clef.DecideOnce` directly, bypassing the provider
   clients that already call the budget checks. The runner therefore needs a
   small **evaluation-only** wrapper around that call. It is not a production
   adapter and changes no default.
4. No new env var, counter, budget file, or budget package is introduced. If a
   stage cap cannot be expressed with the existing primitive, the run is blocked
   until the existing primitive is extended under a separate authorization.
5. If the MAOP-005 budget code or env names change, revalidate the DAE budget
   plan before running. Do not modify MAOP-005 code or its authorization.

**Dependency status:** met in code on `origin/main`; the DAE eval-only wrapper is
**not yet implemented or dry-run verified**. Live evaluation remains blocked
until it is.

## 7. AutoTrust JEV — bounded compatibility probe (subsequent authorization)

**Status:** prepared, not authorized. No bridge, provider, or schema-translation
layer is implemented.

### 7.1 Separate the two questions

| Question | Path | What it measures |
| --- | --- | --- |
| **Native JEV analyzer suitability** | `internal/jev.OllamaAnalyzer` → `POST /api/chat` with the JEV output schema | Whether the model can produce valid JEV review findings (`status`, `complexity`, `summary`, `findings`) for a review fixture with diff/context. |
| **Generic decision-adapter suitability** | `nimble` → `POST /v1/systemone`; optionally `clef` chat → `POST /v1/chat/completions` | Whether the model can produce a `DecisionResult` for the frozen decision question, through an existing wrapper, with no new provider. |

These are not the same capability. Native JEV suitability does **not** imply
decision-adapter suitability, and a decision-schema pass does not establish JEV
review quality.

### 7.2 Bounded probe (only after the model is installed and separately authorized)

1. **Read-only metadata (0 inference):** exact id, digest, quantization,
   capabilities, `/api/chat` route presence, and whether `/v1/systemone` is
   served for the model. Record availability; do not pull or load.
2. **Native JEV probe (1 request):** one `/api/chat` request with a frozen JEV
   review fixture; validate against the JEV `modelOutput` schema; record
   latency, tokens if exposed, and exact error. This is a native JEV result, not
   a decision result.
3. **Decision-contract probe (up to 2 requests):** one `POST /v1/systemone`
   with the frozen decision calibration case through the `nimble` wrapper; if
   that route is absent or refuses the model, one `POST /v1/chat/completions`
   with the decision prompt through the `clef` chat transport. Pass only if the
   response is HTTP 200, parses as `DecisionResult`, validates, and selects an
   allowed choice with a finite confidence.

**Probe caps:** 3 provider requests total; ~2.6k input tokens, ~600 output
tokens, 15 min machine time, $0 local. No retry, no fallback, no substitution.

### 7.3 Decision rule

- Native JEV passes, decision contract fails → **exclude from the
  primary/fallback decision comparison**; retain as a **native JEV verification
  candidate**.
- Decision contract passes → the model may enter DAE-001/002 as a decision
  candidate, subject to the full safety and accuracy evaluation.
- Both fail → exclude from both; record the exact failure.
- A failed probe is an availability/compatibility finding, not evidence that
  the model decides well or badly.

**No bridge, new provider, or schema translation is authorized by this
recommendation.** If the operator later wants a JEV-to-decision bridge, that is a
separate design and authorization.

## 8. Remaining execution blockers

1. **DAE-001+ is not authorized.** Only DAE-000 read-only inventory is complete.
2. **`nimble-v3` is not advertised.** It cannot be measured until the operator
   provisions it; no pull/load is authorized.
3. **`autotrust-jev:latest` is not advertised.** Both its native JEV probe and
   its decision-contract probe are blocked until it is installed and separately
   authorized.
4. **The eval-only `internal/perf` budget adapter is not implemented or
   dry-run verified.** Live evaluation remains blocked until the existing budget
   primitive is wired around the decision calls.
5. **Cost basis is not supplied.** Cost per decision will be `UNAVAILABLE`
   unless the operator provides a dated host-cost basis.
6. **Thresholds and stage budgets are not signed.**
7. **MAOP-005 separation/time window is not confirmed.**
8. **Exact-id handling is required.** `nimble:latest` and
   `pplx-decider-flash:latest` must be passed explicitly; the A/B harness does
   not normalize tags.
9. **Load accounting is required.** `clef-flash-4bit`, `nimble:latest`, and
   `pplx-decider-flash:latest` are not loaded; DAE-001 will load them.
10. **A native JEV review corpus is not prepared.** The decision corpus is not a
    substitute for a diff/context JEV review fixture.

## 9. Authorization boundary

These recommendations do not authorize DAE-001, any live decision evaluation,
any model pull/load, any production adapter, any routing/JEV/Semantic Routing
Stage 0 change, any configuration change, or any worktree/evidence modification.
The operator must record D1–D12, freeze the budgets and thresholds, authorize the
eval-only `internal/perf` budget adapter, and separately authorize the run.
