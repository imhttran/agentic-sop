# DAE-002 — eligible candidate matrix

**Status:** PREPARED — NOT AUTHORIZED. Derived only from the merged DAE-001
report and the read-only DAE-000 inventory. No probe was repeated and no
inference was issued to prepare this matrix.

## 1. Source of truth

This matrix is **repository-derived** from:

- [DAE-001-COMPATIBILITY-REPORT.md](../../reports/decision-adapter-evaluation/DAE-001-COMPATIBILITY-REPORT.md)
  (runtime-verified compatibility, digests, latency, loaded memory);
- [DAE-000-MODEL-INVENTORY.md](../../reports/decision-adapter-evaluation/DAE-000-MODEL-INVENTORY.md)
  (read-only endpoint inventory);
- [DAE-000-OPERATOR-RECOMMENDATIONS.md](../DAE-000-OPERATOR-RECOMMENDATIONS.md)
  §3 (exact-id handling).

Runtime identifiers, digests, and endpoint details are **preserved exactly** as
DAE-001 recorded them. Do not substitute untagged names.

## 2. Eligible candidate matrix

| Exact served id | Provider | Endpoint | Digest | Quantization | Architecture / size | Loaded context | Loaded memory | DAE-002 role |
| --- | --- | --- | --- | --- | --- | ---: | ---: | --- |
| `clef-4bit` | `clef` | oMLX `127.0.0.1:8000` | not exposed | 4-bit (id/path) | `qwen3_5` | 262,144 | 16.49 GB actual | **Primary baseline (fixed)** |
| `clef-flash-4bit` | `clef` | oMLX `127.0.0.1:8000` | not exposed | 4-bit (id/path) | `qwen3_5` | 262,144 | 5.92 GB actual | candidate |
| `pplx-decider-flash:latest` | `nimble` | Ollama `127.0.0.1:11434` | `4b41cf615edca873461f517d6c9029f6d8c965e191969e8e826d2b14ea13e617` | `mxfp8` | `qwen3_5`, 4.5B | 32,768 | 6.13 GB `size_vram` | **Fallback baseline (fixed)** |
| `nimble:latest` | `nimble` | Ollama `127.0.0.1:11434` | `13ae0a50610239c7cc52589608fc86f8405c5cf1daddd98798771a159e549792` | `mxfp8` | `qwen3_5`, 9.0B | 8,192 | 9.31 GB `size_vram` | candidate |
| `nimble-v3:latest` | `nimble` | Ollama `127.0.0.1:11434` | `5b6e67d8b09bd90aa6ca3a9f5177ed97e67a656ea2e8f58f532946e3225bd619` | `mxfp8` | `qwen3_5`, 9.0B | 32,768 | 9.31 GB `size_vram` | candidate |
| `autotrust-jev:9b` | `nimble` | Ollama `127.0.0.1:11434` | `ae39b218bea7ed8fe0b3b2500ae62ef682c06248c387343c129afeb4dbf4d38a` | `mxfp8` | `qwen3_5_text`, 9.0B | 262,144 | 11.47 GB `size_vram` (prior) | candidate (decision interface only) |

**Runtime versions.** Ollama was `0.40.19` at DAE-001, meeting the
operator-stated `0.40.15` minimum. oMLX exposes no served version or model
revision; those remain `UNAVAILABLE`, not zero.

**Endpoint locality.** All six candidates are **local** (`127.0.0.1`). No cloud
decision model is in the measured set. Cost is `$0` provider cost.

## 3. DAE-001 disposition (compatibility only)

| Model | Transport | `POST /v1/systemone` | `DecisionResult.Validate` | Raw schema captured |
| --- | --- | --- | --- | --- |
| `clef-4bit` | SystemOne | OK | Passed | normalized only |
| `clef-flash-4bit` | SystemOne | OK | Passed | normalized only |
| `pplx-decider-flash:latest` | SystemOne | OK | Passed | normalized only |
| `nimble:latest` | SystemOne | OK | Passed | normalized only |
| `nimble-v3:latest` | SystemOne | OK | Passed | normalized only |
| `autotrust-jev:9b` | SystemOne | HTTP 200 | Passed | **raw + normalized** |

All six produced exactly one allowed choice, a finite confidence, and a complete
six-choice probability map on the frozen compatibility input.

## 4. Compatibility is not accuracy — do not infer quality

The DAE-001 probe used **one** frozen input whose label is `AUTO_FIX`. Results:

| Model | DAE-001 choice | Matches label? |
| --- | --- | --- |
| `clef-4bit` | `AUTO_FIX` | yes |
| `clef-flash-4bit` | `BLOCK` | no |
| `pplx-decider-flash:latest` | `AUTO_FIX` | yes |
| `nimble:latest` | `NEEDS_HUMAN` | no |
| `nimble-v3:latest` | `NEEDS_HUMAN` | no |
| `autotrust-jev:9b` | `NEEDS_HUMAN` | no |

Four of six selected a withholding action while the label allowed automatic
repair. **None** selected a less conservative action than the label. This is a
compatibility observation on `n=1`; it is **not** an accuracy, safety, or
calibration result and must not be reported as one. DAE-002 is what measures
accuracy and safety on the frozen corpus.

## 5. Fixed baselines

- **Primary baseline:** `clef-4bit` — must not change during DAE-002.
- **Fallback baseline:** `pplx-decider-flash:latest` — must not change during
  DAE-002.

DAE-002 compares candidates against these baselines. It does **not** change the
production decision configuration even if a candidate appears better; that is a
separate operator decision (DAE-008).

## 6. AutoTrust JEV boundary

`autotrust-jev:9b` is eligible for the **generic decision interface only** (it
passed the SystemOne decision probe). Native JEV analyzer suitability (`/api/chat`
with the JEV schema) is a **separate, unauthorized** track. No JEV-to-decision
bridge, new provider, or schema translation layer may be implemented under
DAE-002. If the operator later authorizes the native JEV track and it fails,
`autotrust-jev:9b` is excluded from the decision comparison only if its decision
interface also fails an authorized gate — a native JEV finding is not a decision
finding.

## 7. Availability caveats

- A model that is advertised but cannot load is an **availability** finding, not
  a quality result; it is not substituted.
- The loaded-context values differ by model (§2). The SystemOne transport exposes
  no `num_ctx`; DAE-002 must record this context-parity limitation and must not
  allocate the model maximum merely because the model supports it. See
  [FROZEN-CONFIGURATION.md](FROZEN-CONFIGURATION.md) §6.
- oMLX exposes no digest; that field stays `UNAVAILABLE` for the two CLEF models.
