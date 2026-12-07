# Zoom Out Report, Stage 8 (Intermediate)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING.md` (lines 1-225). The document has not been edited since Stage 5.
**Reviewer:** `egm-zoom-out`, completed.
**Verdict: do not patch. Replace the PRD with a short delta document, or fold it into `docs/specs/MODEL-ROUTING.md` as an amendment proposal.**

## Verification depth

The reviewer checked these in the repo: `internal/router/router.go` exists, and `MODEL-ROUTING.md` line 422 ("A model MUST NOT control routing"), line 304 (a bare confidence must not select a class) and line 444 (benchmark- or cost-driven routing not implemented). It did not read the router source or the README, `OVERVIEW.md`, `model-routing.md` or the two orchestration documents. It took Stage 5-7 findings from their reports.

A glob found no `decision-ab` path in the working tree, only git branch names. Stage 7 saw `cmd/deceleval-ab`. The name and path of the evaluation harness need checking before any plan relies on it.

## What the later stages change

1. **Severity upgrades**
   - Stage 5 M1 (Phase 0 defers readable facts) is now a Blocker. Stage 6 shows a naive reader cannot follow the document. Stage 7 shows the "existing" claims are wrong or unchecked (tier versus class vocabulary, `large` omitted, `medium` shown as local).
   - Stage 5 M5 (orchestration status) and M2 (scope creep) are now linked. SR-12 and Phase 4 depend on an agent registry that does not exist, in a PRD whose implementation is unauthorized. They cannot be built and should be deleted.
2. **Stage 5 B1 is wider than first reported.** The PRD hits the spec's rules on model control of routing (line 422), free-form text routing, bare-confidence selection (line 304, which SR-06 violates directly) and cost-driven routing (line 444, which SR-11 hits). It is a spec amendment that does not say so.

## Findings

### Z1. The combined remediation does not fit the MVP - Blocker
* **Scope:** whole document. Stage 5 B1, B2, M1-M10. Stage 7 C-B1 to C-M10.
* **Issue:** A faithful fix would add: a verified-baseline table, an Alternatives section, a term map, a spec amendment, a counterfactual replay harness (M6), a post-dispatch shadow worker (M7), a rules-then-model cascade with memoization (M8), a bounded escalation mechanism (M9), a coverage floor and error weights (M10), a cost and capacity analysis (C-M5), a component-to-code map, and a fuller diagram. That produces a larger document than today for a delta Stage 5 sized as "one optional signal source plus a shadow comparison".
* **Recommendation:** Drop these from the rewrite:
  * M9 escalation: a new runtime behaviour and a second spec amendment, outside shadow scope.
  * M8 memoization and cascade: "rules decide, the model is consulted on abstention" is one sentence, not a design. Memoization is premature.
  * M7 background worker: adds concurrency machinery before any latency is measured.
  * C-M5 concurrency ceiling and cost model: measure first, as AC-08 already says.

### Z2. The smallest MVP is offline replay, not a shadow runtime - Major
* **Scope:** SR-01, SR-07, Phases 1-2 (lines 96, 102, 183-184). Stage 5 M6, M7.
* **Issue:** Runtime shadow cannot measure outcome metrics (M6) and adds hot-path risk (M7). Both go away if the MVP is an offline evaluation: run the existing evaluation harness over a frozen corpus and score a candidate classifier against `router.Decide` on label agreement. There is no production path change, no mode flag, no `routing.json` field and no new evidence format.
* **Effect:** This removes SR-01's shadow mode, SR-07, SR-08, SR-10, AC-02, AC-07, AC-09, the mode and evidence mapping (C-M3) and most of the trust-boundary section. Runtime shadow earns a place only after offline results show a delta worth chasing.

### Z3. No entry gate, so the PRD may be unnecessary - Major
* **Scope:** lines 18-22, 163-176. Stage 5 M3. Stage 7 C-M8, C-M9.
* **Issue:** No document says the existing router misroutes anything. If the offline run shows it is adequate, the right outcome is "no change". The PRD has no stop condition other than operator discretion.
* **Recommendation:** Add a falsifiable entry gate: "the existing router is wrong on at least X% of the held-out corpus", where wrong means a less-capable class than the expected eligible set. The operator sets X.

### Z4. Resolve the spec conflict by scoping, not by amendment - Major
* **Scope:** lines 14, 77, 99, 101, 106. Stage 7 C-B3.
* **Issue:** Four spec rules would need amendments for the PRD as written. An offline-evaluation MVP needs none, because the classifier never sits in the routing path.
* **Recommendation:** Defer every amendment (SR-06 confidence trigger, SR-11, escalation) to a later proposal that cites measured results. Do not put four amendments into the §13 decision table before any data exists.

### Z5. Alternatives Considered should stay small - Nit
* Keep it to one table: static, extended deterministic router, offline classifier evaluation, vllm semantic-router. The "extend the existing router" row is the default.

### Z6. Several Stage 7 items are format polish - Nit
* ID collisions, heading style, repetition, hedging and links cost nothing in a rewrite. Fix them only if the document survives. Do not run another review loop on this version.

### Z7. Most Stage 6 findings come from reading the PRD in isolation - Nit
* The undefined SOP internals are legitimate complaints for a self-contained PRD. A one-paragraph "current state" with links resolves them, because the definitions already live in `model-routing.md` and the spec. Link, do not duplicate. Findings 5-7 (contract and acceptance-criteria definitions) disappear if the contract and runtime criteria are cut per Z2.

## Recommended disposition: rewrite, narrowed

1. Archive or mark the current document as superseded.
2. Write a one-to-two page replacement:
   * Verified current state (router, class table, `routing.json`, spec rules), with links.
   * One falsifiable question: does a semantic classifier beat `router.Decide` on a frozen corpus?
   * An offline evaluation plan on the existing harness. Check the harness name and path first.
   * Operator-owned entry and exit gates.
   * Non-goals: no runtime mode, no spec amendment, no agent or workflow routing, no external router.
   * The small alternatives table.
3. If the offline result shows a worthwhile delta, open a separate spec-amendment proposal. Shadow mode, evidence format, escalation and cost routing belong there.
4. If it does not, record the negative result and stop.

## Questions for the author

* Is the operator willing to accept an offline-only MVP? If not, Z2 fails, and so does the cost argument for M6 and M7.
* Does the video or the vllm reference carry a design decision? If so, state it. If not, drop them (Stage 5 N5).

## What passes

* Non-goals: no new service, no vector database, no proxy.
* Disabled-by-default posture.
* Deterministic policy authority over untrusted classifier output. The spec already holds this rule, so the PRD should cite it instead of restating it.
