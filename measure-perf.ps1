param(
    [int]$Rate = 3600,
    [int]$SampleSeconds = 5,
    [string]$PrometheusUrl = "http://localhost:9090",
    [string]$ComposeFile = "docker-compose.perf.yml",
    [string]$EnvFile = ".env.perf",
    [string]$K6Script = "/scripts/read-slo.js"
)

$ErrorActionPreference = "Continue"
$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
$outDir = Join-Path (Get-Location) "perf-results"
New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$csvPath = Join-Path $outDir "perf-metrics-$stamp.csv"
$k6Path = Join-Path $outDir "k6-output-$stamp.txt"

function Get-PromValue([string]$Metric) {
    try {
        $encoded = [uri]::EscapeDataString($Metric)
        $r = Invoke-RestMethod -Uri "$PrometheusUrl/api/v1/query?query=$encoded" -TimeoutSec 3
        if ($r.status -eq "success" -and $r.data.result.Count -gt 0) {
            return [double]$r.data.result[0].value[1]
        }
    } catch {}
    return $null
}

function Get-DbWaitSummary {
    $sql = "SELECT COALESCE(state,'') || '|' || COALESCE(wait_event_type,'') || '|' || COALESCE(wait_event,'') || '|' || COUNT(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() GROUP BY state, wait_event_type, wait_event ORDER BY COUNT(*) DESC;"
    try {
        $lines = & docker compose -f $ComposeFile --env-file $EnvFile exec -T db psql -U root -d project-shopping-cart -At -c $sql 2>$null
        if ($LASTEXITCODE -ne 0) { return "DB_QUERY_ERROR" }
        $parts = @($lines | Where-Object { $_ -match '\|' })
        if ($parts.Count -eq 0) { return "none" }
        return ($parts -join ";")
    } catch {
        return "DB_QUERY_ERROR"
    }
}

Write-Host "Output folder: $outDir"
Write-Host "Sampling Prometheus + PostgreSQL every $SampleSeconds seconds."
Write-Host "Starting k6 benchmark at RATE=$Rate ..."

$k6Args = @(
    "compose", "-f", $ComposeFile, "--env-file", $EnvFile,
    "--profile", "load", "run", "--rm", "--no-deps", "k6",
    "run", "-e", "RATE=$Rate", $K6Script
)
$k6 = Start-Process -FilePath "docker" -ArgumentList $k6Args -NoNewWindow -PassThru `
    -RedirectStandardOutput $k6Path -RedirectStandardError "$k6Path.err"

$rows = [System.Collections.Generic.List[object]]::new()
while (-not $k6.HasExited) {
    $row = [pscustomobject]@{
        timestamp = (Get-Date).ToString("o")
        rate_target = $Rate
        pool_acquired = Get-PromValue "db_pool_acquired_connections"
        pool_idle = Get-PromValue "db_pool_idle_connections"
        pool_total = Get-PromValue "db_pool_total_connections"
        pool_max = Get-PromValue "db_pool_max_connections"
        pool_waits_per_sec = Get-PromValue "rate(db_pool_empty_acquire_total[1m])"
        pool_acquire_seconds_per_sec = Get-PromValue "rate(db_pool_acquire_duration_seconds_total[1m])"
        db_wait_summary = Get-DbWaitSummary
    }
    $rows.Add($row)
    Write-Host ("{0} | pool acquired={1}, idle={2}, total={3}, waits/s={4} | DB={5}" -f `
        $row.timestamp, $row.pool_acquired, $row.pool_idle, $row.pool_total, $row.pool_waits_per_sec, $row.db_wait_summary)
    Start-Sleep -Seconds $SampleSeconds
    $k6.Refresh()
}

$rows.Add([pscustomobject]@{
    timestamp = (Get-Date).ToString("o")
    rate_target = $Rate
    pool_acquired = Get-PromValue "db_pool_acquired_connections"
    pool_idle = Get-PromValue "db_pool_idle_connections"
    pool_total = Get-PromValue "db_pool_total_connections"
    pool_max = Get-PromValue "db_pool_max_connections"
    pool_waits_per_sec = Get-PromValue "rate(db_pool_empty_acquire_total[1m])"
    pool_acquire_seconds_per_sec = Get-PromValue "rate(db_pool_acquire_duration_seconds_total[1m])"
    db_wait_summary = Get-DbWaitSummary
})

$rows | Export-Csv -NoTypeInformation -Encoding UTF8 -Path $csvPath
Write-Host ""
Write-Host "k6 exit code: $($k6.ExitCode)"
Write-Host "Metrics CSV: $csvPath"
Write-Host "k6 stdout:   $k6Path"
Write-Host "k6 stderr:   $k6Path.err"
Write-Host "Null Prometheus values mean metric/query was unavailable; confirm metric names if repeated."
