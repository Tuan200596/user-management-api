param(
    [ValidateRange(1,10)][int]$Replicas = 1,
    [ValidateRange(1,10000)][int]$Rate = 600,
    [string]$Label = "benchmark"
)

$ErrorActionPreference = "Continue"

$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$compose = @("-f", "docker-compose.perf.yml", "--env-file", ".env.perf")
$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$runName = "$Label-${Replicas}api-${Rate}rps-$timestamp"
$resultDir = "perf\results"
New-Item -ItemType Directory -Force -Path $resultDir | Out-Null

Write-Host "=== Benchmark: $runName ==="
Write-Host "Scaling API to $Replicas replicas..."

docker compose @compose up -d --no-build --scale "api=$Replicas" api
if ($LASTEXITCODE -ne 0) { throw "Failed to scale API" }

Start-Sleep -Seconds 8

$statsPath = Join-Path $resultDir "$runName-stats.csv"
$logPath = Join-Path $resultDir "$runName-k6.log"

Write-Host "Starting CPU/RAM monitoring..."
$monitor = Start-Process powershell.exe -ArgumentList @(
    "-NoProfile",
    "-ExecutionPolicy", "Bypass",
    "-File", "`"$PSScriptRoot\stats.ps1`"",
    "-Seconds", "115",
    "-Out", "`"$statsPath`""
) -PassThru -WindowStyle Hidden

try {
    Write-Host "Starting k6..."
    docker compose @compose --profile load run --rm --no-deps `
        -e BASE_URL=http://nginx `
        -e PROFILE=steady `
        -e "RATE=$Rate" `
        k6 run /scripts/read-keyset-mix.js 2>&1 |
        Tee-Object -FilePath $logPath

    Write-Host "k6 exit code: $LASTEXITCODE"
}
finally {
    Wait-Process -Id $monitor.Id -ErrorAction SilentlyContinue
}

Write-Host "=== FINISHED ==="
Write-Host "K6:   $logPath"
Write-Host "Stats: $statsPath"
