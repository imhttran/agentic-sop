# DAE-C0 `clef:27b-cloud` — evidence index

**Status:** **C0 FAILED** — `POST /v1/systemone` returned HTTP 500 for
`clef:27b-cloud`. Per the authorization, **C1 was not executed** and **C2 was not
touched**.

## Run

| Item | Value |
| --- | --- |
| Authorization | `DAE-C0` (decision memory `3aae1711…`, source `operator:dae-c0-c1-2026-12-08`) |
| Command | `go run ./cmd/deceleval-dae -authorization evals/decision-adapter/DAE-C0-BUDGET.json -input evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json -candidate clef:27b-cloud -assume-available -out /tmp/dae-c0-20261208T060955Z -timeout 120s` |
| Window (UTC) | 2026-12-08T06:09:58Z |
| Candidate | `clef:27b-cloud` via `clef` provider, SystemOne, `http://127.0.0.1:11434` |
| Budget | 1 request / 2,048 tokens / 5 min / N=1; no retry, no fallback |
| Result | `provider_error`: `clef: provider_failure: clef: backend status 500: {"error":"Internal Server Error (ref: b4b994ca-ce90-4dba-b868-37a3fbf86b9f)"}` |
| Accounting | 1 request attempted, 0 tokens reported (`usage_reported: false`), 0.146 s |

## Artifacts

| File | Content |
| --- | --- |
| `probe-clef-27b-cloud.json` | The single probe result (schema invalid, provider error) |
| `BUDGET-STATUS.json` | Authorization, result, and accounting (1/1 request) |
| `RUN-META.json` | Frozen input hash, no retry/fallback, timeout |
| `preflight.txt` | Host snapshot at dispatch |
| `ollama-ps-before.json`, `ollama-version.json` | Endpoint state (Ollama `0.40.19`) |
| `console.log` | CLI output |
| `SHA256SUMS` | SHA-256 of every artifact |

## Read-only diagnostics (no inference)

- `/api/tags` lists only `clef-flash:latest` for CLEF; **`clef:27b-cloud` and
  `clef:cloud` are absent**.
- `ollama list` does not include `clef:27b-cloud`.
- `/api/show` resolves registry metadata for `clef:27b-cloud` (qwen35, 27.4B,
  65,536 ctx, 5,120 emb, BF16, `decision`/`vision`), but metadata resolution is
  not availability.
- The Ollama server log records the `POST /v1/systemone` 500 and, at
  2026-12-08T00:10:09 local, `level=ERROR ... msg="couldn't read model metadata"
  error="unsupported tensor \"output.weight\" size overflows"`.
- Local decision models previously served `POST /v1/systemone` with HTTP 200, so
  the endpoint/transport is not the failing component; the cloud model is.

C1 was not run because C0 did not pass the mandatory compatibility gate. C2 was
not allocated.
