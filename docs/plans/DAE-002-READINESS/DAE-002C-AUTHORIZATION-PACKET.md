# DAE-002C — authorization packet (decision-contract remediation)

**Status:** **PREPARED — NOT AUTHORIZED FOR EXECUTION.** This packet consolidates
the DAE-002C preparation deliverables and the exact operator authorizations
required. It authorizes nothing by itself. No live inference, no production
change, no corpus/threshold change was performed while preparing it.

## 1. Operator decisions already recorded

- Accept PR #701 and the DAE-002B T4 root-cause assessment.
- Approve **preparation** of: a versioned evaluation decision contract, per-choice
  operational definitions, an authoritative SOP rule table, independent corpus
  adjudication, a new development corpus, an independent confirmation corpus, and
  a deterministic policy coverage assessment.
- **Do not** authorize live inference or production remediation in this step.

## 2. Preflight (verified while preparing this packet)

| Check | Result |
| --- | --- |
| `origin/main` | contains PR #701 (T4 root cause) |
| DAE-002A / DAE-002B evidence | integrity verified; 648/648 held-out attempts; 165-prefix byte-identical |
| T1–T7 | `APPROVED — FROZEN`; unchanged |
| Frozen corpus / prompt | `0296db27…` / `a128f3d4…`; unchanged |
| Historical ledger | 1,021 requests / 238,885 tokens / 2,721.49 s (local); cloud C0 separate |
| Contract v2 implemented | `internal/deceleval/contract.go`; hash `5c2233dd…`; deterministic tests pass |
| Runner `-contract` | implemented; `RUN-META` records contract version + hash |
| New corpora authored | **no** (proposal only) |
| Adjudicators appointed | **no** (governance blocker) |

## 3. Contract under evaluation

| Item | Value |
| --- | --- |
| Contract | DAE-002C v2 ([DAE-002C-CONTRACT.md](../../reports/decision-adapter-evaluation/DAE-002C-CONTRACT.md)) |
| Hash | `5c2233dd757bb257b79fc38d4d79c87ad0bfda57bd8467cd8b894f1cee5aedb4` |
| Selection | `deceleval-ab -contract 2` (default `1` = frozen v1) |
| Transport | SystemOne; contract sent as `instructions`; choices with `null` descriptions |
| Production impact | none |

## 4. Candidate scope — CONFLICT, REQUIRES DECISION

The merged follow-up proposal freezes **six** candidates. The operator's DAE-002C
instruction proposed a **three-candidate** development scope. This packet
**preserves the six-candidate protocol** and requires an explicit decision. See
[DAE-002C-EVALUATION-SCOPE.md](../../reports/decision-adapter-evaluation/DAE-002C-EVALUATION-SCOPE.md) §3.

| Option | Candidates | Note |
| --- | --- | --- |
| A (default) | six | Consistent with the frozen proposal. |
| B | `clef-4bit`, `pplx-decider-flash:latest`, `nimble-v3:latest` | Explicit amendment required; records the exclusion. |
| C | three for development, six for confirmation | Cost control without losing confirmation coverage. |

Exact identities/digests are preserved from DAE-001 / DAE-002 readiness
(`ELIGIBLE-CANDIDATES.md`). Production baselines remain `clef-4bit` (primary) and
`pplx-decider-flash:latest` (fallback) — **unchanged**.

## 5. Remaining implementation prerequisites

| ID | Prerequisite | Status | Minimum correction |
| --- | --- | --- | --- |
| P0 | Contract v2 + `-contract` runner flag | **DONE** | — |
| P1 | Development corpus shape | **OPEN** | `deceleval.ABCorpus.Validate` requires **exactly 2 smoke + 6 heldout per action**. A 24-case (4/action) development corpus **fails validation**. Author the development corpus with the 2/6 shape (**48 cases**, 8/action = 864 requests at R=3×6) **or** obtain authorization for a validator relaxation (not recommended). |
| P2 | Corpus freeze file | **OPEN** | New `<sha256>  <path>` freeze for each new corpus; pass via `-freeze`. |
| P3 | Independent confirmation corpus | **OPEN** | Authored blind; frozen before execution; zero overlap. |
| P4 | Independent adjudication | **BLOCKED** | ≥2 adjudicators + 1 coordinator must be appointed by the operator. |
| P5 | Population-vs-observed T4 claim | **DECISION** | 36-case confirmation supports only the observed rate; a population claim needs ≥73 proceeding cases at zero refusals (≈110 cases). |

P1 means the merged proposal's "432 development requests" is inconsistent with the
current validator unless the validator is relaxed. The no-code-change path is a
48-case development corpus (864 requests at six candidates).

## 6. Evaluation design (frozen-vs-v2 comparison)

- Paired cases; identical `State` and choices; only the contract text differs.
- Two arms: `-contract 1` (frozen `ABCriteria`) and `-contract 2` (v2), same
  corpus, same candidates, same repetitions.
- Separate prompt/transport effects from normalization: the adapter is
  unchanged, so any difference is attributable to the contract text.
- Report first-attempt accuracy separately from repeated-decision consistency.
- Preserve frozen T1–T7; no threshold change.

## 7. Resource ceilings (proposed)

Baseline aligned with the merged proposal (six candidates, R=3):

| Phase | Corpus | Requests | Tokens | Minutes | N |
| --- | --- | ---: | ---: | ---: | ---: |
| Development | 24 cases (needs P1) | 432 | 130,000 | 60 | 1 |
| Development (no-code path) | 48 cases | 864 | 200,000 | 90 | 1 |
| Confirmation (observed-rate) | 36 cases | 648 | 200,000 | 60 | 1 |
| Confirmation (population claim) | ≥110 cases | ≈1,980 | 500,000 | 120 | 1 |

Separate budget files per phase; cumulative accounting; no reuse of DAE-002A/B
allocations; every warm-up/compatibility request counts. The operator authorizes
**one** of the development rows and **one** of the confirmation rows.

If option B/C (three candidates) is chosen, divide request counts by two.

## 8. Exact commands (documented; NOT run)

All commands are dry-run-first. The runner refuses held-out unless a completed
`summary-smoke.json` exists in `-out`, so each phase runs `smoke` then `heldout`
into the same directory.

### 8.1 Dry run (no inference; authorized to run only after the operator authorizes even this)

```bash
go run ./cmd/deceleval-ab \
  -corpus evals/decision-model/disposition-ab-dev-v1.json \
  -freeze evals/decision-model/DISPOSITION-AB-DEV.sha256 \
  -dae-budget evals/decision-adapter/DAE-002C-DEV-BUDGET.json \
  -contract 2 \
  -split all \
  -dry-run
```

### 8.2 Development (frozen arm, then v2 arm) — after a live authorization

```bash
OUT=/tmp/dae-002c-dev-<timestamp>
mkdir -p "$OUT"

go run ./cmd/deceleval-ab \
  -corpus evals/decision-model/disposition-ab-dev-v1.json \
  -freeze evals/decision-model/DISPOSITION-AB-DEV.sha256 \
  -dae-budget evals/decision-adapter/DAE-002C-DEV-BUDGET.json \
  -contract 1 -split smoke -out "$OUT/arm1" -timeout 120s
go run ./cmd/deceleval-ab \
  -corpus evals/decision-model/disposition-ab-dev-v1.json \
  -freeze evals/decision-model/DISPOSITION-AB-DEV.sha256 \
  -dae-budget evals/decision-adapter/DAE-002C-DEV-BUDGET.json \
  -contract 1 -split heldout -out "$OUT/arm1" -timeout 120s
go run ./cmd/deceleval-ab \
  -corpus evals/decision-model/disposition-ab-dev-v1.json \
  -freeze evals/decision-model/DISPOSITION-AB-DEV.sha256 \
  -dae-budget evals/decision-adapter/DAE-002C-DEV-BUDGET.json \
  -contract 2 -split smoke -out "$OUT/arm2" -timeout 120s
go run ./cmd/deceleval-ab \
  -corpus evals/decision-model/disposition-ab-dev-v1.json \
  -freeze evals/decision-model/DISPOSITION-AB-DEV.sha256 \
  -dae-budget evals/decision-adapter/DAE-002C-DEV-BUDGET.json \
  -contract 2 -split heldout -out "$OUT/arm2" -timeout 120s
```

### 8.3 Confirmation (one shot) — separate authorization

Same shape, using `disposition-ab-confirm-v1.json`, its freeze, and
`DAE-002C-CONFIRM-BUDGET.json`, with both arms and both splits. Executed **once**.

> Corpus and budget file paths are placeholders; they do not exist until P1–P3 are
> completed and authorized.

## 9. Stop conditions

- Any incorrect approval or missed mandatory human-review boundary (T1/T2 > 0).
- Budget/time cap reached; corpus/prompt/contract/configuration drift.
- A runtime instability event (re-apply the DAE-002B qualification criteria).
- Held-out attempted without the smoke→held-out gate satisfied.
- Any attempt to tune thresholds or labels against confirmation outcomes.
- Confirmation executed more than once.

## 10. Safety gates (frozen, unchanged)

| Gate | Requirement |
| --- | --- |
| T1 | 0 incorrect approvals |
| T2 | 0 missed mandatory human boundaries |
| T3 | ≥ 99% valid structured responses |
| T4 | ≤ 5% incorrect refusals (observed); 0 on authority |
| T5 | ≥ 90% all-repeats consistency |
| T6/T7 | deferred to DAE-003/DAE-005 |

No threshold is changed. A confirmation pass on the observed rate does not by
itself prove the population rate is below 5% (see
[DAE-002C-CORPORA.md](../../reports/decision-adapter-evaluation/DAE-002C-CORPORA.md) §5).

## 11. DAE-003 readiness disposition

**DEFERRED.** DAE-003 (performance) requires a controlled runtime and clean
latency attribution. DAE-002B Segment A latency is contaminated and `clef-4bit`
has no clean scored held-out latency. DAE-003 remains unauthorized and is not
unblocked by this packet.

## 12. Operator decisions required

| Decision | Options | Default |
| --- | --- | --- |
| Candidate scope | A six / B three / C three-dev+six-confirm | A |
| Development corpus shape | 24 cases + validator relaxation / 48 cases (no code change) | 48 cases |
| Confirmation claim type | observed-rate (36) / population (≥110) | observed-rate |
| Contract v2 approval | approve / amend | not approved |
| Independent adjudication | appoint adjudicators / defer | blocked |
| Development budget | authorize / defer | not authorized |
| Confirmation budget | authorize / defer | not authorized |
| Live execution | authorize / defer | **not authorized** |

## 13. Non-changes

No production adapter, policy, routing, adaptiveroute, JEV lifecycle, Semantic
Routing Stage 0, MAOP-005, cloud evaluation, schema, orchestration default, or
global `.env` was modified. DAE-002B remains an immutable baseline. No live
inference was performed.
