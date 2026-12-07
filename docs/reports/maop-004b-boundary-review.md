# MAOP-004B — worker composition and workspace binding boundary review

Status: **implementation review for MAOP-004B only.** No other stage is
authorized. Baseline: `origin/main` `6c78bf7c`, 2026-12-07.

Decision gates: PA2, PA2a, S2, PS1, PS2 (confirmed). Scope:
`internal/orchestration`, `internal/cli` analysis composition,
`internal/ollamaagent` root/mode constructors, and the architecture §6 text.

## 1. Change summary

- `orchestration.AgentFactory` + `NewCoordinatorWithFactory`: the coordinator
  builds one agent per assignment. `NewCoordinator(a)` remains the fixed-agent
  compatibility adapter.
- `Coordinator.runOne` derives a per-worker cancellation context and recovers a
  worker panic as the new typed `FailurePanic`, preserving sibling outcomes.
- `internal/cli` gains `newWorkerAgent(harness, provider, model, class, root,
  mode)`, built from the same composition root as `newAgent`. An empty root keeps
  the process working directory; a bound worker passes its own root and
  `RootReadOnly`.
- The analysis wave path builds an `analysisAgentFactory`:
  - filesystem-backed workers (tool harness + native Ollama, or enabled oMLX tool
    loop) get a distinct ephemeral worktree from the existing
    `parallel.GitWorkspaces`, bound with `RootReadOnly`;
  - text-only workers get a fresh agent and no workspace.
- The worker root may be a worktree that does not carry the project's gitignored
  `.agent-sdlc` configuration, so operator policy (redaction inventory, routes) is
  resolved from the **original project directory** and carried into each worker.
- Workspace identities are synthetic and ASCII-only, so a task title with no
  sluggable characters cannot make branch creation fail.
- `NativeAgentFromEnvWithPolicyAt` / `NativeOMLXAgentFromEnvWithPolicyAt` accept
  an explicit root and primary mode and establish the profile through
  `toolharness.NewChecked` (fail closed).
- Architecture §6 now records “distinct per-worker worktree under `RootReadOnly`”
  for non-mutating analysis (S2).

## 2. Threat model

| Threat | Required outcome |
| --- | --- |
| Two concurrent analysis workers share a harness/undo registry/working directory | Each gets its own agent, harness, undo registry, and worktree |
| A worker writes or runs repository code in its read-only root | Refused; the analysis profile admits only read tools |
| A worker construction/workspace failure falls back to a shared writable agent | Explicit failure; no fallback |
| A worker panics | Recovered as `FailurePanic`; siblings still report |
| Cancellation of one worker affects siblings | Per-worker contexts; each outcome recorded |
| Workspace removal loses lifecycle evidence | Removal is evidence-preserving; failure preserves the worktree |
| A worktree lacks the project's gitignored `.agent-sdlc` config, silently disabling redaction | Resolve the operator policy from the original project directory, not the worktree |
| Text-only worker needlessly gets a workspace | No workspace when there is no filesystem access |

## 3. Verified controls

| Control | Mechanism | Evidence |
| --- | --- | --- |
| Distinct agent per assignment | `NewCoordinatorWithFactory` calls `AgentFactory.New` once per unit | `TestAgentFactoryBuildsDistinctWorkers` |
| Factory failure is explicit, no fallback | `runOne` maps a factory error to `FailureNoAgent`; the agent is never invoked | `TestAgentFactoryErrorIsNoAgentAndDoesNotInvokeAnAgent` |
| Panic isolation | `runOne` defer/recover → `FailurePanic`, result cleared | `TestWorkerPanicIsIsolated` |
| Per-worker cancellation | `context.WithCancel` per `runOne`; context errors map to `FailureCancelled` | `TestWorkerCancellationIsRecorded` |
| Fixed-agent compatibility | `NewCoordinator(a)` wraps one agent | `TestNewCoordinatorFixedAgentStillWorks` |
| Distinct working directories | `parallel.GitWorkspaces` creates one worktree per unit; unique per-wave synthetic identity | `TestAnalysisWorkersUseDistinctWorkingDirectories` |
| Read-only profile | `newWorkerAgent(..., RootReadOnly)` → `NewChecked` validation → `toolharness` primary mode `RootReadOnly` | 004A `TestPrimaryRootReadOnly*`; composition asserted in `TestAnalysisWorkersUseDistinctWorkingDirectories` |
| No repository-code execution in analysis | `agent.Plan` policy `readTools` excludes `run_command` (`internal/ollamaagent/policy.go`) | `policyFor(agent.Plan)`; see §4 |
| Text-only needs no workspace | `analysisWorkerUsesFilesystem` gates provisioning | `TestAnalysisTextOnlyNeedsNoWorkspace` |
| Construction failure fails closed | `newWorkerAgent == nil` with a filesystem worker returns an error | `TestAnalysisFactoryFailsClosedWithoutWorkerFactory` |
| Evidence-preserving removal | `GitWorkspaces.Remove` → git adapter evidence guard; failure reported, worktree preserved | `TestAnalysisWorkspaceRemovalFailureIsPreserved`; existing git evidence tests |
| Sandbox unchanged | No isolation change in this stage | Existing isolation/security suites |
| Redaction policy source | `newWorkerAgent(..., root, projectDir, mode)`; `redactionPolicyFromProject(projectDir)` | `TestAnalysisWorkersUseDistinctWorkingDirectories` (asserts the original project dir is passed) |
| ASCII workspace identity | Synthetic ASCII-only ID and a fixed `analysis` title, independent of task title | `TestAnalysisWorkspaceSyntheticIdentityIsASCII` |

## 4. Why the analysis profile cannot execute repository code

The residual documented in MAOP-004A is that a command admitted by the command
policy can write inside the sandbox-writable root. For the analysis profile that
residual is **not reachable**:

- Analysis workers are dispatched with `agent.Plan`.
- `policyFor(agent.Plan)` returns `AllowedTools: readTools`, and `readTools`
  contains only `read_file`, `list_files`, `search_files`, `git_status`, and
  `git_diff`. It does **not** contain `run_command`.
- A tool call outside the capability policy is refused by the harness
  (`tool ... is not available for <capability>`).

So a read-only analysis worker cannot execute `go test`, `go run`, or any other
repository code. The worktree is defense-in-depth on top of that, not the sole
control. This is verified by the existing capability-policy code path and the
004A write-refusal tests; it is not an OS-level read-only mount claim.

## 5. Residual risks (explicit)

1. **Not an OS-level read-only mount.** The sandbox's writable set includes the
   worktree root. If a future change admitted `run_command` (or another
   execution tool) to a read-only worker, the 004A residual would return. The
   worktree does not eliminate it. Adding `run_command` to a read-only profile
   must be reviewed against MAOP-004A/004B before it is allowed.
2. **Fixed-agent compatibility path shares an agent.** `NewCoordinator(a)` is
   retained for existing callers and still shares one agent. The analysis path
   uses the factory; a future caller that needs isolation must use
   `NewCoordinatorWithFactory`.
3. **Synthetic branch cleanup is best-effort.** Analysis worktrees use a unique
   synthetic branch; after removal the branch is deleted with the safe
   (non-forced) `git branch -d`. If deletion fails, the branch remains and is
   reported; it holds no analysis content.
4. **Workspace removal can be slow on evidence.** A worktree with unpreserved
   `.agent-sdlc` evidence is preserved, not removed. Analysis workers cannot
   author SOP state, so this normally does not trigger; when it does, the
   worktree is kept and the error reported.
5. **No mutating worker execution.** This stage does not implement the mutating
   executor; mutating worktrees are MAOP-004C.

## 6. Sandbox and lifecycle boundaries

- Mandatory LLM06 sandboxing is unchanged; this stage adds no command execution
  path and no isolation toggle.
- The wave barrier, execution lease, usage accounting, and single-writer store
  are unchanged.
- Workers hold no lifecycle authority: the coordinator records claims and
  `internal/domain` remains the only transition authority.
- Orphan/unknown outcomes remain explicit; no task is marked complete by an
  analysis result.

## 7. Verification evidence

- `go build ./...`, `go vet ./...` clean.
- `go test ./...` green.
- Focused: the tests named in §3, plus the full `internal/cli`,
  `internal/orchestration`, `internal/ollamaagent`, and `internal/git` suites.

## 8. Conclusion

MAOP-004B provides verified per-worker composition for concurrent analysis:
distinct agents, harnesses, undo registries, cancellation contexts, and read-only
worktrees, with explicit failure and no unsafe fallback. The plan/policy analysis
profile excludes repository-code execution, so the documented 004A residual is
not reachable for these workers. MAOP-004C (mutating executor) remains
unauthorized.
