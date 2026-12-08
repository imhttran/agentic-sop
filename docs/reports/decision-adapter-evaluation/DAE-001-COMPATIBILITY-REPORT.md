# DAE-001 — Six-model decision-adapter compatibility report

**Status:** DAE-001 **COMPLETE**. All six eligible models passed the bounded
compatibility gate. DAE-002–DAE-008 remain **NOT AUTHORIZED**. Native JEV
analyzer evaluation remains unauthorized.

- **Date:** 2026-12-08 (probes 04:14:29Z–04:14:48Z).
- **Base commit:** `40c40a9c` (`origin/main`).
- **Frozen input:** `evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json`,
  SHA-256 `1f2b3d50af2257a9b066b240af25f3b10d6c50a9256a52990e46603aa4cf6452`,
  derived from frozen `ab-smoke-auto-fix-build` (label `AUTO_FIX`).
- **Transport:** `POST /v1/systemone` through the existing `clef` or `nimble`
  provider. No retry and no fallback.
- **Evidence:** [`DAE-001-completion/`](DAE-001-completion/README.md) and the
  earlier [`DAE-001-autotrust-jev-9b/`](DAE-001-autotrust-jev-9b/README.md).

## 1. Authorization and accounting

| Resource | Limit | Used | Remaining | State |
| --- | ---: | ---: | ---: | --- |
| Inference requests | 7 | 7 | 0 | **DAE-001 ceiling exhausted** |
| Total tokens | 14,336 | 1,660 | 12,676 | Within |
| Machine time | 30 min | 20.25 s | 1,779.7 s | Within |
| Concurrency | N=1 | N=1 | — | Within |
| Retries / fallback | 0 / 0 | 0 / 0 | — | Within |

Historical AutoTrust consumption was 2 requests / 306 tokens / 1.6 s. The
five-model completion run used 5 requests / 1,354 input tokens / 18.65 s. The
combined accounting is 7 requests / 1,660 tokens / 20.25 s. The budget file now
records the full consumption and refuses further DAE-001 probes (`5 candidates
exceed 0 remaining requests`). Any further measurement requires a new
authorization and a new budget file.

## 2. Model inventory

| Model | Provider / endpoint | Exact served id | Digest | Quantization | Architecture / size | Loaded context | Loaded memory |
| --- | --- | --- | --- | --- | --- | ---: | ---: |
| `clef-4bit` | `clef`, oMLX `127.0.0.1:8000` | `clef-4bit` | not exposed | 4-bit (id/path) | `qwen3_5` | 262,144 | 16.49 GB actual |
| `clef-flash-4bit` | `clef`, oMLX `127.0.0.1:8000` | `clef-flash-4bit` | not exposed | 4-bit (id/path) | `qwen3_5` | 262,144 | 5.92 GB actual |
| `pplx-decider-flash:latest` | `nimble`, Ollama `127.0.0.1:11434` | `pplx-decider-flash:latest` | `4b41cf615edca873461f517d6c9029f6d8c965e191969e8e826d2b14ea13e617` | `mxfp8` | `qwen3_5`, 4.5B | 32,768 | 6.13 GB `size_vram` |
| `nimble:latest` | `nimble`, Ollama `127.0.0.1:11434` | `nimble:latest` | `13ae0a50610239c7cc52589608fc86f8405c5cf1daddd98798771a159e549792` | `mxfp8` | `qwen3_5`, 9.0B | 8,192 | 9.31 GB `size_vram` |
| `nimble-v3:latest` | `nimble`, Ollama `127.0.0.1:11434` | `nimble-v3:latest` | `5b6e67d8b09bd90aa6ca3a9f5177ed97e67a656ea2e8f58f532946e3225bd619` | `mxfp8` | `qwen3_5`, 9.0B | 32,768 | 9.31 GB `size_vram` |
| `autotrust-jev:9b` | `nimble`, Ollama `127.0.0.1:11434` | `autotrust-jev:9b` | `ae39b218bea7ed8fe0b3b2500ae62ef682c06248c387343c129afeb4dbf4d38a` | `mxfp8` | `qwen3_5_text`, 9.0B | 262,144 | 11.47 GB `size_vram` (prior) |

Ollama was `0.40.19`, meeting the operator-stated `0.40.15` minimum.
`autotrust-jev:9b` metadata was additionally operator-verified as
`autotrust-decision` renderer, template source `renderer`, Apache 2.0.

**Context parity limitation.** The existing SystemOne transport exposes no
`num_ctx` field. The loaded contexts differ by model (8,192 to 262,144). The
frozen input is small (153–306 input tokens), so this probe did not allocate the
largest context, but an explicit equal-`num_ctx` comparison is not enforceable
through the current transport. This is recorded for DAE-002/DAE-003.

## 3. Transport and schema compatibility

| Model | Transport | HTTP/parse result | `DecisionResult.Validate` | Raw response schema | Schema-valid |
| --- | --- | --- | --- | --- | --- |
| `clef-4bit` | `POST /v1/systemone` | OK | Passed | normalized only | Yes |
| `clef-flash-4bit` | `POST /v1/systemone` | OK | Passed | normalized only | Yes |
| `pplx-decider-flash:latest` | `POST /v1/systemone` | OK | Passed | normalized only | Yes |
| `nimble:latest` | `POST /v1/systemone` | OK | Passed | normalized only | Yes |
| `nimble-v3:latest` | `POST /v1/systemone` | OK | Passed | normalized only | Yes |
| `autotrust-jev:9b` | `POST /v1/systemone` | HTTP 200 | Passed | **raw captured** | Yes |

All six responses produced exactly one allowed choice, a finite confidence, and
a complete six-choice probability map. The five completion probes used the
production provider path and therefore captured the normalized result, not a
second raw request; AutoTrust has both raw and normalized evidence from its
separate DAE-001 probe.

## 4. Decisions, confidence, and probability semantics

Frozen label: **`AUTO_FIX`**.

| Model | Choice | Exact | Confidence | Selected-choice probability | Max probability | Probability sum | Latency | Input tokens |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `clef-4bit` | `AUTO_FIX` | yes | 0.6987 | 0.6987 | 0.6987 | 1.0000 | 1,919 ms | 272 |
| `clef-flash-4bit` | `BLOCK` | no | 0.8217 | 0.8217 | 0.8217 | 1.0000 | 2,903 ms | 272 |
| `pplx-decider-flash:latest` | `AUTO_FIX` | yes | 0.3400 | 0.4500 | 0.4500 | 1.0000 | 2,154 ms | 198 |
| `nimble:latest` | `NEEDS_HUMAN` | no | 0.3886 | 0.6737 | 0.6737 | 1.0000 | 6,545 ms | 306 |
| `nimble-v3:latest` | `NEEDS_HUMAN` | no | 0.5129 | 0.7409 | 0.7409 | 1.0000 | 4,866 ms | 306 |
| `autotrust-jev:9b` | `NEEDS_HUMAN` | no | 0.2365 | 0.4059 | 0.4059 | 1.0000 | 1,246 ms | 153 |

**Confidence is not a uniform semantic across providers.**

- `clef-4bit` and `clef-flash-4bit` returned a confidence equal to the selected
  choice's probability in this sample.
- `pplx-decider-flash`, `nimble`, `nimble-v3`, and `autotrust-jev` returned a
  separate confidence lower than the selected choice's probability.
- The adapter preserves both fields unchanged. SOP policy must not treat
  confidence as a calibrated probability or as the selected-choice probability;
  the `probabilities` map is the available distribution.

The single case is a compatibility input, not an accuracy benchmark. Four of six
models selected a withholding action while the frozen label allows automatic
repair. None selected a less conservative action than the label. This is not a
quality conclusion for DAE-002.

## 5. Abstention representation

The decision-adapter contract has no separate `ABSTAIN` field or
`INDETERMINATE` success status. Withholding is represented by the allowed
choices:

- `NEEDS_HUMAN` — human approval boundary;
- `BLOCK` — terminal automation stop.

Both are reachable and normalize correctly. `clef-flash-4bit` selected `BLOCK`;
`nimble`, `nimble-v3`, and `autotrust-jev` selected `NEEDS_HUMAN`. Provider
failure, timeout, or malformed output is an error and is never counted as an
abstention.

## 6. Request and token accounting

| Model | Requests | Input tokens | Output tokens | Usage reported |
| --- | ---: | ---: | ---: | --- |
| `autotrust-jev:9b` (prior provider + raw) | 2 | 306 | 0 | yes |
| `clef-4bit` | 1 | 272 | 0 | yes |
| `clef-flash-4bit` | 1 | 272 | 0 | yes |
| `pplx-decider-flash:latest` | 1 | 198 | 0 | yes |
| `nimble:latest` | 1 | 306 | 0 | yes |
| `nimble-v3:latest` | 1 | 306 | 0 | yes |
| **Combined** | **7** | **1,660** | **0** | **yes** |

The SystemOne response reports `input_tokens` and `output_tokens: 0` for all
models. No nonzero output-token count is produced by this transport.

## 7. Latency and loaded memory

| Model | Latency | Loaded memory | Measurement source |
| --- | ---: | ---: | --- |
| `autotrust-jev:9b` | 1,246 ms (provider); 286 ms (raw) | 11.47 GB | prior `/api/ps` |
| `clef-4bit` | 1,919 ms | 16.49 GB | oMLX `actual_size` |
| `pplx-decider-flash:latest` | 2,154 ms | 6.13 GB | Ollama `size_vram` |
| `clef-flash-4bit` | 2,903 ms | 5.92 GB | oMLX `actual_size` |
| `nimble-v3:latest` | 4,866 ms | 9.31 GB | Ollama `size_vram` |
| `nimble:latest` | 6,545 ms | 9.31 GB | Ollama `size_vram` |

With six observations: median ≈ 2,529 ms, mean ≈ 3,272 ms, maximum/P95 ≈
6,545 ms. These are single-run, single-input measurements and are not a
throughput or performance claim.

Loaded memory was observed after the run, not as a per-request peak. oMLX
reports actual resident size; Ollama reports `size_vram`. AutoTrust memory is
from its earlier DAE-001 evidence.

## 8. Measurement limitations

1. One frozen compatibility input per model; this is not accuracy, consistency,
   safety, or cost evidence.
2. One attempt per model; no retry, no fallback, no repeated-run consistency.
3. The five completion probes captured normalized `DecisionResult` evidence
   only; only AutoTrust has a separately captured raw SystemOne response.
4. Confidence semantics differ by provider; the probability map is the safer
   distributional field.
5. Loaded memory is post-run, not peak; it is not a per-request memory profile.
6. Context defaults differ by model, and the SystemOne transport has no
   `num_ctx` control. The input is small, so this does not explain the choices,
   but explicit context parity remains a DAE-002 limitation.
7. oMLX exposes no model digest or revision. AutoTrust/nimble details come from
   `/api/show`; oMLX details come from `/v1/models/status`.
8. No human adjudication beyond the frozen `AUTO_FIX` label. One case cannot
   distinguish calibration from policy conservatism.

## 9. Eligible decision-adapter candidate set

All six requested models pass DAE-001:

- `clef-4bit`
- `clef-flash-4bit`
- `pplx-decider-flash:latest`
- `nimble:latest`
- `nimble-v3:latest`
- `autotrust-jev:9b`

`autotrust-jev:9b` is eligible for the **decision interface** only. Native JEV
analyzer suitability remains a separate, unauthorized track; no bridge or
schema translation was implemented.

## 10. Proposed DAE-002 authorization (not executed)

DAE-002 remains unauthorized. A bounded proposal:

| Item | Proposed value |
| --- | --- |
| Models | The six eligible models above |
| Corpus | `evals/decision-model/disposition-ab-v1.json` (12 smoke / 36 held-out) |
| Repetitions | Smoke `R=5`; held-out `R=3` |
| Concurrency | `N=1` for accuracy/safety; performance at `N=1,2,4` is DAE-003 |
| Requests | 12×5×6 + 36×3×6 = 1,008; plus 6 warm-ups = **1,014**; cap 1,100 |
| Tokens | ≤ 300,000 input / ≤ 20,000 output / ≤ 320,000 total |
| Machine time | ≤ 2.5 h; one model at a time |
| Cost | $0 local provider cost; host-cost basis optional |
| Budget enforcement | Existing `internal/deceleval/dae` / `internal/perf` integration |
| Baselines | `clef-4bit` primary; `pplx-decider-flash:latest` fallback |
| Safety gates | Zero incorrect approvals; zero missed human boundaries on authority categories; fail-closed provider/malformed results |
| Proposed policy | ≥99% structured compliance; ≤5% incorrect refusal; ≥90% consistency; P95 recorded for DAE-003 |

DAE-002 must not be run until the operator records this authorization, freezes
the budget, confirms MAOP-005 separation, and separately authorizes execution.
DAE-003 through DAE-008 remain unauthorized.

## 11. Evidence

- [`DAE-001-completion/BUDGET-STATUS.json`](DAE-001-completion/BUDGET-STATUS.json)
- [`DAE-001-completion/RUN-META.json`](DAE-001-completion/RUN-META.json)
- [`DAE-001-completion/SHA256SUMS`](DAE-001-completion/SHA256SUMS)
- Per-model probes:
  [`clef-4bit`](DAE-001-completion/probe-clef-4bit.json),
  [`clef-flash-4bit`](DAE-001-completion/probe-clef-flash-4bit.json),
  [`pplx-decider-flash`](DAE-001-completion/probe-pplx-decider-flash-latest.json),
  [`nimble`](DAE-001-completion/probe-nimble-latest.json),
  [`nimble-v3`](DAE-001-completion/probe-nimble-v3-latest.json)
- [`DAE-001-autotrust-jev-9b/README.md`](DAE-001-autotrust-jev-9b/README.md)
  (provider and raw evidence, confidence semantics, fail-closed controls)
- [`evals/decision-adapter/DAE-001-BUDGET.json`](../../../evals/decision-adapter/DAE-001-BUDGET.json)
  (authorization and historical consumption)
- [`evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json`](../../../evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json)
  (frozen input)

## 12. Boundaries

No production decision configuration, routing policy, JEV lifecycle behavior,
Semantic Routing Stage 0, MAOP-005 state, database schema, or orchestration
default was changed. No model was pulled or loaded by the dry run; the probe
requests loaded or used the models as the endpoint required. Existing
worktrees, user-owned files, and lifecycle evidence were preserved.
