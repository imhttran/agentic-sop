# Goldfish Review Report (Stage 5, Initial Zoom Out), Round 2

**Target:** `/Users/imhttran/agentic-workspace/agentic-sop/docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md` (`1-125`), the revision that applied the round-1 findings.
**Context given:** `README.md`, `docs/architecture/OVERVIEW.md`, `model-routing.md`, `multi-agent-orchestration.md`, `PRD-MULTI-AGENT-ORCHESTRATION.md`, `docs/specs/MODEL-ROUTING.md`, `docs/specs/OPENJEV.md`, `docs/reference/DECISION-MODEL-FINDINGS.md`, and the longer `PRD-SEMANTIC-ROUTING.md`. Round-1 reports were withheld.

## Reviewer status

| Reviewer | Status | Result |
| --- | --- | --- |
| `egm-zoom-out` | completed | No blockers, 3 major, 5 nits. Passes context sufficiency. |
| `egm-inventive-catalyst` | completed | No blockers, 5 major, 1 nit. It did not read `router.go`. |

## Claims verified by `egm-zoom-out`

It read `internal/router/router.go` in full. `Signals.Merge` takes the higher Risk, Complexity and Scope, ORs the flags and takes the max of counts and confidence, so it never lowers a signal. `Decide` follows the spec's precedence. Merge is already used in `internal/cli/routing.go:110` and `prompt.go:639`. Every row of §2 that cites `MODEL-ROUTING.md` matched the spec. The README quote is accurate (`README.md:229`). `skills/decision-ab/SKILL.md`, `cmd/deceleval-ab`, `internal/deceleval/abrun.go` and `internal/eval` exist. `DECISION-MODEL-FINDINGS.md` covers decision classification and holds no class-routing results. The review links resolve.

**Not verified:** whether JEV evidence is recorded for historical tasks, whether `routing.json` history exists to mine, and the "no agent registry" wording.

## Findings

### R1. The Entry gate can open on a gap the experiment cannot close - Major
* **Lens:** zoom-out 2; catalyst 1
* **Scope:** lines 44, 68, 91
* **Issue:** Entry passes if the baseline's under-routing **or over-routing** is at least `X`. A raise-only adapter can never lower over-routing, and on JEV-absent tasks the baseline over-routes by construction. On those tasks the baseline already returns `medium` and `small` is unreachable, so a candidate can change the outcome only by emitting `HIGH` (giving `large`). The adapter is close to a single bit on half the corpus.
* **Recommendation:** Make Entry depend on under-routing only, per group. Report baseline over-routing as its own finding. It points to a JEV-coverage gap, which is the "extend typed signals" branch in §4. State plainly how little the adapter can do on JEV-absent tasks. Consider reporting only the "candidate emits HIGH" effect for that group. A cost-only problem then needs a separate decision path.

### R2. The Safety gate cannot fail, and abstention scoring contradicts the adapter - Major
* **Lens:** zoom-out 1; catalyst 3
* **Scope:** lines 44, 68, 73, 93-94, 98
* **Issue:** With raise-only, a candidate cannot add under-routing, so "no sensitive under-routing the baseline lacks" passes by construction and gives false assurance. The real sensitive-task risks are data locality (§6) and cost. Separately, line 73 scores an abstention as a disagreement, but under the adapter an abstention means no merge, so the class equals the baseline's.
* **Recommendation:** Keep baseline sensitive under-routing as a reported finding. Replace the gate with checks that can fail: verify the adapter cannot lower a class (a property test over the saved outputs), and verify the sensitive group ran only on candidates with a recorded local locality. Score an abstention as "baseline class", not as a disagreement. Expect the sensitive group to read "inconclusive" often because of its size.

### R3. The design is heavy before the premise is measured - Major
* **Lens:** zoom-out 3; catalyst 4
* **Scope:** lines 66-79, 87, 111
* **Issue:** The PRD asks for a labelled corpus, two reviewers, a held-out split, interval gates, repeated runs, a backfilled comparator, six gates and six decisions before showing the router under-routes at all. The operator also must fix `X`, `Y`, `W`, `Z` and the group minimums before any run, when the baseline rates that would inform them come only from running. Decision 8.5, mining historical `routing.json` and escalation records, is the cheapest entry check and is optional. Prior evidence in `DECISION-MODEL-FINDINGS.md` (small tuning and held-out splits, no useful gains) suggests a hand-labelled corpus is small and "inconclusive" is likely.
* **Recommendation:** Make the historical mining step 0, and add a baseline-only stage that costs no model calls (the router is deterministic) on the tuning split to calibrate `X` and the minimum sizes before labelling. Gate the expensive parts (labelling, second reviewer, repeat runs) behind it. Mining sees only under-routing and old runs may predate current rules, so treat it as a calibration aid, not ground truth, and never let the baseline-only stage touch the held-out split. If it shows no under-routing, the Entry gate closes the work for almost nothing.

### R4. The backfilled JEV comparator is the real baseline for the question - Major
* **Lens:** zoom-out 3; catalyst 6
* **Scope:** lines 36, 68
* **Issue:** The backfill comparator is the only measure of whether a candidate adds information beyond JEV plus structure, which is the PRD's own question. It is optional because it costs model runs. The spec's LOW/MEDIUM/HIGH complexity rating is already a model-produced semantic signal, so "JEV on versus off" may be most of the answer. Without the comparator, a candidate on JEV-absent tasks mostly shows that any evidence beats none.
* **Recommendation:** Make the backfill the required comparator for the Quality gate on the JEV-absent group. Run it once and cache the typed JEV evidence with the saved candidate outputs. Cost: one extra model pass and the §6 approval.

### R5. A second model call is assumed; the cheapest candidate is an extended JEV rubric - Major
* **Lens:** catalyst 5
* **Scope:** lines 58, 62, 70
* **Issue:** The PRD assumes a separate classifier and a separate call. JEV is already a model call over the task that emits a typed complexity rating, and the "extend typed signals" default points the same way.
* **Recommendation:** Make a JEV variant with an extended typed rubric one of the two named candidates. It adds no extra call and reaches the router through the existing path. Design it together with the backfill comparator. Changing the JEV prompt or schema would need an `OPENJEV.md` amendment, which belongs to the §9 follow-on.

### R6. The raise-only decision is made before the data, though an exploratory arm costs nothing - Major
* **Lens:** catalyst 2
* **Scope:** lines 44, 70, 107
* **Issue:** The PRD accepts that the experiment cannot show a gain in `small` routing, the main cost benefit, and decides this up front, yet line 70 says adapter variants cost no model calls.
* **Recommendation:** Keep raise-only as the single gating adapter. Also replay a "may supply `small` evidence" adapter over the same saved outputs as a non-gating, labelled exploratory arm. That makes decision 8.1 an informed choice. Fix the variant list before the held-out run and give the exploratory arm no gate, to limit picking a winner by chance. This edges toward a model supplying evidence for `small`, which needs a spec amendment only if adopted, and §9 already defers that.

### Nits

* **N1 (line 66).** The existing router tests carry typed `Signals` and no task text, so a candidate has nothing to read. Say text must come from approved recorded tasks with typed inputs derived or recorded alongside.
* **N2 (lines 100-103).** Open checks 1 and 3 can be closed now. `DECISION-MODEL-FINDINGS.md` holds no class-routing results. Narrow check 1 to "`internal/eval` or `internal/deceleval`" and state a preference for reuse.
* **N3 (line 62).** "Not committed" on embeddings is noise. Delete the row or fold it into the candidates paragraph.
* **N4 (line 125).** "The operator sets the date once the values are recorded" is circular. Say the owner sets it at the first-run gate. Give the minimum sizes a unit.
* **N5 (line 33 against README.md:227-229).** The PRD says benchmark-driven routing is "not implemented" while the README mentions "recent benchmark-driven routing hardening". They probably mean different things. Add a clause so a fresh reader does not see a contradiction.

## What passes

Reuse of the existing router and `Signals.Merge`, no production change, shadow mode deferred, the external router rejected, explicit stop conditions, and §2 accuracy against the repo. The reviewers found no false compromise in saving candidate outputs and replaying the adapter and router, or in splitting every measure by JEV-present and JEV-absent.
