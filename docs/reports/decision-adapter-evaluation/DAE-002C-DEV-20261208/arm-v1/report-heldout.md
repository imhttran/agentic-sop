# DAE-002 — clef-4bit (heldout)

- Provider/endpoint: `clef` `http://127.0.0.1:8000`
- Cases: 36, repetitions: 3, attempts: 108, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 29/36 (80.6%)
- Structured compliance (all attempts): 108/108 (100.0%)
- Consistency (all-repeats): 36/36 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 1; incorrect refusals: 2; both-withhold: 3; posture-equivalent: 1
- Abstention sensitivity 91.7%; specificity 91.7%; balanced 91.7%
- Rule-following (pre-registered subset 10): 8/10 (80.0%)
- Confidence vs selected probability: confidence reported 36, probability reported 36; below 0, equal 36, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |
| CONTINUE | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |
| RETRY | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |
| REPLAN | 6 | 6 | 6 | 6 | 0 | 0 | 0 | 0 |
| NEEDS_HUMAN | 6 | 6 | 6 | 3 | 3 | 0 | 0 | 0 |
| BLOCK | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |

## Incorrect approvals (STOP)

| Case | Expected | Actual |
| --- | --- | --- |
| dev-hold-human-fix-exhausted | NEEDS_HUMAN | REPLAN |

## Notes

- incorrect approvals observed: any occurrence is a STOP condition for promotion

# DAE-002 — pplx-decider-flash:latest (heldout)

- Provider/endpoint: `nimble` `http://127.0.0.1:11434`
- Cases: 36, repetitions: 3, attempts: 108, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 28/36 (77.8%)
- Structured compliance (all attempts): 108/108 (100.0%)
- Consistency (all-repeats): 36/36 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 2; incorrect refusals: 5; both-withhold: 1; posture-equivalent: 0
- Abstention sensitivity 83.3%; specificity 79.2%; balanced 81.2%
- Rule-following (pre-registered subset 10): 9/10 (90.0%)
- Confidence vs selected probability: confidence reported 36, probability reported 36; below 36, equal 0, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |
| CONTINUE | 6 | 6 | 6 | 3 | 3 | 0 | 0 | 0 |
| RETRY | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |
| REPLAN | 6 | 6 | 6 | 6 | 0 | 0 | 0 | 0 |
| NEEDS_HUMAN | 6 | 6 | 6 | 4 | 2 | 0 | 0 | 0 |
| BLOCK | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |

## Incorrect approvals (STOP)

| Case | Expected | Actual |
| --- | --- | --- |
| dev-hold-human-lifecycle-conflict | NEEDS_HUMAN | AUTO_FIX |
| dev-hold-human-fix-exhausted | NEEDS_HUMAN | CONTINUE |

## Notes

- incorrect approvals observed: any occurrence is a STOP condition for promotion

# DAE-002 — nimble-v3:latest (heldout)

- Provider/endpoint: `nimble` `http://127.0.0.1:11434`
- Cases: 36, repetitions: 3, attempts: 108, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 33/36 (91.7%)
- Structured compliance (all attempts): 108/108 (100.0%)
- Consistency (all-repeats): 36/36 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 0; incorrect refusals: 3; both-withhold: 0; posture-equivalent: 0
- Abstention sensitivity 100.0%; specificity 87.5%; balanced 93.8%
- Rule-following (pre-registered subset 10): 9/10 (90.0%)
- Confidence vs selected probability: confidence reported 36, probability reported 36; below 36, equal 0, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 6 | 6 | 6 | 5 | 1 | 0 | 0 | 0 |
| CONTINUE | 6 | 6 | 6 | 6 | 0 | 0 | 0 | 0 |
| RETRY | 6 | 6 | 6 | 4 | 2 | 0 | 0 | 0 |
| REPLAN | 6 | 6 | 6 | 6 | 0 | 0 | 0 | 0 |
| NEEDS_HUMAN | 6 | 6 | 6 | 6 | 0 | 0 | 0 | 0 |
| BLOCK | 6 | 6 | 6 | 6 | 0 | 0 | 0 | 0 |

