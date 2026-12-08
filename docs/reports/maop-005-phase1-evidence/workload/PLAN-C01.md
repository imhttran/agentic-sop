# MAOP-005 Phase 1 calibration workload (synthetic)

## Project

MAOP-005 Phase 1 calibration

## Summary

Two independent, non-mutating analysis units used only for Phase 1 calibration of arms A-analysis and B. This workload is excluded from the formal evaluation corpus.

## C01 — Off-by-one loop bound

Given this Go function, identify the defect and give the corrected loop bound:

```go
func sum(xs []int) int {
    total := 0
    for i := 0; i <= len(xs); i++ {
        total += xs[i]
    }
    return total
}
```

### Acceptance Criteria

- Names the loop bound defect: the condition is `i <= len(xs)`.
- States the observed failure: on the final iteration `i == len(xs)`, so `xs[i]` panics with index out of range.
- Gives the corrected bound: `i < len(xs)`.
