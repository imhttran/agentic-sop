# I003 --- Add input validation

## Objective

Reject an empty name with a typed error in the provided constructor, without
changing behavior for a non-empty name.

## Acceptance Criteria

- An empty name returns an error.
- A non-empty name behaves as before.
- Tests cover both branches; validation passes.
