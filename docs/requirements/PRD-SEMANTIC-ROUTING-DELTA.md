# PRD: Does the Model-Class Router Under-Route? A Baseline Check Before Any Semantic Signal

- **Status:** Draft, proposed replacement for [PRD-SEMANTIC-ROUTING.md](PRD-SEMANTIC-ROUTING.md); implementation unauthorized
- **Project:** [agentic-sop](https://github.com/imhttran/agentic-sop)
- **Canonical path:** `docs/requirements/PRD-SEMANTIC-ROUTING-DELTA.md`
- **Date:** 2026-12-07
- **Owner:** SOP project maintainers
- **Scope:** Stage 0 only: measure the existing router's baseline. No candidate classifier is run. No runtime change.
- **Review history:** Two EGM review rounds, 2026-12-07 ([first PRD](../plans/PRD-SEMANTIC-ROUTING-REVIEW/), [round 1](../plans/PRD-SEMANTIC-ROUTING-DELTA-REVIEW/consolidated_review_report.md), [round 2](../plans/PRD-SEMANTIC-ROUTING-DELTA-REVIEW/round-2/consolidated_review_report.md)). Round 2 recommended narrowing this PRD to Stage 0, and the operator chose that. This revision has not been reviewed again.

## 1. Problem and goals

**Problem.** SOP routes tasks to a model class with a deterministic router. A semantic signal (a classifier that reads the task text) could in principle catch tasks the router puts in too small a class. Nothing in the repository shows that the router under-routes often enough to justify building or evaluating one. Under-routing matters because a smaller model may fail on work it was not suited for. That costs retries and escalations, and on sensitive work it costs quality.

**Goal.** Measure the router's baseline under-routing and over-routing on a small labelled sample, and decide from that whether a second PRD (Stage 1) that tests a candidate signal is worth writing.

**Non-goals.**
- No candidate classifier is run, so no model call is made and no task text leaves the machine.
- No runtime mode, shadow mode, flag, or new field in `routing.json`.
- No spec amendment. The routing spec says "A model MUST NOT control routing", and this PRD does not change that.
- No agent, skill, or workflow routing. The multi-agent PRD is Draft with implementation unauthorized and defines no agent registry to route to (`PRD-MULTI-AGENT-ORCHESTRATION.md`, not yet on `main`).
- No cost-driven or latency-driven selection, no escalation changes, no external router.

**Terms.** A **class** is `small`, `medium` or `large`. **JEV** is SOP's optional analysis stage ([OPENJEV.md](../specs/OPENJEV.md)). It is off by default. The router reads typed evidence only from its two early checkpoints (task triage and pre-execution), and those are also off by default. A **candidate** is a classifier that Stage 1 would test. An **operator** is the person who owns the decisions in §8. The owner above is the maintainer group.

## 2. Current state

Each row comes from the document or file named beside it. Rows citing a document were not checked against running code. The `router.go` rows were read from the source and not run.

| Documented behavior | Source |
| --- | --- |
| Models are addressed by class: `small` (local `qwen3:4b`, with a cloud-hosted fallback), `medium` (cloud), `large` (cloud). | [MODEL-ROUTING.md](../specs/MODEL-ROUTING.md), "Model Classes" |
| The router is a pure, deterministic function from typed evidence to a class. It is off by default. `SOP_MODEL_ROUTING_ENABLED=true` enables it and takes precedence over `models.routing_enabled` in configuration. | MODEL-ROUTING.md, "Automatic Router" |
| Inputs are task structure (acceptance-criteria count, dependency count, file count) and typed JEV evidence (closed category, severity, status, bounded confidence, optional LOW/MEDIUM/HIGH complexity). | MODEL-ROUTING.md, "Inputs" |
| The router must not match strings or keywords in text, and a bare confidence must not select a class. | MODEL-ROUTING.md, "Inputs" and "Decision rules" |
| `medium` is the safe default. High-risk work cannot route below `large`. `small` needs affirmative evidence on every signal, and without JEV evidence the router cannot choose `small`. | MODEL-ROUTING.md, "Decision rules"; `internal/router/router.go` (`decideClass`, `qualifiesSmall`) |
| `Signals.Merge` takes the higher level of Risk, Complexity and Scope. It also ORs the `JEVAvailable` flag, so merging can turn a JEV-absent task into a JEV-present one and move it from `medium` toward `small`. It is monotonic for the level fields only. | `internal/router/router.go` (`Merge`, line 253) |
| A model must not control routing. | MODEL-ROUTING.md, "Boundary" |
| Escalation after a failed attempt and replanning are implemented and owned by RECOVERY.md. | MODEL-ROUTING.md, "Implemented Behavior" |
| Benchmark- or cost-driven routing is recorded as not implemented. (The README mentions routing "hardening"; this PRD takes the spec as the authority on what is implemented.) | MODEL-ROUTING.md, "Proposed / Future Behavior" |
| Task-complexity classification and model routing by JEV are listed as a not-implemented, disabled-by-default decision layer. A Stage 1 candidate is the same kind of idea, so Stage 1 must say whether it competes with or replaces that layer. | OPENJEV.md, §17 |
| Decision memory stays disabled "pending a valid held-out benefit evaluation". This PRD follows the same pattern: evidence before enablement. | [README.md](../../README.md) |

**What this means.**
- JEV is already a model-produced, typed signal about meaning that the router consumes, so a candidate would be a second signal of the same kind.
- Because the JEV checkpoints are off by default, a router run without JEV returns `medium` for any task not forced to `large` by risk, scope or complexity. Whether the JEV-absent case is common in practice is unknown and is one of the things Stage 0 measures.
- The spec's boundary ("JEV analyzes, SOP decides") is the working assumption for how a model-produced signal may feed the router. This PRD does not claim it has been shown to hold for a new signal. Stage 1 must show that a candidate is no more able to control routing than JEV is, and must define what "control" means for that test.

**Harness.** `skills/decision-ab/SKILL.md` and `cmd/deceleval-ab` score a frozen six-action decision corpus, not class routing. They exist, as do `internal/deceleval` and `internal/eval`. No labelled corpus with acceptable-class sets for class routing is known. Whether `internal/eval` or `internal/deceleval` can host a class scorer is deferred to Stage 1. `docs/reference/DECISION-MODEL-FINDINGS.md` covers decision classification and holds no class-routing results.

## 3. The Stage 1 adapter contract (proposed, fixed now so Stage 0 measures the right thing)

Stage 0 runs no candidate, but the question Stage 0 asks depends on what a candidate could change. This section fixes that contract so Stage 0 does not measure a gap that Stage 1 could not close. The operator confirms it in §8, item 2.

- A candidate would emit one typed value from a closed set, a complexity level (`LOW`, `MEDIUM`, `HIGH`).
- A fixed adapter would apply it as `adapted class = max(baseline class, mapped class)`, equivalent to setting `Complexity` only. It would never set `JEVAvailable`, `Risk`, `Sensitive` or `Scope`. `Risk=High` forces `large` through the risk floor and would let a model drive the safety floor, so it is excluded. `JEVAvailable` is excluded because setting it can lower a class.
- `Signals.Merge` is not needed for this and is not used, because of the `JEVAvailable` effect in §2.
- A candidate's reach is therefore small and two-valued. `HIGH` gives `large`. `MEDIUM` changes the class only when the baseline was `small`, and then gives `medium`. `LOW` and any abstention or invalid output change nothing. On JEV-absent tasks the baseline is already `medium`, so only `HIGH` can matter.
- This design cannot lower a class and so cannot deliver the main cost benefit (routing more work to `small`). Whether a candidate may instead supply the evidence `small` needs is a different question that needs a spec amendment if adopted. It is deferred to Stage 1 (§8, item 3).
- Stage 1 must include a replay check that the adapted class is at least the baseline class on every task.

## 4. Alternatives considered

| Option | Verdict | Reason |
| --- | --- | --- |
| Keep router-only routing, no further work | Baseline | It is retained if Stage 0 shows no gap. |
| Extend the existing router with more typed signals | Default if a gap is found | It keeps the spec's rule that routing consumes typed evidence only. A new signal would be produced as typed evidence, as JEV is, not as prose the router parses. |
| Stage 0: measure the baseline first (this PRD) | Chosen | It needs no model calls and no spec change, and its result sets the thresholds Stage 1 would need. |
| Offline evaluation of a semantic classifier now | Deferred to Stage 1 | Thresholds, corpus size and interval gates cannot be set sensibly before baseline rates are known. |
| Runtime shadow mode | Deferred | A shadow run never executes the recommended route, so it cannot measure outcome quality either. It also adds a model call near the routing path. |
| Adopt [vllm-project/semantic-router](https://github.com/vllm-project/semantic-router) | Rejected for now | It would add a separate router and a second routing authority beside SOP's. The earlier PRD cited it without naming what it would borrow. Reopen if Stage 1 names a specific idea worth taking. |

Embeddings or a vector database are not a separate alternative here: a candidate in Stage 1 may use them if the operator approves.

## 5. Stage 0 design

**Sample.** A small set of tasks, tens rather than hundreds, chosen by the operator from recorded SOP tasks. Each task carries the typed inputs the router already takes: the three task counts, and JEV evidence where it was recorded. Each task is marked **JEV-present** or **JEV-absent**, and **sensitive** or not, using the spec's categories (security, credential, destructive, approval-sensitive, medical, financial, personal data). The sample must include sensitive tasks. The existing router test cases carry typed signals but no task text and encode the router's own behavior, so they are not used as labelled data. If the operator wants them included, their tasks are relabelled blind like any other.

**Labels.** For each task a reviewer who has not seen the router's output writes an **acceptable set**: one class, or two adjacent classes. A second reviewer labels a sample of the tasks (§8, item 4). Inter-reviewer agreement means both reviewers' sets are identical. It is reported, and the operator records the minimum acceptable agreement and the rule for resolving disagreements before labelling starts (§7).

**Run.** The router runs on each task's typed inputs. It is deterministic and makes no model call, so a run is repeatable.

**Measures.** For each group (all tasks, JEV-present, JEV-absent, sensitive), report counts and rates of:
- **under-routing:** the router's class is below the acceptable set. This is the serious error, because a smaller model than the task needs can fail and force escalation;
- **over-routing:** the router's class is above it;
- **class-in-set:** the router's class is inside the set.

Over-routing on JEV-absent tasks is expected when the acceptable set holds no `medium`, and that is a finding about missing evidence, not a failure of the router. Under-routing on a JEV-absent task happens when the set is `{large}`.

**Calibration proxy (optional, §8 item 5).** If historical `routing.json` files and escalation records exist, report how often a routed class was later escalated. An escalation can come from a generation failure and does not by itself prove under-routing, so this is an escalation-rate proxy that helps set thresholds, not ground truth. Old runs may also predate the current rules.

**Reporting.** Each group states its count. Rates on small groups are reported with the counts beside them and an exact binomial interval, so the reader sees how little a group can show.

## 6. Data handling

Stage 0 makes no model calls, so no task text is sent to any model or service. The operator approves which tasks enter the sample before labelling, and the label reviewers read them. The reviewer flags sensitive tasks before the router runs. Results contain task identifiers, class labels and counts, not task text. The report records no text beyond what the operator approves.

## 7. Gate and recorded values

The operator sets every value below before labelling starts and records it in the table. If a value is blank when the first run is due, the run does not start.

| Item | Condition | Recorded value |
| --- | --- | --- |
| Minimum group size | Each reported group has at least this many tasks. A smaller group is reported as **inconclusive**, not as a pass or fail. | JEV-present ___; JEV-absent ___; sensitive ___ |
| Label agreement | Inter-reviewer agreement is at least this rate. | ___ |
| Disagreement rule | How a disagreement between reviewers is resolved. | ___ |
| Entry gate `X` | A percentage of tasks. If the router's under-routing rate on the whole sample is at least `X`, a Stage 1 PRD is written. | `X` = ___ |

The Entry gate uses the point estimate, because it only decides whether to write another document. It does not use the interval. The heavier gates (interval bounds, over-routing limits, abstention limits, per-task adapted-class check) belong to Stage 1.

**Gate outcomes.**
- **Under-routing at or above `X`:** write the Stage 1 PRD.
- **Under-routing below `X`:** close with "no change". The existing router stays as is.
- **A group below its minimum size:** that group is inconclusive. An inconclusive sensitive group does not by itself stop Stage 1, but Stage 1 must plan for how to measure sensitive tasks.
- **Baseline over-routing:** reported as its own finding. A high rate on JEV-absent tasks points to missing typed evidence, which is the "extend the existing router" branch in §4. It does not open Stage 1.
- **Baseline under-routing on sensitive tasks:** reported as its own finding. A sensitive task without JEV evidence returns `medium` unless risk is high, which may already fall short of the spec's rule that sensitive work routes to `large`. This is a finding about the router, whatever the Entry gate says.

## 8. Decisions for the operator

1. **Narrow to Stage 0.** Decided 2026-12-07. This PRD covers Stage 0 only.
2. **Confirm the adapter contract in §3:** complexity only, raise-only, never `JEVAvailable` or `Risk`. Needed so Stage 1 inherits a contract that cannot lower a class.
3. **Raise-only versus candidate-supplied `small` evidence:** deferred to Stage 1. Raise-only cannot reduce cost. Say now if you want Stage 1 to cover the other option.
4. **Sample and labels:** approve which tasks enter the sample, name the two label reviewers, and set the second-reviewer sample size.
5. **Optional calibration proxy:** mine historical `routing.json` and escalation records (§5)? Not part of the design unless chosen.
6. **Record the values in §7.**

## 9. Inputs recorded for a Stage 1 PRD

These were raised in review and are deferred. Stage 1 inherits them and writes each once, against measured baseline rates.

- Candidates: at most two, named before any run. One should be an extended typed rubric for the existing JEV call, because that adds no extra model call. Whether the stronger candidate (an upper bound, non-sensitive tasks only) is added before a negative result closes the work, and whether it counts toward the two, is decided there.
- The JEV-backfilled comparator, which tests whether a candidate beats JEV plus structure and not only a router without JEV. It is required for the JEV-absent group. It needs one extra model pass, cached with the saved candidate outputs.
- Saved candidate outputs keyed by corpus, candidate and configuration, with the adapter and router replayed over them.
- An exploratory, non-gating arm where a candidate supplies the evidence `small` needs (§3).
- Held-out split, interval method and confidence level, and how many looks the held-out set gets. A fresh split for any added candidate.
- Run-to-run variance: which run is scored, how many repeats, and what variance blocks reporting.
- Privacy: the backfill runs JEV on its own configured model, outside the class table. A local `small` primary can also switch to a cloud-hosted fallback at execution time, so Stage 1 must record and check the executed target for sensitive tasks, or disable the fallback.
- Gate thresholds and units, an over-routing limit (`W`), an abstention limit, and how an abstention enters each rate. Abstention means the adapter changes nothing, so the adapted class equals the baseline class.
- Whether the candidate competes with the not-implemented JEV decision layer in OPENJEV.md §17.
- A budget for labelling effort and model runs (candidates times repeats, plus backfill).

## 10. Risks

| Risk | Mitigation |
| --- | --- |
| A small sample gives noisy rates. | Counts and exact intervals are reported. A group below its minimum is inconclusive. The Entry gate only decides whether to write another document. |
| Labels are biased, or reflect the router's own behavior. | Reviewers are blind to router output. A second reviewer labels a sample, and an agreement floor and a disagreement rule are fixed beforehand. |
| The sample is not representative of production tasks. | The operator chooses tasks across groups and states how. Stage 0 reports the groups separately so a skew is visible. |
| The raise-only adapter cannot show a cost gain. | §3 states it. §8 item 3 asks whether Stage 1 should also cover the other option. |
| A JEV-absent baseline hides what the router could do with evidence. | Groups are reported separately. Stage 1 adds the backfilled comparator (§9). |
| The result is "no gap" because under-routing is rare in the sample. | That closes the work cheaply, which is the intended outcome of Stage 0. |

## 11. Definition of done

A recorded sample version, the recorded values in §7, the baseline results by group, and a recorded outcome under §7. No production code changes. Here "production" means code reachable from `sop run`. Any scoring script is kept in the review folder or a test directory and is not part of the shipped tool. The owner sets the date at the first-run gate, once the values in §7 are recorded.
