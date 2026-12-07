# PRD — Policy-Aware Semantic Routing

| Field | Value |
|---|---|
| Status | Draft — proposed |
| Date | 2026-12-07 |
| Product | agentic-sop |
| Proposed repository path | `docs/requirements/PRD-SEMANTIC-ROUTING.md` |
| Related requirement | `docs/requirements/PRD-MULTI-AGENT-ORCHESTRATION.md` (historically reported; verify on current main) |
| Approval | Pending operator review |

## 1. Executive summary

SOP should provide a policy-aware semantic routing capability that selects an eligible model, agent role, skill, or workflow based on the meaning and context of a request. Semantic signals inform selection; deterministic SOP policies retain exclusive authority over permissions, data locality, tool access, isolation, lifecycle transitions, and approval requirements.

The first release targets model-tier recommendations in shadow mode. Active model routing follows only after evaluation and operator approval. Agent, skill, and workflow routing extend the same contract when the orchestration interfaces are ready. SOP is a governance control plane, not a replacement for inference servers or an unrestricted autonomous orchestrator.

## 2. Problem statement

Static model assignments can allocate expensive capacity to routine requests or insufficient capacity to complex requests. Semantic ambiguity can also lead to inappropriate workflow selection. A routing mechanism that optimizes solely for model quality or cost can violate confidentiality, permissions, or engineering governance.

SOP needs a consistent, auditable way to select suitable execution routes without allowing probabilistic judgments to weaken existing controls.

## 3. Goals and non-goals

### Goals

- Select an eligible execution route using intent, complexity, capabilities, and trusted policy context.
- Reuse existing model providers, decision adapters, policy enforcement, and evidence mechanisms where suitable.
- Support local-first routing and explicitly authorized cloud execution.
- Preserve existing lifecycle and verification gates regardless of selected route.
- Measure task quality, routing accuracy, latency, and resource use before active routing.
- Provide deterministic fallback behavior, rollback, and traceable decisions.

### Non-goals

- Build an inference runtime, model-serving scheduler, or general-purpose API gateway.
- Replace deterministic authorization with an LLM judgment or confidence score.
- Train a new foundation model or mandate embeddings, a vector database, or a new service.
- Introduce arbitrary agent delegation or bypass existing lifecycle transitions.
- Guarantee cost savings or task-quality improvements before empirical evaluation.
- Implement an OpenAI-compatible proxy in the initial release.

## 4. Users and use cases

| User | Need | Example |
|---|---|---|
| Developer | Appropriate execution capacity | Route a routine documentation request to an eligible SMALL model. |
| Engineering lead | Reliable handling of complex work | Route complex code analysis to an eligible MEDIUM model. |
| Security operator | Enforce data boundaries | Deny external processing of restricted repository context. |
| Platform operator | Control cost and capacity | Apply approved latency and budget limits without weakening policy. |
| Reviewer | Explain a routing outcome | Identify the policy version, signal source, selected route, and fallback reason. |

Examples are illustrative, not hardcoded intent-to-model mappings.

## 5. Architecture and trust boundaries

```mermaid
flowchart TD
    A[Request and trusted execution context] --> B[Preflight policy and data minimization]
    B -->|Denied| X[Block or require approval]
    B -->|Eligible| C[Semantic signal extraction]
    C --> D[Candidate route selection]
    D --> E[Deterministic eligibility and authorization]
    E -->|No eligible route| X
    E -->|Allowed| F[Existing SOP execution path]
    F --> G[Existing verification and lifecycle gates]
    B --> H[Redacted routing evidence]
    E --> H
    G --> H
```

Preflight determines what information may reach the classifier before any inference call. The classifier is itself a governed processing destination. Final authorization checks the actual destination, payload scope, permissions, and applicable lifecycle state before dispatch. Existing execution boundaries continue to enforce policy at the point of use; the routing result is not an authorization token.

### 5.1 Components

| Component | Responsibility |
|---|---|
| Request context | Carry request, trusted repository and lifecycle context, principal, and applicable policy. |
| Signal extractor | Produce typed advisory intent, complexity, capability requirements, and uncertainty. |
| Candidate selector | Rank configured eligible destinations; never expand permissions. |
| Policy gate | Enforce locality, provider allowlists, capabilities, approval, isolation, and lifecycle restrictions. |
| Dispatcher | Invoke existing provider or workflow interfaces using only authorized context. |
| Evidence recorder | Record redacted decisions and outcomes using existing audit conventions. |

Prefer an in-process Go implementation and existing abstractions if repository assessment confirms suitability. A separate service or external semantic router is optional future integration, not an initial dependency.

### 5.2 Relationship to orchestration

Semantic routing answers **where and how a request should be handled**. Multi-agent orchestration answers **how approved work is coordinated and executed**. Lifecycle and policy components determine **what is permitted**. The router must not create a second workflow engine, agent registry, or authorization system where an existing one can be reused.

## 6. Functional requirements

| ID | Requirement | Priority |
|---|---|---|
| SR-01 | Support disabled, shadow, and active modes; preserve existing behavior when disabled. | Must |
| SR-02 | Extract typed intent and complexity signals; support unknown values and explicit abstention. | Must |
| SR-03 | Filter candidate routes using trusted policy context before classification and recheck before dispatch. | Must |
| SR-04 | Support configured model tiers and provider capability/locality metadata without hardcoded model names. | Must |
| SR-05 | Reject malformed, unsupported, or untrusted classifier output; use only approved route identifiers. | Must |
| SR-06 | Apply deterministic fallback on timeout, unavailable provider, invalid output, or low confidence; deny or require approval if no safe route exists. | Must |
| SR-07 | In shadow mode, record recommendations without altering destination, workflow, permissions, or lifecycle state. | Must |
| SR-08 | Record route, reason codes, policy identity, classifier identity, uncertainty, fallback and outcome without raw prompts or secrets by default. | Must |
| SR-09 | Preserve existing verification, approval and tool isolation behavior; routing cannot advance lifecycle state. | Must |
| SR-10 | Allow operators to disable routing and restore the prior approved static route without code changes. | Must |
| SR-11 | Support approved budget, latency, and capacity constraints as secondary ranking factors. | Should |
| SR-12 | Route to registered agent roles, skills, or workflows through approved orchestration interfaces. | Later |
| SR-13 | Support optional delegation to an external inference router without losing end-to-end policy enforcement. | Later |

## 7. Proposed routing contract

Illustrative logical schema; adapt identifiers and serialization to repository conventions after assessment.

```json
{
  "schema_version": 1,
  "mode": "shadow",
  "signals": {
    "intent": "code_review",
    "complexity": "medium",
    "required_capabilities": ["code_analysis"],
    "confidence": null,
    "abstain": false
  },
  "constraints": {
    "allowed_localities": ["local"],
    "policy_ref": "example-policy-version"
  },
  "recommended_route": {
    "model_tier": "medium",
    "locality": "local"
  },
  "policy_verdict": "allow",
  "dispatch_performed_by_router": false,
  "reason_codes": ["COMPLEXITY_MEDIUM", "LOCAL_ONLY"]
}
```

`constraints` and `policy_verdict` originate from trusted policy code, not classifier output. Confidence is optional and must not be represented as a calibrated probability unless supported by evaluation. A shadow recommendation is not a dispatch authorization. Evidence must distinguish recommended, authorized, and actual execution routes.

## 8. Configuration and compatibility

Use existing configuration mechanisms. The initial design should need only a routing mode, a classifier reference, and a reference to approved route policy, subject to existing conventions. Default to disabled for the initial release. Preserve static routing and existing provider configuration. Keep secrets in the established secret-management mechanism. Validate configuration at startup; invalid active configuration must not silently enable unrestricted routing. Document configuration and migration in the relevant examples, including `.env.example` if applicable.

## 9. Security and reliability requirements

- Treat requests, repository content, classifier outputs, and external router responses as untrusted inputs. Prompt injection cannot grant capabilities or change policy.
- Enforce local-only processing for data whose policy forbids external transmission, including classification, retries, telemetry, caches, and fallbacks. Locality must reflect the actual configured destination, not merely a model name.
- Do not rely on semantic sensitivity classification to declassify data. Unknown sensitivity uses the restrictive applicable policy.
- Revalidate route eligibility at dispatch and on every fallback or retry. Reject unknown route IDs and unauthorized provider endpoints.
- Bound classifier latency, retries, request size, and resource consumption. Prevent recursive routing and unbounded escalation.
- Preserve isolation, tool allowlists, human approval, and lifecycle checks for every execution route.
- Avoid raw request or secret logging by default. Use existing redaction, retention, and access-control mechanisms.
- If required authorization or mandatory evidence cannot be established, apply the existing fail-closed policy. Do not create a weaker exception for routing.
- Shadow mode must not introduce unauthorized data transfers or material degradation of the existing execution path.

## 10. Evaluation and acceptance criteria

Establish a frozen, versioned corpus with separate development and held-out cases. Include routine requests, complex requests, ambiguous or out-of-distribution inputs, sensitive context, prompt injection, provider failures, and conflicting policy constraints. Include expected eligible route sets rather than assuming one correct model for every request. Use independent labeling and adjudication where practical. Keep evaluation data synthetic or approved for each tested destination.

Compare the existing static baseline with candidate classifiers (existing decision adapters, small local models, or simple deterministic rules where sufficient). Reuse `decision-ab` only if its current contract supports routing evaluation; otherwise extend it narrowly or use the existing evaluation framework. No classifier is preselected as the winner.

| ID | Measure | Proposed release gate |
|---|---|---|
| AC-01 | Existing behavior | Disabled-mode regression checks pass. |
| AC-02 | Shadow isolation | All tested requests retain the baseline execution destination and lifecycle behavior. |
| AC-03 | Policy violations | Zero observed unauthorized dispatches or data transfers in the approved security corpus; not a guarantee of zero production risk. |
| AC-04 | Routing quality | At least 90% of held-out routable cases select an expected eligible route (provisional). Report abstention and coverage separately; abstentions cannot inflate accuracy. |
| AC-05 | Task quality | No material regression versus static baseline under an operator-approved task-success margin. |
| AC-06 | Failure handling | All defined timeout, invalid-output, unavailable-provider, and no-eligible-route tests produce expected safe outcomes. |
| AC-07 | Evidence | All tested decisions contain required redacted evidence and distinguish actual versus proposed execution. |
| AC-08 | Performance | Report p50/p95 classification and end-to-end latency, token use, and cost or local compute consumption against baseline; agree budget before active rollout. |
| AC-09 | Rollback | Operator can disable active routing and restore the approved static route; test configuration reload or restart as applicable. |
| AC-10 | Governance | Existing SOP validation, review, CI and applicable acceptance gates pass; operator approves active rollout. |

Report sample sizes, confidence intervals where meaningful, per-class errors, fallback rates, under-routing, over-routing, and task-quality outcomes. Freeze thresholds and corpus before held-out testing. The 90% target is a proposed starting point, not a measured result or approved threshold. Numeric non-inferiority and latency budgets remain decisions before active routing.

## 11. Delivery plan

| Phase | Scope | Exit criteria |
|---|---|---|
| 0 — Discovery | Inspect current main, provider routing, decision adapters, policy gates, lifecycle, evidence, and orchestration PRD. | Gap assessment, reuse map, threat model, and approved implementation plan. |
| 1 — Contract | Add minimal typed routing contract, mode control, eligibility logic and tests. | Disabled-mode compatibility and security invariants verified. |
| 2 — Shadow | Evaluate advisory model-tier routing with frozen corpus and redacted evidence. | AC-01–08 evidence available; no execution behavior changes. |
| 3 — Active model routing | Enable bounded routing for approved destinations and contexts. | All applicable acceptance gates pass; operator approves rollout and rollback. |
| 4 — Agent/workflow routing | Integrate approved orchestration interfaces; apply same authorization contract. | Registered routes only; lifecycle and delegation boundaries verified. |
| 5 — Enterprise operations | Add policy versioning, metrics, capacity controls, and optional external routing integration where justified. | Operational and security acceptance criteria approved for each extension. |

Do not start later phases merely because earlier code exists. Each phase must satisfy its exit criteria. Routine implementation decisions within approved scope do not require separate operator approval; security-sensitive changes, scope changes, and lifecycle/governance decisions do.

## 12. Risks and dependencies

| Risk / dependency | Mitigation |
|---|---|
| Classifier misroutes complex work | Evaluate task outcomes, abstention and escalation; retain approved fallback. |
| Prompt injection influences routing | Strict typed output, allowlisted routes, independent policy checks. |
| Sensitive information leaves local boundary | Pre-classification policy, minimized payloads, destination verification, no unauthorized cloud fallback. |
| Routing overhead exceeds benefit | Benchmark against static and simple-rule baselines; disable when unjustified. |
| Existing decision adapters do not support required signals | Verify interfaces; use a narrow adapter or alternate classifier only if necessary. |
| Orchestration interfaces are incomplete | Defer agent/workflow routing; deliver model routing independently. |
| Route policy and execution policy drift | Reuse canonical authorization and recheck at point of dispatch. |
| Evidence leaks sensitive data | Redaction, minimization, access controls, retention and regression tests. |

## 13. Decisions requiring operator review

| ID | Proposed default / question |
|---|---|
| D1 | Approve model-tier routing as MVP; defer agent/workflow routing. |
| D2 | Approve disabled default and shadow-first progression. |
| D3 | Confirm which policy contexts and destinations are eligible for classification and dispatch; no new cloud authorization by default. |
| D4 | Approve frozen corpus, labeling process, routing quality threshold, task-success margin, and performance budgets before held-out evaluation. |
| D5 | Select classifier and fallback policy based on evidence; approve active rollout scope and rollback procedure. |

## 14. Definition of done

The initial product increment is complete when model-tier routing can run in shadow mode with auditable recommendations, preserved baseline behavior, tested policy boundaries, documented configuration, and reproducible evaluation evidence. Active routing is a separate milestone that requires all applicable gates and explicit operator approval. Agent/workflow routing is not required for MVP completion.

## 15. References and verification status

- User-provided semantic routing video: https://youtu.be/TmtNq5pELvk
- External architecture reference: https://github.com/vllm-project/semantic-router
- Repository: https://github.com/imhttran/agentic-sop
- Historical related work: multi-agent orchestration PRD, SMALL/MEDIUM provider configuration, decision adapters (CLEF/Nimble), and `decision-ab` evaluation skill.

This PRD is a proposal based on prior project discussion. Current repository state, exact interfaces, external reference details, and existing requirement overlap have not been independently verified for this draft. Phase 0 must resolve these uncertainties before implementation. No implementation, test, benchmark, or approval result is claimed.
