# MAOP-005 CP1 revised authorization (proposal)

Status: **proposal, not authorized.** Prepared per the CP1 remediation task. CP1 remains
blocked until the operator records this authorization *and* reconciles the combined
calibration limits (below). This packet does not authorize CP2 or the 200-run campaign.

Baseline: `origin/main` `469b6254`. Remediation: [`docs/reports/MAOP-005-CP1-REMEDIATION.md`](../reports/MAOP-005-CP1-REMEDIATION.md).

## 1. Revised CP1 limits

- **4 new** calibration workload executions.
- **≤ 100 model requests** (enforced by `SOP_AGENT_MAX_REQUESTS=100` at dispatch).
- **≤ 150,000 tokens.**
- **≤ 90 minutes** machine execution.
- **≤ 30 minutes** active operator effort.
- **N=2** parallel analysis (Arm A serial baseline N=1, Arm B parallel N=2, same machinery).
- **No mutating execution.**

## 2. Reconciliation with the combined calibration limits (M5, provisional)

The combined M5 limits set in PR #669 are **8 executions / 40 requests / 200k tokens /
2h machine / 2h operator** across Phase 1 + Phase 2.

**Conflict:** the proposed CP1 request cap (100) **exceeds the combined request cap (40)**
by 60. The other CP1 limits fit within the current combined caps (4 ≤ 8 executions,
150k ≤ 200k tokens, 90min ≤ 2h, 30min ≤ 2h).

**Required reconciliation (operator decision):** to authorize CP1 within a two-phase
combined budget, amend M5 so the combined caps are at least CP1 + a CP2 reserve, e.g.:

| Limit | Current combined | Proposed amended combined | CP1 | CP2 reserve |
| --- | --- | --- | --- | --- |
| Executions | 8 | 8 | 4 | 4 |
| Model requests | 40 | **240** | 100 | 140 |
| Tokens | 200k | **400k** | 150k | 250k |
| Machine | 2h | **4h** | 90 min | 150 min |
| Operator | 2h | **3h** | 30 min | 150 min |

CP1's limits remain ≤ the amended combined caps. The amendment is a governance change to
M5 and is **not applied here** — it requires the operator to record it.

## 3. Historical accounting preserved (not reset)

The prior blocked attempt consumed approximately **18 requests / ~25k tokens** (2
decision-model availability probes, 1 rejected `sop orchestrate`, 1 validated serial
analysis unit). That consumption is recorded in `docs/reports/MAOP-005-PHASE1-BUDGET-BLOCKER.md`
and the SOP decision memory. It is **not** netted against the revised budget: the revised
CP1 authorizes **4 new** executions, and the prior records stand as history.

## 4. Resource estimate under the measured cost

Measured: one analysis unit ≈ 8 requests, ≈ 12.5k tokens, ≈ 5 s (Plan discovery loop).
Four executions across a two-unit workload = 8 units ≈ **64 requests**, ≈ **100k tokens**,
in the order of minutes of machine time. This fits ≤ 100 requests / ≤ 150k tokens with
margin, and N=2 keeps wall-clock bounded by the wave size.

## 5. Enforcement for the run

The next CP1 run MUST set `SOP_AGENT_MAX_REQUESTS=100` (and may set
`SOP_AGENT_MAX_TOTAL_TOKENS=150000`) so the caps are enforced at dispatch rather than
trusted. Baseline equivalence is provided by `--parallel-units 1` (Arm A) vs
`--parallel-units 2` (Arm B) on the same instrumented analysis machinery.

## 6. Model configuration

- Execution: `deepseek-v4.1-flash:cloud`.
- Independent assessor: `gpt-oss:120b-cloud` (arm-blind; validation evidence in PR #671).
- Primary decision: `clef-4bit`. Fallback decision: `pplx-decider-flash`.

Unchanged; no global configuration change; no Beam or other candidates.

## 7. Preconditions before CP1 restarts

1. This remediation (budget enforcement + baseline equivalence) merged.
2. Operator records this revised CP1 authorization.
3. Operator amends the combined M5 caps as above (or sets a CP1-specific allowance).
4. Assessor `gpt-oss:120b-cloud` remains available.

CP2 and the formal 200-run campaign remain unauthorized.
