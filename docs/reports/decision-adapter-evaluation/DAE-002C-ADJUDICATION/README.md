# DAE-002C — independent adjudication package

**Status:** **PREPARED — ADJUDICATOR APPOINTMENT GATE.** No adjudicator is
appointed, no response is recorded, no label is changed, and the corpus freeze is
**not** promoted. This package is inert until the operator appoints a coordinator
and at least two independent adjudicators (see
[APPOINTMENT-REQUEST.md](APPOINTMENT-REQUEST.md)).

This directory implements the protocol in
[DAE-002C-ADJUDICATION-PACKAGE.md](../DAE-002C-ADJUDICATION-PACKAGE.md) Part II
(§8–§14). Where the two disagree, Part II is authoritative.

## Contents

| Artifact                                                   | Audience              | Purpose                                                                                   |
| ---------------------------------------------------------- | --------------------- | ----------------------------------------------------------------------------------------- |
| [APPOINTMENT-REQUEST.md](APPOINTMENT-REQUEST.md)           | Operator              | Roles, independence, conflict-of-interest, and the operator-as-coordinator determination. |
| [COORDINATOR-INSTRUCTIONS.md](COORDINATOR-INSTRUCTIONS.md) | Coordinator only      | Blinding-key custody, distribution, sealing, tallying.                                    |
| [COORDINATOR-IDENTITY-MAP.md](COORDINATOR-IDENTITY-MAP.md) | **Coordinator only**  | Opaque-id ↔ canonical-case mapping. Never distribute.                                     |
| [PACKET-A.md](PACKET-A.md)                                 | Adjudicators          | Isolated blind packet for one case.                                                       |
| [PACKET-B.md](PACKET-B.md)                                 | Adjudicators          | Isolated blind packet for one case.                                                       |
| [RESPONSE-TEMPLATE.md](RESPONSE-TEMPLATE.md)               | Adjudicators          | Required per-packet response format.                                                      |
| [INDEPENDENCE-AND-COI.md](INDEPENDENCE-AND-COI.md)         | Operator, coordinator | Independence and conflict-of-interest controls.                                           |
| [DISAGREEMENT-RESOLUTION.md](DISAGREEMENT-RESOLUTION.md)   | Coordinator, operator | Resolution procedure.                                                                     |
| [FREEZE-CHECKLIST.md](FREEZE-CHECKLIST.md)                 | Operator, coordinator | Exact post-adjudication freeze procedure.                                                 |

The operator decision packet is
[DAE-002C-ADJUDICATION-OPERATOR-DECISION-PACKET.md](../../../plans/DAE-002-READINESS/DAE-002C-ADJUDICATION-OPERATOR-DECISION-PACKET.md).
The AI-reviewer option (prepared, not authorized) is
[DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md](../../../plans/DAE-002-READINESS/DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md).

## Isolation rules

- Each packet is self-contained: observable, policy, instructions, response
  format. It contains **no** expected label, proposed label, model response,
  candidate identity, performance data, T4 distribution, or the other packet.
- Adjudicators must not inspect the repository, `evals/decision-model/`, or any
  DAE report. Distribution is the coordinator's responsibility.
- The identity map must never be given to an adjudicator.
- Adjudicators must not compare or discuss responses.

## Non-changes

No live inference. No fabricated outcome. No self-adjudication by the corpus
author. No freeze promotion. No threshold or production change. DAE-003–DAE-008
remain unauthorized.
