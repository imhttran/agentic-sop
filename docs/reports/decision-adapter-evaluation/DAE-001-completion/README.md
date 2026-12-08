# DAE-001 completion probes

**Status:** the five remaining DAE-001 compatibility probes completed
successfully under the recorded 7-request / 14,336-token / 30-minute / N=1
ceiling. DAE-001 is complete; DAE-002–DAE-008 remain unauthorized.

- Authorization: [`evals/decision-adapter/DAE-001-BUDGET.json`](../../../../evals/decision-adapter/DAE-001-BUDGET.json)
- Frozen input: [`evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json`](../../../../evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json)
- Six-model report: [`../DAE-001-COMPATIBILITY-REPORT.md`](../DAE-001-COMPATIBILITY-REPORT.md)

## Artifacts

| File | Content |
| --- | --- |
| [`BUDGET-STATUS.json`](BUDGET-STATUS.json) | Per-model results and combined/remaining accounting |
| [`RUN-META.json`](RUN-META.json) | Input hash, timeout, no-retry/no-fallback, concurrency |
| [`SHA256SUMS`](SHA256SUMS) | Hashes of every file in this directory |
| [`probe-clef-4bit.json`](probe-clef-4bit.json) | `clef-4bit` result |
| [`probe-clef-flash-4bit.json`](probe-clef-flash-4bit.json) | `clef-flash-4bit` result |
| [`probe-pplx-decider-flash-latest.json`](probe-pplx-decider-flash-latest.json) | `pplx-decider-flash:latest` result |
| [`probe-nimble-latest.json`](probe-nimble-latest.json) | `nimble:latest` result |
| [`probe-nimble-v3-latest.json`](probe-nimble-v3-latest.json) | `nimble-v3:latest` result |

The AutoTrust `autotrust-jev:9b` evidence is in
[`../DAE-001-autotrust-jev-9b/`](../DAE-001-autotrust-jev-9b/).

## Accounting

- Historical: 2 requests, 306 tokens, 1.6 s.
- Completion run: 5 requests, 1,354 input tokens, 18.65 s.
- Combined: 7 requests, 1,660 tokens, 20.25 s.
- Remaining: 0 requests, 12,676 tokens, 1,779.7 s.
- No retries, no fallback, N=1.
