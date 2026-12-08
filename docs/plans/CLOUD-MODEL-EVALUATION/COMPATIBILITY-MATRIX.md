# Model compatibility matrix

Status: **verified where marked; everything else is unverified proposal.**

Legend: `✓ verified` = observed read-only from the served endpoint or provider CLI.
`? unverified` = must be established by the Stage 1 smoke request. `—` = not
applicable. No cell marked `?` may be assumed at Stage 2.

## 1. Served inventory (verified 2026-12-07)

- Endpoint `http://127.0.0.1:11434`, Ollama `0.40.19`.
- `sop providers --models`: `ollama` healthy (26 models), `mlx` healthy (5).
- All requested models are advertised via `/api/tags`. Advertising is not the same as
  authenticated load; Stage 1 verifies the latter.

## 2. Matrix

| Model | Exact id | Digest (16) | Params | Quant | Context ✓ | Declared caps ✓ | Provider ✓ | Tools ✓ | Structured output | Usage reporting | Cached input | `think` | Status |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Candidate | `beam:cloud` | `6f9b20c827296f6a` | 501B | — | 1,048,576 | completion, thinking, tools | ollama | yes | ? | ? | ? | ? | advertised |
| Candidate | `deepseek-v4-pro:cloud` | `47d1ad2bea02fdcc` | 1.65T | FP8 | 1,048,576 | completion, tools, thinking | ollama | yes | ? | ? | ? | ? | advertised |
| Candidate | `glm-5.3-flash:cloud` | `3e780905abc0e724` | 321B | FP8 | 1,048,576 | completion, thinking, tools, vision | ollama | yes | ? | ? | ? | ? | advertised |
| Candidate | `inkling-2-small:cloud` | `741c3e9e5a2613d6` | 594B | NVFP4 | 1,048,576 | completion, thinking, tools, vision | ollama | yes | ? | ? | ? | ? | advertised |
| Candidate | `nemotron-3-super:cloud` | `c6398e09afd407f9` | 120B | NVFP4 | 262,144 | completion, thinking, tools | ollama | yes | ? | ? | ? | ? | advertised |
| Baseline | `deepseek-v4.1-flash:cloud` | `e04da138d31e0c94` | 763B | FP8 | 1,048,576 | completion, thinking, tools, vision | ollama | yes | ? | ? | ? | ? | advertised |
| Baseline | `gpt-oss:120b-cloud` | `ac7f7a1e778577c4` | 117B | MXFP4 | 131,072 | completion, tools, thinking | ollama | yes | ? | ? | ? | ? | advertised |

Out of scope but recorded to prevent confusion:

| Served id | Digest | Note |
| --- | --- | --- |
| `deepseek-v4.1-flash:1017-cloud` | `4ac3801a8d7e4cfd` | Distinct artifact from the baseline id; not evaluated |
| `deepseek-v4-flash:cloud` | — | Different model family generation; not evaluated |
| `gpt-oss:latest` | — | Smaller 20.9B local model; not the baseline |
| `glm-4.7-flash:latest` | — | Predecessor; not evaluated |

## 3. Structural notes

- **Context**: `nemotron-3-super:cloud` (262,144) and `gpt-oss:120b-cloud` (131,072)
  have smaller windows than the others (1,048,576). All workload ceilings are ≤ 80k
  input, so all fit; the difference is recorded, not normalized away.
- **Thinking models**: every model declares `thinking`. The harness uses the provider
  default and records it; reasoning tokens may be billed as output (unverified).
- **Vision**: `glm-5.3-flash`, `inkling-2-small`, and `deepseek-v4.1-flash` declare
  vision. No workload uses images; the capability is not scored.
- **Quantization** differs (FP8, NVFP4, MXFP4, unlisted for `beam`). This is a real
  confound: the comparison is of the *served artifacts*, not of notional base models.

## 4. Structured output and tools

Declared `tools` capability is necessary but not sufficient. Stage 1 must verify, per
model:

| Check | Method | Fail handling |
| --- | --- | --- |
| Tool schema accepted | send one minimal `tools` array | record `tools_schema=rejected`, exclude if zero successful tool calls |
| Tool call emitted in the expected shape | `SMK-TOOL-01` | exclude if malformed beyond recovery |
| Strict JSON output accepted | `SMK-REV-01` schema | exclude if compliance < 100% |
| `format: json` / JSON-schema mode accepted | probe request | record `format_mode=accepted|ignored|rejected`; fall back to prompt-only JSON and record it |
| Multiple tool calls in one turn | probe | record `parallel_tool_calls=yes|no` |
| Refusal / empty completion | probe | record per model |

## 5. Parameters — pinned and unverified

Pinned for all models:

| Parameter | Pinned value | If unsupported |
| --- | --- | --- |
| `model` | exact id | stop; no substitution |
| `stream` | `false` | stop (the harness does not parse streaming) |
| `temperature` | `0` | use lowest accepted; record |
| `top_p` | `1.0` | record |
| `seed` | fixed | record `seed_supported=false` |
| `num_ctx` | workload context limit | record `ctx_honored=true|false` |
| output cap | workload limit | record `output_cap_honored=true|false` |
| `think` | provider default | record `think_mode` |
| `format` | schema for Lane B | record `format_mode` |
| `tools` | per D5 allow-list | record `tools_schema` |

Every unsupported or ignored parameter is written to the execution record; it is never
silently omitted. Because decoding is not tuned per model, a model that needs non-zero
temperature or a different prompt style may be disadvantaged — this is a stated
limitation of an apples-to-apples comparison, not a hidden bias.

## 6. Usage and cost fields

| Field | Source | Status |
| --- | --- | --- |
| `input_tokens` | Ollama `prompt_eval_count` / OpenAI `usage.prompt_tokens` | existing parse in `internal/agent`; unverified per cloud model |
| `output_tokens` | Ollama `eval_count` / OpenAI `usage.completion_tokens` | same |
| `cached_input_tokens` | provider `cached_tokens` / cache-read field | **not parsed today**; unverified |
| `unreported_calls` | `perf.Tokens` | existing |
| provider request count | `perf` reservation / proxy records | existing |
| model returned | response `model` | self-reported, not attestation |

If a model reports no usage, the execution is `cost_usd=null`, not `0`.

## 7. Pricing row mapping

| Exact id | Pricing row used | Status |
| --- | --- | --- |
| `beam:cloud` | `beam` | operator-supplied; currency/billing units unconfirmed |
| `deepseek-v4-pro:cloud` | `deepseek-v4-pro` | same |
| `glm-5.3-flash:cloud` | `glm-5.3-flash` | same |
| `inkling-2-small:cloud` | `inkling-2-small` | same |
| `nemotron-3-super:cloud` | `nemotron-3-super` | same |
| `deepseek-v4.1-flash:cloud` | `deepseek-v4.1-flash` | same; `:1017-cloud` not priced |
| `gpt-oss:120b-cloud` | `gpt-oss:120b` | same |

## 8. Compatibility verdicts used by Stage 1

- `COMPATIBLE` — advertised, loads, tools work, schema-valid output, usage reported.
- `COMPATIBLE_NO_USAGE` — everything works but usage is unavailable; may screen, may
  not be a finalist.
- `INCOMPATIBLE` — cannot load, no tools, schema-valid output impossible, or
  cancellation not honored; excluded with a reason.
- `UNVERIFIED` — not yet exercised; default before Stage 1.
