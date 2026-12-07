# MAOP-004C — architectural conflict report

Status: **BLOCKED at the operator-authorized stop condition.** No production
code has been changed. No worktree, evidence, or lifecycle artifact has been
removed.

Baseline: `origin/main` `6f928559`, 2026-12-07. Worktree:
`.agent-sdlc/worktrees/maop-004c-impl` (branch `maop-004c-implementation`).

## 1. Authorization recorded

PA3, D2, D2b–D2e, D5, D12, PS1, PS2 were confirmed, and a separate MAOP-004C
implementation authorization was recorded through the existing SOP decision
mechanism (`operator:maop-004c-2026-12-07`).

## 2. The stop clause

> If claim-only execution cannot integrate with the existing lifecycle driver
> without falsely advancing task state, stop and report the architectural
> conflict. Do not weaken lifecycle semantics.

## 3. The conflict

A claim-only mutating worker in an isolated worktree cannot complete the existing
lifecycle without either falsely representing unintegrated work as integrated, or
introducing an integration mechanism that D5 defers.

Evidence from merged source:

- `internal/cli/drive.go` `runScheduledTask` runs the whole lifecycle —
  implementation, local validation, review, and the outcome gate — against the
  **primary checkout** (`dir`), not an isolated worktree.
- On success it calls `completeTask(saver, task)` (around line 1091).
  `completeTask` copies the task and transitions `READY → … → LOCAL_DONE`
  (around lines 1264–1290). `LOCAL_DONE` is the local integration verdict.
- `driveGraph` treats `LOCAL_DONE` as the success outcome and advances
  dependants. There is no "worked in a worktree, awaiting integration" outcome.
- Verification (`finalValidationGate`, `resumeAcceptedOutcome`) inspects the
  primary checkout. A worktree-only change is absent there.
- Patch application, merge, and stale-base detection are explicitly deferred
  (D5 / MAO-008). There is no mechanism to move a worktree claim into the primary
  checkout.
- `docs/specs/EXECUTION.md` §8 (S1) says mutating units run in dedicated
  worktrees but is silent on how their work is integrated. That silence is the
  root conflict: S1 assumes an integration step that D5 defers.

So, if the executor runs a mutating task in a worktree and returns a claim:

- Completing the task (`LOCAL_DONE`) would assert integration that did not
  happen. Forbidden by the authorization and by lifecycle semantics.
- Not completing the task means the driver has no legal success path; the task
  stays runnable and `sop run` cannot make progress on it.
- Integrating the worktree automatically is a new integration/merge mechanism,
  explicitly out of scope (D5 deferred).

## 4. Is there a non-falsifying integration?

Yes, but it is a new operator workflow and is not specified by the authorization:

**Park and report.** The driver could run the executor in a worktree, record the
attempt and the claim, then return the task to its pre-run state and park the run
at the existing `WAITING_FOR_HUMAN` boundary, reporting the workspace path. No
lifecycle completion is recorded; the work product is preserved for an operator
to integrate by hand.

This requires decisions the authorization does not provide:

1. **Opt-in switch.** The mode must not change existing serial behavior. It needs
   an explicit opt-in (for example `orchestration.mutating_worktrees: true`,
   default false) or a decision to key it off the existing
   `orchestration.enabled`.
2. **Terminal outcome.** The task must end in an existing, non-terminal state
   (for example returned to `PLANNED` by the existing human-boundary recovery),
   and the run must report "operator integration required" with the workspace
   path. No new lifecycle status is wanted.
3. **Retry semantics.** A later `sop run` must not silently redo the preserved
   worktree work or discard it. Today the driver would re-select the task and
   re-run it; that needs an explicit rule.
4. **Workspace preservation.** The worktree must be preserved (not removed)
   because it holds unintegrated work. The per-work-unit archive identity is
   deferred to 004D, so only preservation-by-default is safe here.

Without (1)–(4), implementing the executor would either falsely advance state or
silently strand work, both forbidden.

## 5. What is implementable now, and why it is insufficient

The `internal/parallel.Executor` component itself is implementable and testable
in isolation:

- create a dedicated worktree via `parallel.GitWorkspaces`;
- build a worker agent bound to it (MAOP-004B infrastructure);
- run one mutating task (claim-only, no transitions);
- run validation in the worktree;
- return a typed claim or error;
- preserve the worktree.

But an unwired component does not satisfy MAOP-004C: the authorization requires
integration through the existing lifecycle driver, and that integration is the
conflict above. Shipping the component alone would present the stage as
implemented when `sop run` still cannot use it safely.

## 6. Options for the operator

1. **Authorize park-and-report (recommended).** Approve the opt-in, the
   non-terminal outcome, and the retry/workspace-preservation rules in §4. Then
   MAOP-004C can be implemented without falsely advancing lifecycle state.
2. **Authorize an integration mechanism.** This is the D5/MAO-008 patch path
   (apply the worktree claim to the primary checkout, then run normal
   verification and completion). This is a larger, separate decision and is
   currently deferred.
3. **Narrow MAOP-004C** to the claim-only executor component plus unit tests,
   explicitly recording that driver integration is deferred. This changes the
   stage's definition and must be an explicit operator decision.

Until one is chosen, MAOP-004C cannot be completed within the current
authorization.

## 7. State preserved

- No production code, routing, JEV, adaptive routing, Semantic Routing Stage 0,
  or schema change.
- No worktree removed; `maop-004c-impl` and all prior worktrees retained.
- Operator decisions recorded machine-locally
  (`.agent-sdlc/context/decisions.json`).
- User-owned files in the primary checkout untouched.

## 8. Post-merge verification

- `origin/main` = `6f928559`.
- PR #657 (`6c78bf7c`) and PR #658 (`4f7e77c1`) are contained; their post-merge
  check runs are **19/19 success**.
- PR #659 (`6f928559`) is contained; its post-merge run was still finishing when
  this report was written.
