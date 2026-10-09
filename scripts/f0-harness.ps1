$ErrorActionPreference = 'Stop'
if (-not $env:GOCACHE) { $env:GOCACHE = Join-Path $env:TEMP 'arsys-f0-harness-gocache' }
$expectedDatabaseUrl = 'postgres://arsys_f0:arsys_f0_local_only@127.0.0.1:55440/arsys_f0_test?sslmode=disable'
if ($env:ARSYS_F0_TEST_DATABASE_URL -and $env:ARSYS_F0_TEST_DATABASE_URL -cne $expectedDatabaseUrl) { throw 'Refusing any database URL except the dedicated loopback F0 endpoint.' }
$env:ARSYS_F0_TEST_DATABASE_URL = $expectedDatabaseUrl
& go test ./internal/testutil -count=1 -v
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
