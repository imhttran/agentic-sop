# Cloud model evaluation corpus — revision 3

Status: **frozen revision proposal, not executed.** This is a versioned revision of
[revision 2](../cloud-model-v2/README.md), which itself revises
[revision 1](../cloud-model/README.md).

Four approved amendments apply to the screening stage:

| Change                        | File                                                      | Before                                   | After                                    |
| ----------------------------- | --------------------------------------------------------- | ---------------------------------------- | ---------------------------------------- |
| D1 request allowance (Go)     | `workloads/S2-IMP-01.json`                                | 8 requests / 100k in / 25k out / 1,200 s | **24 / 150,000 / 40,000 / 1,800 s**      |
| D1 request allowance (Python) | `workloads/S2-IMP-02.json`                                | 8 requests / 100k in / 25k out / 1,200 s | **24 / 150,000 / 40,000 / 1,800 s**      |
| Tool workload answerability   | `fixtures/fx-go-ratelimit/boundary_test.go`               | absent                                   | **visible `TestExactlyNLimit`**          |
| Hidden test disambiguation    | `fixtures/fx-go-ratelimit/hidden/boundary_hidden_test.go` | `TestExactlyNLimit`                      | `TestHiddenExactLimit` (same assertions) |
| Assessment citations          | `reference/S2-ASM-02.json`                                | 1 citation                               | **2 citations**                          |

Everything else is byte-identical to revision 2: the 17 fixture trees (except the
two `fx-go-ratelimit` test files above), all other references, all other workload
definitions, the split, and `pricing.json`.

| Item          | Revision 2                                                         | Revision 3                                        |
| ------------- | ------------------------------------------------------------------ | ------------------------------------------------- |
| Corpus digest | `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b` | printed by `-freeze`; recorded in `CORPUS.sha256` |

Revisions 1 and 2 remain frozen and byte-identical. See
[REVISION.md](REVISION.md) for provenance and the exact diff, and
[DIFF-v2.json](DIFF-v2.json) for the machine-readable diff.

Freeze and verify from the repository root:

```bash
go run ./cmd/cloudmodeleval -freeze -corpus evals/cloud-model-v3
go run ./cmd/cloudmodeleval -verify -corpus evals/cloud-model-v3
```

Revision 3 is not authorized for live inference until the operator signs the
Stage 2 packet.
