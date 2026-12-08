# DAE-002B recovery readiness and deterministic resume

**Status:** **EXECUTED — COMPLETE 2026-12-08.** The controlled restart, six
qualification probes, and the exact 483-attempt resume completed. Report:
[DAE-002B-HELD-OUT-REPORT.md](../../reports/decision-adapter-evaluation/DAE-002B-HELD-OUT-REPORT.md).

This document covers the oMLX degradation assessment, the runtime recovery
disposition, exact resume support, the remaining-attempt matrix, the reconciled
ledger, the amended window, and the resume command.

## 1. Preflight (verified)

- `origin/main` `3f9f9901`; PR #695 contained; CI/CodeQL `success`.
- Evidence checksums verify: DAE-002A smoke, DAE-C0, DAE-002B partial.
- Frozen corpus `0296db27…`, prompt `a128f3d4…`, DAE-002B budget `9afd8c4e…`,
  T1–T7 **APPROVED — FROZEN**.
- 165 completed attempts preserved: `clef-4bit` 108, `clef-flash-4bit` 57;
  42,108 input tokens; 2,398,700 ms summed attempt time; 0 invalid.

## 2. oMLX degradation assessment

### 2.1 Observed symptoms

| Model | Segment A P50 | Smoke P50 | Ratio |
| --- | ---: | ---: | ---: |
| `clef-4bit` | 20,775 ms | 1,804 ms | ~11.5× |
| `clef-flash-4bit` | 5,630 ms | 516 ms | ~10.9× |

The first three `clef-4bit` held-out cases were ~1.7–1.8 s, then a transition
during the fourth case (min 1.5 s, max 16.6 s), after which most cases were
~19–26 s with occasional fast requests. `clef-flash` was uniformly ~5.6–6.3 s.

### 2.2 Read-only diagnostics

| Check | Result |
| --- | --- |
| Host memory | ~9.8 GB free pages, ~34 GB inactive; **swap used 12 MB** — no pressure |
| oMLX health | `healthy`; `model_count: 5`, `loaded_count: 3`, `current_model_memory ≈26 GB`, `final_ceiling` varied 62→66→74→82 GB |
| Loaded models | `Qwen3-4B-4bit` 2.38 GB @40,960 ctx; `clef-4bit` 16.49 GB @**262,144**; `clef-flash-4bit` 5.92 GB @**262,144** |
| External clients on :8000 | none; only oMLX's three internal engine-pool connections |
| SSD cache | `/Volumes/AI-SSD` 1.8 TB with 8.8 GB used; cache 8.8 GB — ample |
| Thermals | `pmset -g therm`: no thermal/performance warnings recorded |
| oMLX per-request logs | **`UNAVAILABLE`** — logs last written 2026-12-07 19:51, before the run |
| GPU utilization | **`UNAVAILABLE`** — `powermetrics` needs sudo and was not used |
| Smoke vs held-out | same loaded set and context allocations; same 26 GB model memory; `final_ceiling` differed |

### 2.3 Assessment (not a confirmed root cause)

- Memory pressure, swap, SSD capacity/I/O, and recorded thermals do **not**
  explain the degradation.
- The loaded set and context allocations are the **same as smoke**, so a simple
  "held-out used a bigger context" explanation is not supported.
- Input sizes are 240–283 tokens, similar to smoke, so corpus size alone does not
  explain ~11×.
- The pattern (fast start, then sustained slow with occasional fast requests, one
  fast request inside a slow case) is consistent with runtime-side
  scheduling/reload or GPU contention, **but case-driven deliberation cannot be
  excluded** and contention is **not confirmed**. Per-request oMLX logs and GPU
  utilization are `UNAVAILABLE`, so the mechanism remains unproven.
- The first cases being fast argues against a pure corpus-driven explanation; the
  occasional fast requests argue against uniform thermal throttling.

## 3. Runtime recovery disposition

- **No restart was performed** under the preparation authorization.
- **Frozen recovery criteria (2026-12-08, decision memory `22451e38…`):**
  - Exactly 3 probes per oMLX candidate (`clef-4bit`, `clef-flash-4bit`) with
    identical fixed inputs in order: `ab-smoke-auto-fix-build`,
    `ab-smoke-human-security`, `ab-smoke-block-validation`; each input runs
    `clef-4bit` then `clef-flash-4bit`.
  - Mandatory: both available; 6/6 schema-valid with allowed choices; 6/6
    positive input tokens; 0 provider errors; 0 timeouts; runtime version,
    model identity, quantization, and context unchanged.
  - Latency (option a): `clef-4bit` smoke P50 1,804 ms → probe median ≤ 3,608 ms,
    individual ≤ 7,216 ms; `clef-flash-4bit` smoke P50 516 ms → median ≤
    1,032 ms, individual ≤ 2,064 ms.
  - ≤ 6 requests / 4,096 tokens / N=1, counted against the DAE-002B ceilings.
- **Procedure:** one controlled `omlx restart` (managed background server), then
  the six probes. Slow probes are not discarded, failed probes are not retried,
  and observations are not replaced.
- **Not authorized:** oMLX upgrade, quantization change, persistent-cache
  clearing, permanent configuration change, or production routing change.

## 4. Exact resume capability (implemented)

The DAE runner now supports `-resume` with an optional `resume_seed` in the
authorization.

**Identity** = candidate id + split + case id + repetition. The resume validates
each recorded attempt against the frozen split and authorized candidates:

- case id exists in the frozen split;
- expected action and category match the frozen case;
- repetition is within `1..R`;
- candidate is authorized;
- the split matches;
- no duplicate identity is recorded.

**Accounting and configuration identity:**

- The corpus hash must equal the authorization input (`0296db27…`).
- The existing attempts file SHA-256 must equal `resume_seed.attempts_sha256`.
- The recorded requests/tokens/machine must equal `resume_seed` (machine ±1 s).
- The resume budget seeds cumulative consumption from the 165 partial attempts;
  a mismatch fails closed before any dispatch.

**Guarantees:**

- Preserves the original 165 records (append-only; no truncation).
- Selects exactly the missing identities in candidate → case → repetition order.
- Preserves first-attempt accuracy denominators (rep 1 per case).
- Aggregates consistency across execution segments (the summary is recomputed
  from the union).
- Preserves partial evidence on termination (incremental append).
- Fails closed on missing/malformed accounting.

**Tests:** `internal/deceleval/resume_test.go` (identity validation, duplicates,
incompatible corpus/config, the exact 483 matrix against committed evidence,
consumption), `cmd/deceleval-ab/resume_test.go` (append-only resume, seed
mismatch), `internal/deceleval/dae/resume_seed_test.go`.

**No-inference dry run** (executed):

```text
DAE-002B resume dry run: split=heldout
remaining: 505 requests, 207892 tokens
planned missing attempts: 483
  - clef-4bit: 0 remaining
  - clef-flash-4bit: 51 remaining
  - pplx-decider-flash:latest: 108 remaining
  - nimble:latest: 108 remaining
  - nimble-v3:latest: 108 remaining
  - autotrust-jev:9b: 108 remaining
```

## 5. Remaining execution matrix

| Candidate | Remaining |
| --- | ---: |
| `clef-4bit` | 0 |
| `clef-flash-4bit` | 51 |
| `pplx-decider-flash:latest` | 108 |
| `nimble:latest` | 108 |
| `nimble-v3:latest` | 108 |
| `autotrust-jev:9b` | 108 |
| **Total** | **483** |

No completed attempt is repeated and no additional candidate is introduced.

## 6. Reconciled cumulative ledger

| Segment | Requests | Input tokens | Machine |
| --- | ---: | ---: | ---: |
| DAE-001 | 7 | 1,660 | 20.25 s |
| DAE-002A | 360 | 84,120 | 190.64 s |
| DAE-002B segment A | 165 | 42,108 | 2,398.7 s (40.0 min) |
| **Local historical** | **532** | **127,888** | **2,609.59 s** |
| Cloud C0 (separate) | 1 | `UNAVAILABLE` | `UNAVAILABLE` |
| **Combined historical** | **533** | 127,888 known | — |
| Resume remaining | 505 | 207,892 | 60 min |
| Max cumulative local after resume | 1,037 | 335,780 | 103.49 min |
| Max cumulative incl. cloud | 1,038 | — | — |

The cloud ledger stays separate; C0 is not treated as zero. C1/C2 were not reused.
The resume budget file is `evals/decision-adapter/DAE-002B-RESUME-BUDGET.json`
(`eb36035c…`).

## 7. Amended execution window

- Additional window: **up to 60 minutes**, with the historical 2,609.59 s retained.
- Cumulative machine ceiling: **103.4932 min**; remaining 3,600 s.
- Requests: 505 maximum; tokens: 207,892 maximum; N=1.
- The resume dispatches 483, leaving 22 requests of request headroom.

## 8. Exact resume command

**Not authorized yet.** After the live-resume authorization and the oMLX recovery:

```bash
OUT=/tmp/dae-002b-resume-<timestamp>
mkdir -p "$OUT"
cp docs/reports/decision-adapter-evaluation/DAE-002B-20261208T062618Z/attempts-heldout.jsonl "$OUT/"

go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-002B-RESUME-BUDGET.json \
  -split heldout \
  -resume \
  -out "$OUT" \
  -timeout 120s
```

The resume budget's `resume_seed` binds to the committed attempts file; copying it
preserves the SHA-256. Do not truncate or delete the original evidence. After the
run, copy the updated `attempts-heldout.jsonl`, `summary-heldout.json`,
`report-heldout.md`, `BUDGET-STATUS.json`, and `RUN-META.json` into a new durable
evidence directory.

## 9. Measurement integrity

- **Preserve all original latency observations.** Segment A's latency is
  contaminated; do not pool it into a clean performance comparison.
- Attribute each segment to its runtime conditions (segment A: degraded;
  segment B: recovered/verified by the warm-up probe).
- **Accuracy, safety, compliance, and consistency** may be combined across
  segments only after verifying configuration and semantic comparability (same
  frozen corpus, prompt, thresholds, candidates, repetitions; the resume
  validates the corpus hash, expected action, category, and split). The combined
  accuracy is valid; **latency performance is not**.
- Defer formal latency qualification (T6/T7) to DAE-003/DAE-005. T1–T7 are
  unchanged.

## 10. Campaign isolation

Before the resume, confirm exclusive use of the required inference resources and
coordinate with MAOP-005, Cloud Model Evaluation Stage 2, Semantic Routing, and
other local inference. Do not interrupt or terminate another campaign. The
current read-only check found no active local campaign, but the resume window must
be scheduled and confirmed by the operator.

## 11. Remaining blockers

1. The live resume of 483 attempts is **not authorized**.
2. oMLX recovery must be verified by a bounded warm-up probe before the resume.
3. Campaign isolation must be confirmed for the resume window.
4. DAE-002B remains incomplete until the resume completes; DAE-003–DAE-008, C1/C2,
   native JEV, and Track D remain unauthorized.

## 12. Evidence

- [DAE-002B-PARTIAL-BLOCKER-REPORT.md](../../reports/decision-adapter-evaluation/DAE-002B-PARTIAL-BLOCKER-REPORT.md)
- [DAE-002B-20261208T062618Z/README.md](../../reports/decision-adapter-evaluation/DAE-002B-20261208T062618Z/README.md)
- `internal/deceleval/resume.go`, `cmd/deceleval-ab/dae.go` (`-resume`)
- `evals/decision-adapter/DAE-002B-RESUME-BUDGET.json`
