# Comprehension Report (Stage 6)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-104`)
**Reviewer:** `egm-comprehension`, completed. It read the document alone, with no other file.

## What this proposes

The document proposes a one-off offline experiment. It does not propose a feature. The experiment asks whether a signal derived from the meaning of a task's text lets SOP pick a better model class (`small`, `medium` or `large`) than its current router does. A "candidate" classifier would read the task text and emit only a typed value from a closed set, such as a complexity level. A fixed adapter would merge that value into the router's existing inputs, and the existing `router.Decide` would still choose the class. Candidates run against a frozen, labelled corpus and are scored on agreement, under-routing, over-routing and abstention. They must also pass numeric gates whose thresholds the operator has yet to set. If no candidate passes, the work stops and the negative result is recorded. If one does, a separate proposal follows. No production code changes.

## How the existing system works, per this document

Tasks are routed to a model class by a deterministic router. It is off unless `SOP_MODEL_ROUTING_ENABLED=true`. The router takes task structure (counts of acceptance criteria, dependencies and files) and typed "JEV evidence". It returns a class without matching on text, and no model may control routing. `medium` is the default, high-risk work goes to `large`, and `small` needs affirmative evidence on every signal. Escalation after a failure is handled elsewhere, in RECOVERY.md. The document says this picture comes from reading specs and has not been checked against code.

## Findings

1. **Major.** "JEV" (lines 25, 32, 60, 88) is never expanded or defined. Line 32 calls it "a model-produced, typed signal about meaning", and the case for the experiment depends on that. A new reader cannot tell what produces it, when it is recorded, or why a semantic classifier would add information beyond it. Define it inline or link to its spec.
2. **Major.** Line 32 says JEV is model-produced, and line 28 says "a model must not control routing". The document never reconciles them. It says the candidate never runs on the routing path (line 42) but not why a model-produced JEV may feed the router and a model-produced candidate value may not.
3. **Major.** The "fixed adapter" (Section 5, Candidates) is not described. It is unclear how a value such as complexity enters `router.Decide`, which inputs it overrides, or what happens when JEV already supplies complexity. The result of the experiment depends on this.
4. **Major.** The "expected set of acceptable classes" (Section 5, Corpus; Section 7, Entry gate) is undefined. The document does not say how a label is judged acceptable, or what "high-risk" or "sensitive" means. The Safety gate depends on "sensitive".
5. **Major.** The Entry gate measures how often `router.Decide` under- or over-routes against labels. The document does not say whether the labeller has also not seen the router's output, or how large the corpus and held-out split must be, so `X`, `Y` and `Z` cannot be judged. Section 8 gives no guidance on sensible ranges.
6. **Major.** Lines 34 and 88. `decision-ab`, `cmd/deceleval-ab`, `internal/deceleval` and `internal/eval` are named without saying what they do, beyond a "six-action decision corpus". "A glob found only branch names" is a note on the author's process, not something a reader can use. The paragraph calls the harness a convention source and then lists reuse as an open check.
7. **Major.** Section 4 says a gap leads to "more typed signals" and Section 9 says a gap with a passing candidate leads to a separate proposal. Line 100 closes the work on "no gap, or no candidate passes". It is unclear what happens when there is a gap but no candidate passes.
8. **Nit.** Line 5 and line 9. "Stage 5-8 findings" and "EGM feature-spec review" are workflow terms with no glossary. The summary (line 15) already names the earlier PRD's failings, which is enough. (The reviewer labelled this "Minor"; read it as a Nit.)
9. **Nit.** Line 78 and Section 8. `X` (percentage), `Y` (points) and `Z` (percentage) have meanings only implied. Define each beside its placeholder.
10. **Nit.** Line 64 onward. "Agreement" is not defined: is it the class falling in the acceptable set, or an exact match? The Quality gate uses it as a number.
11. **Nit.** Line 74. "A destination the routing spec would not allow for that class" sends the reader to the spec with no summary. One line would keep §6 self-contained.

## Note for the author

Findings 1-3 and 6 come from the same gap: the document leans on SOP internals (JEV, the harness, the adapter) it does not define. This matches Stage 5 F3 (merge rule) and N1 (harness). Findings 4, 5 and 10 are definition gaps that Stage 5 F2 also touches.
