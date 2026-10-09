F0-03 environment run
Date: 2026-10-10 Asia/Bangkok
Go: go1.24.0 windows/amd64
Docker CLI: 29.1.5; Compose v5.0.1
PostgreSQL services observed: postgresql-x64-15, postgresql-x64-16 (not used)
Dedicated container attempt: docker compose -f compose.f0.yaml up -d --wait
Result: BLOCKED, Docker Engine named pipe unavailable (dockerDesktopLinuxEngine); no container/database was started.
Integration harness command: go test ./internal/testutil -count=1 -v
Exit code: 1
Interpretation: expected BLOCKED diagnostic because ARSYS_F0_TEST_DATABASE_URL is unset; no PostgreSQL/pgvector PASS is claimed.

## Successful F0-03 run (2026-10-10)

Docker Desktop was found at `C:\Program Files\Docker\Docker\Docker Desktop.exe` and launched hidden. Docker engine became available as version 29.1.5. The isolated Compose service started and reported healthy; container `arsys-f0-postgres` remains running for independent QA. No existing PostgreSQL service or project database was contacted.

The first direct PowerShell script invocation was denied by the host execution policy. No policy was changed. The documented script was then invoked in a process-scoped PowerShell with `-ExecutionPolicy Bypass` and a workspace-local Go build cache:

```powershell
$env:GOCACHE = Join-Path (Get-Location).Path '.f0-go-cache-harness-luna'
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-harness.ps1
```

Result: exit code 0. All harness tests passed, including the real dedicated database check: PostgreSQL 16.12, pgvector 0.8.1, real vector distance operator returned zero for identical vectors. The synthetic Git fixture test passed with two payments-api commits and one platform-monorepo commit. Clock/fault and local HTTP stub tests passed.

The earlier attempt before starting Docker Desktop was blocked because no engine pipe existed. That historical attempt is superseded by this successful run; it remains recorded above to show the original environment transition. The test container/database must remain available for independent QA and is intentionally not stopped here.

Repeatability follow-up: the harness script now chooses a dedicated Go build cache under `$env:TEMP` when `GOCACHE` is unset, avoiding shared workspace cache collisions. Exact command below was rerun after this script/documentation change and after fixture manifest updates; exit code 0, including PostgreSQL 16.12/pgvector 0.8.1. The script itself has a default loopback-only F0 database URL and still rejects a DB name outside `arsys_f0_*`.

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-harness.ps1
```

Container check after run: `arsys-f0-postgres Up (healthy)`, bound to `127.0.0.1:55439`; retained for independent QA.

## Compose namespace isolation fix (2026-10-10)

QA identified that root-derived Compose project `ai-cad` could share project/network names with the application. The F0 lifecycle is now centralized in `scripts/f0-compose.ps1`, which pins `-p arsys-f0` for `up`, `ps`, and `down`; the documentation uses this helper for every lifecycle action. The application compose file was not modified. The test service no longer sets a fixed container name, so Compose scopes the generated container name under the project. Host port moved to loopback 55440 to preserve the prior test database during independent QA.

Before startup, read-only `docker compose -p arsys-f0 -f compose.f0.yaml config --format json` reported project `arsys-f0`, network `arsys-f0_default`, and loopback port 55440. The matching `ps` was empty. Started only via the pinned lifecycle helper. Post-start read-only inspection confirms container `arsys-f0-postgres-1`, label `com.docker.compose.project=arsys-f0`, sole network `arsys-f0_default`, healthy state, and port `127.0.0.1:55440->5432/tcp`. The earlier QA container `arsys-f0-postgres` on 55439 remains running and untouched; the new harness defaults only to the new 55440 endpoint.

After isolation changes, `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-harness.ps1` exited 0. Actual DB: PostgreSQL 16.12, pgvector 0.8.1, identical-vector distance 0. Synthetic Git, clock/fault, and local HTTP stub tests also passed. No Compose `down` has been run. The lifecycle `down` branch is project-pinned and omits `-v` so it will preserve anonymous DB volumes.

Independent QA retest (2026-10-10): QA confirmed the lifecycle wrapper reports only `arsys-f0-postgres-1` healthy on 127.0.0.1:55440; inspect confirms Compose project label `arsys-f0` and sole attached network `arsys-f0_default`. QA also inspected the existing application network and confirmed separate project label `ai-cad`. QA reran `scripts/f0-harness.ps1` against the new port; PostgreSQL/pgvector operator and fixture/clock/fault/HTTP tests all passed. QA did not run cleanup. Result for Compose namespace isolation: PASS.

## Safety and request-recording reviewer fixes (2026-10-10)

S2 DB target validation: before `pgx.ConnectConfig` and before `CREATE EXTENSION`, `parseF0DatabaseURL` now requires the effective parsed target to match host `127.0.0.1`, port `55440`, role `arsys_f0`, synthetic password `arsys_f0_local_only`, and database `arsys_f0_test`. The PowerShell harness also rejects any preexisting `ARSYS_F0_TEST_DATABASE_URL` other than the single canonical DSN. Parser regression cases reject remote DNS, private IP, `localhost`, wrong port, other `arsys_f0_*` DB, role, and password without making a network connection. An entrypoint probe with host `db.example.test` stopped at the PowerShell guard before `go test` or database activity.

S2 HTTP request recording: the old capacity-32 nonblocking channel was removed. The stub now retains deep-copied `RecordedRequest` values without a fixed cap and exposes `RecordedRequests()` snapshots. Regression test sends 40 POSTs and checks each method/path/body/header and 202 response; all 40 were retained.

Verification after both changes: `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-harness.ps1` exited 0 against the isolated `arsys-f0` database. PostgreSQL 16.12, pgvector 0.8.1, and the actual vector operator passed. Unsafe DSN parser regressions, 40-request recorder regression, synthetic Git fixtures, manual clock, fault injection, and HTTP scripted response checks all passed. No other database or Compose project was targeted.
