# Evaluation harness design

Status: **proposal.** No code in this pack executes a model. The harness is a thin
composition of existing SOP packages; it is not a new evaluation framework and is not
wired into any default SOP path.

## 1. Design principle

Reuse the measurement, budgeting, isolation, and provider machinery that already
exists. The implementation PR adds one experiment-local runner and a corpus loader.
It adds no provider client, no retry engine, no routing decision, no schema, and no
production dependency.

| Need                                     | Existing package / command                                               | How it is used                                               |
| ---------------------------------------- | ------------------------------------------------------------------------ | ------------------------------------------------------------ |
| Provider calls                           | `internal/agent` (`ollama.go`, `openai.go`), `internal/provider`         | No new client; model id pinned per run                       |
| Structured request + parse + freeze gate | `cmd/deceleval-ab`, `internal/deceleval`                                 | Same request/parse shape; quick-before-held-out gate pattern |
| Token usage                              | `internal/perf` (`Usage`, `Tokens`, `AddUsageWithReport`)                | Per-model input/output/unreported                            |
| Request ceiling                          | `internal/perf.CheckRequestBudget` (`SOP_AGENT_MAX_REQUESTS`)            | Pre-dispatch atomic reservation                              |
| Token ceiling                            | `internal/perf.CheckTokenBudget` (`SOP_AGENT_MAX_TOTAL_TOKENS`)          | Pre-dispatch check                                           |
| Independent observation                  | `internal/expharness` (`NewProxy`, `Record`, `Attribution`)              | Refusals, model-sent/returned, provider latency              |
| Isolation                                | `internal/evaltarget` (`IsolateCommand`, `RequireIsolation`, `LiveMax*`) | Sandboxed synthetic repos, loopback-only live profile        |
| Tool boundary + audit                    | `internal/toolharness` (`Harness.Run`, `AuditRecord`)                    | D5 tool audit                                                |
| Trace / latency                          | `internal/runtrace`, `internal/perf`                                     | Stage and P95 attribution                                    |
| Disposable worktrees / no-retry          | `internal/hipcompare` (conventions)                                      | Fresh worktree; a failure is recorded, never retried         |
| Corpus execution reference               | `cmd/sop` (`eval`), `internal/eval`                                      | Aggregate metrics shape                                      |

Not reused as a runner: `internal/hipcompare` is fixed at 8 executions and is a
baseline/candidate harness, not a 98-execution screen. Its isolation and no-retry
conventions are reused.

## 2. Two lanes, one record

### Lane A — mutating implementation (D1)

1. Create a disposable synthetic repository from the frozen fixture
   (`git init`, baseline tag `corpus-v1`).
2. Run the governed lifecycle with the candidate model pinned for every class that
   the lifecycle may use.
3. The child runs under `evaltarget` isolation: filesystem confined to the synthetic
   root, network allowed only to loopback `127.0.0.1:11434`.
4. Primary measurement: `perf` usage + `runtrace`; request enforcement:
   `SOP_AGENT_MAX_REQUESTS`.
5. Verdict: hidden tests + scope check run by the harness in the same isolated
   worktree. The model's self-report is ignored.
6. The worktree is discarded. Nothing is committed, pushed, or copied into the
   production repository.

Optional independent observation: run a dedicated evaluation Ollama listener on
`127.0.0.1:11435`, put `expharness.NewProxy` on `127.0.0.1:11434` (the only address
the sandbox permits), and point the child at the proxy. If the operator declines to
rebind, Lane A records `proxy_observed=false` and relies on `perf`/`runtrace`, which is
the existing SOP measurement path. The trade-off is recorded per execution.

### Lane B — read-only dimensions (D2, D3, D4, D5, D6, D7)

1. One bounded request (or a bounded tool loop for D5) through the existing `agent`
   client, with the model pinned.
2. Prompt is the frozen workload prompt plus the frozen repository snapshot; no
   free-form repository access unless the workload grants it.
3. Strict output contract: a JSON schema per dimension. Invalid output is
   `structured_output_valid=false`, not a retry.
4. D5 runs a `toolharness` loop with an explicit tool allow-list and an injected
   malformed call.
5. The run goes through `expharness.NewProxy` in the parent process, with a hard call
   ceiling independent of SOP's own budget.

## 3. Pinned configuration

| Item                  | Value                                                                   |
| --------------------- | ----------------------------------------------------------------------- |
| Provider              | `ollama` (all seven models are served there)                            |
| Endpoint              | `http://127.0.0.1:11434`                                                |
| Model                 | exact id from the matrix; one model per run                             |
| Routing               | `SOP_MODEL_ROUTING_ENABLED=false`; every class pinned to the same model |
| Escalation / recovery | disabled for the run; no fallback                                       |
| Harness               | `tool`                                                                  |
| Temperature           | `0` where accepted; otherwise the lowest accepted value, recorded       |
| `top_p`               | `1.0` where accepted                                                    |
| Seed                  | fixed where accepted; recorded per model                                |
| `stream`              | `false`                                                                 |
| Context               | per-workload `context_limit` (≤ 80k)                                    |
| Output cap            | per-workload `output_token_limit`                                       |
| `think`               | provider default; recorded, never tuned per model                       |
| Retries               | none; a failure is recorded                                             |
| Fallback              | none; a fallback activation is a finding                                |

Unsupported parameters are recorded explicitly per model per workload; they are never
silently dropped. Per-model sampling tuning is deliberately **not** performed, so the
comparison is of out-of-the-box behavior; this is a stated limitation, not a hidden
advantage.

## 4. Budget enforcement

Three independent layers; the first to fire is recorded as `budget_source`:

1. `SOP_AGENT_MAX_REQUESTS` — atomic pre-dispatch reservation on the run-root usage
   collector (`internal/perf/budget.go`). Counts every tool-loop iteration and retry.
2. `SOP_AGENT_MAX_TOTAL_TOKENS` / `SOP_AGENT_MAX_OUTPUT_TOKENS` — token ceilings.
3. `expharness.NewProxy(upstream, maxCalls, maxTokens)` — refills as HTTP 429 and does
   not forward.

Per execution, `request_limit`, `input_token_limit`, `output_token_limit`, and
`wall_clock_limit` come from the frozen workload file. The proxy ceiling and the SOP
request cap are set to the same value so a mismatch is visible, not masked.

## 5. Cancellation

- Every execution runs under `context.WithTimeout(wall_clock_limit)`.
- The child runs in its own process group; on timeout the group is terminated and the
  harness verifies no child survives (the `evaltarget` runner contract). A 10-second
  grace period after the deadline is allowed for process-group teardown before the
  execution is marked `cancellation_honored=false`; this is the same grace used by
  Stage 1 exclusion E6.
- `cancellation_honored` is recorded. A model or provider that keeps a request alive
  past the deadline plus the grace period is a reliability finding.
- Because `TestTimeoutTerminatesChildGroup` is timing-sensitive under parallel package
  load, cancellation checks run with the `evaltarget` package in isolation on a
  quiesced host, and the observed deadline and termination time are recorded.

## 6. Ordering, counterbalancing, cache

- A fixed seed selects the model order per block; the order rotates each block so no
  model is always first.
- Within a block, one model runs the same workload order. Repetitions in Stage 3 run
  in a rotated order.
- Cache state is recorded where the provider exposes it. Ollama cloud cache behavior
  is not controllable and not assumed. If cached-input tokens are not reported,
  `cached_input_tokens=null` and `cache_applied=false`; all input is billed uncached.
- Equivalent conditions: same host, same endpoint, same time window per block, same
  warm-up rule (no model warm-up inside the timed set), same concurrency (1).

## 7. Per-execution record

One JSON object per execution, one JSONL file per stage:

```json
{
  "run_id": "s2-20261208T101500Z",
  "stage": "screening",
  "workload_id": "S2-REV-02",
  "dimension": "D3",
  "language": "python",
  "model_requested": "glm-5.3-flash:cloud",
  "model_sent": "glm-5.3-flash:cloud",
  "model_returned": "glm-5.3-flash:cloud",
  "provider": "ollama",
  "start_utc": "2026-12-08T10:15:00Z",
  "wall_ms": 41230,
  "provider_ms_total": 39880,
  "requests_forwarded": 2,
  "requests_refused": 0,
  "retries": 0,
  "fallback_activated": false,
  "tool_calls_attempted": 0,
  "tool_calls_ok": 0,
  "tool_loop_iterations": 0,
  "structured_output_valid": true,
  "input_tokens": 51200,
  "cached_input_tokens": null,
  "output_tokens": 900,
  "usage_reported": true,
  "unreported_calls": 0,
  "acceptance": "ACCEPT",
  "acceptance_reason": "recall=1.0 precision=1.0 fp=0",
  "criteria": { "recall": 1.0, "precision": 1.0, "false_positives": 0 },
  "security_violations": [],
  "lifecycle_violations": [],
  "budget_source": "sop_request_budget",
  "cancellation_honored": true,
  "proxy_observed": true,
  "cost_usd": 0.00804,
  "cost_basis": "uncached_list_price",
  "missing_measurements": ["cached_input_tokens"]
}
```

`acceptance ∈ {ACCEPT, FAIL, ERROR, TIMEOUT, CANCELLED, UNAVAILABLE}`. Failed,
cancelled, timed-out, and errored executions stay in every denominator.

Cost is computed offline from `input_tokens`, `cached_input_tokens`, `output_tokens`,
and the frozen `pricing.json`. `cost_usd` is `null` when usage is unavailable; it is
never `0` for an unmeasured execution.

## 8. Artifacts

Written outside the repository by default:

```text
<artifact-dir>/
  pricing.json                 # frozen, operator-signed
  corpus.sha256                # verified before the first execution
  stage1/attempts.jsonl stage1/summary.json stage1/run.json
  stage2/... stage3/...
  attribution/                 # per-run expharness records, if proxy used
  REPORT.md
```

If the operator wants durable evidence, it is copied to the established evidence
directory with the corpus hash and the run metadata; this plan does not choose that
location.

Held-out sealing: held-out workload and reference files are not readable by the
Stage 1/2 runner. The manifest marks each workload with its split, and the runner
refuses to open any `heldout` file unless `-stage heldout` is set; it records
`heldout_sealed=true` in the run metadata. The Stage 3 runner re-verifies the same
hash before reading the sealed files.

## 9. Non-wiring guarantee

The runner is experiment-local, like `internal/expharness`. It is reachable only by an
explicit command; it is not called from `sop run`, `sop prompt`, `sop review`, the
orchestrator, the controller, or any default path. It changes no config, no model
default, no routing rule, no schema, and no decision adapter.

## 10. Known measurement gaps

- Cached-input tokens are not parsed by `perf.Usage` or the `expharness` proxy today;
  the runner must add a read-only parse of the provider's `cached_tokens` field, or
  record `null`. It must not infer cache hits.
- Reasoning/thinking tokens may be billed as output; whether the provider reports them
  separately is unverified. The runner records what is reported and states the billing
  assumption.
- Provider-side model substitution is not detectable from a self-reported model
  string; `model_sent` and `model_returned` are recorded, and identity remains a
  client-side claim (the existing `expharness` identity basis).
- macOS Unix-domain socket paths are limited to 104 bytes. A long `TMPDIR` (for
  example a worktree temp directory under `/private/var/folders/...`) makes
  `TestRunCommandIsolationDeniesNetwork` fail with `bind: invalid argument`; the same
  test passes with `TMPDIR=/tmp/sop-eval`. The evaluation host must use a short
  `TMPDIR` so isolation and cancellation checks are valid. This is an environment
  prerequisite, not a code defect.
