# MAOP-004 operator decision packet

Status: **decision packet. No decision is approved here. MAOP-004 is not
authorized.** No production code has been changed.

This packet asks for the decisions MAOP-004 needs after the read-only
[MAOP-004 readiness assessment](MAOP-004-IMPLEMENTATION-READINESS.md). It records
proposed values with rationale; it does not record them as approved.

Baseline: `origin/main` `514e5fad`, 2026-12-07. MAOP-003 is merged and fully
post-merge verified (PR #652 `f1aa71be`, PR #653 `514e5fad`, 19/19 checks green).

Sources: the November 25 PRD, plan and architecture (merged via PR #648), the
MAOP-001/002/003 authorization records, `docs/specs/EXECUTION.md` §8, and the
merged source inspected for the readiness assessment.

## Decision register

No value is recorded until the operator signs. "Recommended" is a proposal, not a
default.

| ID | Decision | Recommended value | Status | Gates |
| --- | --- | --- | --- | --- |
| D2 | First concurrency scope | Preserve **serial mutating execution**; isolate each mutating unit, but one mutating unit in flight; concurrency stays analysis-only | **Outstanding** | MAOP-004 |
| D7 | Evidence archive identity | Per-work-unit archive identity; legacy per-plan archives remain readable | **Outstanding** | MAOP-004 |
| D2a | Analysis worker profile | Non-mutating workers run under enforced `RootReadOnly` | Confirm | MAOP-004 |
| D2b | Mutating worker workspace | Mutating workers run in dedicated isolated worktrees with a declared write scope | Confirm | MAOP-004 |
| D2c | Isolation complement | Existing LLM06 process/filesystem sandboxing remains mandatory; worktrees do not replace it | Confirm | MAOP-004 |
| D2d | Lifecycle authority | Workers cannot independently advance lifecycle state | Confirm | MAOP-004 |
| D2e | Evidence on abnormal end | Preserve evidence and worktrees on cancellation, panic, failure, or unknown outcomes | Confirm | MAOP-004 |
| D5 | Patch integration | Claim-only; no automatic patch application, merge, or publication | Confirm deferral | MAOP-004 |
| D12 | Refill model | Preserve the wave barrier; no multi-active resume | Confirm | MAOP-004 |
| D6 | Adoption | Preserve default-off orchestration | Confirm | MAOP-005 |
| S1 | `EXECUTION.md` §8 text | Amend §8 to state that mutating units are isolated but serial; concurrency stays analysis-only | **Approve amendment** | MAOP-004 |

## D2 — First concurrency scope (serial mutating)

Recommended: **preserve serial mutating execution.** MAOP-004 introduces
per-worker isolation for mutating units but runs at most one mutating unit at a
time. Concurrency remains non-mutating analysis (MAOP-002).

Rationale:

- The current path is analysis-only; `sop run --parallel-units N` maps to
  non-mutating `agent.Plan` assignments (D14). There is no mutating dispatch today.
- The store is a single writer and `resumeActiveTask` assumes at most one active
  task. Concurrent mutating units require a durable dispatch binding and
  multi-active resume, which are explicitly deferred (MAO-006 / MAO-008).
- Worktree isolation is still valuable while serial: it keeps mutating execution
  out of the primary checkout, lets a cancelled or panicking mutating unit be
  discarded without corrupting the primary tree, and prepares the path for a
  future concurrency decision.

Explicitly **not** authorized by D2: concurrent mutating execution, multi-active
resume, or a durable dispatch binding.

## D7 — Evidence archive identity

Recommended: **per-work-unit archive identity**, with legacy per-plan archives
still readable.

Rationale:

- `internal/worktreeevidence.archiveIdentity` currently keys the archive on
  `plan.meta.json` `plan_id`. Two worktree removals for one plan can therefore
  collide on the same archive path and fail the match.
- A per-work-unit identity makes each worktree's evidence independently
  preservable and verifiable.
- Legacy per-plan archives must remain readable so existing evidence is not
  orphaned.
- The archive is filesystem state; no SQLite migration is required.

## D2a — Analysis worker profile

Recommended: non-mutating workers run under enforced `toolharness.RootReadOnly`,
which refuses write tools and repository-mutating shell commands. `agent.Capability`
is a label, not the boundary; the harness profile is the boundary.

## D2b — Mutating worker workspace

Recommended: each mutating worker runs in its own Git worktree under a declared
write scope, reusing `internal/parallel.GitWorkspaces`. Do not share a working
directory, harness, undo registry, or write scope between workers. Overlapping
write scopes are rejected before dispatch via the existing ownership admission.

## D2c — Isolation is not sandboxing

Recommended: keep existing process/filesystem sandboxing (LLM06) mandatory
wherever it applies. Worktree isolation separates working directories and Git
state; it does not restrict process, filesystem, or network access, so it must not
be presented or implemented as a replacement for the sandbox.

## D2d — Lifecycle authority

Recommended: confirm that workers cannot advance lifecycle state. The coordinator
holds no transition/approval/commit handle; `internal/domain` remains the sole
authority. A worker result is a claim, never success.

## D2e — Evidence on abnormal end

Recommended: preserve worktree evidence on cancellation, panic, failure, or
unknown outcomes. Never delete a worktree that holds lifecycle evidence without a
verified archive; never convert a succeeded task into a failed one because
evidence preservation failed.

## D5 — Patch integration

Recommended: keep integration claim-only. No automatic patch application, merge,
publication, or concurrent mutating execution. Patch application and stale-base
detection remain deferred (MAO-008) until an approved plan applies concurrent
patches.

## D12 — Refill model and resume

Recommended: preserve the wave barrier. Analysis waves run up to `N`, wait, and
re-select; the driver is the only writer during a wave. No multi-active resume.
Mutating units remain serial.

## D6 — Adoption

Recommended: keep `orchestration.enabled` false by default and the adoption gate
as a safety/cost gate. MAOP-004 does not flip a default or claim benefit.

## S1 — `EXECUTION.md` §8 amendment

Recommended: approve the following text amendment (behavior-neutral):

> Mutating implementation units are isolated in dedicated Git worktrees with a
> declared write scope, but they execute **serially** (one in flight) until a
> durable dispatch binding and multi-active resume are authorized. Concurrency
> remains non-mutating analysis only. Non-mutating units run under the read-only
> profile; a non-mutating unit that must run build/test commands gets its own
> worktree. Worktree isolation does not replace process/filesystem sandboxing.

Rationale: the current §8 sentence describes concurrent mutating units in
worktrees, which D2 does not authorize. The amendment makes the spec match the
approved scope without changing runtime behavior. It is the only specification
change required for MAOP-004.

## Authorization boundary

Recording D2, D7, D2a–D2e, D5, D12, D6, and approving S1 authorizes **MAOP-004
implementation only**. It does not authorize:

- MAOP-005 or any later stage;
- concurrent mutating execution, multi-active resume, or a durable dispatch
  binding;
- patch application, merge, or publication;
- any router, `adaptiveroute`, JEV, or Semantic Routing Stage 0 change;
- default-on orchestration.

Implementation also requires a separate explicit authorization after these
decisions are recorded. Until then, no production code is changed.

## What the operator must provide

1. D2 and D7 recorded through the existing SOP decision mechanism.
2. Confirmation of D2a–D2e, D5, D12, and D6, or a stated alternative.
3. Approval or rejection of the §8 amendment (S1).
4. A separate MAOP-004 implementation authorization naming the isolated worktree
   and the acceptance criteria above.

## Out of scope for this packet

- Choosing providers, models, or routing.
- Redesigning the adoption gate or claiming concurrency benefit.
- Changing the SQLite schema (schema 8 suffices).
- Any Semantic Routing Stage 0 work.
