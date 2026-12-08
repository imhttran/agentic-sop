# Stage 1 Lane A reliability remediation

Status: **remediation implemented and deterministically qualified; no live
inference authorized by this document.** Stage 2 and Stage 3 remain
unauthorized. The campaign's cumulative budget is unchanged.

This document records the Lane A root cause, the deterministic validation
configuration, the abnormal-termination accounting, the end-to-end
qualification evidence, the corrected cumulative ledger, the D1 comparability
assessment, and the exact remaining-workload commands for operator
authorization.

## 1. Root cause

Four distinct defects were found. Only one of them was a model-quality outcome.

### 1.1 Required validation was never configured (harness)

`deepseek-v4-pro:cloud` D1 produced a real governed mutation after 17 requests
and then failed at the quality gate:

```text
run prompts/prompt-...: FAIL
  - required validation is not configured
classification: TERMINAL (VALIDATION_NOT_CONFIGURED, HIGH)
```

Fixtures are materialized as a git repository with no `.agent-sdlc/`, so
`validate.Enabled(cfg.Validation)` was false for every Lane A execution. The
lifecycle correctly fails closed — an empty validation suite proves nothing —
but the harness never supplied the policy the evaluated model must not choose.

This is a **harness configuration failure**, not a model defect.

### 1.2 Harness input leaked into the acceptance scope (harness, latent)

`ExecLifecycle` wrote `TASK.md` into the materialized worktree. `TASK.md` is not
in `ignoredArtifact`, so it appeared in `git status --porcelain` and was counted
as a changed file. `ScoreImplementation` requires every changed path to be in
`allowed_paths` (`client.go`, `client_test.go`), so **any** D1 execution that
reached scoring would have failed `scope_ok`.

This was latent because no D1 execution had reached scoring. The task text is
now written where the harness already owns state:
`.agent-sdlc/eval-task.md`, which the change-set filter ignores and the
evaluation model is forbidden to modify.

### 1.3 Usage was lost on abnormal termination (harness)

`gpt-oss:120b-cloud` D1 failed during planning with `provider returned an empty
response`. The child printed no `tokens` object, so the parent recorded
`requests=0` with `usage_reported=false` and the stage stopped. The child's own
run artifact (`metrics.json`) is written on the failure path by a deferred
recorder and carries the dispatched-call count and the unreported-call count.
The harness never read it.

The misclassification is the same mechanism recorded as a historical correction
for `nemotron-3-super:cloud` D1 (8 dispatched requests recorded as zero). The
runtime now recovers the child's persisted usage, so a known dispatch can no
longer be classified as zero dispatch.

### 1.4 Model-quality outcomes, kept as outcomes

| Model                       | D1 outcome                                                            | Class                                               |
| --------------------------- | --------------------------------------------------------------------- | --------------------------------------------------- |
| `beam:cloud`                | `CONTINUE` — "no governed mutation"; 17 requests, 43,499/2,393 tokens | model quality (no change made)                      |
| `glm-5.3-flash:cloud`       | 24/24 request cap hit while implementing                              | workload-budget-incompatible                        |
| `deepseek-v4.1-flash:cloud` | provider returned an empty response after 11 requests                 | model/provider behavior                             |
| `deepseek-v4-pro:cloud`     | mutation made; failed on unconfigured validation                      | harness (§1.1)                                      |
| `gpt-oss:120b-cloud`        | plan failed on an empty response; no usage object                     | model behavior **and** harness evidence loss (§1.3) |

None of these five outcomes is re-run by this remediation.

## 2. Deterministic validation configuration

`ExecLifecycle` now establishes the required validation policy **before** the
child starts, from frozen corpus data only. The evaluated model never decides
whether validation is configured.

Policy (`internal/cloudeval/laneaconfig.go`):

- **Test command = the fixture's frozen `visible` check.** That command is the
  workload's own acceptance definition, so the governed quality gate and the
  frozen scoring agree. For the Go smoke fixture it is exactly the project
  convention's `go test ./...`; the same rule covers Rust, Java (synthesized
  from `source_dirs`/`main`), and Python.
- **Build = a no-op.** The frozen check compiles what it tests.

SOP's own project detection (`projectdetect`, the mechanism `sop init` uses) is
applied as confirming evidence: when it proposes exactly this test command, the
recorded source names the detected convention and language. Detection is
deliberately **not** used to add its build/lint categories, for two measured
reasons: `gofmt -l .` would fail a semantically correct implementation for
formatting alone, and `cargo build --locked` cannot succeed in the Rust fixtures
(no lockfile). Either would suppress the corpus's own test/hidden evidence and
make D1 incomparable. This is a measurement-alignment choice, not a relaxation
of the security or lifecycle gates.

The policy is rendered by the single template owner
(`config.TemplateWithValidation`) and written to `.agent-sdlc/config.yaml`,
exactly as `sop init` writes it. An existing configuration is never overwritten;
if it exists without validation, the execution fails closed before dispatch and
is returned as a harness configuration failure (`ErrHarnessConfig`), which stops
the stage.

The source of the policy is recorded on every record
(`validation_source`), and the harness revision is recorded separately
(`harness_config_revision = lanea-validation-v1`) on every record, in
`run-<stage>.json`, and in `summary-<stage>.json`.

## 3. Usage reporting on abnormal termination

`ExecLifecycle` distinguishes these sources and never fabricates usage:

| Evidence                                       | Result                                                         |
| ---------------------------------------------- | -------------------------------------------------------------- |
| Structured stdout `tokens` object              | `usage_source = "stdout"`, reported per call                   |
| Any call without a usage report                | `usage_reported = false`, `unreported_calls > 0`               |
| No stdout document, child wrote `metrics.json` | `usage_source = "metrics.json"`, requests and tokens recovered |
| No usage evidence at all                       | `usage_source = ""`, `requests = 0`                            |

Accounting rules enforced by `Runner.RunWorkload`:

- A **known dispatch is never zero dispatch.** Zero dispatch requires failure
  class `config`, `requests == 0`, and no usage evidence; only then are the
  request, token, and cost bounds cleared to zero.
- **Unknown usage is charged at its conservative bound**, never at zero: the
  request bound is the reserved workload allowance (never below the known
  dispatch), the token bound is the workload's input/output allowance, and the
  cost bound is the reserved estimate. The pre-dispatch reservation already
  proved that allowance fits the stage envelope.
- The stage **stops** (`ErrUsageUnavailable`) only when the unknown consumption
  has no bound at all, i.e. budget compliance genuinely cannot be established.
- A bounded unknown is preserved as `acceptance = ERROR` with
  `missing_measurements` containing `usage`; it is never accepted.

## 4. Corrected historical ledger

All original artifacts are unchanged; corrections are additive in
[`corrections.jsonl`](../../reports/evidence/cloud-model-stage1/corrections.jsonl).
The ledger now covers all 21 attempts across revisions 1 and 2.

| Item                                | Corrected value   |
| ----------------------------------- | ----------------- |
| Attempts                            | 21                |
| Requests (accounting, conservative) | 154               |
| Known input / output tokens         | 366,087 / 80,424  |
| Unknown-usage attempts              | 2                 |
| Input / output token upper bound    | 616,087 / 170,424 |
| Known cost                          | $0.2398           |
| Cost upper bound                    | $0.4438           |
| Wall clock                          | 7m 46.637s        |
| Corrections applied                 | 3                 |

The third correction is the approved `gpt-oss:120b-cloud` D1 record:

| Field                            | Value                                    |
| -------------------------------- | ---------------------------------------- |
| Known dispatch (evidence)        | at least 1 (`known_dispatched_at_least`) |
| Accounting requests              | 24 (workload allowance; conservative)    |
| Input / output token upper bound | 150,000 / 40,000                         |
| Cost upper bound                 | $0.114                                   |
| Zero dispatch                    | false                                    |

It replaces, rather than adds to, the record's own contribution (`0` requests,
$0.0465 bound), so partially reported consumption is not double-counted.

Regenerate:

```bash
go run ./cmd/cloudmodeleval -reconcile -out /tmp/recon \
  -history docs/reports/evidence/cloud-model-stage1/historical-attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v2/attempts-smoke.jsonl \
  -corrections docs/reports/evidence/cloud-model-stage1/corrections.jsonl
```

## 5. End-to-end deterministic qualification

Qualification drives the **real child `sop` binary** (built from this checkout),
the **real materialized fixture**, and a deterministic mock `/api/chat` provider.
It uses the same `ExecLifecycle` and `Runner` the campaign uses; no second
harness exists.

```bash
TMPDIR=/tmp/sopchk go test ./internal/cloudeval/ -run 'TestLaneA' -v
```

| Test                                                          | What it proves                                                                                                                                                                                                                         |
| ------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestLaneAGovernedLifecycleEndToEnd`                          | plan → mutation → real `go test ./...` validation (`validation.json` PASS) → review → completion, with usage attributed to the child's own stdout report                                                                               |
| `TestLaneAQualificationScoresAcceptance`                      | the same lifecycle yields `ACCEPT` with `visible_ok`, `hidden_ok`, and `scope_ok` (no harness artifact in the change set), priced usage, exactly-once budget commit, `harness_config_revision`, and a preserved `attempts-smoke.jsonl` |
| `TestLaneAQualificationAbnormalTerminationIsAccounted`        | a child that cannot start preserves the attempt with no fabricated usage and no usage source                                                                                                                                           |
| `TestEnsureValidationConfig*`                                 | the Go fixture requires exactly `go test ./...`, the frozen-check fallback for an undetected project, and "never overwrite an operator policy / fail closed without validation"                                                                                                                |
| `TestExecLifecycleConfiguresValidationBeforeChild`            | the policy exists in the worktree before the child runs                                                                                                                                                                                |
| `TestExecLifecycleRecoversUsageFromMetrics`                   | a child that dies before printing its document still has dispatch and tokens attributed from `metrics.json`                                                                                                                            |
| `TestExecLifecyclePrefersStdoutUsage`                         | the stdout document wins over persisted metrics                                                                                                                                                                                        |
| `TestKnownDispatchIsNeverZeroDispatch`                        | a dispatched failure resembling a config error is not relabelled zero dispatch                                                                                                                                                         |
| `TestZeroDispatchRequiresNoDispatchEvidence`                  | zero dispatch consumes one attempt and charges nothing                                                                                                                                                                                 |
| `TestLaneAMissingUsageCommitsBound` / `…UnboundedFailsClosed` | bounded unknown commits the allowance; unbounded unknown stops the stage                                                                                                                                                               |
| `TestReconcileChargesUnknownUsageRequestBound`                | the ledger charges the conservative bound while keeping the known dispatch                                                                                                                                                             |
| `TestHarnessRevisionIsRecorded`                               | records carry the harness configuration revision                                                                                                                                                                                       |

The qualification uses no cloud provider, no credential, and no network beyond
a loopback `httptest` server.

### 5.1 Historical comparisons the qualification does not license

A successful mock run proves the execution path; it does not establish that any
candidate model produces a valid implementation. In particular the mock provider
writes a known-correct patch, so its `ACCEPT` says nothing about model quality.

## 6. Historical D1 comparability

All five existing D1 outcomes were produced under the pre-remediation harness
(no validation configuration, no usage recovery, harness artifact in the change
set). They are therefore **not comparable** to a D1 execution under
`lanea-validation-v1`:

| Model                       | Pre-remediation outcome                | Usable for D1 ranking?             |
| --------------------------- | -------------------------------------- | ---------------------------------- |
| `beam:cloud`                | no governed mutation                   | no (pre-remediation harness)       |
| `deepseek-v4-pro:cloud`     | blocked by §1.1                        | no (harness)                       |
| `deepseek-v4.1-flash:cloud` | empty provider response                | no (harness/transient, unverified) |
| `glm-5.3-flash:cloud`       | 24/24 request cap                      | no (workload-budget-incompatible)  |
| `gpt-oss:120b-cloud`        | plan empty response, usage unavailable | no (evidence integrity)            |

Consequences:

- D1 is **excluded from comparative scoring** until a uniform rerun exists.
  This is already the operator's decision; it is now a measured statement rather
  than a precaution.
- `D1` outcomes must not be combined with `D3`/`D5` into a single ranking.
  `D3`/`D5` were produced by an unchanged read-only/tool path (the Lane A
  remediation does not touch it), so the existing `D3`/`D5` results remain
  comparable across revisions.
- A uniform D1 rerun across all seven candidates needs a new operator
  authorization (see §8.3). It is not authorized here and the attempt ceiling is
  not raised.

## 7. Exact remaining-workload commands

Revision-2 matrix status: 7 of 13 executed. Six remain, split into two
independently authorizable scopes.

- **Scope A** (D3/D5, unaffected by Lane A): `nemotron-3-super` and `gpt-oss`
  review + tool workloads.
- **Scope B** (D1): `inkling-2-small` and `nemotron-3-super`. Scope B depends on
  Lane A qualification, which §5 now provides.

Build both binaries from the merge commit of this remediation and pin them:

```bash
git -C . rev-parse HEAD
go build -o /tmp/cloud-eval-bin-v3/cloudmodeleval ./cmd/cloudmodeleval
go build -o /tmp/cloud-eval-bin-v3/sop ./cmd/sop
shasum -a 256 /tmp/cloud-eval-bin-v3/cloudmodeleval /tmp/cloud-eval-bin-v3/sop
```

### Scope A — remaining D3/D5 (4 executions)

```bash
SOP_CLOUD_EVAL_AUTHORIZED=1 /tmp/cloud-eval-bin-v3/cloudmodeleval \
  -stage smoke -allow-live \
  -corpus evals/cloud-model-v2 \
  -pricing evals/cloud-model-v2/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -sop-binary /tmp/cloud-eval-bin-v3/sop \
  -source-revision <this-remediation-merge-commit> \
  -execution-limit 27 -request-limit 275 -token-limit 2200000 \
  -cost-limit 1.10 -wall-limit 5h30m \
  -history docs/reports/evidence/cloud-model-stage1/historical-attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v2/attempts-smoke.jsonl \
  -corrections docs/reports/evidence/cloud-model-stage1/corrections.jsonl \
  -history-corpus-digest 4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09 \
  -pairs nemotron-3-super:cloud:SMK-REV-01,nemotron-3-super:cloud:SMK-TOOL-01,gpt-oss:120b-cloud:SMK-REV-01,gpt-oss:120b-cloud:SMK-TOOL-01 \
  -out /tmp/cloud-model-eval-stage1-v3a
```

### Scope B — remaining D1 (2 executions)

Requires Scope A's qualification precondition (§5) and is otherwise independent;
it may run before or after Scope A, never concurrently with it.

```bash
SOP_CLOUD_EVAL_AUTHORIZED=1 /tmp/cloud-eval-bin-v3/cloudmodeleval \
  -stage smoke -allow-live \
  -corpus evals/cloud-model-v2 \
  -pricing evals/cloud-model-v2/pricing.json \
  -endpoint http://127.0.0.1:11434 \
  -sop-binary /tmp/cloud-eval-bin-v3/sop \
  -source-revision <this-remediation-merge-commit> \
  -execution-limit 27 -request-limit 275 -token-limit 2200000 \
  -cost-limit 1.10 -wall-limit 5h30m \
  -history docs/reports/evidence/cloud-model-stage1/historical-attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1/attempts-smoke.jsonl,docs/reports/evidence/cloud-model-stage1-v2/attempts-smoke.jsonl \
  -corrections docs/reports/evidence/cloud-model-stage1/corrections.jsonl \
  -history-corpus-digest 4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09 \
  -pairs inkling-2-small:cloud:SMK-IMP-01,nemotron-3-super:cloud:SMK-IMP-01 \
  -out /tmp/cloud-model-eval-stage1-v3b
```

If Scope B runs after Scope A, add `/tmp/cloud-model-eval-stage1-v3a/attempts-smoke.jsonl`
to `-history`. If Scope A runs after Scope B, add the v3b file instead. The
execution ceiling is cumulative, so running both in one invocation requires
combining the `-pairs` list (6 pairs) and a single `-out`.

Do not increase the D1 limits, retry a failed workload, substitute a model, or
change acceptance criteria. Ordinary model-quality failures and bounded
usage-unknown outcomes are evaluation outcomes; the campaign stops only on an
unbounded-usage stop, budget exhaustion, or a security/lifecycle violation.

## 8. Revised resource availability

### 8.1 Authorized ceilings and current consumption

| Field                   | Ceiling   | Corrected consumption | Remaining |
| ----------------------- | --------- | --------------------- | --------- |
| Execution attempts      | 27        | 21                    | 6         |
| Provider requests       | 275       | 154                   | 121       |
| Tokens (input + output) | 2,200,000 | 786,511               | 1,413,489 |
| Estimated cost          | $1.10     | $0.4438               | $0.6562   |
| Wall clock              | 5h 30m    | 7m 46.637s            | 5h 22m    |
| Concurrency             | N=1       | —                     | —         |

### 8.2 Scope A + Scope B (maximum reserved)

| Component             | Attempts | Requests | Tokens      | Cost        | Wall       |
| --------------------- | -------- | -------- | ----------- | ----------- | ---------- |
| `inkling-2-small` D1  | 1        | 24       | 190,000     | $0.0850     | 1,800 s    |
| `nemotron-3-super` D1 | 1        | 24       | 190,000     | $0.0263     | 1,800 s    |
| `nemotron-3-super` D3 | 1        | 3        | 70,000      | $0.0069     | 600 s      |
| `nemotron-3-super` D5 | 1        | 6        | 72,000      | $0.0081     | 720 s      |
| `gpt-oss` D3          | 1        | 3        | 70,000      | $0.0150     | 600 s      |
| `gpt-oss` D5          | 1        | 6        | 72,000      | $0.0162     | 720 s      |
| **Total**             | **6**    | **66**   | **664,000** | **$0.1575** | **1h 44m** |

Cumulative after both scopes: 27 attempts, 220 requests, 1,450,511 tokens,
$0.6013, 1h 51m 47s — inside every authorized ceiling. The attempt ceiling is
reached exactly; no further execution is possible without a new authorization.

### 8.3 What a uniform D1 rerun would need

| Field    | Required        | Authorized  |
| -------- | --------------- | ----------- |
| Attempts | 28 (21 + 7)     | 27          |
| Requests | 322 (154 + 168) | 275 ✓       |
| Tokens   | 2,116,511       | 2,200,000 ✓ |
| Cost     | $1.1282         | $1.10       |
| Wall     | ~4h 22m         | 5h 30m ✓    |

A uniform D1 rerun therefore **exceeds both the attempt and the cost ceilings**.
It needs a new operator decision; this remediation neither authorizes it nor
consumes the headroom.

## 9. Operator authorization requirements

Nothing in this document authorizes live inference. To resume, the operator
must:

1. **Merge this remediation** through the normal review and CI gates.
2. **Authorize Scope A and/or Scope B** under the existing cumulative ceilings
   (27 attempts / 275 requests / 2,200,000 tokens / $1.10 / 5h 30m / N=1). The
   packet text is in the authorization packet (§14).
3. **Re-confirm the runtime preconditions** before dispatch: exact model
   identifiers served by the endpoint, authenticated endpoint configuration,
   the frozen pricing basis, absence of a competing inference campaign, and
   fixture execution isolation.
4. **Decide whether a uniform D1 rerun is required** for comparable D1
   evidence. If yes, that is a new authorization with the ceilings in §8.3; it
   is not covered by this document.

Outstanding measurement limitations, unchanged by this remediation:

- Cached-input tokens are still unavailable; no cache discount is assumed and
  `cached_input_tokens` stays `null`.
- Cost is an estimate priced at the frozen list price; it is not provider
  invoicing.
- Reasoning tokens are assumed billed as output (operator confirmation
  outstanding).
- Pricing currency and off-peak treatment remain operator confirmations.

No production model assignment, `.env`, routing, decision adapter,
`adaptiveroute`, JEV, MAOP-005, Semantic Routing Stage 0, database schema, or
orchestration default was changed.
