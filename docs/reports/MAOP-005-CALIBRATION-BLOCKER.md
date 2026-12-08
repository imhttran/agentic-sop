# MAOP-005 calibration — blocked before execution

Status: **BLOCKED. No calibration workload was executed.** The bounded calibration
requires human roles that are not assigned; producing the required evidence
without them would fabricate operator effort, manual integration, or independent
assessment, which the authorization forbids.

Baseline: `origin/main` `9c0b599e`, 2026-12-08.

## 1. Preflight

| Item | State |
| --- | --- |
| `origin/main` | `9c0b599e` |
| PR #666 | Contained (`c4a7f5b0`) |
| PR #667 | Contained (`9c0b599e`) |
| Post-merge CI on `9c0b599e` | **19/19 success** |
| Campaign packet / corpus / worksheet / instrumentation | Present on `main` |
| M1–M14 decisions | Recorded (`operator:maop-005-2026-12-08`); M5/M9 provisional |

## 2. Why calibration is blocked

The calibration authorization requires eight executions including **arm C**
(serial isolated mutating worker with park-and-report) and explicitly requires:

- **Manual integration and operator-effort measurement** (objective 8).
- **Independent assessment procedure** (objective 10).
- "Do not fabricate human appointments, assessment results, integration actions, or
  operator effort. If these roles are required for calibration and remain
  unassigned, stop and report the blocker."

The two required human roles are unassigned:

1. **Arm-C integrator / operator-effort timer.** Arm C parks a worker claim at
   `WAITING_FOR_HUMAN`. An authoritative lifecycle outcome requires a human to
   integrate the workspace changes, approve the request, and time that work. No
   person has been named to do this, and the agent must not perform or fabricate it.
2. **Independent assessor.** Objective 10 requires arm-blind scoring by an
   independent reviewer. No assessor has been named, and the executing agent is not
   an independent assessor.

Without them, the calibration can at best measure A/B analysis mechanics. It cannot
produce arm C's authoritative outcome, the manual-integration/operator-effort
measurement, or independent quality scores. Running only the A/B half and calling
it the authorized 8-execution calibration would violate measurement integrity and
the explicit instruction.

## 3. What is and is not available

| Objective | Without the human roles |
| --- | --- |
| 1. Equivalent A/B analysis outcomes | Runnable mechanically, but objective 10 (independent assessment) is unmet |
| 2. Equivalent A/C authoritative outcomes | **Not runnable** — arm C requires manual integration |
| 3. Token attribution | Runnable (instrumentation merged) |
| 4. Unique run/attempt identities | Runnable |
| 5. No double counting | Runnable |
| 6. Wall-clock/worker timing | Runnable |
| 7. Park-and-report behavior | Runnable to the park, but not to the authoritative outcome |
| 8. Manual integration / operator effort | **Not runnable** — human required |
| 9. Workspace/evidence preservation | Runnable |
| 10. Independent assessment | **Not runnable** — assessor required |
| 11. Worksheet correctness | Partially runnable |
| 12. Budget estimates | Partially runnable |
| 13. Cache-condition observability | Runnable only where observable; provider-side cold-cache control must be recorded as **not measured** |

## 4. Required to unblock

1. **Name the arm-C integrator/operator-effort timer.** The person must integrate
   the parked workspace, approve the request, and record the integration and
   verification time.
2. **Name the independent assessor.** The person must score results arm-blind
   against the frozen rubric.
3. Confirm both will perform these steps within the calibration budget (≤2 hours
   active operator effort total).
4. Re-authorize the bounded 8-execution calibration with those roles assigned.

Until then, no calibration execution is performed. Provider-side cold-cache control
and any other unobservable dimension will be recorded as **not measured**, never
inferred.

## 5. Proposed M5/M9 for the later formal campaign

The proposed full-campaign M5 (200 executions, 500 model requests, 3.5M tokens,
24h machine, 24h operator, N=2, one mutating worker) and the M9 thresholds remain
**proposals only**. They are not revised here because no calibration evidence was
gathered. They must be frozen with the final campaign authorization.

## 6. State preserved

- No calibration workload executed; no model calls; no tokens spent.
- No production code, routing, JEV, adaptive routing, Semantic Routing Stage 0, or
  schema change.
- No worktree, parked work product, user-owned file, or lifecycle evidence
  removed.
- Existing worktrees preserved.
