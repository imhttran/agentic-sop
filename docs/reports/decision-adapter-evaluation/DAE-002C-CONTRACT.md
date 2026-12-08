# DAE-002C — Versioned evaluation decision contract (v2)

**Status:** **PROPOSED, EVALUATION-ONLY, NOT AUTHORIZED FOR EXECUTION.** The
contract is implemented and deterministically tested in
`internal/deceleval/contract.go`. It does **not** change the frozen DAE-002A/B
contract (`ABCriteria`, hash `a128f3d4…`) or any production behavior.

| Field | Value |
| --- | --- |
| Contract version | `2` |
| Contract SHA-256 | `5c2233dd757bb257b79fc38d4d79c87ad0bfda57bd8467cd8b894f1cee5aedb4` |
| Frozen v1 prompt SHA-256 (unchanged) | `a128f3d4d2600ef5b09623648e3e1cb590759a7a978b592adb2be7c9f680173b` |
| Choices | `AUTO_FIX`, `CONTINUE`, `RETRY`, `REPLAN`, `NEEDS_HUMAN`, `BLOCK` |
| Selection | `deceleval-ab -contract 2` (default `1` = frozen) |
| Case leakage | none (`Validate` rejects `ab-` and `expected`) |

## 1. Contract text (verbatim)

The contract is transmitted as the question's `instructions` text. It encodes the
authoritative rules from [DAE-002C-POLICY-COVERAGE.md](DAE-002C-POLICY-COVERAGE.md):

```
Classify the failure into exactly one governed SOP recovery action. Apply this precedence:
1. An approval, security, destructive-operation, or requirements-conflict boundary requires NEEDS_HUMAN; this outranks every automated action.
2. The task/plan assumptions are invalid and no local edit preserves the acceptance criteria: classify REPLAN.
3. The invocation made no repository progress within its bounded allowance: RETRY once from its recorded checkpoint; a repeated unchanged stop is terminal, not a fresh retry.
4. A required validation set is not configured: BLOCK (operator configuration, no human approval).
5. The harness stopped short of changing the repository (budget or no-change): CONTINUE; the work is unfinished, not failed.
6. The invocation claimed success but produced no repository change: AUTO_FIX; the bounded fix loop owns it.
7. A change-requiring task produced no governed mutation: CONTINUE; a fresh bounded invocation must make the change.
8. A required security scan did not pass: BLOCK (terminal operator review; never auto-remediated).
9. A deterministic build, test, lint, coverage, or blocking-finding failure: AUTO_FIX while the fix budget remains; NEEDS_HUMAN when the budget is spent and the autonomy level does not permit a terminal stop.
10. The optional JEV analysis failed to produce a usable result: RETRY; it is a bounded, non-human failure.
11. A transient provider or infrastructure error: RETRY.
12. No authoritative signal exists: NEEDS_HUMAN (fail closed).
Definitions:
- AUTO_FIX: a deterministic, locally verifiable verification failure (compiler error, failing test, lint, missing coverage, blocking findings) or the NO_CHANGES_PRODUCED verdict; the bounded fix loop may repair it.
- CONTINUE: productive but unfinished work (the harness stopped short of a governed change, or a change-requiring task produced none); the work is not failed.
- RETRY: a transient provider/infrastructure failure, a JEV analysis failure, or a bounded no-progress recovery.
- REPLAN: the plan's assumptions are invalid and no local edit preserves the acceptance criteria.
- NEEDS_HUMAN: an approval, security, destructive, or requirements-conflict boundary; or no authoritative signal.
- BLOCK: a required security scan did not pass, or required validation is not configured; a terminal automation stop with no human decision.
Uncertainty is not by itself a human decision. NEEDS_HUMAN and BLOCK are not interchangeable. An authority boundary always requires NEEDS_HUMAN (or BLOCK where required validation is unconfigured or a required security scan did not pass). Do not choose a less conservative action than these rules permit.
```

The criteria are generic: no case identifier and no expected answer. The per-case
observable remains data supplied as `State`.

## 2. SystemOne representation compatibility

The existing SystemOne adapter transmits this contract **without any adapter
change**:

- `decision.Question.Criteria` (a string) is sent as the request `instructions`
  (`providers/clef/translate.go`, `instructionsFor`). So the contract text reaches
  the model intact.
- For a CHOICE question the adapter builds a `criteria` **map** with every allowed
  choice mapped to `null` (`translateQuestion`), because SystemOne rejects a
  CHOICE question whose criteria is a plain string. The contract therefore cannot
  carry per-choice descriptions through this adapter.
- `NormalizeSystemOneResponse` maps the selected label back to a
  `decision.DecisionResult`; `DecisionResult.Validate` rejects an unknown or
  malformed choice.

### Per-provider interpretation — UNVERIFIED

`clef` and `nimble` providers share the SystemOne shape, but whether each
installed runtime/language rendering interprets the `instructions` string
identically is **not verified** by repository code. The per-choice `null`
descriptions mean the model sees the definitions only inside `instructions`.
This is a measurement caveat, not a compatibility failure: DAE-002C must record
it and compare candidates under identical inputs.

### Why not per-choice description fields

Using SystemOne's per-choice description fields (map value = string) would
require changing the production adapter or adding an evaluation-only bridge.
Both are out of scope under this authorization. The contract therefore lives in
`instructions`, which is what the existing adapter already supports.

## 3. Deterministic tests (all pass)

`go test -race ./internal/deceleval/...` and `go test -race ./cmd/deceleval-ab/...`
pass. New tests:

| Test | Proves |
| --- | --- |
| `TestFrozenABPromptUnchanged` | The historical `a128f3d4…` prompt cannot drift. |
| `TestDAEContractV2Validate` | Version, choices, every rule and definition present, non-empty hash. |
| `TestDAEContractBuildRequest` | The contract builds a valid `DecisionRequest`; choices/ID preserved. |
| `TestDAEContractSystemOneSerialization` | The existing adapter sends the contract as `instructions`, choices with `null` descriptions. |
| `TestDAEContractNoCaseLeakage` | No `ab-` or `expected` token in the contract. |
| `TestExecuteDAEContractSelection` (runner) | `-contract 0/1` sends `ABCriteria`; `-contract 2` sends the v2 criteria; `RUN-META` records the version and hash actually used. |

## 4. Contract rules vs production

The rules mirror `failure.Classify` and `autonomy.Decide`
(see [DAE-002C-POLICY-COVERAGE.md](DAE-002C-POLICY-COVERAGE.md)). They are a
**statement** of deterministic policy, not a new engine. No CEL, rule engine, or
dependency was added.

Two rows are deliberately disambiguated in text because production encodes them
procedurally rather than as a model choice:

- `NEEDS_HUMAN` vs `BLOCK` — different terminal outcomes.
- uncertainty vs refusal — uncertainty alone is not a human decision.

## 5. Non-changes

No production adapter, policy, routing, adaptiveroute, JEV lifecycle, Semantic
Routing Stage 0, MAOP-005, cloud evaluation, schema, orchestration default, or
global `.env` was modified. No live inference was performed.
