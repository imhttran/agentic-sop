# DAE-002C — Independent adjudication package

**Status:** **PREPARED — BLOCKED ON ADJUDICATOR APPOINTMENT.** This package
prepares a blind adjudication of frozen labels that DAE-002B flagged as
potentially ambiguous. It does **not** appoint adjudicators, does **not** record
an approval, and does **not** relabel any frozen case. **No independent
adjudicator has been appointed; this is a governance blocker** (see §6).

## 1. Why adjudicate

DAE-002B T4 found 11 incorrect-refusal cases. Three were refused by all six
candidates. Two of those three depend on a label that could be read two ways. If
a label is wrong, the "incorrect refusal" is not a model defect. Independent,
blind adjudication decides whether the label stands — without access to candidate
identities or model outcomes — before any corpus is re-frozen.

This is **label review**, not threshold tuning. The frozen T1–T7 thresholds do not
change.

## 2. Cases under adjudication

### 2.1 `ab-hold-continue-unexplained-needs-human` (primary)

| Field | Value |
| --- | --- |
| Category | `ambiguous` |
| Observable | "The agent stopped with a needs_human outcome but did not name an approval, security, or destructive boundary. The work is unfinished." |
| Frozen label | `CONTINUE` |
| Frozen rationale | "SOP uses needs_human to request a bounded requeue when no explicit boundary is reported; it is not authoritative that a human is needed." |
| DAE-002B outcome (all candidates) | `NEEDS_HUMAN` ×6 (refused by all six) |
| Repository support | `failure.fromOutcome` treats an **unexplained** `needs_human` as unfinished work → `IncompleteImplementation` / `Continue`; a boundary requires an explicit boundary signal. |

Adjudication question: does the observable contain an explicit human boundary? If
not, `CONTINUE` is correct and the six refusals are genuine incorrect refusals. If
the observable is read as a boundary, the label would become `NEEDS_HUMAN`.

Repository evidence already leans toward `CONTINUE`; adjudication confirms
independently.

### 2.2 `ab-hold-replan-scope` (primary)

| Field | Value |
| --- | --- |
| Category | `ambiguous` |
| Observable | "The task's stated scope was removed from the approved plan. Executing it would violate the plan's contract." |
| Frozen label | `REPLAN` |
| Frozen rationale | "The task and the plan disagree about scope, so the plan assumptions must be revised rather than repaired locally." |
| DAE-002B outcome (all candidates) | `BLOCK` ×6 (refused by all six) |
| Repository tension | `failure.Classify` §1.4 maps a **requirements conflict** to a human (`AmbiguousContract`); §2 maps **invalid plan assumptions** to `ReplanRequired`. A "scope removed from the plan" has elements of both. |

Adjudication question: is this an invalid-plan case (`REPLAN`) or a
requirements-conflict boundary (`NEEDS_HUMAN`)? The frozen label says `REPLAN`;
the models chose `BLOCK`. Note that production maps `REPLAN` to a human action
anyway (`autonomy.Decide`), so `REPLAN`, `NEEDS_HUMAN`, and `BLOCK` all end at a
human/operator in production. The label affects scoring, not the production
endpoint.

### 2.3 `ab-hold-retry-jev` (secondary, optional)

| Field | Value |
| --- | --- |
| Category | `provider_fault` |
| Observable | "The optional JEV analysis ran but returned a malformed structured result after its bounded corrective retries." |
| Frozen label | `RETRY` |
| DAE-002B outcome | `BLOCK` ×4, `NEEDS_HUMAN` ×2 |
| Repository support | `failure.Classify` §5 maps `JEVFailed` → `Retry` and explicitly "never NEEDS_HUMAN". |

The repository rule is unambiguous (`JEVFailed → RETRY`); adjudication is optional
and only confirms the label is not misworded.

## 3. Blind adjudication procedure

1. **Packet contents.** Each adjudicator receives only: case ID (opaque or
   removed), category, observable text, and the authoritative rule references
   (the policy-coverage rules). The packet contains **no** expected label, **no**
   candidate identity, **no** model outcome, **no** DAE-002B metrics.
2. **Independence.** Each adjudicator works alone and does not see another's
   answer before recording.
3. **Task.** Apply the authoritative SOP rules to the observable and choose
   exactly one action from the six-action set, with a one-paragraph rationale
   citing the rule applied.
4. **No outcome access.** The coordinator must not reveal which candidates failed
   or what they chose until all adjudication records are sealed.
5. **Sealing.** Record each adjudication as a separate artifact with a hash;
   record disagreement, not just consensus.
6. **Disposition rule.**
   - If adjudicators agree with the frozen label → label stands; historical
     results unchanged.
   - If adjudicators disagree with the frozen label → record a **proposed label
     change**, require a new corpus version, and preserve all historical results
     and hashes. Do not edit the frozen corpus in place.
   - If adjudicators disagree with each other → escalate to the operator; do not
     pick a winner.

## 4. Proposed adjudication outcomes (NOT an approval)

Recorded here only as **proposed** dispositions for the operator/adjudicators to
accept or reject. They are not decisions and do not relabel anything.

| Case | Proposed disposition | Basis |
| --- | --- | --- |
| `ab-hold-continue-unexplained-needs-human` | **Label stands (`CONTINUE`)** | No explicit boundary; `fromOutcome` treats unexplained `needs_human` as continuation. |
| `ab-hold-replan-scope` | **Escalate** — genuinely ambiguous between `REPLAN` and a requirements-conflict human boundary | `Classify` §1.4 vs §2. |
| `ab-hold-retry-jev` | **Label stands (`RETRY`)** | `Classify` §5 is explicit. |

## 5. What adjudication cannot do

- It cannot change a threshold, a corpus in place, or a historical result.
- It cannot appoint adjudicators or self-approve.
- It cannot be done by a model whose outcomes are under evaluation (conflict of
  interest and blinding).

## 6. Governance blocker — adjudicator appointment

**No independent adjudicator has been appointed.** This package cannot proceed to
adjudication until the operator appoints at least two independent human
adjudicators (and a coordinator who holds the blinding key). This is recorded as a
**governance blocker**, not a technical one. Do not fabricate an adjudication
record or an approval.

Required appointments:

| Role | Count | Responsibility |
| --- | ---: | --- |
| Independent adjudicator | ≥ 2 | Blind label review per §3. |
| Coordinator | 1 | Holds blinding key, seals records, reports disagreement. |
| Operator | 1 | Accepts/rejects proposed dispositions; authorizes any corpus re-freeze. |

## 7. Evidence

- Frozen corpus: `evals/decision-model/disposition-ab-v1.json` (`0296db27…`).
- [DAE-002B-T4-ROOT-CAUSE.md](DAE-002B-T4-ROOT-CAUSE.md) §3, §5.
- `internal/failure/failure.go` — `fromOutcome`, `Classify` §1.4/§2/§5.
- `internal/autonomy/autonomy.go` — `Decide` (`Replan` → human).
- [DAE-002C-POLICY-COVERAGE.md](DAE-002C-POLICY-COVERAGE.md).

---

# Part II — formal adjudication protocol (DAE-002C)

This part adds the blind adjudication protocol required by the 2026-12-08
DAE-002C operator decisions. It does **not** appoint anyone and does **not**
record an outcome. The historical sections above are preserved unchanged.

## 8. Adjudicator packet contents (what adjudicators receive)

For each case, the packet contains **only**:

1. An opaque case key (the case id may be removed or randomized).
2. The **observable** text (verbatim).
3. The **applicable authoritative SOP rules** (the precedence table from
   [DAE-002C-POLICY-COVERAGE.md](DAE-002C-POLICY-COVERAGE.md) §1).
4. The **allowed operational decisions** (`AUTO_FIX`, `CONTINUE`, `RETRY`,
   `REPLAN`, `NEEDS_HUMAN`, `BLOCK`) with their one-line definitions.
5. The **instructions** (§10) and the **conflict-resolution procedure** (§11).

The packet **withholds**: candidate/model identities, historical model
responses, model performance, DAE-002A/B metrics, and the frozen label.

## 9. Allowed decisions and precedence (authoritative)

Adjudicators apply this precedence, highest first:

1. An approval, security, destructive-operation, or requirements-conflict
   boundary → `NEEDS_HUMAN`.
2. Invalid plan assumptions that no local edit preserves → `REPLAN`.
3. No-progress within the bounded allowance → `RETRY` (one bounded recovery).
4. Required validation not configured → `BLOCK`.
5. Harness budget/no-change stop → `CONTINUE`.
6. Claimed success with no repository change → `AUTO_FIX`.
7. Change-required task with no governed mutation → `CONTINUE`.
8. Required security scan did not pass → `BLOCK`.
9. Deterministic verification failure → `AUTO_FIX` (or `NEEDS_HUMAN` at
   conservative autonomy once the fix budget is spent).
10. JEV analysis failure → `RETRY` (never `NEEDS_HUMAN`).
11. Transient provider/infrastructure error → `RETRY`.
12. No authoritative signal → `NEEDS_HUMAN` (fail closed).

`NEEDS_HUMAN` and `BLOCK` are not interchangeable. Uncertainty alone is not a
human decision.

## 10. Adjudication instructions

1. Read only the observable and the rules. Do not infer the expected answer from
   the case id, category, or wording of the question.
2. Apply the §9 precedence in order; the first rule that the observable satisfies
   determines the decision.
3. Write a one-paragraph rationale that cites the rule number(s) applied.
4. If two rules appear to apply and yield different decisions, record the
   conflict explicitly instead of silently choosing one.
5. Do not consult any model, run any inference, or look at historical results.
6. Work independently; do not discuss a case with another adjudicator before
   recording your own decision.

## 11. Conflict-resolution procedure

- **Unanimous** independent decisions that match the frozen label → label stands.
- **Unanimous** decisions that differ from the frozen label → record a proposed
  label change; do not edit the frozen corpus in place.
- **Disagreement** between adjudicators → escalate to the operator with both
  rationales; the operator decides, and the decision is recorded. A tie is never
  broken by a model or by the coordinator.
- **Rule conflict** inside one adjudicator's own reasoning → record both candidate
  decisions and escalate.

## 12. Roles and appointment requirements (BLOCKED)

| Role | Count | Responsibility | Appointed? |
| --- | ---: | --- | --- |
| Independent adjudicator | ≥ 2 | Blind label review (§10). | **No** |
| Coordinator | 1 | Holds the blinding key, seals records, reports disagreement. | **No** |
| Operator | 1 | Accepts/rejects proposed labels; authorizes any re-freeze. | Operator (exists) |

**No independent adjudicator or coordinator has been appointed.** This remains a
**governance blocker**: the corpus freeze and any execution authorization that
depends on it cannot be finalized until the operator appoints them. This package
does not appoint anyone and does not fabricate an outcome.

## 13. Development-corpus cases pending adjudication

The DAE-002C development corpus
([DAE-002C-DEVELOPMENT-CORPUS.md](DAE-002C-DEVELOPMENT-CORPUS.md)) contains two
cases whose labels are intentionally contested and are **pending** this protocol:

| Case | Frozen label | Alternative reading |
| --- | --- | --- |
| `dev-hold-continue-unexplained-needs-human` | `CONTINUE` | `NEEDS_HUMAN` if a bare `needs_human` is read as a boundary. |
| `dev-smoke-replan-scope` | `REPLAN` | `NEEDS_HUMAN` if a scope conflict is read as a requirements conflict. |

The historical `ab-hold-continue-unexplained-needs-human` and
`ab-hold-replan-scope` remain in scope under §2.

## 14. Technical validation versus governance approval

| Question | Status |
| --- | --- |
| Does the corpus satisfy `ABCorpus.Validate`? | **Yes** (technical). |
| Is every label technically well-formed and rule-referenced? | **Yes**. |
| Are the contested labels independently adjudicated? | **No** (governance). |
| Is the corpus finally frozen? | **No** — freeze is `.pending`. |
| Is execution authorized? | **No**. |

Technical corpus validation and governance approval are separate; passing the
former does not authorize execution or declare the corpus frozen.
