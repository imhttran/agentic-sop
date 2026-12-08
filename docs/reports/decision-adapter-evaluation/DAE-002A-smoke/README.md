# DAE-002A smoke — evidence index

**Status:** DAE-002A **COMPLETE** (smoke only). DAE-002B held-out execution,
DAE-003–DAE-008, native JEV, and Track D remain **NOT AUTHORIZED**.

This directory holds the immutable evidence copied from the execution directory
`/tmp/dae-002a-20261208T053154Z` (copied, not moved).

## Run

| Item | Value |
| --- | --- |
| Authorization | `DAE-002A` (decision memory `707fce56…`, source `operator:dae-002a-2026-12-08`) |
| Command | `go run ./cmd/deceleval-ab -dae-budget evals/decision-adapter/DAE-002-BUDGET.json -split smoke -out /tmp/dae-002a-20261208T053154Z -timeout 120s` |
| Window (UTC) | 2026-12-08T05:32:02Z → 2026-12-08T05:35:12Z |
| Candidates | `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`, `nimble-v3:latest`, `autotrust-jev:9b` |
| Split / repetitions / concurrency | smoke / R=5 / N=1 |
| Corpus | `disposition-ab-v1.json` `0296db27…` |
| Prompt | `a128f3d4…` |
| Requests / input tokens / output tokens | 360 / 84,120 / 0 |
| Machine time | 190.64 s |
| Combined (incl. DAE-001 historical) | 367 requests / 85,780 tokens / 210.89 s |
| Retry / fallback | 0 / 0 |
| Budget state | within limits; 20 requests and 45,880 tokens remaining |

## Artifacts

| File | Content |
| --- | --- |
| `attempts-smoke.jsonl` | 360 per-attempt records (choices, confidence, probabilities, latency, tokens) |
| `summary-smoke.json` | Per-model `DAESummary` (accuracy, posture, abstention, consistency, rule-following, calibration, compliance) |
| `report-smoke.md` | Runner-rendered per-model summary (note: its `wall: 0 ms` line is a renderer placeholder; the measured machine time is in `BUDGET-STATUS.json`) |
| `BUDGET-STATUS.json` | Authorization, per-candidate availability, cumulative accounting |
| `RUN-META.json` | Corpus/prompt hashes, split, repeat, no-retry/no-fallback, concurrency |
| `preflight.txt`, `omlx-health.json`, `ollama-ps-before.json`, `ollama-tags.json` | Read-only runtime preflight snapshot |
| `SHA256SUMS` | SHA-256 of every artifact in this directory |

## Interpretation notes

- Smoke findings are **not** held-out evidence and do not establish statistical
  superiority or production readiness.
- `nimble:latest`, `nimble-v3:latest`, and `autotrust-jev:9b` show implausible
  sub-10 ms median latencies with 500–750 ms spikes and cold-load outliers. This
  is recorded but not interpreted as a clean inference-latency claim; see the
  report's latency section.
- Evidence verification and rationale are `UNAVAILABLE`; the production decision
  response carries neither.
