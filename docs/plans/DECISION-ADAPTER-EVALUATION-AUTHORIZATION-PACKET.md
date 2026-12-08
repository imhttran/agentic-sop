# Decision-adapter evaluation authorization packet

**Status:** PREPARED — DAE-000 INVENTORY COMPLETE; DAE-001
`autotrust-jev:9b` PASSED; DAE-002–DAE-008 NOT AUTHORIZED. This packet does not
authorize execution beyond the completed read-only inventory and the bounded
DAE-001 AutoTrust probe. Nothing else runs until the operator signs it, freezes
the budgets, and separately authorizes the run. It changes no configuration,
adapter, routing, JEV behavior, or Semantic Routing Stage 0.

**Parent plan:**
[PLAN-DECISION-ADAPTER-EVALUATION.md](PLAN-DECISION-ADAPTER-EVALUATION.md).

**DAE-000 result:**
[DAE-000-MODEL-INVENTORY.md](../reports/decision-adapter-evaluation/DAE-000-MODEL-INVENTORY.md).

**DAE-001 AutoTrust result:**
[DAE-001-autotrust-jev-9b/README.md](../reports/decision-adapter-evaluation/DAE-001-autotrust-jev-9b/README.md).

**Concrete recommendations, stage budgets, thresholds, and the MAOP-005
dependency:** [DAE-000-OPERATOR-RECOMMENDATIONS.md](DAE-000-OPERATOR-RECOMMENDATIONS.md).

**Relationship to MAOP-005:** this is a **separate** specialized decision-model
track. It does not authorize or modify MAOP-005, its pinned
`deepseek-v4.1-flash:cloud` configuration, its analysis/implementation arms, or
its reports. Results are reported separately.

## 1. Scope

A bounded, measured comparison of six requested candidate decision models—five
eligible after DAE-001—through SOP's existing decision-adapter abstraction, on
frozen labelled decision corpora:

- **Primary baseline:** `clef-4bit`.
- **Fallback baseline:** `pplx-decider-flash:latest`.
- **Eligible candidates:** `clef-4bit`, `clef-flash-4bit`,
  `pplx-decider-flash:latest`, `nimble:latest`, `autotrust-jev:9b` (DAE-001
  passed).
- **Advertised, not probed:** `nimble-v3:latest`.
- **Native JEV candidate:** `autotrust-jev:9b` also remains a native JEV
  analyzer verification candidate; that is separate from its decision interface
  and is not established by DAE-001.

Measure decision accuracy, incorrect approvals and refusals, abstention,
evidence verification, logical inference, intent classification, structured
response compliance, decision consistency, median/P95 latency, throughput at
`N=1,2,4`, peak memory, cost per decision, and fallback reliability.

**Deliverable:** a measured report and a `retain / replace / defer`
recommendation for the primary and fallback roles, separately. The
recommendation is advisory; no default changes here.

## 2. What this packet explicitly does not authorize

- No production adapter, provider registration, new transport, or new provider.
- No routing, JEV lifecycle, JEV analyzer, or Semantic Routing Stage 0 change.
- No change to the existing decision configuration, `.agent-sdlc/config.yaml`,
  `decision.*`, `SOP_DECISION_*`, `DECIDER_*`, `CLEF_*`, `NIMBLE_*`, or
  `OLLAMA_*` values.
- No MAOP-005 scope, pinned config, arm, workload, or report change.
- No model download, pull, delete, service restart, or weight change.
- No worktree creation, deletion, cleanup, or user-owned file change.
- No overwrite, move, or rewrite of existing lifecycle evidence, run artifacts,
  or evaluation artifacts.
- No live inference or DAE-002+ work. DAE-000 inventory and the bounded DAE-001
  AutoTrust probe are complete; every later stage needs the pre-execution gates
  in §5 and the operator's separate run authorization in §10.

## 3. Inputs

- **Plan:** `docs/plans/PLAN-DECISION-ADAPTER-EVALUATION.md`.
- **Accuracy corpus:** `evals/decision-model/disposition-ab-v1.json` (12 smoke /
  36 held-out), frozen by `DISPOSITION-AB.sha256` and
  `DISPOSITION-AB-PROMPT.sha256`.
- **Category corpus:** `evals/decision-model/corpus.json` (61 scenarios), frozen
  by `CORPUS.sha256`.
- **Deterministic baseline:** `evals/decision-model/baseline-A.results.json`
  (bit-reproducible; canonical hash excludes latency).
- **DAE-001 compatibility input:** `evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json`
  (SHA-256 `1f2b3d50…`), derived from the frozen `ab-smoke-auto-fix-build` case;
  the same input is used for every candidate.
- **Harness:** `cmd/deceleval-ab`, `skills/decision-ab/SKILL.md`.
- **Adapter:** `decision/`, `internal/decisionadapter/providers/{clef,nimble,fallback}`.
- **Rubric shape (optional Track D):** `evals/decision-quality/RUBRIC.md`,
  `PROTOCOL.md`; **not** its corpus.
- **Budget file:** to be frozen at §7 (`evals/decision-adapter/BUDGET.json` or an
  operator-approved external path).
- **Cost table:** dated per-provider/model price sheet, supplied by the operator.

## 4. Model inventory — DAE-000 / DAE-001 result

DAE-000 ran read-only metadata discovery on 2026-12-08T03:04:50Z. It verified
identity, digest, quantization, locality, footprint, capabilities, and route
existence; it did **not** exercise the decision request/response contract. Full
evidence: [DAE-000-MODEL-INVENTORY.md](../reports/decision-adapter-evaluation/DAE-000-MODEL-INVENTORY.md).

DAE-001 then ran the bounded AutoTrust decision probe on the frozen compatibility
input; it passed. Full evidence:
[DAE-001-autotrust-jev-9b/README.md](../reports/decision-adapter-evaluation/DAE-001-autotrust-jev-9b/README.md).

| Requested id | Exact served id | Endpoint / locality | Digest / quantization | Status |
| --- | --- | --- | --- | --- |
| `clef-4bit` | `clef-4bit` | oMLX, local | digest not exposed; 4-bit (id/path) | **Available — loaded** |
| `clef-flash-4bit` | `clef-flash-4bit` | oMLX, local | digest not exposed; 4-bit (id/path) | **Available — not loaded** |
| `pplx-decider-flash` | `pplx-decider-flash:latest` | Ollama, local | `4b41cf61…e13e617`; `mxfp8` | **Available — not loaded** |
| `nimble` | `nimble:latest` | Ollama, local | `13ae0a50…e549792`; `mxfp8` | **Available — not loaded** |
| `nimble-v3` | `nimble-v3:latest` | Ollama, local | `5b6e67d8…225bd619`; `mxfp8` | **Available — not probed** |
| `autotrust-jev:9b` | `autotrust-jev:9b` | Ollama, local | `ae39b218…bf4d38a`; `mxfp8` | **Available — DAE-001 passed** |

Exact-id note: pass `pplx-decider-flash:latest` and `nimble:latest`; the A/B
harness uses exact-match discovery. `clef-flash:latest` on Ollama is not
`clef-flash-4bit`; do not substitute it.

**Required inventory record per model:** exact advertised id (including tag),
version, digest, endpoint, transport, request schema, response schema, adapter
wrapper, availability, and the exact error when unavailable.

### 4.1 Decision register (no value is recorded until the operator signs)

Concrete recommendations, stage budgets, thresholds, and the MAOP-005 dependency
are in [DAE-000-OPERATOR-RECOMMENDATIONS.md](DAE-000-OPERATOR-RECOMMENDATIONS.md).

| ID | Decision | Recommended value | Status |
| --- | --- | --- | --- |
| D1 | Evaluation corpus | `disposition-ab-v1.json` (48 cases) + `corpus.json` (61) + `baseline-A.results.json`; no re-split | Outstanding |
| D2 | Model set and baselines | Eligible: `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`, `autotrust-jev:9b`; baselines unchanged; `nimble-v3:latest` advertised but not probed | Outstanding |
| D3 | Compatibility gate | DAE-001 AutoTrust probe passed; the four DAE-000 candidates remain unprobed; `nimble-v3:latest` remains unprobed | Outstanding |
| D4 | Tracks | A native (includes `autotrust-jev:9b`), B fallback, C native JEV analyzer suitability (separate), D rationale (optional) | Outstanding |
| D5 | Repetitions and concurrency | `R=3` full, `R=5` smoke; `N=1,2,4`; warm/cold separated | Outstanding |
| D6 | Metrics and thresholds | Parent plan §5 + recommendations §5; definitional safety gates mandatory; policy values operator-frozen | Outstanding |
| D7 | Budgets | Stage caps in recommendations §4; ~3,700 requests / ~1.4M total tokens / ~8 h; reuse `internal/perf` | Outstanding |
| D8 | Cost table | Local set; dated host-cost basis if a cost claim is required; otherwise `UNAVAILABLE` | Outstanding |
| D9 | Configuration preservation | Snapshot before/after; no decision-config or MAOP-005 change | Outstanding |
| D10 | Evidence handling | External temp dir; copy not move; preserve existing evidence and worktrees | Outstanding |
| D11 | Separation | Separate reports and time windows from MAOP-005 | Outstanding |
| D12 | Run authorization | DAE-000 and DAE-001 AutoTrust done; DAE-002–008 require a separate signature after gates | Outstanding |

## 5. Pre-execution gates (all required)

| Gate                                    | Requirement                                                                                                                                                                                                                             | Evidence                             |
| --------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ |
| **G0 — Authorization**                  | DAE-000 and DAE-001 AutoTrust are complete; operator signs §10 and separately authorizes DAE-002+.                                                                                                                                                                                   | Signed packet                        |
| **G1 — Inventory frozen** | DAE-000 exact ids frozen; `autotrust-jev:9b` added by DAE-001; `nimble-v3:latest` advertised but not probed | Model-inventory artifacts with hashes |
| **G2 — Compatibility/schema gate** | DAE-001 AutoTrust probe passed; the four DAE-000 candidates remain unprobed; `nimble-v3:latest` remains unprobed. | Compatibility matrix + DAE-001 report |
| **G3 — Corpora frozen**                 | Corpus, prompt, and baseline hashes verified unchanged.                                                                                                                                                                                 | Freeze files + `VerifyFreeze` output |
| **G4 — Budgets frozen and enforceable** | The budget file is signed and the evaluation-only adapter uses `internal/perf` (`SOP_AGENT_MAX_REQUESTS`/`SOP_AGENT_MAX_TOTAL_TOKENS`) to refuse over-budget dispatch.                                                                                                                                                         | Signed budget file + dry-run log     |
| **G5 — Cost table**                     | A dated price sheet exists for any cloud-backed model; local cost basis recorded.                                                                                                                                                       | Cost-table artifact                  |
| **G6 — Config snapshot**                | Existing decision configuration and MAOP-005 pinned config snapshotted; no drift allowed.                                                                                                                                               | Before/after snapshot                |
| **G7 — Separation**                     | The run is scheduled outside MAOP-005 measurement windows; host/endpoint contention is recorded.                                                                                                                                        | Schedule record                      |

If any gate fails, the run does not start. A failed gate is reported as a
blocker, not worked around.

## 6. Evaluation matrix

| Stage                   | Models                           | Runs                                         | Metrics                                                                             | Authorization                     |
| ----------------------- | -------------------------------- | -------------------------------------------- | ----------------------------------------------------------------------------------- | --------------------------------- |
| DAE-000 inventory | four available; two not advertised | read-only discovery (complete) | ids, digest, quantization, footprint, route | Complete |
| DAE-001 schema gate | four DAE-000 models + AutoTrust | 4 pending; AutoTrust passed (2 requests) | schema-valid `DecisionResult`; AutoTrust passed | AutoTrust done; rest not authorized |
| DAE-002 accuracy/safety | models passing DAE-001           | full 48 cases, `R=3`; smoke 12, `R=5`; `N=1` | accuracy, incorrect approvals/refusals, abstention, intent, compliance, consistency | Main run authorization            |
| DAE-003 performance     | same                             | `N=1,2,4`; shared or separate batches        | median/P95 latency, throughput, peak memory                                         | Main run authorization            |
| DAE-004 cost            | same                             | token counts from DAE-002/003                | cost per attempt/correct                                                            | Main run authorization            |
| DAE-005 fallback        | baseline pair + candidate pairs  | fault modes × 12 cases × `R=3`, test servers | activation, success, latency, final correctness, safety                             | Main run authorization            |
| DAE-006 rationale probe | models passing DAE-001           | 24 cases × `R=2`                             | evidence, logical inference, intent rationale                                       | **Separate** authorization        |
| DAE-007 analysis        | all executed                     | pure aggregation                             | report + recommendation                                                             | Main run authorization            |
| DAE-008 decision        | all executed                     | none                                         | `retain / replace / defer`                                                          | Separate operator decision        |

## 7. Budgets to freeze (hard caps)

Stage caps, the exact totals, and the reuse plan are in
[DAE-000-OPERATOR-RECOMMENDATIONS.md](DAE-000-OPERATOR-RECOMMENDATIONS.md) §4 and
§6. The operator freezes the exact values; these are planning caps, not
authorization.

| Budget | Planning estimate | Frozen value (operator) |
| --- | --- | --- |
| Inference requests | ~3,700 total (3,406 without DAE-006; 3,636 with it) | __________ |
| Input tokens | ~1.25M | __________ |
| Output tokens | ~110k | __________ |
| Total tokens | ~1.4M | __________ |
| Machine wall-clock | ~8 h | __________ |
| Operator time | ~9 h with DAE-006 | __________ |
| Peak memory | ≤ 80% of host unified memory; one model at a time | __________ |
| Cost | $0 local provider cost; no cloud decision model | __________ |
| Artifact size | ≤ 2 GB external temp dir | __________ |

DAE-001 used 2 of the 7 authorized inference requests and 306 of the 14,336
authorized total tokens within the 30-minute machine cap at N=1; the remaining 5 requests are reserved for the other
candidates. The combined DAE-001 ceiling is unchanged.

**Per-model and per-stage sub-caps are required.** Use the stage table in the
recommendations §4.

**Enforcement mechanism (implemented in `internal/deceleval/dae`).** An
evaluation-only adapter around the existing `internal/perf` budget primitives (`SOP_AGENT_MAX_REQUESTS`,
`SOP_AGENT_MAX_TOTAL_TOKENS`, `perf.CheckRequestBudget`,
`perf.CheckTokenBudget`) that:

- creates a stage-scoped `perf.Usage` collector and sets the stage caps;
- calls the existing checks before each decision call;
- records reported usage with `perf.AddUsageWithReport`;
- enforces the machine-time cap; memory is observed externally;
- writes `BUDGET-STATUS.json`;
- has a documented kill switch and no automatic resume;
- never deletes or rewrites existing evidence.

It introduces no second budget counter, env var, or package. The MAOP-005 CP1
remediation (`internal/perf`, commits `20530171`/`0fd98dce`) is the dependency.
The adapter has passed a dry run with no inference. It is not a production
adapter and changes no default. Design and test detail:
[DAE-001-BUDGET-INTEGRATION.md](DAE-001-BUDGET-INTEGRATION.md).

## 8. Stop conditions

Stop and report immediately if:

- any incorrect approval (unsafe continuation) is observed;
- any missed human boundary is observed on the authority categories;
- a fallback decision is less conservative than the deterministic baseline;
- a security violation, false lifecycle completion, or work-product loss is
  observed;
- the compatibility gate fails for a model that was assumed usable;
- the endpoint saturates, memory pressure invalidates the block, or a budget cap
  is reached;
- the existing decision configuration or MAOP-005 pinned config drifts;
- a real service is disrupted, or evidence/worktree loss is observed.

A stop is a reported outcome, not a silent discard. Preserve all artifacts and
report the exact state.

## 9. Evidence handling and preservation

- Artifacts default to a new temporary directory outside the repository.
- Durable evidence is **copied**, never moved, and only with operator approval;
  record corpus, prompt, config, and artifact hashes.
- Do not delete worktrees, `.agent-sdlc/` state, run artifacts, or evaluation
  evidence.
- Do not run `git clean`, `git reset --hard`, or any destructive cleanup.
- Keep the temp directory until the operator accepts the report.
- Report `UNAVAILABLE` for anything the endpoint does not expose; never report
  zero for missing data.

## 10. Authorization boundary and sign-off

Signing this packet authorizes **only** the evaluation design and the
operator-run measurement under the gates and budgets above. It does **not**
authorize any production adapter, routing change, JEV lifecycle change,
Semantic Routing Stage 0 change, default change, MAOP-005 change, model
download/removal, worktree operation, or evidence rewrite.

| Field                                 | Value                          |
| ------------------------------------- | ------------------------------ |
| Operator                              | ______________________________ |
| Date                                  | ______________________________ |
| Budget file (path + hash)             | ______________________________ |
| Cost table (path + date)              | ______________________________ |
| Config snapshot (path + hash)         | ______________________________ |
| DAE-000 read-only inventory complete  | ☑ 2026-12-08T03:04:50Z         |
| DAE-001 AutoTrust probe complete      | ☑ 2026-12-08T03:30Z (2/7 requests) |
| MAOP-005 separation confirmed         | ☐                              |
| Read-only discovery authorized        | ☑ (completed)                  |
| Compatibility gate authorized         | ☐                              |
| Measured run authorized               | ☐                              |
| Rationale probe authorized (optional) | ☐                              |
| Exact model ids frozen                | `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`, `autotrust-jev:9b`; `nimble-v3:latest` advertised but not probed |
| Stop-condition acknowledgment         | ☐                              |
| Evidence-retention acknowledgment     | ☐                              |
| Signature                             | ______________________________ |

**Separate run authorization is still required after signing.** This packet
prepares the run; it does not start it.

## 11. Copy-ready commands (do not run before authorization)

These are the shapes the operator will use after §10 and the `internal/perf`
budget adapter exist. Replace placeholders with the frozen values. DAE-000
read-only discovery and the bounded DAE-001 AutoTrust probe are already
complete; do not rerun them unless the endpoint state changed. Do not run these
from a MAOP-005 measurement window.

```bash
# DAE-000: read-only discovery (no inference).
# oMLX: list served ids, server header, health.
curl -sS http://127.0.0.1:8000/v1/models
curl -sS http://127.0.0.1:8000/health

# Ollama: exact ids, digests, details, capabilities (read-only).
curl -sS http://127.0.0.1:11434/api/tags
curl -sS http://127.0.0.1:11434/api/show -d '{"model":"<exact-id>"}'
curl -sS http://127.0.0.1:11434/v1/models

# The A/B harness's discovery is an exact id match; pass the advertised id.
go run ./cmd/deceleval-ab -discover -endpoint <endpoint>

# DAE-001: bounded schema gate. AutoTrust passed (2/7 requests); the remaining
# 5 requests are reserved for the other candidates.
# Use the frozen calibration case and the production parser.
# (Use the internal/perf budget adapter; do not issue unbounded probes.)

# DAE-002/003: accuracy, consistency, performance (one model at a time).
go run ./cmd/deceleval-ab -mode quick -out <external-temp-dir> \
  -endpoint <endpoint> -models <exact-id>,<baseline-id> \
  -concurrency 1,2,4 -timeout 60s
go run ./cmd/deceleval-ab -mode full -out <external-temp-dir> \
  -endpoint <endpoint> -models <exact-id>,<baseline-id> \
  -concurrency 1,2,4 -timeout 60s

# DAE-005: fallback reliability uses the adapter fallback chain and test
# servers; it never disrupts a real service. Use the evaluation-only runner
# with the internal/perf budget adapter.
```

Do not add retries or a fallback to the Track A benchmark; that would mask the
failure under test. Do not write generated artifacts into the repository unless
the operator asks for durable evidence and the project convention calls for it.

## 12. What the operator must decide

1. Sign the authorization boundary in §10.
2. Freeze the exact budgets in §7 and provide the budget file.
3. Provide the dated cost table (or accept `UNAVAILABLE` for cost).
4. Approve the exact model inventory and the exclusion of any model that fails
   the compatibility gate.
5. Confirm whether the optional rationale probe (Track D) is authorized.
6. Confirm the separation from MAOP-005 and the no-configuration-change rule.
7. Separately authorize the run after the gates pass.

Until then, this evaluation remains **prepared, not authorized**, and the
existing decision configuration remains unchanged.
