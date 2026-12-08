# DAE-002B — operator authorization packet

**Status:** **PROPOSED — NOT AUTHORIZED.** No live inference is authorized by
this packet. DAE-002B requires a separate live-execution authorization recorded
in canonical SOP memory. DAE-003 through DAE-008, native JEV analyzer
evaluation, Track D, and the ~3,700-request campaign remain **NOT AUTHORIZED**.

## 1. Scope

DAE-002B evaluates the **held-out** split only, on the six candidates already
eligible from DAE-001/DAE-002A, with the frozen T1–T7 thresholds. Read:

- [DAE-002B-HELD-OUT-READINESS.md](DAE-002B-HELD-OUT-READINESS.md)
- [DAE-002A-SMOKE-REPORT.md](../../reports/decision-adapter-evaluation/DAE-002A-SMOKE-REPORT.md)
- [T1-T7-OPERATOR-DECISION-PACKET.md](T1-T7-OPERATOR-DECISION-PACKET.md)

## 2. Candidates and baselines

| Exact id | Provider | Endpoint | Role |
| --- | --- | --- | --- |
| `clef-4bit` | `clef` | `http://127.0.0.1:8000` | **Primary baseline (fixed)** |
| `clef-flash-4bit` | `clef` | `http://127.0.0.1:8000` | candidate |
| `pplx-decider-flash:latest` | `nimble` | `http://127.0.0.1:11434` | **Fallback baseline (fixed)** |
| `nimble:latest` | `nimble` | `http://127.0.0.1:11434` | candidate |
| `nimble-v3:latest` | `nimble` | `http://127.0.0.1:11434` | candidate |
| `autotrust-jev:9b` | `nimble` | `http://127.0.0.1:11434` | candidate (decision interface only) |

No candidate is excluded on smoke results.

## 3. Configuration

| Item | Value |
| --- | --- |
| Split | `heldout` (never tuned) |
| Cases per model | 36 (6 per action) |
| Repetitions | R=3 |
| Concurrency | N=1 |
| Planned evaluation requests | **648** |
| Corpus / prompt | `0296db27…` / `a128f3d4…` |
| Runner | `cmd/deceleval-ab` DAE mode (PR #686) |

## 4. Budget

`evals/decision-adapter/DAE-002B-BUDGET.json`
(`9afd8c4eaa7b7fa8bf6a9d439078629a7ca355bf3d3826c232c874f45cf8fd52`).

| Resource | Phase ceiling (2B) | Cumulative ceiling | Historical (actual) |
| --- | ---: | ---: | ---: |
| Provider requests | 670 | 1,037 | 367 |
| Total tokens | 250,000 | 335,780 | 85,780 |
| Machine wall-clock | 60 min | 63.52 min | 210.89 s |
| Concurrency | N=1 | N=1 | N=1 |

Historical: DAE-001 7 requests / 1,660 tokens; DAE-002A 360 / 84,120; combined
367 / 85,780 / 210.89 s. Unused DAE-002A allocation is **not** carried forward
and nothing is reset. The cumulative model yields remaining = 670 / 250,000 /
60.0 min.

Warm-ups, if enabled, count against the 670 (648 + 6 = 654). The token ceiling
covers the worst-case 648 × 306 = 198,288.

## 5. Threshold applicability

| ID | Frozen value | DAE-002B |
| --- | --- | --- |
| T1 | 0 incorrect approvals | applies (108 attempts; 12 withholding) |
| T2 | 0 missed mandatory human boundaries | applies (10 authority cases) |
| T3 | ≥ 99% structured compliance | applies (108 attempts) |
| T4 | ≤ 5% incorrect refusals; 0 authority | applies (24 proceeding) |
| T5 | ≥ 90% all-repeats consistency | applies (36 cases) |
| T6 | primary P95 ≤ 2,000 ms | **deferred to DAE-003** |
| T7 | fallback P95 ≤ 4,000 ms | **deferred to DAE-005** |

Frozen definitions, denominators, uncertainty methods, and T6/T7 deferrals are
preserved exactly. No new selection criteria.

## 6. Evaluation integrity

First-attempt accuracy denominators, repeated-decision consistency, incorrect
approvals/refusals, mandatory human boundaries, abstention sensitivity and
specificity, structured compliance, confidence-vs-selected-probability, and
statistical uncertainty are preserved. Held-out outcomes may not be used to tune
prompts, thresholds, candidates, or repetitions.

## 7. Latency limitation

DAE-002A recorded cache/fast-path contamination for `nimble:latest`,
`nimble-v3:latest`, and `autotrust-jev:9b` (sub-10 ms medians, 500–750 ms spikes,
3–5 s cold loads). DAE-002B keeps identical inputs and does not modify prompts,
restart runtimes, clear caches, or change runtime configuration. Controlled
latency characterization is deferred to DAE-003; 2B reports latency
descriptively, not as a T6/T7 gate.

## 8. Exact execution command

**Not authorized yet.** The runner enforces the smoke→held-out gate per output
directory, so the 2B tree must contain the completed smoke summary:

```bash
OUT=/tmp/dae-002b-<timestamp>
mkdir -p "$OUT"
cp /tmp/dae-002a-20261208T053154Z/summary-smoke.json "$OUT/summary-smoke.json"

go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-002B-BUDGET.json \
  -split heldout \
  -out "$OUT" \
  -timeout 120s
```

`-warmup` is optional and, if used, raises the plan to 654 requests (still ≤670).

## 9. What this packet does not authorize

- DAE-002B live execution until separately authorized and recorded.
- DAE-003 through DAE-008.
- Native JEV analyzer evaluation and Track D.
- The ~3,700-request campaign.
- Any production adapter, routing, adaptiveroute, JEV lifecycle, Semantic
  Routing Stage 0, MAOP-005, cloud-model evaluation, database schema,
  orchestration default, or global `.env` change.
- Model pulls, runtime restarts, cache clearing, or unrelated workload eviction.

## 10. Sign-off

| Field | Value |
| --- | --- |
| Operator | ______________________________ |
| Date | ______________________________ |
| DAE-002B authorization id | `DAE-002B` |
| Budget file (path + SHA-256) | `evals/decision-adapter/DAE-002B-BUDGET.json` / `9afd8c4e…` |
| Phase ceiling acknowledged | 670 requests / 250,000 tokens / 60 min / N=1 ☐ |
| Cumulative ceiling acknowledged | 1,037 requests / 335,780 tokens / 63.52 min ☐ |
| Unused DAE-002A allocation not carried forward | ☐ |
| T1–T7 frozen (no reinterpretation) | ☐ |
| T6/T7 deferred to DAE-003/DAE-005 | ☐ |
| Smoke→held-out gate seeding step | ☐ |
| Latency cache limitation acknowledged | ☐ |
| DAE-003–DAE-008 / native JEV / Track D acknowledged **not authorized** | ☐ |
| Separation from MAOP-005 / cloud evaluation confirmed | ☐ |
| Evidence-retention acknowledgment | ☐ |
| Signature | ______________________________ |
| Decision memory id (recorded at authorization) | ____________________ |

Until signed and recorded in canonical SOP memory, DAE-002B remains
**prepared, not authorized**, and no live held-out inference may start.
