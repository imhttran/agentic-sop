# Critic Report (Stage 7)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING.md` (`1-225`, whole file)
**Standard:** `feature-spec-standard.md` (design and structural reviewers). The style reviewer used its own rules.
**Context given:** `README.md`, `docs/architecture/OVERVIEW.md`, `model-routing.md`, `multi-agent-orchestration.md`, `PRD-MULTI-AGENT-ORCHESTRATION.md`, `docs/specs/MODEL-ROUTING.md` (the style reviewer got a subset and no spec).

## Reviewer status

| Reviewer | Status | Result |
| --- | --- | --- |
| `egm-design` | completed | Fail: 3 blockers, 7 major, 5 nits |
| `egm-structural` | completed | 2 blockers, 2 major, 4 nits |
| `egm-style` | completed | 0 blockers, 8 major, 11 nits |

Reviewers read the repo docs and grepped for files. None ran code or tests. Router and spec claims below come from the reviewers and I have not re-verified them myself.

## Consolidated findings

IDs map back to the raw reviewer findings in the traceability table at the end.

### Blockers

**C-B1. No "Alternatives Considered" section** (whole file; nearest lines 86, 161, 199)
- Raised by: design B3, structural 1.
- The standard fails a spec that proposes one path without rejected designs and reasons. Line 86 (external router as "future"), line 161 (candidate classifiers, none preselected) and line 199 (a risk row) are not rejections.
- Missing alternatives: extend the existing deterministic router and its typed signals only; rule or keyword routing; embeddings or a vector database (line 39 only declines to mandate them); adopt vllm-project/semantic-router; keep routing static.
- The sibling PRD has this section at its §11, lines 644-656.

**C-B2. The PRD ignores the implemented router and the normative routing spec** (lines 1-22, 56-90, 99, 106, 143, 182, 223-225)
- Raised by: design B1, structural 2, style M2/M3, Stage 5 B2.
- `docs/specs/MODEL-ROUTING.md` and `docs/architecture/model-routing.md` describe a deterministic, off-by-default router: `router.Decide`, the `routingForTask` seam, `routing.json`, `SOP_MODEL_ROUTING_ENABLED`, `--model-class` and a local-first fallback. The PRD never cites any of it and presents routing as new. The goal "support local-first routing" (line 29) already exists. The problem statement at line 20 is inaccurate.
- Rewrite as a delta: what exists, what this adds, and what it amends.

**C-B3. The design contradicts MUST/MUST NOT rules in the spec, and the PRD never says so** (lines 14, 62-63, 77-81, 99, 101, 106)
- Raised by: design B2, structural 2, Stage 5 B1.

| PRD element | Spec rule (as reported by the reviewers) |
| --- | --- |
| Signal extractor classifying request text (lines 77, 99) | Router consumes only typed evidence, never free-form prose (spec line ~265). No string matching on summary, detail or message text (~279). |
| A classifier-driven route | "A model MUST NOT control routing" (~422). |
| Fallback on low confidence (SR-06, line 101) | "A bare confidence threshold MUST NOT be a routing rule" (~304). Availability fallback is not triggered by timeouts, invalid output or generation failure. |
| Budget and latency ranking (SR-11, line 106) | Cost- or benchmark-driven routing is listed as not implemented (~444). |

- The spec's typed JEV evidence is the existing semantic-signal path. The PRD does not say whether the classifier replaces, supplements or sits beside it. It also sits against the README principle that a model never judges its own output.
- Needs a named operator decision: amend the spec, or keep the classifier advisory and outside `router.Decide`.

### Major

**C-M1. SR-06 fallback is undefined and unmeasurable** (lines 101, 103, 114-139)
- Raised by: design M1, style 6.
- Triggers on "low confidence" while the contract shows `confidence: null` and says it is optional and uncalibrated. It does not say which class the fallback lands on (the spec's safe default is `medium`) or how it differs from the existing availability fallback, escalation and replanning.

**C-M2. Tier vocabulary and example contradict the built-in class table** (lines 48-49, 99, 130-131)
- Raised by: design M2, structural 2, style 4.
- The PRD says "tier", SMALL/MEDIUM and `model_tier`. The repo says "class" and has small, medium and large. SR-04 omits `large`.
- Per the design reviewer, built-in `medium` is cloud-located, yet the example shows `medium` with `locality: local`. Line 49 routes complex analysis to MEDIUM, while the spec sends high-risk or sensitive work to `large`.
- The PRD does not say how a local-only constraint (line 148) interacts with sensitive work going to cloud-class `large`. It does not use the spec's typed locality sources.
- Add a term map from PRD terms to repo terms.

**C-M3. Mode model and evidence do not map to existing flags and artifacts** (lines 96, 112-139, 143, 171)
- Raised by: design M3, style 7, structural 2.
- `disabled | shadow | active` is not placed against `SOP_MODEL_ROUTING_ENABLED` or `--model-class` precedence. It does not say how shadow interacts with a manual override.
- The schema has `recommended_route` and `policy_verdict`, but line 139 and AC-07 require recommended, authorized and actual routes to be distinct. Those fields are missing. `routing.json` already separates class from `execution_source`, so extend that instead of inventing a record.
- `dispatch_performed_by_router: false` conflicts with "Dispatcher" as a component (line 83).

**C-M4. The classifier is called a governed destination with no defined control** (lines 73, 98, 103, 148-149)
- Raised by: design M4, comprehension 5/8.
- SR-03 filters before classification, but the classifier needs the request to classify. Data minimization is unspecified. "Unknown sensitivity" falls to "restrictive policy" with no source for labels.
- Circularity: the spec's sensitive categories come from JEV, which is itself a model call.

**C-M5. No cost, capacity or scalability analysis** (lines 151, 198; §12)
- Raised by: design M5, structural 4.
- A per-request classifier adds latency, tokens and possibly a cloud call. There is no order-of-magnitude overhead estimate, no latency budget and no concurrency ceiling. "Bound" at line 151 has no numbers. Risk rows lack severity or likelihood.

**C-M6. Orchestration dependency is mischaracterized** (lines 7-9, 88-90, 107, 182, 186, 223)
- Raised by: design M6, style 1, Stage 5 M5.
- The PRD calls it "historically reported; verify on current main". It exists, is dated 2026-11-23, is Draft and says implementation unauthorized. There is no agent registry to reuse. Role profiles (MAO-011) are deferred and D11 limits v1 to non-mutating work. SR-12 and Phase 4 are blocked on the orchestration PRD's decisions (D1, D2).

**C-M7. Verification deferred although it can be done now** (lines 182, 218-225, plus claims at 73, 84, 154)
- Raised by: design M7, style 5, Stage 5 M1.
- The body asserts "existing" boundaries, audit conventions and fail-closed policy as fact, while line 225 says nothing was verified. Add a verified-baseline table. Move verification status to the header. Check the `decision-ab` name: the design reviewer found `cmd/deceleval-ab`, so the name may not match.

**C-M8. Problem statement is inaccurate and unevidenced** (lines 18-22)
- Raised by: style 2, design B1.
- It implies static-only routing and claims "inappropriate workflow selection" when README says lifecycle transitions are deterministic and model-free. No measurement or incident backs either claim. Name the actual gap and cite evidence.

**C-M9. Acceptance criteria are not all gates** (lines 54, 163-176)
- Raised by: style 8, design N1.
- AC-08 is only a reporting task. AC-10 is circular ("applicable gates"). AC-04's 90% gate is arbitrary, and if an eligible set can contain every class the metric is trivially met.
- Compare against the existing deterministic router's accuracy as the baseline to beat.

**C-M10. Architecture is generic and incomplete** (lines 58-86)
- Raised by: structural 3.
- Components have no mapping to `router`, `model.Resolve`, `applyLocalFallback` or `routing.json`. "If repository assessment confirms suitability" leaves the design open. The mermaid diagram omits the fallback path (SR-06) and the shadow branch (SR-07).

### Nits

- **Metadata** (lines 4-10): "Draft — proposed" repeats itself. "Proposed repository path" is wrong because the file is already there. Sibling PRD records owner, path and review record.
- **ID collisions** (lines 185-187, 206-212): Phases 3 and 5 and decisions D1-D5 reuse names the spec and the orchestration PRD already use. The orchestration PRD §0 renamed its IDs for this reason. Use a unique prefix.
- **Links** (lines 8-9, 220-223): code spans and bare URLs instead of relative Markdown links. `decision-ab`, CLEF/Nimble and SMALL/MEDIUM need a gloss or a path. The video and vLLM references need a stated reason, a pinned commit, or removal.
- **Priority and traceability** (lines 94-108, 163-174, 184): "Later" is not a defined priority. The scale is never defined. SR-xx do not map to AC-xx, SR-11 has no criterion, and AC-09/AC-10 are missing from the Phase 2 exit.
- **Heading style** (lines 26, 35 against 75, 88): unnumbered H3s under §3, numbered under §5.
- **Repetition**: "policy retains authority; routing is not an authorization" appears about six times (lines 14, 73, 81, 139, 147, 154). State once and cite. SR-03/08/09 duplicate §9 bullets (150, 152, 153).
- **Loose wording**: "evidence", "auditable" and "traceable" are used interchangeably. "Governance control plane" (lines 16, 5.2) is asserted, not explained. README line 49's wording is available.
- **Threshold hedging** (lines 163, 168, 176): the 90% number is flagged provisional three times. Drop the repeats.
- **Zero-risk caveat** (line 167): "not a guarantee of zero production risk" informs no decision. Drop.
- **Hedges** (lines 86, 143, 159, 173): "where practical", "if applicable", "as applicable" appear about eight times without a named decision.
- **Undefined terms** (lines 143, 155, 189): "unrestricted routing", "material degradation", "routine implementation decisions" and "security-sensitive changes" are undefined, and AC-02 has no test for line 155.
- **Line 198**: "disable when unjustified" has no criterion. Reference the AC-08 budget.
- **Confidence** (lines 123, 139): the spec already says confidence may be evidence but cannot select a class alone. Cite it.
- **Lines 220-225**: "user-provided video" and "prior project discussion" cannot be recovered by a new reader.

## What the reviewers did not flag

Structure: H1 then numbered H2s, with no skipped heading levels. Tables and the mermaid and json fences are well formed. Problem Statement, Goals and Non-Goals, Proposed Architecture and Risks all exist.

## Traceability

| Consolidated | Raw findings |
| --- | --- |
| C-B1 | design B3; structural 1 |
| C-B2 | design B1; structural 2; style 2, 3; Stage 5 B2 |
| C-B3 | design B2; structural 2; Stage 5 B1 |
| C-M1 | design M1; style 6 |
| C-M2 | design M2; structural 2; style 4 |
| C-M3 | design M3; style 7 |
| C-M4 | design M4 |
| C-M5 | design M5; structural 4 |
| C-M6 | design M6; style 1 |
| C-M7 | design M7; style 5 |
| C-M8 | style 2 |
| C-M9 | style 8; design N1 |
| C-M10 | structural 3 |
| Nits | design N2-N5; structural 5-8; style Nits |

## Overlap with earlier stages

C-B2 and C-B3 repeat Stage 5 B1 and B2. C-M7 repeats Stage 5 M1, and C-M6 repeats Stage 5 M5. Three independent stages reaching the same conclusion suggests the PRD needs a rewrite as a delta against the existing router, not a patch.
