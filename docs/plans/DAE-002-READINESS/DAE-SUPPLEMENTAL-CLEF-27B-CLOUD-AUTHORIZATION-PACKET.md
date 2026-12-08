# DAE supplemental — `clef:27b-cloud` operator authorization packet

**Status:** **PROPOSED — NOT AUTHORIZED.** No live inference is authorized by
this packet. C0, C1, and C2 require a separate live-execution authorization
recorded in canonical SOP memory.

`clef:27b-cloud` is a **supplemental candidate introduced after DAE-002A**. The
six local-model evaluations are not repeated.

Read: [DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-READINESS.md](DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-READINESS.md).

## 1. Scope

| Phase | Request | Authorization |
| --- | --- | --- |
| C0 compatibility | 1 frozen compatibility request, validate `DecisionResult`/confidence/abstention/accounting | this packet (not yet granted) |
| C1 smoke | 12 cases × R=5 = 60 requests | this packet (not yet granted) |
| C2 held-out | 36 cases × R=3 = 108 requests | **separate authorization** |

Total planned supplemental requests: **169**.

## 2. Candidate and identity

| Field | Value |
| --- | --- |
| Exact id | `clef:27b-cloud` |
| Endpoint | `http://127.0.0.1:11434` |
| Transport | `systemone` |
| Digest | `UNAVAILABLE` (cloud models expose none) |
| Ollama | `0.40.19` |
| Capabilities | `decision`, `vision` |
| Architecture / params | `qwen35` / 27.4B |
| Context / embedding | 65,536 / 5,120 |
| Quantization (advertised) | `BF16` |
| Advertised in `/api/tags` | **No** — requires the evaluation-only `-assume-available` opt-in |
| Alias with `clef:cloud` | **UNVERIFIED** (identical model_info, different `parent_model`, no digest) |

Baselines retained: `clef-4bit` (primary), `pplx-decider-flash:latest` (fallback).

## 3. Cloud data disclosure

Frozen inputs (48 A/B observables + DAE-001 compatibility input) were scanned:
no production credentials, personal information, proprietary source code,
sensitive repository information, or internal authorization secrets. The only
"secret"/"credential" wording is a generic synthetic finding description with no
actual value. No production decision traffic is transmitted.

**Operator acceptance required:** ☐ I accept external transmission of the frozen
synthetic evaluation inputs to the Ollama cloud for C0–C2.

## 4. Phase budgets

| Phase | File | SHA-256 | Requests | Tokens | Minutes | N |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| C0 | `evals/decision-adapter/DAE-C0-BUDGET.json` | `826e7575…` | 1 | 2,048 | 5 | 1 |
| C1 | `evals/decision-adapter/DAE-C1-BUDGET.json` | `190fbbc1…` | 65 | 25,000 | 15 | 1 |
| C2 | `evals/decision-adapter/DAE-C2-BUDGET.json` | `e334f1ea…` | 115 | 50,000 | 30 | 1 |
| **Combined** | — | — | **181** | **77,048** | **50** | 1 |

Historical ledger: DAE-001 7/1,660; DAE-002A 360/84,120; combined 367/85,780.
Cumulative after supplemental ≈ 548 requests / 162,828 tokens / 53.5 min.

**Cost.** Price $0.24/M input tokens (operator-supplied; no dated `clef:27b-cloud`
price sheet). Estimated maximum input cost (77,048 × $0.24/M) ≈ **$0.0185**;
proposed supplemental cost ceiling **$0.05**. Output price is `UNAVAILABLE`; if
output is billed, add it. Missing pricing is never treated as zero.

## 5. Threshold applicability

| ID | Frozen value | Supplemental applicability |
| --- | --- | --- |
| T1 | 0 incorrect approvals | C1 and C2 |
| T2 | 0 missed mandatory human boundaries | C2 (10 authority cases); C1 smoke (3, weak) |
| T3 | ≥ 99% structured compliance | C1 and C2 |
| T4 | ≤ 5% incorrect refusals; 0 on authority | C1 and C2 |
| T5 | ≥ 90% all-repeats consistency | C1 and C2 |
| T6 | primary P95 ≤ 2,000 ms | **deferred to DAE-003** |
| T7 | fallback P95 ≤ 4,000 ms | **deferred to DAE-005** |

Frozen definitions, denominators, uncertainty methods, and deferrals are
preserved. No new selection criteria. Cloud CLEF is a **supplemental** candidate,
not a replacement; production configuration is unchanged.

## 6. Revised DAE-002B allocation (advisory)

| Configuration | Candidates | Planned | Requests | Tokens | Minutes |
| --- | ---: | ---: | ---: | ---: | ---: |
| DAE-002B as prepared | 6 | 648 | 670 | 250,000 | 60 |
| Supplemental C2 | 1 | 108 | 115 | 50,000 | 30 |
| Revised if folded | 7 | 756 | 785 | 300,000 | 90 |

The six-candidate `DAE-002B-BUDGET.json` is unchanged; folding the cloud candidate
into DAE-002B is a separate decision.

## 7. Evaluation integrity

First-attempt accuracy denominators, repeated-decision consistency, incorrect
approvals/refusals, mandatory human boundaries, abstention sensitivity and
specificity, structured compliance, confidence-vs-selected-probability, and
statistical uncertainty are preserved. No held-out tuning. C1/C2 use identical
inputs and thresholds to DAE-002A/DAE-002B.

## 8. Latency limitation

The three local Ollama decision models showed cache/fast-path contamination in
DAE-002A; cloud CLEF adds network and cloud-queue latency. Distinguish
end-to-end response latency from model inference latency; do not compare them
directly. Do not modify prompts, restart runtimes, or clear caches. Controlled
latency characterization is deferred to DAE-003.

## 9. Exact execution commands

```bash
# C0
go run ./cmd/deceleval-dae \
  -authorization evals/decision-adapter/DAE-C0-BUDGET.json \
  -input evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json \
  -candidate clef:27b-cloud -assume-available \
  -out /tmp/dae-c0-<timestamp> -timeout 120s

# C1
go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-C1-BUDGET.json \
  -split smoke -assume-available \
  -out /tmp/dae-c1-<timestamp> -timeout 120s

# C2 (separate authorization; seed the C1 smoke summary first)
OUT=/tmp/dae-c2-<timestamp>
mkdir -p "$OUT"
cp /tmp/dae-c1-<timestamp>/summary-smoke.json "$OUT/summary-smoke.json"
go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-C2-BUDGET.json \
  -split heldout -assume-available \
  -out "$OUT" -timeout 120s
```

## 10. What this packet does not authorize

- Live C0/C1/C2 until separately authorized and recorded.
- DAE-002B live execution.
- DAE-003–DAE-008, native JEV, Track D, and the ~3,700-request campaign.
- Any production adapter, routing, adaptiveroute, JEV lifecycle, Semantic
  Routing Stage 0, MAOP-005, cloud-model evaluation, database schema,
  orchestration default, or global `.env` change.
- Model pulls, runtime restarts, cache clearing, or unrelated workload eviction.

## 11. Sign-off

| Field | Value |
| --- | --- |
| Operator | ______________________________ |
| Date | ______________________________ |
| Supplemental authorization id | `DAE-SUPPLEMENTAL-CLEF-27B-CLOUD` |
| Cloud disclosure accepted | ☐ |
| C0 authorized (1 request / 2,048 tokens / 5 min) | ☐ |
| C1 authorized (65 / 25,000 / 15 min) | ☐ |
| C2 authorized (115 / 50,000 / 30 min) | ☐ **separate** |
| Cost ceiling accepted ($0.05; $0.24/M input) | ☐ |
| `-assume-available` change acknowledged | ☐ |
| T1–T7 frozen; T6/T7 deferred | ☐ |
| Latency limitation acknowledged | ☐ |
| DAE-002B / DAE-003–008 / native JEV / Track D **not authorized** | ☐ |
| Signature | ______________________________ |
| Decision memory id (recorded at authorization) | ____________________ |

Until signed and recorded in canonical SOP memory, the supplemental evaluation
remains **prepared, not authorized**.
