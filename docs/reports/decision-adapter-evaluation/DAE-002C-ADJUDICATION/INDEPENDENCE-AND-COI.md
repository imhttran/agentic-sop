# DAE-002C — independence and conflict-of-interest requirements

Applies to every adjudicator and the coordinator. The coordinator verifies these
before distributing any packet.

## 1. Non-negotiable exclusions

An adjudicator must **not** be:

1. the corpus author or a contributor to `disposition-ab-dev-v1.json`;
2. any of the six evaluated models, a wrapper of one, or a service backed by the
   same weights;
3. an architect of the DAE-002C contract or of the development corpus labels;
4. someone who has seen the DAE-002A/DAE-002B per-candidate results, the T4
   refusal distribution, the frozen labels for these cases, or this
   adjudication's identity map.

The corpus author must not adjudicate. The operator must not adjudicate.

## 2. Disclosure

Each adjudicator discloses, before review:

- any role in authoring the corpus, the contract, or the production decision
  policy;
- any vendor relationship with a candidate model provider;
- any prior knowledge of these specific cases;
- any relationship with another adjudicator or the coordinator that could
  influence independence.

A disclosure is not automatically disqualifying, but the coordinator records it
and the operator decides whether independence is preserved.

## 3. Recusal

If an adjudicator cannot truthfully initial every statement in the response
template's independence declaration, they must recuse before reviewing. The
coordinator replaces them only with operator approval.

## 4. Information barriers

- Adjudicators receive only the packet and the response template.
- No repository access, no `evals/decision-model/` access, no DAE report access.
- No model or inference access during review.
- No comparison or discussion between adjudicators before both sealed responses
  are returned.

## 5. AI reviewers

- AI reviewers are **not** presumed independent. Independence must be
  established, not assumed.
- An AI reviewer must not be any of the six candidates, a wrapper of one, or a
  service backed by the same weights.
- Any AI-based adjudication requires a separate bounded authorization identifying
  the reviewer model, isolation, request ceilings, and conflict-of-interest
  controls. See
  [../../../plans/DAE-002-READINESS/DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md](../../../plans/DAE-002-READINESS/DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md).
- No reviewer model is dispatched under this package.

## 6. Record keeping

For each appointment, record in the adjudication record:

- role and opaque identifier;
- independence declaration (verbatim);
- any disclosure and the operator's determination;
- the packet distribution timestamp;
- the sealed response SHA-256.
