# Cloud model evaluation pack

Status: **CLOSED — campaign complete 2026-12-08. Qualification: NO FINALIST;
production baseline retained; Stage 3 cancelled.** This folder supports
[PLAN-CLOUD-MODEL-EVALUATION.md](../PLAN-CLOUD-MODEL-EVALUATION.md).

## Final disposition (2026-12-08)

| Stage | Executions | Accepted | Outcome |
| --- | --- | --- | --- |
| Stage 1 (smoke + remediation) | 27 attempts | 0/7 D1, 5/7 D3, 2/7 D5 | complete; D1 is not comparable across harness revisions |
| Stage 2 (screening) | 84 | 37 | complete; found the D1 scope and D7 verdict corpus defects |
| Stage 2B (corrected screening) | 24 | 21 | complete; remediation validated (D1 11/12, D7 10/12) |
| Stage 3 (held-out) | — | — | **CANCELLED / NOT AUTHORIZED** |

**NO FINALIST.** No candidate passed every frozen hard gate; the remaining
blockers are instruction adherence (five candidates) and structured output/tool
success (`gpt-oss`). Cumulative campaign: 135 attempts, 696 requests, 2,242,264
token upper bound, $1.1936, 29m 57s, zero observed security or lifecycle
violations across 108 live executions. No production model default, routing rule,
`.env`, schema, decision-adapter, JEV, MAOP-005, or orchestration setting changed.

Final records: [CLOUD-MODEL-EVALUATION-STAGE2B.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE2B.md)
(report and lessons), [AUTHORIZATION-PACKET.md](AUTHORIZATION-PACKET.md) §20
(disposition and accounting), [STAGE2B-CORPUS-QUALIFICATION.md](STAGE2B-CORPUS-QUALIFICATION.md)
(independent qualification).

The status lines inside the documents below describe the moment they were written;
§20 of the packet and the Stage 2B report supersede them. Additional corrective
campaigns are not authorized, and methodology changes are deferred to a separate
future evaluation.

This pack is deliberately parallel to `docs/plans/MAOP-005-CAMPAIGN/` in structure so
the operator can compare two proposals on the same terms. The two campaigns are
independent: separate corpora, separate authorization, separate conclusions.

| Document                                                   | Purpose                                                                                   |
| ---------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| [CORPUS.md](CORPUS.md)                                     | Frozen synthetic corpus proposal: fixtures, workloads, expected outcomes, freeze protocol |
| [RUBRICS.md](RUBRICS.md)                                   | Per-dimension binary and weighted acceptance rubrics                                      |
| [HARNESS.md](HARNESS.md)                                   | Harness design composed from existing SOP infrastructure                                  |
| [COMPATIBILITY-MATRIX.md](COMPATIBILITY-MATRIX.md)         | Verified and unverified per-model compatibility facts                                     |
| [BUDGETS.md](BUDGETS.md)                                   | Stage request, token, time, and monetary budgets with formulas                            |
| [ADVANCEMENT-CRITERIA.md](ADVANCEMENT-CRITERIA.md)         | Predeclared exclusion, advancement, and statistical rules                                 |
| [AUTHORIZATION-PACKET.md](AUTHORIZATION-PACKET.md)         | Operator authorization request and stop conditions                                        |
| [REPORT-FORMAT.md](REPORT-FORMAT.md)                       | Proposed final report, including Pareto and per-responsibility tables                     |
| [IMPLEMENTATION-READINESS.md](IMPLEMENTATION-READINESS.md) | Implemented harness, deterministic verification evidence, and remaining blockers          |
| [STAGE1-COMMANDS.md](STAGE1-COMMANDS.md)                   | Exact Stage 1 preflight and execution commands (authorization required)                   |
| [STAGE1-D1-RECOVERY.md](STAGE1-D1-RECOVERY.md)             | Revision-2 corpus, corrected ledger, and the Stage 1 recovery matrix                      |
| [STAGE1-LANEA-REMEDIATION.md](STAGE1-LANEA-REMEDIATION.md) | Lane A validation, usage recovery, and accounting remediation                             |
| [STAGE2-READINESS.md](STAGE2-READINESS.md)                 | Stage 2 screening contract, matrix, budgets, and commands                                 |
| [STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md](STAGE1-D1-UNIFORM-RERUN-PROPOSAL.md) | Optional uniform D1 rerun (declined)                                      |
| [STAGE2B-REMEDIATION-AND-STAGE3-PROPOSAL.md](STAGE2B-REMEDIATION-AND-STAGE3-PROPOSAL.md) | Corpus revision 4 proposal that led to the remediation         |
| [STAGE2B-CORPUS-QUALIFICATION.md](STAGE2B-CORPUS-QUALIFICATION.md) | Independent qualification of revision 4                             |

## Order of operations

1. Operator reviews this pack and signs the authorization packet for **planning only**
   (this PR). No model call.
2. A separate implementation PR materializes the corpus fixtures, freezes their
   hashes, and implements the two thin lanes over existing packages. It does not
   execute a model.
3. Operator separately authorizes **Stage 1**, then **Stage 2**, then **Stage 3**.
   Each stage has its own budget and stop conditions.
4. The final report is written only after Stage 3 and only with operator authorization.

## Verification

This pack adds documentation only. The planning pass ran these checks; re-run them to
reproduce (the diff does not attest the results):

```bash
bash scripts/checks/check-doc-links.sh   # expected: broken links: 0
TMPDIR=/tmp/sopchk make check-fast        # expected: all packages ok, build ok
sop review                                # expected: no blocking findings
```

No model evaluation was executed. Results are not attested by the diff; run the
commands to verify them in your checkout.

## Non-negotiables

- No silent model substitution.
- No unavailable usage counted as zero.
- No credit for skipped work.
- No candidate as sole judge of its own output.
- No security or lifecycle violation offset by a higher capability score.
- No change to CLEF, Pplx, routing, JEV, adaptive routing, Semantic Routing Stage 0,
  MAOP-005, schema, or orchestration defaults.
