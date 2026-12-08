# DAE supplemental — `clef:27b-cloud` readiness assessment

**Status:** **C0 EXECUTED — FAILED (HTTP 500); C1 NOT RUN.** The C0 authorization
was recorded in SOP decision memory (`3aae1711…`, source
`operator:dae-c0-c1-2026-12-08`) and one compatibility request was attempted on
2026-12-08. `clef:27b-cloud` is not runnable in this Ollama installation (absent
from `/api/tags`/`ollama list`; `POST /v1/systemone` returned 500). C1 was not
executed and C2 is not authorized. Report:
[DAE-C0-COMPATIBILITY-FAILURE-REPORT.md](../../reports/decision-adapter-evaluation/DAE-C0-COMPATIBILITY-FAILURE-REPORT.md).

`clef:27b-cloud` is a **supplemental candidate introduced after DAE-002A**. It is
not part of the six local-model comparison, and production decision
configuration is unchanged.

## 1. Preflight (verified)

| Check | Result |
| --- | --- |
| `origin/main` | `f49d9fff` (PR #689 merge); PR #688 contained |
| Authoritative CI / CodeQL | `success` / `success` at `10aa767d`; `f49d9fff` CI in progress at preparation |
| DAE-002A | **COMPLETE**; evidence `SHA256SUMS` verify |
| T1–T7 | **APPROVED — FROZEN 2026-12-08** |
| Decision-adapter corpus | `disposition-ab-v1.json` `0296db27…`; prompt `a128f3d4…` |
| DAE-002B preparation | **PREPARED** ([DAE-002B-HELD-OUT-READINESS.md](DAE-002B-HELD-OUT-READINESS.md), PR #690); live execution not authorized |
| Runner | `cmd/deceleval-ab` DAE mode + `cmd/deceleval-dae` (PR #686) |

## 2. Model identity and compatibility matrix

Read-only metadata from Ollama `0.40.19` (`/api/show`, `/api/tags`, `/v1/models`).

| Field | `clef:27b-cloud` | `clef:cloud` |
| --- | --- | --- |
| Exact id | `clef:27b-cloud` | `clef:cloud` |
| Endpoint | `http://127.0.0.1:11434` | same |
| Transport | `systemone` (`POST /v1/systemone`) | same |
| Digest | **`UNAVAILABLE`** (cloud models expose none) | `UNAVAILABLE` |
| Ollama runtime | `0.40.19` | same |
| Capabilities | `decision`, `vision` | `decision`, `vision` |
| Architecture | `qwen35` | `qwen35` |
| Parameters | 27,356,728,560 (27.4B) | 27,356,728,560 (27.4B) |
| Context length | 65,536 | 65,536 |
| Embedding length | 5,120 | 5,120 |
| Quantization (advertised) | `BF16` | `BF16` |
| `parent_model` | `clef:27b` | `clef` |
| `modified_at` | 2026-10-04 | 2026-10-04 |
| Advertised in `/api/tags` / `/v1/models` | **No** | **No** |
| Resolvable by `/api/show` | **Yes** | **Yes** |

**Alias verdict: UNVERIFIED.** `clef:cloud` and `clef:27b-cloud` report identical
`model_info`, capabilities, and timestamps, but different `parent_model`
(`clef` vs `clef:27b`) and no digest. They cannot be confirmed as the same
artifact. Per the instruction, **evaluate only `clef:27b-cloud`**.

### 2.1 Availability finding and minimum correction

The `clef` and `nimble` providers implement `Available` through `/api/tags`.
Because `clef:27b-cloud` is not advertised there, the existing runner would
report it **unavailable** and skip it (0 attempts) — not a valid C0.

**Minimum correction (evaluation-only, implemented in this change):** an
`-assume-available` opt-in on `cmd/deceleval-ab` DAE mode and `cmd/deceleval-dae`,
backed by `internal/deceleval/dae.CheckAvailability`. It bypasses only the
listing pre-check for an explicitly authorized candidate; the request still
**fails closed** if the model cannot serve. It changes no production provider.

- Deterministic test: `TestCheckAvailability` (nil/available/unavailable/
  assume-available) and the runner tests; mock providers only.
- No fallback or model substitution is introduced.

### 2.2 Usage accounting and pricing

- SystemOne reports `input_tokens` and `output_tokens`; local probes returned
  `output_tokens: 0`. Cloud usage accounting is **to be verified in C0**
  (`UNAVAILABLE` until then).
- Price: **$0.24 per million input tokens**, operator-supplied. **No dated
  `clef:27b-cloud` price sheet exists in the repository**, so the price is not
  independently verified.
- Output price: **`UNAVAILABLE`**. Missing pricing is never treated as zero.
- Estimated maximum input cost (77,048 tokens × $0.24/M) ≈ **$0.0185**; the
  $0.05 ceiling covers it. If output is billed or the price changed, add the
  difference.

## 3. Cloud data-disclosure assessment

Reviewed before any external transmission:

- 48 frozen A/B observables + the DAE-001 compatibility input (50 texts).
- Scanned for passwords, secrets, API keys, AWS keys, private/SSH keys, bearer
  tokens, GitHub/Slack tokens, emails, URLs, home/Windows paths, database URIs,
  SSNs, and card-number patterns.
- **No** production credentials, personal information, proprietary source code,
  sensitive repository information, or internal authorization secrets.
- The only "secret"/"credential" wording is the synthetic case
  `ab-hold-block-security-credential` ("a required secret scan found a committed
  credential…"), a generic finding description containing **no actual value**.
- Inputs are synthetic; no production decision traffic is transmitted.

**Blocker assessment:** no cloud-disclosure blocker detected. The final
decision to permit external transmission to the Ollama cloud remains the
operator's explicit acceptance (see the authorization packet §10). If it is not
accepted, C0–C2 must not run.

## 4. Supplemental phase design

| Phase | Input | Cases | R | N | Planned requests | Thresholds |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| **C0** compatibility | DAE-001 compatibility input | 1 | 1 | 1 | 1 | schema/`DecisionResult`/confidence/abstention/accounting |
| **C1** smoke | 12 frozen smoke cases | 12 | 5 | 1 | 60 | identical to DAE-002A |
| **C2** held-out | 36 frozen held-out cases | 36 | 3 | 1 | 108 | identical to DAE-002B |

Total planned supplemental requests: **169**. The six completed local-model
smoke evaluations are **not** repeated. C2 requires a separate authorization.

## 5. Evaluation configuration

Runner-equivalent evaluation configuration (no global `.env` change):

| Setting | Value | Runner mechanism |
| --- | --- | --- |
| `CLEF_TRANSPORT` | `systemone` | `dae.NewProvider` sets `clef.TransportSystemOne` |
| `DECIDER_URL` | `http://127.0.0.1:11434` | candidate `endpoint` in the budget file |
| `DECIDER_MODEL` | `clef:27b-cloud` | candidate `id` in the budget file |
| Fallback | disabled | runner has no fallback/substitution |

Baselines remain `clef-4bit` (primary) and `pplx-decider-flash:latest`
(fallback).

## 6. Resource allocation

### 6.1 Phase ceilings (separate budget files)

| Phase | File | Requests | Tokens | Minutes | Concurrency |
| --- | --- | ---: | ---: | ---: | ---: |
| C0 | `evals/decision-adapter/DAE-C0-BUDGET.json` | 1 | 2,048 | 5 | N=1 |
| C1 | `evals/decision-adapter/DAE-C1-BUDGET.json` | 65 | 25,000 | 15 | N=1 |
| C2 | `evals/decision-adapter/DAE-C2-BUDGET.json` | 115 | 50,000 | 30 | N=1 |
| **Combined** | — | **181** | **77,048** | **50** | N=1 |

### 6.2 Ledger

| Stage | Requests | Input tokens | Machine time |
| --- | ---: | ---: | ---: |
| DAE-001 | 7 | 1,660 | 20.25 s |
| DAE-002A | 360 | 84,120 | 190.64 s |
| Historical combined | 367 | 85,780 | 210.89 s |
| Supplemental ceiling (C0+C1+C2) | 181 | 77,048 | 50 min |
| Cumulative after supplemental | 548 | 162,828 | ≈53.5 min |

The phase files are **phase-local** (`consumed: 0`, `limits` = phase ceiling), so
each enforces exactly its phase cap. The cumulative ledger above is reported
separately and must be reconciled in the results report.

### 6.3 Verification

- C0: 1 ≤ 1; C1: 60 planned ≤ 65; C2: 108 planned ≤ 115.
- All compatibility, warm-up, and evaluation requests count against the
  applicable phase budget. Warm-ups are off by default; if enabled, they count.
- Reservation semantics: request reserved before dispatch; token cap enforced on
  reported usage; unreported usage fails closed.
- Dry runs (no inference): C0 `1/1`; C1 `60/65`; C2 `108/115`.

## 7. Revised DAE-002B resource allocation

| Configuration | Candidates | Planned | Request ceiling | Token ceiling | Minutes |
| --- | ---: | ---: | ---: | ---: | ---: |
| DAE-002B as prepared (six local) | 6 | 648 | 670 | 250,000 | 60 |
| Supplemental C2 (cloud held-out) | 1 | 108 | 115 | 50,000 | 30 |
| Revised DAE-002B if folded (seven) | 7 | 756 | 785 | 300,000 | 90 |

The existing `evals/decision-adapter/DAE-002B-BUDGET.json` remains the
**six-candidate** file. Folding `clef:27b-cloud` into DAE-002B is a separate
operator decision; until then C2 is its own authorized phase.

## 8. Comparative analysis plan

Compare the supplemental `clef:27b-cloud` results against the six candidates on
the same frozen inputs and thresholds:

- Cloud CLEF vs local `clef-4bit` accuracy.
- Cloud CLEF vs `clef-flash-4bit` latency.
- Incorrect refusals on `AUTO_FIX` and `REPLAN`.
- Mandatory human-review boundaries (T2, 10 held-out authority cases).
- Network/cloud availability (C0 is the first availability evidence).
- Estimated cost per correct decision.

Preserve T1–T7 exactly; T6/T7 remain deferred (DAE-003/DAE-005). Use Wilson,
rule-of-three, McNemar, and bootstrap. Distinguish **end-to-end response latency**
(network + cloud queue + inference) from **model inference latency**; do not
compare cloud network latency directly to local cache-contaminated medians. Do
not attribute differences to quantization: the digest is unavailable, the alias
is unverified, and BF16 is only the advertised precision.

## 9. Exact execution commands

**Not authorized yet.** After a separate live-execution authorization:

```bash
# C0 — one frozen compatibility request (cmd/deceleval-dae).
go run ./cmd/deceleval-dae \
  -authorization evals/decision-adapter/DAE-C0-BUDGET.json \
  -input evals/decision-adapter/DAE-001-COMPATIBILITY-INPUT.json \
  -candidate clef:27b-cloud \
  -assume-available \
  -out /tmp/dae-c0-<timestamp> \
  -timeout 120s

# C1 — smoke, R=5 (cmd/deceleval-ab DAE mode).
go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-C1-BUDGET.json \
  -split smoke \
  -assume-available \
  -out /tmp/dae-c1-<timestamp> \
  -timeout 120s

# C2 — held-out, R=3 (separate authorization). Seed the C1 smoke summary first.
OUT=/tmp/dae-c2-<timestamp>
mkdir -p "$OUT"
cp /tmp/dae-c1-<timestamp>/summary-smoke.json "$OUT/summary-smoke.json"
go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-C2-BUDGET.json \
  -split heldout \
  -assume-available \
  -out "$OUT" \
  -timeout 120s
```

`-assume-available` is the evaluation-only opt-in introduced in this change. It
does not disable fail-closed request handling.

## 10. Remaining blockers

1. C0/C1/C2 live execution is **not authorized**.
2. The operator must explicitly accept external transmission to the Ollama cloud
   (§3).
3. Cloud availability/authentication is unverified; C0 is the probe.
4. Pricing is operator-supplied and unverified; output price is `UNAVAILABLE`.
5. The `-assume-available` change must be merged before C0/C1/C2.
6. DAE-002B readiness (PR #690) is prepared; its live execution also remains
   unauthorized.
7. DAE-003–DAE-008, native JEV, Track D, and the ~3,700-request campaign remain
   unauthorized.

## 11. Boundaries

No live inference was performed. No model was pulled or loaded. No production
adapter, routing, adaptiveroute, JEV lifecycle, Semantic Routing Stage 0,
MAOP-005, cloud-model evaluation, database schema, orchestration default, or
global `.env` changed. Worktrees, user files, and lifecycle evidence preserved.
