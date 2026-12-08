# MAOP-005 — Implementation readiness assessment

Status: **read-only assessment and evaluation design; MAOP-005 is not
authorized.** This document changes no production code, routing, JEV, adaptive
routing, Semantic Routing Stage 0, schema, or default. It does not execute the
evaluation.

Baseline: `origin/main` `4ff0f1df`, 2026-12-08.

Sources:

- [`PLAN-MULTI-AGENT-ORCHESTRATION.md`](PLAN-MULTI-AGENT-ORCHESTRATION.md) § MAOP-005.
- [`PRD-MULTI-AGENT-ORCHESTRATION.md`](../requirements/PRD-MULTI-AGENT-ORCHESTRATION.md) MAO-012, D6.
- [`MAOP-004-FINAL-ACCEPTANCE.md`](MAOP-004-FINAL-ACCEPTANCE.md).
- [`multi-agent-orchestration.md`](../architecture/multi-agent-orchestration.md).
- [`EXECUTION.md`](../specs/EXECUTION.md) §8.
- Existing code: `internal/orchadopt`, `internal/cli/gate.go`, `internal/eval`,
  `sop eval`, `internal/perf`, `internal/runtrace`, schema-8 attempts,
  `internal/worktreeevidence`.

## 1. MAOP-004 closure (preflight)

| Item | State |
| --- | --- |
| `origin/main` | `4ff0f1df` |
| PR #663 (MAOP-004D) | Merged `05d240db`; post-merge 19/19 |
| PR #664 (004D fix) | Merged `4ff0f1df` |
| Final acceptance matrix | Accurate; baseline updated to `4ff0f1df` |
| D2 (serial mutating) / D5 (no integration) | Remain in force; not reopened |

MAOP-004 is closed for the approved scope. The deferred items in
`MAOP-004-FINAL-ACCEPTANCE.md` §D are explicit scope decisions, not unmet criteria.

## 2. Implementation inventory (what exists)

| Capability | Location | Relevance to MAOP-005 |
| --- | --- | --- |
| Deterministic adoption gate | `internal/orchadopt`; `sop gate orchestration` | Safety/cost gate; 12 deterministic dimensions; returns REJECT; explicitly marks wall-clock and token cost unmeasured |
| Offline trace evaluation | `internal/eval`, `sop eval DIR`, `evals/` | Evaluates a run's `trace.json` against frozen expectations (quality/behavior), not cross-arm benefit |
| Time/stage/token accounting | `internal/perf` (`Task`, `Run`, `Tokens`, `Usage`) | Wall-clock by stage and token usage by model |
| Structured traces | `internal/runtrace` | Worker runs, orchestration events, truncation, termination |
| Attempt attribution | SQLite `task_attempts` (schema 8) | Work unit, capability, role, provider/model, outcome, timings, worktree, evidence |
| Evidence archives | `internal/worktreeevidence` | Per-work-unit archive identity; preservation/verification |
| Reporting | `sop report`, `sop status --detailed`, `sop approvals` | Parked claims, attempts, evidence, operator actions |
| Orchestration opt-in | `orchestration.enabled`, `orchestration.mutating_worktrees` | Default off; the arms are opt-in |

## 3. Reusable evaluation infrastructure

- **`orchadopt.Evaluate` / `sop gate orchestration`** — deterministic, model-free,
  comparable over a fixed corpus. It is the **safety/cost gate**, not a benefit
  benchmark. Reuse its metric vocabulary and corpus shape; do not extend it into a
  benefit claim.
- **`internal/eval` + `evals/`** — frozen expectations over a trace: quality,
  verification, termination, orchestration sequences. Reuse to score each run's
  behavior against the same frozen criteria per arm.
- **`perf.Run`/`perf.Task`** — per-run/per-task wall-clock, stages, tokens by model,
  unreported-call counts. The primary latency/token source.
- **`runtrace`** — worker/provider/model/locality, start/complete, accepted/rejected,
  truncation. The primary concurrency/attribution source.
- **Schema 8 attempts** — per-work-unit claim, outcome, failure code, worktree,
  evidence. The primary arm-B/arm-C attribution source.
- **`worktreeevidence`** — archive identity and integrity for workspace/evidence
  overhead and preservation checks.

## 4. Distinguishing the gate from measured benefit

- **`sop gate orchestration`** is a safety/cost gate. It may reject a candidate; it
  must never justify concurrency. It reports wall-clock and token cost as
  **not measured**.
- **MAOP-005 benefit measurement** is a separate, operator-approved study that
  records a named workload, provider/model, budget, and repetitions, and reports
  elapsed time, tokens, quality, failures, and operator effort.
- "Not measured" is never presented as a benefit. No default flips on an
  unmeasured dimension.

## 5. Missing instrumentation (honest gaps)

1. **Cross-arm measurement runner.** There is no single command that runs a frozen
   corpus under arms A/B/C and emits a comparable record. A non-production harness
   (script or `docs/`-scoped tooling) is needed.
2. **Arm-B token and trace persistence.** The analysis path
   (`internal/cli/drive.go` -> `driveAnalysisWaves`) attaches an in-memory
   `perf.Usage` to its context but never exports it, writes run metrics, or writes a
   run trace; its persisted attempts carry outcomes and wave-level timings, not token
   totals or orchestration traces. A worksheet around the existing command therefore
   **cannot** recover arm-B token or `sop eval` trace evidence. Closing this needs a
   separately authorized instrumentation change (persist `perf.Run` and a trace on
   the analysis path) or an alternative capture (provider-side usage logs).
3. **Operator-effort capture for arm C.** Manual integration and operator
   verification are human work; a timer/worksheet and an operator log are needed.
4. **Cost model.** `perf` records tokens but not pricing; a cost table must be
   supplied per provider/model and dated.
5. **Endpoint saturation/memory pressure.** No built-in probe; the study must
   record observed latency/errors and host memory, or use an external monitor.
6. **Warm/cold cache control.** No first-class switch; the protocol must define the
   cache state and record it from the environment.

## 6. Proposed evaluation arms

| Arm | Configuration | Notes |
| --- | --- | --- |
| **A** | Existing serial SOP execution (`orchestration.enabled: false`) | Control |
| **B** | `orchestration.enabled: true`, `sop run --parallel-units N` (non-mutating analysis) | Worker completion + analysis outcomes |
| **C** | `orchestration.enabled: true`, `orchestration.mutating_worktrees: true` | Serial isolated mutating worker; **worker claim ≠ lifecycle completion** |

**Comparison rules.**

- A vs B: matched non-mutating analysis workloads; compare latency, tokens,
  analysis quality, failure containment.
- A vs C: matched implementation tasks; compare **end-to-end** time-to-authoritative-
  completion, including the operator's manual integration and verification, not
  the worker's wall-clock alone.
- Do not compare B and C outcomes as equivalent: B is analysis-only and never
  completes implementation; C produces an unintegrated claim that requires manual
  integration.
- Report each comparison separately. Never present worker latency as operational
  benefit.

## 7. Proposed protocol

- **Corpus.** A frozen set of representative tasks with deterministic acceptance
  checks: (a) non-mutating analysis tasks for A/B, (b) small implementation tasks
  with objective tests for A/C. Synthetic or explicitly authorized workloads only.
- **Eligibility/exclusion.** Predeclare: tasks with configured validation, no
  external side effects, no network secrets, reproducible from a pinned base
  commit. Excluded: tasks requiring human credentials, flaky tests, and tasks whose
  acceptance cannot be checked deterministically.
- **Frozen acceptance criteria.** Each task's acceptance criteria and validation
  commands are frozen before the run and applied identically to every arm.
- **Independent quality assessment.** A human (or an independent reviewer
  procedure) scores each result against the frozen criteria without seeing the arm.
  The worker's self-report is never the quality verdict.
- **Configurations.** Arm A/B/C as above; `execution.lease: required` for any
  concurrent/opt-in run; model/provider pinned per arm; `mutating_worktrees` only
  for C.
- **Model/provider assignments.** Record provider, model, locality, and class for
  every call from `perf`/`runtrace`; keep them identical across arms where the
  comparison is meant to isolate concurrency.
- **Repetition and concurrency.** At least R repetitions per task per arm
  (predeclare R; suggest ≥5); N fixed per arm; no mid-run changes.
- **Warm/cold cache.** Predeclare and record warm vs cold caches (model, build,
  dependency); run each condition separately.
- **Budgets.** Token, wall-clock, and compute budgets per run; record exhaustion as
  an outcome, not a discard. Token totals are reported where persisted (arms A/C);
  arm B is **not measured** until the instrumentation gap is closed.
- **End-to-end latency/throughput.** From task start to authoritative completion
  (A), or to the last analysis outcome (B), or to verified integrated completion
  including operator time (C). Report p50/p95 and total corpus time.
- **Quality/acceptance rates.** Frozen-criteria pass rate, per arm.
- **Operator intervention/integration effort.** Count and time approvals, declines,
  manual integrations, and verification; never hide it inside "wall-clock".
- **Workspace/evidence overhead.** Worktree provisioning, evidence preservation, and
  archive verification time.
- **Failure containment/recovery.** Report failed, cancelled, parked, and
  unknown-outcome runs; do not exclude them.
- **Endpoint saturation/memory pressure.** Record observed latency/errors and host
  memory; note any saturation.
- **Security/lifecycle invariants.** No false `LOCAL_DONE`, no automatic integration,
  no concurrent mutating execution, sandbox/lease/single-writer intact.
- **Statistical limitations.** Small corpora and model nondeterminism limit
  inference; report confidence intervals or ranges, not a single point; state that
  results are workload-specific.
- **Predeclared thresholds.** Define benefit/adoption thresholds before running
  (see §9).

## 8. Resource requirements

- A pinned base commit and a frozen corpus with validation commands.
- Provider/model access and a token budget for R repetitions across arms.
- Operator time for arm-C integration/verification and independent quality scoring.
- A host with enough memory to observe arm-B concurrency (N bounded by
  `EffectiveActiveWorkers`).

## 9. Proposed acceptance thresholds (for operator approval)

Illustrative, to be fixed before the study:

- Arm B vs A: no regression in analysis quality; wall-clock and/or token efficiency
  improvement with non-overlapping ranges across repetitions.
- Arm C vs A: authoritative completion rate no worse; end-to-end time including
  operator integration improved, or a clear quality/containment benefit; no
  increase in false completion (must be zero).
- Adoption: keep `orchestration.enabled` false unless a recorded operator decision
  accepts a measured benefit for a named workload; the safety/cost gate remains.

## 10. Can the evaluation proceed without production changes?

- **Arm A:** yes. `sop run`, `sop report`, `perf`, and `runtrace` already record the
  needed evidence.
- **Arm B:** **not yet for token or trace metrics.** Wall-clock wave/attempt timings
  are persisted, but the analysis path discards its in-memory `perf.Usage` and
  writes no run metrics or trace, so token totals and `sop eval` trace scoring are
  unavailable. Arm B needs either a separately authorized instrumentation change
  (persist `perf.Run` and a trace on the analysis path) or an alternative capture
  (provider-side usage logs). Until then, arm-B token cost is **not measured** and
  only wall-clock/quality comparisons are available.
- **Arm C:** yes for evidence collection, but the end-to-end measurement requires
  **operator-in-the-loop timing** for manual integration and verification. No
  production code change is required; the operator procedure is the instrument.
- No production change is required to produce the record. A docs-scoped measurement
  template and, optionally, a non-production script would help.

## 11. Out of scope

- Executing the evaluation (this document authorizes nothing).
- MAOP-005 implementation beyond a recorded measurement.
- MAO-008, concurrent mutating execution, automatic integration, durable dispatch
  binding, multi-active resume.
- Default-on orchestration.
- Routing, JEV, adaptive routing, Semantic Routing Stage 0, or schema changes.
- Removing worktrees or parked work product.

## 12. Readiness conclusion

The evidence needed for a measured benefit study already exists (`perf`,
`runtrace`, schema-8 attempts, evidence archives, `sop eval`, and the deterministic
gate). The gaps are a non-production runner, an operator-effort protocol, a cost
table, and saturation/memory observation. The study can proceed without production
changes once the operator records the decisions in the
[decision packet](MAOP-005-OPERATOR-DECISION-PACKET.md). MAOP-005 remains
unauthorized until then.
