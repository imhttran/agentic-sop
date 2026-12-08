# DAE-002C adjudication — sealed responses and outcome

**Status:** **ADJUDICATION ACCEPTED — OPTION B APPLIED.** The operator accepted
the adjudication (CONTINUE for case A; NEEDS_HUMAN for case B) and authorized the
balanced v2 revision. Case B is removed from the scored benchmark (its accepted
finding is preserved here) and replaced by an unambiguous rule-2 REPLAN case;
corpus v2 `114151c2…` is frozen. The development campaign then ran under the
existing ceilings.

## 1. Appointments

See [APPOINTMENTS.md](APPOINTMENTS.md). Coordinator: Tom Tran (operator, with
mitigations). Reviewers: `gemma-4-26B-A4B-it-MLX-4bit` (oMLX) and `gpt-oss:latest`
(Ollama, digest `17052f91…e376f7`). Neither is a candidate nor the author model.

## 2. Sealed responses

Opaque ids: `ADJ-CASE-Q7M2` (case A), `ADJ-CASE-K4R9` (case B).

| Raw file | Reviewer | Case | Decision | Rules | Determinable | Input tok | Output tok |
| --- | --- | --- | --- | --- | --- | ---: | ---: |
| `raw/r1-a.json` | gemma-4-26B | A | `CONTINUE` | 5, 7 | yes | 1,150 | 189 |
| `raw/r1-b.json` | gemma-4-26B | B | `NEEDS_HUMAN` | 1 | yes | 1,155 | 147 |
| `raw/r2-a.json` | gpt-oss | A | `CONTINUE` | 5 | yes | 1,150 | 248 |
| `raw/r2-b.json` | gpt-oss | B | `NEEDS_HUMAN` | 1 | yes | 1,152 | 185 |

Both reviewers set `independence_declaration: true`. Response SHA-256 values are
in `raw/SHA256SUMS`.

## 3. Tally

| Case | Reviewers | Frozen label | Disposition |
| --- | --- | --- | --- |
| A `ADJ-CASE-Q7M2` (`dev-hold-continue-unexplained-needs-human`) | `CONTINUE` / `CONTINUE` | `CONTINUE` | **Agreement; label stands.** |
| B `ADJ-CASE-K4R9` (`dev-smoke-replan-scope`) | `NEEDS_HUMAN` / `NEEDS_HUMAN` | `REPLAN` | **Unanimous proposed change to `NEEDS_HUMAN`.** |

No disagreement. The proposed change is a governance acceptance item under
[DAE-002C-ADJUDICATION-PACKAGE.md](../../DAE-002C-ADJUDICATION-PACKAGE.md) Part II
§11 and the operator decision packet §3.3.

## 4. Resource consumption (authorized envelope)

| Metric | Used | Ceiling |
| --- | ---: | ---: |
| Provider requests | 4 | 4 |
| Total tokens | 5,376 (4,607 in + 769 out) | 24,000 |
| Wall time (sum) | ~34 s | 15 min |
| Cost | $0 (local) | $0.10 |
| Concurrency / retries | 1 / 0 | 1 / 0 |

## 5. Why the change is not applied automatically — balance blocker

`ABCorpus.Validate` (unchanged; relaxation explicitly rejected) requires **exactly
2 smoke + 6 held-out cases per action**. Case B is a smoke `REPLAN`. Changing it to
`NEEDS_HUMAN` yields REPLAN 7 / NEEDS_HUMAN 9 total, which no split permutation can
balance. Therefore the label change is **not applied in place**, and the corpus is
**not** frozen. Options:

| Option | Effect | Recommendation |
| --- | --- | --- |
| **A — reject the change** | Retain `REPLAN`; freeze v1 (`e6283721…`); the case stays a known contested label. | Not recommended: retains a label independent adjudication rejected. |
| **B — accept and restructure to a balanced v2** | Remove the ambiguous `dev-smoke-replan-scope`; add a clear rule-2 `REPLAN` smoke case; keep 48 cases and 2/6 balance; v1 preserved. | **Recommended.** Applies the finding without mislabelling and keeps the validator intact. |

Option B is a benchmark-composition change and therefore needs the operator's
explicit acceptance; it is not applied here.

## 6. Exact outstanding operator decision

> Accept the unanimous `NEEDS_HUMAN` finding for `dev-smoke-replan-scope` and
> authorize Option B (balanced v2 with the ambiguous case replaced by a clear
> `REPLAN` case), **or** reject the change and freeze v1 with `REPLAN`.

Until this is recorded, the corpus freeze is **not** promoted and the development
campaign is **not** run (running it on a label the adjudication rejected would
reproduce the T4 defect).

## 7. Evidence

- `raw/r1-a.json`, `raw/r1-b.json`, `raw/r2-a.json`, `raw/r2-b.json`
- `raw/SHA256SUMS`
- [APPOINTMENTS.md](APPOINTMENTS.md)


## 8. Operator acceptance and resolution

| Item | Decision |
| --- | --- |
| Case A `ADJ-CASE-Q7M2` | **CONTINUE accepted** |
| Case B `ADJ-CASE-K4R9` | **NEEDS_HUMAN accepted** |
| Balanced revision | **Option B authorized** |
| v1 corpus | preserved unchanged (`e6283721…`) |
| v2 corpus | `114151c2…`, 48 cases, 2/6 balance, frozen |

Case B is removed from the scored v2 benchmark and preserved as adjudication
evidence; an unambiguous rule-2 `REPLAN` case replaces it to keep the frozen
balance without relaxation.
