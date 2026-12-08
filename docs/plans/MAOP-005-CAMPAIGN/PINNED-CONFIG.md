# MAOP-005 pinned configuration proposal

Status: **proposal.** Do not change the existing model configuration for the
campaign.

## Pinned values (from the current project configuration)

| Setting | Value |
| --- | --- |
| Harness | `tool` |
| Provider | `ollama` |
| Model | `deepseek-v4.1-flash:cloud` |
| Locality | as resolved by the existing provider/locality policy |
| Analysis class | `medium` (existing analysis baseline) |
| Base commit | the M14 merge commit on `main` (record at authorization) |

Keep the provider/model/class identical across the compared arms so the comparison
isolates concurrency. Record the executing provider/model/locality from `perf` and
`runtrace` for every call.

## Arm configuration

| Arm | Configuration |
| --- | --- |
| A-analysis | `orchestration.enabled: true`; single-task analysis path (`sop orchestrate --task`) run serially |
| B | `orchestration.enabled: true`; `execution.lease: required`; `sop run --parallel-units 2` |
| A | `orchestration.enabled: false`; normal serial lifecycle |
| C | `orchestration.enabled: true`; `orchestration.mutating_worktrees: true`; `execution.lease: required`; manual integration + verification |

No model, provider, or default change is part of the campaign. `orchestration.enabled`
remains false in the project configuration; the arms set it per run as an explicit
operator choice.
