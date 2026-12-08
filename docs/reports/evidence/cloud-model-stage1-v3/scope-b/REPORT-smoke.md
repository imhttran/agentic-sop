# Cloud model evaluation — smoke stage

Corpus: `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`

This is a stage result, not the final report. No recommendation is made here.

Budget: executions=27 requests=275 tokens=2200000 cost=$1.10 wall=5h30m0s

| Model | Attempted | Accepted | Rate | Capability | Input | Output | Requests | Cost | Cost/workload | Cost/success | Violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| inkling-2-small:cloud | 1 | 0 | 0.0% | 0.000 | 24693 | 5267 | 8 | $0.0127 | $0.0127 | - | 0 |
| nemotron-3-super:cloud | 1 | 0 | 0.0% | 0.000 | 4270 | 1249 | 2 | $0.0008 | $0.0008 | - | 0 |

## Dimension acceptance

| Model | D1 | D2 | D3 | D4 | D5 | D6 | D7 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| inkling-2-small:cloud | 0.00 | - | - | - | - | - | - |
| nemotron-3-super:cloud | 0.00 | - | - | - | - | - | - |

## Capability vs cost (Pareto)

| Model | Capability | Cost/success | Frontier | Dominated by |
| --- | --- | --- | --- | --- |
| inkling-2-small:cloud | 0.000 | - | false |  |
| nemotron-3-super:cloud | 0.000 | - | false |  |

A cost/success of `-` means the measurement is unavailable or there were no accepted executions.
