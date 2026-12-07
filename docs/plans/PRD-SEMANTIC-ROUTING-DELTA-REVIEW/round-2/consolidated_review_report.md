# Consolidated Review Report, Round 2

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-125`), the revision that applied round 1. Not edited during this review.
**Mode:** Consolidated report, all rubrics. **Date:** 2026-12-07
**Round 1 report:** [`../consolidated_review_report.md`](../consolidated_review_report.md)

## Scope and limits

* **Stages run:** 5, 6, 7, 8. **Stage 9 not run:** the document has no implementation-plan section. This is a skip, not a pass.
* **Context given:** `README.md`, `OVERVIEW.md`, `model-routing.md`, `multi-agent-orchestration.md`, `PRD-MULTI-AGENT-ORCHESTRATION.md`, `docs/specs/MODEL-ROUTING.md`, `docs/specs/OPENJEV.md`, `docs/reference/DECISION-MODEL-FINDINGS.md`, and the longer `PRD-SEMANTIC-ROUTING.md`. Round-1 reports were withheld from Stages 5-7. The comprehension reviewer read the document alone. The structural and style reviewers got subsets.
* **Verified by me:** I read `internal/router/router.go` lines 245-342. `Signals.Merge` takes the higher Risk, Complexity and Scope and also ORs `JEVAvailable`; `decideClass` returns `medium` when it is false, and `qualifiesSmall` requires it. Two reviewers (Stage 7 design, Stage 8) reached the same reading.
* **Not verified:** whether JEV evidence is recorded for historical tasks, whether `routing.json` history exists to mine, the spec rows in §2 beyond what the reviewers checked, and the "no agent registry" wording.
* **Reports:** `zoom_out_report.md`, `comprehension_report.md`, `critic_report.md`, `intermediate_zoom_out_report.md` in this folder.

## Overall

No reviewer rated the document unsound as a plan, but the revision introduced a **factual error at its centre** and gates that do not fit its own adapter. Round 1 chose a raise-only adapter built on `Signals.Merge` and kept the gates from the earlier design. That produced:

* a false claim (the merge can lower a class through `JEVAvailable`);
* a Safety gate that cannot fail;
* an Entry gate that can open on a gap the experiment cannot close;
* abstention scoring that contradicts the adapter.

Stage 8's judgement is that more design should not be added. The PRD should be narrowed to a baseline-only Stage 0, and the candidate-run design moved to a later PRD that is written against real baseline rates.

## Action items

### 🔴 Blocker (fix before approval)

**B1. The raise-only claim is false, and the adapter is under-specified.** Lines 30, 44, 93.
* `Merge` is monotonic for level fields only. Setting `JEVAvailable` on a low-signal JEV-absent task moves `medium` to `small`.
* Constrain the adapter to set `Complexity` only. Stage 8 shows it then reduces to `adapted = max(baseline, f(candidate value))`, and `Merge` is unnecessary. Do not offer `Risk`: `Risk=High` forces `large` through the risk floor and lets a model drive the safety floor.
* State the effect: `HIGH` gives `large`; `MEDIUM` changes the class only when the baseline was `small`; `LOW` or an abstention changes nothing. The experiment therefore measures a two-valued effect and cannot deliver gains in `small` routing. Say so in §3.

**B2. The gates do not fit the adapter.** Lines 44, 68, 73, 91-98.
* Entry: gate on baseline under-routing only, per group. Report baseline over-routing as its own finding.
* Safety: replace with one replay assertion, "adapted class is at least the baseline class on every task", plus the locality check on sensitive tasks. Report baseline sensitive under-routing as a finding.
* Abstention scores as the baseline class, not as a disagreement. Define how abstentions enter each rate.

**B3. The design is heavy before the premise is measured.** Lines 64-79, 87-98, 105-112.
* Raised in round 1 and now rated a blocker by Stage 8. Labelling, two reviewers, a held-out split, interval gates, repeated runs, six gates and six decisions are required before showing the router under-routes at all. `X`, `Y`, `W`, `Z` cannot be set before baseline rates are seen.

### 🟡 Major

**M1. Narrow to a baseline-only Stage 0** (Stage 8's main recommendation; this is a design choice for the operator, see below).
* Stage 0: run the deterministic router (no model calls) over a small blind-labelled sample of tens of tasks. Use historical `routing.json` and escalation records only as a calibration proxy. Report baseline under- and over-routing by JEV-present and JEV-absent. One stop/continue gate on baseline under-routing.
* Stage 1 (a separate PRD, only if the gate opens): candidates, saved outputs, the backfilled comparator, the extended-JEV-rubric candidate, interval gates, variance, locality, and the exploratory `small`-evidence arm.

**M2. Label quality control, kept cheap for Stage 0.** Line 66.
* The existing router test cases encode the router's own behaviour. Relabel their tasks blind. Set one agreement floor, one adjudication rule and a second-reviewer sample size. "Agreement" is used for both inter-rater agreement and class-in-set. Rename one.

**M3. Baseline sensitive-task behaviour.** Lines 66, 98.
* A JEV-absent sensitive task returns `medium` unless risk is high, which may already conflict with the spec's sensitive-to-`large` rule. State the expected baseline and whether an inconclusive sensitive group blocks adoption.

**M4. Claims that outrun their status or evidence.** Lines 17, 36, 44, 68, 107.
* "Decided here" and "confirms this choice" while §8 item 1 is pending: change to "proposed here, confirmation requested in §8, item 1". Soften "is settled by" the spec boundary, and unquote the paraphrase. JEV is optional and off by default and the router reads only the early checkpoints, so say so. "Over-routes by construction" holds only when the acceptable set has no `medium`.

**M5. Relationship to OPENJEV.md §17.** Lines 17, 118.
* It lists task-complexity classification and model routing as a not-implemented JEV decision layer. One sentence on the relationship, or put it out of scope.

**M6. Stage 1 inputs, to record now and specify later.** The following were raised and judged deferred by Stage 8. List them in one place in the Stage 0 PRD so Stage 1 inherits them:
* the backfill comparator as a required comparator for JEV-absent tasks, with cached JEV output;
* an extended-JEV-rubric candidate as one of at most two;
* the exploratory non-gating arm where a candidate may supply the evidence `small` needs;
* the held-out multiplicity, interval method and confidence level;
* run variance and which run is scored;
* privacy for the backfill step, which runs JEV on its own model, and the cloud availability fallback of a local `small` primary (record and check the executed target);
* thresholds and units for `X`, `Y`, `W`, `Z`.

### 🟢 Nits (one mechanical pass)

* **Sections:** a short Goals note, a short Risks table and a one-line chain heading ("corpus, candidate, adapter, `router.Decide`") are enough. Do not add sections of prose. Two reviewers in two rounds asked for these, but Stage 8 rates it a Nit for a one-question PRD.
* **Headings and references:** promote bold run-in labels to H3; cite "§8, item 1" instead of "8.1"; define "adapter" and "candidate" before first use; drop the "earlier drafts called these tiers" history; move the review-record narrative to a short note that also mentions `round-2/`; owner appears twice (lines 7, 125).
* **Wording:** "cannot inflate agreement" becomes "limits inflation"; "the spec routes sensitive tasks to `large`" holds only with typed evidence; "This is the serious error" needs a reason; "points to a gap" becomes "may indicate"; "observed under-routing" in §8.5 becomes "an escalation-rate proxy"; "cannot measure outcome quality either" needs an antecedent; the vllm "second source of truth" is unsourced.
* **Rows and checks:** drop the README decision-memory row or state the pattern; give the embeddings row a trade-off reason or delete it; close open checks 1 and 3 now (`DECISION-MODEL-FINDINGS.md` has no class-routing results; narrow check 1 to `internal/eval` or `internal/deceleval`); say whether the stronger candidate counts toward "at most two" and needs the §6 cloud approval; define "production" as code reachable from `sop run`; fix the table placeholder convention (`___` versus "n/a") and the units for `X`, `Y`, `W`.
* **Harness paragraph:** it makes existence claims outside the line 21 provenance statement. Say what was read.
* **Links:** one reviewer could not confirm the first review folder link on line 9. Check it.

## Decisions for the operator

1. **Narrow to Stage 0, or keep the full evaluation?** Stage 8 recommends narrowing. If you keep the full design, blockers B1 and B2 still need fixing, and the Stage 1 items in M6 go into this document.
2. **Adapter field:** Complexity only (Stage 8) or Complexity and Risk (the current text)? Stage 8 argues Risk lets a model drive the safety floor.
3. **Keep round 1's raise-only choice** or let a candidate supply `small` evidence? Stage 8's Finding B says raise-only cannot deliver the main cost benefit, so this should be an informed choice.

## Where reviewers disagreed

* **Goals, Risks and Architecture sections.** The structural and design reviewers rated the absence Major; Stage 8 rates it a Nit and asks for three lines and a short table. This report follows Stage 8.
* **Candidate-run design problems** (multiplicity, variance, privacy for backfill). The design reviewer rated these Major. Stage 8 defers them to a Stage 1 PRD because none applies until a candidate runs. This report lists them under M6 rather than dropping them.

## Traceability

| Action | Stage 5 | Stage 6 | Stage 7 | Stage 8 |
| --- | --- | --- | --- | --- |
| B1 adapter claim and contract | R1, R6 | 3 | R2-B1, M11 | Finding A, Finding B |
| B2 gates vs adapter | R1, R2 | 1, 2 | R2-B2, R2-B3, M7 | Essential 2, 3 |
| B3 heavy before measured | R3 | none | M1 (cost) | Upgraded to Blocker |
| M1 narrow to Stage 0 | R3 | none | none | Section 3 |
| M2 label QC | N1 | 4 | R2-M2 | Stays Major, cheap |
| M3 sensitive baseline | R2 | 4 | R2-M6 | Finding B note |
| M4 claims vs evidence | N5 | 7, 8, 11 | R2-M8 | Essential 4 |
| M5 OPENJEV §17 | none | none | R2-M9 | Polish |
| M6 Stage 1 inputs | R4, R5, R6 | 5, 6 | R2-M3, M4, M5, M10 | Deferred |
| Nits | N1-N5 | 7-11 | nits | Polish |
