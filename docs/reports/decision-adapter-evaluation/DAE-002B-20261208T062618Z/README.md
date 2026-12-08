# DAE-002B held-out `20261208T062618Z` — partial evidence index

**Status:** **INCOMPLETE — 165/648 attempts.** The run was interrupted at 40.0
minutes by oMLX degrading ~11× from the smoke baseline. The runner's own 60-minute
machine cap was not reached. No retry was issued and no evidence was deleted.

## Run

| Item | Value |
| --- | --- |
| Authorization | `DAE-002B` (decision memory `0d55a049…`, source `operator:dae-002b-2026-12-08`) |
| Command | `go run ./cmd/deceleval-ab -dae-budget evals/decision-adapter/DAE-002B-BUDGET.json -split heldout -out /tmp/dae-002b-20261208T062618Z -timeout 120s` |
| Smoke gate | Seeded from the completed DAE-002A `summary-smoke.json` |
| Candidates | six exact local ids (no cloud CLEF) |
| Split / R / N | heldout / 3 / 1 |
| Planned / dispatched | 648 / **165** |
| Per candidate | `clef-4bit` 108/108; `clef-flash-4bit` 57/108; the other four 0/108 |
| Input tokens dispatched | 42,108 |
| Summed attempt time | 2,398,700 ms (40.0 min) |
| Invalid responses | **0** |
| Budget remaining | 505 requests / 207,892 tokens / ~20 min of the 60-min phase cap |
| Retry / fallback / substitution | 0 / 0 / 0 |

## Artifacts

| File | Content |
| --- | --- |
| `attempts-heldout.jsonl` | 165 attempt records (choices, confidence, probabilities, latency, tokens) |
| `preflight.txt` | Host snapshot at dispatch |
| `ollama-ps-before.json`, `ollama-tags.json` | Ollama state and candidate digests |
| `omlx-models.json`, `omlx-health.json` | oMLX served ids and health |
| `console.log` | Empty (the runner prints only on completion, which did not occur) |
| `SHA256SUMS` | SHA-256 of every artifact |

## Latency evidence (why the run did not finish)

- `clef-4bit`: first three held-out cases ~1.7–1.8 s (smoke baseline), then a
  transition during the fourth case (min 1.5 s, max 16.6 s), after which **most
  cases were ~19–26 s**; P50 20,775 ms, P95 24,862 ms vs a smoke P50 of 1,804 ms.
- `clef-flash-4bit`: uniformly ~5.6–6.3 s vs a smoke P50 of 516 ms (~11×).
- oMLX health: `healthy`, `loaded_count: 3`, `current_model_memory ≈26 GB`, no
  memory pressure; Ollama `/api/chat` traffic during the window was light.
- The first cases being fast rules out a corpus-size effect; this is a temporal
  runtime degradation/contention, and the latency is contaminated. It is not a
  controlled inference-latency result.

## What this is not

This is **not** a completed DAE-002B held-out result and not a six-candidate
comparison. The four Ollama candidates have no held-out attempts, and
`clef-flash-4bit` covers only 19 of 36 cases. The partial data is preserved for
audit and must not be reported as a threshold disposition.

## Recommended minimum correction

1. Restore oMLX to the smoke baseline (investigate the multi-model/paged-cache
   contention; a runtime restart is **not** authorized here).
2. Add a **resume** capability (dispatch only the 483 remaining case/reps;
   total dispatch 648 ≤ 670) and reauthorize, or authorize a fresh run with a
   request ceiling ≥ 813 (165 already dispatched + 648) and a fresh window.
3. Do not delete or overwrite `attempts-heldout.jsonl`; no C1/C2 allocation was
   consumed, and the cloud C0 ledger remains separate (`UNAVAILABLE` usage).
