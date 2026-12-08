# Stage budgets, tokens, time, and cost

Status: **ceilings and estimates, not measurements.** Budgets are frozen at Stage 1
authorization. No value here is a measured result.

## 1. Per-execution ceilings

Every workload inherits one envelope. These are hard ceilings enforced by the harness
(§4 of [HARNESS.md](HARNESS.md)).

| Dimension         | Requests | Input tokens | Output tokens | Wall clock |
| ----------------- | -------- | ------------ | ------------- | ---------- |
| D1 Implementation | 8        | 100,000      | 25,000        | 20 min     |
| D2 Understanding  | 4        | 80,000       | 8,000         | 10 min     |
| D3 Review         | 3        | 60,000       | 10,000        | 10 min     |
| D4 Instruction    | 3        | 50,000       | 8,000         | 10 min     |
| D5 Tool           | 6        | 60,000       | 12,000        | 12 min     |
| D6 Planning       | 3        | 60,000       | 12,000        | 12 min     |
| D7 Assessment     | 2        | 60,000       | 8,000         | 8 min      |

The context ceiling (≤ 80k) fits every model, including
`gpt-oss:120b-cloud` (131,072) and `nemotron-3-super:cloud` (262,144).

## 2. Stage composition and totals

### Stage 1 — smoke (3 workloads)

`SMK-IMP-01` (D1), `SMK-REV-01` (D3), `SMK-TOOL-01` (D5).

| Per model        | Requests | Input  | Output | Time   |
| ---------------- | -------- | ------ | ------ | ------ |
| 3 workloads      | 17       | 220k   | 47k    | 42 min |
| × 7 models (max) | 119      | 1.540M | 0.329M | 4.9 h  |

### Stage 2 — screening (14 workloads, 2 per dimension)

| Per model        | Requests | Input  | Output | Time    |
| ---------------- | -------- | ------ | ------ | ------- |
| 14 workloads     | 58       | 940k   | 166k   | 164 min |
| × 7 models (max) | 406      | 6.580M | 1.162M | 19.1 h  |

Only models that survive Stage 1 run; 7 is the ceiling.

### Stage 3 — held-out (12 workloads × 3 reps)

Composition: 4 × D1, 2 × D2, 2 × D3, 1 × D4, 1 × D5, 1 × D6, 1 × D7.

| Per finalist per rep  | Requests | Input  | Output | Time    |
| --------------------- | -------- | ------ | ------ | ------- |
| 12 workloads          | 60       | 910k   | 176k   | 162 min |
| Per finalist × 3 reps | 180      | 2.730M | 0.528M | 486 min |
| × 3 finalists (max)   | 540      | 8.190M | 1.584M | 24.3 h  |

Request arithmetic: one of each dimension is `8+4+3+3+6+3+2 = 29`. Stage 1 is
`8+3+6 = 17`. Stage 2 (two per dimension) is `2×29 = 58`. Stage 3 is
`4×8 + 2×4 + 2×3 + 3 + 6 + 3 + 2 = 60` per repetition.

### Grand total (ceiling)

| Stage     | Executions | Requests  | Input       | Output     | Serial time |
| --------- | ---------- | --------- | ----------- | ---------- | ----------- |
| 1         | 21         | 119       | 1.540M      | 0.329M     | 4.9 h       |
| 2         | 98         | 406       | 6.580M      | 1.162M     | 19.1 h      |
| 3         | 108        | 540       | 8.190M      | 1.584M     | 24.3 h      |
| **Total** | **227**    | **1,065** | **16.310M** | **3.075M** | **48.3 h**  |

Stage 3 rows are **three finalists × three repetitions**, i.e. the three-finalist
ceiling. The per-finalist figure is `910k` input / `176k` output per repetition; the
`2.730M` / `0.528M` row is per finalist across three repetitions; the `8.190M` /
`1.584M` row (and the Stage 3 line above) is three finalists. If fewer than three
finalists advance, Stage 3 cost and token use fall proportionally.

## 3. Monetary budget

Prices are per million tokens, operator-supplied. Currency is assumed USD and must be
confirmed (§5).

### Per-model Stage 1 + Stage 2 ceiling

| Model                       | Stage 1     | Stage 2     | Subtotal    |
| --------------------------- | ----------- | ----------- | ----------- |
| `beam:cloud`                | $0.0463     | $0.1839     | $0.2302     |
| `deepseek-v4-pro:cloud`     | $0.4765     | $1.8982     | $2.3747     |
| `glm-5.3-flash:cloud`       | $0.0565     | $0.2240     | $0.2805     |
| `inkling-2-small:cloud`     | $0.1130     | $0.4480     | $0.5610     |
| `nemotron-3-super:cloud`    | $0.0315     | $0.1137     | $0.1452     |
| `deepseek-v4.1-flash:cloud` | $0.1224     | $0.4812     | $0.6036     |
| `gpt-oss:120b-cloud`        | $0.0612     | $0.2406     | $0.3018     |
| **All seven**               | **$0.9074** | **$3.5896** | **$4.4970** |

Scope of this table: **Stage 1 and Stage 2 only.** It intentionally excludes Stage 3,
whose cost depends on which finalists are selected (next table). The `All seven` row
is the column sum — `$0.9074` (Stage 1) + `$3.5896` (Stage 2) = `$4.4970` — and
reconciles with the stage totals in §2 and the grand-total envelope below. Stage 3 is
added separately, not included here.

### Stage 3 cost envelope (per finalist, 3 reps)

| If the finalist is                       | Cost    |
| ---------------------------------------- | ------- |
| `nemotron-3-super:cloud` (cheapest)      | $0.3578 |
| `beam:cloud`                             | $0.5525 |
| `glm-5.3-flash:cloud`                    | $0.6735 |
| `gpt-oss:120b-cloud`                     | $0.7263 |
| `inkling-2-small:cloud`                  | $1.3470 |
| `deepseek-v4.1-flash:cloud`              | $1.4526 |
| `deepseek-v4-pro:cloud` (most expensive) | $5.6945 |

Three finalists: **$1.073 (all cheapest) to $17.083 (all most expensive)**.

### Grand total envelope

| Scenario                  | Total                                   |
| ------------------------- | --------------------------------------- |
| Lowest plausible          | $0.907 + $3.590 + $1.073 = **$5.570**   |
| Highest plausible         | $0.907 + $3.590 + $17.083 = **$21.580** |
| +25% operational headroom | **$6.96 – $26.98**                      |

**Authorization cap: $30 USD**, list price, no cache discount assumed. The unrounded
25% envelope is `$26.98`; each per-stage cap in
[AUTHORIZATION-PACKET.md](AUTHORIZATION-PACKET.md) is rounded **up** to the nearest
`$0.10` (`$1.20 + $4.50 + $21.40 = $27.10`). The `$0.12` difference is rounding, not a
missing cost. `$27.10` is the binding per-stage total and is inside the $30 program
cap. If a selected finalist is `deepseek-v4-pro:cloud`, the cap is re-confirmed before
Stage 3.

Cached-input discounts are applied only when cached tokens are actually reported. The
budget therefore assumes the worst case (all input uncached).

## 4. Formulas

```text
cost_execution = in/1e6*p_in + cached_in/1e6*p_cached + out/1e6*p_out
cost_workload  = sum(cost_execution) / attempted_executions
cost_success   = sum(cost_execution) / accepted_executions
```

- `cached_in = 0` and `cache_applied = false` when the provider reports no cached
  tokens.
- `cost_success` is **undefined** when `accepted_executions = 0`; it is reported as
  `∞`/undefined, never as `0`.
- An execution with unavailable usage has `cost = null` and is excluded from the
  numerator, with the count reported. It is never imputed as zero.
- Retries, when they occur, are billed and counted. The design permits none; a
  fallback activation is a finding.

## 5. Pricing assumptions to verify before Stage 1

Freeze answers in `pricing.json`; each unanswered question becomes a stated assumption.

| #   | Question                                                                        | Default if unanswered           |
| --- | ------------------------------------------------------------------------------- | ------------------------------- |
| 1   | Currency and tax treatment of the listed prices                                 | USD, exclusive of tax           |
| 2   | Are input prices per uncached input token, with cached input priced separately? | Yes; cached only when reported  |
| 3   | Are reasoning/thinking tokens billed at the output rate?                        | Yes, counted as output          |
| 4   | Is there off-peak pricing? What schedule/time zone?                             | None assumed; peak list price   |
| 5   | Minimum billable unit and rounding                                              | Exact token counts, no rounding |
| 6   | Any minimum charge per request/session (notably `beam`)                         | None assumed                    |
| 7   | Do `deepseek-v4.1-flash:cloud` and `:1017-cloud` share a price?                 | Only the `:cloud` id is priced  |
| 8   | Do prices differ by endpoint, region, or concurrency                            | No; single price per model      |

## 6. Off-peak accounting

Off-peak pricing is tracked in a **separate ledger**, never blended silently:

- Every execution carries `price_period ∈ {peak, off_peak, unknown}`.
- If the operator supplies an off-peak schedule, blocks are scheduled and labeled;
  cost uses the applicable rate.
- If no schedule is supplied, all executions are `peak` and the listed price applies.
- A cost comparison across models is only valid within the same `price_period`.

## 7. Time and operator effort

| Item                                            | Ceiling       | Expected                                     |
| ----------------------------------------------- | ------------- | -------------------------------------------- |
| Stage 1                                         | 4.9 h serial  | 2–4 h                                        |
| Stage 2                                         | 19.1 h serial | 8–14 h with at most 2 models in parallel     |
| Stage 3                                         | 24.3 h serial | 12–16 h with at most 2 finalists in parallel |
| Independent adjudication / 20% human spot-check | —             | 4–6 h                                        |
| Freeze, setup, analysis, report                 | —             | 1–2 days                                     |

Serial ceilings assume concurrency 1 per model and no warm-up inside the timed set.
Parallelism above 2 is not authorized because endpoint contention would confound
latency.

## 8. Reset and invalidation

A block is invalidated if the endpoint saturates, host memory pressure appears, the
corpus hash changes, or a model id changes. An invalidated block is re-run from the
start and the invalidated attempts are preserved, not deleted. Re-runs draw on the
25% headroom; a re-run beyond the cap requires operator authorization.
