# MAOP-005 resource and cost estimates

Status: **estimates, not measurements.** Assumptions are explicit; freeze exact
budgets (M5) before execution.

## Executions

| Group | Workloads | Arms | Reps | Cache | Executions |
| --- | --- | --- | --- | --- | --- |
| Analysis (A-analysis, B) | 6 | 2 | 5 | 2 | 120 |
| Implementation (A, C) | 4 | 2 | 5 | 2 | 80 |
| **Total** | 10 | — | — | — | **200** |

## Model requests (assumed)

- Analysis: one `agent.Plan` call per workload execution → ~120 calls.
- Implementation arm A: PLAN + IMPLEMENT + REVIEW per execution, 0–1 FIX →
  ~120–160 calls for 40 executions.
- Implementation arm C: one worker IMPLEMENT call per execution (~40) plus the
  post-approval lifecycle (~120 calls for 40 executions) → ~160 calls.
- **Total: ~400–440 model calls.**

## Token budget (assumed)

| Group | Calls | Input/call | Output/call | Subtotal |
| --- | --- | --- | --- | --- |
| Analysis | ~120 | ~1.5k | ~0.4k | ~230k |
| Implementation | ~320 | ~6k | ~1.5k | ~2.4M |
| **Total** | ~440 | — | — | **~2.6M** |

With 30% headroom: **~3.4M tokens**. These are planning figures; the actual budget
is frozen at M5.

## Runtime (assumed)

- Analysis: arm A-analysis ~30 min; arm B ~15 min; total ~45 min plus setup.
- Implementation: arm A ~6–7 h; arm C ~20–25 h (worker + manual integration +
  verification + post-approval lifecycle).
- Quality assessment: ~200 results × ~5 min ≈ **17 h**.
- **Total elapsed: ~2–3 days of operator time**, dominated by arm C and scoring.

## Compute

- One host, N=2 for arm B; the pinned local Ollama endpoint.
- Record endpoint latency/errors and host memory per block (M8).
- No new hardware or external monitoring dependency is required; an external
  monitor may be used read-only.

## Operator effort

- Arm C manual integration: ~20 min × 40 ≈ 13 h (assumption; measure it).
- Verification and approval: included in the arm C end-to-end time.
- Quality assessment: ~17 h.
- Setup/freeze/analysis: ~1 day.
