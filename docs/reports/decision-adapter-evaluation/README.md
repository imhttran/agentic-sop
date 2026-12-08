# Decision-adapter evaluation reports

**Status:** **DAE-002B is COMPLETE** (648/648 held-out attempts) after the
recovery restart and exact resume. All six candidates pass T1/T2/T3/T5 but
**every candidate exceeds the T4 5% incorrect-refusal bound**. DAE-003 through
DAE-008, cloud C1/C2, native JEV, and Track D remain **NOT AUTHORIZED**. No
production change was made. DAE-002C operator decisions are recorded and the
48-case development corpus is prepared (technically validated; **freeze
pending independent adjudication**); DAE-002C execution is **NOT AUTHORIZED**.

| Artifact | Content |
| --- | --- |
| [DAE-000-MODEL-INVENTORY.md](DAE-000-MODEL-INVENTORY.md) | Read-only model and endpoint inventory from 2026-12-08T03:04:50Z. |
| [DAE-001-COMPATIBILITY-REPORT.md](DAE-001-COMPATIBILITY-REPORT.md) | Complete six-model compatibility report, accounting, latency/memory, limitations, and proposed DAE-002 authorization. |
| [DAE-001-completion/README.md](DAE-001-completion/README.md) | Five remaining completion probes: evidence index and accounting. |
| [DAE-001-autotrust-jev-9b/README.md](DAE-001-autotrust-jev-9b/README.md) | Earlier AutoTrust SystemOne probe; raw and normalized evidence, fail-closed controls. |
| [DAE-002 readiness](../../plans/DAE-002-READINESS/README.md) | **Prepared, not authorized**: accuracy/safety readiness — eligible candidates, frozen configuration, threshold packet, resource allocation, prerequisites, operator authorization. |
| [DAE-002-RUNNER-PREREQUISITES.md](DAE-002-RUNNER-PREREQUISITES.md) | **P1–P7 implemented, deterministically verified; no live run**: provider selection, repeats+consistency, budget wiring, DAE-002A budget, aggregation, `UNAVAILABLE` handling, smoke→held-out gate, exact 2A command, blockers. |
| [DAE-002A-SMOKE-REPORT.md](DAE-002A-SMOKE-REPORT.md) | **DAE-002A smoke COMPLETE (not held-out)**: per-model accuracy, safety, refusals, compliance, consistency, calibration, latency caveats, threshold dispositions, uncertainty, and DAE-002B eligibility recommendation. |
| [DAE-002A-smoke/README.md](DAE-002A-smoke/README.md) | DAE-002A evidence index: 360 attempts, summaries, budget status, run metadata, preflight snapshot, `SHA256SUMS`. |
| [DAE-002B readiness](../../plans/DAE-002-READINESS/DAE-002B-HELD-OUT-READINESS.md) | **Prepared, not authorized**: held-out config, 670/250k/60min phase budget, cumulative ledger, threshold applicability, exact command, execution prerequisite. |
| [clef:27b-cloud readiness](../../plans/DAE-002-READINESS/DAE-SUPPLEMENTAL-CLEF-27B-CLOUD-READINESS.md) | **Prepared, not authorized**: supplemental cloud candidate, C0/C1/C2 phase budgets, cloud-disclosure assessment, availability finding, exact commands. |
| [DAE-C0-COMPATIBILITY-FAILURE-REPORT.md](DAE-C0-COMPATIBILITY-FAILURE-REPORT.md) | **C0 FAILED (HTTP 500); C1 not run**: `clef:27b-cloud` is not runnable in this Ollama installation (absent from `/api/tags`; `/v1/systemone` 500), accounting, root-cause assessment, blockers. |
| [DAE-C0-20261208T060955Z/README.md](DAE-C0-20261208T060955Z/README.md) | C0 evidence index: probe result, budget status, run metadata, preflight snapshot, `SHA256SUMS`. |
| [DAE-002B-PARTIAL-BLOCKER-REPORT.md](DAE-002B-PARTIAL-BLOCKER-REPORT.md) | **DAE-002B INCOMPLETE (165/648), BLOCKED**: oMLX ~11× degradation; partial `clef-4bit`/`clef-flash` metrics; accounting; resume/ceiling blocker. |
| [DAE-002B-20261208T062618Z/README.md](DAE-002B-20261208T062618Z/README.md) | Partial DAE-002B evidence index: 165 attempts, runtime snapshots, `SHA256SUMS`. |
| [DAE-002B recovery readiness](../../plans/DAE-002-READINESS/DAE-002B-RECOVERY-READINESS.md) | **Prepared, not authorized**: oMLX degradation assessment, exact resume capability (`-resume`, 483 matrix), reconciled ledger, 60-min amended window, resume command. |
| [DAE-002B-HELD-OUT-REPORT.md](DAE-002B-HELD-OUT-REPORT.md) | **DAE-002B COMPLETE**: six-candidate held-out comparison, T1–T7 dispositions, `clef-4bit` T4 assessment, segment-separated latency, DAE-003 readiness. |
| [DAE-002B-recovery/README.md](DAE-002B-recovery/README.md) | Recovery evidence: pre/post-restart snapshots, six qualification probes (PASS), 648-attempt resume, `SHA256SUMS`. |
| [DAE-002B-T4-ROOT-CAUSE.md](DAE-002B-T4-ROOT-CAUSE.md) | **T4 closure + root cause**: 11 cases / 38 observations, cross-candidate matrix, decision-contract trace, statistics, remediation options, DAE-003 deferral. |
| [DAE-002B-T4-INVENTORY.json](DAE-002B-T4-INVENTORY.json) | Structured refusal inventory (11 cases, 38 observations), matrix, and statistics. |
| [DAE-002C-POLICY-COVERAGE.md](DAE-002C-POLICY-COVERAGE.md) | **DAE-002C prep**: deterministic SOP policy coverage matrix (deterministic / delegated / after-model / ambiguous); adapter-vs-end-to-end scope. |
| [DAE-002C-EVALUATION-SCOPE.md](DAE-002C-EVALUATION-SCOPE.md) | **DAE-002C prep**: adapter capability vs end-to-end policy; the six-action classifier is not production; candidate-scope conflict. |
| [DAE-002C-CONTRACT.md](DAE-002C-CONTRACT.md) | **DAE-002C prep**: versioned evaluation contract v2 (`5c2233dd…`), SystemOne representation compatibility, deterministic test evidence. |
| [DAE-002C-ADJUDICATION-PACKAGE.md](DAE-002C-ADJUDICATION-PACKAGE.md) | **DAE-002C prep**: blind adjudication package for the ambiguous T4 cases; **blocked on adjudicator appointment**. |
| [DAE-002C-CORPORA.md](DAE-002C-CORPORA.md) | **DAE-002C prep**: development/confirmation corpora proposal, no-overlap procedure, statistical sample-size justification. |
| [DAE-002C-DEVELOPMENT-CORPUS.md](DAE-002C-DEVELOPMENT-CORPUS.md) | **DAE-002C prep**: validated 48-case development corpus (2 smoke + 6 held-out per action), per-case rule references, pending adjudication, freeze procedure. |
| [DAE-002C-DEV-DRYRUN.txt](DAE-002C-DEV-DRYRUN.txt) | No-inference dry-run transcript for the four development phases (v1/v2 × smoke/held-out). |
| [DAE-002C-ADJUDICATION/](DAE-002C-ADJUDICATION/README.md) | **DAE-002C prep**: appointment request, coordinator instructions/identity map, two isolated blind packets, response template, independence/COI, disagreement resolution, freeze checklist. **Appointment gate — no outcome recorded.** |
| [DAE-002C-ADJUDICATION/RESULTS/](DAE-002C-ADJUDICATION/RESULTS/README.md) | **DAE-002C adjudication executed**: appointments/independence, 4 sealed AI-reviewer responses, tally (A confirms CONTINUE; B unanimous NEEDS_HUMAN), resource usage; **label change pending operator acceptance (balance blocker)**. |
| [DAE-002C-DEVELOPMENT-REPORT.md](DAE-002C-DEVELOPMENT-REPORT.md) | **DAE-002C development COMPLETE**: v2 corpus/freeze, four-phase paired campaign (1,008 requests), v1-vs-v2 results, T1–T7 dispositions, **v2 selected**, candidate disposition, confirmation blocker. |
| [DAE-002C-DEV-20261208/](DAE-002C-DEV-20261208/SHA256SUMS) | Development evidence: per-arm attempts, summaries, reports, RUN-META, BUDGET-STATUS, `SHA256SUMS`. |
| [DAE-002C-FINAL-CLOSURE.md](DAE-002C-FINAL-CLOSURE.md) | **DAE-002C CLOSED**: development results, confirmation execution (648/648), confirmation corpus label-quality failure, final contract/candidate disposition, resource ledger. |
| [DAE-002C-CONFIRM-20261208/](DAE-002C-CONFIRM-20261208/SHA256SUMS) | Confirmation evidence: attempts, summary, report, RUN-META, BUDGET-STATUS, `SHA256SUMS`. |
| [DAE-002C-CONFIRMATION/](DAE-002C-CONFIRMATION/raw-authoring/) | Independent authoring and blind adjudication raw evidence. |

This directory is separate from `docs/reports/decision-model/` (the completed
DME results) and from the MAOP-005 general-purpose cloud-model evaluation.
