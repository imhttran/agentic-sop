# Decision-adapter evaluation reports

**Status:** DAE-001 is **COMPLETE** (six-model compatibility). DAE-002–DAE-008
remain **NOT AUTHORIZED**. No accuracy, performance, fallback, or recommendation
result exists yet.

| Artifact | Content |
| --- | --- |
| [DAE-000-MODEL-INVENTORY.md](DAE-000-MODEL-INVENTORY.md) | Read-only model and endpoint inventory from 2026-12-08T03:04:50Z. |
| [DAE-001-COMPATIBILITY-REPORT.md](DAE-001-COMPATIBILITY-REPORT.md) | Complete six-model compatibility report, accounting, latency/memory, limitations, and proposed DAE-002 authorization. |
| [DAE-001-completion/README.md](DAE-001-completion/README.md) | Five remaining completion probes: evidence index and accounting. |
| [DAE-001-autotrust-jev-9b/README.md](DAE-001-autotrust-jev-9b/README.md) | Earlier AutoTrust SystemOne probe; raw and normalized evidence, fail-closed controls. |
| [DAE-002 readiness](../../plans/DAE-002-READINESS/README.md) | **Prepared, not authorized**: accuracy/safety readiness — eligible candidates, frozen configuration, threshold packet, resource allocation, prerequisites, operator authorization. |
| [DAE-002-RUNNER-PREREQUISITES.md](DAE-002-RUNNER-PREREQUISITES.md) | **P1–P7 implemented, deterministically verified; no live run**: provider selection, repeats+consistency, budget wiring, DAE-002A budget, aggregation, `UNAVAILABLE` handling, smoke→held-out gate, exact 2A command, blockers. |

This directory is separate from `docs/reports/decision-model/` (the completed
DME results) and from the MAOP-005 general-purpose cloud-model evaluation.
