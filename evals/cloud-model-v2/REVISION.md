# Revision 2 provenance — D1 request allowance

Status: **frozen revision proposal, not executed.** No live inference selected
these limits.

## Base

- Revision 1: `evals/cloud-model`
- Revision 1 digest:
  `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
- Revision 2 digest:
  `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`

## Change

Only `workloads/SMK-IMP-01.json` changes:

| Limit | Revision 1 | Revision 2 |
| --- | --- | --- |
| Requests | 8 | 24 |
| Input tokens | 100,000 | 150,000 |
| Output tokens | 25,000 | 40,000 |
| Wall clock | 1,200 s | 1,800 s |

## Unchanged (verified)

- All 17 fixture trees and deterministic materialized commits are identical.
- All 29 reference files are identical.
- `SMK-REV-01` and `SMK-TOOL-01` are byte-identical to revision 1.
- The split, model assignments, acceptance criteria, and `pricing.json` are
  identical.
- Revision 1 remains frozen and unchanged.

## Why 24 requests

The revision-1 traces establish that 8 requests is insufficient, not that a
particular larger number is optimal:

- All four Lane A executions that reached the child hit
  `8 of 8 requests dispatched` before completing the lifecycle.
- `glm-5.3-flash` wrote `client.go` and `client_test.go` and still hit the cap.
- `inkling-2-small` read, wrote, observed a failed mutation, rewrote, and still
  hit the cap.
- `deepseek-v4-pro` was still in discovery when the cap fired.
- `beam:cloud` used two agent calls before the cap.

The SOP lifecycle stages are: PLAN (one or more calls), IMPLEMENT (a tool loop),
VALIDATION (local, no model request), REVIEW (one call), and FIX (a bounded loop
plus review). The harness's own defaults allow 32 implement iterations, 24 fix
iterations, and 80 tool calls, so an 8-request execution cap is below the
lifecycle's designed allowance.

The proposed 24 is a documented policy bound, not a measured minimum:

```text
1  PLAN
12 IMPLEMENT / tool turns
1  REVIEW
8  FIX / tool turns
1  FIX review
1  contingency (plan repair or retry)
= 24
```

This is consistent with the observed traces (productive work still in progress
at 8) and with the lifecycle's own bounds. It does not claim that every model
will complete in 24; failure to complete remains a model-quality outcome.

## Token and time limits

Revision-1 D1 executions used 18,207–34,371 tokens within 8 requests. The revised
150,000 input / 40,000 output (190,000 total) gives room for 24 requests and the
review/fix stages while remaining within the revised Stage 1 allocation in
`docs/plans/CLOUD-MODEL-EVALUATION/STAGE1-D1-RECOVERY.md`. The 1,800 s wall clock
covers plan, implementation, validation, review, and one fix cycle.

## Security scope

`evals/cloud-model-v2/fixtures` is added to the reviewed `security.exclude` list
for the same reason as revision 1: the fixtures are deliberately-defective,
versioned test data with nested manifests, not shipped dependency surface. No
adapter or category is changed.

## Classification of revision-1 D1 outcomes

The revision-1 D1 outcomes are **workload-budget-incompatible**, not comparative
model-quality failures. They are preserved in the historical ledger and are not
used to rank models on D1.

## Authorization

Revision 2 and the revised allocation are proposals. Live inference remains
blocked until the operator signs the revised Stage 1 packet.
