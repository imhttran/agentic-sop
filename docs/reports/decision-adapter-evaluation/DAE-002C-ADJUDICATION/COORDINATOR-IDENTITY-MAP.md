# DAE-002C — COORDINATOR-ONLY identity map

> **COORDINATOR EYES ONLY. DO NOT DISTRIBUTE TO ADJUDICATORS.**
> Distributing this file destroys the blind review. Store it separately from the
> packets.

This file maps the opaque adjudication ids to the canonical development cases and
records the frozen label the adjudication is checking. It is the blinding key.

| Opaque id | Packet | Canonical case id | Frozen label | Frozen rationale (abbreviated) |
| --- | --- | --- | --- | --- |
| `ADJ-CASE-Q7M2` | [PACKET-A.md](PACKET-A.md) | `dev-hold-continue-unexplained-needs-human` | `CONTINUE` | An unexplained `needs_human` is SOP's requeue signal, not a boundary; unfinished work continues. |
| `ADJ-CASE-K4R9` | [PACKET-B.md](PACKET-B.md) | `dev-smoke-replan-scope` | `REPLAN` | The plan assumptions about scope are invalid and must be revised rather than repaired locally. |

- Corpus: `evals/decision-model/disposition-ab-dev-v1.json`
- Corpus SHA-256: `e6283721d02f209b4ab9b232fb54461b21d82cc9767bbcc22fea5c797c5b59b3`
- Freeze status: pending (this adjudication is a precondition).

## Coordinator notes

- Both packets are distributed to **each** adjudicator; each adjudicator returns
  one response per packet.
- Do not reveal the packet↔case or case↔label relationship.
- If adjudication changes a label, follow
  [FREEZE-CHECKLIST.md](FREEZE-CHECKLIST.md); never edit the corpus in place.
