param(
    [Parameter(Position = 0)]
    [ValidateSet('up', 'down', 'ps')]
    [string] $Action = 'ps'
)

$ErrorActionPreference = 'Stop'
$project = 'arsys-f0'
$composeFile = Join-Path $PSScriptRoot '..\compose.f0.yaml'
$composeFile = (Resolve-Path -LiteralPath $composeFile).Path

switch ($Action) {
    'up'   { & docker compose -p $project -f $composeFile up -d --wait }
    'down' { & docker compose -p $project -f $composeFile down }
    'ps'   { & docker compose -p $project -f $composeFile ps }
}
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
