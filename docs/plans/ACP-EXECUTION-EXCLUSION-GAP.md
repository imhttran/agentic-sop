# ACP cross-interface execution exclusion — resolved acceptance gap

Status: **RESOLVED (2026-12-08) — closed by issue #575.** The cross-entrypoint
execution-exclusion requirement is now met for CLI, MCP and ACP when
`execution.lease: required`. This document records the requirement, the gap that
existed, what now proves closure, and the limits that remain.

Resolved by: `internal/cli/prompt.go` (prompt acquires the lease),
`internal/cli/mcp_start_work.go` (a start consults the lease and waits a bounded
time for its child to confirm), `internal/cli/acp.go` (maps the resulting busy
outcome without a code-path change), and the deterministic regression suite in
`internal/cli/execution_lease_entrypoints_test.go` and
`internal/executionlease/perproject_test.go`.

Plan: [`PLAN-ACP-EXECUTION-LEASE-WIRING.md`](PLAN-ACP-EXECUTION-LEASE-WIRING.md)
(stages 2–16). Design:
[`PROPOSAL-SHARED-EXECUTION-EXCLUSION.md`](PROPOSAL-SHARED-EXECUTION-EXCLUSION.md) §6.

## Requirement

The plan requires that **one active execution per project** holds across every
interface:

> One active execution per project, including executions started through CLI or
> MCP. … Competing CLI/MCP/ACP starts obey the same lock.

## The gap that existed

Before issue #575, only **starts** were serialized (the `O_EXCL` start lock in
`startWork`). Two executions could still run at once on one project because
`sop prompt`, MCP `sop_start_work` and ACP `session/prompt` neither acquired nor
checked the execution lease, and `sop run` did not read the started-work records:

1. **CLI-first, ACP-second** — a `sop run` took the execution lease, but an
   ACP/MCP start did not consult it, so a second execution could begin.
2. **ACP-first, CLI-second** — an ACP-started `sop prompt` child held no lease,
   so a later `sop run` saw a free project and began a second execution.

The metadata lock could not close either gap: it is a plan-metadata and approval
lock, released before any execution, and it is not held for an execution's
lifetime.

## How it is closed

The execution lease (`internal/executionlease`, `.agent-sdlc/state.exec.lock`) is
the single authoritative exclusion, held for the lifetime of an execution. Every
entry point now participates:

| Interface                              | Acquires lease                                                                                              | Checks for a held lease                                                                                                 | Notes                                                                                                                                                                              |
| -------------------------------------- | ----------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `sop run` (single-task and graph mode) | when `execution.lease` is not `off`; under `advisory` a busy lease is logged to stderr and the run proceeds | n/a (it is the acquirer)                                                                                                | heartbeat refreshes every `HeartbeatEvery`; a lost heartbeat is reported and the run continues                                                                                     |
| `sop prompt`                           | when `execution.lease` is not `off`, before any run directory or metadata write                             | n/a (it is the acquirer)                                                                                                | acquires under the fixed ordering execution lease → metadata lock                                                                                                                  |
| MCP `sop_start_work`                   | no — the child process acquires                                                                             | yes, inside the start lock: `required` returns `busy` naming the holder; `advisory` records the contention and proceeds | after launch, `required` waits a bounded time (`workLeaseHandshakeAttempts × workLeaseHandshakeInterval`, ~2s) for the child's lease record and reports `lease_pending` on timeout |
| ACP `session/prompt`                   | no — the child process acquires (through the same `startWork` path)                                         | yes, via `startWork`; a lease-busy start maps to the existing `busy` outcome with no code-path change                   | the adapter never holds the lease itself                                                                                                                                           |
| `sop resume`                           | no                                                                                                          | reports a held lease; releases a stale one in every mode, never a live one                                              | crash/stale case: the lease is never stolen automatically                                                                                                                          |

The lease file is `.agent-sdlc/state.exec.lock`. An ACP/MCP **prompt** start now
sees a running `sop run`, and a `sop run` now sees an ACP/MCP-started child, because
the child holds the same lease.

### Ordering

Every execution path takes the execution lease **before** any metadata lock:
`prompt` loads configuration and acquires before writing a prompt run directory;
`runGraph` acquires after `ensureProjectInitialized` releases its own short-lived
metadata lock and before routing or scheduling; `startWork` consults the lease
inside the start lock and launches a child that acquires before its first
lifecycle act. `TestExecutionLeaseBeforeMetadataLockCannotDeadlock` stress-tests
the ordering.

### Start semantics under `required`

A governed start cannot use "launched" as proof of exclusion. Inside the start
lock it consults the lease and refuses a contended project. If the project is free
it launches the child, then polls a bounded number of times for the child's lease
record (matching `Owner.JobID` to the job id the parent assigned). If the record
has not appeared, the start returns `started` with `lease_pending: true` and a
message pointing at `sop_work_status`, rather than implying exclusion. A child that
loses a race after launch exits non-zero and its `BusyError` appears in the job log,
which `sop_work_status` and ACP progress surface.

### State and artifact protection

The lease prevents the failures a double execution caused:

- **Task rows** in `.agent-sdlc/state.db`: last-writer-wins `Save` can no longer be
  raced by two executions.
- **Run artifacts** in `.agent-sdlc/runs/<task-id>/`: one execution owns the task's
  run directory, so `runpkg.New` no longer erases another run's attempts.
- **Plan metadata**: a second `sop run` cannot archive the plan and clear tasks
  while the first is mid-task.
- **The working tree**: two agents no longer edit the same checkout concurrently.
- Not affected: commits (a run does not commit) and worktrees (`AddWorktree` has no
  caller in the run path).

## Baseline behavior before ACP

Status: **historical, not re-verified.** Before the ACP bridge existed, CLI
`sop run` and CLI `sop prompt` had the same properties. The ACP bridge's earlier
design held the project metadata lock across its state read and start, but only
until the child launched, so it did not exclude a running `sop run` either.

## Proposal section 6 test status

All tests are deterministic: no model, no network, no real subprocess. The agent,
launcher and child are fakes; the lease, start lock, job records, cancellation and
ACP bridge are production code.

| Test                               | Coverage                                                                                                                                                                                                                                                                                                                                                                                      |
| ---------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 CLI-first, ACP-second            | **`TestACPPromptRefusedWhileCLIRunHoldsLease`** (`internal/cli/execution_lease_entrypoints_test.go`): an ACP start under a held lease returns busy naming `run T-1`, starts no child and writes no job record; a second variant holds the lease through an in-process `sop run --task` and asserts the same refusal naming `run T001`                                                         |
| 2 ACP-first, CLI-second            | **`TestRunRefusesWhileACPLStartChildHoldsLease`** and **`TestRunGraphRefusesWhileChildHoldsLease`**: `sop run --task` and `sop run` (graph) refuse with the child holder `prompt (work-N)` named, run no agent, mutate no task row (`state.db` byte-identical) and write no run artifact                                                                                                      |
| 3 ACP vs MCP                       | **`TestACPPromptAndMCPStartCreateOneWorkItem`**: a concurrent ACP submission and MCP start create exactly one work item, and the launched child's lease record names it. The start-lock-only coverage (`internal/cli/start_exclusion_test.go`) is retained as a lower-layer guarantee                                                                                                         |
| 4 cancel/completion race           | **`TestCancelDuringLeaseReleaseYieldsOneResult`**: a cancel racing completion yields one terminal record (`cancelled` or `completed`), at most one `exit.json`, and one lease release                                                                                                                                                                                                         |
| 5 crash/stale lease                | **`TestRunResumeReleasesStaleExecutionLease`**, **`TestRunResumeLeavesLiveExecutionLease`** (`internal/cli/resume_lease_test.go`): unchanged, still passing                                                                                                                                                                                                                                   |
| 6 parent death                     | **`TestACPAdapterExitLeavesChildLeaseIntact`**: a client disconnect that cannot confirm stopping a detached child leaves the lease present and owned by the child, and a follow-up start is refused                                                                                                                                                                                           |
| 7 multi-project                    | **`TestExecutionLeaseIsPerProject`** (`internal/executionlease/perproject_test.go`): two projects execute independently; releasing one leaves the other held                                                                                                                                                                                                                                  |
| 8 ordering                         | **`TestExecutionLeaseBeforeMetadataLockCannotDeadlock`**: lease-then-metadata workers cannot deadlock against metadata-only workers; no lease is left behind                                                                                                                                                                                                                                  |
| 9 rollback (`off` changes nothing) | **`TestExecutionLeaseOffChangesNothing`**: across prompt, `run --task`, `run` (graph), `startWork` and an ACP submission, `off` proceeds, removes no pre-existing lease file and creates none when absent; unit-level `TestExecutionLeaseOffByDefault` remains                                                                                                                                |
| wiring (steps 2–4)                 | **`TestPromptHoldsExecutionLeaseForItsDuration`**, **`TestPromptRequiredRefusesWhenLeaseHeld`**, **`TestStartWorkReturnsBusyWhileLeaseHeld`**, **`TestStartWorkIgnoresLeaseUnderOff`**, **`TestACPMapsLeaseBusyToBusyOutcome`**, **`TestStartWorkWaitsForChildLeaseHandshake`**, **`TestStartWorkReportsLeasePendingOnHandshakeTimeout`**, **`TestLeaseBusyChildRecordedAsFailedWithHolder`** |

The wiring tests were shown to detect the original defect: run against the
pre-change production they fail (prompt ignored the lease; MCP/ACP starts did not
consult it; no `lease_pending` signal existed), and they pass against the
implementation.

## Remaining limits

- `execution.lease` defaults to `off`. The rollout in proposal §7 (advisory, then
  required per interface) has **not** been performed; the guarantee holds only when
  a project sets `required`.
- A clean client EOF runs ACP's disconnect reconciliation, which cancels the active
  job through the cancel seam. A child the seam can confirm stopping exits and
  releases its own lease; only a child the adapter **cannot** confirm stopping (a
  detached or unstoppable child) keeps the lease, which is the parent-death case
  tested here. A disconnect never fabricates a cancellation.
- Staleness across hosts is judged by the heartbeat. A live remote execution whose
  heartbeat stalls for `HeartbeatLimit` (5m) looks stale; `sop resume` may release
  it. NFS/shared-checkout projects are out of scope.
- A SIGKILLed child leaves an orphaned lease file; same-host staleness is detected
  by pid liveness and released by `sop resume`.

## Evidence to cite

- `internal/executionlease/lease.go` — `Acquire`, `Read`, `State.Stale`, `Release`.
- `internal/cli/execution_lease.go` — `executionLease` (off/advisory/required).
- `internal/cli/prompt.go` — prompt acquires and defers release.
- `internal/cli/mcp_start_work.go` — `startWork` lease consultation, `waitForChildLease`,
  `leaseOwnedByJob`.
- `internal/cli/acp.go` — `acpSubmission`; `acpStartWorkResult` maps `busy`.
- `internal/cli/run.go`, `internal/cli/drive.go` — run acquire sites and `Owner.JobID`.
- `internal/cli/resume.go` — report and release of a stale lease.
- `internal/cli/execution_lease_entrypoints_test.go`,
  `internal/executionlease/perproject_test.go`, `internal/cli/start_exclusion_test.go`.
