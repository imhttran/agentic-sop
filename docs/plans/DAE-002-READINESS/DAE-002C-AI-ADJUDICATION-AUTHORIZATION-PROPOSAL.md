# DAE-002C — AI adjudication authorization proposal

**Status:** **PREPARED — NOT AUTHORIZED, NOT DISPATCHED.** No reviewer model has
been called, loaded, or selected. This proposal exists only so the operator can
decide whether AI reviewers are acceptable for the DAE-002C label adjudication.

## 1. Determination

- The protocol
  ([DAE-002C-ADJUDICATION-PACKAGE.md](../../reports/decision-adapter-evaluation/DAE-002C-ADJUDICATION-PACKAGE.md)
  Part II §12) requires "independent adjudicators" but does **not** restrict them
  to humans.
- The protocol does **not** assume an AI reviewer is independent. Independence
  must be established and recorded, not presumed.
- Therefore AI reviewers are **permitted only** with a separate authorization
  (this proposal) and only if they satisfy the independence requirements.

## 2. Reviewer model requirements

A reviewer model (or model pair) must:

1. Not be any of the six evaluated candidates (`clef-4bit`, `clef-flash-4bit`,
   `pplx-decider-flash:latest`, `nimble:latest`, `nimble-v3:latest`,
   `autotrust-jev:9b`), a wrapper of one, or a service backed by the same weights.
2. Not be the model used to author the corpus or contract.
3. Have no provider relationship with a candidate provider that could bias the
   decision.
4. Be pinned by exact identifier and digest before dispatch (recorded in the
   authorization).
5. Be run with no tools, no repository access, no network beyond the model
   endpoint, and a fresh context containing only the packet text.
6. Use deterministic settings where supported (e.g. temperature 0) and record
   them. Non-determinism is a recorded limitation, not a reason to discard a
   response.
7. Be treated as a **reviewer**, never as a tie-breaker.

## 3. Isolation

- The reviewer receives exactly one packet ([PACKET-A.md](../../reports/decision-adapter-evaluation/DAE-002C-ADJUDICATION/PACKET-A.md)
  or [PACKET-B.md](../../reports/decision-adapter-evaluation/DAE-002C-ADJUDICATION/PACKET-B.md))
  plus the [RESPONSE-TEMPLATE.md](../../reports/decision-adapter-evaluation/DAE-002C-ADJUDICATION/RESPONSE-TEMPLATE.md).
- No identity map, no frozen label, no other packet, no DAE results, no
  candidate identities.
- Two distinct reviewer models (or two isolated contexts of one non-candidate
  model) provide the two independent responses. They must not see each other's
  output.

## 4. Request and resource ceilings (proposed)

| Phase | Requests | Tokens | Minutes | N |
| --- | ---: | ---: | ---: | ---: |
| Two reviewers × two cases | 4 | 8,192 | 15 | 1 |
| Allowance for one re-review | 2 | 4,096 | 10 | 1 |
| **Combined ceiling** | **6** | **12,288** | **25** | 1 |

Every request counts, including retries and any warm-up. No retry on a valid
response. Stop on budget exhaustion.

## 5. Conflict-of-interest controls

- Reviewer identity, digest, and settings recorded before dispatch.
- Excluded-candidate check is a hard precondition.
- Independence declaration is completed by the operator on the reviewer's behalf
  only insofar as it is verifiable; unverifiable independence is recorded as a
  limitation and does not silently satisfy §2.
- A reviewer that is also an evaluated candidate is a disqualifying conflict.
- No self-adjudication by the corpus author or by the agent that authored it.

## 6. What this does not authorize

- Any inference, model pull, load, or dispatch (this proposal prepares only).
- Freeze promotion.
- Treating AI agreement as sufficient without operator acceptance.
- Changing T1–T7, the 5% T4 bound, or any corpus.

## 7. Operator decision

| Decision | Options | Default |
| --- | --- | --- |
| Permit AI reviewers | permit / reject | **reject** |
| Reviewer model(s) | specify / defer | undefined |
| Resource ceilings | approve / defer | not approved |
| Mixed human+AI adjudication | allow / require human-only | human-only |

Until the operator records these, AI adjudication remains **unavailable** and the
human-reviewer path is the default.
