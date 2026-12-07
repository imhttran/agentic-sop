# Goldfish Review Report (Stage 5, Initial Zoom Out)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-104`)
**Context given:** `README.md`, `docs/architecture/OVERVIEW.md`, `model-routing.md`, `multi-agent-orchestration.md`, `PRD-MULTI-AGENT-ORCHESTRATION.md`, `docs/specs/MODEL-ROUTING.md`, and the longer `PRD-SEMANTIC-ROUTING.md` it replaces. Earlier review reports were withheld.

## Reviewer status

| Reviewer | Status | Result |
| --- | --- | --- |
| `egm-zoom-out` | completed | No blockers, 3 major, 6 nits. It checked 14 factual claims against the repo; all confirmed except the review-record claim (partly) and a rough count of router test cases. Did not check `routing.json` contents, RECOVERY.md or `DECISION-MODEL-FINDINGS.md`. |
| `egm-inventive-catalyst` | completed | No blockers, 5 major, 1 nit. Could not read `router.go`, the `decision-ab` skill or `cmd/deceleval-ab`. |

Verdict: the document passes context sufficiency and is far better scoped than the PRD it replaces. The open problems are all about whether the evaluation can answer its own question.

## Findings

### F1. Label agreement does not measure a "better class" - Major
* **Lens:** zoom-out Major 1; catalyst 2
* **Scope:** lines 13, 38, 60, 64-66, 81
* **Issue:** The question is whether a signal picks a better class. The measure is agreement with classes one reviewer judged acceptable. That tests whether the candidate mimics one person. The Entry gate then turns on how that person labelled. The label task is itself a semantic judgement, so the design is partly circular.
* **Recommendation:** Add a step 0 that needs no new labels: mine existing `routing.json` artifacts and recovery escalation history for how often a routed class was later escalated. Treat escalations and replans as under-routing labels and clean first-attempt passes as weak "sufficed" labels, as a second corpus beside the human-labelled one. Run the labelled corpus only if step 0 shows a gap. If no history exists, say so. Limits: escalations reveal only under-routing, old runs may predate the current rules, and historical task text needs the §6 approval.

### F2. Corpus size and statistics are undefined - Major
* **Lens:** zoom-out Major 2; catalyst 4
* **Scope:** lines 60, 62, 70, 80-85
* **Issue:** The starting material is about 22 router test cases plus approved recorded tasks. No minimum corpus, held-out or sensitive-subset size is set, and `X`, `Y`, `Z` are bare percentages. With several candidates on one held-out set, a spurious win is likely and a real one is undetectable. The earlier PRD asked for sample sizes and confidence intervals. The delta dropped that.
* **Recommendation:** Fix the candidate list and count before the run. Use paired per-task comparison and require the lower bound of the interval, not the point estimate, to clear `Y`. Set a minimum n per stratum, including sensitive. Add "inconclusive" as an outcome distinct from "no gap", with a decision rule so it does not stall the work. Keep the held-out set untouched if the Entry gate is judged on a development split.

### F3. The adapter's merge rule decides what the gates measure - Major
* **Lens:** zoom-out Major 3; catalyst 3
* **Scope:** lines 62, 67, 83-84
* **Issue:** The candidate's typed value is merged by "a fixed adapter" that is not specified. The repo already has `Signals.Merge` (`router.go:251`), which takes the higher of each level. If the adapter can only raise a class, a candidate cannot under-route more than the baseline, so the Quality and Safety gates pass by construction and only over-routing remains, which nothing gates. If it can lower a class, it can breach the spec rule that sensitive work never routes below `large`. Classifier quality and adapter design are also mixed into one score.
* **Recommendation:** State the merge direction and reuse `Signals.Merge`. Add an over-routing gate or cost note. Run each candidate once, cache its typed outputs keyed by corpus, candidate and configuration, and replay the adapter and `router.Decide` over the cache, so adapter variants cost no model calls and reproducibility does not depend on a local model being deterministic. Record repeat-run variance. Note that a complexity value is the existing JEV complexity field, so a candidate would be a second producer of an existing signal, which makes adoption smaller than line 52 implies.

### F4. The baseline may be starved of its own inputs - Major
* **Lens:** catalyst 1
* **Scope:** lines 60, 80, 88
* **Issue:** The spec forbids `small` without JEV evidence and defaults to `medium`. On historical tasks with no JEV, the baseline over-routes by construction, so the Entry gate could pass because the baseline lacks inputs, not because a semantic signal is needed.
* **Recommendation:** Report the baseline and the Entry gate separately for JEV-present and JEV-absent tasks. Add a comparator, the baseline with JEV backfilled by running the existing analyzer offline, so the question becomes whether the new signal beats JEV plus structure. Cost: smaller strata (worsens F2), and the backfill needs the same data approval as any candidate.

### F5. One negative result can close the question for the wrong reason - Major
* **Lens:** catalyst 5
* **Scope:** lines 38, 74, 100
* **Issue:** The default candidate is local, cloud candidates need separate approval, and "no candidate passes" closes the work. A weak local classifier failing shows only that this candidate did not help.
* **Recommendation:** Scope each negative result to the candidate and its locality. Add one pre-approved stronger upper-bound candidate, run on non-sensitive tasks only with operator approval, and require it to fail before closing. A pass there is information, not a go decision, because it may not be deployable under the locality policy.

### Nits

* **N1 (lines 34, 88).** The open check says a glob for `decision-ab` found only branch names. The reviewer confirmed `skills/decision-ab/SKILL.md` and `cmd/deceleval-ab/main.go` exist. Rewrite as resolved, and keep only whether `deceleval` or `eval` can host a class scorer. Decide that now. `abrun.go` is the likely host.
* **N2 (line 9).** "Stage 5-8 findings" points to a folder holding four reports (zoom-out, comprehension, critic, intermediate zoom-out). Cite them by name.
* **N3 (lines 42, 52).** "No spec amendment" is too strong. The spec's input list is closed, so a new evidence source needs an amendment later, unless it rides the existing JEV complexity field. Say "no amendment for this evaluation".
* **N4 (line 32).** JEV is already a model-produced router input while the spec says a model must not control routing. Add a sentence that the adoption proposal must show a candidate signal is no more able to control routing than JEV already is.
* **N5 (lines 34, 88).** Cite the README's pattern of keeping decision memory disabled "pending a valid held-out benefit evaluation". Check `DECISION-MODEL-FINDINGS.md` for prior results before building a new corpus.
* **N6 (lines 40-45, 61, 90-95).** The non-goals repeat items from §4 and §9. "Zero or more candidates" is not executable. Name at most two, or defer the choice to decision 8.2.
* **N7 (lines 68, 84).** "Zero sensitive under-routing" rejects a candidate for a failure the baseline may already have (for example sensitive tasks without JEV), and cannot tell an introduced regression from an inherited one. Make the gate relative ("none the baseline does not also have"), report baseline sensitive under-routing as its own finding, and keep the absolute zero as a deployment condition in the follow-on proposal. Line 66's "under-routing is more serious" is also not uniform, since escalation self-corrects non-sensitive under-routing.

## What passes

Clear goal, a negative-result exit, and no production change. The router's real inputs and boundaries are grounded in the spec. Scoring is abstention-aware, the held-out split is fixed in advance, and the post-result paths for positive and negative outcomes are separate. The reviewers found no false compromise in the choice to go offline, keep `router.Decide` as the only class chooser and defer runtime shadow mode.
