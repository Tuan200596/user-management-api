
param(
    [int]$Seconds = 120,
    [int]$IntervalSeconds = 2,
    [string]$Out = "perf\stats.csv"
)

$ErrorActionPreference = "Stop"

$outDir = Split-Path -Parent $Out
if ($outDir) {
    New-Item -ItemType Directory -Force -Path $outDir | Out-Null
}

"time,name,cpu,mem" | Set-Content -Encoding ascii $Out

$end = (Get-Date).AddSeconds($Seconds)

while ((Get-Date) -lt $end) {
    $t = (Get-Date).ToString("yyyy-MM-dd HH:mm:ss")

    docker stats --no-stream --format "{{.Name}},{{.CPUPerc}},{{.MemUsage}}" |
        ForEach-Object {
            "$t,$_" | Add-Content -Encoding ascii $Out
        }

    Start-Sleep -Seconds $IntervalSeconds
}

Write-Host "Xong. Ket qua: $Out"
