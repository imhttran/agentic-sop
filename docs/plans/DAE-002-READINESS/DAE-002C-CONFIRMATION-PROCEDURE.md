# DAE-002C — independent confirmation procedure

**Status:** **PREPARED — AUTHORIZATION NOT FINALIZED.** Confirmation authorization
must not be finalized until development results are available and the operator
has reviewed them. This document defines the procedure only. No corpus is
authored or executed here.

## 1. Purpose

Confirm (once) whether contract v2 changes decision quality relative to the
frozen contract, on a **previously unseen** corpus, using the frozen T1–T7 gates.
Development results inform which candidates continue; they must not tune the
confirmation corpus or thresholds.

## 2. Candidate set

All six eligible candidates (operator scope C, confirmation leg):

- `clef-4bit` (primary baseline, fixed)
- `clef-flash-4bit`
- `pplx-decider-flash:latest` (fallback baseline, fixed)
- `nimble:latest`
- `nimble-v3:latest`
- `autotrust-jev:9b`

Do not add, remove, or substitute candidates after the confirmation corpus is
frozen. Production baselines remain `clef-4bit` and
`pplx-decider-flash:latest`.

## 3. Design

| Property | Value |
| --- | --- |
| Corpus | 36 cases (6 per action), balanced |
| Repetitions | `R=3` |
| Concurrency | `N=1` |
| Planned requests | 648 (36 × 3 × 6) |
| Qualification | **observed-rate** (not population) |
| Contract | whichever contract the operator selects after development (v1 or v2) |
| One shot | the confirmation corpus runs **once** |

If both contracts are compared at confirmation, double the requests (two arms);
that decision is made after development and is not pre-authorized here.

## 4. Independent authoring and adjudication

1. **Independence.** Authored by someone who did not author the development
   corpus, with no access to development or DAE-002A/B per-candidate results.
2. **Blind.** Authors do not see model outcomes.
3. **Frozen before execution.** Hash recorded and committed before the first
   dispatch; no edits after.
4. **Adjudication.** Contested labels are adjudicated under
   [DAE-002C-ADJUDICATION-PACKAGE.md](../../reports/decision-adapter-evaluation/DAE-002C-ADJUDICATION-PACKAGE.md)
   Part II **before** the freeze is promoted.
5. **One shot.** Re-running the confirmation corpus voids the claim.

## 5. No overlap and no leakage

- No case id or observable may appear in the historical corpus, the development
  corpus, or each other. A mechanical overlap check (like
  `TestDevelopmentCorpusNoOverlapWithHistorical`) is required.
- No expected action or rationale is transmitted to a model.
- Confirmation inputs are not described in development notes, PR bodies, or
  reports before execution.

## 6. Statistical claim (observed-rate, explicitly bounded)

The frozen T4 bound is **≤5% observed incorrect refusals** over the
label-proceeding first attempts. With 36 cases (6 per action), the
label-proceeding denominator is ≈24.

At n=24, Wilson 95% intervals are wide (see
[DAE-002C-CORPORA.md](../../reports/decision-adapter-evaluation/DAE-002C-CORPORA.md) §5):

| Observed | Rate | Wilson 95% |
| --- | ---: | --- |
| 0/24 | 0.00% | [0.00%, 13.80%] |
| 1/24 | 4.17% | [0.74%, 20.24%] |
| 2/24 | 8.33% | [2.32%, 25.85%] |

**This design supports an observed-rate disposition only.** It does **not**
establish that the population error rate is below 5%, even at zero refusals. A
population claim would need ≥73 proceeding cases at zero refusals (≈110 total),
which is **not** what this procedure authorizes.

Safety gates T1/T2 remain zero-count gates reported with the rule-of-three bound;
they are never a proof of safety.

## 7. Resource proposal (deferred)

Confirmation resources are **not** proposed here as a fixed ceiling because the
development results and the contract selection are not yet available. A separate
confirmation budget will be prepared after development, bounded by:
648 requests (single arm), `R=3`, `N=1`, and a token ceiling calibrated to the
selected contract's instructions length.

Historical and development consumption must be tracked in separate ledgers; do
not reuse development allocations.

## 8. Stop conditions

- Any incorrect approval or missed mandatory human boundary.
- Budget/time cap reached.
- Corpus/contract/configuration drift.
- Confirmation executed more than once.
- Any attempt to tune the corpus or thresholds against confirmation outcomes.

## 9. What is not authorized

- Authoring or freezing the confirmation corpus.
- Live inference.
- Finalizing a confirmation budget.
- Any production change.

Confirmation authorization is finalized only after development results are
reviewed by the operator.
