[Console]::OutputEncoding=$OutputEncoding=[Text.UTF8Encoding]::new($false)
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')

$packages = @(go list ./internal/services/... | Where-Object { $_ -notmatch '/mocks$' })
if ($LASTEXITCODE -or !$packages.Count) { throw 'No service packages' }
go test -count=1 '-coverprofile=coverage.out' @packages
if ($LASTEXITCODE) { throw 'Service tests failed' }
go tool cover '-html=coverage.out' -o coverage.html
if ($LASTEXITCODE) { throw 'Cannot create report' }

$blocks = Get-Content coverage.out | Select-Object -Skip 1
foreach ($package in $packages) {
    $total = 0
    $covered = 0
    foreach ($line in $blocks) {
        if (!$line.StartsWith("$package/")) { continue }
        $file, $size, $hits = $line -split ' '
        $total += [int]$size
        if ([long]$hits -gt 0) { $covered += [int]$size }
    }
    if (!$total -or $covered * 100 -lt $total * 90) { throw "$package below 90%" }
}
