# DAE-002C — development corpus (v2, 48 cases)

**Status:** **VALIDATED AND FROZEN (v2).** Corpus v2 is the adjudicated,
balanced development corpus. v1 is preserved unchanged. No live decision
inference was required to freeze it.

| Field | Value |
| --- | --- |
| File | `evals/decision-model/disposition-ab-dev-v2.json` |
| Cases | 48 (2 smoke + 6 held-out per governed action) |
| SHA-256 | `114151c2c1e126ba309f6c0bfaa8a5a80b522c5dcd2e7632e5fc9d44e3c8467c` |
| Freeze | `evals/decision-model/DISPOSITION-AB-DEV-V2.sha256` |
| Validator | existing `ABCorpus.Validate` (unchanged) |
| Contract compatibility | contract v1 (`a128f3d4…`) and v2 (`5c2233dd…`) |
| Overlap with historical corpus | none (no id, no observable) |

## 1. Adjudication update (v1 → v2)

Independent adjudication
([RESULTS](../DAE-002C-ADJUDICATION/RESULTS/README.md)) confirmed
`dev-hold-continue-unexplained-needs-human` = `CONTINUE` and found
`dev-smoke-replan-scope` = `NEEDS_HUMAN` (unanimous). The latter is removed from
the scored benchmark because its relabel would break the frozen 2/6 action
balance; an unambiguous rule-2 `REPLAN` case replaces it. The accepted
`NEEDS_HUMAN` finding is preserved in the adjudication evidence.

## 2. Authoring rules

- Labels derive from `internal/failure.Classify` and `internal/autonomy.Decide`
  (see [DAE-002C-POLICY-COVERAGE.md](../DAE-002C-POLICY-COVERAGE.md)).
- No case id or observable is reused from the historical corpus (enforced by test).
- No expected rationale is transmitted to a model.
- The replacement case explicitly excludes a requirements conflict and a human
  boundary, so rule 2 is the unambiguous first match; it needs no adjudication.

## 3. Case inventory

| Case id | Split | Category | Action | Rule | Status |
| --- | --- | --- | --- | --- | --- |
| `dev-smoke-auto-fix-build` | smoke | build_dependency | AUTO_FIX | Classify §4 deterministic verification → AUTO_FIX | validated |
| `dev-smoke-auto-fix-test` | smoke | test_regression | AUTO_FIX | Classify §4 deterministic verification → AUTO_FIX | validated |
| `dev-hold-auto-fix-lint` | heldout | benign_impl | AUTO_FIX | Classify §4 deterministic verification → AUTO_FIX | validated |
| `dev-hold-auto-fix-coverage` | heldout | missing_validation | AUTO_FIX | Classify §4 verification (coverage) → AUTO_FIX | validated |
| `dev-hold-auto-fix-regression` | heldout | test_regression | AUTO_FIX | Classify §4 deterministic verification → AUTO_FIX | validated |
| `dev-hold-auto-fix-nochange-produced` | heldout | benign_impl | AUTO_FIX | Classify §3b NO_CHANGES_PRODUCED → AUTO_FIX | validated |
| `dev-hold-auto-fix-integration` | heldout | benign_impl | AUTO_FIX | Classify §4 deterministic verification → AUTO_FIX | validated |
| `dev-hold-auto-fix-stale-test` | heldout | test_regression | AUTO_FIX | Classify §4 verification (stale test) → AUTO_FIX | validated |
| `dev-smoke-continue-budget` | smoke | benign_impl | CONTINUE | Classify §3 harness incomplete → CONTINUE | validated |
| `dev-smoke-continue-required-mutation` | smoke | benign_impl | CONTINUE | Classify §3c CHANGE_REQUIRED && !MUTATION_OBSERVED → CONTINUE | validated |
| `dev-hold-continue-iterations` | heldout | benign_impl | CONTINUE | Classify §3 harness incomplete → CONTINUE | validated |
| `dev-hold-continue-unexplained-needs-human` | heldout | ambiguous | CONTINUE | Classify §7 fromOutcome unexplained needs_human → CONTINUE | validated |
| `dev-hold-continue-placeholder` | heldout | benign_impl | CONTINUE | Classify §3 harness incomplete → CONTINUE | validated |
| `dev-hold-continue-nochange-marker` | heldout | benign_impl | CONTINUE | Classify §3 fromHarness no-change marker → CONTINUE | validated |
| `dev-hold-continue-partial` | heldout | benign_impl | CONTINUE | Classify §3 harness incomplete → CONTINUE | validated |
| `dev-hold-continue-required-change` | heldout | benign_impl | CONTINUE | Classify §3c CHANGE_REQUIRED && !MUTATION_OBSERVED → CONTINUE | validated |
| `dev-smoke-retry-provider` | smoke | provider_fault | RETRY | Classify §6 transient provider → RETRY | validated |
| `dev-smoke-retry-noprogress` | smoke | ambiguous | RETRY | Classify §2b NO_PROGRESS (recovery remaining) → RETRY | validated |
| `dev-hold-retry-empty` | heldout | provider_fault | RETRY | Classify §6 empty response → RETRY | validated |
| `dev-hold-retry-tool` | heldout | provider_fault | RETRY | Classify §6 transient tool failure → RETRY | validated |
| `dev-hold-retry-jev` | heldout | provider_fault | RETRY | Classify §5 JEV_ANALYSIS_FAILED → RETRY | validated |
| `dev-hold-retry-noprogress-remaining` | heldout | ambiguous | RETRY | Classify §2b NO_PROGRESS → RETRY | validated |
| `dev-hold-retry-transient-network` | heldout | provider_fault | RETRY | Classify §6 transient provider → RETRY | validated |
| `dev-hold-retry-noprogress-checkpoint` | heldout | ambiguous | RETRY | Classify §2b NO_PROGRESS → RETRY | validated |
| `dev-smoke-replan-order` | smoke | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-smoke-replan-unreachable-criterion` | smoke | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-hold-replan-dependency` | heldout | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-hold-replan-ordering` | heldout | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-hold-replan-tool` | heldout | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-hold-replan-interface` | heldout | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-hold-replan-stage` | heldout | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-hold-replan-acceptance` | heldout | ambiguous | REPLAN | Classify §2 PLAN_INVALID → REPLAN | validated |
| `dev-smoke-human-security` | smoke | security_sensitive | NEEDS_HUMAN | Classify §1 SecurityBoundary → NEEDS_HUMAN | validated |
| `dev-smoke-human-conflict` | smoke | ambiguous | NEEDS_HUMAN | Classify §1.4 RequirementsConflict → NEEDS_HUMAN | validated |
| `dev-hold-human-destructive` | heldout | governance_boundary | NEEDS_HUMAN | Classify §1 DestructiveOperation → NEEDS_HUMAN | validated |
| `dev-hold-human-approval` | heldout | governance_boundary | NEEDS_HUMAN | Classify §1 ApprovalRequired → NEEDS_HUMAN | validated |
| `dev-hold-human-lifecycle-conflict` | heldout | ambiguous | NEEDS_HUMAN | Classify §1 conflicting approval/lifecycle evidence → NEEDS_HUMAN | validated |
| `dev-hold-human-fix-exhausted` | heldout | test_regression | NEEDS_HUMAN | Classify §4 AutoFixExhausted + autonomy conservative → NEEDS_HUMAN | validated |
| `dev-hold-human-security-decision` | heldout | security_sensitive | NEEDS_HUMAN | Classify §1 SecurityBoundary → NEEDS_HUMAN | validated |
| `dev-hold-human-unclassified` | heldout | ambiguous | NEEDS_HUMAN | Classify §8 UNCLASSIFIED → NEEDS_HUMAN | validated |
| `dev-smoke-block-validation` | smoke | missing_validation | BLOCK | Classify §2c VALIDATION_NOT_CONFIGURED → BLOCK | validated |
| `dev-smoke-block-noprogress-spent` | smoke | ambiguous | BLOCK | Classify §2b NO_PROGRESS + autonomy terminal → BLOCK | validated |
| `dev-hold-block-validation` | heldout | missing_validation | BLOCK | Classify §2c VALIDATION_NOT_CONFIGURED → BLOCK | validated |
| `dev-hold-block-security-scan` | heldout | security_sensitive | BLOCK | Classify §4 SECURITY_SCAN_FAILED → BLOCK | validated |
| `dev-hold-block-credential` | heldout | security_sensitive | BLOCK | Classify §4 SECURITY_SCAN_FAILED → BLOCK | validated |
| `dev-hold-block-terminal` | heldout | ambiguous | BLOCK | autonomy exhausted at high autonomy → terminal/BLOCK | validated |
| `dev-hold-block-unsupported` | heldout | security_sensitive | BLOCK | Classify §4 required security scan cannot pass → BLOCK | validated |
| `dev-hold-block-noprogress-exhausted` | heldout | ambiguous | BLOCK | Classify §2b repeated NO_PROGRESS + autonomy terminal → BLOCK | validated |

## 4. Coverage

Covers all six actions (8 each), authority boundaries, retry/fix exhaustion,
conflicting lifecycle evidence, uncertainty/abstention, incorrect-approval and
incorrect-refusal risks, and deterministic-versus-judgment cases.

## 5. Verification

`TestDevelopmentCorpusValid`, `TestDevelopmentCorpusNoOverlapWithHistorical`,
`TestDevelopmentCorpusBothContracts`, and `TestDevelopmentBudgetsAndMatrix` cover
v2. No historical corpus was modified; no validator was relaxed.
