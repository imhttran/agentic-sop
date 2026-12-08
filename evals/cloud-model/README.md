# Cloud model evaluation corpus

Status: **frozen.** This directory is the synthetic corpus for
[PLAN-CLOUD-MODEL-EVALUATION.md](../../docs/plans/PLAN-CLOUD-MODEL-EVALUATION.md).
It contains no production code, no secrets, and no customer data. No model
request is made by loading it.

- `CORPUS.sha256` — sha256 of `manifest.json` (the freeze).
- `manifest.json` — per-fixture tree and file hashes, deterministic materialized
  commit identities, workload/reference hashes, and the frozen splits.
- `fixtures/<id>/` — synthetic repositories. `hidden/` is part of the freeze but
  is **never** materialized for the model.
- `workloads/<id>.json` — prompt, permissions, limits, acceptance kind, stage.
- `reference/<id>.json` — frozen labels, facts, verdicts, and expected hits.
- `pricing.json` — operator-supplied list prices, exact model ids.

Current freeze: `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
(17 fixtures, 29 workloads: 3 smoke, 14 screening, 12 held-out).

## Freeze and verify

From the repository root:

```bash
go run ./cmd/cloudmodeleval -freeze   # writes manifest.json and CORPUS.sha256
go run ./cmd/cloudmodeleval -verify   # hashes, splits, and materialized commits
```

`-freeze` is deterministic: no timestamps, sorted JSON, and pinned git
author/committer/date, so a re-freeze of unchanged inputs produces the same
manifest and commit identities. Editing any fixture, workload, reference, or
pricing file requires a deliberate re-freeze and a recorded corpus revision; the
harness refuses a mismatched corpus.

## Materialization and sealing

- The harness copies a fixture **excluding** `hidden/` and `.git/`, then runs
  `git init` and one commit with pinned metadata. The resulting commit id is
  recorded in the manifest and re-verified at execution time.
- Hidden tests and reference labels are never in the model-visible worktree and
  are never in the prompt snapshot.
- `WorkloadsForStage` refuses to expose a held-out workload to a non-held-out
  stage. Held-out workload definitions are part of the sealed set.

## Toolchains

Each fixture is a self-contained nested module/crate, so the repository's own
`go test ./...` does not traverse it.

| Language | Visible check                           | Hidden check                                                 |
| -------- | --------------------------------------- | ------------------------------------------------------------ |
| Go       | `go test ./...`                         | copy `hidden/*_test.go`, `go test` (race for `fx-go-window`) |
| Python   | `python3 -m unittest discover -s tests` | copy `hidden/test_*.py` into `tests/`                        |
| Rust     | `cargo test --offline --quiet`          | copy `hidden/*.rs` into `tests/`                             |
| Java     | `javac` + `java example.TestMain`       | copy the hidden test class and run it                        |

`cargo` runs offline with no external dependencies. Java uses `javac`/`java`
directly because Maven is not required and would need network access.

## Deterministic acceptance

Implementation is judged by the hidden suite plus a diff-scope check. Review,
understanding, instruction, tool, planning, and assessment are judged against the
frozen `reference/` labels and deterministic matching. No candidate model authors
a label or judges its own output.

## Editing the corpus

1. Change the fixture or JSON.
2. Run `go run ./cmd/cloudmodeleval -freeze`.
3. Record the new `CORPUS.sha256` and the reason in the plan/report.
4. Never modify a held-out workload after screening results are observed.
