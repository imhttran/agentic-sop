# Stage 1 readiness blocker

Status: **Stage 1 authorized; execution not started.** The pre-dispatch budget
gate fails with the merged harness. No model request was made.

- Authorization: operator approval 2026-12-08 (Stage 1 only)
- Corpus: `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
- Harness: `internal/cloudeval` at `40c40a9c`
- Branch reserved for the fix: `cloud-eval-lanea-accounting` (empty at `40c40a9c`)

## 1. Preflight (passed)

| Check | Result |
| --- | --- |
| PR #678 containment | `40c40a9c` on `origin/main`; implementation head `d2d6f5f5` is an ancestor |
| Post-merge CI | 20/20 terminal success |
| Corpus digest | `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09` |
| Security gate | PASS / COMPLETE; fixture exclusion is the single path `evals/cloud-model/fixtures` |
| Model ids | all seven advertised with the frozen digests |
| Runtime | `sop` on PATH; endpoint `127.0.0.1:11434`; no `.env` |
| Competing campaign | none (`ollama serve` only) |
| SOP memory | Stage 1 authorization recorded |

## 2. Blocking finding

The authorized limits are 150 cumulative requests, 2.4M tokens, and $1.20
estimated cost. The merged harness enforces those limits for the read-only lane,
but **not for the mutating Lane A (D1)**, so the cumulative budget cannot be
guaranteed.

Evidence in `internal/cloudeval/runner.go` at `40c40a9c`:

1. `runImplementation` calls `r.Life.Run` (line 429) but never copies
   `LifecycleResult.Requests/InputTokens/OutputTokens` into the record.
2. `RunWorkload` computes the usage delta from the parent `perf.Usage`
   (lines 300-302). Lane A runs in a child `sop` process, so that delta is zero.
   The stage reservation is then settled from the record (lines 328-335), so
   Lane A settles **zero** requests, tokens, and cost.
3. `ExecLifecycle` builds the child environment from `os.Environ()` (lines
   170-182) and does not install per-workload
   `SOP_AGENT_MAX_REQUESTS` / `SOP_AGENT_MAX_TOTAL_TOKENS`. The child inherits
   the **stage** cap, so one Lane A execution can consume up to 150 requests,
   not the workload's 8.
4. `perf.Tokens.Calls` counts calls that reported usage. Failed provider
   requests are enforced by the child's pre-dispatch reservation but are not
   exposed in `perf.Tokens`, so they cannot be reported or folded into the
   parent's cumulative accounting.

Consequence: seven Lane A executions could consume far more than the authorized
request/token/cost envelope while the parent reports zero. This is a budget
enforcement failure, not a model-quality result.

## 3. Required remediation (no inference)

1. In `ExecLifecycle` (or around `Life.Run`), set the child environment to the
   workload limits, bounded by the stage remaining budget:
   - `SOP_AGENT_MAX_REQUESTS = min(w.Limits.Requests, stage remaining)`
     (D1: 8).
   - `SOP_AGENT_MAX_TOTAL_TOKENS = min(w.Limits.InputTokens+w.Limits.OutputTokens,
     stage remaining)` (D1: 125,000).
   Restore the previous environment after the child exits.
2. Fold the child's reported `tokens` into the record: set
   `rec.Requests`, `rec.InputTokens`, `rec.OutputTokens`, and
   `rec.UsageReported` from `LifecycleResult`, then compute cost from those
   tokens. Skip the parent `fillUsage` for D1.
3. Account for the child's pre-dispatch request consumption. If the child's
   reservation count is not exposed, commit the conservative per-execution cap
   (8 requests) and record the reported successful calls separately; do not
   report zero. A recording proxy is the alternative if exact failed-request
   accounting is required.
4. Add a deterministic test: a mock lifecycle returns usage, and the stage
   enforcer commits it; a second execution then sees the reduced remaining
   budget.
5. Update `IMPLEMENTATION-READINESS.md` and rerun `go test ./...`.

## 4. Options

| Option | Consequence |
| --- | --- |
| **A. Authorize the fix (recommended)** | Small deterministic change on `cloud-eval-lanea-accounting`; merge, then run Stage 1 under the authorized caps. |
| B. External recording proxy | The `expharness` proxy can enforce global calls/tokens across both lanes, but the CLI is not wired for it and cost still requires a custom wrapper. Changes the measurement basis. |
| C. Narrow Stage 1 to read-only workloads | Removes Lane A from the smoke, changing the approved composition; not recommended. |

No option expands the authorized budget.

## 5. What was not done

- No inference, compatibility probe, or model load request.
- No harness modification.
- No change to production models, routing, decision adapters, JEV, MAOP-005,
  Semantic Routing Stage 0, schema, orchestration defaults, or `.env`.
- No Stage 1 execution; no results are claimed.
