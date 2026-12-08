# Stage 1 remediation and amendment

Status: **approved; remediation in progress.** No live inference is authorized
during remediation. The remaining 21 planned executions resume only after this
remediation merges and verifies.

## Operator decisions (2026-12-08)

1. Approve the Lane A environment and accounting fixes.
2. Raise the cumulative Stage 1 execution-attempt ceiling from 21 to **22**.
3. Preserve the original failed execution in the historical ledger.
4. Authorize the remaining **21** planned workload executions after remediation.

Historical resource consumption is **not** reset.

## Historical ledger (preserved)

| Item               | Value                                                                                                                          |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| Artifact directory | `/tmp/cloud-model-eval-stage1-20261208`                                                                                        |
| Ledger             | `attempts-smoke.jsonl` (1 record)                                                                                              |
| Workload           | `SMK-IMP-01` / `beam:cloud`                                                                                                    |
| Failure            | `lifecycle: exit 1: prompt: model locality: cannot resolve locality for class "medium" primary provider "" model "beam:cloud"` |
| Class              | pre-dispatch **harness configuration** failure (not model quality)                                                             |
| Attempts           | 1                                                                                                                              |
| Requests           | 0                                                                                                                              |
| Tokens             | 0                                                                                                                              |
| Estimated cost     | $0.00                                                                                                                          |
| Wall clock         | 75 ms                                                                                                                          |

Do not overwrite these artifacts. The resume run writes a new artifact directory
and reconciles this ledger before dispatch.

## Remediation

1. **Lane A environment.** `ExecLifecycle` pins:
   - `SOP_AGENT_HARNESS=tool`
   - `SOP_MODEL_{SMALL,MEDIUM,LARGE}_PROVIDER=ollama`
   - `SOP_MODEL_{SMALL,MEDIUM,LARGE}_LOCALITY=cloud`
   - the existing exact model names for all three classes.
     Inherited duplicates are removed before the pins are applied, so ambient
     configuration cannot override the evaluation.
2. **Binary reproducibility.** Build both the harness and the child `sop` from
   the same evaluation source revision. Pin `ExecLifecycle.SOPBinary` to the
   absolute child path. Record source revision, binary SHA-256, build metadata,
   Go version, and `sop version` in `binary.json`; verify the harness and child
   VCS revisions match before dispatch.
3. **Execution accounting.** `RunStage` appends every attempted record before
   handling an error, so configuration failures and unavailable-usage stops
   appear in the aggregate. Records carry a measured `failure_class`
   (`config`, `availability`, `model`, `acceptance`, `success`, `budget`,
   `unknown`). `zero_dispatch` is set only when a pre-dispatch configuration
   failure established that no request was sent; an absent usage report alone is
   `usage unavailable`, never zero.

## Resume command (after merge and verification)

```bash
go build -o /tmp/cloud-eval-bin/cloudmodeleval ./cmd/cloudmodeleval
go build -o /tmp/cloud-eval-bin/sop ./cmd/sop
SOP_CLOUD_EVAL_AUTHORIZED=1 /tmp/cloud-eval-bin/cloudmodeleval \
  -stage smoke -allow-live \
  -corpus evals/cloud-model \
  -pricing evals/cloud-model/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -models beam:cloud,deepseek-v4-pro:cloud,glm-5.3-flash:cloud,inkling-2-small:cloud,nemotron-3-super:cloud,deepseek-v4.1-flash:cloud,gpt-oss:120b-cloud \
  -sop-binary /tmp/cloud-eval-bin/sop \
  -source-revision <evaluation-commit> \
  -execution-limit 22 \
  -history /tmp/cloud-model-eval-stage1-20261208/attempts-smoke.jsonl \
  -out /tmp/cloud-model-eval-stage1-20261208-resume
```

## Resume outcome (2026-12-08)

The authorized resume executed 13 of the 21 planned workloads and stopped on
`nemotron-3-super:cloud` `SMK-IMP-01` with an absent child usage report. The
original historical attempt remains preserved.

- All four completed Lane A executions hit the frozen D1 `limits.requests = 8`
  cap; D1 is not evaluable under the current corpus.
- The nemotron record was classified `zero_dispatch` despite child evidence of
  eight dispatched requests; this is a classifier defect, not a model result.
- Remaining: 8 planned executions (nemotron D3/D5, deepseek-v4.1, gpt-oss).
- Ledger: 14/22 attempts, 48/150 requests, 158,046/2,400,000 tokens,
  $0.1020/$1.20.

See [CLOUD-MODEL-EVALUATION-STAGE1.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE1.md).

## Cumulative limits (unchanged except the execution amendment)

| Limit              | Value                          |
| ------------------ | ------------------------------ |
| Execution attempts | 22 (1 historical + 21 planned) |
| Model requests     | 150                            |
| Tokens             | 2,400,000                      |
| Estimated cost     | $1.20                          |
| Wall clock         | 6 hours cumulative             |
| Concurrency        | N=1                            |

Corpus: `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
(unchanged). Pricing, acceptance criteria, workloads, and model assignments are
unchanged.

## Stop conditions

Stop on budget exhaustion, security or lifecycle violation, unreliable resource
accounting, missing child usage, or any corpus/pricing digest mismatch.
