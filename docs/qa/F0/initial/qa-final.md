# F0 independent QA retest — final

Date: 2026-10-10 (Asia/Bangkok)
QA identity: independent QA agent (Luna)
Baseline source commit: `ac99e1e8ccdcd42bac1b1ebb621279522f0dada8`; all target F0 artifacts are worktree files, not that commit.
Implementers: separate contract, baseline/corpus, and harness authors.
Environment: Windows/amd64, Go 1.24.0, Docker Compose 5.0.1; isolated PostgreSQL 16.12 / pgvector 0.8.1.

## Retest outcome

All three findings from the initial run now pass independent retest:

| Finding | Retest | Result |
|---|---|---|
| QA-F0-01, FR-17 action prerequisites | Risky action without preconditions rejected; with nonblank precondition accepted; read-only action without preconditions accepted. Target contract tests and vet pass. | VERIFIED |
| QA-F0-02, F0 Compose isolation | Compose config resolves to project `arsys-f0` and network `arsys-f0_default`; `ps` shows the test PostgreSQL healthy on loopback port 55440. Container inspect label is `com.docker.compose.project=arsys-f0`, its only attached network is `arsys-f0_default`; app network `ai-cad_default` has label `com.docker.compose.project=ai-cad`. | VERIFIED |
| QA-F0-03, held-out corpus source anchors | Validator passes all 60 rows, unique IDs, class counts, expected evidence paths/lines/function ranges/quotes/YAML keys and values, stack frame line ranges, and revision labels. Independent direct manifest verification found all 10 listed file hashes match. | VERIFIED |

The independent code review then returned three additional S2 findings; all three were retested on the current worktree:

| Review finding | Retest | Result |
|---|---|---|
| Public ingestion accepted the internal `Event` shape with caller-owned `event_id` and `received_at` | `EventInput` strict decoder rejects client-supplied event ID/source/project/receipt fields; valid input materializes server-bound identity/scope and server receipt time. Contract tests and direct probe pass. | VERIFIED |
| PostgreSQL harness checked the database name but not the connection target before DDL | Remote DNS/private IP/localhost alias/wrong port/database/user/password all rejected by parser tests; a remote DSN against the integration test reports unsafe endpoint before connect. The harness wrapper also refuses any DSN other than canonical loopback target before running Go. | VERIFIED |
| HTTP stub silently dropped requests after a 32-entry channel filled | Stub now retains immutable request snapshots without a fixed cap. Automated 40-request regression and independent 40-concurrent-request probe retained every unique body/header exactly once. | VERIFIED |

The corpus is version 1.0.1, dated 2026-10-10, with the corrected ST-001 return evidence at `charge.go:8`, correct Retryable lines 11–12, and a change note stating no tuning or model evaluation used these cases. Distribution is 20/10/10/10/10; `dependency_config` has five answerable cases, all ten mismatch/insufficient cases are unanswerable, and all ten resilience cases are `pipeline_only`. No model or retrieval evaluation was run.

## Commands and evidence

- Contract checks: `$env:GOCACHE = Join-Path $env:TEMP 'arsys-f0-qa-cache'; go test ./internal/contracts/v1 -count=1` and `go vet ./internal/contracts/v1` — exit 0. Independent behavior probe: risky/no prerequisite rejected; risky/with prerequisite accepted; read-only/no prerequisite accepted. See `qa-retest-contract.md` and `qa-logs/contract-retest.txt`.
- Public ingestion retest: valid `EventInput` materializes Arsys event ID, authenticated source/project/service scope, and server receipt time; a request attempting `event_id`, `source_id`, `project_id`, or `received_at` is rejected. Target contract tests exit 0. See `qa-logs/review-retest.txt`.
- Corpus checks: `powershell.exe -NoProfile -ExecutionPolicy Bypass -File docs\f0\validate-heldout-corpus.ps1` — exit 0. A separate PowerShell integrity check recomputed all 10 manifest hashes and matched. See `qa-logs/corpus-retest.txt` and the generator's retained `corpus-anchor-validation-v1.0.1.log`.
- Compose configuration: `docker compose -p arsys-f0 -f compose.f0.yaml config --format json` — project `arsys-f0`, network `arsys-f0_default`, loopback port 55440. `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-compose.ps1 ps` — healthy `arsys-f0-postgres-1`. Docker inspect confirmed project label and sole attached test network; network inspect confirmed the distinct `ai-cad_default` project label. No teardown was run.
- Real harness: `$env:GOCACHE = Join-Path $env:TEMP 'arsys-f0-qa-cache'; powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-harness.ps1` — exit 0; synthetic Git revisions, controllable clock/faults, local scripted HTTP, and real pgvector operator passed. See `qa-logs/harness-retest.txt`.
- Harness safety retests: a remote host DSN is rejected by `TestPostgresPgvector` before connecting; the wrapper rejects a noncanonical URL before Go starts. Seven unsafe target variants are rejected, and only canonical `127.0.0.1:55440/arsys_f0_test` is accepted. The 40-request serial regression and independent 40-request concurrent probe both retained all requests without loss or duplication. See `qa-logs/review-retest.txt`.
- Full regression: `go test ./... -count=1` with `ARSYS_F0_TEST_DATABASE_URL=postgres://arsys_f0:arsys_f0_local_only@127.0.0.1:55440/arsys_f0_test?sslmode=disable`, followed by `go vet ./...` — both exit 0. An initial full-suite invocation without the database URL failed with the intentional `BLOCKED` diagnostic; it did not count as a pass. All non-test packages still report `[no test files]`; the contract and testutil packages contain the behavioral tests relevant to F0.

Worktree SHA-256 identity for key tested artifacts:

```text
b936cfc6958d51a2fb1c65703c9af95902b253acbf915955fddca79e3cae4b44  internal/contracts/v1/contracts.go
47acdd7fd37a40421024e1cbf23e87dcb23012fd1650959dc4d62dbef64be552  internal/contracts/v1/contracts_test.go
aa6ca56bb70c5ad63a48728f5c7e6e74f857e7bb55447caf97307fd158100c69  docs/contracts/v1.md
a8e39830a011e8d8691eaffa42fa6e273535360bf4bf56cba09c9862a3eda0a0  internal/testutil/harness.go
dfb2c20388162835d5f898decd4a1118d41c027163a569cdd092ae4b37f6e1f2  internal/testutil/harness_test.go
9b4f446f6cc7d079603ebbd2f979be93101ee6327c1efa7a0690f7a9bcbb47ec  internal/testutil/postgres_test.go
84a38d5324bb54886471768f4773545db23580e292f132f57aa99080d8c676a8  scripts/f0-harness.ps1
ac1e01c7028a5ce92e6f8ea5bc2ffc21a983ae33989cd7f9465947e41971946c  scripts/f0-compose.ps1
2e7ec24b660651a6280172e6af1383fe82c09f168d33237aba654b8c0e4f1b91  compose.f0.yaml
aa184f8d0eaa58e9b1b6dfe2ebe0978b0be151fb5590c0939e1952af4f244e49  docs/f0/validate-heldout-corpus.ps1
ff603c2d1665009525ac080f326101cb276a0827d12eff8eebaa6ead0adcd5cd  testdata/corpus/held-out-v1.jsonl
5381fdcdc3726f6cb63ccdecd9e4a4dcfdb64332c0575976159761165519351d  testdata/corpus/manifest-v1.0.1.json
```

## QA decision

**F0 QA: PASS** for the tested worktree identity above. Baseline build/test/vet evidence is separately bound to clean legacy baseline `ac99e1e`; its test run had no test files and is not counted as behavioral coverage. F0-03 passed only for harness/helper and real PostgreSQL/pgvector smoke coverage; it does not claim product pipeline behavior. Provider/channel and model quality are not F0 requirements and were not exercised. Independent code review remains a separate phase gate; F0 is not fully closed until review approves this same tested worktree and any findings are fixed and retested.
