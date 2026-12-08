# DAE-002B recovery — evidence index

**Status:** **DAE-002B COMPLETE** — 648/648 held-out attempts. Runtime
qualification passed; the exact 483-attempt resume completed. DAE-003 through
DAE-008, cloud C1/C2, native JEV, and Track D remain **NOT AUTHORIZED**.

## Run record

| Item | Value |
| --- | --- |
| Authorization | recovery criteria frozen, decision memory `22451e38…`, source `operator:dae-002b-qual-2026-12-08` |
| Restart | `omlx restart --timeout 120`; oMLX `0.8.5` before/after; all models reloaded asynchronously |
| Qualification | 6 probes (3 per oMLX candidate) on the three frozen smoke inputs; **all criteria passed** |
| Resume | 483 missing attempts appended to a copy of the 165-attempt log; `completed: true` |
| Evidence dirs | `pre-restart/`, `post-restart/`, `qualification/`, `resume/` |
| Combined local requests | 1,021 (532 historical + 6 probes + 483 resume) |
| Combined local tokens | 238,885 input |
| Remaining | 16 requests / 96,895 tokens / ~58 min |
| Retry / fallback / restart retry | 0 / 0 / 0 |

## Artifacts

| Path | Content |
| --- | --- |
| `pre-restart/` | oMLX version, health, per-model status/context, models, Ollama state, connections, processes |
| `post-restart/` | The same runtime snapshot after the restart and model reload |
| `qualification/p1|p2|p3/` | Probe budget status, run meta, and `probe-<candidate>.json` per input |
| `qualification/qualification.json` | The frozen-criteria evaluation (PASS) |
| `resume/attempts-heldout.jsonl` | **648 attempts**: the original 165 (byte-identical) + 483 resumed |
| `resume/summary-heldout.json` | Per-model held-out summaries over the union |
| `resume/report-heldout.md` | Runner-rendered per-model report |
| `resume/BUDGET-STATUS.json` | Resume accounting and cumulative ledger |
| `resume/RUN-META.json` | Resume identity: planned/attempted 483, corpus/prompt, no retry/fallback |
| `resume/analysis.json` | Six-candidate metrics, McNemar, segment separation |
| `resume/latency-bootstrap.json` | Bootstrap latency intervals |
| `SHA256SUMS` | SHA-256 of every artifact |

## Segment attribution

- **Segment A** = the 165 attempts in
  `docs/reports/decision-adapter-evaluation/DAE-002B-20261208T062618Z/attempts-heldout.jsonl`
  (degraded runtime; latency contaminated).
- **Segment B** = the 483 attempts appended by the resume (recovered runtime).
- **Qualification** = the 6 probes (separate from scored attempts).

The first 165 lines of `resume/attempts-heldout.jsonl` are byte-identical to the
Segment A file (SHA-256 `ecee3f37…`).

## Qualification (PASS)

| Candidate | Probe latencies (ms) | Median | Max | Median limit | Individual limit |
| --- | --- | ---: | ---: | ---: | ---: |
| `clef-4bit` | 1,800 / 1,582 / 1,598 | 1,598 | 1,800 | 3,608 | 7,216 |
| `clef-flash-4bit` | 526 / 465 / 467 | 467 | 526 | 1,032 | 2,064 |

6/6 schema-valid with allowed choices; 6/6 positive input tokens; 0 provider
errors; 0 timeouts; runtime version and model context unchanged.
