# Cloud model evaluation pack

Status: **planning approved; implementation present; execution not authorized.**
This folder supports [PLAN-CLOUD-MODEL-EVALUATION.md](../PLAN-CLOUD-MODEL-EVALUATION.md).
The corpus and harness are implemented and deterministically verified. No model
request has been made, and no model default, routing rule, `.env`, schema, or
orchestration setting is changed by this pack.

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
