# F0-03 integration harness

Local command (PowerShell):

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-compose.ps1 up
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-harness.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-compose.ps1 ps
# Cleanup after QA: this pins `-p arsys-f0`; it does not remove anonymous data volumes.
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts\f0-compose.ps1 down
```

The lifecycle script always pins Compose project `arsys-f0` for `up`, `ps`, and `down`. Its isolated network is `arsys-f0_default`; the application Compose project and its default network are not selected. The F0 service uses Compose's project-scoped generated container name and publishes PostgreSQL only on loopback port 55440. The dedicated database is `arsys_f0_test`; credentials are synthetic and local-only. The harness pins one exact DSN: role `arsys_f0`, database `arsys_f0_test`, host `127.0.0.1`, port `55440`, and the synthetic local password from `compose.f0.yaml`. The PowerShell entrypoint rejects any caller-supplied URL that differs. The Go test independently validates the effective parsed pgx target before connecting or executing DDL; remote DNS/IPs, `localhost`, other ports, roles, passwords, and database names are rejected. It then creates/checks installed `vector` and executes a real pgvector distance query. No `down -v` command is provided, so anonymous data volumes are preserved.

`internal/testutil` provides a thread-safe manual clock, named counted fault injection, and a local scripted HTTP server with lossless request snapshots. The recorder has no fixed channel capacity; tests assert all 40 requests and their bodies/headers remain available. Repository fixtures under `testdata/repositories` are synthetic: `payments-api` contains two source revisions; `platform-monorepo` contains billing and ledger services plus a missing build mapping case. Fixture metadata also records stack-frame and infrastructure-error examples. No provider or external channel is contacted.

This harness checks PostgreSQL/pgvector availability and harness helpers. It does not claim product behavior coverage, provider quality, or a passed F0 gate. Add feature-level integration cases as implementation arrives.
