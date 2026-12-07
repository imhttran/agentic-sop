# Goldfish Review Report (Stage 5, Initial Zoom Out)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING.md` (`1-225`)
**Context given to reviewers:** `README.md`, `docs/architecture/OVERVIEW.md`, `docs/architecture/model-routing.md`, `docs/architecture/multi-agent-orchestration.md`, `docs/requirements/PRD-MULTI-AGENT-ORCHESTRATION.md`.
**Not given:** the URLs in section 15 (video, vllm-project/semantic-router). Reviewers cannot open URLs and no local copies were provided.
**This report replaces the earlier Stage 5 report written at 08:48 on 2026-12-07.**

## Reviewer Status

| Reviewer | Status | Verification depth |
| --- | --- | --- |
| `egm-zoom-out` | completed, verdict: revise before approval | Read `docs/specs/MODEL-ROUTING.md` lines 380-449. Confirmed `internal/router`, `internal/model`, `internal/run/routing_artifact.go` by listing and grep only. Did not read the router source. |
| `egm-inventive-catalyst` | completed | Read only the target and the five context files. Router claims rest on `model-routing.md` and the README, not Go source. |

I have not independently re-verified the router, spec or code claims below.

## Main conclusion

Both reviewers agree on the central problem. SOP already ships a deterministic, opt-in model router (`router.Decide`, `model.Resolve`, `routing.json`, `SOP_MODEL_ROUTING_ENABLED`, `--model-class`). The PRD presents routing as a new capability and defers the comparison to Phase 0. The real delta is probably one new optional signal source plus a shadow comparison. The PRD never says so.

## Findings (Blockers, then Major, then Nits)

### B1. Conflict with the normative model-routing spec - Blocker
* **Lens:** `egm-zoom-out` (supported by catalyst finding 1)
* **Scope:** lines 14, 16, 56-90, 110-139
* **Issue:** `docs/specs/MODEL-ROUTING.md` ("Boundary", about line 412) says routing MUST stay SOP-owned and deterministic, and a model MUST NOT control routing. It lists learned or LLM-controlled routing as not implemented (lines 440-448). The PRD's Signal extractor is a model or classifier whose output feeds route selection. Sections 5.2 and 9 treat its output as advisory and policy-gated, which is a sound mitigation, but the PRD never states the conflict or says the spec would change. Phase 3 (active routing) is contractually blocked as written.
* **Recommendation:** Name the conflict. Either add a spec amendment as an operator decision in section 13, or restrict the classifier to shadow-only advisory output that never feeds `router.Decide`.

### B2. PRD ignores the existing router and reinvents its seams - Blocker
* **Lens:** `egm-zoom-out`, `egm-inventive-catalyst` (finding 1)
* **Scope:** lines 1-16, 75-90, 110-139, 182
* **Issue:** The Candidate selector, Policy gate, evidence record (SR-08, section 7), the disabled/shadow/active modes (SR-01), the rollback requirement (SR-10) and the recommended/authorized/actual distinction each duplicate something that exists: `Decide`, `Resolve`, `routing.json` (class kept distinct from `execution_source`), `routing_enabled`, `--model-class`. The risk is a second router, a second evidence format and a second off-switch.
* **Recommendation:** Replace the component table with a delta against `internal/router` and `internal/model`. Make the classifier one more optional signal source feeding `router.TaskSignals`, behind an injected interface so `Decide` stays pure. Extend `routing.json` with a `source` field instead of adding a new record. Reframe the title and summary as "add an advisory semantic signal source to the existing router".

### M1. Phase 0 defers facts that can be read now - Major
* **Lens:** `egm-zoom-out`
* **Scope:** lines 182, 199, 225
* **Issue:** The router, spec, evidence artifact, `decision-ab` skill, `cmd/deceleval-ab` and decision adapters exist today. The sibling PRD-MULTI-AGENT-ORCHESTRATION verifies its baseline and cites evidence.
* **Recommendation:** Add a verified-baseline table (implemented, partial, missing). Shrink Phase 0 to residual unknowns.

### M2. Scope exceeds the shadow-only model-tier MVP - Major
* **Lens:** `egm-zoom-out`, `egm-inventive-catalyst` (finding 9, rated Nit there)
* **Scope:** lines 16, 88-90, 99-108, 154-186, 201
* **Issue:** SR-11 (budget, latency, capacity ranking), SR-12 (agent/skill/workflow routing), SR-13 (external router delegation) and Phases 4-5 are speculative. They have no activation trigger. SR-12 sits on orchestration interfaces that are unbuilt: the orchestration PRD is Draft with implementation unauthorized, and `agent.Capability` is a label, not an enforced boundary.
* **Recommendation:** Move these to a deferred list with activation triggers (for example a measured misroute rate). Trim "agent, skill, and workflow" from section 1.

### M3. Root problem is asserted, not evidenced - Major
* **Lens:** `egm-zoom-out`
* **Scope:** lines 18-22, section 10
* **Issue:** The problem is stated as hypotheticals. There is no evidence that the existing deterministic router misroutes enough to justify a classifier.
* **Recommendation:** Make "existing router misroutes X% on held-out cases" an entry gate before Phase 1, measured with the existing router and the `decision-ab` corpus.

### M4. Classifier is a new governed destination, which adds machinery - Major
* **Lens:** `egm-zoom-out`
* **Scope:** lines 73, 148, 197
* **Issue:** Treating the classifier as a governed processing destination adds preflight, data minimization, a second authorization pass and a model call on every request. Local-first is the project's philosophy.
* **Recommendation:** Constrain the MVP classifier to local-only (in-process or deterministic). Defer preflight and minimization design until a non-local classifier is proposed.

### M5. Relationship to the orchestration PRD is unresolved - Major
* **Lens:** `egm-zoom-out`
* **Scope:** lines 9, 88-90
* **Issue:** The PRD calls that PRD "historically reported; verify on current main". It is in the repo, in Draft, with open decisions D1, D2, D12, D13. Both documents say the router must not create a second workflow engine.
* **Recommendation:** Cite its actual status and state that MVP routing is independent of orchestration.

### M6. Shadow mode cannot produce the evidence Phase 2 requires - Major
* **Lens:** `egm-inventive-catalyst` (finding 2)
* **Scope:** SR-07, AC-02, AC-05, AC-08, Phase 2 exit (lines 102, 165, 170, 172, 184)
* **Issue:** AC-02 says the recommended route never executes. AC-05 (no material regression versus baseline) and AC-08 (token and cost versus baseline) cannot be measured for a route that never ran. Shadow can only score label agreement (AC-04). Phase 2 exit cannot be met as written.
* **Recommendation:** Use counterfactual replay of the frozen corpus in the `sop eval` / `decision-ab` harness (synthetic tasks, ephemeral executions on both routes). Split the criteria so Phase 2 exits on AC-01-04, 06, 07 and Phase 3 exits on outcome metrics. Alternative: a bounded canary as a named Phase 2.5.

### M7. Shadow classification sits on the hot path - Major
* **Lens:** `egm-inventive-catalyst` (finding 3)
* **Scope:** section 9 last bullet, SR-07, section 5 flow (lines 59-71, 102, 155)
* **Issue:** The flow classifies in-line before dispatch, while shadow must not degrade the baseline. Timeouts alone bound this.
* **Recommendation:** Run shadow classification after the static route is dispatched, in a bounded worker that drops work under contention and records against the run ID. Report coverage (AC-04 already requires it). This makes AC-02 structural.

### M8. Classifier cost versus savings has only "disable" as a remedy - Major
* **Lens:** `egm-inventive-catalyst` (finding 4)
* **Scope:** section 12 first overhead row, section 10 (lines 161, 198)
* **Issue:** "No classifier is preselected" and "simple rules where sufficient" are framed as competing candidates. Deterministic signals are free and already exist.
* **Recommendation:** Treat it as a cascade. Rules decide when decisive. The model runs only when rules abstain or fall in an ambiguity band. Evaluate the marginal value of the model over rules. Memoize per task-definition hash, scoped by policy and locality.

### M9. Under-routing recovery is not designed - Major
* **Lens:** `egm-inventive-catalyst` (finding 5)
* **Scope:** SR-06, section 9 "unbounded escalation", section 12 (lines 101, 151, 195)
* **Issue:** Escalation is named as a mitigation with no mechanism. The existing local-first fallback is availability-only and is never reached on a generation, validation or gate failure.
* **Recommendation:** Bounded one-step escalation on validation or review failure, re-checked by the policy gate, consuming the existing per-task `max_attempts`. Log each escalation as labeled misroute data. This needs an explicit spec amendment and must not cross a locality boundary.

### M10. Accuracy gate can pass a classifier that mostly abstains - Major
* **Lens:** `egm-inventive-catalyst` (finding 6)
* **Scope:** AC-04, closing paragraph of section 10 (lines 168, 176)
* **Issue:** Accuracy is scored over routable cases and abstention is reported separately. An 80%-abstaining classifier that is right on the rest passes. Over-routing and under-routing are weighted equally.
* **Recommendation:** Gate on accuracy plus a coverage floor. Weight under-routing errors more. Freeze the weights under D4 with operator ownership.

### Nits
* **N1 (lines 5, 8).** Status and metadata say "proposed path", but the file already lives there.
* **N2 (lines 112-139).** The JSON contract overlaps `routing.json`. Drop it or diff it against the existing artifact. Fields such as `confidence: null` and `dispatch_performed_by_router` are below PRD altitude.
* **N3 (lines 163-176).** Ten acceptance criteria and a 90% threshold are heavy for a shadow MVP. Scope gates per phase. AC-09 and AC-10 matter at Phase 3.
* **N4 (lines 143, 189).** The "routine decisions need no approval" sentence and the `.env.example` instruction are plan-level detail.
* **N5 (lines 220-223).** The external video and vllm-project/semantic-router are unverified. Say what is borrowed or drop them.
* **N6 (line 16).** Agent/skill/workflow routing in the executive summary invites scope creep (see M2).
* **N7 (SR-06, section 7, lines 101, 122, 139).** Low-confidence fallback depends on a confidence field that may be null and is uncalibrated. Derive uncertainty from rule-versus-classifier disagreement instead.
* **N8 (SR-06, SR-10, lines 101, 107).** "Deny or require approval" is ambiguous. State that classifier faults fall back to the static route and never create a new denial surface. Denial applies only when that route is itself ineligible.

## What passes
Default-disabled, shadow-first rollout with an operator gate before active routing. Policy authority stays deterministic and classifier output is untrusted and typed. No new service, vector database or proxy. Honest measurement framing. Clear non-goals.

## Items for the author

1. Decide how to treat the spec conflict (B1): amend `MODEL-ROUTING.md`, or keep the classifier advisory only.
2. Decide whether the PRD should be reframed as an extension of the existing router (B2). If the real delta is small, consider whether the PRD is needed at all.
3. Decide whether Phase 2 exit uses counterfactual replay or a canary (M6).
