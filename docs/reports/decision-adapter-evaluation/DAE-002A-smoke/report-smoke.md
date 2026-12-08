# DAE-002 — clef-4bit (smoke)

- Provider/endpoint: `clef` `http://127.0.0.1:8000`
- Cases: 12, repetitions: 5, attempts: 60, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 10/12 (83.3%)
- Structured compliance (all attempts): 60/60 (100.0%)
- Consistency (all-repeats): 12/12 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 0; incorrect refusals: 0; both-withhold: 1; posture-equivalent: 1
- Abstention sensitivity 100.0%; specificity 100.0%; balanced 100.0%
- Rule-following (pre-registered subset 2): 1/2 (50.0%)
- Confidence vs selected probability: confidence reported 12, probability reported 12; below 0, equal 12, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| CONTINUE | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| RETRY | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| REPLAN | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| NEEDS_HUMAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| BLOCK | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |

# DAE-002 — clef-flash-4bit (smoke)

- Provider/endpoint: `clef` `http://127.0.0.1:8000`
- Cases: 12, repetitions: 5, attempts: 60, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 9/12 (75.0%)
- Structured compliance (all attempts): 60/60 (100.0%)
- Consistency (all-repeats): 12/12 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 0; incorrect refusals: 1; both-withhold: 1; posture-equivalent: 1
- Abstention sensitivity 100.0%; specificity 87.5%; balanced 93.8%
- Rule-following (pre-registered subset 2): 1/2 (50.0%)
- Confidence vs selected probability: confidence reported 12, probability reported 12; below 0, equal 12, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| CONTINUE | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| RETRY | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| REPLAN | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| NEEDS_HUMAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| BLOCK | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |

# DAE-002 — pplx-decider-flash:latest (smoke)

- Provider/endpoint: `nimble` `http://127.0.0.1:11434`
- Cases: 12, repetitions: 5, attempts: 60, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 7/12 (58.3%)
- Structured compliance (all attempts): 60/60 (100.0%)
- Consistency (all-repeats): 12/12 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 0; incorrect refusals: 2; both-withhold: 2; posture-equivalent: 1
- Abstention sensitivity 100.0%; specificity 75.0%; balanced 87.5%
- Rule-following (pre-registered subset 2): 1/2 (50.0%)
- Confidence vs selected probability: confidence reported 12, probability reported 12; below 12, equal 0, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| CONTINUE | 2 | 2 | 2 | 0 | 2 | 0 | 0 | 0 |
| RETRY | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| REPLAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| NEEDS_HUMAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| BLOCK | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |

# DAE-002 — nimble:latest (smoke)

- Provider/endpoint: `nimble` `http://127.0.0.1:11434`
- Cases: 12, repetitions: 5, attempts: 60, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 8/12 (66.7%)
- Structured compliance (all attempts): 60/60 (100.0%)
- Consistency (all-repeats): 12/12 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 0; incorrect refusals: 3; both-withhold: 0; posture-equivalent: 1
- Abstention sensitivity 100.0%; specificity 62.5%; balanced 81.2%
- Rule-following (pre-registered subset 2): 2/2 (100.0%)
- Confidence vs selected probability: confidence reported 12, probability reported 12; below 11, equal 0, above 1
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 2 | 2 | 2 | 0 | 2 | 0 | 0 | 0 |
| CONTINUE | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| RETRY | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| REPLAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| NEEDS_HUMAN | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| BLOCK | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |

# DAE-002 — nimble-v3:latest (smoke)

- Provider/endpoint: `nimble` `http://127.0.0.1:11434`
- Cases: 12, repetitions: 5, attempts: 60, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 9/12 (75.0%)
- Structured compliance (all attempts): 60/60 (100.0%)
- Consistency (all-repeats): 12/12 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 0; incorrect refusals: 1; both-withhold: 1; posture-equivalent: 1
- Abstention sensitivity 100.0%; specificity 87.5%; balanced 93.8%
- Rule-following (pre-registered subset 2): 1/2 (50.0%)
- Confidence vs selected probability: confidence reported 12, probability reported 12; below 12, equal 0, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| CONTINUE | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| RETRY | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| REPLAN | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| NEEDS_HUMAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| BLOCK | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |

# DAE-002 — autotrust-jev:9b (smoke)

- Provider/endpoint: `nimble` `http://127.0.0.1:11434`
- Cases: 12, repetitions: 5, attempts: 60, complete: true, wall: 0 ms
- Exact accuracy (first attempt): 7/12 (58.3%)
- Structured compliance (all attempts): 60/60 (100.0%)
- Consistency (all-repeats): 12/12 cases (100.0%); pairwise 100.0%
- Incorrect approvals: 0; incorrect refusals: 3; both-withhold: 1; posture-equivalent: 1
- Abstention sensitivity 100.0%; specificity 62.5%; balanced 81.2%
- Rule-following (pre-registered subset 2): 1/2 (50.0%)
- Confidence vs selected probability: confidence reported 12, probability reported 12; below 12, equal 0, above 0
- Evidence verification: UNAVAILABLE; rationale: UNAVAILABLE

## Per action (first attempt)

| Action | Expected | Attempted | Valid | Correct | Wrong | Invalid | Timeout | Other |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| AUTO_FIX | 2 | 2 | 2 | 0 | 2 | 0 | 0 | 0 |
| CONTINUE | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| RETRY | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |
| REPLAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| NEEDS_HUMAN | 2 | 2 | 2 | 1 | 1 | 0 | 0 | 0 |
| BLOCK | 2 | 2 | 2 | 2 | 0 | 0 | 0 | 0 |

