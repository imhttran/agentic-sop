# MAOP-005 campaign preparation

Status: **prepared, not authorized.** The campaign has not run. MAOP-005 remains
unauthorized until the operator signs the authorization packet and separately
authorizes the run.

- [CORPUS.md](CORPUS.md) — frozen analysis and implementation workloads, eligibility, equivalence gate.
- [PINNED-CONFIG.md](PINNED-CONFIG.md) — pinned provider/model/base and arm configurations.
- [MEASUREMENT-WORKSHEET.md](MEASUREMENT-WORKSHEET.md) — execution counts, columns, formulas, cache conditions.
- [INDEPENDENT-ASSESSMENT.md](INDEPENDENT-ASSESSMENT.md) — arm-blind quality scoring.
- [RESOURCE-ESTIMATES.md](RESOURCE-ESTIMATES.md) — executions, requests, tokens, runtime, operator effort.
- [CAMPAIGN-AUTHORIZATION-PACKET.md](CAMPAIGN-AUTHORIZATION-PACKET.md) — final authorization request, thresholds, stop conditions.

Corpus files live under `evals/maop-005/`. The M14 instrumentation that persists
analysis-path metrics and traces is a separate implementation PR.
