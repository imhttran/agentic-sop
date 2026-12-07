# PLAN — MAOP-004 architectural prerequisites

Status: **design and planning only. No production implementation is authorized by
this document.** It decomposes MAOP-004 into four bounded prerequisite stages so
the original acceptance criteria can be satisfied without narrowing them.

Baseline: `origin/main` `f40cdbd8`, 2026-12-07.

Sources:

- [`MAOP-004-ARCHITECTURAL-BLOCKER.md`](MAOP-004-ARCHITECTURAL-BLOCKER.md) — the stop condition and §7 prerequisites.
- [`MAOP-004-IMPLEMENTATION-READINESS.md`](MAOP-004-IMPLEMENTATION-READINESS.md) — capability inventory and gaps G1–G7.
- [`MAOP-004-OPERATOR-DECISION-PACKET.md`](MAOP-004-OPERATOR-DECISION-PACKET.md) — D2, D7, D2a–D2e, D5, D12, D6, S1.
- [`PLAN-MULTI-AGENT-ORCHESTRATION.md`](PLAN-MULTI-AGENT-ORCHESTRATION.md) § MAOP-004.
- [`PRD-MULTI-AGENT-ORCHESTRATION.md`](../requirements/PRD-MULTI-AGENT-ORCHESTRATION.md) MAO-004, MAO-006, MAO-007.
- [`multi-agent-orchestration.md`](../architecture/multi-agent-orchestration.md) §4–§8.
- [`EXECUTION.md`](../specs/EXECUTION.md) §8; [`SECURITY.md`](../specs/SECURITY.md).
- LLM06/mandatory-isolation evidence: `docs/reports/owasp-llm/coverage-statement.md`, `docs/plans/PLAN-OWASP-LLM-Closeout-B-Decisions.md` (OWASPB-001).

All previously recorded operator decisions (D2, D7, D2a–D2e, D5, D12, D6, S1) remain
in force and are not reopened here.

## 0. Relationship to the parent MAOP-004

The operator selected **option 1** from the blocker report: implement the
architectural prerequisites rather than narrow the MAOP-004 acceptance criteria.
The parent MAOP-004 remains the definition of done. This plan only adds the
enabling stages needed before that definition can be met.

| Parent MAOP-004 acceptance criterion | Enabled by |
| --- | --- |
| Two concurrent workers never share a harness, undo registry, working directory, or write scope | 004B |
| A non-mutating unit runs under `RootReadOnly`; writes and mutating shell commands are refused | 004A + 004B |
| A mutating unit runs in its own worktree | 004C |
| Worktree removal preserves evidence under a per-work-unit archive | 004D |
| A panic in one worker is typed and siblings still report | 004B |
| Cancellation leaves started units recorded and tasks selectable | 004B |
| Unknown outcome is recorded and never success | 004B |
| Overlapping write scopes rejected before dispatch | 004B/004C (existing `AdmitWriteOwnership`) |
| Evidence-preservation failure does not fail a succeeded task | 004D |
| `N=1` creates no second harness or worktree | 004B/004C |
| Feature disabled creates no worktree or second harness | 004B/004C |

### Stale parent-plan assumptions corrected

- The parent plan names `internal/cli/drive.go` as the main seam. After MAOP-002,
  analysis concurrency lives in `internal/cli/analysis_waves.go` and
  `internal/orchestration/{coordinator,orchestrate}.go`. The prerequisites below
  target those.
- The parent plan implies mutating worker dispatch exists. It does not: the
  orchestration path dispatches `agent.Plan` only, and `internal/parallel.Executor`
  has no implementation or production caller. 004C creates that seam.
- Schema 8 already carries `worktree`, `evidence`, and timings. **No database
  migration is required** by any prerequisite stage.
- Architecture §6 lists non-mutating analysis as a “shared root under
  `RootReadOnly`”. That conflicts with the parent plan/PRD criterion that
  concurrent workers never share a working directory. This plan follows the
  stricter criterion (a distinct per-worker read-only workspace) and proposes an
  architecture text amendment (S2) for approval.

## 1. Stage map and sequencing

| Stage | Objective | Depends on | Deliverable PR | Operator gate |
| --- | --- | --- | --- | --- |
| 004A | Additive, default-preserving primary-root read-only mode in `toolharness` | — | 1 PR (security-sensitive) | PA1, PA1a, PA1b |
| 004B | Worker composition, distinct per-worker workspaces, and enforced read-only analysis | 004A | 1 PR | PA2, PA2a |
| 004C | Serial mutating worker executor in dedicated worktrees | 004A, 004B | 1 PR | PA3 |
| 004D | Evidence archive integration and original acceptance | 004C | 1 PR | PA4 |

Each stage is independently verifiable and lands as its own PR. No stage begins
until its operator gate is recorded and its implementation is explicitly
authorized. 004A must merge before 004B; 004C depends on both; 004D depends on
004C.

## 2. MAOP-004A — Primary-root read-only enforcement

**Status.** Implemented on `maop-004a-implementation`; pending merge. Security
review: [`docs/reports/maop-004a-read-only-security-review.md`](../reports/maop-004a-read-only-security-review.md).
004B–004D remain unauthorized.

### 2.1 Objective

Add an additive, default-preserving way to construct a `toolharness.Harness`
whose **primary** root is read-only, and make every mutation path honor it. An
explicit read-only configuration must fail closed if enforcement cannot be
established.

### 2.2 Existing abstractions to reuse

- `internal/toolharness/harness.go`: `Harness`, `Config`, `Root`, `RootMode`,
  `authorizedRoot{path, mode, primary}`, `selectRoot`, `pathWithin`,
  `canonicalDir`.
- `internal/toolharness/files.go`: resolved-path checks and `errReadOnlyRoot`.
- `internal/toolharness/harness.go` (~line 807): repository-mutating command
  refusal; (~line 387) the refusal error set.
- Existing additional-root semantics (`Config.Roots`, disjoint, read-only by
  default).
- Mandatory isolation/sandbox: `internal/toolharness/isolation.go`; OWASPB-001
  evidence. The sandbox is mandatory and must not be weakened.

### 2.3 Required interface changes (proposed)

- Add `Config.PrimaryRootMode RootMode`, additive, defaulting to `""`. `""` and
  `RootReadWrite` preserve today's behavior exactly.
- Add `func NewChecked(root string, cfg Config, auditor Auditor) (*Harness, error)`:
  - `""`/`RootReadWrite` → read-write primary (unchanged).
  - `RootReadOnly` → read-only primary, only if every mutation path is proven to
    refuse.
  - any other value, or a read-only request that cannot be proven enforceable →
    **error** (fail closed).
- Keep `New` unchanged for existing callers; it must never silently downgrade a
  `RootReadOnly` request. If `New` receives `PrimaryRootMode == RootReadOnly`, it
  must fail closed — either by a documented panic-free alternative or by
  requiring callers to use `NewChecked`. Recommended: `New` treats read-only as
  an error condition surfaced by `Config.Validate`, and `NewChecked` is the
  read-only entry point.
- Add a single internal predicate, e.g. `func (h *Harness) rootWritable(r
  authorizedRoot) bool`, consulted by every mutation path, so the primary mode is
  enforced in one place.

### 2.4 Enforcement coverage

The design must enumerate and cover every path that can change the tree:

- File mutation tools (write/edit/apply/remove/restore) — `files.go`.
- `run_command` classification of repository-mutating shell commands.
- Git tools that can mutate (the existing history-changing prohibition plus any
  working-tree mutation).
- Writes under `.git/` (already denied; keep).
- Fingerprint/undo paths (`RepositoryPathFingerprints`, `RepositoryFingerprint`,
  `BeginInvocation`/restore) must not restore or rewrite under a read-only root.
- Additional roots remain read-only unless explicitly disjoint and read-write.
- Sandboxed execution must not bypass the root mode.

### 2.5 Security and lifecycle invariants

- Default behavior is byte-for-byte unchanged.
- A read-only primary refuses **every** mutation path; a read-only configuration
  that cannot prove that fails closed.
- No model output can select a primary mode or widen the boundary.
- Mandatory LLM06 sandboxing is unchanged.
- `.agent-sdlc` state remains SOP-owned and unwritable by the agent.

### 2.6 Dependencies

None. 004A is the first prerequisite.

### 2.7 Acceptance criteria

- `TestPrimaryRootReadOnlyRefusesFileWrites`
- `TestPrimaryRootReadOnlyRefusesMutatingCommands`
- `TestPrimaryRootReadOnlyRefusesGitMutations`
- `TestPrimaryRootReadOnlyDoesNotRestoreSnapshots`
- `TestPrimaryRootReadOnlyDefaultPreserved`
- `TestPrimaryRootReadOnlyInvalidModeFailsClosed`
- `TestPrimaryRootReadOnlyPreservesSandbox`
- A written security review covering every mutation path and the fail-closed
  behavior.

### 2.8 Compatibility requirements

- `New` and all existing callers behave identically.
- Additional-root semantics unchanged.
- No public API removal; only additive options and one error-returning
  constructor.

### 2.9 Failure and recovery behavior

- Invalid or unenforceable read-only → construction error, never a silent
  read-write harness.
- A mutation attempt under a read-only root → explicit refusal
  (`errReadOnlyRoot`), never a partial write.

### 2.10 Implementation and verification boundaries

- Touches `internal/toolharness` only.
- No change to orchestration, routing, JEV, or lifecycle.
- Focused package tests plus the existing security/isolation suites.

### 2.11 Required operator authorization

PA1 (mode API), PA1a (enforcement scope), PA1b (fail-closed behavior), plus a
separate implementation authorization for 004A only.

## 3. MAOP-004B — Worker composition and workspace binding

**Status.** Implemented on `maop-004b-implementation`; pending merge. Boundary
review: [`docs/reports/maop-004b-boundary-review.md`](../reports/maop-004b-boundary-review.md).
004C–004D remain unauthorized.

### 3.1 Objective

Give each concurrent worker its **own working directory** (not the shared primary
root), plus an independent agent, harness, undo registry, cancellation context,
and panic boundary. Wire enforced `RootReadOnly` (004A) into the existing analysis
orchestration path. The parent MAOP-004 criterion is literal: two concurrent units
never share a working directory.

### 3.2 Existing abstractions to reuse

- `internal/orchestration/coordinator.go`: `Coordinator`, `workerFor`, `runOne`,
  `runParallel`, `runSequential`, `ExecutionPolicy`.
- `internal/orchestration/worker_adapter.go`: `WorkerAdapter`, `NewWorkerAdapter`.
- `internal/ollamaagent/bridge.go`: `NewNativeAgent(cfg, root, ...)` already
  accepts an explicit root; `ConfigFromEnv`.
- `internal/cli/cli.go`: the `deps.newAgent(harness, provider, model, class)`
  composition seam.
- `internal/parallel/parallel.go`: `GitWorkspaces`, `NewGitWorkspaces` (exists,
  unwired) — the per-worker working directory.
- `internal/git/git.go`: `AddWorktree`/`RemoveWorktree` with the evidence guard.
- `internal/worktreeevidence`: evidence-preserving removal (fully integrated in 004D).
- `internal/perf` usage accounting and `redact` (unchanged).
- `internal/domain` lifecycle authority (workers hold none).

### 3.3 Required interface changes (proposed)

- Add a narrow factory seam in `internal/orchestration`:
  ```go
  type AgentFactory interface {
      New(ctx context.Context, unit WorkUnit) (agent.Agent, error)
  }
  func NewCoordinatorWithFactory(f AgentFactory) *Coordinator
  ```
  Keep `NewCoordinator(a agent.Agent)` as a compatibility adapter wrapping a
  fixed-agent factory, so existing callers and tests are unchanged.
- Add a stable failure code `FailurePanic` to the existing `FailureCode` set.
- Extend `internal/cli`'s deps with an additive worker factory:
  ```go
  newWorkerAgent func(harness, provider, model, class, root string, mode toolharness.RootMode) (agent.Agent, error)
  ```
  Default behavior when `root == ""` falls back to `newAgent`, preserving every
  existing caller. For the native tool harness, `root` and `mode` are passed to
  the existing `NewNativeAgent`/004A constructor.
- In `runOne`, derive `ctx, cancel := context.WithCancel(ctx)` per worker and
  `defer cancel()`, and add a `defer recover()` that records `FailurePanic`
  without discarding sibling outcomes.
- Add a `WorkspaceProvider` seam in `internal/cli`, used by the analysis
  `AgentFactory`:
  ```go
  type WorkspaceProvider interface {
      Create(ctx context.Context, unit orchestration.WorkUnit) (dir string, cleanup func() error, err error)
  }
  ```
  For a concurrent worker that accesses the filesystem, the default provider
  reuses `parallel.NewGitWorkspaces` to create a **distinct read-only worktree**
  for that unit, and the 004A read-only primary mode is applied to that worktree.
  Removal is evidence-preserving (004D); until 004D lands the worktree is retained
  and cleanup reports the evidence condition.
- A worker that never opens a working directory (a text-only provider) has no
  directory to share; the factory does not create a worktree for it. The criterion
  applies to workers that read or write a working directory.
- `analysis_waves.go` builds an `AgentFactory` that returns a fresh agent bound to
  that unit's distinct workspace with `RootReadOnly`.

### 3.4 Security and lifecycle invariants

- No shared mutable harness, undo registry, working directory, or write scope.
- Analysis workers run read-only; a write or mutating shell command is refused.
- Workers return claims only; `internal/domain` remains the only transition
  authority.
- Panic is isolated to one worker; siblings still report.
- Cancellation records outcomes and leaves state resumable.

### 3.5 Dependencies

004A (the read-only primary mode the analysis factory uses). The workspace
provider reuses the existing `internal/parallel.GitWorkspaces`; no new workspace
infrastructure is introduced.

### 3.6 Acceptance criteria

- `TestAnalysisWorkersUseDistinctWorkingDirectories`
- `TestAnalysisWorkspacesAreReadOnly`
- `TestWorkersUseDistinctHarnesses`
- `TestReadOnlyProfileRefusesWrites` (on the orchestration path)
- `TestWorkerPanicIsIsolated`
- `TestCancellationLeavesTasksSelectable`
- `TestUnknownOutcomeIsRecorded`
- `TestN1UsesNoSecondHarness`
- `NewCoordinator(a)` compatibility test passes unchanged.

### 3.7 Compatibility requirements

- `NewCoordinator(a)` and all existing coordinator/orchestrate tests unchanged.
- `N=1` and orchestration-off paths create no extra agent.
- No new lifecycle method, status, or migration.

### 3.8 Failure and recovery behavior

- Factory returns nil/error → `FailureNoAgent`.
- Worker panic → `FailurePanic`, siblings preserved.
- Cancellation → `FailureCancelled`; no task stuck active.
- Unknown → recorded, never success; recoverable block if a status must change.

### 3.9 Implementation and verification boundaries

- Touches `internal/orchestration`, `internal/cli` analysis wiring, and the
  workspace-provider seam (reusing `internal/parallel`/`internal/git`).
- 004C reuses this provider for read-write mutating worktrees.
- No routing/JEV change.
- Focused tests plus coordinator/orchestrate regression suites.

### 3.10 Required operator authorization

PA2 and PA2a, plus a separate implementation authorization for 004B only.

## 4. MAOP-004C — Serial mutating worker executor

**Status.** Implemented on `maop-004c-park` (park-and-report scope extension);
pending merge. Boundary review:
[`docs/reports/maop-004c-boundary-review.md`](../reports/maop-004c-boundary-review.md).
004D remains unauthorized.

### 4.1 Objective

Run a mutating unit in its own dedicated worktree, one unit at a time, through a
narrow executor seam that preserves the existing lifecycle driver as the sole
authority.

### 4.2 Options compared

| Option | Assessment |
| --- | --- |
| Implement `internal/parallel.Executor` and call it serially from the existing driver | **Recommended.** Reuses `parallel.GitWorkspaces`; keeps the driver as the single lifecycle authority, writer, and lease holder; smallest new surface. |
| Extend the serial lifecycle driver directly to create/remove worktrees | More invasive to `drive.go`; higher regression risk for the existing serial path; duplicates workspace logic already in `internal/parallel`. |

Do **not** use `internal/parallel.Runner` as a scheduler: it is a one-shot batch
with no loop, lease, budget, or provenance (architecture §10 already rejects it).

### 4.3 Existing abstractions to reuse

- `internal/parallel`: `Executor` contract, `GitWorkspaces`, `NewGitWorkspaces`.
- `internal/git.Adapter`: `AddWorktree`/`RemoveWorktree` with evidence guard.
- `internal/executionlease`, `internal/perf`, `internal/run`/`runtrace`.
- `internal/domain` transitions and `resumeActiveTask`.
- 004B's per-worker root/agent binding.

### 4.4 Required interface changes (proposed)

- Implement a `parallel.Executor` that executes exactly one mutating task in the
  supplied `dir`, using the 004B root-bound agent; it returns a claim/error and
  performs no transition.
- In the serial driver, around one mutating unit:
  1. create the worktree via `GitWorkspaces`;
  2. invoke the executor once;
  3. remove with evidence preservation (004D);
  4. record the attempt and the outcome.
- Add an additive `deps` seam for the worktree provisioner so tests can inject a
  fake.

### 4.5 Security and lifecycle invariants

- Mutating execution remains **serial** (one in flight).
- The driver keeps lifecycle authority, the lease, the single-writer store, and
  verification gates; the executor grants none.
- No patch application, merge, publication, or multi-active resume.
- No second scheduler or lifecycle dispatch authority.
- `resumeActiveTask` continues to observe at most one active task.
- Worktree removal only after evidence preservation is verified.

### 4.6 Dependencies

004A, 004B.

### 4.7 Acceptance criteria

- `TestMutatingUnitRunsInOwnWorktree`
- `TestMutatingUnitsRemainSerial`
- `TestPrimaryCheckoutUnchangedByMutatingRun`
- `TestWorktreeCreateFailureIsTyped`
- `TestResumeActiveTaskSeesOneActiveTask`
- `TestExecutorGrantsNoLifecycleAuthority`
- Existing serial execution tests and exit codes unchanged.

### 4.8 Compatibility requirements

- No behavior change when orchestration is disabled.
- No migration; schema 8 attribution reused.
- Existing `sop run` serial semantics and artifacts preserved.

### 4.9 Failure and recovery behavior

- Worktree create failure → typed failure, no partial dispatch.
- Evidence-preservation failure on removal → reported separately; never converts
  a succeeded task into a failed one.
- Cancellation/panic → outcome recorded; worktree preserved unless evidence is
  verified.
- Unknown → recorded, never success.

### 4.10 Implementation and verification boundaries

- Touches `internal/parallel`, the serial driver, and the executor seam.
- Focused tests with a fake Git adapter; no live concurrency.
- No routing/JEV change.

### 4.11 Required operator authorization

PA3, plus a separate implementation authorization for 004C only.

## 5. MAOP-004D — Evidence integration and original acceptance

**Status.** Implemented on `maop-004d-implementation`; pending merge. Boundary
review: [`docs/reports/maop-004d-boundary-review.md`](../reports/maop-004d-boundary-review.md).
Final acceptance matrix: [`MAOP-004-FINAL-ACCEPTANCE.md`](MAOP-004-FINAL-ACCEPTANCE.md).

### 5.1 Objective

Bind per-work-unit archive identity to the actual worker workspace lifecycle,
preserve legacy per-plan archives, reuse schema 8 attribution, and complete the
original MAOP-004 acceptance criteria.

### 5.2 Existing abstractions to reuse

- `internal/worktreeevidence`: `ArchivePath`, `archiveIdentity`, `Preserve`,
  `Verify`, `HasLifecycleEvidence`.
- `internal/git.Adapter.RemoveWorktree` evidence guard.
- `internal/parallel.GitWorkspaces.Remove`.
- Schema 8 `task_attempts` `worktree`/`evidence` columns; `Store.AppendAttempt`.
- `internal/run`/`runtrace` evidence.

### 5.3 Required interface changes (proposed)

- Add a per-work-unit identity source, for example `work_unit_id` in the
  worktree's `plan.meta.json` (or a dedicated marker file). `archiveIdentity`
  prefers it, then falls back to the legacy `plan_id`, then the directory name.
- Keep `Preserve`/`Verify` matching behavior; legacy per-plan archives remain
  readable.
- Populate `domain.Attempt.Worktree` with the worktree path and `Evidence` with
  the assignment/archive reference.
- Add a separate, non-authoritative evidence signal (for example an
  `EvidenceError` field on the outcome/attempt) so a preservation failure is
  reported without rewriting the task's authoritative status.

### 5.4 Security and lifecycle invariants

- No worktree removal before evidence preservation is verified.
- Evidence failure never converts success into failure.
- Legacy archives stay readable and are never overwritten or discarded.
- Workers still hold no lifecycle authority.

### 5.5 Dependencies

004C (the workspace lifecycle that produces the worktree).

### 5.6 Acceptance criteria

- `TestWorktreeEvidencePerWorkUnit`
- `TestWorktreeEvidenceLegacyPerPlanReadable`
- `TestWorktreeEvidenceCollisionPrevented`
- `TestEvidenceFailureDoesNotFailSucceededTask`
- `TestAttemptAttributionWorktreeAndEvidence`
- Original MAOP-004 acceptance criteria all pass.

### 5.7 Compatibility requirements

- Legacy per-plan archives readable; no rewrite.
- No migration.
- Existing serial artifacts unchanged.

### 5.8 Failure and recovery behavior

- Preservation/verification failure → explicit evidence error; authoritative
  outcome preserved; operator escalation as needed.
- Missing evidence → explicit, never synthesized.

### 5.9 Implementation and verification boundaries

- Touches `internal/worktreeevidence`, the executor/driver evidence glue, and
  attribution population.
- Focused tests plus the full MAOP-004 acceptance suite.

### 5.10 Required operator authorization

PA4, plus a separate implementation authorization for 004D only.

## 6. Cross-stage invariants

Every stage preserves: default-off orchestration; serial mutating execution;
no worker lifecycle authority; no patch application/merge/publication; no
multi-active resume; no durable dispatch binding; no migration; no routing,
`adaptiveroute`, JEV, or Semantic Routing Stage 0 change; no weakening of LLM06
sandboxing; no worktree removal before evidence verification.

## 7. Verification matrix

| Stage | Focused tests | Security review | Regression gate |
| --- | --- | --- | --- |
| 004A | `internal/toolharness` read-only suite | Required | Existing isolation/security suites |
| 004B | `internal/orchestration`, `internal/cli` | Boundary review | Coordinator/orchestrate suites |
| 004C | driver + fake Git adapter | Lifecycle review | Serial `sop run` suite |
| 004D | `internal/worktreeevidence`, attribution | Evidence review | Full MAOP-004 acceptance |

## 8. Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| A mutation path is missed under read-only | Enumerate every path; security review; table tests; fail closed on uncertainty |
| Read-only mode silently defaults to read-write | `NewChecked` returns an error; `New` never downgrades |
| Executor becomes a second lifecycle authority | Executor returns claim/error only; driver owns transitions |
| Worktree removal loses evidence | Reuse `worktreeevidence`; refuse removal without verified archive |
| Evidence failure corrupts outcomes | Separate evidence-error signal; authoritative outcome preserved |
| Scope creep into concurrency | Serial-only; no multi-active resume; no durable dispatch binding |

## 9. Out of scope

- Concurrent mutating execution; multi-active resume; durable dispatch binding.
- Patch application, stale-base detection, merge, publication.
- A second scheduler, lifecycle authority, database writer, or orchestration
  framework.
- Any SQLite migration.
- Routing, `adaptiveroute`, JEV, or Semantic Routing Stage 0.
- MAOP-005 and later stages.

## 10. Authorization required

Before any prerequisite implementation: PA1/PA1a/PA1b (004A), PA2 (004B), PA3
(004C), and PA4 (004D) must be recorded, and each stage must receive its own
implementation authorization. Until then, MAOP-004 remains blocked and no
production code changes. See the
[prerequisite decision packet](MAOP-004-PREREQUISITE-OPERATOR-DECISION-PACKET.md).
