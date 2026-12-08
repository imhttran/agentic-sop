# MAOP-005 CP1 technical blocker remediation

Status: **remediation implemented** (budget control + serial baseline equivalence).
CP1 is **not restarted**; no live calibration was run. This PR is code + docs.

Baseline: `origin/main` `469b6254`.

## 1. Budget-control root cause (traced)

One analysis unit (Plan capability, `tool` harness, `ollama`) dispatches:

| Layer | Per unit | Notes |
| --- | --- | --- |
| Agent invocation | 1 | one task-level `analysisAgentFactory` worker |
| Provider requests | ≈ 8 | each tool-loop iteration is one `/api/chat` dispatch |
| Tool-loop iterations | ≤ `budgets.discovery_iterations` (12); observed 8 | read-only discovery loop |
| Decision-adapter requests | 0 | the analysis path uses the execution agent, not the adapter |
| Fallback requests | 0 | none |
| Assessor requests | 0 | the assessor is a separate session, not the execution |
| Retries | 0 observed | each retry would be another dispatch |
| Inference probes | 2 | decision-model availability probes (separate) |

**Root cause:** the authorized "≤10 model requests" was an *outer authorization cap*,
not enforced by any code. The analysis path legitimately makes ≈8 provider requests
per unit (the Plan discovery loop); four executions × two units is ≈64 dispatches. No
request-count budget existed, and the only token budget
(`SOP_AGENT_MAX_TOTAL_TOKENS`) was unset and is post-hoc (checked from *reported*
usage before each request, so one request can overshoot).

## 2. Budget-control remediation

- New `perf.EnvMaxRequests` (`SOP_AGENT_MAX_REQUESTS`), enforced by
  `perf.CheckRequestBudget` **before dispatch** in every provider client
  (`agent/openai`, `agent/ollama`, `ollamaagent/ollama`, `ollamaagent/omlxclient`).
- **Hard pre-dispatch cap:** each dispatch atomically reserves one slot on the run-root
  usage collector (`Usage.reserveRequest`), so concurrent workers, tool-loop iterations,
  and retries can never collectively exceed the cap. It fails closed when usage
  accounting is absent, mirroring `CheckTokenBudget`.
- **Pre-dispatch reservation vs reported consumption:** the *request* budget is a hard
  pre-dispatch reservation; the *token* budget remains actual provider-reported
  consumption checked before each request, so it is a soft bound (overshoot bounded by
  one request's tokens). No hard token limit is claimed.
- **Partial evidence on exhaustion:** a budget refusal returns an error; the analysis
  path's deferred writer still persists `metrics.json` + `trace.json`, so partial run
  evidence is preserved.
- **Run-root spans preparation and execution:** one usage collector is created before
  `planflow.Prepare` and shared through execution, so a request/token budget covers
  preparing the plan (e.g. PRD generation) and every task, and preparation never fails
  closed for lack of accounting. Per-task collectors are children of that root, so
  attribution is preserved while the root enforces the run budget.
- **`--task` guard:** `sop run --task ... --parallel-units N` is refused for every
  positive N, so an analysis request can never fall through to implementation work.

## 3. Baseline-equivalence remediation

- **Root cause:** the pinned arm A (`sop orchestrate`) has no text→structured adapter, so
  a text provider returns prose with no `agent.Outcome` → `invalid_result`, and it writes
  no `metrics.json`. Additionally, `--parallel-units 1` previously fell through to the
  *mutating* lifecycle (the flag was ignored).
- **Fix:** any explicit `--parallel-units N` (N ≥ 1) now runs the **same instrumented
  analysis-waves machinery**. N=1 is the serial baseline (at most one active worker);
  N=2 is bounded parallel. Only concurrency varies; workloads, units, prompts, model
  assignment, rubrics, security policy, and measurement infrastructure are identical.
  The default `sop run` (no flag) lifecycle is unchanged.
- **Verification:** `TestRunParallelUnitsOneIsSerialAnalysisNonMutating` runs two units at
  `--parallel-units 1`, asserts peak worker concurrency **1**, non-mutating, with PLAN
  worker attribution — so A/B differ only by concurrency. No second scheduler or
  lifecycle authority is introduced.

## 4. Model configuration (retained)

Execution `deepseek-v4.1-flash:cloud`; independent assessor `gpt-oss:120b-cloud`;
primary decision `clef-4bit`; fallback `pplx-decider-flash`. The assessor validation
evidence from PR #671 is preserved. No global model configuration change; no Beam or
other candidates introduced.

## 5. Focused regression tests

- `internal/perf`: `TestCheckRequestBudgetReservesBeforeDispatch`,
  `TestCheckRequestBudgetConcurrentNeverExceeds`,
  `TestCheckRequestBudgetChildReservesOnRoot`.
- `internal/ollamaagent`: `TestChatEnforcesRequestBudgetBeforeDispatch`,
  `TestChatRetryCountsAgainstRequestBudget`.
- `internal/cli`: `TestRunParallelUnitsOneIsSerialAnalysisNonMutating`.

## 6. Boundaries preserved

No routing, `adaptiveroute`, JEV, Semantic Routing Stage 0, schema, or
orchestration-default changes. No MAO-008. Orchestration remains default-off. CP2 and
the formal 200-run campaign remain unauthorized.
