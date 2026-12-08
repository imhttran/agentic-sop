# Cloud model evaluation — Stage 1 revision-2 recovery (partial)

Status: **partial, stopped on a genuine harness/evidence blocker.** The authorized
recovery run executed 7 of the 13 planned executions and stopped at
`gpt-oss:120b-cloud` D1 because the child returned no usage report after a known
dispatch. No Stage 2 or Stage 3 work was performed.

- Approved source revision: `10aa767d` (descendant of the #687 merge `4204f512`)
- Harness SHA-256: `57bc46d25bf381f7d2f41c7aced3eead97728f723ffae7c50faba6a8c2575486`
- Child `sop` SHA-256: `5dcf67049b83355a979a97c6e4132d1e5174e21031bd3b2cfcc71728b098c51c`
- Both VCS revisions: `10aa767d`; `binary.json` verified
- Corpus: `evals/cloud-model-v2` @
  `69ff9068a9863a2dc5f324e0e32a8fe8e16830a51d749d978b7eab76b9e26a3b`
- Revision 1: unchanged @ `4fe35160…`
- Artifacts: `/tmp/cloud-model-eval-stage1-v2` and
  `docs/reports/evidence/cloud-model-stage1-v2/`

## 1. Execution ledger

| Item | Value |
| --- | --- |
| Historical corrected attempts | 14 (56 requests; 308,046 token upper bound; $0.1920 upper cost) |
| Revision-2 attempts | 7 |
| Total attempts | 21 / 27 |
| Measured requests | 130 / 275 |
| Measured tokens | 596,511 / 2,200,000 |
| Estimated cost | $0.3298 / $1.10 |
| Wall clock | 7m 46.6s / 5h 30m |
| Remaining | 6 attempts, 145 requests, 1,603,489 tokens, $0.7702 |

`gpt-oss:120b-cloud` D1 is not included in the measured totals: it dispatched at
least one request (one PLAN DISCOVERY turn and one tool call) and returned an
empty provider response without a `tokens` object. Its token/cost consumption is
**unavailable**; the conservative bounds are 24 requests (the workload cap),
190,000 tokens, and $0.114. It is not counted as zero.

## 2. Workload matrix

`NOT RUN` means the stage stopped before the pair was dispatched. `D3`/`D5` in
parentheses are preserved revision-1 results; the workload definitions are
identical between revisions.

| Model | D1 implementation | D3 review | D5 tool |
| --- | --- | --- | --- |
| `beam:cloud` | ERROR — `IMPLEMENT_NO_CHANGES` (no governed mutation), 17 req, 45,892 tok, $0.0064 | ACCEPT (v1) | ERROR (v1, empty output) |
| `deepseek-v4-pro:cloud` | ERROR — **`VALIDATION_NOT_CONFIGURED`** (harness/config), 17 req, 57,913 tok, $0.0894 | FAIL (v1) | FAIL (v1) |
| `deepseek-v4.1-flash:cloud` | ERROR — `EMPTY_RESPONSE` (provider/model), 11 req, 33,247 tok, $0.0124 | ACCEPT | ACCEPT |
| `glm-5.3-flash:cloud` | ERROR — **24/24 request cap** after validation ran (workload budget), 24 req, 144,319 tok, $0.0245 | ACCEPT (v1) | ACCEPT (v1) |
| `inkling-2-small:cloud` | NOT RUN | ACCEPT (v1) | FAIL (v1) |
| `nemotron-3-super:cloud` | NOT RUN | NOT RUN | NOT RUN |
| `gpt-oss:120b-cloud` | ERROR — `EMPTY_RESPONSE` + missing usage (evidence integrity), ≥1 req, tokens/cost unavailable | NOT RUN | NOT RUN |

D1 acceptance: **0** of 5 executed. D3/D5 acceptance: 6 (including preserved
revision-1 results). No statistical comparison is made.

## 3. Failure classification

| Class | Executions | Treatment |
| --- | --- | --- |
| Harness/config — validation not configured | `deepseek-v4-pro` D1 | **Not a model-quality failure.** Excluded from D1 comparison; needs a Lane A validation-context fix. |
| Workload-budget exhaustion | `glm-5.3-flash` D1 (24/24) | Evaluation outcome under the approved revision-2 limit; the limit is not increased again. |
| Model behavior | `beam` D1 (no governed mutation), `deepseek-v4.1` D1 (empty response) | Model-quality outcomes. |
| Evidence integrity | `gpt-oss` D1 (empty response, no usage) | Stage stop; conservative upper bounds, not zero. |

## 4. Root cause of the stop

The revised 24-request allowance is working for some models (beam 17,
deepseek-v4-pro 17, deepseek-v4.1 11), and `glm` reached 24 after running
validation. But two Lane A prerequisites remain unresolved:

1. **Validation context is not uniformly configured.** `deepseek-v4-pro` was
   blocked with `required validation is not configured; configure validation
   (for example via sop init) and re-run`. Other models happened to run
   validation. The fixture has no `.agent-sdlc` validation config, so the
   validation path is model/plan-dependent. This is a harness setup gap, not a
   model-quality result.
2. **`gpt-oss` returned an empty provider response with no usage.** The child
   made one PLAN DISCOVERY turn and one tool call, then `provider returned an
   empty response`; no `tokens` object. The harness correctly stopped instead of
   settling unknown usage as zero.

The remaining six pairs (inkling D1, nemotron D1/D3/D5, gpt-oss D3/D5) were not
dispatched.

## 5. Stage 2 eligibility

**No model is eligible for Stage 2 advancement from this partial run.** There is
no D1 acceptance, one D1 outcome is a harness/config failure, one is a workload
budget outcome, and three models/read-only pairs are incomplete.

## 6. Required operator decisions

1. **Lane A validation context.** Authorize a harness setup fix that supplies
   deterministic validation commands (for example `go test ./...` for the Go
   fixture) to every Lane A execution, without changing the D1 limit, acceptance
   criteria, corpus, or model assignments. Re-run the affected D1 pairs.
2. **`gpt-oss` evidence correction and resume.** Authorize an additive
   correction for the `gpt-oss` D1 missing-usage record (known dispatch ≥1;
   request upper bound 24; token upper bound 190,000; cost upper bound $0.114)
   and resume the remaining six pairs within the 27-attempt ceiling.
3. **`deepseek-v4-pro` classification.** Confirm it is a harness/config outcome,
   not a model-quality failure, and exclude it from D1 comparison.
4. **`glm` 24-request outcome.** Accept it as a workload-budget outcome; do not
   raise the D1 limit again in this campaign.

The remaining six executions fit the authorized ceilings:
6 attempts (21→27), 145 requests remain, 1,603,489 tokens remain, $0.7702
remains, and more than 5 hours remain. The `gpt-oss` upper bound still fits.

## 7. Evidence

- `docs/reports/evidence/cloud-model-stage1-v2/attempts-smoke.jsonl`
- `docs/reports/evidence/cloud-model-stage1-v2/summary-smoke.json`
- `docs/reports/evidence/cloud-model-stage1-v2/run-smoke.json`
- `docs/reports/evidence/cloud-model-stage1-v2/binary.json`
- Historical corrected ledger:
  `docs/reports/evidence/cloud-model-stage1/corrected-ledger.json`
- Original `/tmp` artifacts are preserved; no historical artifact was
  overwritten.

No retries, substitutions, D1 limit increases, or evaluation-criteria changes
were made. Stage 2 and Stage 3 remain unauthorized.
