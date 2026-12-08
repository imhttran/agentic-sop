# MAOP-005 measurement worksheet

Status: **proposal.** Use one row per workload execution. The M12 harness (non-
production) may generate this sheet; the operator owns the record.

## Columns

| Column | Source |
| --- | --- |
| Workload, arm, rep, cache condition | protocol |
| Start / end (UTC), wall-clock (ms) | `perf` / worksheet |
| Tokens in/out, calls, unreported calls | `runs/<id>/metrics.json` (analysis) or `perf`/`runtrace` |
| Authoritative outcome | task status / attempt outcome |
| Worker outcome / claim | schema-8 attempt |
| Quality score (0/1 per rubric) | independent assessor |
| Operator integration time (C) | worksheet timer |
| Operator verification time (C) | worksheet timer |
| Workspace/evidence overhead | `worktreeevidence` / worksheet |
| Failure containment notes | outcome (failed/cancelled/parked/unknown) |
| Notes | free text (no secrets) |

## Executions

- Analysis: 6 workloads × 2 arms × 5 reps × 2 cache = **120**.
- Implementation: 4 workloads × 2 arms × 5 reps × 2 cache = **80**.
- Total: **200** workload executions.

## Formulas

- Median wall-clock and median tokens per arm; report the range across reps.
- A/B wall-clock improvement = `(median_A − median_B) / median_A`.
- A/B token overhead = `(median_B_tokens − median_A_tokens) / median_A_tokens`.
- A/C end-to-end = parked worker time + manual integration + operator verification
  + post-approval lifecycle time; **not** worker wall-clock alone.
- A/C completion-rate = authoritative completions / executions.
- Quality pass rate = rubric passes / scored executions.
- Report failed, cancelled, parked, and unknown outcomes separately; never drop
  them from the denominator.

## Conditions

- Warm cache: run the pinned model/endpoint and build cache warm before the first
  execution; record how it was warmed.
- Cold cache: restart the endpoint and clear the build cache before the block;
  record the state.
- N=2 for arm B; serial for arms A and C. Do not change N mid-block.
- Report endpoint latency/errors and host memory per block.
