# Run from any directory with PowerShell 7. No publishing or cloud deployment.
$ErrorActionPreference = 'Stop'
function Invoke-LocalCheck {
    param([string]$Program, [string[]]$Arguments)
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program $Arguments failed ($LASTEXITCODE)" }
}
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    $dirty = & gofmt -l cmd internal
    if ($LASTEXITCODE -or $dirty) { throw "Go formatting failed $dirty" }
    Invoke-LocalCheck go @('test','-count=1','./...')
    Invoke-LocalCheck go @('vet','./...')
    Invoke-LocalCheck python @('-B','-m','unittest','discover','-s','tests')
    Invoke-LocalCheck python @('-B','tests/replay.py')
    Invoke-LocalCheck go @('build','-o','bin/','./cmd/kubecheck')
    Invoke-LocalCheck go @('run','./cmd/kubecheck','report')
    $rows = @(Import-Csv reports/runs.csv)
    $providers = @($rows.provider | Sort-Object -Unique)
    foreach ($provider in $providers) {
        $preview = @(& "$PSScriptRoot/batch.ps1" -Repository example/preview -Provider $provider -Bot offline)
        $expected = @($rows | Where-Object { $_.provider -eq $provider -and $_.status -eq 'pending' -and !$_.raw })
        if ($preview.Count -ne $expected.Count) { throw "Unexpected preview count for $provider" }
    }
    foreach ($file in 'README.md','docs/LOCAL.md','docs/START-HERE.md','reports/dashboard.html','reports/RESULTS.md') {
        $dir = Split-Path -Parent (Resolve-Path $file).Path
        $links = [regex]::Matches((Get-Content $file -Raw),'(?:\]\(|href=")(?!https?://|#)([^")]+)')
        foreach ($link in $links) {
            $path = $link.Groups[1].Value.Split('#')[0]
            if (!(Test-Path -LiteralPath (Join-Path $dir $path))) { throw "Broken link in $file to $path" }
        }
    }
    Write-Output "Local checks passed for $($providers.Count) configured reviewers and $($rows.Count) ledger rows."
} finally {
    Pop-Location
}

