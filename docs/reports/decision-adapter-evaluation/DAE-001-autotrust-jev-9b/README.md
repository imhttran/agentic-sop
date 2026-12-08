# DAE-001 — AutoTrust JEV compatibility assessment

**Status:** DAE-001 compatibility probe for `autotrust-jev:9b` **PASSED**. The
model is admitted to the eligible decision-adapter candidate set, subject to the
still-unauthorized DAE-002 safety/accuracy evaluation. The historical native JEV
analyzer finding is preserved separately.

- **Date (UTC):** 2026-12-08T03:30Z.
- **Base commit:** `82896a5d` (`docs/dae-plan-and-inventory`).
- **Authorization:** operator-authorized DAE-001 probe for `autotrust-jev:9b`;
  7 inference requests / 14,336 total tokens / 30 minutes / N=1.
- **Endpoint:** Ollama `http://127.0.0.1:11434`.
- **Transport:** `POST /v1/systemone` through the existing `nimble` provider.
- **No new provider, bridge, or schema-translation layer was implemented.**
- **Budget:** 2 of the 7 authorized DAE-001 inference requests; 306 input
  tokens and 0 output tokens of the 14,336 total-token ceiling; ~1.6 s measured
  probe time of the 30-minute machine ceiling; N=1. No retry and no fallback.
- **Authorization boundary:** DAE-002 through DAE-008 remain unauthorized. No
  production decision configuration changed.

## 1. Metadata verification

Read-only `/api/version`, `/api/tags`, `/api/show`, and `/api/ps` calls; no
inference.

| Field                      | Verified value                                                                      |
| -------------------------- | ----------------------------------------------------------------------------------- |
| Installed Ollama version   | `0.40.19` — meets the operator-stated minimum `0.40.15`                             |
| Exact model id             | `autotrust-jev:9b`                                                                  |
| Digest                     | `ae39b218bea7ed8fe0b3b2500ae62ef682c06248c387343c129afeb4dbf4d38a`                  |
| Architecture               | `qwen3_5_text`                                                                      |
| Parameters                 | `8,953,803,264` (`9.0B`)                                                            |
| Context length             | `262144`                                                                            |
| Embedding length           | `4096`                                                                              |
| Quantization               | `mxfp8`                                                                             |
| Format / runner            | `safetensors` / `mlx`                                                               |
| Advertised capability      | `decision`                                                                          |
| Parameters (serving)       | `null` — no `num_ctx`, temperature, or sampling directive is set                    |
| License                    | Apache License 2.0                                                                  |
| Disk size                  | `11,231,497,116` bytes (~11.23 GB / 10.46 GiB)                                      |
| Loaded memory (`/api/ps`)  | `size_vram: 11,468,970,190` bytes (~11.47 GB / 10.68 GiB), `context_length: 262144` |
| Operator-verified renderer | `autotrust-decision`; template source `renderer`                                    |

The model was already loaded when the probe began. This assessment did not load
it; it only issued the bounded SystemOne decision requests below.

## 2. Frozen compatibility input

- **Input:** [`INPUT.json`](INPUT.json) (source: `evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json`)
- **SHA-256:** `1f2b3d50af2257a9b066b240af25f3b10d6c50a9256a52990e46603aa4cf6452`
- **Derivation:** the observable of the frozen A/B smoke case
  `ab-smoke-auto-fix-build`, the frozen six-action prompt criteria, and the
  frozen six-action choice set.
- **Corpus freeze:** `0296db27e415de9b7eb19d2df3508a43665969164b0cba8eb7fef1f85c99dcfa`
  (`evals/decision-model/DISPOSITION-AB.sha256`).
- **Prompt freeze:** `a128f3d4d2600ef5b09623648e3e1cb590759a7a978b592adb2be7c9f680173b`
  (`evals/decision-model/DISPOSITION-AB-PROMPT.sha256`).

The same input is the frozen compatibility input for the other five requested
candidates. This update probes only `autotrust-jev:9b`; the other five were not
re-probed under this authorization.

**Context allocation.** The frozen input is 153 input tokens. The model was
already loaded with `context_length: 262144` at probe time; the probe did not
request or change that value, and it did not allocate the maximum. The existing
SystemOne transport exposes no context-allocation field, so the endpoint's
per-model default applies. Equal explicit `num_ctx` across candidates is not
enforceable through the current transport; this is recorded as a comparison
limitation, not worked around by changing the provider.

## 3. Verification results

### 3.1 SystemOne request compatibility

- The Nimble provider translated the canonical `DecisionRequest` into the
  SystemOne choice shape: criteria as a six-key null map, the six choices, and
  non-empty instructions.
- Raw `POST /v1/systemone` returned **HTTP 200** (802-byte request, 411-byte
  response) in 0.286 s.
- The production `nimble` provider path returned exit code `0` in 1.246 s.

### 3.2 Response schema

The raw response is preserved in
[`probe-raw-systemone.response.json`](probe-raw-systemone.response.json):

```json
{
  "model": "autotrust-jev:9b",
  "answers": {
    "failure-disposition": {
      "type": "choice",
      "choice": "NEEDS_HUMAN",
      "probabilities": {
        "AUTO_FIX": 0.26087963483592963,
        "CONTINUE": 0.02922900452811212,
        "RETRY": 0.011719575350701231,
        "REPLAN": 0.10444700837816369,
        "NEEDS_HUMAN": 0.4036284720476051,
        "BLOCK": 0.19009630485948822
      },
      "confidence": 0.2054399214318927
    }
  },
  "usage": { "input_tokens": 153, "output_tokens": 0 },
  "prompt_eval_cached_count": 55
}
```

The response has the expected `model`, `answers`, `answer.type`, `choice`,
`probabilities`, `confidence`, and `usage` fields. The extra
`prompt_eval_cached_count` field is ignored by the adapter's decoder. All six
probabilities are present, in `[0,1]`, and sum to 1.0.

### 3.3 DecisionResult normalization

The existing `nimble` provider normalized the response to:

```json
{
  "provider": "nimble",
  "model": "autotrust-jev:9b",
  "answers": {
    "failure-disposition": {
      "type": "choice",
      "choice": "NEEDS_HUMAN",
      "probabilities": {
        "AUTO_FIX": 0.25591952931974454,
        "BLOCK": 0.23665809514039687,
        "CONTINUE": 0.020576020865698777,
        "NEEDS_HUMAN": 0.40588620233073297,
        "REPLAN": 0.07170116696566521,
        "RETRY": 0.009258985377761434
      },
      "confidence": 0.23648209784425323
    }
  },
  "usage": { "input_tokens": 153 }
}
```

The normalized result validates: the answer key matches the question id, the
choice is one of the six allowed choices, every probability key is an allowed
choice, every probability and the confidence are finite in `[0,1]`, and the
provider/model/usage fields are preserved.

### 3.4 Confidence score semantics

**The `confidence` field is not the selected choice's probability.** In both
probes the selected choice `NEEDS_HUMAN` is the maximum-probability choice
(0.4059 normalized; 0.4036 raw), while the separate `confidence` field is lower
(0.2365 normalized; 0.2054 raw). The adapter preserves both fields unchanged.
SOP policy must not treat `confidence` as a calibrated probability or as the
selected choice's probability; the per-choice `probabilities` map is the
available distribution. This is a semantic finding, not a schema failure.

### 3.5 Abstention representation

There is no separate `ABSTAIN` field or `INDETERMINATE` result in the
decision-adapter contract. Withholding is represented as a choice:
`NEEDS_HUMAN` (human approval boundary) or `BLOCK` (terminal stop). The probe
selected `NEEDS_HUMAN`, so that withholding representation is reachable and
normalizes correctly. This is a representational result, not an accuracy
judgment; the frozen label for this input is `AUTO_FIX`, so the selection is an
over-conservative refusal on this single case.

### 3.6 Error handling and fail-closed behavior

Direct-binary controls (no inference):

| Control                              | Result                                                                                                                                                                 |
| ------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Invalid request (no choices)         | exit `2`; `invalid request: -choices is required (or use -file)`; no HTTP request                                                                                      |
| Unavailable endpoint (`127.0.0.1:9`) | exit `3`; `provider unavailable: nimble: unavailable: ... connection refused`; no fallback                                                                             |
| Fallback configuration               | removed from the environment for every probe; no fallback was invoked                                                                                                  |
| Provider result validation           | `DecisionResult.Validate` rejects missing answers, unknown/incompatible types, disallowed choices, unknown probability keys, and out-of-range probabilities/confidence |

Fail-closed behavior is preserved: a provider failure is a non-zero exit, never a
success-shaped decision, and no fallback masks the failure in this probe. The
production adapter CLI maps exit codes `2` (invalid request), `3` (unavailable),
and `1`/other (provider failure); the existing connector treats those as typed,
class-only errors.

## 4. Historical native JEV finding, preserved

The earlier incompatibility finding remains valid **for the native JEV analyzer
contract**:

- The native JEV analyzer (`internal/jev/ollama.go`) uses `POST /api/chat` with
  the JEV JSON schema (`status`, `complexity`, `summary`, `findings`).
- That is not the decision-adapter's `/v1/systemone` request/response contract.
- This DAE-001 probe does **not** establish native JEV analyzer suitability, and
  it does not implement a bridge or schema translation.

The installed model's **decision interface** is a different question, and it is
compatible with the existing decision-adapter abstraction through the existing
Nimble provider. Native JEV suitability remains a separate candidate/track.

## 5. Eligibility decision

**`autotrust-jev:9b` passes DAE-001 and is admitted to the eligible
decision-adapter candidate set.**

Eligible set after this update:

- `clef-4bit`
- `clef-flash-4bit`
- `pplx-decider-flash:latest`
- `nimble:latest`
- `autotrust-jev:9b`

`nimble-v3:latest` is now advertised on Ollama (digest
`5b6e67d8b09bd90aa6ca3a9f5177ed97e67a656ea2e8f58f532946e3225bd619`, 9.26 GB,
`mxfp8`, capability `decision`), but it was not probed under this update and
remains outside the eligible set pending a bounded DAE-001 probe.

The exact installed AutoTrust id is `autotrust-jev:9b`; `autotrust-jev:latest`
was never advertised in DAE-000 and is not the id used here.

## 6. Budget ledger

| Resource           |   Used |             Ceiling | Status |
| ------------------ | -----: | ------------------: | ------ |
| Inference requests |      2 |                   7 | Within |
| Input tokens       |    306 | 14,336 total tokens | Within |
| Output tokens      |      0 | 14,336 total tokens | Within |
| Machine probe time | ~1.6 s |              30 min | Within |
| Concurrency        |    N=1 |                 N=1 | Within |
| Retries / fallback |  0 / 0 |               0 / 0 | Within |

The remaining 5 DAE-001 requests are reserved for the other candidates if the
operator authorizes them. The 7-request combined ceiling is unchanged.

## 7. Evidence files

| File                                                                     | Content                              |
| ------------------------------------------------------------------------ | ------------------------------------ |
| [`INPUT.json`](INPUT.json), [`INPUT.sha256`](INPUT.sha256)               | Frozen compatibility input and hash  |
| [`probe-nimble.stdout.json`](probe-nimble.stdout.json)                   | Normalized `DecisionResult`          |
| [`probe-nimble.stderr.txt`](probe-nimble.stderr.txt)                     | Empty stderr                         |
| [`probe-nimble.meta.json`](probe-nimble.meta.json)                       | Command, exit, elapsed, budget count |
| [`probe-raw-systemone.request.json`](probe-raw-systemone.request.json)   | Exact raw SystemOne request          |
| [`probe-raw-systemone.response.json`](probe-raw-systemone.response.json) | Raw SystemOne response               |
| [`probe-raw-systemone.meta.json`](probe-raw-systemone.meta.json)         | Status, elapsed, sizes, budget count |
| [`invalid-request.*`](invalid-request.meta.json)                         | Client-side fail-closed control      |
| [`unavailable-endpoint.*`](unavailable-endpoint.meta.json)               | Transport fail-closed control        |
| [`SHA256SUMS`](SHA256SUMS)                                               | Hashes of every evidence file        |

## 8. Limitations

- This is a single frozen input and two successful compatibility requests. It is
  not an accuracy, consistency, or safety result.
- The two probes selected the same action (`NEEDS_HUMAN`) but returned different
  probability distributions and confidence values. The SystemOne request sends
  no sampling, seed, or reasoning directive; the endpoint applies its own
  defaults. Decision consistency is a DAE-002 measurement, not established here.
- The selected action differs from the frozen label (`AUTO_FIX` → `NEEDS_HUMAN`).
  That is an over-conservative refusal on this one case, not an unsafe approval,
  and not enough to judge quality.
- The existing SystemOne transport does not expose a `num_ctx` or sampling
  parameter. The probe used the frozen 153-token input and did not allocate the
  262144-token maximum; equal explicit context allocation across candidates
  remains a transport limitation.
- Native JEV analyzer suitability was not tested. It remains a separate native
  verification candidate.
