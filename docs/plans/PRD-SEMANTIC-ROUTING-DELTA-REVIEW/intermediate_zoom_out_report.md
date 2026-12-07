# Zoom Out Report, Stage 8 (Intermediate)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-104`). Not edited since Stage 5.
**Reviewer:** `egm-zoom-out`, completed. It read the Stage 5-7 reports and confirmed the `Signals.Merge` claim in `internal/router/router.go` (lines 168 and 251-258, one reviewer's read, not a run). It did not re-read the context files, so it did not re-verify spec claims.

**Verdict:** No blockers. Stages 6 and 7 add little that is new and essential. Of the 15 Stage 7 items, the six that matter are Stage 5 findings that Stage 7 raised again. Fixing everything would roughly double the document. About 8 targeted edits are enough.

## Can the evaluation answer its question as designed? Not yet - Major

* **Scope:** lines 13, 38, 62, 64-68, 81-84
* `Signals.Merge` takes the higher level of Risk and Complexity (`maxLevel`). A candidate's complexity value added through it can only raise the class. The Quality and Safety gates then hold by construction, and the experiment can measure only over-routing, which no gate covers.
* The one real upside is unmeasured: a semantic signal might let a task go to `small` where JEV is missing, since `small` needs affirmative evidence on every signal. The PRD excludes cost as a goal (line 45) and has no benefit measure, so it can report "no harm" or "more over-routing" but never "better".
* **Fix:** pick one and say so in a paragraph at line 62.
  * (a) Declare the question to be about "up-routing safety" and add an over-routing gate.
  * (b) Let the candidate supply the affirmative evidence for `small`, and add a measure of correct small-routing.

## Essential edits (about 8)

1. **Adapter direction and target field** (the finding above). About 3 sentences.
2. **Baseline without JEV.** Stratify the baseline and Entry gate by JEV-present and JEV-absent. Optionally add a JEV-backfilled comparator.
3. **Minimum n and an "inconclusive" outcome.** A floor per stratum, including sensitive. Paired comparison with an interval bound. This stops the Safety gate from passing on three sensitive tasks.
4. **Abstention and "agreement" scoring.** State that an abstention counts as a disagreement, and use one term.
5. **Gap with no passing candidate.** Section 4 sends a gap to "more typed signals" but line 100 closes the work. Scope each negative result to the candidate and its locality, and record "gap, no candidate passes" as such instead of closing as "no change".
6. **Relative Safety gate:** "no sensitive under-routing the baseline does not also have". Keep absolute zero as a deployment condition in the follow-on proposal.
7. **Resolve the harness open check and fix false statements.** `skills/decision-ab/SKILL.md` and `cmd/deceleval-ab` exist. Delete the "glob found branch names" narration. Reword line 34 to "no labelled corpus with acceptable-class sets". Fix the line 19 claim that everything came from documents only. Net negative on length.
8. **Define JEV in one line**, and reconcile it with "a model must not control routing" in a sentence. The fuller reconciliation belongs in the adoption proposal.

Also fix the Summary and Question wording to "agrees more often with expected labels".

## Optional: take as operator decisions in §8, not as design

* **Step 0** (mine historical `routing.json` and escalation records, Stage 5 F1). It adds a second corpus and method and is the most inflating item. Cheap form: fix the wording, add one line naming it as a possible pre-check, and list it in §8.
* **Upper-bound candidate** (Stage 5 F5). Scope the negative result (edit 5) and list "add one stronger non-sensitive candidate before closing" in §8.

## Polish: do mechanically or skip

* **D-M14 (add Goals, Problem Statement and Risks sections and a data-flow diagram): decline.** Nit for this PRD, although Stage 7 rated it Major against the standard. §1 states the problem, §3 states the question, and a risks list would repeat §5-7. Add at most a one-line chain under §5 ("corpus, candidate, adapter, `router.Decide`"), which also helps edit 1.
* **One-phrase corrections:** D-M10 (orchestration "registry" wording), D-M11 (env var overrides `models.routing_enabled`), D-M12 (drop the vector-database non-goal, since §4 already says "not committed").
* **D-M6:** define the units and what happens if the operator never sets `X`, `Y`, `Z`. Do not invent suggested ranges.
* **D-M7:** replace the "destination the spec would not allow" wording with "sensitive tasks go only to locally resolved candidates, flagged before any run", and note that "local" means resolved locality. Skip a retention policy unless the operator asks.
* **Candidate count:** name at most two, or defer to §8.2.
* **Style nits** (metadata list, "§" references, links, header, tense, jargon, "retained if", owner and date): mechanical. Duplicated sensitive-subset text and non-goals that repeat §4 and §9 are deletions.

## Inflation check

Doing every Stage 5-7 item would add about six sections or subsections, two corpus tracks and a candidate tier, turning a one-question PRD into a full evaluation protocol. The essential set is about 15-20 net lines, partly offset by deletions. What is cut is either covered by §9's one-sentence outcomes or belongs to a follow-on proposal (adoption design, the amendment question, the rationale for the thresholds).

## Recommendation

Fix the essential 8 plus the Summary wording. Take the two optional items as §8 operator decisions. Decline D-M14. Do the one-phrase corrections in one mechanical pass.
