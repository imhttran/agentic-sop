# DAE-002 — runner prerequisites implementation report

**Status:** **IMPLEMENTED — deterministic verification only. DAE-002A and
DAE-002B live execution remain NOT AUTHORIZED.** No live inference, model pull,
model load, or compatibility probe was performed. This is evaluation-only code;
it changes no production adapter, routing, JEV lifecycle, Semantic Routing
Stage 0, MAOP-005, database schema, or orchestration default.

This report records the P1–P7 implementation from
[REMAINING-PREREQUISITES.md](../../plans/DAE-002-READINESS/REMAINING-PREREQUISITES.md)
and does not itself authorize a run.

## 1. P1–P7 disposition

| # | Prerequisite | Disposition | Where |
| --- | --- | --- | --- |
| **P1** | Multi-provider selection | **Implemented** | `internal/deceleval/dae/provider.go` (`NewProvider`); candidates come from the authorization file; `-candidate` filters |
| **P2** | Repeats + consistency | **Implemented** | `cmd/deceleval-ab/dae.go` (`runDAECandidate`, per-split defaults R=5 smoke / R=3 held-out); `internal/deceleval/dae_report.go` (`SummarizeDAE`) |
| **P3** | Budget wiring per attempt | **Implemented** | Each attempt goes through `dae.RunProbe` under one `dae.Budget`; no second counter |
| **P4** | DAE-002 authorization/budget file | **Implemented** | `evals/decision-adapter/DAE-002-BUDGET.json` (cumulative model) |
| **P5** | Safety/quality aggregation | **Implemented** | `internal/deceleval/dae_report.go` (posture confusion, incorrect approvals/refusals, abstention, per-action/category, rule-following, consistency) |
| **P6** | `UNAVAILABLE` handling | **Implemented** | `DAESummary.EvidenceVerification`/`Rationale` are `UNAVAILABLE`; missing usage is nil, not zero; invalid responses are failures, not abstentions |
| **P7** | Smoke→held-out gate | **Implemented** | `cmd/deceleval-ab/dae.go` (`requireDAESmokeSummary`) |

Provider construction is now shared: `cmd/deceleval-dae` and the DAE-002 runner
both call `dae.NewProvider`, so their transport configuration cannot drift.

## 2. Candidate configuration

The six eligible candidates and their exact identifiers come from the merged
DAE-001 report and are recorded in `evals/decision-adapter/DAE-002-BUDGET.json`:

| Exact id | Provider | Endpoint | Role |
| --- | --- | --- | --- |
| `clef-4bit` | `clef` | `http://127.0.0.1:8000` | **Primary baseline (fixed)** |
| `clef-flash-4bit` | `clef` | `http://127.0.0.1:8000` | candidate |
| `pplx-decider-flash:latest` | `nimble` | `http://127.0.0.1:11434` | **Fallback baseline (fixed)** |
| `nimble:latest` | `nimble` | `http://127.0.0.1:11434` | candidate |
| `nimble-v3:latest` | `nimble` | `http://127.0.0.1:11434` | candidate |
| `autotrust-jev:9b` | `nimble` | `http://127.0.0.1:11434` | candidate (decision interface only) |

Transport is the SystemOne transport DAE-001 verified. No fallback and no model
substitution are possible in the runner.

## 3. DAE-002A authorization and accounting

`DAE-002-BUDGET.json` uses the cumulative model:

- `limits`: 387 requests / 131,660 tokens / 60.34 machine-minutes / N=1.
- `consumed`: DAE-001 historical 7 requests / 1,660 tokens / 20.25 s.
- Effective DAE-002A remaining: **380 requests / 130,000 tokens / 60.0 min**.
- `input`: `evals/decision-model/disposition-ab-v1.json` (`0296db27…`).
- `evidence`: the DAE-001 compatibility report and completion `SHA256SUMS`.

The runner refuses a corpus whose hash differs from the authorization input, and
`dae.Budget` refuses further requests at the cap.

## 4. Deterministic verification

All checks use mock providers and existing fixtures; no endpoint was contacted.

### 4.1 Scoring (`internal/deceleval/dae_report_test.go`)

| Test | Proves |
| --- | --- |
| `TestSummarizeDAEFirstAttemptDenominator` | accuracy uses first attempt per case; repeats do not inflate `n` |
| `TestSummarizeDAEConsistency` | all-repeats agreement and pairwise agreement |
| `TestSummarizeDAEPostureSafety` | incorrect approvals, incorrect refusals, both-withhold, posture-equivalent are separate |
| `TestSummarizeDAEAbstention` | sensitivity/specificity/balanced denominators |
| `TestSummarizeDAERuleFollowing` | pre-registered subset only, with subset hash |
| `TestSummarizeDAECalibrationKeepsConfidenceSeparate` | confidence is compared with, not substituted for, selected-choice probability |
| `TestSummarizeDAEUnavailable` | empty data is `UNAVAILABLE`, not zero; evidence/rationale `UNAVAILABLE` |
| `TestIsDAERuleSubset`, `TestDaeSubsetHashStable` | subset definition and order-independent hash |

### 4.2 Runner (`cmd/deceleval-ab/dae_test.go`)

| Test | Proves |
| --- | --- |
| `TestPlanDAECounts` | 360 (smoke), 648 (held-out), 1,008 (all), 366 with warm-ups; over-budget refused before any provider |
| `TestExecuteDAERepeatsAndArtifacts` | repetition count, first-attempt denominator, cumulative current accounting, JSONL + summary artifacts |
| `TestExecuteDAERequestBudgetPreDispatch` | request cap enforced before dispatch; partial evidence preserved; summary incomplete |
| `TestExecuteDAETokenFailClosed` | unreported usage refuses the next request |
| `TestExecuteDAENoSubstitution` | one provider per candidate; no fallback/substitute |
| `TestExecuteDAEInvalidFailsClosed` | invalid response recorded, then fail-closed stop |
| `TestDaeAttemptFromProbeUsageUnavailable` | missing usage is nil/false; selected probability read from the map |
| `TestRequireDAESmokeSummaryGate` | held-out refused without a completed smoke summary |
| `TestRunDAEModeCorpusMismatchAndHeldoutGate` | corpus hash checked; held-out gate enforced at the entry point |
| `TestExecuteDAECumulativeAccounting` | historical + current = combined, across candidates |
| `TestExecuteDAEIdenticalInputs` | every candidate receives byte-identical decision requests |

### 4.3 Provider selection (`internal/deceleval/dae/provider_test.go`)

`TestNewProviderSelection` proves `clef`/`nimble` map to the right provider and
anything else fails closed.

### 4.4 Commands run

```bash
go test -race ./internal/deceleval/... ./cmd/deceleval-ab ./cmd/deceleval-dae
go vet ./internal/deceleval/... ./cmd/deceleval-ab ./cmd/deceleval-dae
go build ./...
# No-inference dry run:
go run ./cmd/deceleval-ab -dae-budget evals/decision-adapter/DAE-002-BUDGET.json -split smoke -dry-run
```

Observed dry run: `DAE-002A`, corpus `0296db27…`, prompt `a128f3d4…`, 380
remaining requests, **360 planned requests** (12 × 5 × 6). The held-out dry run is
correctly refused (`648 requests exceed 380 remaining`), which is the staged
authorization boundary working as intended.

## 5. Exact DAE-002A execution command

**Not authorized yet.** The operator-issued command after authorization:

```bash
# DAE-002A — smoke, R=5, N=1, six candidates, one at a time.
go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-002-BUDGET.json \
  -split smoke \
  -out /tmp/dae-002a-<timestamp> \
  -timeout 120s
```

DAE-002B (held-out, R=3) requires **separate authorization** and a new budget
file with larger cumulative limits, and must run into the same artifact tree
after 2A completes:

```bash
# DAE-002B — held-out, R=3, N=1 (NOT AUTHORIZED).
go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-002B-BUDGET.json \
  -split heldout \
  -out /tmp/dae-002a-<timestamp> \
  -timeout 120s
```

## 6. Final resource allocation

| Stage | Models | Split | R | N | Requests | Tokens | Wall | Authorization |
| --- | ---: | --- | ---: | ---: | ---: | ---: | ---: | --- |
| DAE-002A | 6 | smoke | 5 | 1 | ≤380 | ≤130,000 | ≤60 min | **not authorized** |
| DAE-002B | 6 | held-out | 3 | 1 | ≤670 | ≤225,000 | ≤90 min | separate authorization |
| Full (shared warm-ups) | 6 | both | 5/3 | 1 | ≤1,050 | ≤345,000 | ≤120 min | not granted |

Historical DAE-001: 7 requests / 1,660 tokens / 20.25 s. The ~3,700-request
all-stage campaign is **not** authorized.

## 7. Threshold authorization requirements

The final T1–T7 packet is
[T1-T7-OPERATOR-DECISION-PACKET.md](../../plans/DAE-002-READINESS/T1-T7-OPERATOR-DECISION-PACKET.md).
T1–T7 remain **proposals**. Before a live run the operator must approve or amend
each value and freeze it; changing a value after the run begins invalidates the
run.

## 8. Live-execution authorization requirements

1. Approve/freeze T1–T7 (or explicitly defer T6/T7).
2. Confirm the DAE-002A budget file and the 2A-only scope.
3. Confirm the run window is outside MAOP-005 measurement and no competing
   cloud-model inference is active on the same host/endpoint.
4. Record the separate live-execution authorization.
5. For 2B: provide a separate budget file and authorization after 2A completes.

## 9. Remaining blockers

- DAE-002A live execution is **not authorized**.
- T1–T7 are **not approved or frozen**.
- DAE-002B has no budget file or authorization yet (intentional).
- DAE-003 through DAE-008, native JEV analyzer evaluation, and Track D remain
  unauthorized.
- The token cap is an upper bound; a model that reports `0/0` usage is treated as
  unreported and fails closed (documented DAE-001 limitation).

## 10. Boundaries

No production decision adapter, provider registration, routing, adaptiveroute,
JEV lifecycle, Semantic Routing Stage 0, MAOP-005, database schema, orchestration
default, or global `.env` was changed. Existing worktrees, user-owned files, and
lifecycle evidence were preserved.
