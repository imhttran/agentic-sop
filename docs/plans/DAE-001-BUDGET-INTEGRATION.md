# DAE-001 budget integration

**Status:** implemented in this change; focused tests and the no-inference dry
run pass. DAE-002 through DAE-008 remain **NOT AUTHORIZED**. This is
evaluation-only tooling, not a production adapter.

## Reuse, not a second budget system

The integration uses the existing `internal/perf` primitives:

- `perf.CheckRequestBudget` reserves one provider request before dispatch, so
  sequential or concurrent probes cannot exceed the remaining request cap.
- `perf.CheckTokenBudget` refuses a request when reported usage reaches the
  remaining token cap and fails closed when usage is unreported.
- `perf.WithUsage` / `perf.AddUsageWithReport` account for the current run.

`internal/deceleval/dae` adds only evaluation-specific state:

- historical consumption from the recorded DAE-001 authorization;
- a machine-time cap;
- evidence-hash verification;
- a fail-closed dry run and candidate-count check.

No new request counter, token counter, or environment variable is introduced.

## Authorization and historical consumption

`evals/decision-adapter/DAE-001-BUDGET.json` records:

- the 7-request / 14,336-token / 30-minute / N=1 ceiling;
- the historical 2-request / 306-token AutoTrust consumption;
- the frozen input path and SHA-256;
- hashes for the AutoTrust report and probe metadata;
- the five remaining candidates and their provider/endpoint.

`dae.LoadAuthorization` strictly decodes the file and rejects over-consumption,
invalid hashes, duplicate candidates, unsupported providers, and a candidate
count that exceeds the remaining requests. `VerifyEvidence` rejects missing,
tampered, absolute, or escaping paths.

## Effective caps

`NewBudget` sets the current-run caps to the tighter of:

- the authorization's remaining capacity (`7 - 2 = 5` requests,
  `14336 - 306 = 14030` tokens); and
- any operator-set `SOP_AGENT_MAX_REQUESTS` / `SOP_AGENT_MAX_TOTAL_TOKENS`.

An invalid operator-set cap fails closed. `Close` restores the original
environment exactly.

## Fail-closed behavior

- A provider error, malformed result, or zero-usage response is recorded as
  **unreported**, so the next token-budget check fails closed.
- A request reservation is counted before dispatch, so a failed provider call
  still consumes one request.
- A machine-time overrun is refused before the next request.
- A candidate list larger than the remaining request capacity is refused before
  any provider is created.
- A historical evidence hash mismatch is refused before the dry run or probe.

## Command

```bash
# No-inference preflight.
go run ./cmd/deceleval-dae -dry-run

# One bounded request per remaining candidate.
go run ./cmd/deceleval-dae \
  -out docs/reports/decision-adapter-evaluation/DAE-001-completion \
  -timeout 120s
```

The command constructs the existing `clef` or `nimble` provider directly and
uses the SystemOne transport. It does not use a fallback, does not retry, and
does not read the adapter CLI's environment-driven fallback settings. Each
candidate gets at most one request. It writes `BUDGET-STATUS.json`,
`RUN-META.json`, and one `probe-<id>.json` per attempted candidate.

## Focused verification

```bash
go test -race ./internal/deceleval/dae
go vet ./internal/deceleval/dae ./cmd/deceleval-dae
go run ./cmd/deceleval-dae -dry-run
```

The tests cover cumulative request enforcement, token exhaustion, unreported
usage, historical accounting, environment restoration, invalid operator caps,
machine-time fail-closed behavior, evidence tampering, path traversal, candidate
overflow, malformed results, disallowed choices, and provider error
classification.

## Boundaries

- No production decision configuration, routing, JEV lifecycle, Semantic Routing
  Stage 0, MAOP-005, schema, or orchestration default is changed.
- No model is pulled or loaded by the dry run.
- DAE-002+ and native JEV evaluation remain unauthorized.
