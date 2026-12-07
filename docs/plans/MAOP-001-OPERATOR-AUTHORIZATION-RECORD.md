# MAOP-001 operator authorization record

**Status: APPROVED — MAOP-001 ONLY. MAOP-002–MAOP-005 remain unauthorized.**
Authorized by the operator (Tom Tran, the project's designated approver in
`.agent-sdlc/config.yaml`) on 2026-12-07.

This record authorizes the bounded implementation described in
[`PLAN-MULTI-AGENT-ORCHESTRATION.md`](PLAN-MULTI-AGENT-ORCHESTRATION.md)
§ MAOP-001 and in
[`MAOP-001-IMPLEMENTATION-READINESS.md`](MAOP-001-IMPLEMENTATION-READINESS.md).
It does not authorize any later MAO stage, any concurrency, or any change to
model routing, JEV, semantic routing, or an existing gate.

## 1. Authorization evidence

| Item | Value |
| --- | --- |
| Baseline | `origin/main` `7dcc544b`, 2026-12-07 |
| Review baseline | `main` `2462bdc1`, 2026-11-23 |
| Path-scoped reconciliation | No MAO-relevant code changes between `2462bdc1` and `7dcc544b` |
| Decision mechanism | `sop memory add`, scope `architecture` |
| Decision memory source | `operator:maop-001-2026-12-07` |
| Decision memory id | `644f724ad038b94840d393c6ddd6f04e9be3358c355bbc64bccc49adf5d521ba` |
| Decision memory storage | Machine-local `.agent-sdlc/context/decisions.json`; not committed |

The decision text recorded in the store is: "Authorize MAOP-001 only: make the
opt-in `sop orchestrate` path honest and safe (lease, usage, durable run/trace,
unique run identity, truncation flag, redaction, analysis-only N=1 note,
status/backlog docs, focused tests)." The recorded reason states that MAOP-002–
MAOP-005, D1, D2, D5–D10, D12 and D13 remain unresolved.

## 2. Reconciled governing documents

The November 25 uncommitted revisions to the PRD, plan and architecture are
carried into this implementation branch without changing their unresolved
decisions. The plan's implementation baseline is refreshed from `2462bdc1` to
`7dcc544b`; the PRD's and architecture's historical "verified on 2026-11-23 /
HEAD a89e5fbb" statements are retained as the evidence they are.

This record does **not** approve D12 (refill model), D13 (bound clamp), D2 (first
concurrency scope), D1 (orchestrate input surface), D5–D10, F5 (the
`EXECUTION.md` §8 conflict), or F7 (advisory-lease mode parsing). Those remain
for their own stages or decisions. D3, D4 and D11 are already resolved in the
November 25 revision; this record does not reopen them.

## 3. Authorized implementation (MAOP-001 only)

1. Add `KindOrchestrate` and integrate the existing execution-lease helper.
2. Release the lease on success, failure and cancellation.
3. Attach existing `perf.WithUsage` accounting and enforce configured token
   budgets.
4. Create durable orchestration run evidence and `trace.json`.
5. Use a unique orchestration run identity that preserves task association and
   does not overwrite existing task attempts.
6. Record trace truncation explicitly.
7. Apply existing redaction controls before persistence and stdout.
8. Report the analysis-only, `N=1` execution limitation.
9. Update `docs/reference/PROJECT-STATUS.md` and `docs/plans/BACKLOG.md`.
10. Add focused regression tests and satisfy the MAOP-001 acceptance criteria.

Reuse the existing execution lease, run, runtrace, perf, redaction and
orchestration abstractions. Do not add a second scheduler, lifecycle authority,
parallel infrastructure, or a new orchestration framework.

## 4. Explicit exclusions

- Orchestration stays disabled by default.
- Existing `N=1` lease semantics are preserved.
- No `NextBatch`.
- No attempt-attribution migration or `AppendAttempt`.
- No multi-unit execution.
- No `router.Decide`, `adaptiveroute`, JEV or semantic-routing behavior change.
- No MAOP-002–MAOP-005 implementation.
- No weakening or bypassing an existing SOP gate.
- No unrelated specification change.
- F5 and D12/D13 are not resolved by this record.
- F7 mode parsing is deferred to MAOP-002; MAOP-001 may reuse the helper's
  existing `N=1` advisory logging.

## 5. Verification obligations

- Focused tests for lease refusal/release, run and trace on failure, usage
  attribution, disabled behavior, unique run identity, truncation and redaction.
- Required repository gates: build, focused tests, `go vet`, and the configured
  security gates.
- A focused implementation PR with the established review workflow.
- No merge without separate operator approval.

## 6. Signature

```md
Operator: Tom Tran (designated approver)
Date: 2026-12-07
Scope: MAOP-001 only
Authorized: yes
MAOP-002–MAOP-005: not authorized
Decision memory id: 644f724ad038b94840d393c6ddd6f04e9be3358c355bbc64bccc49adf5d521ba
```
