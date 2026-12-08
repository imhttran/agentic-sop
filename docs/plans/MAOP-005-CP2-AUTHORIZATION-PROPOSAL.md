# MAOP-005 CP2 authorization proposal

Status: **PROPOSAL — CP2 is NOT authorized and NOT executed.** CP2 will not run until
**both** (1) Tom Tran's explicit confirmation as arm-C integrator and (2) explicit
approval of the CP2 allocation in §4 are recorded. The formal 200-run campaign and
M9 remain unauthorized/provisional.

Baseline: `origin/main` `8ea166f8`; PR #673 (`cf1155dd`) contained; authoritative
post-merge CI on `8ea166f8` **19/19 success**.

## 1. Preflight (reviewed, not repeated)

Reviewed: `MAOP-005-CP1-CALIBRATION-REPORT.md` and CP1 evidence; the calibration
procedure; the phase decision packet; `MAOP-004-FINAL-ACCEPTANCE.md`; and the CP2
implementation workloads (`evals/maop-005/implementation/`). CP1 was not re-executed.

## 2. Comprehensive historical consumption (not only the CP1 report)

| Event | Requests | Tokens | Source |
| --- | --- | --- | --- |
| Phase 1 blocked attempt (2 probes + rejected `sop orchestrate` + 1 serial unit) | 18 | 24,774¹ | `MAOP-005-PHASE1-BUDGET-BLOCKER.md` |
| Assessor update (gpt-oss availability + rubric validation) | 2 | 682 | PR #671 |
| CP1 calibration (4 runs + enforcement + 2 probes + 2 assessments) | 63 | 112,319 | `MAOP-005-CP1-CALIBRATION-REPORT.md` |
| **Total historical inference** | **83** | **137,775** | |

¹ The rejected orchestrate's tokens were not instrumented; ~12k is an explicit estimate.
Additionally, **4 zero-token rejected probe attempts** (interface/schema errors, no
inference) are recorded but not counted as model requests. The assessor-update probes are
**not** in the CP1 report and are included here.

Amended combined M5 (calibration only): **≤240 requests / ≤400,000 tokens / ≤4 h machine /
≤3 h operator**. Remaining after historical: **157 requests / 262,225 tokens**.

## 3. Execution design

Four new workload runs on a frozen implementation workload (frozen at authorization and
kept separate from the formal corpus):

| Run | Arm | Config | Rep |
| --- | --- | --- | --- |
| A1 | A (standard serial implementation) | `orchestration.enabled: false`; normal serial lifecycle | 1 |
| C1 | C (isolated serial mutating, park-and-report) | `orchestration.enabled: true`; `orchestration.mutating_worktrees: true`; `execution.lease: required` | 1 |
| C2 | C | as C1 | 2 |
| A2 | A | as A1 | 2 |

ABBA-counterbalanced order (A1, C1, C2, A2). Identical workload inputs, repository
snapshots, acceptance criteria, model configuration, security policies, and measurement
procedures. **Mutating concurrency stays at one.** Only the isolation/completion mechanism
differs between arms.

**Arm C integration (MAOP-004 park-and-report):** the isolated worker runs in a dedicated
worktree and **parks**; its claim is **not** authoritative task completion. The worker's
workspace and worker-local validation evidence are preserved. The integrator then performs
explicit manual integration and an **authoritative SOP verification** against the
integrated repository. No automatic patch integration, merge, or concurrent mutation.
Active operator time is measured separately from elapsed waiting time.

## 4. Proposed bounded CP2 allocation (requires explicit approval)

| Limit | Proposed CP2 |
| --- | --- |
| Executions | 4 (A×2, C×2) |
| Model requests | **≤ 140** |
| Tokens | **≤ 200,000** |
| Machine execution | **≤ 90 min** |
| Active operator effort | **≤ 90 min** |

Reconciliation: 83 + 140 = **223 ≤ 240** requests; 137,775 + 200,000 = **337,775 ≤
400,000** tokens; machine and operator remain well within 4 h / 3 h. Implementation runs
are heavier than CP1's analysis runs, so per-run `SOP_AGENT_MAX_REQUESTS` will be
allocated from the remaining CP2 ceiling and the run stopped on exhaustion.

## 5. Integrator proposal (requires explicit confirmation)

- **Identity:** Tom Tran (proposed).
- **Responsibilities:** manually integrate the parked arm-C workspace; run authoritative
  SOP verification on the integrated repository; record actual active integration and
  verification time.
- **Independence boundary:** the integrator is **not** the independent quality assessor.
  Assessment remains `gpt-oss:120b-cloud`, arm-blind, separate session/context.
- **Authorization:** **WITHHELD** pending explicit confirmation. No appointment is
  fabricated.

## 6. Measurements

Worker execution time; end-to-end completion time; active operator effort; integration and
verification time; request and token consumption; estimated inference cost; independent
arm-blind quality assessment; isolation/containment evidence; worker-local vs authoritative
verification outcomes; evidence preservation; security and lifecycle invariants. Unavailable
measurements are recorded as *not measured*, never as zero.

## 7. Acceptance requirements

No false task completion; no unauthorized mutation; no lost work product or evidence; no
bypass of approval or lifecycle gates; correct request-budget enforcement; accurate
resource attribution; equivalent acceptance criteria across arms; independent assessment
integrity. Stop on any security, lifecycle, budget, or measurement-integrity violation.

## 8. Model configuration (retained, no substitution)

Execution `deepseek-v4.1-flash:cloud`; independent assessor `gpt-oss:120b-cloud`; primary
decision `clef-4bit`; fallback `pplx-decider-flash`. No cloud-model evaluation candidates or
new decision adapters.

## 9. Blockers (both required before execution)

1. **Tom Tran's explicit confirmation** as arm-C integrator — **PENDING**.
2. **Explicit approval of the CP2 allocation in §4** — **PENDING**.

CP2 execution will not begin until both are recorded. CP2 will not run concurrently with
the cloud-model or decision-adapter evaluation campaigns.
