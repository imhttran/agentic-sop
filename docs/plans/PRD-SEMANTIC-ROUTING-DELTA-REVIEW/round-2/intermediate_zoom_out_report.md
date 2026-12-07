# Zoom Out Report, Stage 8 (Intermediate), Round 2

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-125`). Not edited since Stage 5.
**Reviewer:** `egm-zoom-out`, completed. It read `router.go` (lines 225-355) and the Stage 5-7 reports. It did not read the context files and relied on those reports for the §2 spec rows, so those are unverified in this stage.

**Verdict: revise by narrowing, not by adding.** Do not do another full-weight revision. Cut the PRD to a baseline-only Stage 0 with a stop/continue gate, and park the candidate-run design to be written as a separate Stage 1 PRD only if Stage 0 passes.

## Is the central design sound?

Not as written. With a narrower adapter contract it is sound, but then `Signals.Merge` is unnecessary.

The reviewer confirmed Stage 7 R2-B1 in `router.go` (line 253 ORs `JEVAvailable`; `decideClass` returns `medium` when it is false; `qualifiesSmall` requires it). It also traced the narrow contract and found two points the earlier stages did not state:

* **The adapter reduces to a lookup.** If it sets only `Complexity` and never `JEVAvailable`, `Risk`, `Sensitive` or `Scope`: `HIGH` gives `large`; `MEDIUM` changes the class only when the baseline was `small` (it then gives `medium`); `LOW` or an abstention changes nothing. The whole experiment is `adapted = max(baseline, f(candidate value))`. `Merge` adds a hazard (the JEV flag) and no value.
* **Risk is the wrong field to offer** (line 44 says "optional Risk"). `Risk=High` forces `large` through the spec's risk floor, which lets a model drive the safety floor and sits badly with "a model must not control routing". Offer Complexity only.

### Finding A - Blocker (confirms Stage 7 R2-B1)
* **Scope:** lines 30, 44, 93
* **Recommendation:** State the adapter is `max(baseline class, mapped class)`, equivalently that it sets `Complexity` only. Say `Merge` is monotonic for level fields and not for `JEVAvailable`. Replace the Safety gate with one replay assertion: the adapted class is at least the baseline class on every task.

### Finding B - Major (new)
* **Scope:** lines 44, 68
* **Issue:** Under the narrow adapter the experiment's reach is small. On JEV-absent tasks the baseline is already `medium`, so a candidate matters only by emitting `HIGH`. On JEV-present tasks it matters only on baseline `small` or `medium` tasks. The effect is two-valued (`small` to `medium`, `medium` to `large`), and a candidate that cannot reach `small` cannot deliver the main cost benefit.
* **Recommendation:** Add one sentence to §3 naming this reach, and state the expected baseline on JEV-absent tasks (round-2 critic M6). It also makes the operator's choice in §8 item 1 informed.

## Essential fixes

1. Finding A (adapter contract, false raise-only claim).
2. Entry gate on under-routing only, per group (lines 68, 91). Report baseline over-routing as its own finding.
3. Abstention scores as the baseline class (line 73), because the current text contradicts the adapter.
4. Status wording (lines 36, 44): "proposed", not "decided here"; soften "is settled by", since a "control" criterion does not exist.
5. Narrow the scope (below).

## Severity changes from earlier stages

* Stage 5 R3 (design heavy before the premise is measured): Major to **Blocker**. It is the main reason to narrow.
* Stage 5 R4 (backfill as required comparator) and R5 (extended JEV rubric candidate): Major to **deferred**. They constrain Stage 1 design and are irrelevant to Stage 0.
* Stage 5 R6 (exploratory `small`-evidence arm): Major to **Nit**. Park it with Stage 1.
* Stage 7 M1 (missing Risks, Goals, Architecture sections): Major to **Nit**. A three-line Goals note and a short Risks table at most.
* Stage 7 M3 (held-out multiplicity), M4 (run variance), M5 (backfill and fallback privacy) and comprehension 5 and 6 (interval method): Major to **deferred**. None applies until a candidate runs. Write them once in the Stage 1 spec with real baseline rates in hand.
* Stage 7 M2 (label circularity): stays Major for Stage 0, cheaply. Relabel the test-case tasks blind, set one agreement floor and one adjudication rule, and rename one of the two uses of "agreement".

**Polish, one edit or skip:** Stage 7 M7 (one success question, apart from the Entry-gate fix), M9 (OPENJEV §17 relationship, one sentence), M10 (units), M11 (becomes trivial once the adapter is a lookup), all style and structure nits, the embeddings and README rows, the stronger-candidate cap, open checks 1 and 3 (closable now), and the review-link checks.

## Narrow to a baseline-only Stage 0 - Major

* **Scope:** lines 64-79, 87-98, 105-112
* **Issue:** The PRD commits an operator to labelling, two reviewers, a held-out split, interval gates, repeated runs, six gates and six decisions before showing the router under-routes anywhere. `X`, `Y`, `W`, `Z` cannot be set sensibly before baseline rates are seen. `DECISION-MODEL-FINDINGS.md` already points to "inconclusive" results on small corpora.
* **Stage 0 (this PRD):**
  * Run the deterministic router, with no model calls, over a small blind-labelled sample of tens of tasks. Use historical `routing.json` and escalation records as a calibration proxy, not ground truth.
  * Report baseline under-routing and over-routing split by JEV-present and JEV-absent.
  * Keep one stop/continue gate: if baseline under-routing is below an operator-set `X`, close with "no change"; otherwise open a Stage 1 PRD.
  * Keep §3's adapter contract (Finding A), §6 for approving which tasks enter the sample, and §9's "no gap" outcome.
* **Stage 1 (a separate PRD, only if the gate opens):** candidates, saved outputs, the backfilled comparator, the extended-JEV-rubric candidate, interval gates and held-out split, variance, locality, and the `small`-evidence exploratory arm. Stage 0's measured rates set its thresholds and minimum group sizes.
* **Cost of narrowing:** none at runtime. One more document later, but every deferred item is then written once against real numbers.

## What passes

Reuse of `router.Decide`, no production change, shadow mode and the external router deferred or rejected, and the Entry-gate stop condition. The reviewer found no fault in the §2 row on `Signals.Merge` apart from its monotonicity wording (line 30).
