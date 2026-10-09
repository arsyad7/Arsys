# F0-02 independent contract retest

Date: 2026-10-10 (Asia/Bangkok)
QA identity: independent QA agent (Luna)
Requirement: F0-02, FR-17 action prerequisites/risk
Implementer: contract author, separate from QA
Scope: retest of QA-F0-01 only. This report does not close the F0 phase.

## Environment and checks

- Windows/amd64, Go 1.24.0.
- `GOCACHE` redirected to `%TEMP%\arsys-f0-qa-cache`.
- `go test ./internal/contracts/v1 -count=1` — exit 0.
- `go vet ./internal/contracts/v1` — exit 0.
- Independent isolated Go reproducer exercised the validator with valid evidence and three action cases; its temporary source under `internal/qa_probe` was removed after execution.

| Case | Expected | Actual | Status |
|---|---|---|---|
| Proposed state-changing action, no precondition | Reject | Rejected | PASS |
| Proposed state-changing action, nonblank precondition | Accept | Accepted | PASS |
| Read-only action, no precondition | Accept | Accepted | PASS |

The previous failure `accepted_empty_preconditions=true` is no longer reproducible. The targeted package tests also include regression checks for these cases and blank prerequisites.

## Decision

**QA-F0-01: VERIFIED** for the tested worktree state. This retest applies only to diagnosis action risk/precondition validation. F0 remains `FAIL / FIX_REQUIRED` while the independent corpus grounding and harness isolation findings are open. Full-suite/vet and current harness evidence must be tied to the final corrected worktree before the phase gate.
