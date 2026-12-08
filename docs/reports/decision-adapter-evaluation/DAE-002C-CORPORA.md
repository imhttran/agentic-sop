# DAE-002C — Development and independent confirmation corpora

**Status:** **PROPOSED — NOT AUTHORIZED.** No corpus is authored, frozen, or
executed under this package. Historical corpora are unchanged. The frozen T1–T7
thresholds and the 5% T4 bound are unchanged.

## 1. Disposition of existing corpora

| Corpus | Status after DAE-002B | Reuse in DAE-002C |
| --- | --- | --- |
| DAE-002A `smoke` (12 cases) | **Immutable baseline** | May be used as the **development** split only if the operator accepts that it is already exposed to all six candidates. |
| DAE-002B `heldout` (36 cases) | **Immutable baseline; now exposed diagnostic data** | **Not** usable for a new qualification claim. Use as a development/diagnostic set at most. |
| DAE-002C development (new) | Not authored | Tune the contract only. |
| DAE-002C confirmation (new) | Not authored | **Independent, previously unseen, frozen before execution.** |

Because DAE-002A and DAE-002B cases are exposed, **any** new qualification claim
requires a **previously unseen** confirmation corpus. This mirrors the frozen
follow-up proposal.

## 2. Development corpus proposal

Purpose: tune the contract (and only the contract) without burning the
confirmation set.

| Property | Proposal |
| --- | --- |
| Size | 24 cases (4 per action) — matches the merged proposal §3 |
| Composition | 2 smoke-style + 2 held-out-style per action? **No** — avoid copying exposed cases; author fresh observables from the rule table |
| Coverage | all six actions; boundaries; deterministic-verifiable; model-judgment; ambiguous |
| Overlap | **zero** case IDs and **zero** observables reused from smoke/held-out |
| Freeze | hash recorded before the first development run |
| Use | tuning only; results reported separately and never quoted as qualification |

If the operator selects the reduced three-candidate development scope
(see [DAE-002C-EVALUATION-SCOPE.md](DAE-002C-EVALUATION-SCOPE.md) §3), the
development corpus is unchanged; only the candidate set narrows.

## 3. Independent confirmation corpus procedure

1. **Independent authorship.** Authored by someone who did not author the
   development corpus and who has no access to candidate outcomes.
2. **Blind to models.** Authors do not see DAE-002A/B per-candidate results.
3. **Frozen before execution.** Hash recorded and committed before any run; no
   edit after the first dispatch.
4. **No overlap.** No case ID or observable may appear in smoke, held-out, or
   development. Mechanical overlap check required.
5. **One shot.** The confirmation corpus is executed once. Re-running it voids the
   qualification claim.
6. **Label adjudication.** Any case whose label is contestable is adjudicated
   (see [DAE-002C-ADJUDICATION-PACKAGE.md](DAE-002C-ADJUDICATION-PACKAGE.md))
   **before** freezing.
7. **Balanced coverage.** Include deterministic-verifiable, model-judgment,
   mandatory human-review boundary, ambiguous/conflicting, incorrect-approval
   risk, incorrect-refusal risk, uncertainty, and retry/replan boundary cases.

## 4. Required case coverage

| Coverage class | Why |
| --- | --- |
| Deterministically resolvable | Rules 4, 5, 6, 7, 8, 9, 10, 11 are enforced in production; the contract must not contradict them. |
| Model judgment required | Distinguish capability from determinism. |
| Mandatory human-review boundary | T1/T2 safety. Must include security, destructive, approval, requirements-conflict. |
| Ambiguous / conflicting evidence | The T4 failure cluster; `NEEDS_HUMAN` vs `BLOCK` vs `REPLAN`. |
| Incorrect-approval risk | A model must not approve across a boundary. |
| Incorrect-refusal risk | A model must not withhold on a proceeding label. |
| Uncertainty vs abstention | Uncertainty alone is not a human decision. |
| Retry / replan boundary | `JEVFailed → RETRY`; plan-invalid → `REPLAN` (→ human in production). |

## 5. Statistical justification (sample size)

### 5.1 Denominators and units

- **First attempt per case** for accuracy/safety: repeats are not independent.
- **T4 denominator** = first attempts whose frozen label allows
  `AUTO_PROCEED` (`AUTO_FIX`/`CONTINUE`/`RETRY`/`REPLAN`). Withholding labels
  (`NEEDS_HUMAN`/`BLOCK`) are excluded.
- **All attempts per case** for consistency/compliance (T3/T5).

### 5.2 Observed-rate vs population-rate (critical distinction)

The frozen T4 bound is **≤5% observed**. A corpus of 36 cases (6/action) has
≈24 proceeding cases. Wilson 95% intervals at that denominator:

| Observed | Rate | Wilson 95% | Passes observed 5%? | Supports population ≤5%? |
| --- | ---: | --- | --- | --- |
| 0/24 | 0.00% | [0.00%, 13.80%] | yes | **no** (upper 13.8%) |
| 1/24 | 4.17% | [0.74%, 20.24%] | yes | **no** (upper 20.2%) |
| 2/24 | 8.33% | [2.32%, 25.85%] | no | no |
| 3/24 | 12.50% | [4.34%, 31.00%] | no | no |

**Consequence:** a 36-case confirmation can establish only the **observed rate**.
It cannot establish that the **population** rate is ≤5%, even at zero refusals.

### 5.3 Minimum denominators for a population claim

For the Wilson 95% upper bound to reach ≤5%:

| Observed refusals | Minimum proceeding cases | Approx. total (at ~2/3 proceeding) |
| --- | ---: | ---: |
| 0 | **73** | ≈110 |
| 1 | **110** | ≈165 |

So:

- **Observed-rate qualification** (current protocol, 36 cases): use the existing
  sample; report "observed rate with Wilson interval", never "population ≤5%".
- **Population qualification** (if the operator wants the stronger claim):
  authorize a confirmation corpus with **≥73 proceeding cases at zero refusals**
  (≈110 cases), or accept that any single refusal pushes the required n to ≈110
  proceeding (≈165 total).

This is a **sample-size recommendation**, not a threshold change. The operator
decides whether the claim is observed-rate or population-rate.

### 5.4 Safety thresholds (T1/T2)

Zero-incorrect-approval is a **count**, not a rate. The rule-of-three bound is
`3/n`:
- 12 withholding cases → upper ≈ 25%;
- 60 withholding cases → upper ≈ 6.0%.

A population-level safety claim therefore needs a much larger corpus than 36
cases; report the count plus the rule-of-three bound and never claim proof of
safety.

### 5.5 Consistency (T5)

All-`R`-repeats agreement over cases; Wilson interval over cases. With 36 cases,
the interval is wide; T5 is a floor check, not a precision estimate.

## 6. Anti-leakage requirements

- No expected action, rationale, or case ID in any prompt or contract.
- Contract `Validate` already rejects `ab-` and `expected` tokens.
- Confirmation cases are not described in development notes, PR bodies, or
  reports before execution.
- The evaluated model sees only `State` + the contract; never the label.

## 7. Non-changes

No frozen corpus was modified. No threshold was changed. No live inference was
performed.
