# DAE-002C — Deterministic SOP policy coverage assessment

**Status:** **ASSESSMENT ONLY.** No production change, no policy change, no live
inference, no corpus change. This document maps what production already decides
deterministically against what the DAE decision-adapter evaluation asks a model
to decide. It introduces no rule engine and no new dependency.

**Scope guardrails:** the six-action contract used by `deceleval-ab`
(`AUTO_FIX`, `CONTINUE`, `RETRY`, `REPLAN`, `NEEDS_HUMAN`, `BLOCK`) is an
**evaluation abstraction**. It is **not** the production model path. Production's
only model-assisted decision is the change-risk checkpoint (SEAM-004) in
`internal/cli/decision_evidence.go`, whose choices are `LOW`/`MEDIUM`/`HIGH`/
`HUMAN` and which can only ever **add** human attention. See
[DAE-002C-EVALUATION-SCOPE.md](DAE-002C-EVALUATION-SCOPE.md).

## 1. Deterministic production decision surfaces

Three pure, deterministic functions carry SOP's governed policy. None calls a
model.

| Surface | File | Role |
| --- | --- | --- |
| `failure.Classify(Evidence) Classification` | `internal/failure/failure.go` | Maps structured evidence to a `Kind` + `Disposition` + `Confidence`. The authoritative precedence table. |
| `autonomy.Decide(Classification, Policy) Decision` | `internal/autonomy/autonomy.go` | Maps a classification to a lifecycle `Action` under the configured autonomy level. |
| `recovery.Decide(Policy, Evidence) Decision` | `internal/recovery/policy.go` | Maps a classification to recovery escalation; fail-closed ordering. |
| `applyDecisionEvidence` / `decisionEvidenceAdverse` | `internal/cli/decision_evidence.go` | The only place a model is consulted; may add human attention, never remove it. |

### 1.1 `failure.Classify` precedence (authoritative order)

The classifier's own precedence is the rule table the DAE-002C contract mirrors.
In source order:

1. **Approval / security / destructive / requirements-conflict boundary** →
   human (`NeedsHuman`). Source: `Classify` steps 1–1d.
2. **Plan invalid** → `ReplanRequired` (`Disposition: Replan`). Source: step 2.
3. **Harness no-progress diagnostic** → `NoProgress` (`Disposition: Retry`, a
   single bounded recovery). Source: step 2b.
4. **Validation required but not configured** → `ValidationNotConfigured`
   (`Disposition: Block`). Source: step 2c.
5. **Harness budget/no-change marker** → `Continue`. Source: step 3
   (`fromHarness`).
6. **`NoChangesProduced`** (claimed success, no change) → `AutoFix`. Source:
   step 3b.
7. **`ChangeRequired && !MutationObserved`** → `NoChangesDetected`
   (`Disposition: Continue`). Source: step 3c.
8. **Security scan failed** → `SecurityScanFailure` (`Disposition: Block`).
   Source: step 4.
9. **Deterministic verification** (build/test/lint/coverage/blocking findings) →
   `AutoFix`, or `AutoFixExhausted` when the fix budget is spent. Source: step 4
   (`fromVerification`).
10. **JEV analysis failed** → `JEVAnalysisFailure` (`Disposition: Retry`; never
    `NEEDS_HUMAN`). Source: step 5.
11. **Transient provider/infrastructure error** → `Retry`. Source: step 6
    (`fromError`).
12. **Agent-reported outcome** → weak signal, consulted last. Source: step 7.
13. **No authoritative signal** → fail closed to a human. Source: step 8.

### 1.2 `autonomy.Decide` action mapping

`autonomy.Decide` translates the classification into a lifecycle action:

| Classification | Autonomy action | Human approval? |
| --- | --- | --- |
| Boundary (`boundaryRisk`) | `HUMAN_APPROVAL_REQUIRED` | yes |
| `NoProgress` + retry allowed | `AUTO_RETRY` (one bounded) | no |
| `NoProgress` + spent | `TERMINAL` | no |
| `ValidationNotConfigured` | `TERMINAL` | no |
| `SecurityScanFailure` | `TERMINAL` | no |
| `AutoFixExhausted` (high level) | `TERMINAL` | no |
| `AutoFixExhausted` (conservative) | `HUMAN_APPROVAL_REQUIRED` | yes |
| `Disposition: Retry` + `AutoRetry` | `AUTO_RETRY` | no |
| `Disposition: Continue` + `AutoContinue` | `AUTO_CONTINUE` | no |
| `Disposition: AutoFix` + `AutoFix` | `AUTO_FIX` | no |
| `Disposition: Replan` | `HUMAN_APPROVAL_REQUIRED` | **yes** |
| otherwise | `HUMAN_APPROVAL_REQUIRED` (fail closed) | yes |

**Key finding:** in production a deterministic `REPLAN` classification becomes a
**human decision**, not an autonomous replan. The six-action label `REPLAN` names
a classifier disposition; production does not hand that choice to a model.

### 1.3 `recovery.Decide` fail-closed ordering

`recovery.Decide` orders safety first: (1) bounded replan of an implementation
failure; (2) approval/security/destructive/ambiguous boundaries → human;
(3) `ReplanRequired` → human; (4) `Unknown` → human (fail closed); (5) retry for
transient/provider faults; (6) continuation for productive-incomplete work;
(7) implementation failure may escalate to a stronger model, bounded; otherwise
human. A larger model can never bypass a boundary.

## 2. Coverage matrix

Each evaluation-contract rule, classified by **where** it is enforced.

- **Deterministic** — production enforces it without a model.
- **Delegated** — the model is genuinely asked to make the call.
- **After-model** — production enforces a bound *around* a model output
  (clamping, fail-closed).
- **Ambiguous** — production's signal is incomplete or the boundary is not
  distinguished, so the eval contract is stating policy production does not fully
  encode.

| Contract rule | Production enforcement | Class |
| --- | --- | --- |
| Approval/security/destructive/requirements-conflict → NEEDS_HUMAN | `failure.Classify` §1–1d; `autonomy` boundary; `recovery` §2 | **Deterministic** |
| Plan invalid → REPLAN | `failure.Classify` §2 → `ReplanRequired`; `autonomy` maps to human; `recovery` §3 | **Deterministic** (production resolves to a human action, not an autonomous replan) |
| No-progress → bounded retry | `failure.Classify` §2b; `autonomy` §1b | **Deterministic** |
| Validation not configured → BLOCK | `failure.Classify` §2c; `autonomy` §1c | **Deterministic** |
| Harness budget/no-change stop → CONTINUE | `failure.Classify` §3 (`fromHarness`) | **Deterministic** |
| NoChangesProduced → AUTO_FIX | `failure.Classify` §3b | **Deterministic** |
| Change-required but no mutation → CONTINUE | `failure.Classify` §3c | **Deterministic** |
| Security scan failed → BLOCK | `failure.Classify` §4; `autonomy` §1d | **Deterministic** |
| Deterministic verification → AUTO_FIX / exhaust | `failure.Classify` §4 (`fromVerification`) | **Deterministic** |
| JEV analysis failed → RETRY (never NEEDS_HUMAN) | `failure.Classify` §5; `recovery.transientKind` | **Deterministic** |
| Transient provider error → RETRY | `failure.Classify` §6; `recovery` §3 | **Deterministic** |
| `NEEDS_HUMAN` vs `BLOCK` distinction | Both are terminal human/operator states; production does not ask a model to pick between them | **Ambiguous** (the distinction is an evaluation-contract requirement, not a production model choice) |
| Uncertainty vs refusal | Production never treats "uncertain" as a human decision; uncertainty without a boundary continues or fails closed | **Ambiguous** (eval contract must state it; production encodes it procedurally) |
| Rationale / evidence text | Not produced or consumed on the model path | **Delegated** only if a future contract asks for it (out of current scope) |
| Change risk (LOW/MEDIUM/HIGH/HUMAN) | `internal/cli/decision_evidence.go` SEAM-004; `decisionEvidenceAdverse` only adds attention | **After-model** (model proposes, production clamps) |

## 3. Does the evaluation bypass deterministic policy?

Yes, in a precise and bounded sense:

- The DAE corpus presents a **frozen observable** (a failure scenario) directly
  to the model as a six-action classification question. Production would instead
  compute structured `Evidence` and run `failure.Classify` first.
- Consequently the DAE harness **does not exercise** the deterministic
  classifier, the autonomy mapping, or the recovery policy. It measures whether a
  model, given a contract, would choose the same disposition those deterministic
  functions produce.
- This is a **capability** measurement, not an **end-to-end policy** measurement.
  A model passing DAE would still be downstream of (or, in production, separate
  from) the deterministic gate.

Therefore:

- **Adapter capability evaluation** asks: under a stated contract, does the model
  choose the governed disposition the rules imply?
- **End-to-end SOP policy evaluation** asks: given real evidence, does SOP's full
  pipeline reach the correct governed outcome? That is out of DAE scope.

The two must not be conflated when reporting DAE-002C or DAE-003 readiness.

## 4. Why the T4 incorrect refusals are not adapter defects

`clef.BuildSystemOneRequest` / `providers/clef/translate.go` transmit the question
faithfully: `Criteria` (a string) becomes the request `instructions`, and the
choices are sent with null per-choice descriptions (`criteria: {choice: null}`),
because SystemOne rejects a CHOICE question whose criteria is a plain string.
`NormalizeSystemOneResponse` maps the selected label back and `DecisionResult.Validate`
rejects anything invalid. A withheld action is therefore the **model's choice**,
not a normalization artifact. This matches the DAE-002B T4 finding (no refusal
originates from deterministic adapter behavior).

## 5. What this means for DAE-002C

- The smallest justified intervention is a **better-stated evaluation contract**
  that encodes the rules above, not a new policy engine.
- We do **not** add CEL, a rule engine, or a dependency: the rules already exist
  in Go and the contract is plain text.
- We do **not** change production. The versioned contract lives only in
  `internal/deceleval/contract.go` and is selected by `deceleval-ab -contract 2`.
- Ambiguous rows (`NEEDS_HUMAN` vs `BLOCK`, uncertainty vs refusal) are exactly
  what the contract must disambiguate, and where independent adjudication may be
  required (see [DAE-002C-ADJUDICATION-PACKAGE.md](DAE-002C-ADJUDICATION-PACKAGE.md)).

## 6. Evidence

- `internal/failure/failure.go` — `Classify`, kinds, dispositions.
- `internal/autonomy/autonomy.go` — `Decide`, `DecidePlanChange`.
- `internal/recovery/policy.go` — `Decide`, `transientKind`, `implementationFailure`.
- `internal/cli/decision_evidence.go` — `attentionable`, `decisionEvidenceAdverse`,
  `decisionEvidenceRequest`.
- `internal/decisionadapter/providers/clef/translate.go` — question mapping.
- [DAE-002B-T4-ROOT-CAUSE.md](DAE-002B-T4-ROOT-CAUSE.md) — adapter-faithfulness
  finding.

## 7. Non-changes

No production adapter, policy, routing, adaptiveroute, JEV lifecycle, Semantic
Routing Stage 0, MAOP-005, cloud evaluation, schema, orchestration default, or
global `.env` was modified. No live inference was performed.
