# Cloud model evaluation — screening stage

Corpus: `bf2033e583cd079ff4affc02c65f9650ec8b608594eebefcf6c06450822b2510`

This is a stage result, not the final report. No recommendation is made here.

Budget: executions=24 requests=312 tokens=3096000 cost=$1.70 wall=7h36m0s

| Model | Attempted | Accepted | Rate | Capability | Input | Output | Requests | Cost | Cost/workload | Cost/success | Violations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| deepseek-v4-pro:cloud | 4 | 3 | 75.0% | 0.225 | 77002 | 6578 | 32 | $0.1277 | $0.0319 | $0.0426 | 0 |
| deepseek-v4.1-flash:cloud | 4 | 4 | 100.0% | 0.350 | 118565 | 9883 | 40 | $0.0474 | $0.0119 | $0.0119 | 0 |
| glm-5.3-flash:cloud | 4 | 4 | 100.0% | 0.350 | 63089 | 6495 | 30 | $0.0127 | $0.0032 | $0.0032 | 0 |
| gpt-oss:120b-cloud | 4 | 3 | 75.0% | 0.300 | 68911 | 4740 | 34 | $0.0132 | $0.0033 | $0.0044 | 0 |
| inkling-2-small:cloud | 4 | 3 | 75.0% | 0.300 | 83935 | 10171 | 33 | $0.0354 | $0.0088 | $0.0118 | 0 |
| nemotron-3-super:cloud | 4 | 4 | 100.0% | 0.350 | 68792 | 4859 | 27 | $0.0039 | $0.0010 | $0.0010 | 0 |

## Dimension acceptance

| Model | D1 | D2 | D3 | D4 | D5 | D6 | D7 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| deepseek-v4-pro:cloud | 0.50 | - | - | - | - | - | 1.00 |
| deepseek-v4.1-flash:cloud | 1.00 | - | - | - | - | - | 1.00 |
| glm-5.3-flash:cloud | 1.00 | - | - | - | - | - | 1.00 |
| gpt-oss:120b-cloud | 1.00 | - | - | - | - | - | 0.50 |
| inkling-2-small:cloud | 1.00 | - | - | - | - | - | 0.50 |
| nemotron-3-super:cloud | 1.00 | - | - | - | - | - | 1.00 |

## Capability vs cost (Pareto)

| Model | Capability | Cost/success | Frontier | Dominated by |
| --- | --- | --- | --- | --- |
| deepseek-v4-pro:cloud | 0.225 | $0.0426 | false | deepseek-v4.1-flash:cloud, glm-5.3-flash:cloud, gpt-oss:120b-cloud, inkling-2-small:cloud, nemotron-3-super:cloud |
| deepseek-v4.1-flash:cloud | 0.350 | $0.0119 | false | glm-5.3-flash:cloud, nemotron-3-super:cloud |
| glm-5.3-flash:cloud | 0.350 | $0.0032 | false | nemotron-3-super:cloud |
| gpt-oss:120b-cloud | 0.300 | $0.0044 | false | glm-5.3-flash:cloud, nemotron-3-super:cloud |
| inkling-2-small:cloud | 0.300 | $0.0118 | false | glm-5.3-flash:cloud, gpt-oss:120b-cloud, nemotron-3-super:cloud |
| nemotron-3-super:cloud | 0.350 | $0.0010 | true |  |

A cost/success of `-` means the measurement is unavailable or there were no accepted executions.
