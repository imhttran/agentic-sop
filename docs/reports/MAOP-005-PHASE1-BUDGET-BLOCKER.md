# MAOP-005 Phase 1 calibration — budget infeasibility blocker

Status: **BLOCKED. No authorized A/B calibration execution set was completed.**
One analysis unit was executed as a controlled validation ("preflight") to prove the
instrumentation and to measure per-execution cost. That measurement establishes that
the authorized Phase 1 request/token budget cannot accommodate the required four
executions under the pinned configuration. Nothing is fabricated: no A/B equivalence
and no independent assessment are claimed, because the required executions did not run.

Baseline: `origin/main` `4e364e82` (PR #669 merged), post-merge CI 19/19.

## 1. Preflight verification

| Item | Result |
| --- | --- |
| `origin/main` | `4e364e82`, CI **19/19 success** |
| Execution model | `deepseek-v4.1-flash:cloud` (harness `tool`, provider `ollama`) — available |
| Assessor | `gpt-oss:120b-cloud` (ollama) — available; rubric-validation passed (see update doc) |
| Primary decision | `clef-4bit` via **oMLX** `http://127.0.0.1:8000` — verified by real `/v1/systemone` inference: answer `agree`, confidence 0.9858, 120 input tokens |
| Fallback decision | `pplx-decider-flash` via ollama `/v1/systemone` — verified by real inference: answer `agree`, confidence 0.8295, 83 input tokens |

The decision models are *decision* models, not chat models: generic `/v1/chat/completions`
and `/api/generate` correctly reject them and redirect to `/v1/systemone`. `clef-flash`
was **not** substituted for `clef-4bit`.

CP1 was re-authorized with the superseding `kimi-k3:cloud` assessor, which is now superseded by `gpt-oss:120b-cloud` (see [`MAOP-005-ASSESSOR-AND-COST-UPDATE.md`](MAOP-005-ASSESSOR-AND-COST-UPDATE.md)). Prior CP1 and the
prior `claude-opus-5-5` blocker records were preserved (superseding records added, none
removed).

## 2. Frozen calibration workload (synthetic, excluded from the formal corpus)

Two self-contained, non-mutating analysis units (code supplied in the prompt):

| File | sha256 |
| --- | --- |
| `calibration/C01.md` (off-by-one loop bound) | `a4dad498…bace2d21b` |
| `calibration/C02.md` (ignored error return) | `0dbc3d40…a673d` |
| `calibration/PLAN.md` (2 units) | `c8e6c9ca…0dc3319` |
| `calibration/PLAN-C01.md` (1 unit) | `6dd34f8c…d514d0` |
| `calibration/PLAN-C02.md` (1 unit) | `d1093c18…6b592d` |

This workload is excluded from `evals/maop-005/`.

## 3. Method finding: the pinned arm-A path is unusable for a text provider

The campaign pins **arm A-analysis = `sop orchestrate`**. Measured behavior:

- `sop orchestrate` runs the raw agent (no text-response adapter). A text provider
  returns prose with no structured `agent.Outcome`, so the coordinator records
  `invalid_result` (verified on C01: `assign-1dbde73` → `rejected (invalid_result)`).
- `sop orchestrate` writes `trace.json` and `state.json` but **no `metrics.json`** —
  the M14 perf instrumentation is attached to the analysis-waves path
  (`driveAnalysisWaves`), not to `sop orchestrate`.

The analysis-waves path (`sop run PLAN.md --parallel-units N`) has the text-response
adapter **and** the M14 metrics. For a valid, instrumented A/B concurrency comparison,
both arms were therefore run on the analysis-waves path: arm B (parallel) with the
2-unit plan (wave of 2), and arm A (serial baseline) with single-unit plans (wave of 1,
serial). This preserves the serial-vs-N=2 intent and isolates concurrency while
producing valid results and M14 evidence. The arm-A command deviation from
`sop orchestrate` is required for measurement validity and is documented here.

## 4. Instrumentation integrity — VERIFIED (one serial unit)

Evidence: `docs/reports/maop-005-phase1-evidence/serial-C01/`.

- `metrics.json` per-task usage equals the persisted aggregate (no double counting):
  `tokens.deepseek-v4.1-flash:cloud = {calls: 8, input: 11933, output: 638}`.
- `trace.json` schema 8; `orchestration_events` carry assignment/worker attribution and
  timestamps (worker_started → worker_completed); termination `PASSED`;
  `repository_mutations: 0` (read-only confirmed).
- Unique run identity: `plan-c01-analysis-1796694797973622000`.
- Provider/model recorded from `perf`/`runtrace`: `ollama` / `deepseek-v4.1-flash:cloud`,
  `fallback: false`.

The M14 instrumentation is functioning. The blocker is purely cost.

## 5. Budget blocker — measured

One analysis unit consumes **8 model requests** and **12,571 tokens** (11,933 in +
638 out) in ~5.2 s. The cost is driven by the Plan capability's read-only discovery
loop (`budgets.discovery_iterations: 12`, `tool_calls: 80`); a self-contained task still
triggers multi-turn repository discovery.

| Quantity | Required for Phase 1 (4 executions, 2 units each, 2 reps/arm) | Phase 1 budget |
| --- | --- | --- |
| Model requests | ≈ 64 | **≤ 10** |
| Tokens | ≈ 100,600 | **≤ 50,000** |
| Machine time | ≈ 30–60 s (wall) | ≤ 45 min (OK) |

Even the smallest valid comparison (one rep per arm, one 2-unit arm B and two 1-unit
arm-A runs) is ≈ 32 requests / ≈ 50k tokens — still over the request cap.

Already consumed during preflight/validation (counted against the budget):
- 2 decision-model inference probes (clef-4bit, pplx): 2 requests, ~203 tokens.
- 1 protocol-validation `sop orchestrate` (rejected `invalid_result`): ≈ 8 requests,
  tokens not instrumented on that path (estimated ~12k).
- 1 validated serial analysis unit (C01): 8 requests, 12,571 tokens.

Total ≈ 18 requests, ≈ 25k tokens — **above the ≤10-request cap**, which is itself an
outcome of the same per-unit cost.

## 6. Independent assessment

**Not performed and not fabricated.** The required four executions did not complete, so
there were no arm-blinded outputs to score. The current assessor `gpt-oss:120b-cloud` is appointed and rubric-validated but unused for CP1 (no CP1 outputs exist to score).
No quality scores, timing comparisons, or token comparisons are asserted.

## 7. Options to unblock (operator decision)

1. **Raise the Phase 1 budget** to at least ≈ 64 model requests / ≈ 110k tokens (and
   machine time as needed). This keeps the pinned configuration unchanged.
2. **Reduce per-unit tool turns** by instructing the analysis task to answer directly
   from the prompt without reading repository files. Unverified; may cut the 8-turn
   loop to 1–2 turns and thereby fit the existing budget — requires a re-probe.
3. **Reduce scope** (fewer reps/units). This weakens the concurrency comparison and is
   not recommended for a calibration meant to validate instrumentation and equivalence.
4. **Fix the pinned arm-A path** (`sop orchestrate` text adapter + M14 metrics). This is
   a production change, out of scope for calibration, and would need its own
   authorization.

## 8. Preserved state

- No production code, routing, `adaptiveroute`, JEV, schema, or orchestration-default
  change. No semantic-routing work.
- Calibration workload and evidence archived; existing worktrees and user-owned files
  preserved.
- CP2 and the formal 200-run campaign remain unauthorized.
