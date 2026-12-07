# MAOP-003 operator authorization record

**Status: APPROVED — MAOP-003 ONLY. MAOP-004–MAOP-005 remain unauthorized.**
Authorized by the operator (Tom Tran, the project's designated approver in
`.agent-sdlc/config.yaml`) on 2026-12-07.

This record authorizes the read-only operator-visibility implementation in
[`PLAN-MULTI-AGENT-ORCHESTRATION.md`](PLAN-MULTI-AGENT-ORCHESTRATION.md)
§ MAOP-003. It authorizes no lifecycle, attempt, routing, or execution change.

## 1. Authorization evidence

| Item | Value |
| --- | --- |
| Baseline | `origin/main` `b4b0c5f7`, 2026-12-07 |
| MAOP-001 | merged as `bc50f333` |
| MAOP-002 | merged as `b4b0c5f7` |
| Decision | **D10 approved** (operator visibility) |
| Decision mechanism | `sop memory add`, scope `architecture` |
| Decision memory source | `operator:maop-003-2026-12-07` |
| Decision memory id | `446ea8b09b6bbf0161f787184eddadffeeac146caabf84a02d476cdc820c1a15` |
| Decision memory storage | Machine-local `.agent-sdlc/context/decisions.json`; not committed |

## 2. Approved implementation

1. Extend `sop status --detailed` with workflow identity, work units,
   dependencies, attempt attribution, and blocked reasons.
2. Extend `sop report` and the existing trace report to expose orchestration
   graph information using `runtrace.ReconstructOrchestrationGraph`.
3. Render the authoritative `internal/domain` task status separately from
   analysis and worker attempt outcomes.
4. Identify blocking predecessors through existing dependency-resolution
   semantics.
5. Expose persisted worker, role, provider, model, attempt identity, and timing
   information where available.
6. Report missing or unavailable evidence explicitly; never synthesize
   timestamps or outcomes.
7. Preserve redaction before rendering.
8. Update applicable documentation and focused regression tests.

## 3. Mandatory invariants

- Reporting is read-only.
- Reporting must not modify task status, attempts, lifecycle state, or routing.
- Analysis success is never represented as implementation completion.
- Analysis failure is never represented as a lifecycle blocker unless
  authoritative dependency state establishes that blocker.
- `internal/domain` remains the sole lifecycle authority.
- Existing default CLI behavior and backward compatibility are preserved.
- Legacy records with missing attribution render explicit unavailable evidence.
- No new scheduler, graph engine, database table, or reporting framework.
- No MAOP-004 or MAOP-005 implementation.
- No routing, `adaptiveroute`, JEV or semantic-routing change.
- No default-on orchestration.

## 4. Verification obligations

- Workflow graph reconstruction and blocking predecessor tests.
- Domain status versus attempt outcome separation.
- Multiple attempts and worker attribution.
- Legacy record compatibility.
- Missing/truncated evidence.
- Sensitive-data redaction.
- Read-only reporting.
- Existing serial behavior and backward compatibility.
- Required repository gates and a focused implementation PR.

## 5. Signature

```md
Operator: Tom Tran (designated approver)
Date: 2026-12-07
Scope: MAOP-003 only
Authorized: yes
MAOP-004–MAOP-005: not authorized
Decision memory id: 446ea8b09b6bbf0161f787184eddadffeeac146caabf84a02d476cdc820c1a15
```
