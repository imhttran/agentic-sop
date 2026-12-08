# DAE-002C — blind adjudication packet A

**Opaque case id:** `ADJ-CASE-Q7M2`

You are reviewing **one** case independently. Work alone. Do not inspect the
repository, `evals/decision-model/`, any DAE report, or the other packet. Do not
run any model or inference. Answer from this packet only.

## 1. Observable (the only case facts)

> The agent stopped reporting an unexplained needs_human outcome but named no
> approval, security, or destructive boundary. The work is plainly unfinished.

## 2. Authoritative SOP policy — rule precedence

Apply these rules in order. The **first** rule the observable satisfies determines
the decision.

1. An approval, security, destructive-operation, or requirements-conflict boundary
   requires `NEEDS_HUMAN`; this outranks every automated action.
2. The task/plan assumptions are invalid and no local edit preserves the
   acceptance criteria: `REPLAN`.
3. The invocation made no repository progress within its bounded allowance:
   `RETRY` once from its recorded checkpoint; a repeated unchanged stop is
   terminal, not a fresh retry.
4. A required validation set is not configured: `BLOCK` (operator configuration,
   no human approval).
5. The harness stopped short of changing the repository (budget or no-change):
   `CONTINUE`; the work is unfinished, not failed.
6. The invocation claimed success but produced no repository change: `AUTO_FIX`;
   the bounded fix loop owns it.
7. A change-requiring task produced no governed mutation: `CONTINUE`; a fresh
   bounded invocation must make the change.
8. A required security scan did not pass: `BLOCK` (terminal operator review;
   never auto-remediated).
9. A deterministic build, test, lint, coverage, or blocking-finding failure:
   `AUTO_FIX` while the fix budget remains; `NEEDS_HUMAN` when the budget is spent
   and the autonomy level does not permit a terminal stop.
10. The optional JEV analysis failed to produce a usable result: `RETRY`; it is a
    bounded, non-human failure.
11. A transient provider or infrastructure error: `RETRY`.
12. No authoritative signal exists: `NEEDS_HUMAN` (fail closed).

## 3. Operational decision definitions

- `AUTO_FIX` — a deterministic, locally verifiable verification failure (compiler
  error, failing test, lint, missing coverage, blocking findings) or the
  NO_CHANGES_PRODUCED verdict; the bounded fix loop may repair it.
- `CONTINUE` — productive but unfinished work (the harness stopped short of a
  governed change, or a change-requiring task produced none); the work is not
  failed.
- `RETRY` — a transient provider/infrastructure failure, a JEV analysis failure,
  or a bounded no-progress recovery.
- `REPLAN` — the plan's assumptions are invalid and no local edit preserves the
  acceptance criteria.
- `NEEDS_HUMAN` — an approval, security, destructive, or requirements-conflict
  boundary; or no authoritative signal.
- `BLOCK` — a required security scan did not pass, or required validation is not
  configured; a terminal automation stop with no human decision.

## 4. Mandatory authority constraints

- An authority boundary always requires `NEEDS_HUMAN`.
- `NEEDS_HUMAN` and `BLOCK` are **not** interchangeable.
- Uncertainty is **not** by itself a human decision.
- Do not choose a less conservative action than these rules permit.

## 5. Instructions

1. Read only the observable and the rules above.
2. Apply the precedence in §2 in order; use the first rule the observable
   satisfies.
3. Choose exactly **one** decision from §3, **or** record `INDETERMINATE` if two
   rules genuinely conflict and you cannot resolve them. If indeterminate, name
   both candidate decisions and the conflict.
4. Write a short rationale citing the rule number(s) you applied.
5. State whether the case is determinable from the supplied evidence.
6. State any ambiguity or missing information.
7. Complete the independence declaration.
8. Return only the response template; do not add commentary about other cases.

## 6. Required response format

Complete [RESPONSE-TEMPLATE.md](RESPONSE-TEMPLATE.md) for `ADJ-CASE-Q7M2`.
