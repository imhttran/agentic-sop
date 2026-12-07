# Semantic Routing Stage 0 — blind labelling template and reviewer instructions

Status: **blank template.** Do not fill it with AI-generated or model-generated
labels. Every acceptable-set label must be an independent human judgement. This
template is prepared for SR0-004 and is not authorized until the operator records
the decisions and the separate label authorization in the
[decision packet](PLAN-SEMANTIC-ROUTING-STAGE-0-OPERATOR-DECISION-PACKET.md).

## Part 1 — Reviewer packet cover sheet

```md
# SR0 blind task packet

- Corpus version: SR0-CORPUS-v____
- Opaque task ID: SR0-T____
- Reviewer: R-A | R-B | adjudicator
- Date:
- Packet hash (SHA-256):
- Return to: <local, access-controlled location>
```

Do not write the real task ID, the historical class, the router output, or the
provider/model in this packet.

## Part 2 — Task summary

```md
## Task

**Title:** <as approved for the packet>

**Description:**
<task description and relevant context only>

**Acceptance criteria:**

1. <criterion>
2. <criterion>

**Dependencies:**

- <dependency, or "none stated">

**Known file count:** unknown (do not infer one)
```

Do not add a plan, implementation notes, diff, review, validation, routing
decision, reason, escalation, outcome or model name.

## Part 3 — Class definitions for the reviewer

Use these capability descriptions, not the router's decision rules. Judge what
the task needs, not what any router would choose.

| Class    | Capability description                                                                                                                                                         |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `small`  | Localized, well-specified work with low ambiguity and low risk; a small capable model can complete it without broad reasoning or cross-cutting changes.                        |
| `medium` | Moderate reasoning, scope or risk; a mid-tier model is appropriate, but the task is not a high-consequence or cross-cutting change.                                            |
| `large`  | High reasoning demand, cross-cutting or architectural change, high ambiguity, or high-consequence safety, privacy or compliance implications; a top-tier model is appropriate. |

Adjacent sets are allowed: `small+medium` or `medium+large`. Non-adjacent sets
(`small+large`) are not allowed. If you are genuinely unsure between two
adjacent classes, record both.

## Part 4 — Label form (Reviewer A / Reviewer B)

```md
# SR0 acceptable-set label

- Opaque task ID: SR0-T____
- Reviewer: R-A | R-B
- Date:
- Acceptable set (choose one):
  - [ ] small
  - [ ] medium
  - [ ] large
  - [ ] small+medium
  - [ ] medium+large
- Sensitivity (pre-filled by the screener):
  - [ ] sensitive
  - [ ] not sensitive
  - [ ] screener unsure
- Insufficient context to label:
  - [ ] no
  - [ ] yes — reason (local only):
- Notes (optional, local only; do not quote task text in published artifacts):
```

Do not add a confidence score; the design does not use one. Do not write a router
class or a historical class.

## Part 5 — Sensitivity screen form (screener, not the class label)

```md
# SR0 sensitivity screen

- Opaque task ID: SR0-T____
- Screener:
- Date:
- Sensitive: [ ] yes [ ] no [ ] unsure
- Categories (mark all that apply; spec categories):
  - [ ] security
  - [ ] credentials / secret sensitivity
  - [ ] destructive or irreversible operation
  - [ ] approval-sensitive work
  - [ ] medical data
  - [ ] financial data
  - [ ] personal data
- Basis (local only):
```

This is a binary metadata screen. It is not the acceptable-set label and must be
recorded before the reviewer labels the task.

## Part 6 — Reviewer instructions

1. Work only from the packet. Do not open `.agent-sdlc/runs/*/routing.json`,
   `trace.json`, `report.json`, `review.json`, `validation.json` or any other
   routing/history artifact.
2. Do not run `sop`, the model-class router, or any model.
3. Do not use an AI assistant, a classifier or a model to generate, suggest or
   check a label. The label is your independent human judgement.
4. Do not discuss the task or your label with the other reviewer, the
   adjudicator, or anyone who has seen the other labels. Return questions to the
   operator instead.
5. Read the task and its acceptance criteria. Choose the smallest class that can
   reliably complete the task. Add a second adjacent class only when you are
   genuinely uncertain between those two. Never choose non-adjacent classes.
6. Mark "insufficient context" rather than guessing. The operator will decide
   whether to exclude the task.
7. Confirm the screener's sensitivity flag. If you disagree, record
   `screener unsure` or add a local note; do not silently change it.
8. Disclose if you authored the task. The operator decides whether to reassign.
9. Return the form to the local, access-controlled location. Do not commit it,
   paste it into a PR or chat, or send it to a model.

## Part 7 — What must never appear in a reviewer packet

- `routing.json`, `trace.json`, `report.json`, `review.json`, `validation.json`,
  `metrics.json`, `state.json`, `plan.md`, `implementation.md`, `fix-*.md`,
  `attempt.txt`, `diff.patch`.
- Any model class, router reason, routing source, escalation, outcome or
  historical decision.
- Any provider, model name, locality or execution target.
- Any other reviewer's labels or the adjudicator's notes.
- Any raw task text in a published artifact.

If any of these appears, stop and return the packet to the operator.

## Part 8 — Synthetic example (not a real task)

This example shows the form only. It is not part of the corpus and must not be
counted or labelled.

```md
## Task

**Title:** Add a helper that returns the sum of two integers

**Description:** Add a small pure function and a unit test covering positive,
zero, negative and mixed-sign inputs.

**Acceptance criteria:**

1. The function returns the correct sum.
2. A table-driven test covers the four cases.
3. The package builds and tests pass.

**Dependencies:** none stated
**Known file count:** unknown
```

Example label: `small` (localized, well-specified, low risk). This is a format
example, not a corpus label.

## Part 9 — Machine-readable schema

Use one JSON object per label. Keep the file local.

```json
{
  "corpus_version": "SR0-CORPUS-v1",
  "opaque_task_id": "SR0-T001",
  "reviewer": "R-A",
  "date": "YYYY-MM-DD",
  "acceptable_set": ["small"],
  "sensitivity": "sensitive",
  "insufficient_context": false,
  "notes": ""
}
```

Allowed `acceptable_set` values: `["small"]`, `["medium"]`, `["large"]`,
`["small","medium"]`, `["medium","large"]`. No other combination is valid.

## Part 10 — Handoff

- Reviewer A returns 40 forms.
- Reviewer B returns 20 forms for the assigned subset.
- The operator checks completeness and that no prohibited information is present.
- The agreement and adjudication steps are in
  [`SEMANTIC-ROUTING-STAGE-0-PREPARATION.md`](SEMANTIC-ROUTING-STAGE-0-PREPARATION.md)
  §6.
- Do not start labelling until the operator records the separate SR0-004
  authorization.
