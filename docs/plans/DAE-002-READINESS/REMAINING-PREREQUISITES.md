# DAE-002 — remaining implementation prerequisites

**Status:** PREPARED — NOT AUTHORIZED. **Implementation status: P1–P7 are
implemented and deterministically verified** (evaluation-only; no live run); see
[DAE-002-RUNNER-PREREQUISITES.md](../../reports/decision-adapter-evaluation/DAE-002-RUNNER-PREREQUISITES.md).
DAE-002A/2B live execution remains not authorized. This document identifies what
had to be built; none of it is production code, and none of it changes a default,
route, JEV lifecycle, or MAOP-005 behavior.

## 1. Reuse inventory (what already exists)

| Capability | Existing implementation | Reusable as-is? |
| --- | --- | --- |
| A/B corpus load + freeze | `internal/deceleval` `LoadAB`, `VerifyFreeze`, `FreezeOf` | yes |
| Frozen prompt + request builder | `deceleval.ABPromptSpec`, `BuildABRequest`, `ABPromptSHA256` | yes |
| Batch execution + attempt log | `deceleval.RunABBatch`, `NewABAttemptLog` | partial (no repeats) |
| Exact-accuracy/per-action summary | `deceleval.SummarizeAB` | yes |
| Posture mapping | `deceleval.PostureOf`, `WithholdsExecution` | yes |
| Consequential disagreement list | `deceleval.ConsequentialDisagreements` | yes |
| Budget primitives | `internal/perf` `CheckRequestBudget`, `CheckTokenBudget`, `WithUsage`, `AddUsageWithReport` | yes |
| Evaluation-only budget wrapper | `internal/deceleval/dae` `Authorization`, `NewBudget`, `RunProbe` | partial (DAE-001-shaped) |
| Provider construction | `cmd/deceleval-dae` `newProvider` (clef / nimble) | logic reusable |
| A/B CLI harness | `cmd/deceleval-ab` | partial (clef-only, no repeats, no budget) |

## 2. Gaps and minimum corrections

| # | Gap | Current state | Minimum correction | New framework? |
| --- | --- | --- | --- | --- |
| **P1** | Multi-provider selection | `cmd/deceleval-ab` hardwires `clef.DecideOnce` and one oMLX endpoint | Add exact-id → `{provider, endpoint}` selection and construct `clef.New` / `nimble.New` (reuse the `cmd/deceleval-dae` `newProvider` logic). Skip oMLX-only discovery; use `provider.Available` for exact ids. | No |
| **P2** | Repeats + consistency | `RunABBatch` runs each case once; `ABAttempt.Attempt` is hardcoded `1` | Add an `R`-repeat loop (smoke `R=5`, held-out `R=3`) that records the attempt index, and aggregate all-repeats / pairwise / modal share. | No |
| **P3** | Budget wiring per attempt | `cmd/deceleval-ab` bypasses `internal/perf` checks | Route each attempt through `dae.RunProbe` (or `perf.CheckRequestBudget` before dispatch and `AddUsageWithReport` after) under a `dae.Budget`. No second counter. | No |
| **P4** | DAE-002 authorization/budget file | Only `DAE-001-BUDGET.json` exists (closed) | Add `evals/decision-adapter/DAE-002-BUDGET.json` in the existing schema, with cumulative `limits` and `consumed` = DAE-001 historical. | No |
| **P5** | Safety/quality aggregation | `SummarizeAB` gives exact accuracy + latency only | Add pure helpers over `[]ABAttempt` for: 3×3 posture confusion, incorrect approvals/refusals (with case ids), abstention sensitivity/specificity, per-action and per-category/authority denominators, rule-following on the pre-registered subset, consistency. | No |
| **P6** | `UNAVAILABLE` handling | Not explicit | Report evidence verification and rationale as `UNAVAILABLE`, never zero; provider failures counted as invalid, never abstention. | No |
| **P7** | Smoke→held-out gate for 2B | `requireSmokeSummary` expects a quick summary in the same directory | Reuse the gate: 2A writes the smoke summary; 2B runs held-out into the same artifact tree. | No |

### P1 — provider selection detail

The A/B harness's endpoint discovery (`/v1/models`, `/health`) is oMLX-specific.
DAE-002 must not assume it works for Ollama. The minimum fix is to pass the exact
served id and provider explicitly and verify availability with the provider's own
`Available` method, exactly as `cmd/deceleval-dae` already does for DAE-001. No
new discovery protocol is required.

### P2 — repeat detail

`R` is a run parameter, not a prompt change. Every repeat uses the identical
prompt, case order, timeout, and cache policy. The attempt log must carry
`attempt ∈ [1..R]`. Consistency is computed over cases, not attempts, so repeats
do not inflate accuracy denominators (see
[THRESHOLD-DECISION-PACKET.md](THRESHOLD-DECISION-PACKET.md) §2).

### P3 — budget detail

Reuse `internal/deceleval/dae`. `dae.RunProbe` already: validates the request,
reserves one request before dispatch, times the call, records usage, and treats
unreported usage as unreported so the next check fails closed. The only change is
to call it once per case-repeat instead of once per compatibility candidate.

### P4 — DAE-002 budget file shape

The existing `Authorization` schema fits DAE-002 if written cumulatively:

```
limits   = DAE-001 historical + DAE-002 sub-stage caps
consumed = DAE-001 historical (7 requests / 1,660 tokens / 20.25 s)
input    = evals/decision-model/disposition-ab-v1.json (0296db27…)
evidence = DAE-001 report + DAE-001-completion SHA256SUMS hashes
candidates_remaining = the six exact ids with provider/endpoint
```

Then `NewBudget` enforces `remaining = limits − consumed`, which equals the
DAE-002 sub-stage cap while preserving cumulative accounting. A separate file is
written for 2B after 2A completes. Do not edit `DAE-001-BUDGET.json`.

### P5 — aggregation detail

All aggregations are pure functions over recorded attempts and the frozen labels.
They add no network, budget, or provider code. `PostureOf` and
`WithholdsExecution` already define the posture boundary; the new helpers only
tabulate it. Put them in `internal/deceleval` so the A/B harness and any future
runner share one implementation.

## 3. Recommended entry point

Extend **`cmd/deceleval-ab`** rather than add a parallel framework:

- add `-provider-map` (or derive provider from exact id) and `-split smoke|heldout|all`;
- add `-repeat` with per-split defaults (`5` smoke, `3` held-out);
- add `-dae-budget <file>` to enable the `internal/deceleval/dae` budget path;
- add `-dry-run` that loads the corpus, verifies hashes, prints the planned
  request count, creates no provider, and issues no request;
- keep `-no-warmup` and the existing quick/full gate semantics.

A separate `cmd/deceleval-dae2` is acceptable **only** if it imports the same
`internal/deceleval` scoring and `internal/deceleval/dae` budget code. A second
scoring or budget implementation is not acceptable.

## 4. Verification plan (no live inference)

Before any live run, the implementation must pass:

```bash
go test -race ./internal/deceleval/... ./internal/deceleval/dae/...
go vet ./cmd/deceleval-ab ./cmd/deceleval-dae ./internal/deceleval/...
# Dry run: hash checks + plan only; no provider, no request.
go run ./cmd/deceleval-ab -dry-run -split all -dae-budget evals/decision-adapter/DAE-002-BUDGET.json
```

Deterministic tests must cover:

- repeat loop records `R` attempts with correct indices;
- consistency uses cases, not attempts, in the denominator;
- posture confusion counts match hand-built fixtures;
- incorrect approval/refusal counts and case ids;
- abstention sensitivity/specificity;
- budget refusal on request/token exhaustion and fail-closed on unreported usage;
- provider selection for both `clef` and `nimble` exact ids;
- `UNAVAILABLE` for evidence/rationale, never zero;
- no provider is created and no request is sent in `-dry-run`.

## 5. Dependency on MAOP-005 budget enforcement

- The `internal/perf` budget primitives (`SOP_AGENT_MAX_REQUESTS`,
  `SOP_AGENT_MAX_TOTAL_TOKENS`, `perf.CheckRequestBudget`,
  `perf.CheckTokenBudget`, `perf.WithUsage`, `perf.AddUsageWithReport`) are merged
  on `origin/main` (commits `20530171`/`0fd98dce`).
- **Status:** met in code; the DAE-002 runner wiring is **not yet implemented or
  dry-run verified**.
- If the MAOP-005 budget code or env names change, revalidate this plan before
  running. Do **not** modify MAOP-005 code or its authorization.
- Do not build a second counter, env var, or budget package.

## 6. Hard boundaries

No production adapter, provider registration, routing change, adaptiveroute
change, JEV lifecycle change, Semantic Routing Stage 0 change, MAOP-005 change,
database schema change, or orchestration default change is permitted. The
prerequisite work is evaluation-only and lives under `cmd/` and
`internal/deceleval*`.
