# MAOP-005 calibration procedure (two-phase, bounded)

Status: **prepared, not executed.** Neither phase runs until its appointments and
authorization are recorded. This is not part of the formal 200-run campaign.

Baseline: `origin/main` `a9de2675`, 2026-12-08.

## 1. Preflight

| Item | State |
| --- | --- |
| `origin/main` | `a9de2675` |
| PR #668 (calibration blocker) | Contained; post-merge 19/19 |
| PRs #666/#667 | Contained |
| M1–M14 decisions | Recorded; M5/M9 provisional |

## 2. Governance resolution

The single 8-execution calibration is split into two independently authorizable
phases so that Phase 1 (no human integration) is not blocked by Phase 2's human
integration requirement. The combined limits remain authoritative across both
phases.

| Limit | Combined cap | Phase 1 sub-cap | Phase 2 sub-cap |
| --- | --- | --- | --- |
| Workload executions | 8 | 4 | 4 |
| Model requests | 40 | ≤10 | ≤30 |
| Total tokens | 200,000 | ≤50,000 | ≤150,000 |
| Machine execution | 2 h | ≤45 min | ≤75 min |
| Active operator effort | 2 h | ≤30 min | ≤90 min |

Sub-caps may not be exceeded; the combined caps always win.

## 3. Phase 1 — A/B analysis instrumentation and equivalence

- **Four executions:** one representative synthetic analysis workload, arms A and
  B, two repetitions per arm.
- Arm A: the serial single-task analysis path. Arm B: `sop run --parallel-units 2`.
- **No mutating execution.** N=2 bounded analysis.
- **Verify:** instrumentation presence (`runs/<id>/metrics.json`, `trace.json`),
  A/B analysis equivalence against the frozen rubric, per-worker and aggregate
  token accounting (no double-counting), wall-clock and worker timing, unique run
  and attempt identities, and the measurement worksheet.
- **Does not require** the arm-C integrator. It **does require** the M6 assessor
  appointment and Phase 1 authorization.
- Synthetic workloads are used for calibration and are excluded from the frozen
  evaluation corpus.

## 4. Phase 2 — A/C implementation and operator integration

- **Four executions:** one representative synthetic implementation workload, arms
  A and C, two repetitions per arm.
- **Maximum one mutating worker in flight.** Arm C parks at `WAITING_FOR_HUMAN`.
- **Include actual manual integration and operator verification effort** by the
  designated integrator, timed as actual elapsed time. The agent must not perform
  or fabricate this.
- **Verify:** A/C authoritative lifecycle outcomes, park-and-report behavior,
  manual integration and effort capture, workspace/evidence preservation, and
  resource consumption.
- **Requires** the arm-C integrator's explicit confirmation and Phase 2
  authorization. It is independently authorizable but logically benefits from
  Phase 1's instrumentation validation.

## 5. Model pins (no configuration change)

- **Execution model:** unchanged; the campaign pinned configuration
  (`harness: tool`, `provider: ollama`, `model: deepseek-v4.1-flash:cloud`).
- **Decision model primary:** `clef-4bit` (Clef provider, enabled for the
  calibration run only).
- **Decision model fallback:** `pplx-decider-flash`.
- **Record fallback activations.** Capture the decision provider's fallback
  diagnostic (primary unavailable / fallback used) for every decision call. If a
  fallback activation is not observable, record it as **not measured**, never
  inferred.
- **Do not change** the execution model, routing policy, or orchestration
  defaults. The decision pins are per-run calibration environment settings, not a
  repository configuration change.

## 6. M6 independent assessment determination

The approved M6 wording is "independent, arm-blind quality assessment" and the
decision packet permits "a human/independent procedure blind to arm." Therefore:

- **A human assessor is not mandatory by the recorded M6.** An **independent AI
  reviewer** can satisfy M6 if it is a separate model/context, receives only
  arm-label-stripped results and the frozen rubric, and its use is explicitly
  approved by the operator. The executing agent must not act as its own assessor.
- If the operator requires a human assessor, that requirement is preserved and the
  AI reviewer is not a substitute.
- The specific reviewer/model must be named in the phase authorization; no
  appointment or result is fabricated here.

## 7. Operator roles (proposed, not appointed)

| Role | Proposal | Status |
| --- | --- | --- |
| Arm-C integrator | Tom Tran, subject to explicit confirmation | **Proposed; not confirmed** |
| Operator-effort timer | Actual elapsed time recorded during operator integration/verification | Method; no separate person required |
| Independent assessor | An independent human, or an operator-approved arm-blind AI reviewer | **Unassigned; must be named** |

No appointment or assessment result is fabricated.

## 8. Cache-condition and provider limitations

- Warm/cold cache conditions are recorded only where observable. Provider-side
  cold-cache control is **not** claimed unless verified; otherwise it is recorded
  as **not measured**.
- Endpoint latency/errors and host memory are recorded; saturation is noted.

## 9. Stop conditions

Stop on budget exhaustion or any security, lifecycle, evidence-preservation, or
measurement-integrity violation. Do not bypass human approval or integration.

## 10. Separation from the formal campaign

Calibration workloads and results are separate from the frozen evaluation corpus
and the formal benefit measurement. The 200-run campaign is not authorized by this
procedure.
