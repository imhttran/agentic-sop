# DAE supplemental `clef:27b-cloud` — C0 compatibility report (FAILED)

**Status:** **C0 FAILED — C1 NOT EXECUTED — C2 NOT AUTHORIZED.** The single
authorized compatibility request returned HTTP 500. Per the authorization, the
conditional C1 smoke phase was not started and no C2 allocation was consumed.

## 1. Authorization

| Item | Value |
| --- | --- |
| Scope | C0 (1 request) + conditional C1 (60 requests) |
| Decision memory | `3aae171136440d3c83c01d797a2037a7c01a6d033434f6ef569383de7df15511` |
| Source | `operator:dae-c0-c1-2026-12-08` |
| Budget files | `DAE-C0-BUDGET.json` (`826e7575…`), `DAE-C1-BUDGET.json` (`190fbbc1…`) |
| Cloud disclosure | Operator accepted external transmission of the verified synthetic DAE inputs only |
| `-assume-available` | Authorized for `clef:27b-cloud` only; production availability checks unchanged |

## 2. Preflight (verified)

- `origin/main` `a88de9f4`; PR #690 (`db1bd416`) and PR #691 (`a88de9f4`) contained.
- CI and CodeQL `success` on `a88de9f4`.
- Frozen corpus `0296db27…`; prompt `a128f3d4…`; T1–T7 **APPROVED — FROZEN**.
- Supplemental budget hashes match (`C0 826e7575…`, `C1 190fbbc1…`, `C2 e334f1ea…`).
- Historical ledger: DAE-001 7/1,660; DAE-002A 360/84,120; combined 367/85,780 / 210.89 s.
- No competing DAE/MAOP campaign; `/api/ps` empty. The Ollama log showed concurrent
  `/api/chat` traffic on the endpoint (not a DAE campaign); C0 failed with an
  immediate 500, not contention.
- The uncommitted `CLOUD-MODEL-EVALUATION` directory move and all user-owned changes
  were preserved and not staged, reverted, or deleted.

## 3. Model pin

| Field | Value |
| --- | --- |
| Exact id | `clef:27b-cloud` |
| Endpoint / transport | `http://127.0.0.1:11434` / `systemone` |
| Parameters | 27,356,728,560 (27.4B) |
| Architecture / context / embedding | `qwen35` / 65,536 / 5,120 |
| Advertised precision | **BF16** |
| Digest | **`UNAVAILABLE`** (verified: cloud model exposes none) |
| Actual backend precision | **`UNAVAILABLE`** (not verifiable) |
| Substitution | `clef:cloud` **not** used |

## 4. C0 command and result

```bash
go run ./cmd/deceleval-dae \
  -authorization evals/decision-adapter/DAE-C0-BUDGET.json \
  -input evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json \
  -candidate clef:27b-cloud -assume-available \
  -out /tmp/dae-c0-20261208T060955Z -timeout 120s
```

| Field | Result |
| --- | --- |
| HTTP status | **500** |
| Error | `clef: provider_failure: clef: backend status 500: {"error":"Internal Server Error (ref: b4b994ca-ce90-4dba-b868-37a3fbf86b9f)"}` |
| `DecisionResult` | not produced |
| Schema valid | no |
| Probability normalization | `UNAVAILABLE` |
| Confidence semantics | `UNAVAILABLE` |
| Abstention behavior | `UNAVAILABLE` |
| Usage reported | no (`input_tokens`/`output_tokens` unreported) |
| Retry / fallback | 0 / 0 |
| Elapsed | 145 ms |

## 5. Root-cause assessment

- `clef:27b-cloud` is **absent from `/api/tags` and `ollama list`**; only
  `/api/show` resolves its registry metadata. Metadata resolution is not
  availability, and the model is not registered in this Ollama installation.
- The Ollama server log records the `POST /v1/systemone` 500 and a subsequent
  `level=ERROR ... msg="couldn't read model metadata" error="unsupported tensor
  \"output.weight\" size overflows"` (2026-12-08T00:10:09 local).
- Local decision models served `POST /v1/systemone` with HTTP 200 in DAE-001, so
  the endpoint and transport are not the failing component. The failure is
  specific to `clef:27b-cloud`'s availability/manifest in this runtime.
- **Not a compatibility result**: the model could not be exercised at all, so
  accuracy, compliance, calibration, and abstention are `UNAVAILABLE`, not
  failures of a served response.

## 6. Accounting and cost

| Resource | Used | C0 ceiling |
| --- | ---: | ---: |
| Requests | 1 | 1 |
| Reported tokens | 0 (unreported) | 2,048 |
| Machine time | 0.146 s | 300 s |
| Concurrency | N=1 | N=1 |

- C0 request budget is exhausted (1/1); no further C0 attempt is possible without
  a new authorization.
- **Cost is `UNAVAILABLE`, not $0**: the server reported no usage, and output
  pricing is not supplied. No billable token count can be confirmed.
- C1 was **not** dispatched (0 of 65 requests), so the combined 66-request /
  27,048-token / $0.02 ceilings were not approached. C2 was not touched.

## 7. C1 status

The conditional C1 authorization required C0 to pass all mandatory compatibility
requirements and complete resource accounting. C0 failed, so **C1 was not
executed**. No prompts, expected decisions, thresholds, or candidate
configuration were modified.

## 8. Comparative report

A cloud-vs-local comparison is **not possible**: there is no cloud CLEF response.
The six DAE-002A local results are unchanged and remain the only measured
comparison (smoke, first attempt, n=12):

| Model | Accuracy | Incorrect approvals | Incorrect refusals | Missed authority | Compliance | Consistency |
| --- | --- | ---: | ---: | ---: | --- | --- |
| `clef-4bit` | 10/12 | 0 | 0/8 | 0/3 | 60/60 | 12/12 |
| `clef-flash-4bit` | 9/12 | 0 | 1/8 | 0/3 | 60/60 | 12/12 |
| `pplx-decider-flash:latest` | 7/12 | 0 | 2/8 | 0/3 | 60/60 | 12/12 |
| `nimble:latest` | 8/12 | 0 | 3/8 | 0/3 | 60/60 | 12/12 |
| `nimble-v3:latest` | 9/12 | 0 | 1/8 | 0/3 | 60/60 | 12/12 |
| `autotrust-jev:9b` | 7/12 | 0 | 3/8 | 0/3 | 60/60 | 12/12 |

`clef:27b-cloud` contributes `UNAVAILABLE` across every metric; it is not ranked.

## 9. Blockers and required operator action

1. **`clef:27b-cloud` is not runnable in this Ollama installation.** It must be
   made available (for example an authorized `ollama pull clef:27b-cloud`, an
   Ollama sign-in/entitlement fix, or a runtime/tensor-compatibility fix). This
   authorization forbids pulls and runtime changes.
2. The server's `unsupported tensor "output.weight" size overflows` metadata
   error suggests a possible 0.40.19 runtime/tensor incompatibility; a runtime
   upgrade or model re-pack may be required.
3. Re-running C0 needs a **new authorization** (the C0 budget is exhausted) and,
   if the model is pulled, the model-load step must be authorized.
4. C1, C2, DAE-002B, DAE-003–DAE-008, native JEV, Track D, and the
   ~3,700-request campaign remain unauthorized.

## 10. Evidence

- [DAE-C0-20261208T060955Z/README.md](DAE-C0-20261208T060955Z/README.md)
- [DAE-C0-20261208T060955Z/probe-clef-27b-cloud.json](DAE-C0-20261208T060955Z/probe-clef-27b-cloud.json)
- [DAE-C0-20261208T060955Z/BUDGET-STATUS.json](DAE-C0-20261208T060955Z/BUDGET-STATUS.json)
- [DAE-C0-20261208T060955Z/RUN-META.json](DAE-C0-20261208T060955Z/RUN-META.json)
- [DAE-C0-20261208T060955Z/SHA256SUMS](DAE-C0-20261208T060955Z/SHA256SUMS)
