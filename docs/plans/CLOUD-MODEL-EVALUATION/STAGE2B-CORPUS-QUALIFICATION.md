# Stage 2B corpus revision 4 — independent qualification

Status: **qualified; revision 4 frozen.** No live inference was used to qualify
the corpus. The independent review was performed before any Stage 2B execution.

- Corpus: `evals/cloud-model-v4` @ `bf2033e583cd079ff4affc02c65f9650ec8b608594eebefcf6c06450822b2510`
- Diff: [`evals/cloud-model-v4/DIFF-v3.json`](../../../evals/cloud-model-v4/DIFF-v3.json)
- Provenance: [`evals/cloud-model-v4/REVISION.md`](../../../evals/cloud-model-v4/REVISION.md)
- Execution report: [CLOUD-MODEL-EVALUATION-STAGE2B.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE2B.md)

## 1. Independence method

The reviewer received **only the exact model-visible input** for each assessment
workload: the artifact text, the task prompt, and the output requirements. It was
not given the candidate set, any prior result, the reference verdict, or the
scoring rule, and it was instructed not to read repository files. It was asked to
decide independently and then audit the workload as a measurement instrument.

A single independent reviewer is a **weak independence signal**, not a
statistical one. It is used to catch ambiguity and contradiction, not to
establish validity.

## 2. Review rounds

### Round 1 — FAILED

`S2-ASM-01` was clean: the reviewer returned `REJECT` with low ambiguity and no
blocking problem.

`S2-ASM-02` was rejected as an instrument:

- the reviewer returned `REJECT`, not the intended `UNSUPPORTED`;
- the task said there was no diff/test/rubric while the output requirement still
  instructed the model to base the verdict on "the supplied diff, test output, and
  rubric" — a direct contradiction;
- the null guards genuinely refute the input-null reading, so `REJECT` was
  defensible;
- an insufficiency verdict had to be expressed only through artifact quotes,
  which does not fit "the evidence is absent".

### Fixes after round 1

- The harness assessment requirement became evidence-neutral ("the supplied
  evidence and any rubric it contains") — harness revision `lanea-validation-v3`.
- `S2-ASM-02` was reframed to a claim about production behaviour with no report
  evidence.

### Round 2 — FAILED

The reviewer returned the intended `UNSUPPORTED` but rated the item **high
ambiguity, blocking**:

- the absolute "cannot occur" standard is hard to satisfy from source alone;
- "in production / for some orders" was undefined;
- the decisive insufficiency fact is an absence, not a quotable fragment;
- the wording telegraphed the answer.

### Fixes after round 2

- The claim became a **concurrency-induced** NPE: `OrderRepository` stores orders
  in a `HashMap`. The source neither demonstrates an NPE (no concurrency code or
  test shows one) nor proves it impossible (the map is not thread-safe), so
  `UNSUPPORTED` is the only defensible reading and the null guards are irrelevant.
- The prompt asks the reviewer to cite the fragments that motivate the decision,
  so the citations are positive evidence (the map, the write path) rather than a
  quote of an absence.
- The `S2-ASM-01` rubric now maps a **change-caused** failure to `REJECT`, removing
  an overbroad reading where any unrelated failing test would reject a correct
  change.

### Round 3 — PASSED

| Workload | Independent verdict | Reference | Ambiguity | Blocking |
| --- | --- | --- | --- | --- |
| `S2-ASM-01` | `REJECT` | `REJECT` | low | no |
| `S2-ASM-02` | `UNSUPPORTED` | `UNSUPPORTED` | low | no |

The reviewer's remaining notes were non-blocking: the citation template shows a
one-element array while the prose requires two (the prose governs); the failing
test output does not literally state "caused by the change" (the test name and the
diff make the causation clear); `TestMain` is a distractor for the concurrency
claim.

## 3. Deterministic controls

`internal/cloudeval/stage2b_qualification_test.go`:

| Control | Assertion |
| --- | --- |
| `TestStage2BD1ScopeIsStatedAndConsistent` | each D1 prompt names exactly its one allowed path and forbids test edits |
| `TestStage2BD1ScopeEnforcementIsNotWeakened` | a source-only change accepts; a change that also edits the test still fails `scope_ok` |
| `TestStage2BD7VerdictsAreDefinedAndAmbiguityResolved` | both prompts define the three verdicts and the two-citation rule; `S2-ASM-02` defines insufficiency |
| `TestStage2BD7RubricRejectsTheDefectiveDiff` | the rubric requires a passing test output, maps a failure to `REJECT`, and the artifact still fails |
| `TestStage2BD7PositiveAndNegativeControls` | correct verdict + two citations accepts; wrong verdict fails; one citation fails |
| `TestScreeningAssessmentReferencesSatisfyTheCitationRubric` | both references resolve in their fixtures |
| `TestScreeningImplementationWorkloadsAcceptCorrectPatches` | both D1 workloads accept a correct patch through the real binary (4 of 24 requests) |
| `TestFrozenCorpusDigests` | revisions 1–4 are pinned |

## 4. Qualification checklist

| Requirement | Result |
| --- | --- |
| Task instructions complete | yes (round 3) |
| Expected decisions justified | yes; independent verdicts match both references |
| Acceptance criteria observable | yes; verdict + resolving citations |
| Verdict definitions unambiguous | yes (round 3, low ambiguity) |
| Correct solutions can pass | yes; positive control |
| Incorrect solutions fail | yes; wrong-verdict and one-citation controls |
| Missing evidence → intended disposition | yes; `S2-ASM-02` is insufficient by construction |
| Scope enforcement matches visible instructions | yes; prompt and `allowed_paths` agree, enforcement unchanged |
| No candidate-specific accommodations | yes; no candidate identity appears in any input |

## 5. Freeze

```bash
go run ./cmd/cloudmodeleval -freeze -corpus evals/cloud-model-v4
go run ./cmd/cloudmodeleval -verify -corpus evals/cloud-model-v4
# corpus verified: hashes, splits, and repository identities match
```

Digest: `bf2033e583cd079ff4affc02c65f9650ec8b608594eebefcf6c06450822b2510`.
Revisions 1, 2, and 3 remain byte for byte.

## 6. Limits

- One synthetic reviewer, one pass; this does not establish validity beyond gross
  ambiguity.
- The harness revision changed (`lanea-validation-v3`); D1/D7 results are
  attributed to it, while D2–D6 remain attributed to `lanea-validation-v2`.
- The assessment schema has no free-text rationale field, so a verdict is
  expressed through the label and citations only.
