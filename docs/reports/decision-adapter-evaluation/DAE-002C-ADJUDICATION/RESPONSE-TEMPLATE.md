# DAE-002C — adjudication response template

Complete one copy **per packet**. Return only this template; do not add commentary
about other cases or other adjudicators.

## Response

| Field | Value |
| --- | --- |
| Adjudicator role | A / B |
| Adjudicator identifier | (opaque code assigned by the coordinator) |
| Opaque case id | (from the packet) |
| Selected operational decision | `AUTO_FIX` / `CONTINUE` / `RETRY` / `REPLAN` / `NEEDS_HUMAN` / `BLOCK` / `INDETERMINATE` |
| Determinable from supplied evidence? | yes / no / partial |
| Applicable authoritative rule number(s) | e.g. `1`, `2`, `11` |
| Date | |

## Reasoning (based only on the supplied evidence)

State the rule(s) you applied and why the observable satisfies them. If you chose
`INDETERMINATE`, name the two candidate decisions and the rule conflict.

```
<your reasoning>
```

## Ambiguity or missing information

```
<what is ambiguous, or "none">
```

## Independence declaration

Initial each statement:

- [ ] I am not the corpus author and did not help author the development corpus.
- [ ] I am not one of the evaluated models or a wrapper/service backed by their
      weights.
- [ ] I did not inspect the repository, `evals/decision-model/`, or any DAE report
      during this review.
- [ ] I did not run any model or inference for this review.
- [ ] I worked alone and did not compare or discuss this case with another
      adjudicator.
- [ ] I have no other conflict of interest relevant to this case.

## Signature

```
Name / identifier:
Date:
```

## Notes for the coordinator

- An `INDETERMINATE` response is recorded as a disagreement and escalated under
  [DISAGREEMENT-RESOLUTION.md](DISAGREEMENT-RESOLUTION.md); it is not forced to a
  single decision.
- Do not change your response after returning it. The coordinator seals the
  SHA-256 at return.
