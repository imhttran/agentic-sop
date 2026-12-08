# MAOP-005 independent quality assessment procedure

Status: **proposal.** The worker's own summary is never the quality verdict.

## Procedure

1. The harness strips the arm label and presents each result (analysis text or
   implementation diff plus test output) to the assessor.
2. The assessor scores each result 0/1 against the workload's frozen acceptance
   rubric. For implementation workloads, the deterministic tests are the primary
   signal; the assessor confirms the diff matches the task and has no unrelated
   changes.
3. A second assessor (or a spot-check of at least 20% by a second reviewer) checks
   the scores. Disagreements are resolved by a third reviewer or by re-reading the
   rubric; the resolution is recorded.
4. Scores are entered into the worksheet before the arm labels are revealed.
5. The assessor records any result that is ambiguous, and the campaign record notes
   it rather than forcing a score.

## Blinding

- Arm labels are removed from the artifacts.
- Provider/model identity is not part of the quality score (it is recorded
  separately from `perf`/`runtrace`).
- The assessor must not inspect task status, attempt outcome, or the worker's
  self-report before scoring.

## Reporting

Report pass rate per arm per cache condition, the number of ambiguous results, and
the disagreement count. A quality regression is any arm whose pass rate is lower
than the control with a non-overlapping range or a predeclared threshold breach.
