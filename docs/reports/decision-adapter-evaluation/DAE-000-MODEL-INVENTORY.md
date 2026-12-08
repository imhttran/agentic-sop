# DAE-000 — Model and endpoint inventory

**Status:** DAE-000 read-only inventory **complete**. This is a metadata and
compatibility inventory, not an evaluation result. No inference request was sent;
no model was pulled, loaded, or removed; no service was started or restarted.

- **Authorized scope:** read-only model and endpoint inventory only.
- **Run timestamp (UTC):** 2026-12-08T03:04:50Z.
- **Base commit:** `d65c6c07` (`origin/main`).
- **Endpoints:** oMLX `http://127.0.0.1:8000`; Ollama `http://127.0.0.1:11434`.
- **Parent plan:** [PLAN-DECISION-ADAPTER-EVALUATION.md](../../plans/PLAN-DECISION-ADAPTER-EVALUATION.md).
- **Authorization packet:** [DECISION-ADAPTER-EVALUATION-AUTHORIZATION-PACKET.md](../../plans/DECISION-ADAPTER-EVALUATION-AUTHORIZATION-PACKET.md).

## 1. Method and boundaries

Read-only calls only:

- `GET /v1/models`, `GET /health`, `GET /api/status`, `GET /v1/models/status`,
  `GET /admin/api/models`, and `GET /admin/api/server-info` on oMLX.
- `GET /api/tags`, `GET /api/ps`, `GET /v1/models`, and `POST /api/show`
  (metadata only) on Ollama.
- `OPTIONS` on the candidate transport routes to test route existence without a
  request body or inference.

Not performed:

- No `POST /v1/systemone`, `POST /v1/chat/completions`, `POST /api/chat`, or
  `POST /v1/decisions`.
- No `ollama pull`, `ollama run`, `ollama rm`, or model load/unload.
- No service start, restart, or configuration change.
- No production configuration, routing, JEV, or Semantic Routing Stage 0 change.

The oMLX and Ollama services were already running before this inventory. The
inventory did not start them. oMLX reported two already-loaded models
(`Qwen3-4B-4bit`, `clef-4bit`); Ollama reported no loaded models.

## 2. Evidence classes

Every compatibility statement is labeled with one of these classes:

| Class | Meaning |
| --- | --- |
| **RUNTIME-VERIFIED METADATA** | Observed directly from the running endpoint (id, digest, size, capabilities, load state). |
| **RUNTIME-VERIFIED ROUTE** | The route exists (`OPTIONS` returned 405, not 404). This does **not** prove the POST contract or response schema. |
| **REPOSITORY-DERIVED COMPATIBILITY** | The adapter, request builder, parser, or prior run evidence in this repository indicates the path. Not exercised in DAE-000. |
| **NOT RUNTIME-VERIFIED** | The request/response contract was not exercised. |
| **UNAVAILABLE** | The endpoint does not expose the field, or the model is not advertised. |

## 3. Identity and runtime facts

| Candidate | Exact served id | Runtime / endpoint | Locality | Version | Digest | Quantization | Memory footprint | Type / capabilities | Availability |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `clef-4bit` | `clef-4bit` | oMLX 0.8.5, `127.0.0.1:8000` | local | runtime 0.8.5; model revision not exposed | not exposed | 4-bit (from id/path; no separate runtime field) | estimated 17.13 GB (15.95 GiB); actual 16.49 GB (15.36 GiB), loaded | `decision` (model_type) | **AVAILABLE — loaded** |
| `clef-flash-4bit` | `clef-flash-4bit` | oMLX 0.8.5, `127.0.0.1:8000` | local | runtime 0.8.5; model revision not exposed | not exposed | 4-bit (from id/path; no separate runtime field) | estimated 6.50 GB (6.06 GiB); actual not measured (not loaded) | `decision` (model_type) | **AVAILABLE — not loaded** |
| `pplx-decider-flash` | `pplx-decider-flash:latest` | Ollama, `127.0.0.1:11434` | local | modified 2026-11-19T20:27:05-06:00 | `4b41cf615edca873461f517d6c9029f6d8c965e191969e8e826d2b14ea13e617` | `mxfp8` | disk 5.65 GB (5.26 GiB); loaded memory `UNAVAILABLE` (`/api/ps` empty) | `decision`, `vision` (capabilities) | **AVAILABLE — not loaded** |
| `nimble` | `nimble:latest` | Ollama, `127.0.0.1:11434` | local | modified 2026-11-19T20:42:06-06:00 | `13ae0a50610239c7cc52589608fc86f8405c5cf1daddd98798771a159e549792` | `mxfp8` | disk 9.27 GB (8.63 GiB); loaded memory `UNAVAILABLE` (`/api/ps` empty) | `decision` (capabilities) | **AVAILABLE — not loaded** |
| `nimble-v3` | — | not advertised on oMLX or Ollama | — | — | — | — | — | — | **NOT AVAILABLE — not advertised** |
| `autotrust-jev:latest` | — | not advertised on oMLX or Ollama | — | — | — | — | — | — | **NOT AVAILABLE — not advertised** |

Footnotes:

- The requested `pplx-decider-flash` and `nimble` names resolve to the exact
  served ids `pplx-decider-flash:latest` and `nimble:latest`. The A/B harness's
  discovery is an exact string match, so an untagged name will be reported as
  missing. Pass the exact served id.
- **Naming collision:** Ollama also advertises `clef-flash:latest` (digest
  `0a2a05d6a581223a9397e6fd2ea92486d4b1a54ec1125065be0c2170ff97ba75`, 12.39 GB,
  `mxfp8`, capabilities `decision`, `vision`). It is **not** the requested
  `clef-flash-4bit`, which is the oMLX model. Do not substitute either id.
- `nimble-v3` and `autotrust-jev:latest` are not present in either endpoint's
  installed-model listing. No pull, install, or load was attempted. Their remote
  or cloud presence was not checked.

### Quantization note

- oMLX does not expose a separate weight-quantization field. The ids
  `clef-4bit` / `clef-flash-4bit` and the model paths state 4-bit; the runtime
  reports `is_paroquant: false` and `model_format: null`. Record quantization as
  "4-bit per id/path; runtime field unavailable."
- Ollama reports `mxfp8` for `nimble:latest` and `pplx-decider-flash:latest`.

### Memory note

- oMLX exposes per-model estimated/actual resident size and an aggregate
  `current_model_memory` of 19.50 GB (18.16 GiB) with `model_memory_max` around
  72.8 GB. Memory pressure was `ok`.
- Ollama exposes the model's on-disk `size`, not resident memory. `/api/ps`
  returned `{"models":[]}`, so loaded-memory footprint is `UNAVAILABLE` without
  loading the model, which this authorization prohibits.
- Model memory footprint is therefore a mix of resident (oMLX, loaded model),
  estimated (oMLX, unloaded model), and disk (Ollama). The report names which
  one it is; it never treats disk size as resident memory.

## 4. Compatibility and measurement availability

| Candidate | Adapter wrapper | Route present at runtime | Expected request / response schema | Repository-derived compatibility | Runtime-verified compatibility | Usage measurement | Latency measurement | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `clef-4bit` | `clef` | `POST /v1/systemone` route present (`OPTIONS` 405) | `systemOneRequest` → `systemOneResponse` → `DecisionResult` | Verified by prior A/B evidence and the production clef provider; SystemOne is the configured transport | **Metadata level only:** `model_type: decision`, route present; schema not exercised | SystemOne `usage.input_tokens`/`output_tokens` expected; not exercised | Client-side `elapsed_ms` via the harness; endpoint does not report per-request latency | Loaded; `thinking_default: true`; `preserve_thinking_default: true` |
| `clef-flash-4bit` | `clef` | same | same | Expected same provider path; no prior SOP run evidence for this exact id | **Metadata level only:** `model_type: decision`, route present; schema not exercised | Same expected; not exercised | Same | Not loaded; `thinking_default: true` |
| `pplx-decider-flash:latest` | `nimble` | `POST /v1/systemone` route present (`OPTIONS` 405) | `systemOneRequest` → `systemOneResponse` → `DecisionResult` | Documented fallback through the `nimble` wrapper; `NIMBLE_TRANSPORT=systemone` is the default | **Metadata level only:** capability `decision`, route present; schema not exercised | Same expected; not exercised | Same | Exact id includes `:latest`; local MLX runner |
| `nimble:latest` | `nimble` | same | same | Provider default; documented SystemOne transport | **Metadata level only:** capability `decision`, route present; schema not exercised | Same expected; not exercised | Same | Exact id includes `:latest`; local MLX runner |
| `nimble-v3` | none established | not advertised | no schema established | No repository evidence for this exact id | **UNAVAILABLE** | `UNAVAILABLE` | `UNAVAILABLE` | Do not assume it shares `nimble`'s schema or transport |
| `autotrust-jev:latest` | none | native JEV `/api/chat` route present on Ollama, but the model is absent | native JEV schema (`status`, `complexity`, `summary`, `findings`) | **Incompatible by inspection** with the existing decision-adapter abstraction; a new provider/bridge would be required | **UNAVAILABLE** | `UNAVAILABLE` for the decision contract | `UNAVAILABLE` | Separate native JEV suitability from generic decision-adapter suitability; bounded probe to be separately authorized |

**Important distinction.** "Route present" means `OPTIONS` returned 405 rather
than 404. It does not prove that a POST with the decision request succeeds or
that the response parses as a `DecisionResult`. Runtime-verified compatibility is
therefore **metadata-level only**; the request/response contract remains
`NOT RUNTIME-VERIFIED`.

## 5. Raw evidence (trimmed)

### 5.1 oMLX `/v1/models`

```json
{"object":"list","data":[
  {"id":"clef-4bit","model_type":"decision","max_model_len":262144},
  {"id":"clef-flash-4bit","model_type":"decision","max_model_len":262144}
]}
```

### 5.2 oMLX `/api/status`

```json
{"status":"ok","version":"0.8.5","models_discovered":5,"models_loaded":2,
 "loaded_models":["Qwen3-4B-4bit","clef-4bit"],
 "model_memory_used":19502373346,"model_memory_max":72844922692,
 "model_memory_used_formatted":"18.16GB","model_memory_max_formatted":"67.84GB"}
```

### 5.3 oMLX `/v1/models/status` (decision models)

```json
{"models":[
  {"id":"clef-4bit","model_path":".../mlx-community/clef-4bit","loaded":true,
   "estimated_size":17126199691,"actual_size":16489393480,
   "engine_type":"decision","model_type":"decision","config_model_type":"qwen3_5",
   "model_context_length":262144,"thinking_default":true,
   "preserve_thinking_default":true,"reasoning_efforts":["low","medium","xhigh"],
   "reasoning_levels":["off","low","medium","xhigh"],"max_tokens":32768,
   "source_type":"local"},
  {"id":"clef-flash-4bit","model_path":".../mlx-community/clef-flash-4bit",
   "loaded":false,"estimated_size":6503445454,"actual_size":null,
   "engine_type":"decision","model_type":"decision","config_model_type":"qwen3_5",
   "model_context_length":262144,"thinking_default":true,
   "reasoning_levels":["off","on"],"max_tokens":32768,"source_type":"local"}
]}
```

### 5.4 Ollama `/api/tags` (relevant entries)

```json
{"models":[
  {"name":"nimble:latest","digest":"13ae0a50610239c7cc52589608fc86f8405c5cf1daddd98798771a159e549792",
   "size":9267567024,
   "details":{"format":"safetensors","family":"qwen3_5","parameter_size":"9.0B",
              "quantization_level":"mxfp8","runner":"mlx"},
   "capabilities":["decision"]},
  {"name":"pplx-decider-flash:latest","digest":"4b41cf615edca873461f517d6c9029f6d8c965e191969e8e826d2b14ea13e617",
   "size":5646220904,
   "details":{"format":"safetensors","family":"qwen3_5","parameter_size":"4.5B",
              "quantization_level":"mxfp8","runner":"mlx"},
   "capabilities":["decision","vision"]}
]}
```

### 5.5 Ollama `/api/ps`

```json
{"models":[]}
```

### 5.6 Ollama `/api/show` (selected fields)

| Model | `num_ctx` | `temperature` | Parameter count | Context length | Embedding length | Capabilities |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| `nimble:latest` | 8192 | 0 | 8,953,803,264 | 262,144 | 4096 | `decision` |
| `pplx-decider-flash:latest` | 32768 | not set | 4,539,639,296 | 262,144 | 2560 | `decision`, `vision` |
| `clef-flash:latest` (not the requested id) | 16384 | not set | 9,531,164,032 | 262,144 | 4096 | `decision`, `vision` |

### 5.7 Route existence (`OPTIONS`, no inference)

| Endpoint | Route | Status |
| --- | --- | ---: |
| oMLX | `/v1/systemone` | 405 |
| oMLX | `/v1/chat/completions` | 405 |
| oMLX | `/v1/decisions` | 405 |
| Ollama | `/v1/systemone` | 405 |
| Ollama | `/v1/chat/completions` | 405 |
| Ollama | `/api/chat` | 405 |

## 6. Findings

1. **Exact ids differ from the requested names for the Ollama models.** Use
   `nimble:latest` and `pplx-decider-flash:latest`. The A/B harness's exact-match
   discovery will not match the untagged names, so the operator must pass the
   exact ids.
2. **`nimble-v3` is not advertised.** It cannot enter the measured set without
   an operator-provisioned model. No pull or load is authorized.
3. **`autotrust-jev:latest` is not advertised.** Neither its native JEV path nor
   its decision-contract path can be exercised now. Preserve the identified
   incompatibility: its native JEV analyzer path (`POST /api/chat` with the JEV
   schema) is not the decision-adapter contract. A bounded compatibility probe
   is prepared for later authorization; no bridge is implemented.
4. **`clef-flash:latest` is not `clef-flash-4bit`.** It is a different Ollama
   model. Do not substitute it for the requested oMLX model.
5. **All available candidates are local.** `clef-4bit`/`clef-flash-4bit` are
   local oMLX models; `nimble:latest`/`pplx-decider-flash:latest` are local MLX
   Ollama models with no `remote_host`. No cloud decision candidate is in the
   measured set.
6. **Runtime-verified compatibility is metadata-level only.** The decision
   request/response contract was deliberately not exercised. DAE-001 is the
   bounded schema gate.
7. **Usage and latency are expected but unexercised.** SystemOne responses are
   expected to carry input/output token usage; per-request latency is measured
   client-side by the harness. oMLX reports only aggregate token/TPS counters.
8. **Loaded-memory footprint is partially unavailable.** oMLX gives resident
   size for `clef-4bit`; `clef-flash-4bit` and the Ollama models are not loaded,
   so only estimated or disk size exists. Loading them is prohibited at DAE-000.
9. **The oMLX decision models default to thinking.** `clef-4bit` and
   `clef-flash-4bit` report `thinking_default: true`; the production SystemOne
   transport sends no reasoning/thinking parameter. This can affect latency and
   output shape and must be recorded in the performance and schema findings.
10. **No production or governance change was made.** The existing decision
    configuration, routing, JEV lifecycle, and Semantic Routing Stage 0 are
    unchanged.

## 7. DAE-000 result

| Candidate | DAE-000 status | Next step |
| --- | --- | --- |
| `clef-4bit` | Available; metadata verified; schema not exercised | DAE-001 schema probe; primary baseline |
| `clef-flash-4bit` | Available; metadata verified; schema not exercised; not loaded | DAE-001 schema probe |
| `pplx-decider-flash:latest` | Available; metadata verified; schema not exercised; not loaded | DAE-001 schema probe; fallback baseline |
| `nimble:latest` | Available; metadata verified; schema not exercised; not loaded | DAE-001 schema probe |
| `nimble-v3` | Not advertised | Blocked until operator provisions it; no pull/load authorized |
| `autotrust-jev:latest` | Not advertised; decision-contract incompatibility preserved | Bounded native-JEV and decision-contract probe after separate authorization; no bridge |

**Remaining blockers before any live evaluation:** operator authorization for
DAE-002+, an evaluation-only integration with the existing `internal/perf`
budget primitives, a dated cost basis, and frozen thresholds. The AutoTrust
decision-interface probe is complete; native JEV suitability remains separate.

## 8. Post-DAE-000 update (2026-12-08T03:30Z)

This section records later endpoint state without rewriting the DAE-000
point-in-time table.

- `autotrust-jev:9b` is now installed and advertised: digest
  `ae39b218bea7ed8fe0b3b2500ae62ef682c06248c387343c129afeb4dbf4d38a`,
  `qwen3_5_text`, 9.0B, 262144 context, 4096 embedding, `mxfp8`, capability
  `decision`, Apache 2.0. It passed the bounded DAE-001 SystemOne decision probe
  through the existing `nimble` provider. Evidence:
  [DAE-001-autotrust-jev-9b/README.md](DAE-001-autotrust-jev-9b/README.md).
- `nimble-v3:latest` is now advertised: digest
  `5b6e67d8b09bd90aa6ca3a9f5177ed97e67a656ea2e8f58f532946e3225bd619`,
  9.26 GB, `mxfp8`, capability `decision`. It passed the remaining DAE-001
  completion probes; see the
  [six-model report](DAE-001-COMPATIBILITY-REPORT.md).
- The DAE-000 "not advertised" status for these two ids is superseded by this
  section. The rest of the DAE-000 record remains the inventory at its original
  timestamp.
