# Operator authorization record — Semantic Routing Stage 0 baseline

Status: **PENDING OPERATOR AUTHORIZATION. Nothing below is approved.** The
recommended technical decisions are copied from the updated
[decision packet](PLAN-SEMANTIC-ROUTING-STAGE-0-OPERATOR-DECISION-PACKET.md) so the
operator can accept, change or reject them in one place. This record becomes
effective only when the operator fills the disposition fields, signs and dates
it.

Until it is signed:

- no sample is selected or frozen;
- no reviewer packet is assembled;
- no human label is written;
- no scorer is built for the corpus;
- no baseline replay is run;
- no JEV evidence is synthesized or backfilled;
- no production routing code, runtime flag, spec or `routing.json` schema is
  changed.

Source pins: `origin/main` = `7dcc544b`; Stage 0 branch commit = the commit that
adds this record; governing PRD blob = `129299bf`. Assessment:
[`SEMANTIC-ROUTING-STAGE-0-SR0-001-ASSESSMENT.md`](SEMANTIC-ROUTING-STAGE-0-SR0-001-ASSESSMENT.md).
Preparation:
[`SEMANTIC-ROUTING-STAGE-0-PREPARATION.md`](SEMANTIC-ROUTING-STAGE-0-PREPARATION.md).
Template:
[`SEMANTIC-ROUTING-STAGE-0-LABELLING-TEMPLATE.md`](SEMANTIC-ROUTING-STAGE-0-LABELLING-TEMPLATE.md).

## Part A — Recommended technical decisions (proposed, not approved)

Each row is a **recommendation**. The operator disposition column is blank until
the operator acts. "Approved" must not be inferred from this document.

| ID | Recommended technical decision | Operator disposition |
| --- | --- | --- |
| D-01 | Stage 0 only; the original semantic-routing PRD is not implemented. | ______ |
| D-02 | Stage 1 adapter contract: complexity-only, raise-only; never set `JEVAvailable`, `Risk`, `Sensitive` or `Scope`; `HIGH → large`; `MEDIUM` changes only `small → medium`; `LOW`, abstention and invalid output change nothing; replay assertion adapted ≥ baseline. | ______ |
| D-03 | Defer the candidate-supplied `small` evidence arm to Stage 1; no Stage 0 work and no commitment that Stage 1 includes it. | ______ |
| D-04 | Sample source, unit and exclusions: recorded `sop run` tasks with `task.md`; one row per task ID; exclude candidate fixtures, router tests, prompt-only/contrived tasks and unparseable tasks; record every exclusion. | ______ |
| D-05 | Sample size and minima: 40 tasks total; JEV-present 10; JEV-absent 10; sensitive 10; a group below its minimum is inconclusive. | ______ |
| D-06 | Review protocol: Reviewer A labels 40; Reviewer B independently labels 20; exact-set agreement floor 80%; third-human adjudication; stop if below the floor or more than 10% unresolved. | ______ |
| D-07 | Entry gate: `X` = 10% whole-sample under-routing point estimate (≥4/40); the numerator is tasks whose acceptable set is **entirely above `medium`** (for this pool, `{large}`); `{small}`-only over-routing does not count. Report 95% two-sided exact Clopper–Pearson intervals. | ______ |
| D-08 | Optional calibration proxy: off. | ______ |
| D-09 | JEV-present means a valid persisted `TASK_TRIAGE` or `PRE_EXECUTION` structured evidence artifact; no JEV synthesis or backfill. | ______ |
| D-10 | Replay inputs: `taskfile.Load` counts for acceptance criteria and dependencies; `FilesAffected = 0`/unknown; no synthesis; no file-count variant in the baseline. | ______ |
| D-11 | Primary baseline is `router.Decide`; the live `adaptiveroute` path, manual overrides, escalations and historical classes are out of scope for the baseline. | ______ |
| D-12 | Data handling: raw task text local and access-controlled; opaque IDs; published evidence contains aggregates, counts, acceptable sets and routed classes only. | ______ |
| D-13 | Plan schema: keep the Stage 0 plan as a task contract; reconcile to the current plan schema before any `sop plan`/`sop run` execution. | ______ |

## Part B — Reviewer appointments (pending)

These appointments are **not made** by this record. The operator must name them
and confirm independence.

| Role | Name | Independence confirmation | Status |
| --- | --- | --- | --- |
| Sensitivity screener | ______ | Not Reviewer A/B preferred; flags recorded before labels | PENDING |
| Reviewer A (all 40) | ______ | Blind to router/history and B's labels; no AI labels | PENDING |
| Reviewer B (20 subset) | ______ | Blind to router/history and A's labels; no AI labels | PENDING |
| Adjudicator | ______ | Sees both labels and the packet, not the router | PENDING |
| Operator | ______ | Owns data handling and publication | PENDING |

If any role is unfilled, SR0-003 must not start.

## Part C — Explicit authorization (pending)

The operator must initial one option in each group. A blank is **not**
authorization.

### C1. Technical decisions

- [ ] I approve D-02–D-13 **as recommended**.
- [ ] I approve D-02–D-13 **with the changes recorded here**: ______.
- [ ] I reject or defer the following decisions: ______.

### C2. Reviewer appointments

- [ ] I appoint the four roles named in Part B and confirm their independence.
- [ ] I have not appointed the roles; SR0-003 remains blocked.

### C3. SR0-003 execution

- [ ] **SR0-003 is authorized** to select and freeze the sample, prepare reviewer
      packets and freeze the corpus. It does not authorize labels or replay.
- [ ] SR0-003 is **not authorized**.

### C4. Later stages

- [ ] SR0-004 (human labels) is **not authorized** by this record; it requires a
      separate authorization after the frozen corpus is reviewed.
- [ ] SR0-006 (baseline replay) is **not authorized** by this record; it requires a
      separate start signal after the labels and agreement are frozen.

### C5. Follow-up gaps

The operator acknowledges the follow-up register FU-01–FU-04 (router input,
sensitivity, specification and historical evidence gaps) and agrees that Stage 0
does not remediate them.

- [ ] Acknowledged.

## Part D — Signature

```md
Operator: ______________________________
Role: ____________________________________
Date: ____________________________________
Signature: _______________________________

Scope authorized: SR0-003 only [ ]  |  No labels [ ]  |  No replay [ ]  |  No production change [ ]
```

## Part E — Effect of this record

When signed with C3 "authorized" and all of Part B filled:

- SR0-003 may start under the preparation procedure.
- The local eligibility manifest stays the frozen pool basis; any change creates
  a new corpus version and needs operator approval.
- SR0-004 and SR0-006 remain blocked until separately authorized.
- This record does not approve a candidate classifier, a model call, a JEV
  backfill, a runtime flag, a spec amendment, or any production routing change.

If this record is unsigned, no Stage 0 execution is authorized.
