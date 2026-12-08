# DAE-002B — T4 operator decision packet

**Status:** **PROPOSED — NOT AUTHORIZED.** No remediation is authorized by this
packet. The analysis is complete; the operator decides whether and how to remediate.

Read: [DAE-002B-T4-ROOT-CAUSE.md](../../reports/decision-adapter-evaluation/DAE-002B-T4-ROOT-CAUSE.md).

## 1. Recorded facts

- T1/T2/T3/T5 pass for all six; **T4 fails for all six** (12.5%–33.3% incorrect
  refusals; denominator 24; at most one refusal would pass 5%).
- 11 distinct refusal cases, 38 observations, all 3/3 repetition-consistent.
- 3 cases refused by all six; 4 by ≥4; 3 by exactly one.
- `clef-4bit` correct in 7 cases where a challenger refused; **no** case where
  `clef-4bit` refused and a challenger was correct. `clef-4bit`'s refusals are
  entirely the shared failures (residual 0).
- No incorrect refusal originates from the adapter; it preserves the model's
  choice. The shared failures map to missing SOP rules and an observable that
  literally contains `needs_human`.
- Retention of `clef-4bit`/`pplx-decider-flash:latest` is **provisional**.

## 2. Decisions requested

| ID | Decision | Recommended | Status |
| --- | --- | --- | --- |
| **T4-D1** | Accept the T4 root-cause assessment | Accept | ☐ |
| **T4-D2** | Remediation option | **New frozen evaluation prompt** (decision-contract + policy-criteria clarification) + **independent corpus adjudication** for `ab-hold-continue-unexplained-needs-human` | ☐ |
| **T4-D3** | Production adapter contract (null per-choice descriptions) | **Defer**; evaluation-side prompt first | ☐ |
| **T4-D4** | Thresholds | **Unchanged** (T4 = 5%; T1/T2 hard gates) | ☐ |
| **T4-D5** | DAE-003 | **Defer** until remediation is decided | ☐ |
| **T4-D6** | DAE-002C follow-up | **Authorize separately** (see proposal) | ☐ |
| **T4-D7** | Retention | Keep primary/fallback **provisional**; no production change | ☐ |

**Not recommended now:** additional candidates (7) or fine-tuning (8) — no
evidence they address the shared, rule-driven failures.

## 3. If remediation is approved

- Freeze a **new evaluation prompt** (`ABCriteria` revision: per-choice
  operational definitions + SOP rules for `NoChangesProduced → AUTO_FIX`,
  `JEVFailed → RETRY`, plan-scope → `REPLAN`; explicit uncertainty vs refusal vs
  mandatory human review).
- Freeze a **new development corpus** (not the exposed held-out) and a **new,
  independently frozen, previously unseen confirmation corpus**.
- Re-run the six candidates; apply T1–T7 unchanged; require an independent
  confirmation result before any qualification claim.
- Preserve DAE-002A/DAE-002B as immutable baselines; the held-out split is now
  exposed diagnostic data.

## 4. What this packet does not authorize

- Any production adapter, routing, adaptiveroute, JEV lifecycle, Semantic Routing
  Stage 0, MAOP-005, cloud-model-evaluation, schema, orchestration-default, or
  global-`.env` change.
- Any threshold or frozen-corpus change.
- DAE-003–DAE-008 execution, cloud C0 retry/C1/C2, native JEV, or Track D.
- Model fine-tuning or a new candidate campaign.

## 5. Sign-off

| Field | Value |
| --- | --- |
| Operator | ______________________________ |
| Date | ______________________________ |
| T4-D1 accepted | ☐ |
| T4-D2 selected option | ______________________________ |
| T4-D3 adapter deferral | ☐ |
| T4-D4 thresholds unchanged | ☐ |
| T4-D5 DAE-003 deferred | ☐ |
| T4-D6 DAE-002C authorized separately | ☐ |
| T4-D7 provisional retention | ☐ |
| Decision memory id (recorded at authorization) | ____________________ |
| Signature | ______________________________ |

Until signed, the analysis is complete and remediation remains **not authorized**.
