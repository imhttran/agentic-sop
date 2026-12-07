# Critic Report (Stage 7), Round 2

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-125`)
**Standard:** `feature-spec-standard.md` (design and structural reviewers). The style reviewer used its own rules.

## Reviewer status

| Reviewer | Status | Result |
| --- | --- | --- |
| `egm-design` | completed | Revise: 3 blockers, 6 major, 3 nits. Read `router.go` and the spec. |
| `egm-structural` | completed | 4 major, 5 nits. Layout only; did not open the context files. It could not confirm the `PRD-SEMANTIC-ROUTING-REVIEW/` folder link. |
| `egm-style` | completed | 0 blockers, 9 major, 18 nits. Could not check `router.go` or `skills/decision-ab`. |

## Verified by me

The design reviewer's B1 is correct. I read `internal/router/router.go` lines 245-342. `Signals.Merge` takes the higher Risk, Complexity and Scope, but it also ORs `JEVAvailable` (`s.JEVAvailable || o.JEVAvailable`). In `decideClass`, `!s.JEVAvailable` returns `medium`, and `qualifiesSmall()` requires `JEVAvailable`. So a merge that sets `JEVAvailable=true` on a JEV-absent task whose other signals are low can move `medium` to `small`. That is a lowering. The code comment says Merge "can only ever escalate", and for the level fields that holds, but not for this flag. The PRD's raise-only claim (lines 30, 44) is therefore false unless the adapter is constrained.

## Consolidated findings

### Blockers

**R2-B1. The raise-only adapter claim is false as written** (lines 30, 44, 93)
- Raised by: design B1. Related: Stage 5 R1, R6.
- The PRD says `Signals.Merge` can raise a class and cannot lower one. It can lower one through `JEVAvailable`, as verified above. The PRD does not constrain which `Signals` fields the adapter may set.
- **Fix:** the adapter sets only Complexity (and optionally Risk), never `JEVAvailable`. Correct line 30 to say that Merge is monotonic for level fields only. Add a replay assertion that no adapted class is below the baseline class.

**R2-B2. The Safety gate cannot fail, and abstention scoring contradicts the adapter** (lines 44, 73, 91-98)
- Raised by: design B2; style 8; Stage 5 R2; comprehension 1, 2.
- With a correctly constrained raise-only adapter, a candidate cannot add sensitive under-routing, so the gate passes by construction. Line 73 scores an abstention as a disagreement, but an abstention contributes no signal and the router returns the baseline class.
- **Fix:** define abstention in the replay as "baseline class". Replace the Safety gate with a per-task check, "adapted class is at or above the baseline class on every task", plus the locality check on sensitive tasks, or drop it as redundant with the adapter contract. Report baseline sensitive under-routing as a finding.

**R2-B3. The Entry gate can pass on a gap the experiment cannot close** (lines 44, 68, 91)
- Raised by: design B3; style 8; Stage 5 R1; comprehension 1, 2.
- Entry opens on baseline under-routing or over-routing. A raise-only signal cannot reduce over-routing. On JEV-absent tasks the router already returns `medium`, so only a `HIGH` complexity value (giving `large`) changes the class.
- **Fix:** gate Entry on baseline under-routing only. Treat over-routing as the constraint `W`, reported as its own finding. State the narrow effect on JEV-absent tasks.

### Major

**R2-M1. Missing required sections: Risks and Mitigations, Goals, Problem Statement, Proposed Architecture** (whole file)
- Raised by: structural 1-4; design M1.
- Risks are scattered across §5, §6, §7 and §8. Missing risks include label bias on a small corpus, a stale frozen corpus, local-model nondeterminism and the raise-only limit. §1 mixes problem, question and approach, and never says why under- or over-routing matters (cost or quality). The chain "corpus, candidate, adapter, `router.Decide`" is buried in §3. There is no estimate of labelling effort or model runs (candidates times repeats plus backfill), which the operator needs to set `X`, `Y`, `Z`.
- Note: round 1 Stage 8 declined these as overkill for a one-question PRD. Two reviewers in two rounds have now raised them. The cheapest compliant form is a short Goals line, a short Risks table and a one-line chain heading, not new sections of prose.

**R2-M2. Label circularity and weak label quality control** (line 66)
- Raised by: design M2.
- The existing router test cases encode the router's own behaviour, so they bias toward baseline agreement. "Two agreement rates are reported" sets no threshold, adjudication rule or second-reviewer sample size. Label noise on two-class sets can swamp a `Y` of a few points.
- **Fix:** relabel the test-case tasks blind. Set a minimum inter-rater agreement, a disagreement rule and a second-reviewer sample size. Also, "agreement" is used for both inter-rater agreement (line 66) and class-in-set (line 73). Rename one.

**R2-M3. "Held-out used once" conflicts with the number of comparisons** (lines 70, 79, 112)
- Raised by: design M3; style 6; comprehension 5.
- Up to two candidates, a baseline, a backfilled comparator and an optional stronger candidate all look at the held-out set. No interval method, confidence level or multiplicity handling is given, and none is listed among the values the operator records in §7.
- **Fix:** state the number of held-out looks, pick a paired interval method and confidence level and record them in §7, adjust for the number of looks, or give the stronger candidate a fresh split.

**R2-M4. Run variance is measured but never used** (lines 70, 96)
- Raised by: design M4; comprehension 6; style (nit "several times").
- It is unclear which run is scored, how many repeat runs there are, or what variance blocks reporting. Reproducibility ("repeats from a recorded version") cannot hold for a nondeterministic local model.
- **Fix:** define the scored run (a fixed seed, or a majority over N runs) and a variance limit, or define Reproducibility as replaying saved outputs only.

**R2-M5. The §6 privacy rule does not cover backfill or the availability fallback** (lines 68, 83)
- Raised by: design M5; style 7.
- Backfilling runs the existing JEV analysis over real task text. JEV runs on its own configured model, outside the class table, so "candidate resolves local" does not cover it. Separately, a local `small` primary can switch to a cloud fallback at execution time, so a candidate that "resolves local" can execute in the cloud on a sensitive task.
- **Fix:** name the backfill model and require it to resolve local for sensitive tasks. Record and check the executed target, or disable the fallback for these runs.

**R2-M6. The sensitive-task baseline may already break the spec's sensitive-to-`large` rule** (lines 66, 98)
- Raised by: design M6; style (nit).
- The spec routes sensitive-category work to `large`, but only when typed evidence carries a sensitive finding. A JEV-absent sensitive task returns `medium` unless risk is high. This is likely a finding in itself, and the sensitive group is probably mostly JEV-absent and tiny.
- **Fix:** state the expected baseline for sensitive JEV-absent tasks and whether an inconclusive sensitive group blocks adoption.

**R2-M7. The success question is stated three ways** (lines 13, 42, 73, 92)
- Raised by: style 1.
- The Summary says agreement "without more over-routing". §3 says lower under-routing "without raising over-routing past a set limit". The Quality gate tests only an under-routing drop and an over-routing rise. Agreement is defined but no gate uses it.
- **Fix:** one question everywhere. Say whether agreement is a gate or a reported measure.

**R2-M8. Claims that outrun their status or evidence** (lines 17, 36, 44, 68, 107)
- Raised by: style 2, 3, 4, 5; comprehension 4, 7, 8.
- "Decided here" and "Operator decision 8.1 confirms this choice" while 8.1 is still pending. Change to "proposed here, confirmation requested in §8, item 1".
- "Is settled by" the spec's boundary, then "must show" no more control than JEV. Say the spec boundary is the working assumption and unquote the paraphrase. "Control" has no criterion.
- JEV is defined as the stage "the router already reads" but is optional and off by default (OPENJEV.md), and the router reads only the early checkpoints. Say so, since the JEV-present and JEV-absent split depends on it.
- "Over-routes by construction" on JEV-absent tasks is only true when the acceptable set has no `medium`. For a `{large}` acceptable set it is under-routing.

**R2-M9. The relationship to OPENJEV.md's unimplemented JEV decision layer is not stated** (lines 17, 118)
- Raised by: style 9.
- OPENJEV.md §17 lists task-complexity classification and model routing as a not-implemented layer. The candidate is the same kind of idea. Add one sentence on the relationship or put it out of scope.

**R2-M10. Gate parameters and units are unclear** (lines 91-96)
- Raised by: comprehension 9; structural 9.
- `X` is a percentage of tasks but compared with a rate. `Y` and `W` are points of a difference with no stated denominator. The table mixes `___` and "n/a".

**R2-M11. The adapter's input mapping is unspecified** (lines 13, 44, 70)
- Raised by: comprehension 3.
- How a candidate's output becomes a closed typed value, how an invalid output differs from an abstention, and what "adapter variants" are, are never stated. Combine this with the fix for R2-B1.

### Nits

- **Cross-references and ordering:** "Operator decision 8.1", "§8.3" (§8 is an unnumbered list, so use "§8, item 1"); "adapter" and "candidate" used in §1 before the Terms line; the Terms line mentions "tiers" history, which is noise and clashes with the verification "tier" in OPENJEV.md.
- **Headings:** bold run-in labels (Corpus, Candidates, Measures, Sample size, Harness, Open checks) act as headings but are not navigable. Promote to H3.
- **Header:** the review-record bullet is a long narrative. Move it to a short "Review history" note and mention `round-2/`. Owner is stated twice (lines 7, 125).
- **Open check 3** can close now: `DECISION-MODEL-FINDINGS.md` covers decision classification, not class routing. Check 1 narrows to `internal/eval` or `internal/deceleval`.
- **Embeddings row:** "Not committed" is a deferral with no trade-off. Give a reason (extra dependency, local-only constraint) or delete it. The verdict labels in the §4 table use no common vocabulary.
- **README row** (decision memory): not router behaviour. Drop it or state the pattern (enablement gated on a held-out evaluation).
- **Wording:** "cannot inflate agreement" becomes "limits inflation"; "the spec routes them to `large`" holds only with typed evidence; "This is the serious error" needs a reason; "points to a gap in typed evidence" becomes "may indicate"; "observed under-routing" in §8.5 becomes "an escalation-rate proxy", since an escalation can come from a generation failure; "second source of truth" about the vllm project is unsourced; "cannot measure outcome quality either" has no antecedent.
- **Abstention in the rates:** abstention is neither under- nor over-routing, so the rates do not sum to one minus agreement. Define how abstentions enter each rate.
- **Stronger candidate** (§8.6): say whether it counts against "at most two" and that it needs the §6 cloud approval.
- **"No production code changes"** (line 125): the adapter and scorer are new code. Define production as code reachable from `sop run`.
- **Harness paragraph** (line 38) makes existence claims outside the line 21 provenance statement. Say what was read or searched.
- **Review links:** line 9 does not mention `round-2/`, and one reviewer could not confirm the first review folder. Check both and say which report is authoritative.

## Confirmed claims

The spec rows in §2, the README quote, and the existence of `skills/decision-ab`, `cmd/deceleval-ab`, `internal/deceleval/abrun.go`, `internal/eval` and `Signals.Merge` were confirmed by the design and earlier reviewers. The multi-agent PRD is Draft with no agent registry. Heading structure is sound and the Alternatives rule is met.

## Cross-round note

R2-B2 and R2-B3 repeat Stage 5 R1 and R2, and R2-B1 deepens Stage 5 R6. The round-1 fix (a raise-only adapter, gates retained) introduced these gate inconsistencies. They are a direct consequence of that choice and should be fixed together.
