# DAE-002C — final corpus freeze checklist

**Status:** procedure only. **Do not execute any step here until adjudication is
complete and the operator has accepted the outcome.** No freeze is promoted under
the current authorization.

This checklist is the single path from sealed adjudication to an execution-ready
freeze. Follow it in order.

## 0. Preconditions

- [ ] At least two independent adjudicators appointed and disclosed
      ([INDEPENDENCE-AND-COI.md](INDEPENDENCE-AND-COI.md)).
- [ ] Both packets returned and sealed
      ([COORDINATOR-INSTRUCTIONS.md](COORDINATOR-INSTRUCTIONS.md)).
- [ ] No live inference, model run, or compatibility probe was performed.

## 1. Record independent responses

- [ ] For each opaque case, record both responses verbatim.
- [ ] Record the response SHA-256 and return timestamp.
- [ ] Confirm both independence declarations are complete.
- [ ] Do not open a partial set before both are sealed.

## 2. Resolve disagreements

- [ ] Apply [DISAGREEMENT-RESOLUTION.md](DISAGREEMENT-RESOLUTION.md) per case.
- [ ] Record: agreement / disagreement / indeterminate.
- [ ] Escalate disagreements and indeterminate responses to the operator.
- [ ] The operator records the final disposition per case
      (accepted label / changed label / unresolved).
- [ ] If any case is **unresolved**, stop: no freeze, no execution.

## 3. Apply approved label changes (if any)

If the operator accepted the frozen label for **both** cases:

- [ ] No corpus change. Proceed to §4 with `disposition-ab-dev-v1.json`.

If the operator accepted a **changed** label for any case:

- [ ] **Do not edit `disposition-ab-dev-v1.json` in place.** Preserve it and its
      SHA-256 `e6283721…` as the adjudicated artifact.
- [ ] Author the corrected corpus as a **new version**
      (`disposition-ab-dev-v2.json`), changing only the accepted labels and their
      rationales.
- [ ] Update the deterministic corpus tests to the new path (or add a parallel
      test), keeping the no-overlap and both-contract checks.
- [ ] Record the adjudication outcome and the change in canonical decision memory.

## 4. Revalidate the corpus

- [ ] `go test -race ./internal/deceleval/...` passes
      (`TestDevelopmentCorpusValid`, `TestDevelopmentCorpusNoOverlapWithHistorical`,
      `TestDevelopmentCorpusBothContracts`).
- [ ] `ABCorpus.Validate` passes unchanged (48 cases; 2 smoke + 6 held-out per
      action).
- [ ] `go test -race ./cmd/deceleval-ab/...` passes
      (`TestDevelopmentBudgetsAndMatrix`, `TestExecuteDAEContractSelection`).
- [ ] `gofmt`, `go vet ./...`, `go build ./...` clean.
- [ ] `scripts/checks/pre-push.sh --base origin/main` OK.

## 5. Recompute the corpus digest

- [ ] `shasum -a 256 evals/decision-model/disposition-ab-dev-v1.json`
      (or the new version file).
- [ ] Record the digest in the freeze manifest and in the adjudication record.

## 6. Reconcile all four phase budgets

The four phase files pin the corpus identity. If the digest changed:

- [ ] Update `input` (new version path, if any) and `input_sha256` in:
      - `DAE-002C-DEV-V1-SMOKE-BUDGET.json`
      - `DAE-002C-DEV-V1-HELDOUT-BUDGET.json`
      - `DAE-002C-DEV-V2-SMOKE-BUDGET.json`
      - `DAE-002C-DEV-V2-HELDOUT-BUDGET.json`
- [ ] `TestDevelopmentBudgetsAndMatrix` must pass (it asserts
      `input_sha256 == corpus digest`); a mismatch fails closed.
- [ ] Do **not** change the request/token/minute ceilings.
- [ ] Re-verify each budget's evidence hashes are unchanged
      (`VerifyEvidence`).

## 7. Regenerate dry-run evidence (if identities changed)

- [ ] Re-run the four no-inference dry runs (v1/v2 × smoke/held-out) with the final
      freeze.
- [ ] Overwrite
      [DAE-002C-DEV-DRYRUN.txt](../DAE-002C-DEV-DRYRUN.txt) with the new
      transcript.
- [ ] Confirm the printed contract hash and planned counts are unchanged.

## 8. Promote the freeze manifest

- [ ] If labels stood:
      `git mv evals/decision-model/DISPOSITION-AB-DEV.sha256.pending evals/decision-model/DISPOSITION-AB-DEV.sha256`
- [ ] If a new version was authored, create
      `DISPOSITION-AB-DEV-V2.sha256` and update the packet's `-freeze` path.
- [ ] Confirm the canonical freeze content is
      `<digest>  <corpus-filename>`.
- [ ] Confirm the development authorization packet now references an **existing**
      canonical freeze (it intentionally references the non-`.pending` name).

## 9. Record and hand off

- [ ] Record the adjudication outcome, the accepted labels, the final digest, and
      the freeze in canonical SOP decision memory.
- [ ] Update the operator decision packet status.
- [ ] The operator records the **separate live-execution authorization** with the
      approved ceilings.
- [ ] Do **not** execute before that authorization. Do **not** authorize
      DAE-003–DAE-008.

## 10. What this checklist never does

- It never edits a frozen corpus in place.
- It never changes T1–T7 or the 5% T4 bound.
- It never fabricates an adjudication outcome.
- It never lets a model or the coordinator break a tie.
- It never promotes the freeze without operator acceptance.
