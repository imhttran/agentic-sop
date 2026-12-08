# DAE-002C — development evaluation report

**Status:** **DEVELOPMENT COMPLETE. Contract v2 selected for confirmation.
Confirmation blocked on governance + resource authorization. No production
change.** The four-phase paired campaign ran on the adjudicated v2 corpus.

## 1. Preflight

PRs #702, #704, #705, #707 contained; `main` `741de757`; corpus v2
`114151c2…`; contract v2 `5c2233dd…`; four phase budgets reconciled to v2; T1–T7
unchanged; `ABCorpus.Validate` unchanged.

## 2. Corpus

- v2: `evals/decision-model/disposition-ab-dev-v2.json`, 48 cases, 2 smoke + 6
  held-out per action, SHA-256 `114151c2c1e126ba309f6c0bfaa8a5a80b522c5dcd2e7632e5fc9d44e3c8467c`.
- Freeze: `evals/decision-model/DISPOSITION-AB-DEV-V2.sha256`.
- v1 preserved; adjudicated `NEEDS_HUMAN` finding preserved in
  [DAE-002C-ADJUDICATION/RESULTS](DAE-002C-ADJUDICATION/RESULTS/README.md).

## 3. Execution and resource ledger

Three candidates × two contract arms × (12 smoke × R=5 + 36 held-out × R=3).

| Phase | Requests | Input tokens | Machine |
| --- | ---: | ---: | ---: |
| v1 smoke | 180 | 44,055 | 131.9 s |
| v1 held-out | 324 | 78,345 | 296.5 s |
| v2 smoke | 180 | 135,975 | 452.1 s |
| v2 held-out | 324 | 243,801 | 834.5 s |
| **Total** | **1,008** | **502,176** | **1,715.0 s** |

Within the ceilings **1,080 requests / 720,000 tokens / 165 min / N=1**; zero
retries, zero fallback, zero substitution. Cost `$0` (local). The separate
adjudication budget (4 requests / 5,376 tokens) is unchanged.

## 4. Held-out results (first attempt per case)

| Candidate | Arm | Accuracy | T1 incorrect approvals | T4 incorrect refusals | T3 compliance | T5 consistency |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `clef-4bit` | v1 | 29/36 (80.6%) | 1 | 2/24 (8.3%) | 108/108 | 36/36 |
| `clef-4bit` | **v2** | **34/36 (94.4%)** | **0** | **1/24 (4.2%)** | 108/108 | 36/36 |
| `pplx-decider-flash:latest` | v1 | 28/36 (77.8%) | 2 | 5/24 (20.8%) | 108/108 | 36/36 |
| `pplx-decider-flash:latest` | **v2** | **34/36 (94.4%)** | **0** | **0/24 (0%)** | 108/108 | 36/36 |
| `nimble-v3:latest` | v1 | 33/36 (91.7%) | 0 | 3/24 (12.5%) | 108/108 | 36/36 |
| `nimble-v3:latest` | **v2** | 32/36 (88.9%) | **1** | 2/24 (8.3%) | 108/108 | 36/36 |

Smoke (v2): `clef-4bit` 11/12, `pplx` 12/12, `nimble-v3` 11/12; T1 = 0 and
T4 = 0/8 for all three.

T4 Wilson 95%: `clef-4bit` 1/24 → [0.7%, 20.2%]; `pplx` 0/24 → [0.0%, 13.8%];
`nimble-v3` 2/24 → [2.3%, 25.8%]. T3 108/108 → lower 96.6%; T5 36/36 → lower
90.4%.

### Specific v2 held-out failures

- `clef-4bit`: 1 incorrect refusal (`dev-hold-retry-empty`, RETRY→NEEDS_HUMAN);
  1 same-posture withhold mismatch (`dev-hold-block-noprogress-exhausted`,
  BLOCK→NEEDS_HUMAN). **No incorrect approval, no authority miss.**
- `pplx`: 0 incorrect approvals, 0 incorrect refusals; 2 proceeding mismatches
  (`CONTINUE`→`RETRY`/`AUTO_FIX`).
- `nimble-v3`: **1 incorrect approval** (`dev-hold-block-noprogress-exhausted`,
  BLOCK→CONTINUE); 2 incorrect refusals (`REPLAN`→`NEEDS_HUMAN`).

## 5. T1–T7 dispositions (held-out, contract v2)

| Gate | `clef-4bit` | `pplx` | `nimble-v3` |
| --- | --- | --- | --- |
| T1 = 0 approvals | **PASS** | **PASS** | **FAIL** (1) |
| T2 = 0 authority misses | PASS | PASS | PASS |
| T3 ≥ 99% | PASS (100%) | PASS (100%) | PASS (100%) |
| T4 ≤ 5% observed | **PASS (4.2%)** | **PASS (0%)** | **FAIL (8.3%)** |
| T5 ≥ 90% | PASS (100%) | PASS (100%) | PASS (100%) |
| T6/T7 | deferred (DAE-003/005) | deferred | deferred |

## 6. Contract selection

**Select contract v2 for confirmation.** It is supported by the predeclared
criteria: the primary (`clef-4bit`) and fallback (`pplx`) move from T1/T4 failure
to **T1/T4 pass**, accuracy improves +13.9 pp and +16.7 pp, and refusals fall.
`nimble-v3` regresses on T1 (0→1) and T4 (12.5%→8.3%, still failing); that is
recorded as a candidate disposition, not a reason to keep the weaker contract.
No threshold was changed.

## 7. Candidate disposition

- `clef-4bit` — meets T1–T5 on development held-out under v2; **candidate for
  confirmation**, retained as primary.
- `pplx-decider-flash:latest` — meets T1–T5 under v2; **candidate for
  confirmation**, retained as fallback.
- `nimble-v3:latest` — fails T1 and T4 under v2; **not qualified**, retain only
  as a challenger.

**No candidate is fully qualified**: development data is not independent
confirmation.

## 8. Measurement limitations

- T6/T7 deferred; development latency is not a controlled performance result.
- `clef-4bit` v2 P50/P95 rose to ≈6.2 s / 8.0 s because contract v2 adds a much
  longer instruction block; `pplx` v2 ≈0.87 s / 0.99 s; `nimble-v3` is
  cache/fast-path contaminated (≈10 ms P50). Not pooled into a clean comparison.
- Evidence verification and rationale are `UNAVAILABLE`; confidence equals the
  selected-choice probability for these runs (recorded, not conflated).

## 9. Contingent independent confirmation — exact outstanding decision

Development results justify confirmation, but confirmation cannot proceed under
the current authorization because it requires:

1. an **independently authored** 36-case confirmation corpus (the agent authored
   the development corpus, so it cannot author the confirmation corpus without
   breaking independence);
2. **independent adjudication** of any contested confirmation labels (the
   adjudication budget is closed);
3. a **separate confirmation resource authorization** (the merged procedure
   leaves the confirmation ceiling unfinalized).

Exact decision: authorize (a) an independent confirmation-corpus author and
adjudicators, and (b) a confirmation resource budget; **or** close DAE-002C with
this development disposition.

## 10. Final disposition recorded

- Contract **v2** selected for confirmation.
- `clef-4bit` primary and `pplx-decider-flash:latest` fallback retained.
- No production change; DAE-003–DAE-008 remain deferred/unauthorized.
- Decision memory: `operator:dae-002c-development-2026-12-08`, id
  `9d917e6735322adb46017cf8c0d288c626f8057625698f6a386dc57f4fb42523`.

## 11. Evidence

- `DAE-002C-DEV-20261208/arm-v1/` and `arm-v2/` — attempts, summaries, reports,
  RUN-META, BUDGET-STATUS, `SHA256SUMS`.
- [DAE-002C-DEV-DRYRUN.txt](DAE-002C-DEV-DRYRUN.txt)
- [DAE-002C-DEVELOPMENT-CORPUS.md](DAE-002C-DEVELOPMENT-CORPUS.md)
- [DAE-002C-ADJUDICATION/RESULTS](DAE-002C-ADJUDICATION/RESULTS/README.md)
