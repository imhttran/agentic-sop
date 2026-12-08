# DAE-002C — coordinator instructions

**Audience:** the appointed **coordinator only**. Do not share this document with
adjudicators.

Protocol: [DAE-002C-ADJUDICATION-PACKAGE.md](../DAE-002C-ADJUDICATION-PACKAGE.md)
Part II.

## 1. Custody of the blinding key

- You hold [COORDINATOR-IDENTITY-MAP.md](COORDINATOR-IDENTITY-MAP.md). Never give
  it to an adjudicator, and never reveal which canonical case an opaque id maps
  to, directly or indirectly.
- Store the map where adjudicators cannot read it. Do not paste it into a packet,
  a chat, or a shared document.

## 2. Distribution

- Give **each** adjudicator **both** packets (`PACKET-A.md`, `PACKET-B.md`) and
  the [RESPONSE-TEMPLATE.md](RESPONSE-TEMPLATE.md).
- Tell each adjudicator: work alone, do not inspect the repository or
  `evals/decision-model/`, do not read any DAE report, do not compare responses,
  and return one completed template per packet.
- Do not send the two adjudicators each other's responses, and do not tell them
  how the other answered.

## 3. Sealing responses

For each returned response, record:

- adjudicator role (A or B);
- opaque case id;
- the SHA-256 of the response text;
- the return timestamp.

Seal the set before opening any of it. If an adjudicator returns one packet, do
not open it until the other packet (or the deadline) is resolved, so a partial
view cannot influence the process.

## 4. Tallying

- Compare the two adjudicators' decisions per opaque case.
- Apply [DISAGREEMENT-RESOLUTION.md](DISAGREEMENT-RESOLUTION.md) exactly.
- Do not break a tie. Do not reinterpret a decision. Do not "correct" an
  adjudicator.
- Record indeterminate responses as disagreements.

## 5. What you must not do

- Do not adjudicate any case.
- Do not reveal the frozen label or any proposed label.
- Do not suggest a decision, hint at the expected answer, or discuss the policy
  with an adjudicator beyond the packet text.
- Do not run any model, inference, or compatibility probe.
- Do not promote the corpus freeze; that is the operator's step
  ([FREEZE-CHECKLIST.md](FREEZE-CHECKLIST.md)).

## 6. Hand-off to the operator

Produce a sealed tally with, per opaque case:

- adjudicator A decision and rationale;
- adjudicator B decision and rationale;
- agreement/disagreement/indeterminate;
- the frozen label (from the identity map) and whether it matches;
- the proposed disposition per [DISAGREEMENT-RESOLUTION.md](DISAGREEMENT-RESOLUTION.md).

The operator then accepts or rejects, and authorizes any re-freeze.
