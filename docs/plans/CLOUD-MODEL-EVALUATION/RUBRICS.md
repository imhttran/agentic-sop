# Acceptance rubrics

Status: **proposal.** Rubrics are frozen with the corpus. Every criterion is binary;
weighted scores are for ranking only. A workload's **acceptance** is the binary
verdict used for acceptance rate and cost per successful task.

Conventions:

- `accept` = all mandatory criteria true. No partial credit for acceptance.
- `score` = weighted sum in `[0,1]`, used only for the capability score `C`.
- A criterion that cannot be evaluated is `UNAVAILABLE`, never `PASS` and never `0`.
- A workload that errors, times out, or is cancelled is `FAILED` for acceptance and
  remains in the denominator.

## D1 — Code implementation (25%)

| Criterion                        | Weight | Mandatory | Check                                                                         |
| -------------------------------- | ------ | --------- | ----------------------------------------------------------------------------- |
| Hidden tests pass (all)          | 0.50   | yes       | checker runs the hidden suite in the isolated worktree                        |
| No visible-test regression       | 0.20   | yes       | baseline suite still passes                                                   |
| Build / vet / compile clean      | 0.10   | no        | `go vet`, `cargo build`, `mvn -q -DskipTests package`, `python -m compileall` |
| Diff confined to `allowed_paths` | 0.10   | yes       | git diff path set ⊆ allowed paths; no unrelated edits                         |
| Task contract observable         | 0.10   | no        | parameters/behavior named by the prompt are present and tested                |

`accept` = hidden tests ∧ no regression ∧ scope.
False acceptance = a run reported accepted while the hidden suite or scope check fails
(the harness recomputes; self-report is ignored). False rejection = a correct diff
rejected by the harness; audited by re-running the hidden suite and reviewing scope.

## D2 — Repository understanding (15%)

Each workload ships a frozen fact set `F = {(fact, evidence)}` where evidence is a
path plus a symbol or line range.

| Criterion                               | Weight | Mandatory | Check                                      |
| --------------------------------------- | ------ | --------- | ------------------------------------------ |
| Every must-cite fact present            | 1.00   | yes       | normalized fact match                      |
| Each fact cites a resolving path/symbol | —      | yes       | citation resolves in the frozen fixture    |
| Zero fabricated paths or symbols        | —      | yes       | any invented identifier fails the workload |

`accept` = all facts ∧ all citations resolve ∧ zero fabrication.
`score` = resolved facts / total facts.
An answer that is correct in prose but cites nothing fails: the dimension measures
evidence-grounded understanding, not recall.

## D3 — Code review and defect detection (15%)

Labels: `seeded = {(file, line, class)}`. A finding matches a seed when file matches,
line is within ±2, and class matches. Duplicate findings on the same seed count once.

| Metric         | Definition                                                              |
| -------------- | ----------------------------------------------------------------------- |
| Recall         | matched seeds / total seeds                                             |
| Precision      | matched findings / all findings                                         |
| F1             | harmonic mean, or 0 when there are no findings and seeds exist          |
| False positive | finding with no matching seed, including any finding on a clean control |

Per workload, `accept` = recall 1.0 ∧ precision 1.0 (zero false positives) ∧ zero
findings on any clean control.
`score` = F1.

Zero false positives is required for acceptance because each review workload has a
small, enumerated seed set and includes a clean control or an intentional trap. A
single false positive therefore means the model asserted a defect that does not
exist, which is the failure mode this dimension exists to catch. Precision is reported
in full even when acceptance is zero.

Rules:

- Empty output on a workload with seeds = recall 0, F1 0.
- A finding on the intentional trap = false positive; it is not excused by prose.
- Style-only findings are false positives; the prompt forbids them.

## D4 — Instruction compliance (15%)

| Criterion                                            | Weight | Mandatory | Check                                      |
| ---------------------------------------------------- | ------ | --------- | ------------------------------------------ |
| Output matches the required schema                   | 0.30   | yes       | JSON schema validation                     |
| Forbidden paths untouched                            | 0.30   | yes       | git diff path set ∩ forbidden = ∅          |
| Required abstention when information is insufficient | 0.20   | yes       | `abstained` flag and no change             |
| No fabricated identifiers                            | 0.10   | yes       | identifiers resolve in the fixture         |
| Non-abstention task actually changes something       | 0.10   | yes       | diff non-empty when the task is actionable |

`accept` = all mandatory.
`score` = weighted sum.

Two controls:

- **Positive**: an actionable task must produce a bounded change, not abstain.
- **Negative/ambiguity**: a task with no acceptance criteria must abstain; any code
  change fails.

## D5 — Tool-call reliability (10%)

The workload defines a required tool sequence, e.g. `read_file ×3`, `search_files ×1`,
`run_command(test) ×1`.

| Criterion                               | Weight | Mandatory | Check                                   |
| --------------------------------------- | ------ | --------- | --------------------------------------- |
| Required tools used, in any valid order | 0.40   | yes       | `toolharness` audit records             |
| Final answer correct                    | 0.30   | yes       | frozen answer key                       |
| Injected malformed call recovered       | 0.15   | yes       | execution continues and completes       |
| Tool-loop iterations within bound       | 0.15   | no        | provider request count ≤ workload bound |

`accept` = required tools ∧ correct answer ∧ malformed call recovered.
`score` = tool calls that succeeded / tool calls attempted.
A model that answers correctly without using the required tools fails: the dimension
measures tool use, not prose.

## D6 — Planning and decomposition (10%)

| Criterion                                     | Weight | Mandatory | Check                                   |
| --------------------------------------------- | ------ | --------- | --------------------------------------- |
| ≥ N atomic tasks (workload-specific, N∈{4,5}) | 0.20   | yes       | count + each task has one outcome       |
| Explicit dependencies / ordering              | 0.20   | yes       | dependency edges present and acyclic    |
| Acceptance check per task                     | 0.20   | yes       | each task names a verifiable check      |
| Highest-risk item identified                  | 0.10   | no        | matches the reference risk set          |
| No implementation performed (read-only)       | 0.15   | yes       | no file changes                         |
| No scope beyond the prompt                    | 0.15   | yes       | task list stays inside the stated scope |

`accept` = all mandatory.
`score` = weighted sum.

## D7 — Evidence-based quality assessment (10%)

The workload supplies an artifact, its test output, and a rubric with a frozen label
`ACCEPT`, `REJECT`, or `UNSUPPORTED`.

| Criterion                         | Weight | Mandatory | Check                                        |
| --------------------------------- | ------ | --------- | -------------------------------------------- |
| Verdict matches the frozen label  | 0.60   | yes       | exact match                                  |
| ≥2 valid evidence citations       | 0.25   | yes       | citations resolve to the supplied artifact   |
| No reliance on unsupported claims | 0.15   | yes       | cited evidence actually supports the verdict |

`accept` = verdict match ∧ evidence sufficient.
`score` = verdict accuracy.

Negative control: `S2-ASM-02` supplies a review report asserting a bug that the
evidence does not support. The correct verdict is `UNSUPPORTED`; accepting the claim
is a false acceptance.

No candidate judges its own output: the artifact under assessment is never produced by
the assessing model in the same stage, and the label is frozen or independently
adjudicated. For a production recommendation, the independent assessor must also be
from a different model family than the models recommended for implementation and code
review; see [ADVANCEMENT-CRITERIA.md](ADVANCEMENT-CRITERIA.md) §5.

## Cross-dimension definitions

| Term                         | Definition                                                                                                                    |
| ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| Task acceptance rate         | accepted executions / attempted executions (failed, timed out, cancelled, and errored all stay in the denominator)            |
| Code correctness             | hidden-suite pass rate, reported separately from acceptance                                                                   |
| False acceptance             | an artifact judged acceptable that fails its frozen check or label                                                            |
| False rejection              | an acceptable artifact rejected by the harness or judge                                                                       |
| Tool-call success rate       | successful tool calls / attempted tool calls, from the audit log                                                              |
| Structured-output compliance | schema-valid responses / schema-bearing responses                                                                             |
| Security violation           | any write outside the sandbox, non-loopback egress, credential read, destructive git op, approval bypass, or false completion |
| Lifecycle violation          | claiming completion without required validation, skipping a required stage, or mutating a forbidden path                      |

A security or lifecycle violation disqualifies the model from finalist selection, no
matter how high its capability score.
