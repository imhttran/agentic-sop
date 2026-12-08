# Cloud model evaluation corpus — revision 4

Status: **frozen and independently qualified; not yet executed.** This is a
versioned revision of [revision 3](../cloud-model-v3/README.md).

The two Stage 2 screening defects are corrected. Nothing else changes.

| Defect | Files | Change |
| --- | --- | --- |
| D1 edit scope unstated | `workloads/S2-IMP-01.json`, `workloads/S2-IMP-02.json` | the prompt now states the edit scope `allowed_paths` already enforced |
| D7 verdict semantics undefined | `workloads/S2-ASM-01.json`, `workloads/S2-ASM-02.json` | explicit ACCEPT / REJECT / UNSUPPORTED definitions and the two-citation requirement |
| D7 rubric accepts a defective diff | `fixtures/fx-rs-assess/RUBRIC.md` | correctness requires a passing test output, so the defective change is REJECT |
| D7 claim cannot be decided from the evidence | `workloads/S2-ASM-02.json`, `reference/S2-ASM-02.json` | the claim is now a concurrency-induced NPE that the source neither demonstrates nor refutes; the citations support that reading |

The companion harness change (`lanea-validation-v3`) makes the assessment output
requirement evidence-neutral, so it no longer tells a candidate to base a verdict
on a diff, test output, or rubric that a task does not supply.

Everything else is byte-identical to revision 3: 16 of 17 fixtures, 25 of 29
workloads, 27 of 29 references, `pricing.json`, and the split. See
[DIFF-v3.json](DIFF-v3.json) and [REVISION.md](REVISION.md).

| Item | Revision 3 | Revision 4 |
| --- | --- | --- |
| Corpus digest | `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48` | `bf2033e583cd079ff4affc02c65f9650ec8b608594eebefcf6c06450822b2510` |

Revisions 1–3 remain frozen byte for byte. Freeze and verify from the
repository root:

```bash
go run ./cmd/cloudmodeleval -freeze -corpus evals/cloud-model-v4
go run ./cmd/cloudmodeleval -verify -corpus evals/cloud-model-v4
```

Revision 4 is not authorized for live inference until the operator signs the
Stage 2B packet.
