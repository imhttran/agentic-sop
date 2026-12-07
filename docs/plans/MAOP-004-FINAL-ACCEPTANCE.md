# MAOP-004 — final acceptance matrix

Status: **final acceptance record for MAOP-004 (004A–004D).** Baseline:
`origin/main` `3a39c311` plus the MAOP-004D change under review.

Scope: the operator-approved stages 004A (primary-root read-only), 004B
(worker composition/workspaces), 004C (serial mutating worker, park-and-report),
and 004D (evidence integration). Decisions PA1–PA4, D2, D2b–D2e, D5, D7, D12,
C1–C4, S1, PS1, PS2 are recorded.

Classification: **VERIFIED** (implemented and tested), **PARTIAL**,
**BLOCKED**, or **NOT APPLICABLE** (explicitly outside the approved scope).

## A. Parent MAOP-004 acceptance criteria

| # | Criterion | Classification | Evidence |
| --- | --- | --- | --- |
| 1 | Two concurrent units never share a working directory, harness, undo registry, or write scope | **VERIFIED** | 004B `TestAgentFactoryBuildsDistinctWorkers`, `TestAnalysisWorkersUseDistinctWorkingDirectories`; per-worker agent + worktree + undo registry |
| 2 | A non-mutating unit runs under `RootReadOnly`; write/mutating shell refused | **VERIFIED** | 004A `TestPrimaryRootReadOnlyRefusesFileWrites`, `...RefusesMutatingCommands`, `...AllowsReads`; 004B binds analysis workers to `RootReadOnly`. The `agent.Plan` tool policy also excludes `run_command` |
| 3 | A panic in one worker yields a typed failure and siblings still report | **VERIFIED** | 004B `TestWorkerPanicIsIsolated`; 004C `TestMutatingWorkerPanicIsRecordedAndParked` |
| 4 | A mutating unit's evidence survives removal under a per-work-unit archive | **VERIFIED** | 004D `TestWorkUnitIdentityOverridesPlanAndPreventsCollision`, `TestLegacyPlanArchiveCompatibility`; analysis cleanup preserves/verifies before removal. Mutating workspaces are preserved (C4), which is stronger than removal-survival; an SOP-managed removal verifies the per-work-unit archive |
| 5 | Overlapping write scopes rejected before dispatch | **VERIFIED** | Existing `AdmitWriteOwnership` tests (single-writer default); the serial mutating driver has at most one worker in flight, so no second writer exists |
| 6 | A durable dispatch binding is required before mutating concurrency; mutating stays serial | **VERIFIED** | Serial driver unchanged; `resumeActiveTask` unchanged; 004C C3 durable retry protection (`TestParkedClaimBlocksRedispatchUntilApproved`). No durable dispatch binding or multi-active resume introduced |
| 7 | With the feature disabled, no worktree or second harness is created | **VERIFIED** | `TestMutatingWorktreesOptInAndDefault`; 004B text-only/no-workspace test; existing serial suites |

## B. PRD MAO-004 acceptance criteria

| # | Criterion | Classification | Evidence |
| --- | --- | --- | --- |
| B1 | Two concurrent workers cannot observe or undo each other's changes | **VERIFIED** | 004B distinct worktrees, harnesses, and undo registries; `TestAnalysisWorkersUseDistinctWorkingDirectories` |
| B2 | A write attempt or repository-mutating shell command under a read-only unit is refused | **VERIFIED** | 004A `TestPrimaryRootReadOnly*`; 004B read-only binding |
| B3 | A mutating unit runs in its own worktree; removal preserves `.agent-sdlc` evidence under a per-work-unit archive | **VERIFIED** | 004C `TestMutatingWorkerParksClaimWithoutCompleting` (own worktree); 004D per-work-unit identity + preserve/verify; workspaces preserved by design |
| B4 | Overlapping write scope rejected before dispatch, independent of order | **VERIFIED** | Existing ownership-admission tests; serial one-in-flight |
| B5 | With `N=1`, no second harness or worktree is created | **VERIFIED** | Default path unchanged; `mutating_worktrees` default false; existing serial tests |

## C. Prerequisite-stage test coverage

| Plan test | Classification | Implemented as |
| --- | --- | --- |
| `TestWorkersUseDistinctHarnesses` | **VERIFIED** | `TestAgentFactoryBuildsDistinctWorkers` |
| `TestReadOnlyProfileRefusesWrites` | **VERIFIED** | `TestPrimaryRootReadOnlyRefusesFileWrites` + composition test |
| `TestWorkerPanicIsIsolated` | **VERIFIED** | `TestWorkerPanicIsIsolated`, `TestMutatingWorkerPanicIsRecordedAndParked` |
| `TestCancellationLeavesTasksSelectable` | **VERIFIED** | `TestWorkerCancellationIsRecorded`, `TestDriveAnalysisWavesCancellationIsRecordedAndReadOnly` |
| `TestUnknownOutcomeIsRecorded` | **VERIFIED** | `TestAnalysisOutcomeUnknownIsNeverSuccess` |
| `TestNonIdempotentRetryRequiresReconciliation` | **VERIFIED** | C3 durable retry protection: `TestParkedClaimBlocksRedispatchUntilApproved` |
| `TestMutatingUnitsUseDistinctWorktrees` | **VERIFIED** | `TestMutatingWorkerParksClaimWithoutCompleting`; analysis distinct-worktree test |
| `TestWorktreeEvidencePerWorkUnit` | **VERIFIED** | `TestWorkUnitIdentityOverridesPlanAndPreventsCollision` |
| `TestEvidenceFailureDoesNotFailSucceededTask` | **VERIFIED** | `TestMutatingWorkerEvidenceFailureDoesNotChangeOutcome`, `TestAnalysisCleanupRecordsEvidenceFailureSeparately` |
| `TestOverlappingScopesRejectedBeforeDispatch` | **VERIFIED** | Existing ownership-admission tests |
| `TestMidBatchBudgetExhaustionRecordsOutcomes` | **VERIFIED** | Existing MAOP-002 budget tests |

## D. Explicitly deferred (NOT APPLICABLE to MAOP-004)

| Item | Classification | Justification |
| --- | --- | --- |
| Concurrent mutating execution | **NOT APPLICABLE** | D2 preserves serial mutating execution; the park-and-report mode is serial |
| Durable dispatch binding / multi-active resume | **NOT APPLICABLE** | Not needed while mutating is serial; explicitly deferred |
| Automatic patch application / merge / stale-base integration | **NOT APPLICABLE** | D5/MAO-008 remain deferred; park-and-report requires manual integration |
| Repository-wide worktree cleanup campaign | **NOT APPLICABLE** | 004D cleans only session-created synthetic workspaces/branches |
| Per-endpoint capacity controls | **NOT APPLICABLE** | D9 deferred |
| MAOP-005 benefit measurement | **NOT APPLICABLE** | Not authorized |

## E. Verdict

All mandatory acceptance criteria for MAOP-004, as scoped by the operator
(serial mutating execution with park-and-report; no automatic integration), are
**VERIFIED**. The deferred items in §D are explicit scope decisions, not unmet
criteria.

MAOP-004 may be recorded as complete for the approved scope. MAOP-005 and
MAO-008 remain unauthorized.
