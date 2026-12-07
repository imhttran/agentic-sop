# MAOP-004A — primary-root read-only security review

Status: **implementation review for MAOP-004A only.** No other stage is
authorized. Baseline: `origin/main` `af7b6cce`, 2026-12-07.

Decision gates: PA1, PA1a, PA1b (approved). Scope: `internal/toolharness` only.

## 1. Change summary

- `toolharness.Config` gains an additive `PrimaryRootMode RootMode`.
- `toolharness.NewChecked(root, cfg, auditor) (*Harness, error)` validates the
  mode, rejects an empty read-only root, and returns an error instead of
  constructing an unenforceable harness.
- `toolharness.New` resolves the mode internally: `""` and `RootReadWrite` remain
  the historical read-write primary root; `RootReadOnly` makes the primary root
  read-only; **any unknown value resolves to `RootReadOnly`** (fail closed). The
  resolved value is stored on the harness so the configuration cannot diverge.
- The existing centralized checks already consult the selected root's mode, so
  making `roots[0]` read-only enforces the mode for the primary root exactly as it
  already did for additional read-only roots.

No sandbox, path-authorization, additional-root, or state-ownership rule was
weakened or removed.

## 2. Threat model

| Threat | Required outcome |
| --- | --- |
| A model uses a file tool to write/delete/rename under a read-only primary root | Refused, no partial write |
| A model runs a repository-mutating shell command (`gofmt -w`, `go fmt`) | Refused before execution |
| A model uses `restore_file` to rewrite a file | Refused |
| A model escapes to an unauthorized path or an additional root | Refused by the existing resolver |
| A misconfigured mode silently yields read-write | Fail closed (read-only) or construction error |
| A read-only request is unenforceable (empty root) | Construction error |
| Sandbox, `.agent-sdlc` protection, `.git` protection, credential-read denial | Unchanged |

## 3. Enforcement matrix (verified)

Every row below is exercised by a focused test in
`internal/toolharness/primary_readonly_test.go`.

| Mutation path | Gate | Verified by |
| --- | --- | --- |
| `write_file`, `create_file` | `resolveIn(..., accessWrite)` checks `root.mode` | `TestPrimaryRootReadOnlyRefusesFileWrites` |
| `delete_file` | same | same |
| `rewrite_file` | same | same |
| `copy_file` (destination) | same | same |
| `restore_file` (snapshot restore/remove) | `resolveArg(..., accessWrite)` | same |
| `RunObservedMutation` (target resolution) | `resolveArg(..., accessWrite)` for non-command tools | same |
| `run_command` `gofmt -w` | `checkCommandIn` → `CommandMutatesRepository` | `TestPrimaryRootReadOnlyRefusesMutatingCommands` |
| `run_command` `go fmt` | same | same |
| `run_command` history-changing git | `checkCommandIn` → command policy (denied) | `TestPrimaryRootReadOnlyRefusesGitMutationCommands` |
| Reads (`read_file`, `list_files`, `search_files`) | read access allowed | `TestPrimaryRootReadOnlyAllowsReads` |
| Additional read-only root | `root.mode` per root | `TestPrimaryRootReadOnlyAdditionalRoots` |
| Additional read-write root | remains writable | same |
| Default (no mode set) | `RootReadWrite` | `TestPrimaryRootReadOnlyDefaultPreserved` |
| Unknown mode via `New` | resolves to `RootReadOnly` | `TestPrimaryRootReadOnlyInvalidModeFailsClosed` |
| Unknown mode via `NewChecked` | construction error | same |
| Empty read-only root via `NewChecked` | construction error | `TestPrimaryRootReadOnlyEmptyRootFailsClosed` |

Central enforcement points:

- `internal/toolharness/files.go` `resolveIn`: `accessWrite && root.mode !=
  RootReadWrite` → `errReadOnlyRoot`.
- `internal/toolharness/harness.go` `checkCommandIn`: `root.mode != RootReadWrite
  && CommandMutatesRepository(argv)` → `errReadOnlyRoot`.
- `internal/toolharness/harness.go` `New`/`NewChecked`: mode resolution and
  fail-closed validation.

## 4. Fail-closed behavior

- `NewChecked` rejects an unknown mode and an empty read-only root.
- `New` never downgrades: an unknown mode becomes `RootReadOnly`.
- The resolved mode is written back to `h.cfg.PrimaryRootMode`, so a later reader
  cannot observe a requested mode that differs from the enforced one.
- Construction does not depend on a caller invoking `Config.Validate`; the
  validation is inside `NewChecked`.

## 5. Compatibility

- `New`'s signature and behavior for `Config{}` / `RootReadWrite` are unchanged.
- Additional-root semantics are unchanged (disjoint, read-only by default).
- No public symbol was removed. `NewChecked` and `PrimaryRootMode` are additive.
- No sandbox or isolation setting changed; `IsolateCommands` remains deprecated
  and non-disabling.

## 6. Sandbox and OS-level boundary (verified vs not)

Verified: read-only refusal happens **before** command execution, so a mutating
command never reaches the sandbox.

Not provided by MAOP-004A: an OS-level read-only mount of the root. The sandbox's
writable set includes the repository root (`writableDirs(root)` returns `root`),
so a command that executes repository code (for example `go test`, `go run`, or
`go build -o <path>`) can still create files inside the root **if the command
itself is admitted by the command policy**. MAOP-004A does not claim otherwise.

This is consistent with the PRD: `RootReadOnly` refuses write tools and
repository-mutating shell commands; it is not a filesystem read-only bind. The
plan already assigns a **worktree** to a read-only unit that must run build or
test commands, because those commands can create artifacts. That is MAOP-004B and
MAOP-004C, not 004A.

Residual, explicitly out of scope for 004A:

- `go test` / `go run` / `go generate` execute repository code that may write.
- `go build -o <path>` writes the named output (the path is confined to the root,
  but the write is not refused by the current `CommandMutatesRepository`
  vocabulary).
- Any future command admitted as `Safe` that mutates without a recognized
  mutating form.

Mitigation path: 004B/004C give such units a dedicated worktree; the sandbox and
command policy remain the outer controls. A future hardening could extend
`CommandMutatesRepository`, but that requires its own decision and review.

## 7. Additional-root and state protections (unchanged)

- Additional roots must be disjoint from the primary and remain read-only unless
  explicitly configured read-write.
- `.agent-sdlc` is SOP-owned; writes are refused independently of the root mode.
- `.git` metadata writes are refused by the existing path rules.
- The sandbox still denies credential reads and non-loopback network.

## 8. Verification evidence

- `go test ./internal/toolharness/ -run TestPrimaryRootReadOnly -count=1` → pass.
- `go test ./internal/toolharness/ -count=1` → pass (full package).
- Focused tests listed in §3.
- The required repository security gate flagged the pre-existing
  `dangerous-exec-command` finding on `internal/toolharness/harness.go`'s single
  `exec.CommandContext`. The finding is unchanged; only its Semgrep fingerprint
  moved when this change shifted line numbers. The existing baseline entry's
  `fingerprint` was updated (same path, rule, reason, owner, expiry), and the
  governance test's pinned `w8Fingerprint` constant was updated to match. The W8
  entry is not part of the D4 approved-set digest, so the approved set, the rule
  census, the entry count, and the expiry are unchanged. No finding was added,
  suppressed, or reclassified, and the gate was not weakened.

## 9. Conclusion

MAOP-004A provides a verified, default-preserving, fail-closed read-only primary
root for SOP's own mutation tools and recognized repository-mutating commands. It
does not claim OS-level read-only enforcement for repository code executed by
admitted build/test commands; that is addressed by the later worktree stages. No
existing security control was weakened.
