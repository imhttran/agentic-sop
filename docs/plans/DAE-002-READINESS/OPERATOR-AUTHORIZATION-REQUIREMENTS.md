# DAE-002 — exact operator authorization requirements

**Status:** PREPARED — **NOT AUTHORIZED.** This document lists exactly what the
operator must decide and sign before a DAE-002 run can start. Nothing here
authorizes execution.

## 1. Preconditions (all required before any live request)

1. **Operator signs this packet** (or an equivalent recorded authorization).
2. **Thresholds frozen** — approve or amend
   [THRESHOLD-DECISION-PACKET.md](THRESHOLD-DECISION-PACKET.md) §7 before the run.
3. **Budget frozen** — approve the sub-stage caps in
   [RESOURCE-ALLOCATION.md](RESOURCE-ALLOCATION.md) §3 and provide
   `evals/decision-adapter/DAE-002-BUDGET.json`.
4. **Prerequisites merged** — the minimum corrections in
   [REMAINING-PREREQUISITES.md](REMAINING-PREREQUISITES.md) are implemented and
   dry-run verified.
5. **Separation confirmed** — no competing MAOP-005 or cloud-model inference
   workload on the same host/endpoint during the run; run outside MAOP-005
   measurement windows.
6. **Separate live-execution authorization recorded** — signing this packet
   prepares the run; it does not start it.

If any precondition is missing, the run does not start; a missing precondition is
reported as a blocker, never worked around.

## 2. Decisions D1–D12 (DAE-002 state)

| ID      | Decision                    | Recommended value for DAE-002                                                                                                             | Status                  |
| ------- | --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ----------------------- |
| **D1**  | Corpus                      | `disposition-ab-v1.json` (48) primary; `corpus.json` (61) for category/posture; `baseline-A.results.json` for rule-following; no re-split | Ready — freeze verified |
| **D2**  | Model set and baselines     | Six eligible models; `clef-4bit` primary, `pplx-decider-flash:latest` fallback, both fixed                                                | Ready — from DAE-001    |
| **D3**  | Compatibility gate          | DAE-001 complete for all six; do not repeat probes                                                                                        | Complete                |
| **D4**  | Tracks                      | A (accuracy/safety) in DAE-002; B fallback, C native JEV, D rationale are **out of scope**                                                | Ready                   |
| **D5**  | Repetitions and concurrency | Smoke `R=5`, held-out `R=3`; accuracy at `N=1`; `N=1,2,4` is DAE-003                                                                      | Ready                   |
| **D6**  | Metrics and thresholds      | Threshold packet §3; definitional gates mandatory, policy values operator-frozen                                                          | **Needs approval**      |
| **D7**  | Budgets                     | Bounded initial 2A ≤380 requests; 2B ≤670 later; reuse `internal/perf`                                                                    | **Needs approval**      |
| **D8**  | Cost table                  | Local; dated host-cost basis if a cost claim is required; else `UNAVAILABLE`                                                              | **Needs decision**      |
| **D9**  | Configuration preservation  | Snapshot before/after; no decision-config or MAOP-005 change                                                                              | Ready                   |
| **D10** | Evidence handling           | External temp dir; copy not move; preserve worktrees/evidence                                                                             | Ready                   |
| **D11** | Separation                  | Separate reports and time windows from MAOP-005; no pooling                                                                               | Ready                   |
| **D12** | Run authorization           | DAE-002 requires a signature after D6/D7 are frozen                                                                                       | **Outstanding**         |

## 3. Scope of an approved DAE-002 authorization

An approval authorizes **only**:

- Track A accuracy and safety on the frozen A/B corpus, at `N=1`, no retry, no
  fallback;
- the bounded initial sub-stage **2A** (smoke, ≤380 requests) first;
- recording latency, tokens, and loaded memory descriptively.

It does **not** authorize:

- DAE-002 **held-out confirmation (2B)** — separate authorization after 2A passes;
- DAE-003 performance (`N=1,2,4`, peak memory), DAE-004 cost, DAE-005 fallback,
  DAE-006 rationale, DAE-007 analysis, DAE-008 decision;
- native JEV analyzer evaluation;
- the **~3,700-request all-stage campaign**;
- any production adapter, provider registration, routing/adaptiveroute change,
  JEV lifecycle change, Semantic Routing Stage 0 change, MAOP-005 change, database
  schema change, or orchestration default change;
- model pull, model load, service restart, worktree operation, or evidence
  rewrite.

## 4. Sign-off block

| Field                                             | Value                                                                                                                |
| ------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Operator                                          | Tom Tran                                                                                                             |
| Date                                              | 2026-12-08                                                                                                           |
| DAE-002 authorization id                          | `DAE-002A`                                                                                                           |
| Budget file (path + SHA-256)                      | `evals/decision-adapter/DAE-002-BUDGET.json` / `cf596e9b7e1f9a9fe309ce1e3853432a2d7a4e339281504e955adf728a42730e` |
| Threshold packet approved (Y/N)                   | **Y — T1–T7 frozen** (see [T1-T7-OPERATOR-DECISION-PACKET.md](T1-T7-OPERATOR-DECISION-PACKET.md))                     |
| Cost basis (path + date)                          | `UNAVAILABLE` (local set; no dated host-cost basis)                                                                  |
| Config snapshot (path + hash)                     | `.agent-sdlc/config.yaml` unchanged; base `9db075f7`                                                                 |
| DAE-001 accepted (not repeated)                   | ☑ 7/7 requests, 1,660 tokens, 20.25 s                                                                                |
| Eligible set frozen                               | `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`, `nimble-v3:latest`, `autotrust-jev:9b` |
| Primary baseline frozen                           | `clef-4bit` ☑                                                                                                        |
| Fallback baseline frozen                          | `pplx-decider-flash:latest` ☑                                                                                        |
| Bounded initial **2A** authorized (≤380 requests) | ☑ 2026-12-08                                                                                                         |
| Held-out **2B** authorized (≤670 requests)        | ☐ **not granted by 2A**                                                                                              |
| DAE-003–DAE-008 acknowledged **not authorized**   | ☑                                                                                                                    |
| Native JEV acknowledged **not authorized**        | ☑                                                                                                                    |
| MAOP-005 separation confirmed                     | ☑ (no local MAOP-005/cloud-model workload active at dispatch)                                                        |
| Stop-condition acknowledgment                     | ☑                                                                                                                    |
| Evidence-retention acknowledgment                 | ☑                                                                                                                    |
| Signature                                         | Tom Tran (operator instruction 2026-12-08)                                                                           |
| Decision memory id                                | `707fce5689b05db77114b20ba7202e335d819e2b76b84f5557b4defc7a0b6db1`                                                 |

## 5. What the operator must decide

1. Approve or amend each threshold in the threshold packet §7 (T1–T7).
2. Approve the sub-stage budget caps in the resource allocation §3.
3. Provide the dated host-cost basis, or accept `UNAVAILABLE` for cost.
4. Confirm the bounded-initial-first order (2A before 2B).
5. Confirm the separation from MAOP-005 and the no-configuration-change rule.
6. Sign this block and record the separate live-execution authorization.

## 6. Copy-ready commands (no inference until authorized)

```bash
# Verify frozen hashes now (must match FROZEN-CONFIGURATION.md §1).
# macOS:
shasum -a 256 evals/decision-model/disposition-ab-v1.json
shasum -a 256 evals/decision-model/baseline-A.results.json
# Linux:
#   sha256sum evals/decision-model/disposition-ab-v1.json
#   sha256sum evals/decision-model/baseline-A.results.json
go run ./cmd/deceleval-ab -print-prompt-hash   # must print a128f3d4…

# The DAE-002 dry run exists only AFTER the prerequisites in
# REMAINING-PREREQUISITES.md are merged. It loads the corpus, verifies hashes,
# prints the planned request count, creates no provider, and sends no request:
#
#   go run ./cmd/deceleval-ab -dry-run -split all \
#     -dae-budget evals/decision-adapter/DAE-002-BUDGET.json
```

The live 2A command is intentionally **not** published here; it is issued only
after this packet is signed, the budget file is frozen, the prerequisites are
merged, and a separate live-execution authorization is recorded. Do not add
retries or a fallback to Track A; that would mask the failure under test.

## 7. Until authorized

This evaluation remains **prepared, not authorized**. The existing decision
configuration, routing, JEV lifecycle behavior, Semantic Routing Stage 0,
MAOP-005 state, database schema, and orchestration defaults remain unchanged, and
`clef-4bit` / `pplx-decider-flash:latest` remain the primary and fallback decision
models.
