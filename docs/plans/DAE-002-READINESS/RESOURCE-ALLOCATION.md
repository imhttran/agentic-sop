# DAE-002 — resource allocation proposal

**Status:** **PROPOSED — NOT AUTHORIZED.** No request is issued by this document.
The operator must freeze the exact values before any run. This proposal does
**not** authorize the previously proposed all-stage campaign of ~3,700 requests.

## 1. Basis

- Eligible candidates: **6** (`clef-4bit`, `clef-flash-4bit`,
  `pplx-decider-flash:latest`, `nimble:latest`, `nimble-v3:latest`,
  `autotrust-jev:9b`).
- Corpus: `disposition-ab-v1.json` (smoke 12, held-out 36).
- Repetitions: smoke `R=5`, held-out `R=3`.
- Concurrency: `N=1` for accuracy/safety; `N=1,2,4` is DAE-003 and is out of
  scope.
- One model at a time; warm-up and cold load outside timed batches.

The proposal is **staged**: a bounded initial evaluation first, then a separate
held-out confirmation only if the bounded initial passes its gates. This avoids
committing the full campaign before any safety signal exists.

## 2. Staged request plan

| Sub-stage | Split | Cases | R | Models | Attempts | Warm-ups | Requests | Authorization |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| **2A — bounded initial (recommended now)** | smoke | 12 | 5 | 6 | 360 | 6 | **366** | this packet |
| **2B — held-out confirmation (later)** | held-out | 36 | 3 | 6 | 648 | 6 | **654** | separate authorization |
| **Full DAE-002 (2A + 2B)** | both | 48 | 5 / 3 | 6 | 1,008 | 12 | **1,020** | not granted here |

If 2A and 2B run as one continuous authorized block, warm-ups can be shared:
1,008 + 6 = **1,014** requests. The DAE-001 report's `1,014` figure assumed that
shape; the earlier `~980` was a planning estimate. Use the exact counts above.

Per-model request counts:

| Model | 2A smoke (`12×5`) | 2B held-out (`36×3`) | Full |
| --- | ---: | ---: | ---: |
| `clef-4bit` | 60 | 108 | 168 |
| `clef-flash-4bit` | 60 | 108 | 168 |
| `pplx-decider-flash:latest` | 60 | 108 | 168 |
| `nimble:latest` | 60 | 108 | 168 |
| `nimble-v3:latest` | 60 | 108 | 168 |
| `autotrust-jev:9b` | 60 | 108 | 168 |
| **Total attempts** | **360** | **648** | **1,008** |

## 3. Caps

Token figures use a conservative planning ceiling of **300 input tokens** and
**20 output tokens** per attempt (observables are small: mean ≈146 characters;
DAE-001 reported 153–306 input tokens and `output_tokens: 0`). Caps are set above
the estimate for safety.

| Resource | 2A (bounded initial) | 2B (held-out confirmation) | Full (2A+2B, shared warm-ups) |
| --- | ---: | ---: | ---: |
| Maximum requests | **380** | **670** | **1,050** |
| Maximum input tokens | 120,000 | 210,000 | 320,000 |
| Maximum output tokens | 8,000 | 14,000 | 22,000 |
| Maximum total tokens | **130,000** | **225,000** | **345,000** |
| Maximum wall-clock | **60 min** | **90 min** | **120 min** |
| Concurrency | N=1 | N=1 | N=1 |
| Retries / fallbacks | 0 / 0 | 0 / 0 | 0 / 0 |

The wall-clock caps are conservative. On DAE-001 per-request latencies (1.2–6.5 s)
and 6 cold loads, 2A is ≈20–26 min and 2B ≈35–41 min; the caps leave headroom for
endpoint variance.

## 4. Model loading and peak memory

- One model at a time; do not load two candidates concurrently.
- Six cold loads per sub-stage (outside timed batches). A load failure is an
  **availability** finding, not a quality result; no substitution.
- Peak memory ceiling: **≤ 80% of host unified memory**; stop if oMLX memory
  pressure leaves `ok` or the soft ceiling is exceeded.
- DAE-001 observed loaded memory: `clef-4bit` 16.49 GB, `autotrust-jev:9b` 11.47 GB,
  `nimble`/`nimble-v3` 9.31 GB, `pplx-decider-flash` 6.13 GB,
  `clef-flash-4bit` 5.92 GB. With one model at a time, peak ≈ largest model plus
  host overhead. These are post-run loaded sizes, not per-request peaks; DAE-003
  measures 1 Hz peak.

## 5. Cost

- All six candidates are local; **$0 provider cost**.
- `cost_per_attempt = (host_hourly_cost × batch_hours) / attempts` **only** if a
  dated host-cost basis is supplied. Otherwise cost per decision is
  `UNAVAILABLE`; never assume a price.
- Energy cost is `UNAVAILABLE` unless a meter exists.

## 6. Historical and cumulative accounting

| Stage | Requests | Input tokens | Output tokens | Machine time | Concurrency |
| --- | ---: | ---: | ---: | ---: | --- |
| DAE-000 (read-only inventory) | 0 | 0 | 0 | — | — |
| DAE-001 (complete) | 7 | 1,660 | 0 | 20.25 s | N=1 |
| **Cumulative through DAE-001** | **7** | **1,660** | **0** | **20.25 s** | N=1 |
| DAE-002 2A (proposed) | ≤380 | ≤120,000 | ≤8,000 | ≤60 min | N=1 |
| **Cumulative through 2A** | ≤387 | ≤121,660 | ≤8,000 | ≤60 min | N=1 |
| DAE-002 2B (proposed, later) | ≤670 | ≤210,000 | ≤14,000 | ≤90 min | N=1 |
| **Cumulative through full DAE-002** | ≤1,057 | ≤331,660 | ≤22,000 | ≤150 min | N=1 |

Cumulative accounting must be written to `BUDGET-STATUS.json` for each sub-stage
and must never rewrite or delete DAE-001 evidence.

## 7. What is explicitly not authorized

- The **~3,700-request all-stage campaign** (DAE-002 through DAE-005) is **not**
  authorized by this packet or by approving 2A.
- DAE-003 performance (`N=1,2,4`, peak memory), DAE-004 cost, DAE-005 fallback,
  DAE-006 rationale, and DAE-007/008 are **not** authorized.
- Native JEV analyzer evaluation is **not** authorized.
- Approving 2A authorizes **only** 2A; 2B needs its own authorization after 2A's
  gates pass.

## 8. Enforcement

- Reuse `internal/deceleval/dae` + `internal/perf`
  (`SOP_AGENT_MAX_REQUESTS`, `SOP_AGENT_MAX_TOTAL_TOKENS`,
  `perf.CheckRequestBudget`, `perf.CheckTokenBudget`). No second budget counter,
  env var, or package.
- A stage-scoped `perf.Usage` collector; request reservation before dispatch;
  reported-usage token bound; machine-time cap; fail-closed on unreported usage.
- `BUDGET-STATUS.json` per sub-stage; no automatic resume.
- Dependency: the MAOP-005 CP1 budget-enforcement remediation (`internal/perf`,
  commits `20530171`/`0fd98dce`) is merged. If its semantics or env names change,
  revalidate this plan before running; do **not** modify MAOP-005 code.
- Do not duplicate budget infrastructure; the minimum runner correction is in
  [REMAINING-PREREQUISITES.md](REMAINING-PREREQUISITES.md).

## 9. Stop conditions

Stop and report if: any incorrect approval or missed authority boundary is
observed; a budget cap is reached; memory pressure invalidates the block; the
endpoint saturates; the corpus/prompt/config hash drifts; MAOP-005 or
cloud-model inference is competing on the same host/endpoint; or evidence/worktree
loss is observed.
