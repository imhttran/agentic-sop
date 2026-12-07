# Critic Report (Stage 7)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-104`)
**Standard:** `feature-spec-standard.md` (design and structural reviewers). The style reviewer used its own rules.

## Reviewer status

| Reviewer | Status | Result |
| --- | --- | --- |
| `egm-design` | completed | Not ready to approve: 6 major, 1 major-to-nit, 3 nits (reviewer's count) |
| `egm-structural` | completed | 3 major, 5 nits. Layout only; it did not open the context files. |
| `egm-style` | completed | 0 blockers, 7 major, 9 nits (reviewer's numbered list has 16 items). Could not check line 15 or 55 against the earlier PRD. |

No reviewer ran code. Repo claims below come from the reviewers.

## Consolidated findings

### Major

**D-M1. The harness and corpus claims contradict the repo and each other** (lines 34, 60, 88, 19)
- Raised by: design 1, 2; style 2, 13; Stage 5 N1.
- Line 88 says a glob for `decision-ab` "found only branch names". Two reviewers confirmed `skills/decision-ab/SKILL.md`, `cmd/deceleval-ab/main.go`, `internal/deceleval/{abrun,corpus,baseline,disposition_ab}.go` and `internal/eval/{eval,evaluator,contract}.go` exist. Line 34 says "no routing corpus is known to exist" while line 60 uses existing router test cases as starting material. The design reviewer counted 53 case-like entries in `router_test.go`. The Stage 5 reviewer counted about 22. The counts differ and neither is verified.
- Line 19 says every row was read from documents only, but rows cite a code file (line 24) and a skill file (line 34).
- Fix: resolve the open checks now and state the result. Say which claims were checked against code. Reword to "no labelled corpus with acceptable-class sets". Say whether `internal/eval/contract.go` or `internal/deceleval/corpus.go` can host a class scorer.

**D-M2. The adapter is the core of the design and is undefined** (lines 52, 62, 83-84)
- Raised by: design 3; Stage 5 F3.
- The text never says which `router.Signals` field a candidate's value maps to. `Signals.Merge` (`router.go:251`) takes the max, so a value added through it can only raise the class. The Quality and Safety gates then hold by construction and the experiment measures over-routing, which no gate covers. If the adapter can lower a class, it can break the spec rule that `small` needs affirmative evidence on every signal.
- Fix: name the field, state whether the adapter is raise-only, and state the expected effect on under- and over-routing.

**D-M3. The baseline may lack its own inputs** (lines 60, 88)
- Raised by: design 4; Stage 5 F4.
- Without JEV evidence the router returns `medium` and never `small`. The corpus says "JEV evidence where available", and whether historical tasks have JEV is left as an open check. That decides whether the comparison is valid. It is also unstated whether the candidate is compared with improving JEV itself.
- Fix: define the evidence regime per task, report strata separately, and add a JEV-backfilled comparator.

**D-M4. Corpus size, power and labelling are unspecified** (lines 60, 67-70, 83-85)
- Raised by: design 5; style 6; Stage 5 F2.
- No minimum corpus, held-out or sensitive-subset size. "Zero under-routing" on a tiny sensitive subset proves nothing, and "Y points" on a small held-out set is noise. One named labeller sets the "acceptable set", and a wide set inflates agreement. "Sensitive" is not defined here (the spec defines it by category).
- Fix: minimum n per stratum, paired comparison with an interval, a cap on acceptable-set width, a second labeller or agreement check, "inconclusive" as an outcome, and a cite of the spec's definition of sensitive.

**D-M5. Scoring rule for abstention and "agreement" is ambiguous** (lines 64-67, 83)
- Raised by: style 5; comprehension 10.
- Reporting an abstention rate beside accuracy does not stop abstention from raising the score if abstentions leave the denominator. "Accuracy" and "agreement" are both used and "agreement" is undefined.
- Fix: state that an abstention or invalid output counts as a disagreement, and use one term.

**D-M6. The gates have a sequencing and definition gap** (lines 77-86, 94)
- Raised by: design 6; style 6.
- No default or rationale for `X`, `Y`, `Z`. Equal under-routing with no gain can pass Quality. "Fix before reporting" is a repair step, not a gate outcome. The placeholder note says `X` but the table has X, Y, Z, and no slot is given for the recorded values.
- Fix: suggested ranges, a thresholds table, and an explicit stop condition if the operator never sets them.

**D-M7. The data-exposure rule cannot be checked as written** (lines 72-74, 93)
- Raised by: design 7; style 7; Stage 5 F5.
- "A destination the routing spec would not allow" is checkable only if sensitive tasks are flagged before any candidate runs, and the spec says nothing about classifier destinations. The default local candidate may be `qwen3:4b`, whose fallback is cloud-hosted, so "local" must mean resolved locality, not model name. Retention and logging of task text in the results folder are not stated.
- Fix: name a concrete rule (for example, sensitive tasks go only to local candidates) or leave it as an explicit operator decision. Define who flags sensitivity and when. State retention.

**D-M8. The label-agreement design is weaker than the stated question** (lines 13, 38, 54, 99)
- Raised by: design 8; style 8; Stage 5 F1.
- The Summary says "pick a better class", but the evaluation measures agreement with a human label, not task success. The shadow-mode rejection reason ("cannot measure outcome quality") applies equally to the offline design.
- Fix: say "agrees more often with expected labels" in the Summary and Question. Add the Stage 5 step 0 on historical `routing.json` and escalation history, or say why it is excluded.

**D-M9. One negative result can close the question for the wrong reason** (lines 38, 74, 100)
- Raised by: Stage 5 F5.
- Scope each negative result to the candidate and its locality, and consider a pre-approved stronger upper-bound candidate before closing.

**D-M10. Orchestration claim does not match its source** (line 43)
- Raised by: style 3.
- The orchestration PRD is Draft, but the reviewer says it also records delivered Phase 9 pieces (`sop orchestrate`, `orchestration.WorkAssignment`, `agent.Capability`, `orchestration.Role`). It does not mention a "registry". Say "the multi-agent PRD is Draft with implementation unauthorized and defines no agent registry to route to".

**D-M11. Router enablement row is incomplete** (line 24)
- Raised by: style 1.
- The spec says the environment variable overrides `models.routing_enabled`, so configuration can also enable the router. Calibrate the row.

**D-M12. Vector-database scope is inconsistent** (lines 44, 56)
- Raised by: style 4.
- The non-goal excludes it and the alternatives row says the evaluation may test it as a candidate. Make the two agree.

**D-M13. A gap with no passing candidate has no defined outcome** (lines 52, 100)
- Raised by: comprehension 7.
- Section 4 says a gap leads to more typed signals, and Section 9 closes the work on "no gap, or no candidate passes". Define the gap-without-candidate path.

**D-M14. Structure gaps against the feature-spec standard** (whole document)
- Raised by: structural 1, 2, 3; design standard-compliance note.
- No Risks and Mitigations section (risks are scattered across §6, the gates and line 88). No Goals heading or stated goal (§3 has only non-goals), and no Problem Statement heading. No component layout or data flow for the corpus, candidate, adapter and `router.Decide` chain.
- Risks the design reviewer listed for such a section: corpus size and bias, label-set widening, data exposure, the baseline-without-JEV confound, the raise-only adapter.

**D-M15. Undefined terms and unexplained dependencies** (lines 25, 28, 32, 34)
- Raised by: comprehension 1-3, 6.
- JEV is never defined. Line 32 calls JEV model-produced while line 28 says a model must not control routing, and the document never reconciles them. The harness components are named without saying what they do.

### Nits

- **Metadata block** (lines 3-9) renders as one paragraph. Use a list or table.
- **Cross-references** ("see 7", "under 9", lines 34, 45, 104) are bare numbers. Use "§".
- **Citations in §2** (lines 23-30, 24, 34): only the first MODEL-ROUTING.md reference is linked, and code paths are unlinked.
- **Open checks** (line 88) are a run-on sentence in the wrong section and duplicate line 34. It also narrates a tool action ("a glob found only branch names").
- **Placeholder definitions** (line 78, §8): X is a percentage, Y is points, Z is a percentage, only implied.
- **Header column "Fact"** (line 21): use "Documented behavior".
- **Tense** (line 15): "replaces" against "proposed replacement" on line 3. Use "would replace".
- **Jargon**: "DELTA" in the filename, "Stage 5-8" and "EGM" (lines 5, 9), "hot path" (line 54), "this folder" (line 100), "held-out split / corpus / set" for one thing.
- **Wording**: "It is correct if the evaluation shows no gap" (line 51) is a verdict. Say "retained if".
- **Candidate set** (lines 62, 74, 104): "zero or more classifiers" conflicts with "the default candidate is local" and with a definition of done that needs results. Require at least one, or say zero ends in a baseline-only report.
- **Duplicates**: the sensitive-subset requirement appears as both a measure and a gate (lines 68, 83).
- **Safety gate** (lines 68, 84): rejects a candidate for failures the baseline may already have. Make it relative and keep the absolute zero as a deployment condition.
- **Spec amendment wording** (lines 42, 52): "no spec amendment" should say "no amendment for this evaluation".
- **vllm rejection** (line 55): the reason is concrete and meets the standard. Link the specific review report in line 9 (the record is self-referential).
- **Definition of done** (lines 12, 104): no owner or date.
- **Non-goals duplicate** §4 and §9 items (lines 40-45).

## What passed

The Alternatives section is present with concrete, unattributed rejection reasons. Heading structure is a single H1 and H2 sections 1-10 with no skipped levels. All four link targets resolve. The caveats on lines 19 and 9 name a reader decision and were kept.

## Cross-stage overlap

D-M2, D-M3, D-M4, D-M7, D-M8 and D-M9 repeat Stage 5 findings F1-F5. Two independent stages reached the same set. They are the real content of the revision, and the rest is clarification.
