# Cloud model evaluation corpus — revision 2

Status: **frozen revision proposal, not executed.** This is a versioned revision
of [`evals/cloud-model`](../cloud-model/README.md) (revision 1).

Only `SMK-IMP-01` (D1 implementation) changes:

- `limits.requests`: 8 → **24**
- `limits.input_tokens`: 100,000 → **150,000**
- `limits.output_tokens`: 25,000 → **40,000**
- `limits.wall_clock_seconds`: 1,200 → **1,800**

Everything else is byte-identical to revision 1: the 17 fixtures, all reference
labels, the D3/D5 workload definitions, the split, and `pricing.json`.

| Item          | Revision 1                                                         | Revision 2                                                         |
| ------------- | ------------------------------------------------------------------ | ------------------------------------------------------------------ |
| Corpus digest | `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09` | `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b` |

See [REVISION.md](REVISION.md) for provenance and the justification. The original
revision remains frozen and unchanged. Revision 2 is not authorized for live
inference until the operator signs the revised Stage 1 allocation.

Freeze and verify from the repository root:

```bash
go run ./cmd/cloudmodeleval -freeze -corpus evals/cloud-model-v2
go run ./cmd/cloudmodeleval -verify -corpus evals/cloud-model-v2
```
