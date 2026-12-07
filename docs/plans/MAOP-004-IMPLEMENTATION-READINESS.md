# MAOP-004 — Implementation readiness assessment

Status: **read-only assessment; MAOP-004 implementation unauthorized.** This
document prepares the stage only. It changes no production code, routing, JEV,
adaptive routing, or Semantic Routing Stage 0, and it removes no worktree or
lifecycle evidence.

Baseline: `origin/main` `514e5fad`, 2026-12-07.

Sources:

- Requirements: [`docs/requirements/PRD-MULTI-AGENT-ORCHESTRATION.md`](../requirements/PRD-MULTI-AGENT-ORCHESTRATION.md) (MAO-004, MAO-006, MAO-007).
- Plan: [`docs/plans/PLAN-MULTI-AGENT-ORCHESTRATION.md`](PLAN-MULTI-AGENT-ORCHESTRATION.md) § MAOP-004.
- Architecture: [`docs/architecture/multi-agent-orchestration.md`](../architecture/multi-agent-orchestration.md) §4, §5, §6, §7, §8.
- Execution spec: [`docs/specs/EXECUTION.md`](../specs/EXECUTION.md) §8.
- Authorization records: [`MAOP-001`](MAOP-001-OPERATOR-AUTHORIZATION-RECORD.md), [`MAOP-002`](MAOP-002-OPERATOR-AUTHORIZATION-RECORD.md), [`MAOP-003`](MAOP-003-OPERATOR-AUTHORIZATION-RECORD.md).
- Merged source inspected at `514e5fad`.

## 1. Post-merge state

| Item | State |
| --- | --- |
| PR #652 (MAOP-003 implementation) | **MERGED** as `f1aa71be` |
| PR #653 (MAOP-003 Codex P2 fix) | **MERGED** as `514e5fad` |
| Both merges contained in `main` | **Yes** (`f1aa71be` and `514e5fad` are ancestors; fix `f5d2dc63` is an ancestor) |
| Post-merge CI on `514e5fad` | **19 / 19 check runs succeeded** (the previously pending race-detector shards completed green) |
| Primary checkout | Fast-forwarded `b4b0c5f7` → `514e5fad` with `--ff-only` |
| User-owned changes | **Preserved**: modified `docs/plans/PLAN-ACP-EXECUTION-LEASE-WIRING.md`; untracked `docs/plans/PLAN-SEMANTIC-ROUTING-STAGE-0.md` |
| Worktrees | Preserved; a new `maop-004-readiness` worktree is added for this docs PR; none removed |

MAOP-003 is now fully post-merge verified: all required checks passed.

## 2. Foundation verification (MAOP-001 → MAOP-003)

Verified at `514e5fad`:

| Foundation element | Evidence | State |
| --- | --- | --- |
| Execution lease on the opt-in path | `internal/executionlease`; `internal/cli/orchestrate.go` (`KindOrchestrate`); `internal/cli/drive.go` (`N>1` requires `required`) | Present |
| Per-call usage accounting + budget refusal | `internal/perf`; `internal/cli/orchestrate.go` | Present |
| Durable run + trace + truncation + redaction | `internal/run`, `internal/runtrace`; `redact.ModelInput` | Present |
| Attempt attribution | SQLite `schemaVersion = 8`; `domain.Attempt`; `Store.AppendAttempt` | Present |
| Shared eligibility + read-only `NextBatch` | `internal/domain/selection.go`; `internal/scheduler` | Present |
| Wave-barrier analysis execution | `internal/cli/analysis_waves.go`; `sop run --parallel-units N` | Present |
| Read-only operator visibility | `internal/cli/workflow_view.go`; `sop status --detailed`; `sop report` | Present |
| Single lifecycle authority | `internal/domain`; coordinator holds no transition handle | Present |

## 3. Current capability inventory (MAOP-004 scope)

| Capability | Status | Merged source | Gap for MAOP-004 |
| --- | --- | --- | --- |
| Provider-neutral worker contract | EXISTS | `internal/orchestration/assignment.go` (`WorkAssignment`, `WorkResult`); `worker_adapter.go` | None |
| Per-worker agent/harness | **MISSING** | `Coordinator.agent` is one shared `agent.Agent`; `workerFor` wraps the same agent; `analysis_waves.go` builds one `analysisResponseAdapter` per wave | Shared harness across concurrent workers |
| Worker factory seam | **MISSING** | No `WorkerFactory`; `NewCoordinator(a)` only | Need `New(ctx, unit) (agent.Agent, error)` |
| `RootReadOnly` enforcement | EXISTS, **unwired here** | `internal/toolharness/harness.go` (`RootReadOnly`), `readonly_command_test.go` | `d.newAgent(harness, provider, model, class)` has no mode/root parameter |
| Worktree creation/cleanup | EXISTS, **unwired here** | `internal/parallel/parallel.go` (`GitWorkspaces`, `Create`, `Remove`, safe task-id path) | No production caller on the orchestration path |
| Evidence-preserving removal | EXISTS | `parallel.GitWorkspaces.Remove` → Git adapter refuses without archive; `internal/worktreeevidence` | Not propagated to orchestration outcomes |
| Per-work-unit archive identity | **MISSING** | `worktreeevidence.archiveIdentity` uses `plan.meta.json` `plan_id` (per-plan) | Need per-work-unit identity with legacy read |
| Panic recovery | **MISSING** | No `recover()` in `internal/orchestration`, `internal/parallel`, or `analysis_waves.go` | A worker panic crashes the process |
| Cancellation | EXISTS | `ctx.Err()` checks; `runOne` maps cancelled; `analysisOutcome` records `cancelled`/`budget_exhausted`/`unknown` | No per-worker in-flight set (wave barrier bounds it) |
| Execution lease | EXISTS | `internal/executionlease`; `KindOrchestrate`; `N>1` requires `required` | None |
| Attempt attribution incl. `worktree` | EXISTS | Schema 8 columns (`worktree`, `evidence`, timings, …) | None; no new migration required |
| Write-ownership admission | EXISTS | `AdmitWriteOwnership`; default `OwnershipSingleWriter` | Mutating dispatch not yet wired |
| Sandbox isolation (LLM06) | EXISTS (mandatory) | `internal/toolharness/isolation.go`; default-on sandbox | Must remain mandatory; not replaced by worktrees |
| Single-writer store | EXISTS | `internal/store` single writer; wave barrier (D12) | Preserve; no second writer |
| Single-active-task resume | EXISTS | `resumeActiveTask` in `internal/cli/drive.go` | Multi-active resume deferred (out of scope) |
| Claim-only integration | EXISTS | `internal/orchestration/integrate.go` | No patch application (deferred) |

## 4. Existing abstractions to reuse

- `agent.Agent` / `agent.Capability` — execution boundary; capability is a label, not enforcement.
- `internal/orchestration.Coordinator`, `WorkerAdapter`, `WorkAssignment`/`WorkResult` — assignment contract and typed outcomes. MAOP-004 extends the coordinator with a worker factory; it does not add a second executor.
- `internal/toolharness` — `RootReadOnly`, authorized roots, undo registry, audit, sandbox. The per-worker harness must be a distinct instance.
- `internal/parallel.GitWorkspaces` — per-task Git worktree with safe task-id paths and evidence-preserving removal.
- `internal/worktreeevidence` — preserves and verifies `.agent-sdlc` evidence before SOP-managed removal; archive layout and matching.
- `internal/executionlease` — outer exclusion boundary.
- `internal/perf` — per-call usage accounting and budget refusal.
- `internal/recovery` (`Decide`) and `internal/resume` — failure/recovery policy.
- `internal/store` schema 8 + `AppendAttempt` — durable attempt attribution; no new table or migration is needed for serial mutating units.
- `internal/domain` — sole lifecycle authority.

## 5. Remaining implementation gaps

1. **Shared harness (G1).** `Coordinator.agent` is one `agent.Agent`; concurrent analysis workers share it. The harness is documented as unsafe for concurrent calls. MAOP-004 needs a per-worker factory and a nil factory → explicit `FailureNoAgent`.
2. **No read-only profile (G2).** The orchestration path never selects `RootReadOnly`; `newAgent` receives no root/mode. Analysis units must run under `RootReadOnly`, and a write attempt or mutating shell command must be refused.
3. **Worktrees unwired (G3).** `internal/parallel.GitWorkspaces` has no production caller. Mutating units must get their own worktree and authorized root; non-mutating units that run build/test also get a worktree.
4. **No panic recovery (G4).** Nothing recovers a worker panic; siblings and the process are at risk.
5. **Per-plan archive identity (G5).** `worktreeevidence` archives under the plan id. Consecutive worktree removals for one plan can fail the archive match; MAOP-004 needs per-work-unit identity while keeping legacy per-plan archives readable.
6. **Mutating dispatch absent (G6).** The current path is analysis-only. MAOP-004 introduces a mutating unit execution path (serial) with declared write scope; it does not enable concurrent mutating execution.
7. **Evidence-failure propagation (G7).** `parallel` propagates evidence-preservation errors, but the orchestration outcome model does not yet surface them as a separate, non-fatal condition.

### Stale assumptions to correct

- The plan's MAOP-004 file list names `internal/cli/drive.go [Modify]` as the main seam. After MAOP-002, analysis concurrency lives in `internal/cli/analysis_waves.go` and `internal/orchestration/{coordinator,orchestrate}.go`. MAOP-004 must touch those, not only `drive.go`.
- The architecture's §6 table describes the target; it is not yet as-built. The as-built path is a single shared harness with no worktree, no read-only profile, and no panic recovery.
- No store migration is required for MAOP-004: schema 8 already carries `worktree`, `evidence`, timings, and attribution. Do **not** add a migration; re-check `schemaVersion` immediately before any future migration-bearing stage.

## 6. Security boundary and threat assessment

Threats and the existing control that must remain:

| Threat | Control (existing) | MAOP-004 requirement |
| --- | --- | --- |
| Cross-worker file visibility / undo corruption | One harness per worker; `toolharness` undo registry | Provide a distinct harness and root per worker |
| Write-scope escape from a non-mutating unit | `RootReadOnly`; shell mutation refusal; authorized roots | Enforce on the orchestration path |
| Working-directory collision between mutating units | `parallel.GitWorkspaces`; safe task-id paths | Wire worktrees; keep mutating units serial |
| Path traversal / symlink escape | `files.go` resolved-path checks; `outside()` in evidence | Preserve; reuse, do not reimplement |
| Secret exfiltration via provider/model/locality or text | `redact.ModelInput`; trace sanitizers | Keep the single redaction chokepoint |
| Untrusted worker output altering scheduling | Admission before dispatch (`ValidateAssignment`, `AdmitWriteOwnership`) | Keep admission deterministic and pre-dispatch |
| Sandbox bypass (network, host FS, sockets) | `toolharness/isolation.go`; default-on sandbox (LLM06) | Mandatory; worktree isolation does not replace it |
| Evidence loss on cleanup | `worktreeevidence` verify/preserve; adapter refusal | Per-work-unit identity; never convert success to failure |
| Lifecycle escalation by a worker | Coordinator has no transition/approval/commit handle; `domain` is sole authority | Preserve; workers return claims only |
| Duplicate writer to SQLite | Single-writer store; wave barrier | Preserve; no second writer |

**Key boundary statement.** Worktree isolation separates working directories and
Git state. It does **not** restrict process, filesystem, or network access.
Therefore:

- A non-mutating unit runs under `RootReadOnly`.
- A mutating unit runs in a dedicated worktree with a declared write scope.
- Existing process/filesystem sandboxing (LLM06) remains mandatory wherever it
  applies today; worktree isolation is defense-in-depth, not a substitute.
- Residual LLM06 exposure (host-to-sandbox sockets, hardlinks, parent environment)
  is documented in `docs/reports/owasp-llm/coverage-statement.md` and is not
  widened by MAOP-004.

## 7. Worker execution and evidence lifecycle

```text
selected (NextBatch, read-only)
  → admitted (ValidateAssignment; AdmitWriteOwnership; orchestration budget)
  → workspace provisioned
       non-mutating: shared root under RootReadOnly
       non-mutating with build/test: own worktree
       mutating: own worktree + declared write scope (serial)
  → worker runs with its own agent/harness
  → outcome: succeeded | failed | cancelled | unknown
  → attempt appended (AppendAttempt: attribution, worktree, outcome, timings, evidence)
  → claim only (no lifecycle transition)
  → integration (claim-only; no patch application)
  → verification (harness decides; domain remains authority)
  → cleanup (evidence-preserving removal; archive per work unit)
```

Persisted evidence for one run:

- `.agent-sdlc/runs/<workflow-or-task>/` — `state.json`, `trace.json` (existing
  `run`/`runtrace`).
- `task_attempts` rows — attribution, outcome, failure code, timings, evidence
  references (schema 8, existing).
- `.agent-sdlc/archive/worktree-evidence/<identity>/` — preserved worktree
  evidence; MAOP-004 adds a per-work-unit identity and keeps legacy per-plan
  archives readable.

Nothing in this lifecycle grants a worker lifecycle authority; the domain
transition mechanism remains the only way a task status changes.

## 8. Failure and recovery semantics

| Condition | Required behavior |
| --- | --- |
| Panic in a worker | Recover, record a typed `FailurePanic`, preserve sibling outcomes, do not kill the process |
| Cancellation | Stop new selection, cancel in-flight contexts, record every started unit, leave state resumable; a cancelled analysis unit leaves its task selectable |
| Mid-batch budget exhaustion | Stop new selection, record every started unit (including `unknown`), leave state resumable |
| Unknown outcome | Record it; never success; if a status must change, map to `BLOCKED` with a recoverable `BlockedReason`; no new status |
| Evidence-preservation failure | Report separately; never convert a succeeded task into a failed one; escalate |
| Non-idempotent side effect retry | Refuse or escalate to a human; no blind retry |
| Recovery policy | Reuse `internal/recovery.Decide` and `internal/resume`; no second policy |

## 9. Focused acceptance criteria

MAOP-004 is complete when, with orchestration opt-in and the lease enforced:

- Two concurrent workers never share a working directory, harness, undo registry,
  or write scope (`TestWorkersUseDistinctHarnesses`,
  `TestMutatingUnitsUseDistinctWorktrees`).
- A non-mutating unit runs under `RootReadOnly`; a write attempt or a
  repository-mutating shell command is refused (`TestReadOnlyProfileRefusesWrites`).
- A panic in one worker yields a typed failure and siblings still report
  (`TestWorkerPanicIsIsolated`).
- Cancellation leaves every started analysis unit recorded and the task
  selectable (`TestCancellationLeavesTasksSelectable`).
- An unknown outcome is recorded and is never success
  (`TestUnknownOutcomeIsRecorded`,
  `TestNonIdempotentRetryRequiresReconciliation`).
- A mutating unit's evidence survives worktree removal under a per-work-unit
  archive (`TestWorktreeEvidencePerWorkUnit`).
- An evidence-preservation failure does not fail a succeeded task
  (`TestEvidenceFailureDoesNotFailSucceededTask`).
- Overlapping write scopes are rejected before dispatch
  (`TestOverlappingScopesRejectedBeforeDispatch`).
- Mid-batch budget exhaustion records every started unit
  (`TestMidBatchBudgetExhaustionRecordsOutcomes`).
- With `N=1`, no second harness or worktree is created.
- With orchestration disabled, no orchestration, worktree, or lease code runs.

## 10. Required operator decisions

| ID | Decision | Recommended value |
| --- | --- | --- |
| D2 | First concurrency scope | Preserve **serial mutating execution**; MAOP-004 isolates each mutating unit in its own worktree/harness but runs mutating units one at a time; concurrency remains non-mutating analysis only |
| D7 | Evidence archive identity | Per-work-unit archive identity, with legacy per-plan archives still readable |
| D2a | Analysis worker profile | Analysis workers run under enforced `RootReadOnly` |
| D2b | Mutating worker workspace | Mutating workers use dedicated isolated worktrees with a declared write scope |
| D2c | Isolation complement | Existing process/filesystem sandboxing (LLM06) remains mandatory; worktree isolation does not replace it |
| D2d | Lifecycle authority | Workers cannot independently advance lifecycle state |
| D2e | Evidence on abnormal end | Preserve evidence and worktrees on cancellation, panic, failure, or unknown outcomes |
| D5 | Patch integration | Claim-only; no automatic patch application, merge, publication, or concurrent mutating execution |
| D12 | Refill model | Preserve the wave barrier; no multi-active resume |
| D6 | Adoption | Preserve default-off orchestration |

D2 and D7 are MAOP-004 gates. The remaining items confirm boundaries already
implied by the PRD; they are recorded so the operator can authorize the stage
unambiguously. See the
[decision packet](MAOP-004-OPERATOR-DECISION-PACKET.md) for rationale.

## 11. EXECUTION.md §8 reconciliation with D2

`docs/specs/EXECUTION.md` §8 currently says concurrent **mutating implementation**
units must each run in their own worktree. That sentence describes the target for
future concurrency; it is not yet active. With D2 preserved as **serial mutating
execution**, the required amendment is:

> Mutating implementation units are isolated in dedicated Git worktrees with a
> declared write scope, but they execute **serially** (one in flight) until a
> durable dispatch binding and multi-active resume are authorized. Concurrency
> remains non-mutating analysis only. Non-mutating units run under the read-only
> profile; a non-mutating unit that must run build/test commands gets its own
> worktree. Worktree isolation does not replace process/filesystem sandboxing.

This is a **specification text amendment only**; it changes no runtime behavior
and requires explicit operator approval. No other specification change is
required.

## 12. Explicit out-of-scope

- Concurrent mutating execution; multi-active resume; durable dispatch binding.
- Patch application, stale-base detection, automatic merge or publication.
- A second scheduler, lifecycle authority, database writer, or orchestration
  framework.
- A new SQLite migration (schema 8 suffices for serial mutating units).
- Router, `adaptiveroute`, JEV, or Semantic Routing Stage 0 changes.
- MAOP-005 implementation.
- Default-on orchestration.

## 13. Readiness conclusion

The foundation is present and reusable: assignment contracts, typed outcomes,
`RootReadOnly`, `parallel.GitWorkspaces`, `worktreeevidence`, the execution lease,
usage accounting, attempt attribution, and the domain authority boundary. The
gaps are additive and localized: a per-worker factory, read-only/worktree
provisioning on the orchestration path, panic recovery, per-work-unit archive
identity, and evidence-failure propagation.

**MAOP-004 can proceed only after D2 and D7 are recorded and the §8 amendment is
approved, followed by a separate implementation authorization.** No implementation
has begun.
