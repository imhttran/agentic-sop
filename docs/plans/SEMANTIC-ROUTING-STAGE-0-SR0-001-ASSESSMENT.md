# SR0-001 — Architecture assessment: deterministic router baseline

Status: **assessment complete, read-only.** Records findings only. No
implementation, runtime change, runtime flag, semantic classifier, model call,
sample selection, labelling, or evaluation run. This document authorizes nothing.

Source pins:

- `origin/main` = `7dcc544be3fb8d24eda89379148c2b3889466698` (fetched 2026-12-07).
- Governing PRD: `docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md`, blob
  `129299bf62b7ab2ed029b98c913f645a10437d82`.
- Task contract: `docs/plans/PLAN-SEMANTIC-ROUTING-STAGE-0.md` (untracked draft
  in the working tree; no ref contains it).
- Working checkout `HEAD` = `a89e5fbb8d1ae5657d6d6032b05cea962d5014a9`. The
  paths cited below are **identical** between `HEAD` and `origin/main`
  (`internal/router`, `internal/adaptiveroute`, `internal/cli/routing.go`,
  `internal/jev`, `internal/model`, `internal/runtrace`,
  `docs/specs/MODEL-ROUTING.md`, `docs/specs/OPENJEV.md`).
- Toolchain: `go version go1.27.4 darwin/arm64`.

Inputs read: the revised PRD and Stage 0 plan; `MODEL-ROUTING.md`,
`OPENJEV.md`, `RECOVERY.md`; the router, adaptive-routing, JEV, model, run-trace
and CLI routing code; router and adaptive-routing tests; the local run records
under `.agent-sdlc/runs` and the archived evidence under `.sop-evidence` and
`docs/reports/evidence`. The original `PRD-SEMANTIC-ROUTING.md` is **not** the
governing scope and was not assessed as a target.

Method: source and spec reading; focused existing tests
(`go test ./internal/router/... ./internal/adaptiveroute/...`); read-only
counting of local artifacts. No router replay, no candidate, no model call, and
no raw task text was read into any evidence artifact.

## 1. Verified entry point and input contract

The `sop run` seam is `internal/cli/routing.go:routingForTask` (L65–168). It is
called after the pre-execution checkpoint, so the freshest early evidence is
used and no implementation work precedes the decision.

The input contract is narrower than the PRD's prose suggests:

- Task structure is only `AcceptanceCriteria: len(spec.AcceptanceCriteria)` and
  `Dependencies: len(spec.Dependencies)` (L99–102). `FilesAffected` is **not**
  populated, so it is always `0` (unknown).
- Signals start as `router.SignalsFrom(nil, task)` and are merged with
  `router.SignalsFrom(ev, task)` for each of the two early checkpoints that
  produced usable evidence (`task_triage`, `pre_execution`) (L103–113).
- `router.Decide(sig)` selects the class (L115). A manual `--model-class`
  override wins earlier (L80–94); a recovery escalation wins over both (L71–79).
- Sensitive work re-resolves to the configured sensitive model when one is set;
  otherwise it stays on the class the router selected (L119–135).
- When routing is enabled, `adaptiveroute.Route` may then raise the class from
  accumulated run evidence (L136–147). It never lowers the class and is skipped
  for sensitive work.

The router itself (`internal/router/router.go`) is pure and deterministic:

- `SignalsFrom` (L165–245) derives Risk, Complexity, Scope, `CrossCutting`,
  `RequiresContext`, `Sensitive` and `Confidence` from typed JEV items and the
  checkpoint's optional `Complexity` rating. It performs no string matching.
- `decideClass` (L307–324) applies the documented precedence exactly:
  `Risk=HIGH → large`, `Complexity=HIGH → large`, cross-cutting → large,
  multi-file → medium, no JEV evidence → medium, `qualifiesSmall → small`,
  otherwise medium.
- `qualifiesSmall` (L329–339) requires `JEVAvailable`, low risk, low complexity,
  single-file scope, no cross-cutting change, no missing context,
  `FilesAffected <= 1`, `AcceptanceCriteria <= 3`, and `Dependencies == 0`.
- `Confidence` is never read by a decision rule (L298).
- `Decide` carries `Sensitive` as a flag and classifies sensitive work as
  `large` through the risk floor, not through a separate rule.

Class order and validity are `model.Classes = {small, medium, large}`
(`internal/model/model.go` L56–66). The router is off by default;
`applyRoutingEnabled` (`internal/cli/modelroute.go` L48–59) turns it on only via
`SOP_MODEL_ROUTING_ENABLED` or `models.routing_enabled`. The project's
`.agent-sdlc/config.yaml` sets neither, so routing is off in this checkout.

## 2. JEV evidence handling

Verified as fail-closed:

- A checkpoint result is usable only when it ran and did not fail
  (`evidenceFrom`, `internal/cli/routing.go` L407–413).
- `runJEVCheckpoint` calls `ev.Validate()`; invalid evidence sets
  `ProviderFailed` and is never read as a pass (`internal/cli/early_jev.go`
  L279–292).
- `SignalsFrom` independently treats `nil` or an invalid `Status` as JEV-absent
  (`router.go` L177–179). An unknown status therefore returns the safe default,
  not a clean result.
- A valid `PASS` with no findings sets `JEVAvailable = true` and can enable
  `small` if the structural bounds pass. This matches the spec ("without JEV
  evidence the router must not select small").
- Sensitivity comes only from `jev.Category.Sensitive()`: `security`,
  `destructive`, `credential_sensitivity`, `approval_sensitive`, `medical_data`,
  `financial_data`, `personal_data` (`internal/jev/evidence.go` L196–209). Any
  such item floors risk to HIGH, so the class is `large` and `Sensitive` is set.

Consequence: **a sensitive task with no JEV evidence is invisible to the
router** and returns `medium` (unless some other signal forces `large`, which
cannot happen without JEV). This confirms the PRD's anticipated baseline
finding; it is a verified property, not a reviewer inference.

## 3. Findings (verified code vs. document)

| ID   | Finding                                                                                                                                                                                                                                                                                                                                                                   | Evidence                                                                                 | Disposition                                                                                                                                                                           |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| F-01 | The documented "file count" input is never supplied by the `sop run` seam; `FilesAffected` is always `0`/unknown.                                                                                                                                                                                                                                                         | `internal/cli/routing.go` L99–102; `router.go` L170–176.                                 | Record as a Stage 0 limitation. Do **not** synthesize file counts. Not a production fix.                                                                                              |
| F-02 | `internal/adaptiveroute` (CTX-011) is live in the routing path when routing is enabled. It raises the class from recorded run outcomes and never lowers it.                                                                                                                                                                                                               | `internal/cli/routing.go` L136–147; `internal/adaptiveroute/adaptiveroute.go` L78–176.   | Record as a verified post-router layer. Stage 0 measures `router.Decide`, not the adapted class.                                                                                      |
| F-03 | `MODEL-ROUTING.md` "Proposed / Future Behavior" says benchmark/cost-driven routing is not implemented and that the named selection and failure-driven escalation paths do not choose a class from measured performance. It does not mention the live CTX-011 `adaptiveroute`, which raises a class from measured success rates; the spec is incomplete/stale for CTX-011. | `docs/specs/MODEL-ROUTING.md` L440–448; `internal/adaptiveroute/adaptiveroute.go` L1–12. | Documentation gap (omission). Report as a finding; do not amend the spec in Stage 0.                                                                                                  |
| F-04 | Because adaptiveroute rewrites `dec.Class`, persisted `routing.json.class` (and `trace.execution.model_class`) is not necessarily the `router.Decide` baseline. `routing.json` still records the pre-adaptation signals.                                                                                                                                                  | `internal/cli/routing.go` L136–147, L350–369; `internal/runtrace/trace.go` L146–167.     | Historical classes must not be treated as the baseline. Stage 0 replays `router.Decide`.                                                                                              |
| F-05 | `Signals.Merge` ORs `JEVAvailable` while taking the max of level/scope/flags, so a merge can enable `small` when one operand carries clean evidence. The PRD's statement is correct.                                                                                                                                                                                      | `router.go` L251–267.                                                                    | The §3 adapter correctly avoids `Merge`. Stage 0 replay may use the production seam (merge per checkpoint) or feed recorded signals; it must not use `Merge` to implement an adapter. |
| F-06 | A task with `AcceptanceCriteria >= 4` or any dependency can never qualify as `small`, regardless of JEV evidence.                                                                                                                                                                                                                                                         | `router.go` L329–339.                                                                    | Verified; relevant to interpreting over-routing.                                                                                                                                      |
| F-07 | The same router is also called from `sop prompt` with empty task counts and only `task_triage`, and from `verificationTier` without JEV. These are different input paths.                                                                                                                                                                                                 | `internal/cli/prompt.go` L634–644; `internal/cli/verification_tier.go` L20–29.           | Scope Stage 0 to `sop run` (the PRD's definition of production). Report the other callers as out of scope.                                                                            |
| F-08 | The router has no prose/keyword path; this is tested.                                                                                                                                                                                                                                                                                                                     | `internal/router/router_determinism_test.go` `TestFreeFormTextNeverInfluencesRouting`.   | Reuse as evidence; no change.                                                                                                                                                         |
| F-09 | No exact-binomial helper exists in the repository; `internal/decisionquality` uses a paired bootstrap interval for a different evaluation.                                                                                                                                                                                                                                | `internal/decisionquality/report.go` L132.                                               | A test-only/review-folder scorer may implement Clopper–Pearson; no new dependency is required.                                                                                        |
| F-10 | `OPENJEV.md` §17 lists "model routing by JEV" as not implemented, while §18 and the router code show that **early JEV evidence feeds routing**. The distinction is evidence-feeding (implemented) vs a JEV decision provider (not implemented).                                                                                                                           | `docs/specs/OPENJEV.md` L379–390, L392–400; `router.go` L28–30.                          | Record the distinction for Stage 1's "compete or replace" question. No spec change in Stage 0.                                                                                        |

Findings F-01–F-04 are carried as separate follow-up items FU-01–FU-04 in §9.
None is remediated in Stage 0.

## 4. Historical task records available in this checkout

`.agent-sdlc` is machine-local and git-ignored (`.agent-sdlc/.gitignore`
contains `*`), so these counts describe this checkout, not a guaranteed
operator archive.

| Artifact                                                                            | Count               | Contents / usability                                                                                                                                                                                                                                                                                |
| ----------------------------------------------------------------------------------- | ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.agent-sdlc/runs/*/task.md`                                                        | 225                 | Rendered task text. All 225 have an acceptance-criteria section; only 2 have a dependencies section. Acceptance-criteria counts (simple heading/bullet count): 62 tasks at ≤3, 163 at ≥4. Usable as the operator-selected task pool; counts are recoverable deterministically with `taskfile.Load`. |
| `.agent-sdlc/runs/*/state.json`                                                     | 241                 | Lifecycle stage only; no typed routing inputs.                                                                                                                                                                                                                                                      |
| `.agent-sdlc/runs/*/trace.json`                                                     | 131                 | Schema v7 = 116, v5 = 14, v4 = 1. `routing_source`: 121 empty (all `large`), 10 `manual_override` (6 `large`, 4 `medium`); 0 `policy`, 0 `small`. Not a baseline source; at most a weak proxy.                                                                                                      |
| `.agent-sdlc/runs/*/routing.json`                                                   | 11                  | All `manual_override`, `jev_available=false`, all typed counts `0`. Not a baseline source.                                                                                                                                                                                                          |
| `.sop-evidence/**/routing.json`                                                     | 2 `policy` + manual | The two `policy` records are `sop prompt` runs, not `sop run`; both have `jev_available=false` and zero counts.                                                                                                                                                                                     |
| `docs/history/tasks/**/*.md`                                                        | 111 unique          | Historical task files (81 top-level plus 30 in subdirectories). Two IDs overlap the run pool (`PREJEV016-S6`, `PREJEV017-S1`); de-duplicate them. Secondary pool only.                                                                                                                              |
| `internal/tests/fixtures/julia/routing-calibration.json`, `routing-validation.json` | 45 + 30             | Authored candidate-classifier fixtures (15/15/15 and 10/10/10 LOW/MEDIUM/HIGH); not recorded SOP tasks, single-label, and tied to a live Julia evaluation. Exclude.                                                                                                                                 |
| Persisted early-JEV routing evidence                                                | 0                   | No `TASK_TRIAGE`/`PRE_EXECUTION` structured evidence artifacts were found. `docs/reports/evidence/artifacts/*/jev.json` are decision-quality `PASS` records without routing categories or complexity.                                                                                               |

**Consequence for the sample.** With early JEV off and no persisted routing
evidence, every historical task is JEV-absent. Because `FilesAffected` is also
always unknown, the baseline for a JEV-absent task is deterministically
`medium`. Stage 0 on this pool therefore measures one question: **for what
fraction of selected tasks is the reviewers' acceptable set entirely above
`medium` (i.e., `{large}`)?** A `{small}`-only set is over-routing and does not
count toward the Entry gate; report it separately. That is a legitimate but
narrow baseline. The JEV-present group cannot be populated without a JEV model
call, which Stage 0 forbids.

## 5. Reuse assessment

Reuse:

- `internal/router` — call `SignalsFrom`/`Decide` directly; do not re-implement
  class rules or class ordering.
- `internal/model` — `Class`, `Classes`, `Valid` for ordering and validation.
- `internal/taskfile.Load` — deterministic extraction of the acceptance-criteria
  and dependency counts from a recorded task file. It is the existing
  abstraction for this; do not parse task prose with new heuristics.
- `internal/runtrace` and `internal/run` artifact types — read-only access for
  the optional proxy and for coverage accounting.
- Existing test patterns (`internal/router/*_test.go`) — table-driven,
  deterministic, no network.

Do not reuse for the primary measurement:

- `internal/eval` — a lifecycle benchmark that runs cases through the run
  lifecycle; it is not an offline class scorer.
- `internal/deceleval`, `skills/decision-ab`, `cmd/deceleval-*` — six-action
  decision evaluation, not class routing.
- `tools/julia/calibrate_routing.py`, `escalation_probe.py` — prior evaluation of
  a candidate model against authored fixtures; they require a live model and
  single-label expectations. Reusing them would duplicate the candidate stage
  and violate the no-model-call boundary.
- `internal/adaptiveroute` — a post-router escalation layer; it is not the
  baseline and must not be used to score the baseline.

There is **no existing labelled class-routing corpus** and no exact-binomial
helper. The Stage 0 scorer is therefore new, but it should be a test-only or
review-folder artifact that imports the packages above. It must not be reachable
from `sop run`, and it must not add a dependency unless the operator justifies
one.

## 6. What Stage 0 can and cannot measure

Can measure, on an operator-selected sample:

- Whole-sample under-routing, over-routing and class-in-set against blind
  acceptable sets.
- The JEV-absent baseline (deterministically `medium`) and its over-routing on
  tasks whose acceptable set is `{small, medium}`.
- Baseline sensitive-task behaviour, if the operator selects sensitive tasks;
  every such task will return `medium` with no JEV evidence, so the group is a
  direct check of the anticipated gap.

Cannot measure in Stage 0:

- A non-empty JEV-present baseline (no recorded evidence; backfill is a model
  call and out of scope).
- The effective production class after `adaptiveroute` or recovery escalation.
- File-count sensitivity (the entry point never supplies it).
- Outcome quality; the escalation-rate proxy has no usable denominator (see
  §4 and the decision packet).

## 7. No-change attestation

- No production code, runtime flag, `routing.json` schema, spec, classifier,
  adapter, or routing infrastructure was changed.
- No model or external service was called.
- No sample was selected, no label was written, and no baseline replay was run.
- The router and adaptive-routing tests pass (`go test ./internal/router/...
./internal/adaptiveroute/...`).
- Existing worktrees, uncommitted changes and `.agent-sdlc` lifecycle evidence
  were left untouched. The new artifacts are this assessment, the decision
  packet, the Stage 0 preparation document, the labelling template, and a local
  git-ignored eligibility manifest under
  `.agent-sdlc/semantic-routing-stage0/` that contains no task text and no router
  output.

## 8. Limitations of this assessment

- Behaviour was read, not executed, except for the two focused test packages.
- The historical counts are from this checkout; the operator's archive may
  differ.
- No task text is reproduced in this document or in any committed artifact. One
  non-sensitive recorded task header (`JEV001`) was read only to confirm the
  rendered `task.md` format; no sample was selected and no text is quoted.
- The Stage 0 plan is an untracked draft and is not compile-ready under the
  current plan schema (see the decision packet, D-13).

## 9. Follow-up gap register (not remediated in Stage 0)

Each item is a discovered gap, not an instruction to change code or policy. They
are recorded so Stage 0 does not silently absorb them into the baseline result.

| ID    | Gap                                                                                                                                                                                                                                                                                         | Evidence                                                                                        | Stage 0 impact                                                                                                                                          | Disposition                                                                                                                |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| FU-01 | **Router input gap:** the documented file-count input is never populated by the `sop run` seam; `FilesAffected` is always `0`/unknown, so the `small` file bound is not exercised with real data and `Scope=MULTI_FILE` never comes from the file count.                                    | F-01; `internal/cli/routing.go` L99–102; `router.go` L170–176.                                  | Replay uses `FilesAffected=0`/unknown. A file-count sensitivity analysis is a separate, labelled variant, not the baseline.                             | Out of scope. Candidate for a separate router-input hardening task; do not remediate in Stage 0 or in the Stage 0 scorer.  |
| FU-02 | **Sensitivity gap:** the router detects sensitive work only from typed JEV categories. A sensitive task without JEV evidence is invisible and returns `medium`.                                                                                                                             | F-06; `router.go` L184–227; `jev.Category.Sensitive()` L196–209.                                | The sensitive group is the direct check of this gap. Sensitivity must be marked by a human before replay; no automatic sensitivity label is introduced. | Out of scope. Any independent sensitivity signal needs its own design and authorization; do not add one in Stage 0.        |
| FU-03 | **Specification gap:** `MODEL-ROUTING.md` "Proposed / Future Behavior" is incomplete for the live CTX-011 `adaptiveroute`, which raises a class from measured success rates. Persisted `routing.json.class`/`trace.execution.model_class` are not necessarily the `router.Decide` baseline. | F-02–F-04; `MODEL-ROUTING.md` L440–448; `internal/adaptiveroute/adaptiveroute.go` L1–12.        | Stage 0 reports the deterministic `router.Decide` baseline and labels the adaptive path as out of scope. Historical classes are not used.               | Out of scope. Candidate for a separate spec/code reconciliation; do not amend the spec in Stage 0.                         |
| FU-04 | **Historical evidence gap:** no policy-routed `sop run` records, no persisted early-JEV routing evidence, and sparse `routing.json` coverage. The proxy denominator is effectively zero.                                                                                                    | §4; 131 traces (0 policy, 0 small), 11 `routing.json` (all manual, zero counts), 0 JEV-present. | Proxy off. JEV-present group is expected inconclusive. The sample is reconstructed from `task.md` counts, not from historical classes.                  | Out of scope. Stage 1 may add the JEV-backfill comparator only under a separate authorization; do not backfill in Stage 0. |
