# F0 independent QA review — initial run

Date: 2026-10-10 (Asia/Bangkok)
QA identity: independent QA agent (Luna)
Implementation author: separate contract/harness/baseline agents
Revision: shared worktree; no commit identity asserted. See `manifest.sha256` once refreshed after fixes.
Scope: F0-01 through F0-04; no model/provider/channel evaluation.

## Environment and executed checks

- Windows/amd64, Go 1.24.0.
- Targeted contract command: `$env:GOCACHE = Join-Path $env:TEMP 'arsys-f0-qa-cache'; go test ./internal/contracts/v1` — exit 0.
- Targeted contract vet: `go vet ./internal/contracts/v1` — exit 0.
- Real harness command: `$env:GOCACHE = Join-Path $env:TEMP 'arsys-f0-qa-cache'; powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-harness.ps1` — exit 0. PostgreSQL 16.12, pgvector 0.8.1; real vector operator returned expected distance; synthetic Git fixture, controllable clock/faults, and scripted HTTP tests passed.
- Corpus structural/anchor check: PowerShell parsed all JSONL rows and checked category totals and cited source text against repository fixture files. 60 records and required class counts passed. One source quote/anchor is wrong (see F0-04 finding below).
- Contract reproducer: temporary isolated Go program under `internal/qa_probe` constructed a diagnosis with valid evidence and a proposed action with empty preconditions; output `accepted_empty_preconditions=true`. Probe file was removed immediately.

Raw output is retained in sibling `qa-logs/` files. The initial `go test ./...` and `go vet ./...` baseline evidence in this folder describes archived legacy revision `ac99e1e`; it is not evidence for the current F0 worktree.

## Case results

| Feature | Requirement | Expected | Actual | Status |
|---|---|---|---|---|
| F0-02 | FR-17: action recommendations include prerequisites | Validator rejects action missing prerequisites | `Diagnosis.Validate` returned nil for a proposed state-changing action with `Preconditions=[]` | FAIL, S2, defect QA-F0-01 |
| F0-03 | F0 harness uses dedicated PostgreSQL/pgvector and controllable helpers | Real database/vector operator and helpers pass | PostgreSQL 16.12 / pgvector 0.8.1; all `internal/testutil` cases pass | PASS for harness smoke only |
| F0-03 | Harness teardown remains isolated from application Compose project | Dedicated project identity | Compose file has no explicit project name and instructions call `down` without `-p`; directory-derived project defaults to `ai-cad` | FAIL, risk QA-F0-02 |
| F0-04 | 60 held-out synthetic cases, required class distribution, source-backed ground truth | Count, category, and every cited physical anchor match fixtures | Counts pass: 20/10/10/10/10; ST-001 cites `ErrGatewayUnavailable` at `charge.go:7`, but the quote is on line 8. Corpus contract also mislabels this anchor and Retryable's line (declared line 11, not 13 in v1.4.1). | FAIL, S2, defect QA-F0-03 |

## Defects and gate decision

**QA-F0-01 — S2 — FR-17 — OPEN.** `Diagnosis.Validate` accepts actions without preconditions. Reproduction and command are in `qa-logs/contract-probe.txt`. Expected: reject an action whose required prerequisite field is empty. Actual: accepted. The field is present in the contract, but not validated as required. Engineer fix and regression are required before retest.

**QA-F0-02 — S2 risk — F0-03 isolation — OPEN.** `compose.f0.yaml` relies on Compose's directory-derived project name, which matches the application Compose project name (`ai-cad`). The documented teardown does not specify a project name. Expected: F0 lifecycle is unambiguously isolated. Actual: test Compose shares a project identity/network namespace with app Compose. Add a dedicated project name to commands and verify effective Compose project configuration. No teardown was run during QA.

**QA-F0-03 — S2 — F0-04 ground truth — OPEN.** `ST-001` labels `ErrGatewayUnavailable` as evidence at `internal/payment/charge.go:7`, but the actual v1.4.0 file has `func Charge() error {` on line 7 and `return ErrGatewayUnavailable` on line 8. `docs/f0/corpus-contract.md` describes the error value as line 7. It also says `Retryable` is line 13, while its declaration is line 11 in v1.4.1. Expected: manifest, contract, and all case labels point to actual source lines/quotes; changes have dated provenance and new corpus version/hash as required by the corpus contract. Actual: at least these anchors disagree. Do not use this corpus for model evaluation until corrected and independently retested.

**F0 decision: FAIL / FIX_REQUIRED.** F0-03 database harness smoke passed, but F0-02 contract semantics and F0-04 corpus grounding have open blockers. Independent reviewer has not approved this revision. Product pipeline/model/provider/channel behavior is outside F0 and was not evaluated.
