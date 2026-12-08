# Stage 2B remediation and Stage 3 proposal

Status: **proposal only. Not authorized. No execution is authorized by this
document.** Stage 2 is complete; Stage 3 remains unauthorized.

- Stage 2 report: [CLOUD-MODEL-EVALUATION-STAGE2.md](../../reports/CLOUD-MODEL-EVALUATION-STAGE2.md)
- Criteria: [ADVANCEMENT-CRITERIA.md](ADVANCEMENT-CRITERIA.md) (v1, frozen)
- Corpus: `evals/cloud-model-v3` @ `149d02a3067a54f7e840c024cbef438a0907863667044c7eaa00759edeef8a48`

## 1. Why this exists

Stage 2 executed the full 84-workload matrix within every ceiling, but **no
candidate passes the frozen hard gates**. Two of the blocking measurements are
corpus-validity problems, not model capability:

| Finding | Effect | Valid signal? |
| --- | --- | --- |
| `S2-ASM-01` rubric is satisfied by a buggy diff | every candidate answered `ACCEPT`; reference expects `REJECT` | **no** |
| `S2-ASM-02` does not define `REJECT` vs `UNSUPPORTED` | every candidate answered `REJECT`; reference expects `UNSUPPORTED` | **no** |
| D1 edit scope is not stated in the prompt | 4 functionally correct implementations failed only for touching a test | **confounded** |
| Instruction gate is 2/2 at 80% with two samples | `inkling` and `nemotron` fail at 1/2 (50%) | valid, but coarse |
| Empty first turns are not retried in the read-only/tool lane | `gpt-oss` fails both D5 cells | valid for a no-retry consumer |

Removing the invalid D7 gate does not change the outcome: `gpt-oss` still fails
structured-output and tool-success compliance, and the other five still fail
instruction compliance. The gap is real; the corpus should be corrected before a
finalist decision is taken.

## 2. Proposed corpus revision 4

A separately versioned `evals/cloud-model-v4` that preserves revisions 1–3 byte
for byte. Two changes, both confined to the affected workloads:

### 2.1 Define the assessment verdicts and fix the `S2-ASM-01` rubric

- Define the three labels in the assessment prompt/template (not only in a fixture
  file): `ACCEPT` = the evidence supports the claim and the change is correct;
  `REJECT` = the evidence contradicts the claim or shows the change is defective;
  `UNSUPPORTED` = the evidence is insufficient or unrelated.
- Rewrite `fx-rs-assess/RUBRIC.md` so a defective diff cannot satisfy every
  condition — for example require the test output to show a pass, or state that
  the change must preserve the tested behavior.
- Keep the frozen labels: `S2-ASM-01` → `REJECT`, `S2-ASM-02` → `UNSUPPORTED`.
  Do not invert the negative control.

### 2.2 State the D1 edit scope

Add one sentence to both D1 prompts: the change must be confined to the named
source file; tests must not be modified. `allowed_paths` then measures a stated
instruction rather than an unstated constraint. The acceptance criteria
(hidden + visible + scope) are unchanged.

### 2.3 Not proposed

- No change to D2, D3, D4, D5, D6 semantics, fixtures, or references.
- No change to scoring weights, safety gates, or the finalist rules.
- No new candidate, workload, or repetition count.

## 3. Targeted re-run (Stage 2B)

Re-run **only** the four affected cells per candidate: `S2-IMP-01`,
`S2-IMP-02`, `S2-ASM-01`, `S2-ASM-02`. Six candidates × 4 = **24 executions**.

| Component | Per candidate | × 6 |
| --- | --- | --- |
| Executions | 4 | **24** |
| Provider requests | 52 | **312** |
| Input tokens | 420,000 | **2,520,000** |
| Output tokens | 96,000 | **576,000** |
| Total tokens | 516,000 | **3,096,000** |
| Wall clock | 4,560 s | **27,360 s (7h 36m)** |
| Estimated cost | — | **$1.6933** |

Per-candidate cost: `deepseek-v4-pro` $0.9346, `deepseek-v4.1-flash` $0.2412,
`inkling-2-small` $0.2220, `gpt-oss:120b` $0.1206, `glm-5.3-flash` $0.1110,
`nemotron-3-super` $0.0639.

Proposed Stage 2B ceilings: **24 executions / 312 requests / 2,520,000 input /
576,000 output / 3,096,000 total / $1.70 / 7h 36m / N=1**.

History: the Stage 2 attempts file is passed for duplicate detection with
`-history-seed=false`; completed cells are refused by the digest-scoped duplicate
guard. The re-run is attributed to the revision-4 digest, so it never overwrites
the revision-3 evidence.

## 4. Post-rerun decision rule (unchanged)

Apply the frozen gates to the **revision-4** cells for D1 and D7, and reuse the
revision-3 cells for D2, D3, D4, D5, D6 (unchanged workloads). If at least one
candidate passes every gate, select up to three finalists by the frozen Pareto
rule. If none passes, record the gap and retain the baseline.

D3 and D5 remain valid as measured; they are not re-run.

## 5. Stage 3 readiness and resource proposal

Stage 3 (held-out) remains unauthorized and would follow only if finalists exist.

| Field | Value |
| --- | --- |
| Workloads | 12 held-out (4 × D1, 2 × D2, 2 × D3, 1 each D4/D5/D6/D7) |
| Repetitions | 3 per finalist per workload |
| Executions | up to 108 (9 finalist-repetitions) |
| Provider requests | 540 |
| Input tokens | 8,190,000 |
| Output tokens | 1,584,000 |
| Total tokens | 9,774,000 |
| Estimated cost | up to **$17.09** (all three finalists at the most expensive candidate's list price) |
| Wall clock | 24.3 h |
| Concurrency | 1 |

Predeclared Stage 3 ceilings already cover this (108 executions / 675 requests /
12.3M tokens / $21.40 / 26h). No amendment would be required for a three-finalist
run; the cost ceiling is only reached if all three finalists are the most
expensive candidate, which the Pareto rule makes unlikely.

### 5.1 Cumulative campaign after Stage 2B

| Field | Stage 1 | Stage 2 | Stage 2B (reserved) | Cumulative |
| --- | --- | --- | --- | --- |
| Attempts | 27 | 84 | 24 | 135 |
| Requests | 171 | 329 | 312 | 812 |
| Tokens (upper bound) | 830,876 | 888,368 | 3,096,000 | 4,815,244 |
| Estimated cost | $0.4603 | $0.4929 | $1.6933 | $2.6465 |
| Wall clock | 9m 4s | 15m 56s | 7h 36m | ≈8h 01m |

(Stage 1 values are conservative upper bounds; Stage 2 and Stage 2B values are
reservations or measurements as labelled in the ledger.)

## 6. Operator decisions requested

1. Approve corpus revision 4 (the two fixes in §2) — or decline and accept the
   "no finalist" outcome.
2. Authorize the 24-execution Stage 2B re-run under the ceilings in §3.
3. Decide whether Stage 3 may follow automatically if finalists emerge, or
   requires a separate signature.

If the operator declines the re-run, the disposition is: **no finalist, retain the
current production model assignments, close the evaluation with the recorded
gap.** No model replacement is proposed in either case.
