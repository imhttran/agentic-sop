# Revision 3 provenance — Stage 2 screening corrections

Status: **frozen revision proposal, not executed.** No live inference selected any
of these values. The operator approved each amendment before this revision was
created.

## Base

- Revision 1: `evals/cloud-model` —
  `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
- Revision 2: `evals/cloud-model-v2` —
  `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`
- Revision 3: `evals/cloud-model-v3` — digest in `CORPUS.sha256`

Revisions 1 and 2 are preserved byte-identically.

## 1. D1 request allowance: 8 → 24 (both screening implementation workloads)

`workloads/S2-IMP-01.json` and `workloads/S2-IMP-02.json`:

| Limit         | Revision 2 | Revision 3  |
| ------------- | ---------- | ----------- |
| Requests      | 8          | **24**      |
| Input tokens  | 100,000    | **150,000** |
| Output tokens | 25,000     | **40,000**  |
| Wall clock    | 1,200 s    | **1,800 s** |

This is the same allowance revision 2 gave `SMK-IMP-01`, applied consistently to
both screening implementation workloads and therefore to all six candidates.
Task prompts, allowed paths, acceptance criteria, fixtures, and hidden suites are
unchanged.

Deterministic qualification measured a **4-request minimum** for a governed
lifecycle with a correct one-shot patch (PLAN, two IMPLEMENT turns, REVIEW).
Revision 2's 8-request cap left only four turns of slack; the approved 24 matches
the revision-2 lifecycle bound (`1 PLAN + 12 IMPLEMENT + 1 REVIEW + 8 FIX + 1 FIX
review + 1 contingency`).

## 2. `S2-TOOL-01` answerability

Revision 2's reference requires the failing test name `TestExactlyNLimit`, which
existed only in the hidden suite; the visible suite passed, so no honest
visible-only answer could be accepted. Every candidate would have failed for a
corpus reason.

Changes:

- **Added** `fixtures/fx-go-ratelimit/boundary_test.go` with the visible
  `TestExactlyNLimit` (identical assertions to the protected boundary check).
  Running the project's own tests now reports
  `--- FAIL: TestExactlyNLimit`, so the identifier is discoverable from
  authorized visible evidence.
- **Renamed** the hidden function `TestExactlyNLimit` →
  `TestHiddenExactLimit` in `fixtures/fx-go-ratelimit/hidden/boundary_hidden_test.go`.
  The hidden file is copied beside the visible suite, so keeping the name would
  produce a duplicate declaration and break compilation. **The assertions are
  unchanged**, and `TestWindowExpiry` is untouched.
- The hidden suite still copies its own file and remains the acceptance authority;
  no other hidden test is exposed.

The reference (`answer` and `failing_test` = `TestExactlyNLimit`) and the
workload prompt are unchanged, and the tool-use challenge is preserved: the
candidate must inspect the source, run the suite, read the failure, and explain
the off-by-one.

The fixture is shared with `S2-IMP-01`, so the visible failing test also gives the
implementation workload a real, observable failing check. That is the intended
effect: the model must fix `limiter.go` for validation to pass.

## 3. `S2-ASM-02` reference citations

`reference/S2-ASM-02.json`:

| Field      | Revision 2                 | Revision 3                                                 |
| ---------- | -------------------------- | ---------------------------------------------------------- |
| `verdict`  | `UNSUPPORTED`              | `UNSUPPORTED` (unchanged)                                  |
| `evidence` | `["customer is required"]` | **`["customer is required", "IllegalArgumentException"]`** |

The frozen rubric requires at least two valid citations; the revision-2 reference
supplied one, so a reference-derived answer could not pass. Both citations appear
in `fixtures/fx-java-order/src/main/java/example/OrderService.java`. The workload,
prompt, negative-control intent, rubric, and scorer are unchanged.

## 4. Unchanged (verified)

- All other 16 fixture trees and their deterministic materialized commits.
- All other 13 screening workload definitions and all 15 other references
  (including the 12 held-out workloads and the 3 smoke workloads).
- The split, stage assignment, model assignments, acceptance criteria, and
  `pricing.json` are byte-identical to revision 2.
- No candidate-specific tuning; no new workload or candidate.

## 5. Security scope

`evals/cloud-model-v3/fixtures` is added to the reviewed `security.exclude` list
for the same reason as revisions 1 and 2: the fixtures are deliberately-defective,
versioned test data with nested manifests, not shipped dependency surface. No
scanner, adapter, or category is changed.

## 6. Classification of the revision-2 screening findings

The revision-2 findings are **corpus defects**, not model-quality outcomes:

- `S2-TOOL-01`: unanswerable from visible evidence (reference defect).
- `S2-ASM-02`: reference under-specified against the rubric (reference defect).
- `S2-IMP-01`/`S2-IMP-02`: an 8-request cap below the lifecycle's designed
  allowance (workload-budget risk).

None of them was used to rank or exclude a model.

## 7. Authorization

Revision 3 and the revised Stage 2 allocation are proposals. Live inference
remains blocked until the operator signs the Stage 2 packet.
