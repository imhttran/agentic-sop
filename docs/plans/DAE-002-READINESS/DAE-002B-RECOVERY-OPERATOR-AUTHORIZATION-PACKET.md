# DAE-002B recovery — operator authorization packet

**Status:** **PROPOSED — NOT AUTHORIZED.** No live inference is authorized by
this packet. The live resume of the remaining 483 attempts requires a separate
authorization recorded in canonical SOP decision memory.

## 1. Scope

| Item | Value |
| --- | --- |
| Campaign | DAE-002B held-out recovery (resume) |
| Candidates | the six exact local ids (no cloud CLEF) |
| Remaining attempts | **483** |
| Split / R / N | heldout / 3 / 1 |
| Max requests (remaining) | 505 |
| Max tokens (remaining) | 207,892 |
| Additional window | up to 60 min (historical 2,609.59 s retained) |
| Cumulative local ceiling | 1,037 requests / 335,780 tokens / 103.4932 min |
| Budget file | `evals/decision-adapter/DAE-002B-RESUME-BUDGET.json` (`eb36035c…`) |

Remaining matrix: `clef-4bit` 0; `clef-flash-4bit` 51;
`pplx-decider-flash:latest` 108; `nimble:latest` 108; `nimble-v3:latest` 108;
`autotrust-jev:9b` 108.

## 2. Preconditions (all required)

1. **Runtime recovery:** a controlled oMLX restart (authorized only if no active
   request or competing campaign is interrupted), followed by a **bounded
   warm-up latency probe** with an explicit allocation. If the probe is still
   degraded, do not run the resume; stop and report.
2. **Resume seed integrity:** the committed `attempts-heldout.jsonl` SHA-256 must
   equal `resume_seed.attempts_sha256` (`ecee3f37…`), and its recorded
   requests/tokens/machine must match 165 / 42,108 / 2,398.7 s.
3. **Campaign isolation:** exclusive use of oMLX/Ollama during the window;
   MAOP-005, Cloud Model Evaluation Stage 2, Semantic Routing, and other local
   inference are not running on the same resources.
4. **Operator authorization** recorded in canonical SOP memory.

## 3. Exact command

```bash
OUT=/tmp/dae-002b-resume-<timestamp>
mkdir -p "$OUT"
cp docs/reports/decision-adapter-evaluation/DAE-002B-20261208T062618Z/attempts-heldout.jsonl "$OUT/"

go run ./cmd/deceleval-ab \
  -dae-budget evals/decision-adapter/DAE-002B-RESUME-BUDGET.json \
  -split heldout \
  -resume \
  -out "$OUT" \
  -timeout 120s
```

The runner dispatches only the 483 missing identities, appends to the copied
attempt log, and writes the union summary. The original committed evidence is not
modified.

## 4. Guarantees

- Original 165 records preserved; no truncation.
- Exactly the 483 missing identities selected.
- Duplicate or incompatible identities rejected.
- First-attempt accuracy denominators preserved.
- Consistency aggregated across the two segments.
- Cumulative budget seeded from the partial consumption; fail closed on mismatch.
- Partial evidence preserved on termination.
- T1–T7 unchanged; T6/T7 remain deferred.
- Accuracy/safety/compliance/consistency may be combined after comparability
  verification; segment-A latency is **not** pooled into a clean performance
  comparison.

## 5. What this packet does not authorize

- Any live inference before the preconditions are met.
- A fresh 648-attempt campaign.
- Cloud CLEF C1/C2.
- DAE-003 through DAE-008, native JEV, Track D, or the ~3,700-request campaign.
- oMLX upgrade, quantization change, persistent-cache clearing, or permanent
  configuration change.
- Production routing, adaptiveroute, orchestration default, database schema, or
  global `.env` changes.

## 6. Sign-off

| Field | Value |
| --- | --- |
| Operator | ______________________________ |
| Date | ______________________________ |
| Resume authorization id | `DAE-002B-RESUME` |
| Budget file (path + SHA-256) | `.../DAE-002B-RESUME-BUDGET.json` / `eb36035c…` |
| oMLX recovery + warm-up probe approved | ☐ |
| Warm-up probe allocation (requests/tokens/time) | ______________________________ |
| Campaign isolation confirmed | ☐ |
| Resume seed integrity acknowledged | ☐ |
| Additional 60-minute window approved | ☐ |
| Cumulative ledger acknowledged (532 local historical; 1,038 incl. cloud) | ☐ |
| Latency pooling restriction acknowledged | ☐ |
| DAE-003–008 / C1/C2 / native JEV / Track D **not authorized** | ☐ |
| Signature | ______________________________ |
| Decision memory id (recorded at authorization) | ____________________ |

Until signed and recorded, the recovery remains **prepared, not authorized**.
