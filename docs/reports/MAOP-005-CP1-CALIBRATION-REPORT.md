# MAOP-005 CP1 calibration report

Status: **executed** under the revised CP1 authorization (four executions; no mutating
execution). This is a **calibration**, not the formal benefit campaign. With four
executions the results are **not** statistically established and no orchestration
benefit is claimed. CP2 and the 200-run campaign remain unauthorized.

Baseline: `origin/main` `d65c6c07` (PR #672 merged; post-merge CI 19/19). Binary built
from that commit and verified to contain the request-budget implementation
(`SOP_AGENT_MAX_REQUESTS`, "request budget exceeded") — no stale binary.

Model pins retained: execution `deepseek-v4.1-flash:cloud`; assessor `gpt-oss:120b-cloud`;
primary decision `clef-4bit`; fallback `pplx-decider-flash`. Workload: the frozen
2-unit synthetic analysis workload (`docs/reports/maop-005-phase1-evidence/workload/PLAN.md`).

## 1. Method

Four executions, ABBA-counterbalanced to avoid order confounding concurrency:

| Run | Arm | `--parallel-units` | Rep |
| --- | --- | --- | --- |
| A1 | A | 1 | 1 |
| B1 | B | 2 | 1 |
| B2 | B | 2 | 2 |
| A2 | A | 1 | 2 |

Same instrumented analysis machinery for both arms; only concurrency differs. Each run
used a fresh scratch repository so run/attempt identities are unique. Repository
discovery and tool calls were **not** suppressed.

**Budget enforcement:** the per-run `SOP_AGENT_MAX_REQUESTS` was set to
`min(remaining_campaign_allowance, 40)` before each run, drawn from the 95-request
analysis allowance (100 minus 5 reserved for probes/assessment). No run may dispatch past
its cap; cumulative analysis requests are tracked from `metrics.json`.

## 2. Execution evidence

| Run | Arm | N | Requests | Tokens in/out | Wall (ms) | Run id | Outcome |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | A | 1 | 18 | 24600 / 2305 | 23096 | `plan-analysis-1796699126456284000` | PASSED |
| B1 | B | 2 | 17 | 23530 / 1968 | 8680 | `plan-analysis-1796699149624184000` | PASSED |
| B2 | B | 2 | 10 | 23379 / 3852 | 18570 | `plan-analysis-1796699158385130000` | PASSED |
| A2 | A | 1 | 11 | 13047 / 1211 | 10841 | `plan-analysis-1796699177045735000` | PASSED |

Serial-vs-parallel proof from traces: A1 ran C01 (start 03:05:26.50) → completed, then C02
(start 03:05:34.45); B1 started C01 and C02 concurrently (03:05:49.66 / 03:05:49.67) and
completed both ~03:05:57–58.

## 3. Request and token consumption; hard enforcement

- Four-execution analysis: **56 requests**, **93,892 tokens** (84,556 in / 9,336 out).
- **Hard pre-dispatch enforcement (live):** a control run with `SOP_AGENT_MAX_REQUESTS=3`
  dispatched exactly **3** requests then refused the next, exiting non-zero with partial
  `metrics.json` + `trace.json` preserved (`evidence/enforcement/`). This is the only
  evidence of the cap being *hit*; the four calibration runs stayed under their caps.
- Availability probes: 2 (clef-4bit, pplx). Independent assessment: 2 passes (gpt-oss; the
  first pass was discarded as inconsistent — see §5).
- **CP1 total: 63 requests / 112,319 tokens** (analysis 56 + enforcement 3 + probes 2 +
  two assessment passes 2) — within the authorized **≤100 requests / ≤150,000 tokens**.
- **Distinction:** requests are a *hard pre-dispatch reservation* (verified live above);
  tokens are *retrospective provider-reported usage* (the per-run soft
  `SOP_AGENT_MAX_TOTAL_TOKENS` was never hit; no hard token limit is claimed).
- Diagnostic note: the orchestration layer surfaces a budget refusal to the worker as a
  `transport_error`; the dispatch count (calls == cap) is the authoritative proof.

## 4. Instrumentation integrity

- `metrics.json` and `trace.json` written for every run; trace `schema_version: 8`.
- **No double-counting:** for all four runs the aggregate `tokens.calls` equals the sum of
  per-task calls (18/18, 17/17, 10/10, 11/11).
- **Unique run identities:** four distinct `run_id`s; analysis attempt numbers use the
  reserved analysis namespace.
- **Worker attribution + timing:** `orchestration_events` carry assignment/worker ids and
  start/completion timestamps; provider/model recorded (`ollama` / `deepseek-v4.1-flash:cloud`),
  `fallback: false`.
- Analysis output is persisted via the existing redaction + 64 KiB bound.

## 5. Independent assessment (arm-blind)

Eight anonymized outputs (4 runs × 2 units) were scored 0/1 against each unit's frozen
rubric by `gpt-oss:120b-cloud` in a separate, stateless session that received only the
rubric and outputs (no arm, timing, tokens, or self-assessment). Assessor usage: first pass 6,437/1,506 tokens (discarded); consistent pass 6,408/863.

Scored with one explicit, **format-agnostic** standard: an output passes if it *contains*
the three required facts (as prose, plan steps, or instructions). Under this consistent
standard every output passes:

| Arm | Pass rate | Per unit |
| --- | --- | --- |
| A (serial) | **4/4** | C01 2/2, C02 2/2 |
| B (parallel) | **4/4** | C01 2/2, C02 2/2 |

There is **no observed quality difference** between arms. An earlier pass that penalized
plan-shaped framing scored A 2/4 vs B 4/4; that pass was internally inconsistent (it passed
similarly plan-shaped B outputs) and was discarded. Several outputs are structured as plans
rather than direct prose — a **format observation, not a quality or concurrency effect**.

## 6. Timing and tokens (point estimates — NOT statistically established)

- Median wall-clock: A **16.97 s**, B **13.63 s** → ~19.7% point improvement, but ranges
  overlap (A 10.8–23.1 s; B 8.7–18.6 s) with n=2. **No benefit is claimed.**
- Median tokens: A **20,582**, B **26,365** → ~28% point overhead, ranges overlap
  (driven largely by A2's low-token plan output).
- Median requests: A 14.5, B 13.5.
- These do not meet (nor establish) the provisional M9 thresholds; the formal campaign
  and M9 remain provisional and unauthorized.

## 7. Historical consumption and the combined envelope

- Prior blocked attempts (probes, a rejected `sop orchestrate`, one serial unit) consumed
  roughly **18 requests / ~25k tokens**; preserved and counted against the combined
  envelope (not against CP1's four-execution comparison, which excludes them).
- Amended combined M5 (calibration only): **≤240 requests / ≤400,000 tokens / ≤4 h /
  ≤3 h**. Historical + CP1 ≈ **80 requests / ~130k tokens**, within the amended envelope.

## 8. Fallback activations and cache

- **Fallback activations: 0.** The decision layer is deterministic and the adapter was not
  invoked in these analysis runs; `clef-4bit` (oMLX) and `pplx-decider-flash` were probed
  available (both answered `agree`; 120 / 83 input tokens) but unused in-run.
- **Cache condition: NOT MEASURED.** Provider-side warm/cold control is not available for
  the cloud execution model; no saturation or memory pressure observed.

## 9. Estimated inference cost

Pricing applied (per million tokens): input \$0.15, cached input \$0.014, output \$0.60.

- Four-execution analysis (84,556 in / 9,336 out): **≈ \$0.0183** (lower with cached input).
- All CP1 inference incl. probes, both assessment passes, and enforcement control
  (100,563 in / 11,756 out): **≈ \$0.0222**.

## 10. Acceptance checks

| # | Check | Result |
| --- | --- | --- |
| 1 | Serial/parallel workload equivalence | **VERIFIED** — machinery identical (same prompts/units/infra; traces show serial vs concurrent); outputs equivalent under the consistent rubric (A 4/4, B 4/4). |
| 2 | Independent rubric assessment | VERIFIED (arm-blind `gpt-oss:120b-cloud`, separate session). |
| 3 | Accurate aggregate/worker token accounting | VERIFIED (per-run metrics + per-task). |
| 4 | No double-counting | VERIFIED (aggregate == sum of tasks, all runs). |
| 5 | Hard request-budget enforcement | VERIFIED live (cap=3 control stopped at 3 dispatches). |
| 6 | Unique run/attempt identities | VERIFIED (4 distinct run ids; analysis namespace). |
| 7 | Complete metrics and traces | VERIFIED for all 4 runs (+ partial on the control). |
| 8 | Accurate worker/end-to-end timing | VERIFIED (worker timestamps + wall-clock). |
| 9 | Fallback activation attribution | VERIFIED — 0 activations (deterministic decision layer). |
| 10 | Cache-condition observability | NOT MEASURED (recorded, not inferred). |
| 11 | Workspace/evidence preservation | VERIFIED (evidence archived; worktrees preserved). |
| 12 | Security/lifecycle invariants | VERIFIED (read-only analysis, repository_mutations 0, no lifecycle transitions). |

## 11. Revised formal campaign resource estimates (advisory)

Measured per execution ≈ 14 requests, ≈ 23.5k tokens (median), ≈ 14 s wall. A 200-run
formal campaign would be on the order of **~2,800 requests / ~4.7M tokens / ~1–2 h**
wall-clock (plus serial-arm overhead) — far above this calibration. The formal campaign
M5/M9 remain **provisional and unauthorized**; these figures are advisory only.

## 12. Remaining CP2 prerequisites and risks

- CP2 requires the confirmed arm-C integrator (Tom Tran, not yet confirmed) and separate
  CP2 authorization.
- **Output-format observation (not a quality regression):** some analysis outputs are
  structured as plans/instructions rather than direct prose. Scoring must stay
  format-agnostic (as here) or the harness should normalize output format for the formal
  campaign, so quality scoring reflects concurrency rather than framing.

## 13. Boundaries

No CP2, formal campaign, or separate cloud/decision-adapter evaluation was run. No model
assignment, production configuration, routing, `adaptiveroute`, JEV, Semantic Routing
Stage 0, database schema, or orchestration-default change. Existing worktrees, user-owned
files, parked work product, and lifecycle evidence were preserved.
