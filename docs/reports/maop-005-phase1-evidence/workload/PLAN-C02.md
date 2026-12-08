# MAOP-005 Phase 1 calibration workload (synthetic)

## Project

MAOP-005 Phase 1 calibration

## Summary

Two independent, non-mutating analysis units used only for Phase 1 calibration of arms A-analysis and B. This workload is excluded from the formal evaluation corpus.

## C02 — Ignored error return

Given this Go function, identify the ignored error and its consequence, and propose a bounded fix:

```go
func readConfig(path string) string {
    data, _ := os.ReadFile(path)
    return string(data)
}
```

### Acceptance Criteria

- Names the discarded error: the blank identifier `_` receives ReadFile's error.
- States the consequence: a read failure returns an empty string silently, hiding the error from the caller.
- Proposes a bounded fix: return the error (for example `(string, error)`) or handle it explicitly.
