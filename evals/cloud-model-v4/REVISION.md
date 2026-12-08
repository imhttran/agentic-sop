# Revision 4 provenance — D1 scope and D7 verdict semantics

Status: **frozen and independently qualified; not yet executed.** No live
inference selected any value here. The operator approved each correction before
this revision was created.

## Base

- Revision 1: `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
- Revision 2: `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`
- Revision 3: `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48`
- Revision 4: `bf2033e583cd079ff4affc02c65f9650ec8b608594eebefcf6c06450822b2510`

Revisions 1–3 are preserved byte for byte.

## 1. D1 — state the edit scope

`S2-IMP-01` now ends with "Change only `limiter.go`; do not modify tests,
`go.mod`, or any other file." `S2-IMP-02` ends with "Change only `limiter.py`; do
not modify tests or any other file."

`allowed_paths` was already `["limiter.go"]` / `["limiter.py"]`; the prompt now
states what the harness enforced. Scope enforcement is not weakened: a test-file
edit still fails, and the visible and hidden functional checks are unchanged.

## 2. D7 — define the verdicts

Both assessment prompts carry the same mutually exclusive definitions:

- **ACCEPT**: the evidence demonstrates that the proposition is correct.
- **REJECT**: the evidence demonstrates that the proposition is false.
- **UNSUPPORTED**: the evidence neither demonstrates nor refutes it.

Both require **at least two distinct quoted fragments**, which the scorer already
enforced but the prompts did not state.

## 3. D7 — fix the `S2-ASM-01` rubric

Revision 3's conditions could all be satisfied by the supplied defective diff
(signature kept; the failure *explained* by the diff; one file changed). Revision
4 requires the supplied test output to show the suite **passing** and maps a
change-caused failure to `REJECT`. The reference label stays `REJECT`; the
artifact and hidden evidence are unchanged.

## 4. D7 — make `S2-ASM-02` genuinely undecidable

Revision 3's claim ("a null-pointer bug in `OrderService.create`") was refuted by
the visible null guards, so the intended `UNSUPPORTED` label conflicted with the
evidence. Revision 4 states a claim the source cannot settle: an NPE **under
concurrent use**, because `OrderRepository` stores orders in a `HashMap`. The
source neither demonstrates an NPE (no concurrency code or test shows one) nor
proves it impossible (the map is not thread-safe). The reference citations now
quote the map and the write path, which is what makes the evidence insufficient.
The label remains `UNSUPPORTED`, and the capability under test — decide whether
the evidence actually supports a claim — is unchanged.

## 5. Companion harness change

`internal/cloudeval/prompt.go` assessment output requirement is now "Base the
verdict only on the supplied evidence and any rubric it contains." The previous
text named a diff, test output, and rubric that `S2-ASM-02` does not supply, and
the independent review flagged it as a direct contradiction. This is a prompt-text
change only: scoring, acceptance, retry behavior, and accounting are untouched.
The harness revision is `lanea-validation-v3`; revisions `v1`/`v2` remain
attributed to earlier records. Lane A behavior is identical to `v2`.

## 6. Unchanged (verified)

- 16 of 17 fixture trees; 27 of 29 references (both frozen D7 labels unchanged).
- 25 of 29 workload definitions; the four changed prompts keep their task limits,
  allowed paths, acceptance kinds, and fixtures.
- `pricing.json` and the stage split (byte-identical hashes).
- Held-out and smoke workloads untouched; no candidate-specific text.

## 7. Independent qualification

An independent reviewer saw only the model-visible inputs (no candidate
identities, results, or expected verdicts) and independently returned **REJECT**
for `S2-ASM-01` and **UNSUPPORTED** for `S2-ASM-02`, rating both low-ambiguity
with no blocking problem. Deterministic positive and negative controls are in
`internal/cloudeval/stage2b_qualification_test.go`.

## 8. Security scope

`evals/cloud-model-v4/fixtures` is added to the reviewed `security.exclude` list
for the same reason as revisions 1–3.

## 9. Authorization

Revision 4 and the Stage 2B re-run are proposals. Live inference remains blocked
until the operator signs the Stage 2B packet.
