# Consolidated Review Report

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-104`)
**Mode:** Consolidated report, all rubrics. Document not edited during review.
**Date:** 2026-12-07

## Scope and limits

* **Stages run:** 5 (zoom out), 6 (comprehension), 7 (critic), 8 (intermediate zoom out).
* **Stage 9 (implementation readiness) not run.** The document has no implementation-plan section, so `DetailedRange` is N/A. This is a skip, not a pass.
* **Context given to reviewers:** `README.md`, `docs/architecture/OVERVIEW.md`, `model-routing.md`, `multi-agent-orchestration.md`, `PRD-MULTI-AGENT-ORCHESTRATION.md`, `docs/specs/MODEL-ROUTING.md`, and the earlier `PRD-SEMANTIC-ROUTING.md`. The comprehension reviewer read the document alone, and the style reviewer got a subset.
* **Not reviewed:** the external URLs in the document (reviewers cannot open them).
* **Verification:** reviewers read docs and grepped the repo. None ran code or tests. The one code-level claim (`Signals.Merge` takes the max of each level, so a semantic signal can only raise the class) was read by two reviewers (Stage 7 design, Stage 8) from `internal/router/router.go`. I did not re-verify it. The two reviewers who counted `router_test.go` cases got different numbers (about 22 and 53), so treat the corpus-size starting point as unknown.
* **Reports:** `zoom_out_report.md`, `comprehension_report.md`, `critic_report.md`, `intermediate_zoom_out_report.md` in this folder.

## Overall

No blockers. The document is far better scoped than the PRD it replaces and its factual claims about the router mostly held up. The remaining weakness is in the evaluation design: as written it may not be able to show that a semantic signal is *better*, only that it does no harm. Stage 8 judged that about 8 targeted edits fix the substance and that adding every requested section would roughly double a deliberately small document.

## Action items

### 🟡 Major (fix before approval)

**A1. Define the adapter, and decide what the experiment can show.**
* Lines 13, 38, 52, 62, 64-68, 81-84.
* `Signals.Merge` takes the max, so a candidate's value can only raise the class. The Quality and Safety gates then hold by construction. Over-routing is reported but ungated, and the possible upside (a task reaching `small` where JEV is missing) is unmeasured.
* Choose (a) the question is up-routing safety, with an over-routing gate, or (b) the candidate may supply the evidence `small` needs, with a measure of correct small-routing. Name the `Signals` field and add the one-line chain "corpus, candidate, adapter, `router.Decide`" under §5.

**A2. Fix the baseline's missing inputs.**
* Lines 60, 80, 88.
* Without JEV evidence the router returns `medium` and never `small`, so the baseline may over-route by construction and make the Entry gate pass for the wrong reason. Stratify the baseline and gate by JEV-present and JEV-absent. Optionally add a JEV-backfilled comparator (costs a model run and needs the §6 approval).

**A3. Set statistical floors and add an "inconclusive" outcome.**
* Lines 60, 62, 67-70, 80-85.
* No minimum corpus, held-out or sensitive-subset size. "Zero under-routing" on a tiny sensitive subset proves nothing. Require a minimum n per stratum, paired per-task comparison with an interval bound, a cap on acceptable-set width, and a second labeller or agreement check. Fix the candidate list before the run.

**A4. State the scoring rule.**
* Lines 64-67, 83.
* An abstention or invalid output counts as a disagreement. Use one term, "agreement". Define it (class inside the acceptable set).

**A5. Close the logic hole after a gap with no passing candidate.**
* Lines 38, 52, 74, 100.
* §4 sends a gap to "more typed signals"; §9 closes on "no gap, or no candidate passes". Scope each negative result to the candidate and its locality, and record "gap, no candidate passes" separately. Whether to add a stronger non-sensitive upper-bound candidate before closing goes to §8 as an operator decision.

**A6. Make the Safety gate relative.**
* Lines 68, 84.
* "No sensitive under-routing the baseline does not also have". Keep absolute zero as a deployment condition in the follow-on proposal. Say what "sensitive" means by citing the spec's categories, and define who flags it and when.

**A7. Resolve the harness facts and fix false or inconsistent statements.**
* Lines 19, 34, 60, 88.
* Delete "a glob found only branch names". `skills/decision-ab/SKILL.md`, `cmd/deceleval-ab` and `internal/deceleval`, `internal/eval` exist. Reword "no routing corpus" to "no labelled corpus with acceptable-class sets". Say which claims were checked against code. Name the host package for the scorer or keep one clear open check.

**A8. Define JEV and reconcile it with "a model must not control routing".**
* Lines 25, 28, 32.
* One-line definition or link. One sentence on why a model-produced JEV may feed the router. The full argument belongs in the adoption proposal.

**A9. Make the data-handling rule checkable.**
* Lines 72-74, 93.
* "Sensitive tasks go only to locally resolved candidates, flagged before any run." "Local" means resolved locality, not model name (the default `small` has a cloud-hosted fallback). Retention of task text in the results folder: skip unless the operator asks.

**A10. Fix the Summary wording.**
* Lines 13, 38, 54, 99.
* The evaluation measures agreement with expected labels, not task success. Say "agrees more often with expected labels". Offline labels also share the weakness the PRD uses to reject runtime shadow mode, so say so plainly.

### 🟢 Mechanical corrections (one pass)

* **Source mismatches:** line 24 (router enabled by the env var *or* `models.routing_enabled`, with the env var taking precedence); line 43 ("the multi-agent PRD is Draft with implementation unauthorized and defines no agent registry to route to"); line 44 vs 56 (drop the vector-database non-goal, since §4 says "not committed").
* **Gates:** define X (percent), Y (points), Z (percent) and say what happens if the operator never sets them. Do not invent suggested ranges. Add a thresholds table or slot for recorded values.
* **Candidates:** name at most two, or defer to §8.2. Require at least one, or say zero ends in a baseline-only report.
* **Format:** metadata block as a list; "§" cross-references; link sources once; "Fact" column header becomes "Documented behavior"; "replaces" becomes "would replace"; one term for "held-out"; drop "hot path" and "this folder"; "It is correct if" becomes "It is retained if"; owner and date on the definition of done.
* **Deletions:** duplicated sensitive-subset text (lines 68, 83), non-goals that repeat §4 and §9, repeated provisional-threshold notes, the "Open checks" run-on paragraph (line 88, move to a list).
* **Spec wording:** "no spec amendment" becomes "no amendment for this evaluation" (lines 42, 52). Link the specific review reports in line 9. Cite the README pattern of keeping decision memory off "pending a valid held-out benefit evaluation", and check `DECISION-MODEL-FINDINGS.md` for prior results.

### Decisions for the operator (add to §8)

1. Whether to add **step 0** (mine historical `routing.json` and escalation records for observed under-routing) as a pre-check before the labelled corpus. Stage 8 called it the most inflating item and recommends listing it as a decision, not building it into the design.
2. Whether to add one stronger non-sensitive **upper-bound candidate** before a negative result closes the question.

### Where reviewers disagreed

* **Goals, Problem Statement and Risks sections and a data-flow diagram** (structural reviewer, Major; Stage 7 D-M14). Stage 8 declined this as a Nit for a one-question PRD with no runtime component: §1 and §3 already carry problem and question, and a risks list would repeat §5-7. This report follows Stage 8 and keeps only the one-line chain under A1. If you want strict standard compliance, a short risks list is the cheapest addition (corpus bias and size, label-set widening, data exposure, the JEV confound, the raise-only adapter).
* **Suggested numeric ranges for X, Y, Z** (design reviewer). Stage 8 advised against inventing numbers for a decision the operator owns. This report agrees.

## Traceability matrix

| Action | Stage 5 | Stage 6 | Stage 7 | Stage 8 |
| --- | --- | --- | --- | --- |
| A1 adapter | F3 (both reviewers) | 3 | D-M2 | Central finding, edit 1 |
| A2 JEV-absent baseline | F4 | 1 | D-M3 | Edit 2 |
| A3 statistical floors | F2 | 5 | D-M4 | Edit 3 |
| A4 scoring rule | F2 (abstention) | 10 | D-M5 | Edit 4 |
| A5 gap, no candidate | F5 | 7 | D-M9, D-M13 | Edit 5 |
| A6 relative Safety gate | N7 | 4 | D-M4, nit | Edit 6 |
| A7 harness facts | N1, N5 | 6 | D-M1 | Edit 7 |
| A8 JEV definition | N4 | 1, 2 | D-M15 | Edit 8 |
| A9 data handling | (§6 in F5) | 11 | D-M7 | Polish note |
| A10 Summary wording | F1 | none | D-M8 | Wording fix |
| Mechanical corrections | N2, N3, N6 | 8, 9, 11 | D-M6, D-M10-12, nits | Polish |
| Step 0 and upper-bound candidate | F1, F5 | none | D-M8, D-M9 | Optional, §8 decisions |
| D-M14 structure | none | none | D-M14 | Declined |
