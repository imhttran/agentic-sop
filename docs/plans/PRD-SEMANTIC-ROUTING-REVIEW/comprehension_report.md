# Comprehension Report (Stage 6)

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING.md` (`1-225`)
**Reviewer:** `egm-comprehension`. It read the PRD alone, with no other file and no project context.

## What this proposes

The document proposes a "semantic routing" feature for SOP (agentic-sop). It would read a request, estimate its intent and complexity, and recommend where to send it. The target is a model tier (SMALL or MEDIUM, local or cloud), and later an agent role, skill or workflow. The model's guess is only advice. Fixed, rule-based SOP policy keeps sole authority over permissions, data locality, tool access, isolation, lifecycle and approvals. The first release runs in "shadow" mode: it records recommendations and changes nothing. Active routing comes only after evaluation against a test corpus, the release gates AC-01 to AC-10, and operator approval. It is built in phases 0-5, and the MVP is shadow-mode model-tier routing.

## How the existing system works, per this document

The document says very little about the existing system, and everything it says is vague or unverified. It says SOP already has model providers, with SMALL and MEDIUM configurations. It has "decision adapters" (CLEF/Nimble), a `decision-ab` evaluation skill, and policy enforcement. It also has lifecycle transitions with verification gates, audit and evidence conventions with redaction, and an orchestration PRD. Static model assignment is the current routing. The document says that current repository state and interfaces are unverified, and that Phase 0 must establish them. The reviewer can't write a concrete paraphrase of how any of these pieces work or connect.

## Findings

1. **Blocker.** Sections 5, 5.1, 8, 11 (Phase 0) and 15. The document never describes how SOP's existing mechanisms work: "existing SOP execution path", "existing verification and lifecycle gates", "existing audit conventions", "existing fail-closed policy". SR-03, SR-08, SR-09, SR-10 and the reuse goals depend on them. A reader can't tell what is reused, what "lifecycle state" means, or what the fail-closed behavior is. Without a short description of the current system or links to it, the routing contract can't be checked against anything.

2. **Major.** Lines 9 and 223. "Decision adapters (CLEF/Nimble)", "decision-ab" and "SMALL/MEDIUM provider configuration" are not defined or linked. CLEF and Nimble are never expanded. The reader doesn't know what an adapter returns or why it could serve as a classifier (lines 161, 199). The document makes a decision depend on their contract ("reuse only if its current contract supports routing evaluation") without stating it.

3. **Major.** SMALL, MEDIUM and "model tier" (lines 48-49, 99, 131). The document doesn't say how many tiers exist, how a tier maps to a provider and a locality, or whether tiers are ordered, although "escalation", "under-routing" and "over-routing" imply an order. The example uses lowercase "medium" in JSON and uppercase in prose without saying whether they are the same identifier.

4. **Major.** The "Related requirement" row (line 9) and Section 5.2. The orchestration PRD is marked "historically reported; verify on current main", so even its existence is uncertain. SR-12 and Phase 4 lean on it, yet the reader gets no summary of what orchestration provides. "Registered agent roles", "approved orchestration interfaces" and "delegation boundaries" are undefined.

5. **Major.** Section 5 flowchart and prose, against SR-03. "Preflight policy and data minimization" decides what may reach the classifier, but the document doesn't say what minimization does, who produces "trusted execution context", where the classifier runs, or how it is called. Line 73 says the classifier is "itself a governed processing destination" without explanation. Step D (candidate selection) sits before the policy gate at step E, and line 81 says the selector ranks "configured eligible destinations". That implies eligibility filtering happens before E, but the diagram shows it only at E. It is unclear whether filtering happens twice, and how that squares with SR-03 ("filter before classification and recheck before dispatch").

6. **Major.** Section 7 contract. `confidence: null` sits beside `abstain: false`. It is unclear how abstention differs from low confidence or from "unknown values" in SR-02. SR-06 requires fallback on "low confidence", but no threshold or definition exists and the example is null. `policy_verdict: "allow"` appears in a shadow record, which sits oddly with line 139 (a shadow recommendation is not an authorization). The "deterministic fallback" route (SR-06), "prior approved static route" (SR-10) and "approved fallback" (line 195) are never defined or sourced.

7. **Major.** Section 10, AC-04 and AC-05. "Routable cases", "expected eligible route sets", "coverage" and "under-routing/over-routing" are undefined. AC-04 says abstentions can't inflate accuracy but never says how accuracy is computed. AC-05's "material regression" has no definition (deferred to D4). Phase 2 requires AC-01-08 "evidence available" without saying whether they must pass.

8. **Major.** Section 9, plus "restricted repository context" in Section 4. The document doesn't say where data sensitivity labels or policies come from, how they attach to a request, what the policy tiers are, or what "locality" means beyond local versus an implied cloud. It also doesn't say how the "actual configured destination" is determined.

9. **Major.** Sections 4, 11 and 13. "Operator" is never defined, and its relation to the "Security operator" and "Platform operator" is unclear. The split between "routine implementation decisions" and "security-sensitive changes" doesn't say who classifies a change. D3 says "confirm which policy contexts and destinations are eligible" with no stated current answer.

10. **Nit.** Section 8 and SR-10. "Existing configuration mechanisms", "established secret-management mechanism" and `.env.example` "if applicable" are vague. SR-10 says rollback happens "without code changes" and AC-09 says "reload or restart as applicable", but neither says which applies.

11. **Nit.** Section 5.1. Go appears only in "prefer an in-process Go implementation if repository assessment confirms suitability". Nothing else names SOP's language, and this conflicts with Section 7's "adapt serialization to repository conventions".

12. **Nit.** Lines 220-221. The video and vLLM semantic-router references have no summary and don't say what the document borrowed from them.

13. **Nit.** SR-12, SR-13 and SR-11. Priority (Must, Should, Later) and phase aren't linked. SR-11 ("Should") has no phase.

14. **Nit.** Section 5.2 and line 16. "Governance control plane" is asserted, not explained, yet Section 5.2 uses it to draw the boundary with orchestration.

## Note for the author

Findings 1-4 and 8 are the same gap seen from different places. The PRD relies on SOP internals it never describes. This lines up with the Stage 5 blockers B1 and B2. A short "current state" section, carrying the verified-baseline table recommended in Stage 5 (M1), would close most of them. Findings 5-7 and 9 are definition gaps that stand on their own.
