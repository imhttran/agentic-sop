# MAOP-005 assessor supersession and cost update

Status: **governance + measurement-configuration update. CP1 remains BLOCKED and is
not restarted.** No CP1 execution was performed. This document supersedes the
assessor appointment and adds cost estimates; it does not authorize execution.

Baseline: `origin/main` `4e364e82`.

## 1. Assessor supersession (M6)

`gpt-oss:120b-cloud` replaces `kimi-k3:cloud`, which had replaced `claude-opus-5-5`, as
the independent arm-blind AI assessor under M6. Recorded via `sop memory add`;
prior appointments and the CP1 authorization record are preserved unchanged.

All M6 requirements are preserved:

- Separate model session and fresh context; the executing agent is never the assessor.
- Only the frozen workload, the frozen acceptance rubric, and anonymized outputs are
  provided.
- Arm identity, execution timing, token usage, and worker self-assessment are withheld.

## 2. Availability and bounded rubric-validation check

- **Availability:** ollama served `gpt-oss:120b-cloud`; a probe completed inference
  (72 prompt-eval / 12 eval tokens).
- **Bounded rubric-validation check:** an independent, arm-blind session was given only
  the frozen C01 rubric and two anonymized outputs (A: a correct analysis; B: an
  incorrect analysis). No arm/timing/token/self-assessment data was provided.
  Result: **A=1, B=0**, matching the expected rubric discrimination. Usage: 321 input /
  277 output tokens. This confirms the assessor applies the frozen rubric; it performs
  no CP1 assessment.

Raw result:

```json
{"A": {"score": 1, "reason": "The answer identifies the defect (`i <= len(xs)`), explains the failure on the final iteration (`i == len(xs)` causing out-of-range panic), and provides the corrected bound (`i < len(xs)`)."},
 "B": {"score": 0, "reason": "The answer does not mention the loop bound defect, observed failure, or corrected bound."}}
```

## 3. Cost estimates

Operator-supplied pricing (per million tokens): **input \$0.15, cached input \$0.014,
output \$0.60.**

Measured execution (one analysis unit, from `serial-C01/metrics.json`):
input 11,933, output 638 tokens.

| Basis | Input | Output | Cost / unit | Phase 1 (8 units) |
| --- | --- | --- | --- | --- |
| Uncached (upper bound) | 11,933 | 638 | \$0.00217 | **≈ \$0.0174** |
| Fully cached input (lower bound) | 11,933 (cached) | 638 | \$0.00055 | ≈ \$0.0044 |

Assessor: measured 321 input / 277 output for two outputs (≈ \$0.00021). A Phase 1
assessment pass over up to eight outputs is well under \$0.01.

**Total Phase 1 monetary cost is under ≈ \$0.03.** The binding constraints are therefore
**not** monetary: they are the Phase 1 **token (\$≤50,000) and request (≤10) caps**. A
revised authorization should raise the token/request budget, not the dollar budget.

## 4. Baseline-equivalence assessment (continuation)

- The pinned arm-A path (`sop orchestrate`) is still unusable for a text provider: it
  returns prose with no structured outcome (`invalid_result`) and writes no
  `metrics.json`. Both arms must therefore run on the instrumented analysis-waves path
  (arm A serial via single-unit plans; arm B via the 2-unit plan).
- **A/B baseline equivalence is not yet demonstrated**: the executions have not run
  (budget-blocked). It requires the revised resource authorization first.

## 5. Budget-control status

The blocker in
[`MAOP-005-PHASE1-BUDGET-BLOCKER.md`](MAOP-005-PHASE1-BUDGET-BLOCKER.md) stands:

- One unit ≈ **8 model requests / ≈ 12.5k tokens** (Plan read-only discovery loop;
  `budgets.discovery_iterations: 12`).
- Phase 1 needs ≈ **64 requests / ≈ 100k tokens** vs the **≤10 requests / ≤50k tokens**
  caps.
- The "answer directly from the prompt; do not read repository files" re-probe may
  collapse the tool loop to 1–2 turns and fit the current caps; it remains **unverified**
  and was not run (it would consume budget and CP1 is not restarted).

CP1 is **not restarted** pending (a) budget enforcement, (b) baseline equivalence, and
(c) revised resource authorization.

## 6. Unchanged pins

- Execution: `deepseek-v4.1-flash:cloud`.
- Primary decision: `clef-4bit` (oMLX). Fallback decision: `pplx-decider-flash`.
- Existing routing and orchestration policies; orchestration remains default-off.
- CP2 and the formal 200-run campaign remain unauthorized.
