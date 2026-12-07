# MAOP-004C — serial mutating worker / park-and-report boundary review

Status: **implementation review for MAOP-004C only (park-and-report scope
extension).** Baseline: `origin/main` `64848d13`, 2026-12-07.

Decisions: C1 (opt-in), C2 (parked outcome), C3 (retry protection), C4
(workspace preservation), plus the 004C implementation authorization.

## 1. Change summary

- `orchestration.mutating_worktrees` (bool, **default false**). Enabling
  orchestration alone does not enable it; the default serial path is unchanged.
- `internal/cli/mutating_worker.go` implements `internal/parallel.Executor`:
  one mutating task runs in a dedicated worktree with a per-worker agent bound to
  that worktree (MAOP-004B composition), runs worker-local validation there, and
  returns a typed `workerClaim`. It performs no lifecycle transition.
- The driver (`runScheduledTask`) runs the worker when the opt-in is on and the
  task has no resolved park, records the claim as a schema-8 attempt, preserves
  the workspace, and parks at the existing `WAITING_FOR_HUMAN` boundary with a
  PENDING approval request.
- An approved park runs the **ordinary** lifecycle instead of the worker, so the
  integrated repository state is verified before any completion.

## 2. Lifecycle behavior

| Step | Behavior |
| --- | --- |
| Opt-in | `orchestration.enabled: true` **and** `orchestration.mutating_worktrees: true` |
| Execution | One mutating task in one dedicated worktree; no primary-checkout mutation |
| Claim | `workerClaim` (outcome, failure code, changed files, validation) recorded on `task_attempts` |
| Outcome | Run parked at `WAITING_FOR_HUMAN`; task remains non-terminal; no completion transition |
| Task status | Unchanged (typically `READY`); no false `LOCAL_DONE` |
| Dependants | Remain blocked because the parked task is not satisfied |
| Retry | The persisted PENDING approval blocks redispatch, including after restart |
| Operator approve | Records the decision; the next run takes the ordinary lifecycle and verifies the integrated state |
| Operator decline | Blocked; the worktree and evidence are preserved |
| Workspace | Never removed automatically in this stage (004D owns archive identity) |

## 3. Verified security controls

| Control | Mechanism | Evidence |
| --- | --- | --- |
| Dedicated worker/workspace | One worker per task in a synthetic, unique worktree | `TestMutatingWorkerParksClaimWithoutCompleting` |
| Explicit root binding | `newWorkerAgent(..., worktree, projectDir, RootReadWrite)` | `mutatingWorkerExecutor.Execute`; 004B composition |
| No primary-checkout mutation | The worker agent's root is the worktree; the command provider is bound with `CommandAgent.WithDir` | `TestCommandAgentRunsInConfiguredDir` |
| Pre-mutation gates preserved | Task triage runs before the branch; the pre-execution JEV and security-readiness gates run before dispatch | `runWorkerPreMutationGates`; triage placement |
| Required evidence preserved | The already-verified retrieval evidence is rendered through the protected prompt context path (untrusted delimiters and trust-boundary notice) | `TestWorkerEvidenceInputPreservesUntrustedFraming` |
| Claim is not completion | Driver records a claim; never calls `completeTask` on the park path | `TestMutatingWorkerParksClaimWithoutCompleting` |
| No dependent advancement | Park returns `exitApprovalBlocked`; task not satisfied | `TestParkedTaskDoesNotSatisfyDependants` |
| Durable retry protection | PENDING approval persists; `approvalExecutionGate` blocks | `TestParkedClaimBlocksRedispatchUntilApproved` |
| Workspace preservation | No removal call on any outcome | failure/panic/workspace-error tests |
| Panic isolation | `executeWorkerClaimed` recovers into a typed `panic` claim | `TestMutatingWorkerPanicIsRecordedAndParked` |
| Attempt attribution | Schema 8 `worktree`, `evidence`, outcome, failure, timings | park test asserts the attempt |
| Sandbox | The worker runs through the existing tool harness; LLM06 isolation unchanged | existing isolation suites |
| Visibility | `sop status --detailed` renders the worker attempt and workspace | `TestStatusRendersMutatingWorkerAttempt` |
| Default-off | Opt-in test; default path untouched | `TestMutatingWorktreesOptInAndDefault`; existing suites |

**Single mutating worker.** The driver is single-threaded per task and returns at
the park, so at most one mutating worker is ever in flight. No second
orchestration writer or scheduler is introduced. The coordinator's
`AdmitWriteOwnership` policy is an assignment-set check used by the orchestration
path; the serial driver's one-task-in-flight property is the equivalent (and
stronger) single-writer guarantee. No second writer exists in this path.

## 4. Operator disposition and recovery

- `sop approve <task>` records APPROVED via the existing approval service and
  does **not** complete the task. The next `sop run` takes the ordinary lifecycle,
  which verifies the integrated repository and can still fail or block.
- `sop decline <task>` records DECLINED; the task does not execute and the
  worktree is preserved.
- Approval alone never establishes `LOCAL_DONE`.
- Reusing the existing approval/human-boundary mechanism means no new lifecycle
  status, no migration, and no durable dispatch architecture.

## 5. Residual risks (explicit)

1. **Preview mode.** With the opt-in on, every mutating lifecycle task parks
   rather than completing; the operator must integrate manually and approve. This
   is intentional for this stage.
2. **No automatic integration.** Patch application/merge/stale-base remains
   deferred (D5). If the operator approves without integrating, the ordinary
   lifecycle fails or blocks (no false completion).
3. **Synthetic branches accumulate.** Worktrees (and their branches) are preserved
   and not cleaned up in this stage; per-work-unit archive identity and removal are
   MAOP-004D.
4. **Worker-local validation is a claim signal.** The authoritative verification
   runs against the integrated repository after approval.
5. **The worktree is read-write by design.** The worker must implement; the
   isolation boundary is the worktree plus the mandatory sandbox, not a read-only
   mount. The primary checkout is not the worker root. The command provider is
   bound to the worktree with `cmd.Dir`; a provider that cannot be bound must not
   be used for mutating work.

## 5a. Security baseline maintenance

Adding `CommandAgent.WithDir` and its `dir` field shifted the pre-existing,
already-baselined `dangerous-exec-command` finding in
`internal/agent/command.go`. The finding is unchanged; only its Semgrep
fingerprint moved. The live baseline entry's `fingerprint` and the governance
test's D4 approved-set and Group C digests were updated to the same reviewed
entry (same path, rule, reason, owner, expiry). No finding was added,
suppressed, or reclassified, and the gate was not weakened.

## 6. Verification evidence

- `go build ./...`, `go vet ./...` clean.
- `go test ./...` green.
- Focused tests: opt-in/default, park without completion, retry protection and
  approval resolution, failure/panic/workspace-error preservation, worker attempt
  visibility, dependent blocking.

## 7. Conclusion

MAOP-004C (park-and-report) runs one mutating worker at a time in a dedicated
worktree, records a claim, preserves the workspace, and parks at the existing
human boundary. It never falsely advances lifecycle state, never redispaches
unresolved work, and never integrates automatically. MAOP-004D remains
unauthorized.
