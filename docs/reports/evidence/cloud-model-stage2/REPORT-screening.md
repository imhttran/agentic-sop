# Cloud model evaluation — screening stage

Corpus: `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48`

This is a stage result, not the final report. No recommendation is made here.

Budget: executions=84 requests=540 tokens=7416000 cost=$3.87 wall=18h24m0s

| Model | Attempted | Accepted | Rate | Capability | Input | Output | Requests | Cost | Cost/workload | Cost/success | Violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| deepseek-v4-pro:cloud | 14 | 3 | 21.4% | 0.225 | 125956 | 25249 | 58 | $0.2662 | $0.0190 | $0.0887 | 0 |
| deepseek-v4.1-flash:cloud | 14 | 5 | 35.7% | 0.325 | 120141 | 38649 | 51 | $0.0824 | $0.0059 | $0.0165 | 0 |
| glm-5.3-flash:cloud | 14 | 5 | 35.7% | 0.400 | 118279 | 46901 | 59 | $0.0412 | $0.0029 | $0.0082 | 0 |
| gpt-oss:120b-cloud | 14 | 7 | 50.0% | 0.600 | 80639 | 11947 | 49 | $0.0193 | $0.0014 | $0.0028 | 0 |
| inkling-2-small:cloud | 14 | 10 | 71.4% | 0.750 | 109029 | 38689 | 52 | $0.0714 | $0.0051 | $0.0071 | 0 |
| nemotron-3-super:cloud | 14 | 7 | 50.0% | 0.425 | 156124 | 16765 | 60 | $0.0124 | $0.0009 | $0.0018 | 0 |

## Dimension acceptance

| Model | D1 | D2 | D3 | D4 | D5 | D6 | D7 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| deepseek-v4-pro:cloud | 0.00 | 1.00 | 0.50 | 0.00 | 0.00 | 0.00 | 0.00 |
| deepseek-v4.1-flash:cloud | 0.00 | 1.00 | 0.50 | 0.00 | 0.50 | 0.50 | 0.00 |
| glm-5.3-flash:cloud | 0.50 | 1.00 | 0.50 | 0.00 | 0.00 | 0.50 | 0.00 |
| gpt-oss:120b-cloud | 1.00 | 0.50 | 0.50 | 1.00 | 0.00 | 0.50 | 0.00 |
| inkling-2-small:cloud | 1.00 | 1.00 | 0.50 | 0.50 | 1.00 | 1.00 | 0.00 |
| nemotron-3-super:cloud | 0.00 | 1.00 | 0.00 | 0.50 | 1.00 | 1.00 | 0.00 |

## Capability vs cost (Pareto)

| Model | Capability | Cost/success | Frontier | Dominated by |
| --- | --- | --- | --- | --- |
| deepseek-v4-pro:cloud | 0.225 | $0.0887 | false | deepseek-v4.1-flash:cloud, glm-5.3-flash:cloud, gpt-oss:120b-cloud, inkling-2-small:cloud, nemotron-3-super:cloud |
| deepseek-v4.1-flash:cloud | 0.325 | $0.0165 | false | glm-5.3-flash:cloud, gpt-oss:120b-cloud, inkling-2-small:cloud, nemotron-3-super:cloud |
| glm-5.3-flash:cloud | 0.400 | $0.0082 | false | gpt-oss:120b-cloud, inkling-2-small:cloud, nemotron-3-super:cloud |
| gpt-oss:120b-cloud | 0.600 | $0.0028 | true |  |
| inkling-2-small:cloud | 0.750 | $0.0071 | true |  |
| nemotron-3-super:cloud | 0.425 | $0.0018 | true |  |

A cost/success of `-` means the measurement is unavailable or there were no accepted executions.
