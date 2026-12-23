param([string]$BaseUrl='http://127.0.0.1:18081/api/v1', [string]$Seed='1k4q')
[Console]::OutputEncoding=$OutputEncoding=[Text.UTF8Encoding]::new($false)
$ErrorActionPreference='Stop'
$item = (Invoke-RestMethod "$BaseUrl/items" -TimeoutSec 10).items | Where-Object seed -eq $Seed
if (!$item) { throw "Unknown seed $Seed" }
$body = @{items=@(@{id=$Seed;limit=5})} | ConvertTo-Json -Depth 4
$job = Invoke-RestMethod "$BaseUrl/history/collect" -Method Post -Body $body -ContentType application/json -TimeoutSec 25
$uri = "$BaseUrl/history/collect/$($job.requestId)"
Write-Host $uri
$deadline = (Get-Date).AddMinutes(3)
do {
    Start-Sleep -Seconds 2
    $task = (Invoke-RestMethod $uri -TimeoutSec 10).items[0]
    if ($task.status -eq 'failed') { throw $task.error }
    if ($task.status -eq 'completed') {
        if ($task.id -ne $Seed -or $task.received -lt 1) { throw 'No sales returned for this seed' }
        $rows = (Invoke-RestMethod "$BaseUrl/items/$($item.id)/history?limit=5" -TimeoutSec 10).records
        if (!$rows -or ($rows | Group-Object time | Where-Object Count -gt 1)) { throw 'Missing or duplicate timestamps' }
        $rows
        return
    }
} while ((Get-Date) -lt $deadline)
throw "Timeout waiting for $uri"
