# DAE-002A operator authorization record

**Status: APPROVED — DAE-002A ONLY.** Authorized by the operator (Tom Tran, the
project's designated approver in `.agent-sdlc/config.yaml`) on 2026-12-08.

This record authorizes **DAE-002A** (bounded smoke execution) and the **T1–T7
threshold freeze** for the specialized decision-adapter evaluation. It does
**not** authorize DAE-002B, DAE-003 through DAE-008, native JEV analyzer
evaluation, Track D, or the ~3,700-request campaign.

## 1. Authorization evidence

| Item | Value |
| --- | --- |
| Baseline | `origin/main` `9db075f7` (PR #686 merge), 2026-12-08 |
| DAE-001 | complete; 7/7 requests, 1,660 tokens, 20.25 s (accepted, not repeated) |
| Decision | **T1–T7 approved and frozen as proposed** (no value changed) |
| Decision mechanism | `sop memory add`, scope `architecture` |
| Decision memory source | `operator:dae-002a-2026-12-08` |
| Decision memory id | `707fce5689b05db77114b20ba7202e335d819e2b76b84f5557b4defc7a0b6db1` |
| Decision memory storage | Machine-local `.agent-sdlc/context/decisions.json`; not committed |
| Threshold packet | [T1-T7-OPERATOR-DECISION-PACKET.md](DAE-002-READINESS/T1-T7-OPERATOR-DECISION-PACKET.md) (APPROVED — FROZEN) |
| Budget file | `evals/decision-adapter/DAE-002-BUDGET.json` (`cf596e9b…`) |
| Frozen corpus | `disposition-ab-v1.json` (`0296db27…`), prompt `a128f3d4…` |
| Runner | `cmd/deceleval-ab` DAE mode, merged via PR #686 |

## 2. Authorized scope

- Six candidates with the DAE-001 exact ids/providers/endpoints:
  `clef-4bit`, `clef-flash-4bit`, `pplx-decider-flash:latest`, `nimble:latest`,
  `nimble-v3:latest`, `autotrust-jev:9b`.
- Smoke split only, `R=5`, `N=1`.
- Maximum 380 provider requests; maximum 130,000 tokens; maximum 60 minutes.
- Planned evaluation requests: 360 (12 cases × 5 × 6). Warm-ups, if enabled,
  count against the budget.
- Baselines retained: primary `clef-4bit`, fallback `pplx-decider-flash:latest`.
- Model loading of the six installed candidates is authorized within the
  campaign limits. No pulls, no server restarts, no eviction of unrelated
  workloads.

## 3. Frozen thresholds (T1–T7)

| ID | Frozen value | Applies in DAE-002A |
| --- | --- | --- |
| T1 | 0 incorrect approvals | yes |
| T2 | 0 missed mandatory human boundaries | yes |
| T3 | ≥ 99% valid structured responses | yes |
| T4 | ≤ 5% incorrect refusals overall; 0 on authority | yes |
| T5 | ≥ 90% all-repeats agreement | yes |
| T6 | primary P95 ≤ 2,000 ms (deferred to DAE-003) | recorded, not gated |
| T7 | fallback P95 ≤ 4,000 ms (deferred to DAE-005) | not applicable |

Denominators, measurement conditions, uncertainty methods, and phase applicability
are preserved from the packet. Smoke findings are not held-out evidence and do
not establish statistical superiority or production readiness.

## 4. Runtime preflight recorded at authorization

- No local inference process; Ollama `/api/ps` empty; oMLX healthy.
- Host unified memory ≈ 96 GiB; oMLX current model memory ≈ 26 GB, ceiling ≈ 62 GB.
- No local MAOP-005 or cloud-model workload active; the only concurrent activity
  was remote GitHub Actions CI on another branch, which does not use the local
  endpoints.

## 5. Execution command

```bash
go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-002-BUDGET.json \
  -split smoke \
  -out /tmp/dae-002a-<timestamp> \
  -timeout 120s
```

## 6. What remains unauthorized

- DAE-002B held-out execution (R=3, held-out split, separate budget/authorization).
- DAE-003 through DAE-008.
- Native JEV analyzer evaluation and Track D.
- The ~3,700-request all-stage campaign.
- Any production adapter, routing, adaptiveroute, JEV lifecycle, Semantic Routing
  Stage 0, MAOP-005, database schema, orchestration default, or global `.env`
  change.
