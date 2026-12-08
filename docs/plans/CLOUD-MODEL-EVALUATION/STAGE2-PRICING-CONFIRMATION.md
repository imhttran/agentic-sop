# Stage 2 pricing confirmation

Status: **confirmed as the frozen operator basis; not confirmed against a
provider rate card or invoice.** This document records what is established, what
remains an assumption, and how the Stage 2 cost ceiling is therefore stated.

- Basis file: `evals/cloud-model-v2/pricing.json`
- Basis digest: `78879c4ae23512e8519e9b3300f12f01a8c4f25c57d5ffa28bba4ae4a5800242`
- Basis date: `operator-supplied-2026-12-07`
- Currency: **assumed USD**

## 1. What was verified

| Item | Status |
| --- | --- |
| Exact served model identifiers | verified with `cloudmodeleval -discover` (`/api/tags`); digests recorded in the Stage 1 closure report |
| Pricing file integrity | verified; digest above is frozen with the corpus |
| Uncached input price present for all seven candidates | verified |
| Cached-input price present for all seven candidates | verified (but never applied, §3) |
| Output price present for all seven candidates | verified |
| Arithmetic of the Stage 2 reservation | verified by `TestScreeningMatrixAndReservations` and the pricing table below |

## 2. What was not verified

| Item | State | Why it matters |
| --- | --- | --- |
| Currency | assumed USD | a non-USD rate card would misstate every dollar ceiling |
| Rate card / invoice | not available | the table is operator-supplied, not provider-issued |
| Public price list for these identifiers | none found | the served ids (`beam`, `inkling-2-small`, `glm-5.3-flash`, `deepseek-v4-pro`, `nemotron-3-super`, `deepseek-v4.1-flash`) do not match a published catalogue; the endpoint is a private gateway |
| Reasoning-token billing | assumed billed as output | reasoning-heavy turns could cost more than modeled |
| Off-peak schedule | none declared | no discount is assumed, so the ceiling is conservative |
| Cache eligibility | no provider reports cached tokens | no discount is applied, so input is billed fully |
| Minimum billing / rounding | unknown | sub-cent rounding could shift a small workload's cost |

## 3. Accounting policy used for enforcement

The budget is enforced with **conservative standard pricing**:

- Input is priced **uncached**. `cached_input_tokens` is unavailable for every
  record, so a cache discount is never assumed.
- Output is priced at the output rate; reasoning tokens are assumed to be output.
- No off-peak discount is applied.
- A reservation always uses the workload's full input and output allowance, so
  the pre-dispatch estimate is an upper bound, never an optimistic figure.
- Unknown usage is charged at the same conservative bound (§ Stage 1 accounting);
  missing usage is never treated as zero, and an unavailable price is never
  treated as zero.

## 4. Frozen price table and derived costs

Costs use the revision-3 screening allowance: each D1 workload now reserves
150,000 input and 40,000 output tokens, so a full 14-workload set reserves
1,040,000 input and 196,000 output tokens per candidate.

| Model | Input /M | Cached /M | Output /M | D1 execution (150k in / 40k out) | Full 14-workload set (1.04M in / 196k out) |
| --- | --- | --- | --- | --- | --- |
| `deepseek-v4.1-flash:cloud` | 0.30 | 0.006 | 1.20 | $0.09300 | $0.54720 |
| `glm-5.3-flash:cloud` | 0.15 | 0.03 | 0.50 | $0.04250 | $0.25400 |
| `deepseek-v4-pro:cloud` | 1.32 | 0.044 | 3.96 | $0.35640 | $2.14896 |
| `inkling-2-small:cloud` | 0.30 | 0.03 | 1.00 | $0.08500 | $0.50800 |
| `nemotron-3-super:cloud` | 0.015 | 0.015 | 0.60 | $0.02625 | $0.13320 |
| `gpt-oss:120b-cloud` | 0.15 | 0.014 | 0.60 | $0.04650 | $0.27360 |
| **Six-candidate total** | — | — | — | **$0.64665** | **$3.86496** |

`beam:cloud` is excluded from Stage 2 and is not reserved.

## 5. Consequence for the cost ceiling

The Stage 2 estimated-cost ceiling is **$3.87**, derived as the exact six-model
reservation rounded up to the cent. It is an **estimate at list price**, not a
provider invoice. The Stage 2 budget file records the enforcement class as
`estimated_pre_dispatch`, so the ceiling is never presented as a hard dollar cap
the provider is contractually bound to.

If the operator requires an authoritative cost basis, the gateway operator must
supply a dated rate card or invoice for these identifiers. Until then:

- the ceiling remains conservative (uncached, no discounts, full allowances),
- a run that would exceed $3.87 stops before dispatch rather than overspending,
- and any post-run invoice reconciliation is a separate, retrospective check.

This is a **documented limitation, not a blocker**: the ceiling is defensible as
a conservative upper bound, and the operator has already supplied the price
table that the evaluation is authorized to use.
