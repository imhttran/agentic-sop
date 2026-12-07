# Operator decision packet — Semantic Routing Stage 0 baseline

Status: **final-authorization packet. No decision is recorded here. Nothing is
authorized.** No sample has been selected, no label has been written, no baseline
replay has been run, and no production code has changed. This document asks for
the decisions, reviewer appointments and explicit authorization the Stage 0 plan
needs before SR0-003 may start.

This revision applies the operator's adjustments: the sensitive-group minimum
stays at 10 (inconclusive if it cannot be met); the candidate-supplied `small`
evidence arm is deferred to Stage 1; the calibration proxy stays disabled; JEV
evidence is neither synthesized nor backfilled; the primary baseline is
`router.Decide`; and the deterministic baseline is kept distinct from the live
adaptive-routing path.

This packet follows the repository's decision-record convention used by
[`PLAN-ACP-EXECUTION-LEASE-WIRING-OPERATOR-APPROVAL-PACKET.md`](PLAN-ACP-EXECUTION-LEASE-WIRING-OPERATOR-APPROVAL-PACKET.md).
The governing scope is the revised PRD,
[`PRD-SEMANTIC-ROUTING-DELTA.md`](../requirements/PRD-SEMANTIC-ROUTING-DELTA.md)
(blob `129299bf`); the original `PRD-SEMANTIC-ROUTING.md` is out of scope. The
The task contract is the untracked draft
`docs/plans/PLAN-SEMANTIC-ROUTING-STAGE-0.md` (named rather than linked because it
is not part of this docs-only PR). The read-only evidence is
[`SEMANTIC-ROUTING-STAGE-0-SR0-001-ASSESSMENT.md`](SEMANTIC-ROUTING-STAGE-0-SR0-001-ASSESSMENT.md).
The preparation artifacts are
[`SEMANTIC-ROUTING-STAGE-0-PREPARATION.md`](SEMANTIC-ROUTING-STAGE-0-PREPARATION.md)
and [`SEMANTIC-ROUTING-STAGE-0-LABELLING-TEMPLATE.md`](SEMANTIC-ROUTING-STAGE-0-LABELLING-TEMPLATE.md).
The pending operator record is
[`SEMANTIC-ROUTING-STAGE-0-OPERATOR-AUTHORIZATION-RECORD.md`](SEMANTIC-ROUTING-STAGE-0-OPERATOR-AUTHORIZATION-RECORD.md);
it is unsigned and approves nothing until the operator fills it.

Source pins: `origin/main` = `7dcc544b`; `HEAD` = `a89e5fbb`; the cited paths are
identical between them; Go 1.27.4 darwin/arm64.

## Current state (2026-12-07)

| Item                      | State                                                                                                                                                                   |
| ------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Governing PRD             | Draft, implementation unauthorized; on `origin/main`                                                                                                                    |
| Stage 0 plan              | Untracked draft; not compile-ready under the current plan schema; no approval                                                                                           |
| SR0-001 assessment        | Complete, read-only; findings recorded                                                                                                                                  |
| Router tests              | Pass (`./internal/router/...`, `./internal/adaptiveroute/...`)                                                                                                          |
| Routing in this project   | Off: `.agent-sdlc/config.yaml` sets neither `SOP_MODEL_ROUTING_ENABLED` nor `models.routing_enabled`                                                                    |
| Early JEV in this project | Off: no `early_jev` configuration                                                                                                                                       |
| Sample                    | Not selected                                                                                                                                                            |
| Labels                    | None                                                                                                                                                                    |
| Baseline replay           | Not run                                                                                                                                                                 |
| Historical records        | 225 `task.md`, 241 `state.json`, 131 `trace.json`, 11 `routing.json`; 0 policy-routed `sop run` records; 0 persisted early-JEV routing evidence                         |
| Eligible pool             | 225 artifact-eligible tasks; local git-ignored manifest `.agent-sdlc/semantic-routing-stage0/eligible-tasks.json` (SHA-256 `7493d3e0…`); no task text, no router output |
| Preparation artifacts     | Eligibility/sampling procedure, blind labelling template, reviewer instructions, disagreement resolution and freeze procedure; no sample frozen, no labels              |
| Lifecycle evidence        | Preserved; no worktree, artifact or uncommitted change was modified                                                                                                     |

## Decision register

No value is recorded until the operator signs. "Recommended" is a proposal with
rationale, not a default.

| ID   | Decision                            | Recommended value                                                                                | Status             | Blocks                                       |
| ---- | ----------------------------------- | ------------------------------------------------------------------------------------------------ | ------------------ | -------------------------------------------- |
| D-01 | Stage 0 scope only                  | Stage 0 only (already decided 2026-12-07, PRD §8.1)                                              | Decided; record it | Nothing                                      |
| D-02 | Adapter contract                    | Complexity-only, raise-only; never `JEVAvailable`, `Risk`, `Sensitive` or `Scope`                | Outstanding        | Stage 1 scope; Stage 0 reporting assumptions |
| D-03 | Stage 1 small-evidence arm          | Defer to Stage 1; no Stage 0 work and no assumption that Stage 1 includes it                     | Outstanding        | Stage 1 PRD scope only                       |
| D-04 | Sample source, unit and exclusions  | `sop run` tasks with `task.md`; one row per task ID; exclude candidate fixtures and router tests | Outstanding        | SR0-003                                      |
| D-05 | Sample size and group minima        | 40 total; JEV-present 10, JEV-absent 10, sensitive 10; inconclusive if a minimum is not met      | Outstanding        | SR0-003, SR0-007                             |
| D-06 | Reviewers and agreement             | Two humans; B labels 20; 80% exact-set; third-human adjudication                                 | Outstanding        | SR0-004                                      |
| D-07 | Entry gate `X` and interval         | `X` = 10% whole-sample under-routing, point estimate; 95% two-sided Clopper–Pearson              | Outstanding        | SR0-006, SR0-007                             |
| D-08 | Optional calibration proxy          | Off                                                                                              | Outstanding        | SR0-006                                      |
| D-09 | JEV-present definition and backfill | Valid persisted early-checkpoint evidence only; no backfill                                      | Outstanding        | SR0-003                                      |
| D-10 | Replay input contract               | `taskfile.Load` counts; `FilesAffected` = 0/unknown; no synthesis                                | Outstanding        | SR0-003, SR0-005                             |
| D-11 | Baseline vs adaptive path           | Primary baseline is `router.Decide`; `adaptiveroute` and historical classes are out of scope     | Outstanding        | SR0-006                                      |
| D-12 | Data handling and publication       | Raw text local; opaque IDs; aggregates only                                                      | Outstanding        | SR0-003–SR0-007                              |
| D-13 | Plan schema / execution path        | Reconcile the plan before any `sop plan`/`sop run`; not needed for the offline evaluation        | Outstanding        | Any SOP execution of the plan                |
| D-14 | Reviewer appointments               | Name reviewers A and B, adjudicator, sensitivity screener; confirm independence                  | Outstanding        | SR0-004                                      |
| D-15 | Explicit authorization              | Record D-02–D-14; authorize **SR0-003 only**; SR0-004 labels separately authorized               | Outstanding        | All of Stage 0                               |

## D-01 — Stage 0 scope (already decided)

The PRD §8 item 1 records "Decided 2026-12-07: this PRD covers Stage 0 only." The
plan treats it as decided. This packet does not reopen it. The operator should
repeat it in the approval record so the decision has an external record, because
SOP does not parse a document's prose status.

What it means: no candidate classifier, no model calls, no shadow mode, no
runtime flag, no `routing.json` schema change, no spec amendment, and no agent or
workflow routing. Stage 1 is a separate PRD, written only if the Entry gate opens.

## D-02 — Confirm the Stage 1 adapter contract (recommended: approve)

The PRD §3 contract is verified against the router code:

- A candidate emits one closed value: `LOW`, `MEDIUM` or `HIGH`.
- The adapter sets `Complexity` only and computes
  `adapted = max(baseline, mapped)`.
- It never sets `JEVAvailable`, `Risk`, `Sensitive` or `Scope`.
- `HIGH → large`. `MEDIUM` changes the class only when the baseline was
  `small`, and then gives `medium`. `LOW`, abstention and invalid output change
  nothing.
- `Signals.Merge` is not used for the adapter.
- Stage 1 must include a replay assertion: adapted class ≥ baseline class on
  every task.

Why approve: `Risk=HIGH` would let a model drive the safety floor; setting
`JEVAvailable` can lower a class through the merge path (verified in
`router.go` L251–267). Complexity-only cannot lower a class. The contract
therefore keeps the spec's "a model must not control routing" boundary intact
for the experiment. The cost is that the adapter cannot deliver the main cost
benefit (more `small` routing); D-03 addresses that separately.

## D-03 — Stage 1 small-evidence arm (recommended: defer)

The PRD §3 states that raise-only cannot reduce cost, and §8 item 3 asks whether
Stage 1 should also cover a candidate that supplies the evidence `small` needs.
That would require a spec amendment if adopted, because the spec says a model
must not control routing.

Recommended: **defer the candidate-supplied-`small` arm to Stage 1.** Stage 0
stays raise-only. This packet does not commit Stage 1 to include the arm; Stage 1
is a separate PRD and will decide its own scope if the Entry gate opens. If it
does include the arm, it must be non-gating, must not change runtime routing, and
must state that adoption needs a spec amendment and a later authorization. This
keeps Stage 0's no-model-call, no-spec-change boundary intact.

## D-04 — Sample source, unit and exclusions (recommended values)

**Source pool (primary).** Recorded `sop run` tasks with a `task.md` under
`.agent-sdlc/runs` (225 in this checkout). The operator selects from these; the
agent does not read the task text.

**Secondary pool, only if a group minimum cannot be met.** The 111 unique task
files under `docs/history/tasks/**/*.md` (81 top-level plus 30 in
subdirectories). Two IDs overlap the run pool (`PREJEV016-S6`,
`PREJEV017-S1`); de-duplicate them rather than counting a task twice. Record the
expansion and why it was needed.

**Unit.** One row per task ID. De-duplicate attempts, fixes and retries of the
same task. Do not count a task twice because it has two run directories.

**Exclusions (recommended):**

- `internal/tests/fixtures/julia/routing-calibration.json` and
  `routing-validation.json`: authored single-label fixtures for a candidate
  classifier, not recorded SOP tasks. Including them would pre-bias Stage 0
  toward Stage 1 and add a candidate-corpus dependency.
- Router unit-test cases: they encode the router's own behaviour and carry no
  task text. The PRD already excludes them unless relabelled blind; recommend
  exclude.
- Prompt-only runs and contrived dogfood/toy tasks that are not representative
  of implementation work. Record every exclusion with a reason.
- Tasks whose typed counts cannot be recovered from the recorded task file.
  Do not fabricate counts.

**Stratification.** The operator should state how the 40 tasks were chosen
across JEV-present/absent, sensitive/non-sensitive, and class difficulty. The
PRD §10 requires the groups to be visible so a skew is not hidden.

## D-05 — Sample size and group minima (recommended values)

| Item                | Recommended  | Rationale                                                                                                                                                                                                                                                                                                                                                                                                               |
| ------------------- | ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Total sample        | **40 tasks** | "Tens rather than hundreds" (PRD §5). 40 supports 10-per-group reporting and a 10% gate at 4/40. A 0/40 result has a 95% exact upper bound of 8.8%, so a clean sample is informative enough for a document-writing decision. 60 would tighten the interval but add 50% more labelling effort.                                                                                                                           |
| JEV-present minimum | **10**       | The plan's value. Expected actual count is **0** because no persisted early-checkpoint evidence exists. The group will therefore be reported as **inconclusive**, not as a pass. Do not backfill (D-09).                                                                                                                                                                                                                |
| JEV-absent minimum  | **10**       | Trivially met by the 40. Allows a descriptive rate with counts and an interval.                                                                                                                                                                                                                                                                                                                                         |
| Sensitive minimum   | **10**       | Operator decision: the sample must include 10 confirmed sensitive tasks. If the pool cannot supply 10, report the group as **inconclusive**; do not relabel non-sensitive tasks or expand into a non-representative pool without a separate approval. Availability is uncertain: only 3 run IDs are explicitly security-named (`SEC-RES-*`), and approval-sensitive candidates must be confirmed by a human pre-screen. |

Group sizes overlap: a sensitive task is also in the JEV-absent group. The total
is 40 distinct tasks, not the sum of group minima.

Why not 100+: the PRD deliberately keeps Stage 0 cheap and uses the point
estimate only to decide whether to write another document. A larger sample would
improve precision but is not required for that triage.

## D-06 — Reviewers, second-reviewer sample and agreement (recommended values)

- **Reviewer A** labels all included tasks with an acceptable set: one class, or
  two adjacent classes (`{small, medium}` or `{medium, large}`; not
  `{small, large}`). Reviewer A is blind to the router output.
- **Reviewer B** independently labels a preselected sample of **20 tasks**.
  Twenty is half the sample, cheap, and gives 16/20 = 80% with a 95% exact
  interval of about [56%, 94%].
- **Agreement floor: 80% exact-set** on the 20 paired tasks. "Agreement" means
  both reviewers' sets are identical (PRD §5). This is a quality-control floor,
  not a statistical gate.
- **Disagreement rule: independent human adjudication before unblinding.** A
  third human, blind to router output, resolves a disagreement; both original
  labels and the adjudicated label are retained. If no adjudicator is available,
  exclude the task and report the exclusion. If agreement is below 80%, or more
  than 10% of tasks remain unresolved, stop for operator disposition before the
  replay.
- **No agent labels and no model labels.** The coding agent may prepare packets
  and code; it does not read the private sample text or assign labels.

Reviewer packets must contain enough task context to label, stripped of the
prior routed class, escalation, outcome and any router reason.

## D-07 — Entry gate `X` and interval (recommended values)

- **`X` = 10%** of the whole sample, using the **point estimate** of
  under-routing and unrounded counts. With 40 tasks, the gate opens at ≥4
  under-routed tasks (4/40 = 10%). The 95% exact interval for 4/40 is about
  [2.8%, 23.7%], which is why the PRD correctly refuses to use the interval for
  this cheap triage gate.
- **Alternative: 5%** (≥2/40). A lower gate errs toward writing the Stage 1
  PRD, which is cheap, but it is more sensitive to one reviewer disagreement.
  Recommend 10% unless the operator explicitly prefers the more eager gate.
- **Reporting interval: 95% two-sided exact Clopper–Pearson**, with counts and
  denominators beside every rate. The PRD requires an exact binomial interval
  but does not fix the confidence; 95% is conventional and conservative for
  small groups.
- **Empty groups** have no rate or interval. **Groups below their minimum** are
  reported as inconclusive, not as pass or fail.

Important interpretation: because the JEV-absent baseline is deterministically
`medium`, the Entry-gate numerator is only tasks whose acceptable set is
**entirely above `medium`** (for this pool, `{large}`). A `{small}`-only
acceptable set is over-routing, not under-routing, and **must not count toward
the gate** (PRD §7). Report over-routing separately. A high under-routing rate is
a real finding about missing typed evidence, but it is not by itself proof that a
semantic classifier is the right remedy; the PRD's default branch is to extend
the existing router with typed signals. The report must say this.

## D-08 — Optional calibration proxy (recommended: off)

Recommend **off**. The assessment found no usable denominator:

- 131 `trace.json`: 121 have no `routing_source` and are all `large`; 10 are
  `manual_override` (6 `large`, 4 `medium`); **0 are `policy`, 0 are `small`**.
- 11 `routing.json`: all `manual_override`, `jev_available=false`, typed counts
  all `0`.
- `.sop-evidence` has 2 `policy` records, but both are `sop prompt` runs, not
  `sop run`, and both carry zero typed counts.
- Most traces lack the source field: 106 of the 116 schema-v7 traces, and all
  schema 4/5 traces. Only the 10 manual overrides record one.

If the operator nevertheless wants the proxy, restrict it to
`routing_source=policy`, report coverage (expected near zero), label it an
escalation-rate proxy, and never use it as ground truth or as an Entry gate
input. Old runs may predate the current routing rules.

## D-09 — JEV-present definition and no-backfill (recommended)

Define **JEV-present** only as: a valid `TASK_TRIAGE` or `PRE_EXECUTION`
structured evidence artifact exists for the task and passes `ev.Validate()`.
Define **JEV-absent** as no such artifact, including runs where early JEV was
off. Record **unavailable/malformed** separately if an artifact exists but is
invalid; the router treats it as absent, so it belongs in the JEV-absent
analysis with a footnote.

Do **not** run JEV to fill the JEV-present group. That is a model call and is
outside Stage 0. The expected count is 0, so the group is inconclusive; Stage 1
inherits the JEV-backfill comparator (PRD §9). Do not treat the decision-quality
`jev.json` artifacts under `docs/reports/evidence` as routing evidence: they are
`PASS` records without the routing categories or complexity.

## D-10 — Replay input contract (recommended)

Replay the production contract, not an idealized one:

- `AcceptanceCriteria` and `Dependencies` are extracted deterministically with
  `taskfile.Load` from the recorded task file.
- `FilesAffected` remains `0`/unknown because the `sop run` seam never populates
  it. Record that as a limitation; do **not** synthesize a file count from the
  task text or the diff.
- If a recorded `routing.json` carries non-zero typed signals, prefer it as the
  recorded input; otherwise use the task-file counts. In this checkout all 11
  artifacts have zero counts, so the task file is the source.
- Do not run the router on text. Do not add a keyword or semantic feature.

A file-count sensitivity analysis is a separate, clearly labelled variant if the
operator wants it; it is not the baseline.

## D-11 — Baseline vs live adaptive path (recommended)

The primary baseline is **`router.Decide` on the typed inputs**, and nothing else.
Keep it distinct from the live path:

- `router.Decide` is the deterministic, pure baseline Stage 0 measures.
- `internal/adaptiveroute` is a live post-router layer that may raise the class
  from recorded outcomes. It is **out of scope**: Stage 0 must not call it,
  emulate it, or report its output as the baseline.
- Historical `class`, `routing_source`, escalation and outcome are not the
  baseline: a manual override bypasses the router; escalation replaces the
  class; adaptive routing may raise it; older traces lack the source field.
- If a recorded `routing.json` carries non-zero typed signals, prefer it as the
  recorded input; otherwise use the task-file counts. In this checkout all 11
  artifacts have zero counts, so the task file is the source.

The report must say "deterministic router baseline" and note that the live
execution path may differ because of manual override, escalation or adaptive
routing. This is follow-up item FU-03; do not reconcile it in Stage 0.

## D-12 — Data handling and publication (recommended)

- Raw task text stays local and access-controlled. The agent does not read it
  into any artifact.
- Reviewer packets are local and separate from replay inputs and outputs.
- Published evidence uses opaque task IDs, group membership, counts, acceptable
  sets and routed classes; no task text, no sensitive identifiers, no
  before/after prose.
- `.agent-sdlc` is git-ignored (`*`), so run records are not committed. If a
  task file must be referenced, cite its opaque ID and hash, not its text.
- No raw task text in Git, PR descriptions, review comments, logs or model
  prompts. No model calls at all in Stage 0.

## D-13 — Plan schema and execution path (recommended)

The Stage 0 plan uses `## SR0-001 — Title` stage headings, which the parser
recognizes, but its `Dependencies:` and `Acceptance:` lines are inline prose,
not `###` field headings. `parseRenderedPlan` recognizes `### Dependencies` and
`### Acceptance Criteria` (`internal/planner/markdown.go` L157–182); inline
prose becomes objective text and the acceptance criteria are not compiled. The
draft also has no `## Project`, `## Summary`, capability inventory or assumptions.

Recommendation: keep the plan as a **task contract** for the offline Stage 0
work. If the operator wants SOP to compile or run it (`sop plan` / `sop run`),
reconcile it to the current schema first and record the new digest. Do not
compile it as-is and assume the acceptance criteria were captured.

## D-14 — Reviewer appointments and independence (recommended)

Name the people before SR0-003 freezes the sample:

- **Reviewer A** labels all 40 tasks.
- **Reviewer B** independently labels the 20-task paired subset.
- **Adjudicator** is a third human who resolves disagreements before unblinding.
- **Sensitivity screener** marks sensitive/non-sensitive before replay. Prefer the
  operator or a person who is not Reviewer A or B; if Reviewer A also screens,
  record the sensitivity flags before any acceptable-set label is written.

Independence requirements: no reviewer sees the router output, historical class,
reason, escalation, outcome or the other reviewer's labels; no reviewer uses an AI
or model to generate a label. A reviewer who authored a task discloses it, and the
operator decides whether to reassign. If a role cannot be filled, stop before
SR0-003.

## D-15 — Explicit authorization before SR0-003 (recommended)

Record D-02–D-14 in the approval record and authorize **SR0-003 only** (sample
selection and freeze). This packet does not authorize labelling, scoring or the
baseline replay:

- SR0-003 may start only after the record is signed and the reviewer appointments
  are named.
- SR0-004 (labels) requires a second explicit authorization after the operator
  reviews the frozen corpus and the reviewer packets.
- SR0-006 (replay) requires its own start signal after the labels and agreement
  are frozen. No model call and no production change are authorized at any point.

Until the SR0-003 authorization is recorded:

- no sample selection or freeze;
- no reviewer packets;
- no labels;
- no scorer beyond a test-only prototype that uses synthetic fixtures;
- no baseline replay;
- no Stage 1 PRD.

The SR0-001 assessment, this packet, the preparation document and the labelling
template are the only artifacts produced at this boundary.

## Proposed §7 values (to be recorded by the operator, not by this packet)

| Item               | Condition                                                                          | Recommended                                                                                 | Recorded value                                          |
| ------------------ | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| Minimum group size | Each reported group has at least this many tasks; a smaller group is inconclusive. | JEV-present 10; JEV-absent 10; sensitive 10                                                 | JEV-present ______; JEV-absent ______; sensitive ______ |
| Label agreement    | Inter-reviewer exact-set agreement is at least this rate.                          | 80% on 20 paired tasks                                                                      | ______                                                  |
| Disagreement rule  | How a disagreement is resolved.                                                    | Third human adjudicator, blind; exclude if unresolved; stop if below floor or >10% excluded | ______                                                  |
| Entry gate `X`     | Whole-sample under-routing point estimate at or above `X` opens Stage 1.           | 10% (≥4/40), unrounded counts; alternative 5% (≥2/40)                                       | `X` = ______                                            |
| Reporting interval | Exact binomial interval per group.                                                 | 95% two-sided Clopper–Pearson                                                               | ______                                                  |
| Sampling method    | How tasks are chosen and stratified.                                               | Operator-selected stratified sample; 40 tasks; one row per task ID; exclusions recorded     | ______                                                  |

If any value is blank when the first run is due, **do not start the run** (PRD
§7).

## Approval record template

```md
# Operator decision — Semantic Routing Stage 0 baseline

**Status:** <APPROVED | REJECTED | DEFERRED> — decided by <name> on <YYYY-MM-DD>.

- **D-01 — scope:** Stage 0 only. <confirmed>
- **D-02 — adapter:** complexity-only, raise-only; never JEVAvailable, Risk,
  Sensitive or Scope. <approved | approved with changes: … | rejected>
- **D-03 — Stage 1 small-evidence arm:** deferred to Stage 1. <confirmed | rejected>.
- **D-04 — sample source/unit/exclusions:** <approved as recommended | changes:
  …>.
- **D-05 — sample size and minima:** total <40>; JEV-present <10>; JEV-absent
  <10>; sensitive <10>; inconclusive if a minimum is not met. <confirmed>
- **D-06 — review protocol:** second-reviewer sample <20>; agreement floor <80%>;
  disagreement rule <third human adjudicator; exclude unresolved; stop below
  floor or >10% unresolved>.
- **D-07 — gate:** X = <10%> (alternative 5%); interval <95% two-sided
  Clopper–Pearson>.
- **D-08 — proxy:** <off | on, policy-only>.
- **D-09 — JEV-present:** valid persisted early-checkpoint evidence only; no
  backfill. <approved>
- **D-10 — replay inputs:** `taskfile.Load` counts; `FilesAffected=0/unknown`;
  no synthesis. <approved>
- **D-11 — baseline:** primary is `router.Decide`; `adaptiveroute` and
  historical classes are out of scope. <approved>
- **D-12 — data handling:** raw text local; opaque IDs; aggregates only.
  <approved>
- **D-13 — plan schema:** <task contract only | reconcile before SOP execution>.
- **D-14 — reviewer appointments:** A <name>; B <name>; adjudicator <name>;
  sensitivity screener <name>; independence confirmed <yes | no>.
- **D-15 — authorization:** SR0-003 <authorized | not authorized>; SR0-004 labels
  <not authorized | separately authorized>; SR0-006 replay <not authorized |
  separately authorized>.
- **Expiry / review date:** <…>.
- **Evidence:** SR0-001 assessment, this packet, the preparation document, the
  labelling template, the local eligibility manifest hash, the plan, and the PRD.
```

## Post-approval sequence (not executed)

1. SR0-003 (authorized by D-15 only): freeze the sample, manifest, group
   membership, typed inputs and exclusions. Keep raw text local. Do not start
   SR0-004.
2. SR0-004 (separate authorization): obtain blind labels; compute exact-set
   agreement before adjudication; apply the disagreement rule; stop if below the
   floor. No AI or model labels.
3. SR0-005: build the minimal test-only/review-folder scorer that imports the
   existing router and `taskfile`; validate with synthetic fixtures; no
   production diff and no network.
4. SR0-006 (separate start signal): replay the deterministic `router.Decide` on
   the frozen inputs; keep `adaptiveroute` out of scope; verify hashes and gate
   values; record counts and intervals; run no model.
5. SR0-007: apply the gate, report by group, and record the Stage 1
   recommendation or the no-change outcome. A Stage 1 PRD, if recommended, is a
   separate authorization.

## Evidence index

- `docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` — governing scope.
- `docs/plans/PLAN-SEMANTIC-ROUTING-STAGE-0.md` — task contract (untracked).
- `docs/plans/SEMANTIC-ROUTING-STAGE-0-SR0-001-ASSESSMENT.md` — verified findings
  and follow-up gap register FU-01–FU-04.
- `docs/plans/SEMANTIC-ROUTING-STAGE-0-PREPARATION.md` — eligibility, sampling,
  disagreement resolution and freeze procedure.
- `docs/plans/SEMANTIC-ROUTING-STAGE-0-LABELLING-TEMPLATE.md` — blind packet,
  reviewer instructions and label form.
- `docs/plans/SEMANTIC-ROUTING-STAGE-0-OPERATOR-AUTHORIZATION-RECORD.md` — pending
  operator record; the recommended decisions are proposed, not approved.
- `.agent-sdlc/semantic-routing-stage0/eligible-tasks.json` — local git-ignored
  eligibility manifest, SHA-256 `7493d3e0…`; no task text, no router output.
- `internal/router/router.go` — `SignalsFrom`, `Merge`, `decideClass`,
  `qualifiesSmall`.
- `internal/cli/routing.go` — `routingForTask`, `evidenceFrom`,
  `routingEvidence`.
- `internal/cli/early_jev.go` — evidence validation and failure handling.
- `internal/adaptiveroute/adaptiveroute.go` — live escalation-only post-layer.
- `internal/model/model.go` — class order and validity.
- `internal/runtrace/trace.go` — `Execution.RoutingSource`, `FileName`.
- `docs/specs/MODEL-ROUTING.md` — decision rules; "Proposed / Future" is
  incomplete for the live CTX-011 mechanism.
- `docs/specs/OPENJEV.md` — §17 not-implemented decision layer; §18 early
  checkpoints.
- `.agent-sdlc/runs` — local, git-ignored historical records.
- `.sop-evidence`, `docs/reports/evidence` — archived routing/JEV artifacts.

## Not requested

- No production code, runtime flag, `routing.json` schema, spec or configuration
  change.
- No semantic classifier, candidate run, model call, shadow mode or new routing
  authority.
- No sample selection, labelling, baseline replay or Stage 1 PRD.
- No AI-generated or model-generated labels; all labels are independent human
  labels.
- No edit to existing worktrees, uncommitted changes or SOP lifecycle evidence.
- No commit, push, merge or PR.
