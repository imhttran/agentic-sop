# DAE-002C — disagreement-resolution procedure

Implements [DAE-002C-ADJUDICATION-PACKAGE.md](../DAE-002C-ADJUDICATION-PACKAGE.md)
Part II §11. The coordinator applies this exactly; the operator makes the final
acceptance decision.

## 1. Inputs

Per opaque case, the coordinator has two sealed responses (adjudicator A and B).
Each response is one of:

- a single decision from the six-action set; or
- `INDETERMINATE` naming two candidate decisions and a conflict.

The coordinator also has the frozen label from the identity map.

## 2. Resolution matrix

| A | B | Disposition |
| --- | --- | --- |
| decision X | decision X | **Agreement.** If X equals the frozen label → label stands. If X differs → **proposed label change**. |
| decision X | decision Y (X≠Y) | **Disagreement.** Escalate to the operator with both rationales. |
| `INDETERMINATE` | any | **Disagreement.** Escalate; include the named conflict and the other response. |
| `INDETERMINATE` | `INDETERMINATE` | **Escalate.** Record both conflicts; do not merge them into a decision. |

## 3. Rules

- The coordinator **never** breaks a tie, picks a winner, or reinterprets a
  decision.
- A model (including an AI reviewer) **never** breaks a tie.
- An agreement that differs from the frozen label is a **proposed change**, not an
  automatic change; the operator must accept it.
- A disagreement is resolved by the **operator**, who records the chosen
  disposition and the rationale for overriding or accepting an adjudicator.
- If the operator cannot resolve a disagreement, the label remains **unresolved**
  and the corpus is **not** frozen; do not fabricate a decision.

## 4. Recording

For each case, the sealed tally records:

- both decisions and rationales;
- the agreement/disagreement/indeterminate classification;
- the frozen label;
- the proposed disposition;
- the operator's final acceptance (or `unresolved`).

## 5. Effect on the corpus

- Label stands → no corpus change; freeze may proceed after the operator accepts.
- Proposed change accepted → new corpus version, revalidation, new digest
  ([FREEZE-CHECKLIST.md](FREEZE-CHECKLIST.md)).
- Unresolved → **no freeze, no execution**.
