# Implementation readiness assessment

Status: **implemented, not executed live.** This assessment covers the
implementation authorized by the operator on 2026-12-08: fixtures, freeze,
harness, deterministic verification, and Stage 1 enforcement. No model request
was made, and Stage 1 remains unauthorized.

- Plan: [PLAN-CLOUD-MODEL-EVALUATION.md](../PLAN-CLOUD-MODEL-EVALUATION.md)
- Corpus: `evals/cloud-model/` at
  `4fe35160ae434760cc8cc1dbd24450f6a30c6bf2b90b04002d67af27e6045f09`
- Harness: `internal/cloudeval`
- Runner: `cmd/cloudmodeleval`

## 1. What is implemented

| Deliverable                   | Where                                            | State                    |
| ----------------------------- | ------------------------------------------------ | ------------------------ |
| Frozen fixtures               | `evals/cloud-model/fixtures/` (17)               | frozen                   |
| Workloads                     | `evals/cloud-model/workloads/` (29)              | frozen                   |
| References                    | `evals/cloud-model/reference/` (29)              | frozen                   |
| Pricing                       | `evals/cloud-model/pricing.json`                 | frozen                   |
| Freeze/verify                 | `internal/cloudeval/corpus.go`                   | verified                 |
| Deterministic materialization | pinned git metadata in `corpus.go`               | verified                 |
| Scoring                       | `internal/cloudeval/scoring.go`                  | unit-tested              |
| Budget enforcement            | `internal/cloudeval/budget.go` + `internal/perf` | unit-tested              |
| Read-only lane                | `internal/cloudeval/runner.go`                   | mock-tested              |
| Mutating lane                 | `Runner.runImplementation` + `ExecLifecycle`     | mock-tested              |
| Tool loop                     | `internal/cloudeval/tool.go`                     | mock-tested              |
| Reports                       | `internal/cloudeval/report.go`                   | tested                   |
| CLI                           | `cmd/cloudmodeleval/main.go`                     | tested (refusal, verify) |

The harness reuses `internal/agent` (provider), `internal/perf` (usage and
pre-dispatch request/token budget), `internal/evaltarget` (`RunChild` command
runner: confined directory and process-group cancellation), and
`internal/expharness` conventions. It adds no second provider client and no
second budget system, and it uses no raw `exec.CommandContext`.

`internal/deceleval/dae` (merged in PR #679) is DAE-001-specific: its budget is
coupled to the DAE authorization file and historical consumption. It is not
reused here. The shared boundary is `internal/perf` — `CheckRequestBudget`,
`CheckTokenBudget`, and `WithUsage`. `cloudeval.Enforcer` adds only the stage
execution count and the estimated-cost reservation; it does not add a second
request counter, token counter, or environment variable.

## 2. Corpus

- 17 fixtures across Go, Rust, Java, and Python; 29 workloads: 3 smoke, 14
  screening, 12 held-out.
- Positive controls, negative controls, ambiguous requests, and required
  abstention are present.
- `hidden/` is in the freeze but excluded from the model-visible worktree and
  from the prompt snapshot.
- Held-out workloads are sealed from smoke and screening by
  `Corpus.WorkloadsForStage`.
- Repository identity is a deterministic commit id recorded in `manifest.json`
  and re-verified at materialization.

## 3. Deterministic verification evidence

Run from the implementation worktree:

```bash
go run ./cmd/cloudmodeleval -verify
go test ./internal/cloudeval/ ./cmd/cloudmodeleval/
go test -race ./internal/cloudeval/
go vet ./internal/cloudeval ./cmd/cloudmodeleval
```

Verified behaviors (tests in `internal/cloudeval` and `cmd/cloudmodeleval`):

| Requirement                                   | Test                                                                                                                                                                                                        |
| --------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Corpus integrity and frozen hashes            | `TestCorpusIsFrozen`, `TestCorpusTamperIsDetected`                                                                                                                                                          |
| Repository identity determinism               | `TestMaterializeIsDeterministic`, `TestVerifyMaterialization`                                                                                                                                               |
| Held-out sealing                              | `TestHeldoutIsSealed`                                                                                                                                                                                       |
| Pricing by exact id                           | `TestPricingCost`                                                                                                                                                                                           |
| Request budget pre-dispatch                   | `TestProviderRequestBudgetIsPreDispatch`, `TestReserveIsPreDispatchAndCumulative`                                                                                                                           |
| Cumulative requests incl. retries/tool calls  | `TestRetriesAndToolCallsCountAgainstRequests`                                                                                                                                                               |
| Estimated cost pre-dispatch                   | `TestCostIsEstimatedPreDispatch`                                                                                                                                                                            |
| Token and cost accounting                     | `TestProviderUsageAndCost`                                                                                                                                                                                  |
| Acceptance scoring                            | `TestReviewAcceptsExactFindings`, `TestFactsRequireResolvingCitations`, `TestInstructionAbstention`, `TestToolRequiresToolsAndAnswer`, `TestPlanRequiresAcceptancePerTask`, `TestAssessmentUsesFrozenLabel` |
| False positives and traps                     | `TestReviewRejectsFalsePositive`, `TestReviewRejectsTrapFindings`                                                                                                                                           |
| Negative control / no self-judging            | `TestAssessmentNegativeControl`, `TestAssessmentUsesFrozenLabel`                                                                                                                                            |
| Failure and cancellation                      | `TestRunnerErrorStatus`, `TestRunnerTimeout`                                                                                                                                                                |
| Budget exhaustion stops the stage             | `TestRunnerBudgetStopsStage`                                                                                                                                                                                |
| Evidence preservation                         | `TestRunnerReadOnlyAccept` (reads `attempts-screening.jsonl`)                                                                                                                                               |
| Report generation and Pareto                  | `TestReportWritesPareto`, `TestReportUnmeasuredCostIsNotZero`                                                                                                                                               |
| Model pinning                                 | `TestAgentGeneratorPinsModel`, `TestRunnerReadOnlyAccept`                                                                                                                                                   |
| Process-group binding on commands             | `TestCommandContextBindsProcessGroup` (archtest)                                                                                                                                                            |
| Stage execution refused without authorization | `TestStageRefusedWithoutAuthorization`                                                                                                                                                                      |

All tests pass, including `-race`.

## 4. Budget enforcement matrix

| Field              | Class                    | Owner                              | Notes                                                                          |
| ------------------ | ------------------------ | ---------------------------------- | ------------------------------------------------------------------------------ |
| executions         | enforceable pre-dispatch | `cloudeval.Enforcer`               | one reservation per execution                                                  |
| requests           | enforceable pre-dispatch | `internal/perf.CheckRequestBudget` | atomic run-root reservation; counts retries and tool turns                     |
| tokens             | enforceable pre-dispatch | `internal/perf.CheckTokenBudget`   | checks before each request; one-request overshoot is bounded by the output cap |
| cost               | estimated pre-dispatch   | `cloudeval.Enforcer`               | reserves max input/output at list price, reconciles actual after               |
| wall clock         | deadline + retrospective | `context.WithTimeout` / Enforcer   | 10 s grace for process-group teardown                                          |
| actual tokens/cost | retrospective            | `internal/perf` + pricing          | unavailable is `null`, never zero                                              |

Stage 1 envelope: 21 executions, 150 requests, 2.4M tokens, $1.20, 6 hours. The
per-stage caps include the 25% operational margin from the authorization packet.

## 5. Stage 1 readiness checklist

- [x] Corpus frozen and verified.
- [x] Deterministic fixture materialization.
- [x] Seven approved model ids preserved exactly.
- [x] No silent substitution: unknown ids have no price row and are reported.
- [x] Request/token pre-dispatch enforcement wired through `perf`.
- [x] Estimated cost reservation.
- [x] Mock-provider end-to-end path.
- [x] Structured-output parsing and schema-invalid handling.
- [x] Tool loop with audit and malformed-call recovery.
- [x] Cancellation and timeout statuses.
- [x] Evidence JSONL and stage report.
- [x] Stage execution refuses without `-allow-live` and
      `SOP_CLOUD_EVAL_AUTHORIZED=1`.
- [ ] Operator signature for Stage 1 (required before execution).
- [ ] Live authenticated cloud inference (unverified by design).
- [ ] Pricing confirmation (currency, reasoning tokens, off-peak).

## 6. Remaining blockers and unverified items

1. **Stage 1 authorization.** Required; the CLI refuses without it.
2. **Live inference.** No cloud model request has been made. Endpoint
   advertisement is verified; authenticated load, rate limits, and remote
   capacity are not.
3. **Lane A live adapter.** `ExecLifecycle` shells `sop prompt --capability implement`
   with a pinned model, a deterministic validation policy derived from the frozen
   fixture, and the workload's pre-dispatch request/token budget. It is qualified
   end to end against the real child binary and a deterministic mock provider
   (`TestLaneA*` in `internal/cloudeval`), including plan, mutation, required
   validation, review, usage attribution, evidence preservation, and abnormal
   termination. Live behaviour (cloud latency, provider transients) remains
   unmeasured. See
   [STAGE1-LANEA-REMEDIATION.md](STAGE1-LANEA-REMEDIATION.md).
4. **Cached-input tokens.** Still not parsed; `cached_input_tokens=null` and no
   cache discount is applied.
5. **Pricing assumptions.** Currency, reasoning-token billing, rounding, and
   off-peak schedule remain operator confirmations.
6. **Provider concurrency.** Stage 1 runs concurrency 1; latency under
   concurrency is out of scope.

## 7. Security and governance

- No production model assignment, `.env`, routing, JEV, adaptive routing,
  Semantic Routing Stage 0, MAOP-005, schema, orchestration default, or
  CLEF/Pplx decision-adapter configuration was changed.
- Mutating workloads run in disposable fixture repositories; `hidden/` is never
  materialized.
- The CLI's live path is unreachable without explicit authorization.
- Fixture materialization ignores build artifacts when computing the diff, while
  still recording every source change.
