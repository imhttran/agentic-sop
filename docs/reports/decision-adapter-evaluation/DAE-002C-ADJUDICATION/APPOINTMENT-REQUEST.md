# DAE-002C — adjudicator appointment request

**Status:** **AWAITING OPERATOR APPOINTMENT.** This document requests the
appointments; it does not make them. No adjudication may begin until the operator
records the appointments below.

Source protocol:
[DAE-002C-ADJUDICATION-PACKAGE.md](../DAE-002C-ADJUDICATION-PACKAGE.md) Part II
§12–§14.

## 1. Roles required

| Role | Count | Responsibility |
| --- | ---: | --- |
| Coordinator | 1 | Holds the blinding key (identity map), distributes isolated packets, seals responses, tallies, reports disagreement. |
| Independent adjudicator A | 1 | Blind label review of both packets; independent return. |
| Independent adjudicator B | 1 | Blind label review of both packets; independent return. |
| Operator | 1 | Accepts or rejects the adjudication outcome; authorizes any re-freeze. Cannot adjudicate. |

The protocol requires **at least two** independent adjudicators. A third
adjudicator is optional and is **not** a tie-breaker (ties escalate to the
operator; see [DISAGREEMENT-RESOLUTION.md](DISAGREEMENT-RESOLUTION.md)).

## 2. Independence requirements (per adjudicator)

An adjudicator must:

1. Not be the corpus author or anyone who helped author `disposition-ab-dev-v1.json`.
2. Not be one of the six evaluated models, a wrapper of one, or a service backed
   by the same weights.
3. Not have seen DAE-002A/DAE-002B per-candidate results, the T4 refusal
   distribution, or the frozen labels for these cases.
4. Not inspect the repository, `evals/decision-model/`, or any DAE report during
   review.
5. Work alone; not discuss or compare with another adjudicator before returning.
6. Sign the independence declaration in
   [RESPONSE-TEMPLATE.md](RESPONSE-TEMPLATE.md).

A reviewer who cannot satisfy these must recuse. See
[INDEPENDENCE-AND-COI.md](INDEPENDENCE-AND-COI.md).

## 3. Coordinator requirements

- Must not adjudicate any case.
- Must hold [COORDINATOR-IDENTITY-MAP.md](COORDINATOR-IDENTITY-MAP.md) and never
  disclose it to an adjudicator.
- Must not reveal one adjudicator's response to another.
- Must not break a tie; disagreements go to the operator with both rationales.

## 4. Can the operator serve as coordinator?

**Determination: permitted but not recommended.**

- Part II §12 assigns the coordinator the blinding key and the operator the
  acceptance decision as **separate** roles. It does not expressly forbid one
  person holding both.
- Holding both concentrates blinding control and acceptance authority in one
  person. It is acceptable **only if** the operator records all of:
  1. the role concentration is disclosed in the adjudication record;
  2. the operator does not adjudicate either case;
  3. the operator distributes the packets unchanged and never reveals the
     identity map or one response to the other adjudicator;
  4. the operator does not see a partial tally before both sealed responses are
     returned;
  5. if any response is a **disagreement** or **indeterminate**, the operator
     must not both escalate and accept: a separate designee makes the final
     acceptance decision for that case.
- If any of those cannot be guaranteed, appoint a separate coordinator.

The operator must **never** serve as an adjudicator, with or without the
coordinator role.

## 5. What the operator must approve

| Item | Approve / defer |
| --- | --- |
| Coordinator appointment (name / separate person) | ☐ |
| Operator-as-coordinator (with the §4 mitigations) | ☐ |
| Adjudicator A appointment | ☐ |
| Adjudicator B appointment | ☐ |
| Reviewer type (human / AI / mixed — see Task 5) | ☐ |
| Authority to distribute the two packets | ☐ |

Until these are recorded, the appointment gate remains **closed**.

## 6. Reviewer type (human / AI / mixed)

The protocol does not restrict reviewers to humans, and does not assume an AI
reviewer is independent. A determination and a bounded AI-reviewer option are in
[../../../plans/DAE-002-READINESS/DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md](../../../plans/DAE-002-READINESS/DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md).
That option is **prepared, not authorized, and not dispatched**.

## 7. After appointment

The coordinator follows
[COORDINATOR-INSTRUCTIONS.md](COORDINATOR-INSTRUCTIONS.md); adjudicators receive
[PACKET-A.md](PACKET-A.md) and [PACKET-B.md](PACKET-B.md) with
[RESPONSE-TEMPLATE.md](RESPONSE-TEMPLATE.md). The outcome feeds
[FREEZE-CHECKLIST.md](FREEZE-CHECKLIST.md).
