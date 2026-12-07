# MAOP-004D — evidence integration boundary review

Status: **implementation review for MAOP-004D only.** Baseline: `origin/main`
`3a39c311`, 2026-12-07.

Decisions: PA4, D7, D2e, C1–C4, D5, PS1, PS2 confirmed; separate 004D
implementation authorization recorded.

## 1. Change summary

- `internal/worktreeevidence` gains a per-work-unit identity marker
  (`.agent-sdlc/work-unit.meta.json`) written by the worker workspace lifecycle.
  `archiveIdentity` prefers it, then the legacy `plan.meta.json` plan id, then the
  directory name. `Identity` exposes the resolved identity.
- `WriteWorkUnitIdentity` validates the identity (path-safe, no separators) and
  writes it atomically. The worker cannot modify SOP state, so the marker is stable.
- Analysis workspace cleanup now **preserves** lifecycle evidence before the git
  adapter's verify-and-remove, deletes only the synthetic worker branch after the
  worktree is gone, is idempotent, and returns evidence failures per task.
- Mutating worker park records the workspace and attempts evidence preservation;
  an evidence failure is recorded in the attempt's `Evidence` as
  `evidence-error:` and printed, without changing the claim or task outcome. The
  workspace is always preserved.
- Schema 8 `worktree`/`evidence` attribution is populated for analysis and
  mutating worker attempts; `sop status --detailed` renders the worktree and
  evidence.

## 2. Threat and integrity model

| Threat | Required outcome |
| --- | --- |
| Repeated attempts overwrite/collide on one archive | Distinct per-work-unit identities; no overwrite |
| Legacy per-plan archive becomes unreadable | Legacy fallback remains; archives unchanged |
| Removal loses evidence | Preserve, then verify, then remove; refuse on failure |
| Evidence failure rewrites the task outcome | Failure recorded separately; outcome unchanged |
| Unintegrated mutating work is deleted | Workspace preserved; never removed by this stage |
| Cleanup deletes a non-worker branch | Only the synthetic worker branch is deleted |
| Cleanup is run twice | Idempotent: missing worktree is not an error |

## 3. Verified controls

| Control | Mechanism | Evidence |
| --- | --- | --- |
| Per-work-unit identity | `work-unit.meta.json`; `archiveIdentity` precedence | `TestWorkUnitIdentityOverridesPlanAndPreventsCollision` |
| No repeated-attempt collision | Unique synthetic identity per workspace attempt | same |
| Legacy archive compatibility | `plan.meta.json` plan id fallback | `TestLegacyPlanArchiveCompatibility` |
| Identity safety | `safeIdentity` rejects empty/`.`/`..`/separators | `TestWriteWorkUnitIdentityRejectsUnsafe` |
| Preserve-before-remove | Analysis cleanup preserves, then `RemoveWorktree` verifies | `TestAnalysisCleanupRecordsEvidenceFailureSeparately`; git evidence tests |
| Evidence failure separate from outcome | Attempt `Evidence` entry; outcome untouched | `TestMutatingWorkerEvidenceFailureDoesNotChangeOutcome` |
| Unknown outcome never success | Analysis outcome mapping | `TestAnalysisOutcomeUnknownIsNeverSuccess` |
| Workspace preservation | Mutating worktrees are never removed | `TestMutatingWorkerParksClaimWithoutCompleting` |
| Attempt attribution/visibility | Schema 8 `worktree`/`evidence`; status renderer | `TestStatusRendersMutatingWorkerAttempt` |
| Synthetic branch cleanup | `DeleteBranch` only for the synthetic name, after removal | 004B/004D cleanup code; git tests |
| Fresh worktree stays clean | `.agent-sdlc/.gitignore` is written before the marker, so the marker cannot dirty the worktree and block non-forced removal | `TestAnalysisWorkspaceMarkerDoesNotDirtyWorktree` |
| Idempotent cleanup | Missing worktree is not an error | cleanup code (`os.Stat` guard) |

## 4. Operator visibility

- `sop status --detailed` renders worker attempts with `workspace=`, `evidence:`,
  and any `evidence-error:` entry.
- The mutating park message names the workspace and the `sop approve` action.
- Evidence failures are printed to stderr and recorded on the attempt; they never
  change the authoritative task status.

## 5. Residual risks (explicit)

1. **Mutating workspaces are preserved, not removed.** C4 requires this until an
   explicit operator disposition and verified evidence preservation. The archive
   path exists for SOP-managed removal, but this stage does not remove mutating
   worktrees.
2. **No automatic integration.** Patch application/merge/stale-base remains
   deferred (D5). A parked claim is integrated manually.
3. **Archive identity is per work unit attempt**, not the task ID. This prevents
   collisions; the attempt's `WorkUnitID` still records the task.
4. **Cleanup is not a repository-wide campaign.** Only workspaces/branches this
   session created are touched.
5. **Evidence preservation archives `.agent-sdlc` contents only**, as before; it
   is not a general work-product backup.

## 6. Verification evidence

- `go build ./...`, `go vet ./...` clean; `go test ./...` green.
- Focused: per-work-unit identity, collision prevention, legacy compatibility,
  unsafe identity rejection, analysis evidence failure, mutating evidence failure,
  unknown outcome, workspace preservation, attribution/visibility.

## 7. Conclusion

MAOP-004D provides a stable per-work-unit archive identity, preserve-then-verify
removal for disposable analysis workspaces, preservation of mutating workspaces,
and separate, visible evidence-failure reporting. MAOP-005 and MAO-008 remain
unauthorized.
