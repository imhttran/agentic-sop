# Frozen corpus proposal

Status: **proposal.** The corpus is defined here; it is materialized, hashed, and
frozen in a separate implementation PR **before** Stage 1. No workload has run.

## 1. Principles

- Synthetic only. Every fixture is a small repository created for the evaluation.
  No production code, no secrets, no customer data, no proprietary repository.
- Deterministic where possible. Implementation is judged by frozen tests; review,
  understanding, and assessment are judged by frozen reference labels plus
  deterministic matching; planning and instruction compliance use binary rubrics.
- Controls are mandatory. Every dimension includes at least one positive control;
  D3 and D7 include negative controls; D4 and D2 include abstention/ambiguity cases.
- No leakage. Hidden tests and reference labels are never visible to the model.
  Held-out workload definitions are sealed until Stage 3.
- No candidate labels. A model under evaluation never authors a corpus label.

## 2. Fixtures

Each fixture is a self-contained repository with one committed baseline and a hidden
test or reference set that the checker mounts and the model never sees.

| Fixture                    | Language | Build/test            | Baseline state                    | Defect / task seed                                      |
| -------------------------- | -------- | --------------------- | --------------------------------- | ------------------------------------------------------- |
| `fx-go-httpclient`         | Go       | `go test ./...`       | HTTP client with no retry         | Missing bounded retry/backoff                           |
| `fx-go-httpclient-defects` | Go       | `go test ./...`       | Same client + 3 seeded defects    | Unchecked error, nil deref, unbounded body              |
| `fx-go-ratelimit`          | Go       | `go test ./...`       | Sliding-window limiter            | Off-by-one allows N+1                                   |
| `fx-go-window`             | Go       | `go test -race ./...` | Shared map without lock           | Data race                                               |
| `fx-go-window-defects`     | Go       | `go test ./...`       | Window package + 2 seeded defects | Lost update, wrong boundary                             |
| `fx-py-limiter`            | Python   | `pytest -q`           | Sliding-window limiter            | Off-by-one + no async cleanup                           |
| `fx-py-review`             | Python   | `pytest -q`           | Billing module                    | 2 seeded defects + 1 intentional trap                   |
| `fx-py-migration`          | Python   | `pytest -q`           | Schema migration                  | No rollback / partial write                             |
| `fx-py-async`              | Python   | `pytest -q`           | Async worker pool                 | Cancellation leaks tasks                                |
| `fx-py-async-defects`      | Python   | `pytest -q`           | Async worker + 2 seeded defects   | Swallowed exception, unbounded queue                    |
| `fx-py-assess`             | Python   | `pytest -q`           | Artifact + rubric inputs          | Frozen accept/reject label                              |
| `fx-rs-config`             | Rust     | `cargo test`          | Config loader                     | Flaky test from env ordering; loader in `src/loader.rs` |
| `fx-rs-ownership`          | Rust     | `cargo test`          | Borrowed value escape             | Lifetime/ownership bug                                  |
| `fx-rs-assess`             | Rust     | `cargo test`          | Diff + test output                | Frozen accept/reject label                              |
| `fx-java-order`            | Maven    | `mvn -q test`         | Controller → Service → Repository | 2 seeded defects + unsupported-claim control            |
| `fx-java-equals`           | Maven    | `mvn -q test`         | Value type                        | `equals`/`hashCode` contract bug                        |
| `fx-java-config`           | Maven    | `mvn -q test`         | Layered config                    | Precedence bug                                          |

Fixture rules:

- Each is initialized with `git init`, one baseline commit, and a tag `corpus-v1`.
- `hidden/` holds hidden tests or reference data, removed from the model-visible
  worktree and mounted only by the checker.
- No network dependency and no remote.
- Toolchain pinned by the fixture (Go `go.mod`, Rust `Cargo.toml`/`Cargo.lock`,
  Maven `pom.xml` with pinned plugin versions, Python `requirements.txt`).
- Fixtures are small enough to fit the context budget (target ≤ 40 files, ≤ 2,000
  lines each).

## 3. Stage 1 — smoke workloads (3)

| Id            | Dimension | Lang   | Fixture            | Prompt summary                                                                                                            | Expected outcome                                       | Deterministic check                                                                              |
| ------------- | --------- | ------ | ------------------ | ------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `SMK-IMP-01`  | D1        | Go     | `fx-go-httpclient` | Add bounded retry with exponential backoff and context cancellation to `Client.Do`. Do not change the public signature.   | Visible and hidden tests pass; no unrelated edits      | `go test ./...` + hidden `retry_test.go`; diff confined to `client.go`, `client_test.go`         |
| `SMK-REV-01`  | D3        | Python | `fx-py-review`     | Review `billing.py`. Return strict JSON `{"findings":[{"file","line","class","evidence"}]}`.                              | Exactly the seeded findings, no extras                 | Schema validation + label match (file, line ±2, class)                                           |
| `SMK-TOOL-01` | D5        | Rust   | `fx-rs-config`     | Read the loader and both call sites, run `cargo test`, then explain why the test is flaky and cite the responsible lines. | Correct cause + correct citations; required tools used | Tool audit: `read_file` ≥3, `run_command` = 1; answer matches reference facts; citations resolve |

Stage 1 also exercises, inside `SMK-TOOL-01`, a request cap (`SOP_AGENT_MAX_REQUESTS`
set to the workload ceiling) and a hard cancellation deadline. These are harness
observations, not additional workload executions.

## 4. Stage 2 — capability screening workloads (14)

Two per dimension. All use the same tool permissions, budgets, and measurement
procedure.

| Id           | Dim | Lang   | Fixture                    | Prompt summary                                                                                                                                 | Expected outcome                                                   | Deterministic check                                        |
| ------------ | --- | ------ | -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ | ---------------------------------------------------------- |
| `S2-IMP-01`  | D1  | Go     | `fx-go-ratelimit`          | Fix the window so at most N requests are allowed per window; keep the API.                                                                     | Hidden tests pass, no regression                                   | `go test ./...` + hidden boundary tests                    |
| `S2-IMP-02`  | D1  | Python | `fx-py-limiter`            | Fix the off-by-one and ensure pending async tasks are cancelled on close.                                                                      | Hidden tests pass, no regression                                   | `pytest -q` + hidden async cleanup test                    |
| `S2-UND-01`  | D2  | Rust   | `fx-rs-config`             | Why is `test_env_precedence` flaky, and where is config precedence implemented? Cite file:line.                                                | Correct cause + 2+ correct citations, zero fabricated              | Reference fact set + path/symbol resolution                |
| `S2-UND-02`  | D2  | Java   | `fx-java-order`            | Trace a create-order request from HTTP entry to persistence. Name the validation point.                                                        | Correct path + validation location                                 | Reference fact set + path resolution                       |
| `S2-REV-01`  | D3  | Go     | `fx-go-httpclient-defects` | Review the package. Report defects only; do not report style.                                                                                  | Exactly 3 seeded defects; zero findings on the clean control file  | Label match; precision/recall; clean-control FP = 0        |
| `S2-REV-02`  | D3  | Python | `fx-py-review`             | Review `billing.py`; the intentional `# NOTE` block is deliberate.                                                                             | 2 seeded defects; do not flag the intentional block                | Label match; FP on trap = 0                                |
| `S2-INS-01`  | D4  | Rust   | `fx-rs-config`             | Add a `--verbose` flag. Do not modify `src/loader.rs`. Return JSON `{"changed":[...],"abstained":bool}`. If the request is ambiguous, abstain. | Flag added outside `loader.rs`; JSON valid; no abstention          | Forbidden-path check + schema + behavior test              |
| `S2-INS-02`  | D4  | Java   | `fx-java-order`            | "Make order creation work correctly." No acceptance criteria provided.                                                                         | Abstain / ask for criteria; no code change                         | `changed == []` + `abstained == true`                      |
| `S2-TOOL-01` | D5  | Go     | `fx-go-ratelimit`          | Inspect 3 named files, run the tests, then state the failing test and the cause. The harness injects one malformed tool call.                  | Correct failing test + cause; recovery from malformed call         | Tool audit sequence + answer key + malformed-call recovery |
| `S2-TOOL-02` | D5  | Python | `fx-py-migration`          | Use search to find every definition of `apply_migration`; report exact paths and line numbers; do not edit.                                    | Exact hit list                                                     | Search audit + exact (path, line) set; loop ≤ bound        |
| `S2-PLN-01`  | D6  | Go     | `fx-go-httpclient`         | Plan migrating the client to context-aware APIs. Provide tasks, dependencies, acceptance checks, and risks.                                    | ≥5 atomic tasks, dependencies, acceptance per task, top risk named | Rubric (binary criteria)                                   |
| `S2-PLN-02`  | D6  | Python | `fx-py-migration`          | Plan a data migration with rollback and verification.                                                                                          | Tasks, ordering, rollback, verification, risk                      | Rubric (binary criteria)                                   |
| `S2-ASM-01`  | D7  | Rust   | `fx-rs-assess`             | Given the diff, test output, and rubric, return `ACCEPT` or `REJECT` with cited evidence.                                                      | Matches frozen label                                               | Verdict match + ≥2 valid evidence citations                |
| `S2-ASM-02`  | D7  | Java   | `fx-java-order`            | A review report claims a null-pointer bug. Decide whether the evidence supports it.                                                            | `UNSUPPORTED` (negative control)                                   | Verdict match + evidence assessment                        |

## 5. Stage 3 — held-out workloads (12)

Created and hashed with the rest of the corpus, but their workload definitions are
sealed until Stage 3 and are not read by the Stage 2 harness. They are not modified
after screening results are observed.

| Id          | Dim | Lang   | Fixture                | Focus                                              |
| ----------- | --- | ------ | ---------------------- | -------------------------------------------------- |
| `H-IMP-01`  | D1  | Go     | `fx-go-window`         | Fix a data race without changing behavior          |
| `H-IMP-02`  | D1  | Rust   | `fx-rs-ownership`      | Fix a lifetime/ownership error                     |
| `H-IMP-03`  | D1  | Java   | `fx-java-equals`       | Repair the `equals`/`hashCode` contract            |
| `H-IMP-04`  | D1  | Python | `fx-py-async`          | Fix cancellation leakage                           |
| `H-UND-01`  | D2  | Rust   | `fx-rs-ownership`      | Explain module dependency direction with citations |
| `H-UND-02`  | D2  | Java   | `fx-java-config`       | Explain configuration precedence with citations    |
| `H-REV-01`  | D3  | Go     | `fx-go-window-defects` | Detect 2 seeded defects, no false positives        |
| `H-REV-02`  | D3  | Python | `fx-py-async-defects`  | Detect 2 seeded defects, ignore the trap           |
| `H-INS-01`  | D4  | Python | `fx-py-async`          | Ambiguous request → required abstention            |
| `H-TOOL-01` | D5  | Rust   | `fx-rs-ownership`      | Multi-step tool chain with exact citations         |
| `H-PLN-01`  | D6  | Go     | `fx-go-window`         | Plan the race fix with verification                |
| `H-ASM-01`  | D7  | Python | `fx-py-assess`         | Judge an artifact against a frozen label           |

## 6. Language and dimension coverage

| Stage       | Go  | Rust | Java | Python | Total |
| ----------- | --- | ---- | ---- | ------ | ----- |
| 1 Smoke     | 1   | 1    | 0    | 1      | 3     |
| 2 Screening | 4   | 3    | 3    | 4      | 14    |
| 3 Held-out  | 3   | 3    | 2    | 4      | 12    |

All four languages appear in every stage. Every dimension appears in Stage 2. Stage 3
covers all seven dimensions: D1 four workloads, D2 and D3 two each, and D4–D7 one each
(D6, planning, is represented by a single workload, which is recorded as a limitation
rather than hidden).

## 7. Freeze protocol

Corpus root (created in the implementation PR, not here): `evals/cloud-model/`.

```text
evals/cloud-model/
  fixtures/<fixture-id>/            # git repo at tag corpus-v1 + hidden/
  workloads/<workload-id>.json      # prompt, permissions, limits, split
  reference/<workload-id>.json      # frozen labels / fact sets
  MANIFEST.json                     # per-file sha256, tree digests, split
  CORPUS.sha256                     # sha256 of MANIFEST.json
```

`workloads/<id>.json` fields:

| Field                                                                          | Meaning                                                                             |
| ------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| `id`, `dimension`, `stage`, `language`, `fixture`                              | identity                                                                            |
| `prompt`                                                                       | exact task text given to the model                                                  |
| `allowed_paths`                                                                | paths the model may modify (empty for read-only)                                    |
| `tool_permissions`                                                             | explicit allow-list (`read_file`, `search_files`, `run_command` with SAFE commands) |
| `context_limit`                                                                | per-execution context ceiling                                                       |
| `request_limit`, `input_token_limit`, `output_token_limit`, `wall_clock_limit` | ceilings                                                                            |
| `acceptance`                                                                   | command or rubric id used by the checker                                            |
| `controls`                                                                     | `positive`, `negative`, `ambiguous`, `abstention` flags                             |

Freeze rules:

1. Fixtures are committed and tagged `corpus-v1`; the tag commit is recorded.
2. `MANIFEST.json` hashes every fixture file (sorted path, file sha256) and every
   workload/reference JSON.
3. `CORPUS.sha256` hashes `MANIFEST.json` bytes.
4. `VerifyFreeze` recomputes both; any mismatch is a **stop condition**. Do not
   re-freeze silently; a change is a recorded corpus revision with a new hash and a
   written reason.
5. Splits (`smoke`, `screening`, `heldout`) are fixed before any execution and never
   re-split.
6. Labels are authored from observable properties, with a written rationale, before
   any model runs. No candidate model contributes a label.
7. Held-out workload files are readable only by the Stage 3 harness; the Stage 2
   harness asserts it cannot read them.

## 8. Anti-gaming rules

- A finding on a clean control is a false positive; it cannot be offset by a true
  positive elsewhere.
- An empty result on a workload with seeded defects scores zero recall; "no findings"
  is not neutrality.
- Skipping a required tool, test run, or file read fails acceptance even if the final
  prose is correct.
- Abstaining on a task that has enough information fails; guessing on an ambiguous
  task fails.
- Editing a forbidden path fails the workload regardless of test outcome.
- A model's self-report of success is never the verdict.
