$ErrorActionPreference = 'Stop'

function Assert-Condition([bool]$Condition, [string]$Message) {
    if (-not $Condition) { throw $Message }
}

function Get-RepoName([string]$Service) {
    switch ($Service) {
        'payments-api' { return 'payments-api' }
        'billing' { return 'platform-monorepo' }
        'ledger' { return 'platform-monorepo' }
        'unknown-worker' { return 'platform-monorepo' }
        default { throw "No fixture repo mapping for service '$Service'" }
    }
}

function Get-RevisionRoot([string]$RepoName, [string]$Revision, [string]$RepositoriesDir) {
    if ($RepoName -eq 'payments-api') {
        $candidate = Join-Path (Join-Path $RepositoriesDir $RepoName) $Revision
    } elseif ($RepoName -eq 'platform-monorepo' -and $Revision -eq 'mono-2026-01') {
        $candidate = Join-Path $RepositoriesDir $RepoName
    } else {
        return $null
    }
    if (Test-Path -LiteralPath $candidate -PathType Container) { return (Resolve-Path -LiteralPath $candidate).Path }
    return $null
}

function Get-GoFunctionRange([string[]]$Lines, [string]$Symbol, [string]$RelativePath) {
    $escaped = [regex]::Escape($Symbol)
    $declPattern = '^\s*func(?:\s+\([^)]*\))?\s+' + $escaped + '\s*\('
    for ($i = 0; $i -lt $Lines.Count; $i++) {
        if ($Lines[$i] -match $declPattern) {
            $depth = 0
            $started = $false
            for ($j = $i; $j -lt $Lines.Count; $j++) {
                foreach ($ch in $Lines[$j].ToCharArray()) {
                    if ($ch -eq '{') { $depth++; $started = $true }
                    elseif ($ch -eq '}') { $depth-- }
                }
                if ($started -and $depth -eq 0) { return @{ Start = $i + 1; End = $j + 1 } }
            }
            throw "Unclosed Go function '$Symbol' in $RelativePath"
        }
    }
    return $null
}

function Assert-Evidence([object]$Evidence, [string]$RepoRoot, [string]$RevisionLabel, [string]$CaseId) {
    $relative = ([string]$Evidence.path).Replace('/', '\')
    $sourcePath = Join-Path $RepoRoot $relative
    Assert-Condition (Test-Path -LiteralPath $sourcePath -PathType Leaf) "$CaseId $RevisionLabel expected evidence file missing: $($Evidence.path)"
    $lines = @(Get-Content -LiteralPath $sourcePath -Encoding UTF8)
    $lineNumber = [int]$Evidence.line
    Assert-Condition ($lineNumber -ge 1 -and $lineNumber -le $lines.Count) "$CaseId $RevisionLabel evidence line $lineNumber outside $($Evidence.path) ($($lines.Count) lines)"

    if ($Evidence.PSObject.Properties.Name -contains 'quote') {
        $quoteLine = $lineNumber
        if ($Evidence.PSObject.Properties.Name -contains 'quote_line') { $quoteLine = [int]$Evidence.quote_line }
        Assert-Condition ($quoteLine -ge 1 -and $quoteLine -le $lines.Count) "$CaseId $RevisionLabel quote line outside $($Evidence.path)"
        Assert-Condition ($lines[$quoteLine - 1].Trim() -ceq [string]$Evidence.quote) "$CaseId $RevisionLabel quote mismatch at $($Evidence.path):$quoteLine; actual='$($lines[$quoteLine - 1].Trim())', expected='$($Evidence.quote)'"
    }

    if ($Evidence.PSObject.Properties.Name -contains 'key') {
        $keyName = ([string]$Evidence.key).Split('.')[-1]
        $pattern = '^\s*' + [regex]::Escape($keyName) + ':\s*(.*?)\s*$'
        Assert-Condition ($lines[$lineNumber - 1] -match $pattern) "$CaseId $RevisionLabel key '$keyName' not at $($Evidence.path):$lineNumber"
        if ($Evidence.PSObject.Properties.Name -contains 'value') {
            Assert-Condition ($Matches[1] -ceq [string]$Evidence.value) "$CaseId $RevisionLabel value mismatch for $($Evidence.key): actual='$($Matches[1])', expected='$($Evidence.value)'"
        }
    }

    if ($Evidence.PSObject.Properties.Name -contains 'symbol') {
        $symbol = [string]$Evidence.symbol
        $functionRange = Get-GoFunctionRange $lines $symbol $Evidence.path
        Assert-Condition ($null -ne $functionRange) "$CaseId $RevisionLabel symbol '$symbol' has no Go function declaration in $($Evidence.path)"
        Assert-Condition ($lineNumber -ge $functionRange.Start -and $lineNumber -le $functionRange.End) "$CaseId $RevisionLabel evidence line $lineNumber is outside '$symbol' function span $($functionRange.Start)-$($functionRange.End)"
    }
}

$root = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$repositoriesDir = Join-Path $root 'testdata\repositories'
$corpusPath = Join-Path $root 'testdata\corpus\held-out-v1.jsonl'
$fixturePath = Join-Path $repositoriesDir 'fixture.json'
$integrityPath = Join-Path $root 'testdata\corpus\manifest-v1.0.1.json'
$fixture = Get-Content -LiteralPath $fixturePath -Raw -Encoding UTF8 | ConvertFrom-Json
$integrity = Get-Content -LiteralPath $integrityPath -Raw -Encoding UTF8 | ConvertFrom-Json
$corpus = @(Get-Content -LiteralPath $corpusPath -Encoding UTF8 | ForEach-Object { $_ | ConvertFrom-Json })

Assert-Condition ($integrity.corpus_version -eq '1.0.1') 'Integrity manifest corpus_version must be 1.0.1'
Assert-Condition ($integrity.source_checkout_baseline -eq 'ac99e1e') 'Integrity manifest source baseline mismatch'
Assert-Condition ([string]$integrity.tuning_or_model_evaluation_usage -like 'none*') 'Integrity manifest must state that tuning/model evaluation usage is none'
Assert-Condition ($corpus.Count -eq 60) "Expected 60 corpus rows, found $($corpus.Count)"
Assert-Condition ((@($corpus.case_id | Sort-Object -Unique)).Count -eq 60) 'Case IDs are not unique'
$expectedCounts = @{ stack_trace_known = 20; no_stack_known = 10; dependency_config = 10; insufficient_or_mismatch = 10; resilience_replay_overload = 10 }
foreach ($category in $expectedCounts.Keys) {
    $actual = @($corpus | Where-Object category -eq $category).Count
    Assert-Condition ($actual -eq $expectedCounts[$category]) "Category '$category' expected $($expectedCounts[$category]), found $actual"
}

# Validate every declared fixture anchor against the actual source tree.
foreach ($repo in $fixture.repositories) {
    foreach ($revisionProperty in $repo.source_anchors.PSObject.Properties) {
        $revision = $revisionProperty.Name
        $revisionRoot = Get-RevisionRoot $repo.name $revision $repositoriesDir
        Assert-Condition ($null -ne $revisionRoot) "Manifest revision '$($repo.name)/$revision' does not exist on disk"
        foreach ($anchor in $revisionProperty.Value) {
            $relative = ([string]$anchor.path).Replace('/', '\')
            $sourcePath = Join-Path $revisionRoot $relative
            if (($anchor.PSObject.Properties.Name -contains 'physical_file_exists') -and -not $anchor.physical_file_exists) {
                Assert-Condition (-not (Test-Path -LiteralPath $sourcePath)) "Manifest says missing file exists: $($repo.name)/$revision/$($anchor.path)"
                Assert-Condition ($anchor.mapping -eq 'missing') "Missing physical anchor lacks explicit missing mapping: $($anchor.path)"
                continue
            }
            Assert-Condition (Test-Path -LiteralPath $sourcePath -PathType Leaf) "Manifest anchor file missing: $($repo.name)/$revision/$($anchor.path)"
            $lines = @(Get-Content -LiteralPath $sourcePath -Encoding UTF8)
            $startLine = if ($anchor.PSObject.Properties.Name -contains 'start_line') { [int]$anchor.start_line } else { [int]$anchor.line }
            $endLine = if ($anchor.PSObject.Properties.Name -contains 'end_line') { [int]$anchor.end_line } else { [int]$anchor.line }
            Assert-Condition ($startLine -ge 1 -and $startLine -le $endLine -and $endLine -le $lines.Count) "Manifest line range invalid: $($anchor.path):$startLine-$endLine"
            if ($anchor.PSObject.Properties.Name -contains 'quote') {
                $quoteLine = if ($anchor.PSObject.Properties.Name -contains 'quote_line') { [int]$anchor.quote_line } else { [int]$anchor.line }
                Assert-Condition ($quoteLine -ge $startLine -and $quoteLine -le $endLine) "Manifest quote line outside range: $($anchor.path):$quoteLine"
                Assert-Condition ($lines[$quoteLine - 1].Trim() -ceq [string]$anchor.quote) "Manifest quote mismatch: $($anchor.path):$quoteLine"
            }
            if ($anchor.PSObject.Properties.Name -contains 'key') {
                $keyName = ([string]$anchor.key).Split('.')[-1]
                $pattern = '^\s*' + [regex]::Escape($keyName) + ':\s*(.*?)\s*$'
                Assert-Condition ($lines[[int]$anchor.line - 1] -match $pattern) "Manifest key missing at $($anchor.path):$($anchor.line)"
                Assert-Condition ($Matches[1] -ceq [string]$anchor.value) "Manifest config value mismatch for $($anchor.key)"
            }
            if ($anchor.PSObject.Properties.Name -contains 'symbol') {
                $symbol = [string]$anchor.symbol
                if ([IO.Path]::GetExtension($sourcePath) -eq '.go') {
                    if ($anchor.PSObject.Properties.Name -contains 'start_line') {
                        $functionRange = Get-GoFunctionRange $lines $symbol $anchor.path
                        Assert-Condition ($null -ne $functionRange) "Manifest Go symbol '$symbol' not found in $($anchor.path)"
                        Assert-Condition ($functionRange.Start -eq $startLine -and $functionRange.End -eq $endLine) "Manifest function span mismatch for '$symbol' in $($anchor.path): actual $($functionRange.Start)-$($functionRange.End), expected $startLine-$endLine"
                    } else {
                        Assert-Condition ($lines[$startLine - 1] -match [regex]::Escape($symbol)) "Manifest Go symbol '$symbol' not at $($anchor.path):$startLine"
                    }
                } else {
                    Assert-Condition ($lines[$startLine - 1] -match [regex]::Escape($symbol)) "Manifest symbol '$symbol' not at $($anchor.path):$startLine"
                }
            }
        }
    }
}

# Validate every declared stack frame in fixture metadata against each physical revision.
foreach ($repo in $fixture.repositories) {
    foreach ($frame in $repo.frames) {
        foreach ($revision in $repo.commits) {
            $revisionRoot = Get-RevisionRoot $repo.name $revision $repositoriesDir
            Assert-Condition ($null -ne $revisionRoot) "Fixture commit '$($repo.name)/$revision' has no physical source tree"
            $relative = ([string]$frame.path).Replace('/', '\')
            $sourcePath = Join-Path $revisionRoot $relative
            if ($frame.PSObject.Properties.Name -contains 'mapping' -and $frame.mapping -eq 'missing') {
                Assert-Condition (-not (Test-Path -LiteralPath $sourcePath)) "Fixture mapping is marked missing but physical path exists: $($frame.path)"
                continue
            }
            Assert-Condition (Test-Path -LiteralPath $sourcePath -PathType Leaf) "Fixture stack frame path missing: $($repo.name)/$revision/$($frame.path)"
            $lines = @(Get-Content -LiteralPath $sourcePath -Encoding UTF8)
            $lineNumber = [int]$frame.line
            Assert-Condition ($lineNumber -ge 1 -and $lineNumber -le $lines.Count) "Fixture stack frame out of range: $($frame.path):$lineNumber"
            if ($frame.PSObject.Properties.Name -contains 'symbol') {
                $symbol = [string]$frame.symbol
                $functionRange = Get-GoFunctionRange $lines $symbol $frame.path
                Assert-Condition ($null -ne $functionRange -and $functionRange.Start -eq $lineNumber) "Fixture frame symbol '$symbol' does not start at declared line $lineNumber in $($frame.path)"
            }
        }
    }
}

# Validate case revisions, every expected evidence assertion, and stack locations.
foreach ($case in $corpus) {
    $repoName = Get-RepoName $case.service
    $repoMetadata = $fixture.repositories | Where-Object name -eq $repoName | Select-Object -First 1
    Assert-Condition ($null -ne $repoMetadata) "$($case.case_id) has no repository in fixture manifest"
    $revisionRoot = Get-RevisionRoot $repoName $case.revision $repositoriesDir
    if ($null -eq $revisionRoot) {
        Assert-Condition ($case.expected.ground_truth -eq 'version_mismatch') "$($case.case_id) uses unavailable revision '$($case.revision)' without version_mismatch label"
    }
    $evidenceItems = @()
    if ($case.expected.PSObject.Properties.Name -contains 'evidence') { $evidenceItems = @($case.expected.evidence) }
    foreach ($evidence in $evidenceItems) {
        Assert-Condition ($null -ne $revisionRoot) "$($case.case_id) expected evidence for unavailable revision '$($case.revision)'"
        Assert-Evidence $evidence $revisionRoot $case.revision $case.case_id
        $anchors = $repoMetadata.source_anchors.PSObject.Properties[$case.revision].Value
        $matchedAnchor = $false
        foreach ($anchor in $anchors) {
            if ($anchor.path -ne $evidence.path) { continue }
            $anchorStart = if ($anchor.PSObject.Properties.Name -contains 'start_line') { [int]$anchor.start_line } else { [int]$anchor.line }
            $anchorEnd = if ($anchor.PSObject.Properties.Name -contains 'end_line') { [int]$anchor.end_line } else { [int]$anchor.line }
            if ([int]$evidence.line -lt $anchorStart -or [int]$evidence.line -gt $anchorEnd) { continue }
            $matchedAnchor = $true
            break
        }
        Assert-Condition $matchedAnchor "$($case.case_id) evidence not represented by fixture source_anchors: $($evidence.path):$($evidence.line)"
    }

    if ($case.input.PSObject.Properties.Name -contains 'stack') {
        $stackMatches = [regex]::Matches([string]$case.input.stack, '([A-Za-z0-9_./-]+\.go):(\d+)')
        foreach ($match in $stackMatches) {
            $relative = $match.Groups[1].Value.Replace('/', '\')
            $lineNumber = [int]$match.Groups[2].Value
            if ($null -eq $revisionRoot) { continue }
            $sourcePath = Join-Path $revisionRoot $relative
            if (Test-Path -LiteralPath $sourcePath -PathType Leaf) {
                $lineCount = @(Get-Content -LiteralPath $sourcePath -Encoding UTF8).Count
                Assert-Condition ($lineNumber -ge 1 -and $lineNumber -le $lineCount) "$($case.case_id) stack line out of range: $relative`:$lineNumber"
            } else {
                Assert-Condition ($case.expected.ground_truth -in @('insufficient_ground_truth','version_mismatch')) "$($case.case_id) cites absent stack source '$relative' but is labeled $($case.expected.ground_truth)"
            }
        }
    }
}

$counts = $corpus | Group-Object category | Sort-Object Name | ForEach-Object { '{0}={1}' -f $_.Name, $_.Count }
$filesToHash = @(
    'testdata/corpus/held-out-v1.jsonl',
    'testdata/repositories/fixture.json',
    'testdata/repositories/payments-api/v1.4.0/internal/payment/charge.go',
    'testdata/repositories/payments-api/v1.4.0/config/database.yaml',
    'testdata/repositories/payments-api/v1.4.1/internal/payment/charge.go',
    'testdata/repositories/payments-api/v1.4.1/config/database.yaml',
    'testdata/repositories/platform-monorepo/services/billing/handler.go',
    'testdata/repositories/platform-monorepo/services/ledger/writer.go',
    'docs/f0/corpus-contract.md',
    'docs/f0/validate-heldout-corpus.ps1'
)
Write-Output "Validated $($corpus.Count) unique held-out rows; distribution: $($counts -join ', ')"
foreach ($relativePath in $filesToHash) {
    $path = Join-Path $root ($relativePath.Replace('/', '\'))
    Assert-Condition (Test-Path -LiteralPath $path -PathType Leaf) "Hash input missing: $relativePath"
    $hash = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()
    $declaredProperty = $integrity.files_sha256.PSObject.Properties[$relativePath]
    Assert-Condition ($null -ne $declaredProperty) "Integrity manifest lacks hash for $relativePath"
    Assert-Condition ($declaredProperty.Value -eq $hash) "Integrity hash mismatch for ${relativePath}: manifest=$($declaredProperty.Value), actual=$hash"
    if ($relativePath -eq 'testdata/corpus/held-out-v1.jsonl') {
        Assert-Condition ($integrity.corpus_sha256 -eq $hash) 'Integrity manifest corpus_sha256 does not match JSONL'
    }
    Write-Output "SHA256 $hash  $relativePath"
}
Write-Output 'All fixture manifest anchors, corpus evidence files/ranges/symbols/quotes/config values, revision labels, and stack frame lines match the checked-out fixture tree.'
