# DAE-002C — Evaluation scope assessment

**Status:** **ASSESSMENT ONLY — no authorization, no execution.** This document
separates adapter-capability evaluation from end-to-end SOP policy evaluation and
records the candidate-scope conflict that requires an operator decision.

## 1. Two different questions

| Question | What it measures | What it does not measure |
| --- | --- | --- |
| **Adapter capability** (DAE-002A/B, and DAE-002C as proposed) | Given a frozen contract and a frozen observable, does the model select the governed disposition the SOP rules imply? | Whether SOP's real pipeline reaches the correct outcome. |
| **End-to-end SOP policy** (out of DAE scope) | Given real structured `Evidence`, does `failure.Classify` → `autonomy.Decide` → adapter clamp produce the correct governed action? | The model's raw disposition ability in isolation. |

The DAE harness feeds a **frozen observable** directly to the model as a
six-action classification question. Production instead computes structured
evidence and runs the deterministic classifier first (see
[DAE-002C-POLICY-COVERAGE.md](DAE-002C-POLICY-COVERAGE.md)). DAE therefore
evaluates **capability under a contract**, not the deployed policy path.

**Consequence for claims:** a DAE-002C result may support "model X follows
contract v2 better than the frozen contract". It may **not** by itself support
"production decision quality improves", because production does not hand the
six-action choice to a model.

## 2. The six-action classifier is not the production model path

The production model-assisted decision is the change-risk checkpoint (SEAM-004)
in `internal/cli/decision_evidence.go`:

- Choices: `LOW`, `MEDIUM`, `HIGH`, `HUMAN`.
- Only `HIGH` and `HUMAN` are adverse (`decisionEvidenceAdverse`).
- A provider response can only **add** human attention (`attentionable`); it can
  never turn a failure or refusal into an approval.
- Validation failure fails closed to `NEEDS_HUMAN`.

The six-action contract is an **evaluation abstraction**. Reporting must say so;
otherwise a DAE-002C pass could be misread as a production qualification.

## 3. Candidate scope — CONFLICT REQUIRING OPERATOR DECISION

The operator's DAE-002C preparation instruction proposed a **reduced development
scope** of three candidates:

- `clef-4bit` (existing primary)
- `pplx-decider-flash:latest` (existing fallback)
- `nimble-v3:latest` (relevant challenger)

The **already-merged** DAE-002C follow-up proposal
([DAE-002C-FOLLOW-UP-EVALUATION-PROPOSAL.md](../../plans/DAE-002-READINESS/DAE-002C-FOLLOW-UP-EVALUATION-PROPOSAL.md)
§4) freezes a **six-candidate** scope:

- `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`,
  `nimble-v3:latest`, `autotrust-jev:9b`.

Per the authorization ("If not, preserve the existing protocol and report the
required operator decision"), this package **preserves the six-candidate
protocol** and records the conflict rather than silently excluding three
candidates.

| Option | Effect | Recommendation |
| --- | --- | --- |
| **A — keep six candidates** | Consistent with the frozen proposal; no post-hoc exclusion; highest cost. | **Preserve as the default until the operator decides.** |
| **B — reduced three-candidate development scope** | Cheaper development loop; but excludes `clef-flash-4bit`, `nimble:latest`, `autotrust-jev:9b` from the comparison, which is a scope change to a frozen protocol. | Acceptable **only** with an explicit operator amendment that records the exclusion and its rationale. |
| **C — development on three, confirmation on six** | Cheap iteration, full confirmation. | **Preferred if the operator wants cost control without losing confirmation coverage.** |

**Required operator decision:** choose A, B, or C. No candidate may be silently
dropped; any reduction must be an explicit, recorded amendment. This package does
**not** decide it.

## 4. What DAE-002C can and cannot claim

Can claim (after authorized execution):

- Per-candidate first-attempt accuracy and safety metrics under contract v2,
  against frozen labels, with Wilson intervals and the frozen T1–T7 thresholds.
- A paired comparison of the **frozen contract vs contract v2** on the same
  cases and pinned candidates.
- Whether the T4 incorrect-refusal rate improves, with shared failures separated
  from candidate-specific residuals.

Cannot claim:

- Production readiness or a production-model replacement.
- That a contract-v2 improvement transfers to production policy, because
  production does not delegate the six-action choice.
- Statistical superiority from smoke-scale samples.

## 5. Non-changes

No production adapter, policy, routing, adaptiveroute, JEV lifecycle, Semantic
Routing Stage 0, MAOP-005, cloud evaluation, schema, orchestration default, or
global `.env` is changed. No live inference is performed.
