# Comprehension Report (Stage 6), Round 2

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-125`)
**Reviewer:** `egm-comprehension`, completed. It read the document alone, with no other file.

## What this proposes

The document proposes an offline experiment, with no production change. It would test whether adding a "semantic signal" from a candidate classifier helps SOP's model-class router pick `small`, `medium` or `large` more accurately. The test runs on a frozen, human-labelled corpus of tasks. Each candidate's output passes through a fixed raise-only adapter into the existing router. That adapter can raise a class but never lower one. The result is compared with a baseline, and with a baseline whose JEV evidence is backfilled, on under-routing and over-routing. Operator-set thresholds (gates X, Y, W, Z and minimum sizes) decide the outcome. The outcomes are a recorded negative result, a follow-on proposal, "gap but no candidate passes", or "inconclusive".

## How the existing system works, per this document

A deterministic, off-by-default router maps typed evidence to a class. The evidence is task structure counts plus typed JEV analysis output. It defaults to `medium`. It forces high-risk work to `large`. It allows `small` only when every signal affirmatively supports it, and that requires JEV evidence. It must not parse text or keywords, and a model must not control routing. Signals merge by taking the higher level, so adding one can only raise a class. Escalation after failure belongs to RECOVERY.md. Benchmark-driven or cost-driven routing is not implemented. A separate decision-A/B harness exists but scores a six-action decision corpus, not class routing.

## Findings

1. **Major.** §3, §7 (Entry gate), §5 (Measures). The Entry gate tests "the baseline's" rates, but the experiment has a baseline, a backfilled comparator and candidates. It does not say which baseline it means, or whether gates apply per group or overall. §5 says the baseline over-routes by construction on JEV-absent tasks, so that group alone could meet the Entry gate trivially.
2. **Major.** §3 against §5 and §7. The adapter is raise-only, so it can fix under-routing but not over-routing. Yet the Entry gate fires on over-routing alone, and the Quality gate allows "raises over-routing by no more than W". If over-routing is the only baseline problem, the experiment cannot help by design, and the document does not say what happens then. The Entry gate should probably cover under-routing only.
3. **Major.** §1 and §3. The adapter is "the fixed step that turns a candidate's output into a router input", but the document never says how a candidate's output becomes the closed typed value. It gives only "for example a complexity level". It does not say how an invalid output differs from an abstention, or what "adapter variants" in §5 are. A reader cannot picture the chain corpus, candidate, adapter, `router.Decide`.
4. **Major.** §2 "What this means" and §9. "A model must not control routing" is reconciled with JEV by "JEV supplies evidence and SOP's router decides". The adoption proposal must then show a candidate is "no more able to control routing than JEV already is". There is no criterion for what "control" means. The paragraph also says the question is "settled" and "must show" in the same breath.
5. **Major.** §5 Sample size and §7. "The lower end of the interval for the difference" is given with no interval type, confidence level or method. Sample sizes are blank with no guidance. Under-routing, over-routing and sensitive tasks may each be rare, so the gates may be unreachable, and nobody is named to decide that. The Safety gate does not say whether one task is a failure or whether it is a rate, and has no interval.
6. **Major.** §5 Candidates. Multi-run variation is "recorded", but no gate or rule uses it. Reproducibility in §7 is defined only as repeating from a recorded corpus version, which does not mention variance. A high-variance candidate has no stated consequence.
7. **Nit.** §1 and §2. JEV is described and linked but its expansion is not given. "EGM review", "operator", "decision memory", `routing.json`, "deceleval" and "label reviewer" appear without a gloss. "Operator" is used most and never defined, and it is distinct from the owner ("SOP project maintainers").
8. **Nit.** §2. The note says rows were not checked against running code and that the `Signals.Merge` row was read from a source file. The reader cannot tell whether the raise-only claim, which the whole design depends on, was verified. The last row (decision memory, "this PRD follows the same pattern") is unclear without opening the README.
9. **Nit.** §7 units. `X` is a percentage of held-out tasks but is compared with a rate. `Y` and `W` are percentage points of a difference of rates with no stated denominator.
10. **Nit.** §8 items 3, 5, 6 and §9. A "stronger candidate" may be added before a negative result closes the question, but §5 and §8.3 cap candidates at two, named before any run. It is unclear whether the stronger one counts toward the cap. "Gap found, no candidate passes" is also not clearly separate from the "negative result" in §1.
11. **Nit.** Header "Review record", §1 and §10. "This revision has not been reviewed again" cites a report whose relevance a new reader cannot judge. §10 gives no date, since it depends on the §7 values.

## Note for the author

Findings 1 and 2 are the same issue as round-2 Stage 5 R1 (Entry gate on over-routing). Finding 3 is a remaining gap in the adapter definition (round 1 A1 asked for it, and the revision defined the direction but not the candidate-to-value mapping). Finding 5 shows the statistical floors from round 1 A3 are in place but under-specified. Finding 8 matches Stage 5's observation that the raise-only claim now has a source but no run.
