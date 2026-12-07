# Semantic Routing Stage 0 — preparation: eligible pool, sampling, blind labelling, disagreement resolution and corpus freeze

Status: **preparation only.** No sample is frozen, no label is written, no router
is run on the sample, and no production code changes. This document prepares
SR0-003 and SR0-004; it does not execute them. SR0-003 may start only after the
operator records the decisions and the explicit authorization in the
[decision packet](PLAN-SEMANTIC-ROUTING-STAGE-0-OPERATOR-DECISION-PACKET.md).

Boundary:

- Primary baseline is `router.Decide` on typed inputs. The live
  `internal/adaptiveroute` path and historical classes are out of scope (see
  follow-up FU-03).
- No JEV evidence is synthesized or backfilled (D-09).
- No AI-generated or model-generated labels. All labels are independent human
  labels (D-14).
- Label reviewers see task packets only; they do not see router outputs,
  historical classes, reasons, escalations or outcomes.

Source pins: `origin/main` = `7dcc544b`; `HEAD` = `a89e5fbb`; Go 1.27.4.
Assessment: [`SEMANTIC-ROUTING-STAGE-0-SR0-001-ASSESSMENT.md`](SEMANTIC-ROUTING-STAGE-0-SR0-001-ASSESSMENT.md).
Template: [`SEMANTIC-ROUTING-STAGE-0-LABELLING-TEMPLATE.md`](SEMANTIC-ROUTING-STAGE-0-LABELLING-TEMPLATE.md).

## 1. Eligible historical pool

The primary pool is the recorded `sop run` tasks in this checkout with a
`task.md` under `.agent-sdlc/runs` (225 tasks). The pool is identified from
artifacts and typed counts only; no task text is copied into this document or
into the PR.

Eligibility criteria:

- a recorded `sop run` task directory with a `task.md`;
- an acceptance-criteria section with at least one item (all 225 pass);
- acceptance-criteria and dependency counts recoverable deterministically from
  the task file (`taskfile.Load` or the same heading/bullet parse);
- no required JEV evidence: the router input is JEV-absent unless a valid
  persisted early-checkpoint artifact is found (none is, D-09);
- sensitivity is **not** inferred by the agent; it is marked by a human
  pre-screen (Section 3);
- the task is not a candidate fixture, router test, prompt-only run, contrived
  dogfood/toy task, duplicate base ID, or unparseable task.

Aggregate eligibility (from the local manifest, 2026-12-07):

| Measure                                     | Count                            |
| ------------------------------------------- | -------------------------------- |
| Recorded `task.md` rows                     | 225                              |
| Artifact-eligible (acceptance criteria ≥ 1) | 225                              |
| Dependencies = 0                            | 223                              |
| Dependencies > 0                            | 2                                |
| Acceptance criteria ≤ 3                     | 62                               |
| Acceptance criteria 4–6                     | 129                              |
| Acceptance criteria ≥ 7                     | 34                               |
| JEV-present                                 | 0                                |
| Sensitivity marked                          | 0 (225 pending human pre-screen) |

Local manifest: `.agent-sdlc/semantic-routing-stage0/eligible-tasks.json`
(git-ignored, not in the PR). SHA-256:
`7493d3e0bd34c9aaa381fb7300e637e2dce4a9c87406a3dddea8a32bfdce9814`.
It contains real task IDs, typed counts, task-file hashes and a
`pending_human_screen` sensitivity flag. It contains no task text and no router
output.

Secondary pool, only if a group minimum cannot be met and the operator approves:
the 111 unique task files under `docs/history/tasks/**/*.md`. Two IDs overlap the
run pool (`PREJEV016-S6`, `PREJEV017-S1`); de-duplicate them. Record the
expansion and why it was needed.

Excluded from the primary pool: `internal/tests/fixtures/julia/routing-*.json`
(authored candidate-classifier fixtures), router unit-test cases, prompt-only
runs, contrived dogfood/toy tasks, and any task whose typed counts cannot be
recovered from the task file. Exclusions are recorded with a reason.

The 225-row manifest is a **candidate pool**, not the 40-task sample. The sample
is selected under Section 3 and frozen under Section 7.

## 2. What the sample must contain

- 40 distinct tasks, one row per task ID.
- JEV-absent: at least 10 (the pool has 225).
- JEV-present: at least 10. The pool has **0** persisted early-checkpoint
  evidence artifacts; the group is therefore expected to be **inconclusive**.
  Do not backfill (D-09).
- Sensitive: at least 10 confirmed sensitive tasks. If the pool cannot supply
  10 after a documented screen, the group is **inconclusive**; do not relabel
  non-sensitive tasks and do not expand into a non-representative pool without a
  separate approval.
- A spread across acceptance-criteria bands so the sample is not all one
  difficulty. The selection is based on task metadata and the human sensitivity
  screen, never on router output or historical class.

## 3. Proposed sampling procedure

### Step 0 — Freeze the eligibility basis

Freeze `.agent-sdlc/semantic-routing-stage0/eligible-tasks.json` and record its
SHA-256. The pool and counts must not change after selection.

### Step 1 — Human sensitivity pre-screen

Who: the operator or a designated screener who is preferably not Reviewer A or
B. If Reviewer A screens, the sensitivity flags must be recorded before any
acceptable-set label is written.

What: read the task text locally and mark `sensitive` / `not sensitive` using the
seven spec categories: security, credentials/secret sensitivity, destructive or
irreversible operations, approval-sensitive work, medical data, financial data,
personal data. This is a binary metadata screen, not the acceptable-set label.
Do not record a class and do not consult router output or historical routing
artifacts.

Coverage: screen enough of the 225 to find 10 confirmed sensitive tasks. Recommend
screening at least 80 tasks across the acceptance-criteria bands and the
security/approval-oriented task families. If fewer than 10 sensitive tasks are
found after screening the full pool, record the shortfall; the sensitive group is
inconclusive.

### Step 2 — Stratified selection

Use a recorded random seed. Do not hand-pick by class, outcome or historical
reason.

1. Include all confirmed sensitive tasks up to 10. If more than 10 are
   confirmed, select 10 at random with the recorded seed. If fewer than 10,
   include all and record the shortfall.
2. Fill the remaining slots with non-sensitive tasks, stratified across
   acceptance-criteria bands (approximately one third each at ≤3, 4–6, ≥7 where
   available).
3. If the pool cannot fill 40 under these rules, record the shortfall and stop
   for operator disposition; do not top up with excluded or unrepresentative
   tasks.

The JEV-present group cannot be filled; report it as inconclusive by
construction. The JEV-absent group is the whole sample.

### Step 3 — Blind packet assembly

Assign opaque IDs (`SR0-T001` … `SR0-T040`) using a random permutation. Keep the
opaque-to-real mapping in a local, access-controlled file; do not commit it.

Build each reviewer packet from the task file only. Include:

- opaque ID;
- task title, description, acceptance criteria and dependencies;
- the neutral class definitions and the blank label form from the template.

Exclude every routing/history artifact: `routing.json`, `trace.json`,
`report.json`, `review.json`, `validation.json`, `metrics.json`, `state.json`,
`plan.md`, `implementation.md`, `fix-*.md`, `attempt.txt`, `diff.patch`, any
"Model routing" block, any class or reason, any escalation or outcome, and any
other reviewer's labels.

The assembly checklist is in Section 4. Do not send task text to any model or
external service.

### Step 4 — Reviewer assignment

- Reviewer A labels all 40 opaque IDs.
- Reviewer B independently labels a preselected 20-task subset, chosen with the
  recorded seed and spanning sensitive/non-sensitive and the acceptance-criteria
  bands.
- Reviewer A and B must not communicate about labels, and neither may see the
  other's forms.
- The adjudicator receives only disagreements, after the agreement calculation.

### Step 5 — Freeze and hand off

Freeze the manifest, sensitivity screen, selected 40, opaque mapping, packets,
assignment list, blank forms, seed and hashes (Section 7). Then stop. Labelling
(SR0-004) requires a separate authorization.

## 4. Blind packet assembly checklist

Before a packet leaves the local preparation area, verify:

- [ ] The packet contains only the opaque ID, task content and blank form.
- [ ] No `routing.json`, `trace.json`, `report.json`, `review.json`,
      `validation.json`, `metrics.json`, `state.json`, `plan.md`,
      `implementation.md`, `fix-*.md`, `attempt.txt` or `diff.patch` is included.
- [ ] No class (`small`/`medium`/`large`), router reason, escalation, outcome,
      source, provider or model appears anywhere in the packet.
- [ ] No historical routing decision, including a manual override, appears.
- [ ] The packet does not identify the other reviewer or the adjudicator.
- [ ] The file is stored locally and is not committed to Git.

A reviewer who finds any of the excluded information should stop and return the
packet to the operator.

## 5. Reviewer independence and the no-AI-label rule

- Reviewers do not open `.agent-sdlc/runs/*/routing.json`, `trace.json`,
  `report.json`, `review.json` or any other routing/history artifact.
- Reviewers do not run `sop`, the router, or any model.
- Reviewers do not use an AI assistant, a classifier or a model to generate or
  suggest a label. The label is the reviewer's independent human judgement.
- Reviewer A and Reviewer B do not discuss a task or compare labels.
- A reviewer who authored a task discloses it; the operator decides whether to
  reassign.
- No sample task text is posted in Git, a PR, a chat, a log or a model prompt.

## 6. Disagreement-resolution procedure

1. Compute **exact-set agreement** on the 20 paired tasks before any
   adjudication. Agreement means both reviewers' acceptable sets are identical.
2. Record the agreement numerator, denominator and rate.
3. If agreement is at least the approved floor (recommended 80%, i.e. 16/20):
   send each disagreement to the adjudicator.
4. The adjudicator sees both original labels and the same blind packet, but not
   the router output, the historical class, the outcome or any other task's
   labels. The adjudicator records a final acceptable set.
5. Retain both original labels, the adjudicated label, the denominator and every
   exclusion.
6. If agreement is below the floor, or more than 10% of tasks remain unresolved,
   **stop before replay** and return the corpus to the operator for disposition.
7. If no adjudicator is available, exclude the disagreement and report it; do not
   substitute an AI label or a third model's opinion.

## 7. Corpus-freeze procedure

Freeze in three stages.

### Freeze A — before labels (part of SR0-003)

Freeze and hash:

- `eligible-tasks.json` (eligibility basis);
- the sensitivity-screen file (task IDs + sensitive/not + screener + date);
- the selected 40 IDs and group membership;
- the opaque-to-real mapping (local only);
- the 40 reviewer packets and the 20-task B subset;
- the assignment list, the random seed and the blank label form;
- the approved §7 values (group minima, agreement floor, disagreement rule,
  `X`, interval, sampling method).

### Freeze B — after labels and adjudication (part of SR0-004)

Freeze and hash:

- Reviewer A's original forms;
- Reviewer B's original forms;
- the exact-set agreement report;
- the adjudicated labels and unresolved/excluded list;
- the final label manifest.

### Freeze C — before replay (part of SR0-006)

Freeze the final labels, the typed inputs, the gate values and the scorer
version. Replay only against this freeze.

### Freeze record template

```md
# SR0 corpus freeze — <A | B | C>

- Corpus version: SR0-CORPUS-v<N>
- Date / operator:
- Eligibility manifest SHA-256:
- Sensitivity screen SHA-256:
- Selected-sample manifest SHA-256:
- Opaque mapping SHA-256 (local only):
- Reviewer packet set SHA-256:
- Assignment list / seed SHA-256:
- Label manifest SHA-256 (B/C):
- Agreement report SHA-256 (B):
- Approved gate values: JEV-present __ / JEV-absent __ / sensitive __;
  agreement __; X __; interval __
- Exclusions and reasons:
- Reviewer IDs (not names in published artifacts):
- Signature:
```

Rules: a frozen corpus is immutable. Any change creates a new corpus version and
requires operator approval; do not edit a frozen manifest, packet or label.
Raw task text and the opaque mapping stay local and access-controlled.

## 8. Follow-up gap register (not remediated in Stage 0)

These are the discovered gaps. They are recorded separately so Stage 0 does not
absorb them into the baseline result. Full evidence is in the assessment §9.

| ID    | Gap                                                                                                                               | Stage 0 treatment                                                                           | Do not do in Stage 0                                                          |
| ----- | --------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| FU-01 | Router input gap: `FilesAffected` is never populated by `sop run`; the file-count bound is not exercised.                         | Replay uses `FilesAffected=0`/unknown; a file-count variant is separate and labelled.       | Do not synthesize file counts or change the router input.                     |
| FU-02 | Sensitivity gap: the router sees sensitivity only through typed JEV categories; JEV-absent sensitive tasks return `medium`.       | The sensitive group is measured by human pre-screen and reported separately.                | Do not add an independent sensitivity signal or an automatic sensitive label. |
| FU-03 | Specification gap: `MODEL-ROUTING.md` is incomplete for the live CTX-011 `adaptiveroute`; persisted classes are not the baseline. | Primary baseline is `router.Decide`; adaptive path and historical classes are out of scope. | Do not amend the spec or call/emulate `adaptiveroute`.                        |
| FU-04 | Historical evidence gap: 0 policy-routed `sop run` records, 0 JEV-present, sparse `routing.json`.                                 | Proxy off; JEV-present inconclusive; inputs reconstructed from `task.md`.                   | Do not backfill JEV or treat historical classes as the baseline.              |

## 9. Remaining operator decisions, reviewer assignments and authorization

### Decisions still outstanding

The pending sign-off form is
[`SEMANTIC-ROUTING-STAGE-0-OPERATOR-AUTHORIZATION-RECORD.md`](SEMANTIC-ROUTING-STAGE-0-OPERATOR-AUTHORIZATION-RECORD.md).
It is unsigned and records the recommended decisions as proposals only.

| ID   | What is needed                     | Recommended                                                                                               |
| ---- | ---------------------------------- | --------------------------------------------------------------------------------------------------------- |
| D-02 | Adapter contract                   | Complexity-only, raise-only; never `JEVAvailable`, `Risk`, `Sensitive`, `Scope`                           |
| D-03 | Stage 1 small-evidence arm         | Defer to Stage 1; no Stage 0 work                                                                         |
| D-04 | Sample source, unit and exclusions | Primary `sop run` `task.md` pool; one row per task; exclude fixtures/tests/contrived tasks                |
| D-05 | Sample size and minima             | 40 total; JEV-present 10; JEV-absent 10; sensitive 10; inconclusive if not met                            |
| D-06 | Review protocol                    | A labels 40; B labels 20; 80% exact-set; third-human adjudication; stop if below floor or >10% unresolved |
| D-07 | Gate and interval                  | X = 10% (≥4/40); 95% two-sided Clopper–Pearson                                                            |
| D-08 | Calibration proxy                  | Off                                                                                                       |
| D-09 | JEV-present definition             | Valid persisted early-checkpoint evidence only; no backfill                                               |
| D-10 | Replay inputs                      | `taskfile.Load` counts; `FilesAffected=0`/unknown; no synthesis                                           |
| D-11 | Baseline vs adaptive               | Primary `router.Decide`; adaptive path and historical classes out of scope                                |
| D-12 | Data handling                      | Raw text local; opaque IDs; aggregates only                                                               |
| D-13 | Plan schema                        | Task contract only, or reconcile before any SOP execution                                                 |
| D-14 | Reviewer appointments              | Name A, B, adjudicator and sensitivity screener; confirm independence                                     |
| D-15 | Explicit authorization             | Record D-02–D-14; authorize SR0-003 only                                                                  |

### Reviewer assignment table

| Role                 | Name   | Responsibility                              | Independence check                                           |
| -------------------- | ------ | ------------------------------------------- | ------------------------------------------------------------ |
| Sensitivity screener | ______ | Mark sensitive/not before replay            | Not a label reviewer preferred; flags recorded before labels |
| Reviewer A           | ______ | Label all 40                                | Blind to router/history and B's labels; no AI labels         |
| Reviewer B           | ______ | Label the 20-task subset                    | Blind to router/history and A's labels; no AI labels         |
| Adjudicator          | ______ | Resolve disagreements before unblinding     | Sees both labels and the packet, not the router              |
| Operator             | ______ | Approve decisions, freeze and authorization | Owns the data-handling and publication decision              |

### Authorization checklist before SR0-003

- [ ] D-02 adapter contract approved.
- [ ] D-03 small-evidence arm deferred to Stage 1.
- [ ] D-04 eligibility criteria and sampling procedure approved.
- [ ] D-05 40 / 10 / 10 / 10 values recorded.
- [ ] D-06 review protocol and 80% floor recorded.
- [ ] D-07 `X` = 10% and 95% Clopper–Pearson recorded.
- [ ] D-08 proxy off.
- [ ] D-09 no JEV backfill.
- [ ] D-10 replay input contract and `FilesAffected` limitation accepted.
- [ ] D-11 deterministic baseline vs adaptive path recorded.
- [ ] D-12 data handling and publication rules recorded.
- [ ] D-13 plan schema/execution path recorded.
- [ ] D-14 all reviewer roles named and independence confirmed.
- [ ] D-15 explicit statement: "SR0-003 is authorized; SR0-004 and SR0-006 are
      not."

If any box is unchecked, **do not start SR0-003**. No sample freeze, packet,
label, scorer or replay is authorized by this preparation document.

## 10. Boundary and evidence

- No sample selected or frozen; no labels; no baseline replay; no model call.
- No production code, runtime flag, spec, `routing.json` schema or router change.
- No AI-generated labels.
- Existing worktrees, uncommitted files and `.agent-sdlc` lifecycle evidence are
  preserved; the only new local artifact is the git-ignored eligibility manifest.
- Evidence: assessment §1–§9; decision packet D-02–D-15; labelling template;
  local manifest hash above.
