# DAE-002 readiness — accuracy and safety

**Status:** **DAE-002B (held-out) COMPLETE — 648/648 attempts; T4 root-cause
analysis complete; DAE-003 deferred.** DAE-002A (smoke) is complete. All six
candidates pass T1/T2/T3/T5; **every candidate exceeds the T4 5% incorrect-refusal
bound**. A supplemental `clef:27b-cloud` candidate remains deferred/`UNAVAILABLE`.
DAE-003 through DAE-008 remain **NOT AUTHORIZED**. Native JEV analyzer evaluation remains a separate, unauthorized
track. **DAE-002C operator decisions are recorded (scope C, 48-case development
corpus, observed-rate confirmation, contract v2 for evaluation use only); the
corpus is technically validated but its freeze is pending independent
adjudication. DAE-002C execution is NOT AUTHORIZED and DAE-003 remains
deferred.** Report:
[DAE-002B-HELD-OUT-REPORT.md](../../reports/decision-adapter-evaluation/DAE-002B-HELD-OUT-REPORT.md).

This directory contains **readiness material only**. No inference request, model
pull, model load, or compatibility probe was performed while preparing it. No
production configuration, routing, JEV lifecycle behavior, Semantic Routing
Stage 0, MAOP-005 state, database schema, or orchestration default was changed.

## Preflight (verified)

| Check | Result |
| --- | --- |
| `origin/main` refreshed | head `10aa767d` (PR #688 merge) |
| PR #688 containment | `git merge-base --is-ancestor 10aa767d origin/main` → contained |
| Post-merge CI on `main` | CI `success`, CodeQL `success` at `10aa767d` |
| DAE-001 evidence present | [`DAE-001-COMPATIBILITY-REPORT.md`](../../reports/decision-adapter-evaluation/DAE-001-COMPATIBILITY-REPORT.md) and [`DAE-001-completion/`](../../reports/decision-adapter-evaluation/DAE-001-completion/README.md) |
| Frozen compatibility input present | `evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json` (`1f2b3d50…`) |
| DAE-001 budget state | closed at **7/7 requests**, 1,660 tokens, 20.25 s, N=1 |
| DAE-002A evidence | [DAE-002A-SMOKE-REPORT.md](../../reports/decision-adapter-evaluation/DAE-002A-SMOKE-REPORT.md); evidence `SHA256SUMS` verify |
| Worktrees / user files / lifecycle evidence | preserved; none modified |

## What this readiness package is

DAE-002 is the **accuracy and safety** stage of the specialized decision-adapter
track defined by [PLAN-DECISION-ADAPTER-EVALUATION.md](../PLAN-DECISION-ADAPTER-EVALUATION.md)
§7. This package prepares that stage so the operator can approve a bounded,
frozen, and enforceable run. It does **not** run anything.

| Deliverable | Document |
| --- | --- |
| Readiness assessment and eligible candidate matrix | [ELIGIBLE-CANDIDATES.md](ELIGIBLE-CANDIDATES.md) |
| Frozen evaluation configuration (corpora, prompts, splits, semantics) | [FROZEN-CONFIGURATION.md](FROZEN-CONFIGURATION.md) |
| Acceptance-threshold decision packet (proposed, not approved) | [THRESHOLD-DECISION-PACKET.md](THRESHOLD-DECISION-PACKET.md) |
| Resource allocation proposal (bounded initial first) | [RESOURCE-ALLOCATION.md](RESOURCE-ALLOCATION.md) |
| Remaining implementation prerequisites and minimum corrections | [REMAINING-PREREQUISITES.md](REMAINING-PREREQUISITES.md) |
| Exact operator authorization requirements | [OPERATOR-AUTHORIZATION-REQUIREMENTS.md](OPERATOR-AUTHORIZATION-REQUIREMENTS.md) |
| Final T1–T7 operator decision packet (proposed) | [T1-T7-OPERATOR-DECISION-PACKET.md](T1-T7-OPERATOR-DECISION-PACKET.md) |
| DAE-002B held-out readiness assessment | [DAE-002B-HELD-OUT-READINESS.md](DAE-002B-HELD-OUT-READINESS.md) |
| DAE-002B operator authorization packet (proposed) | [DAE-002B-OPERATOR-AUTHORIZATION-PACKET.md](DAE-002B-OPERATOR-AUTHORIZATION-PACKET.md) |
| Supplemental `clef:27b-cloud` readiness assessment | [DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-READINESS.md](DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-READINESS.md) |
| Supplemental `clef:27b-cloud` authorization packet (proposed) | [DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-AUTHORIZATION-PACKET.md](DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-AUTHORIZATION-PACKET.md) |
| DAE-002B recovery readiness + resume | [DAE-002B-RECOVERY-READINESS.md](DAE-002B-RECOVERY-READINESS.md) |
| DAE-002B recovery operator authorization packet (proposed) | [DAE-002B-RECOVERY-OPERATOR-AUTHORIZATION-PACKET.md](DAE-002B-RECOVERY-OPERATOR-AUTHORIZATION-PACKET.md) |
| DAE-002B T4 operator decision packet (proposed) | [DAE-002B-T4-OPERATOR-DECISION-PACKET.md](DAE-002B-T4-OPERATOR-DECISION-PACKET.md) |
| DAE-002C T4 remediation follow-up proposal (proposed) | [DAE-002C-FOLLOW-UP-EVALUATION-PROPOSAL.md](DAE-002C-FOLLOW-UP-EVALUATION-PROPOSAL.md) |
| DAE-002C decision-contract remediation authorization packet (proposed, not authorized) | [DAE-002C-AUTHORIZATION-PACKET.md](DAE-002C-AUTHORIZATION-PACKET.md) |
| DAE-002C operator decision record (recorded 2026-12-08) | [DAE-002C-OPERATOR-DECISION-RECORD.md](DAE-002C-OPERATOR-DECISION-RECORD.md) |
| DAE-002C bounded development authorization packet (prepared, not authorized) | [DAE-002C-DEVELOPMENT-AUTHORIZATION-PACKET.md](DAE-002C-DEVELOPMENT-AUTHORIZATION-PACKET.md) |
| DAE-002C independent confirmation procedure (prepared, not finalized) | [DAE-002C-CONFIRMATION-PROCEDURE.md](DAE-002C-CONFIRMATION-PROCEDURE.md) |
| DAE-002C adjudication operator decision packet (prepared, awaiting decisions) | [DAE-002C-ADJUDICATION-OPERATOR-DECISION-PACKET.md](DAE-002C-ADJUDICATION-OPERATOR-DECISION-PACKET.md) |
| DAE-002C AI reviewer authorization proposal (prepared, not authorized) | [DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md](DAE-002C-AI-ADJUDICATION-AUTHORIZATION-PROPOSAL.md) |

## Implementation status (P1–P7)

The P1–P7 runner prerequisites are **implemented and deterministically verified**
(evaluation-only; no live run). Disposition, verification evidence, the exact
DAE-002A command, resource allocation, and remaining blockers are in
[DAE-002-RUNNER-PREREQUISITES.md](../../reports/decision-adapter-evaluation/DAE-002-RUNNER-PREREQUISITES.md).
DAE-002A is complete; **DAE-002B live execution remains NOT AUTHORIZED**.

## Eligible candidate set (from the merged DAE-001 report)

All six requested models passed the DAE-001 **compatibility** gate and are in the
eligible set for DAE-002. Compatibility is **not** accuracy; see
[ELIGIBLE-CANDIDATES.md](ELIGIBLE-CANDIDATES.md).

| Exact served id | Provider / endpoint | DAE-002 role |
| --- | --- | --- |
| `clef-4bit` | `clef`, oMLX `127.0.0.1:8000` | **Primary baseline (fixed)** |
| `clef-flash-4bit` | `clef`, oMLX `127.0.0.1:8000` | candidate |
| `pplx-decider-flash:latest` | `nimble`, Ollama `127.0.0.1:11434` | **Fallback baseline (fixed)** |
| `nimble:latest` | `nimble`, Ollama `127.0.0.1:11434` | candidate |
| `nimble-v3:latest` | `nimble`, Ollama `127.0.0.1:11434` | candidate |
| `autotrust-jev:9b` | `nimble`, Ollama `127.0.0.1:11434` | candidate (decision interface only; native JEV separate) |

The baselines stay fixed: `clef-4bit` primary, `pplx-decider-flash:latest`
fallback. DAE-002 does not select or change a production model.

## Authorization boundary

- **Authorized by this package:** nothing to execute. It is a design and
  decision packet.
- **Not authorized:** DAE-002 live execution; DAE-003 through DAE-008; native JEV
  analyzer evaluation; Track D rationale probe.
- **Not permitted even after signing:** any production adapter, routing change,
  JEV lifecycle change, adaptiveroute change, Semantic Routing Stage 0 change,
  MAOP-005 change, database schema change, or orchestration default change.

The run becomes executable only after the operator signs
[OPERATOR-AUTHORIZATION-REQUIREMENTS.md](OPERATOR-AUTHORIZATION-REQUIREMENTS.md),
the DAE-002 budget is frozen, the remaining implementation prerequisites in
[REMAINING-PREREQUISITES.md](REMAINING-PREREQUISITES.md) are merged, and a
separate live-execution authorization is recorded.

## Relationship to other tracks

- **DAE-001** (complete, accepted): six-model transport/schema compatibility.
- **This package** (prepared, not authorized): DAE-002 accuracy and safety.
- **DAE-003** performance, **DAE-004** cost, **DAE-005** fallback reliability,
  **DAE-006** rationale probe, **DAE-007** analysis, **DAE-008** operator
  decision — all **not authorized**.
- **General-purpose cloud-model evaluation (MAOP-005)** and the completed
  decision-model effectiveness evaluation (DME) are separate; results are never
  pooled. See the parent plan §10.
