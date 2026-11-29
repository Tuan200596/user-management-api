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

function Get-DockerCpuMemory {
    $result = [ordered]@{
        api_cpu_pct = $null; api_mem_pct = $null; api_mem_usage = $null
        db_cpu_pct = $null; db_mem_pct = $null; db_mem_usage = $null
        docker_stats_raw = $null
    }
    try {
        $lines = @(& docker stats --no-stream --format '{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}' 2>$null)
        if ($LASTEXITCODE -ne 0) { return [pscustomobject]$result }
        $result.docker_stats_raw = ($lines -join ';')
        foreach ($line in $lines) {
            $p = $line -split '\|', 4
            if ($p.Count -lt 4) { continue }
            $name = $p[0].ToLowerInvariant()
            if ($name -match '(^|[-_])api([-_]|$)') {
                $result.api_cpu_pct = [double](($p[1] -replace '%','').Trim())
                $result.api_mem_usage = $p[2]
                $result.api_mem_pct = [double](($p[3] -replace '%','').Trim())
            } elseif ($name -match '(^|[-_])(db|postgres|postgresql)([-_]|$)') {
                $result.db_cpu_pct = [double](($p[1] -replace '%','').Trim())
                $result.db_mem_usage = $p[2]
                $result.db_mem_pct = [double](($p[3] -replace '%','').Trim())
            }
        }
    } catch {}
    return [pscustomobject]$result
}

function Get-DbWaitSummary {
    $sql = "SELECT COALESCE(state,'') || '|' || COALESCE(wait_event_type,'') || '|' || COALESCE(wait_event,'') || '|' || COUNT(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() GROUP BY state, wait_event_type, wait_event ORDER BY COUNT(*) DESC;"
    try {
        $lines = & docker compose -f $ComposeFile --env-file $EnvFile exec -T db psql -U root -d project-shopping-cart -At -c $sql 2>$null
        if ($LASTEXITCODE -ne 0) { return "DB_QUERY_ERROR" }
        $parts = @($lines | Where-Object { $_ -match '\|' })
        if ($parts.Count -eq 0) { return "none" }
        return ($parts -join ";")
    } catch { return "DB_QUERY_ERROR" }
}

function Get-DbTopQueries {
    # Cumulative pg_stat_statements totals; compare adjacent CSV samples to estimate interval deltas.
    $sql = "SELECT queryid::text || ':' || calls::text || ':' || ROUND(mean_exec_time::numeric,2)::text || ':' || ROUND(total_exec_time::numeric,1)::text || ':' || LEFT(REGEXP_REPLACE(query, '[[:space:]]+', ' ', 'g'),120) FROM pg_stat_statements WHERE dbid=(SELECT oid FROM pg_database WHERE datname=current_database()) ORDER BY total_exec_time DESC LIMIT 3;"
    try {
        $lines = & docker compose -f $ComposeFile --env-file $EnvFile exec -T db psql -U root -d project-shopping-cart -At -c $sql 2>$null
        if ($LASTEXITCODE -ne 0) { return "DB_QUERY_STATS_ERROR" }
        $parts = @($lines | Where-Object { $_ -and $_.Trim() })
        if ($parts.Count -eq 0) { return "none" }
        return ($parts -join ' || ')
    } catch { return "DB_QUERY_STATS_ERROR" }
}

function Get-SampleRow {
    $cpu = Get-DockerCpuMemory
    $acquireRate = Get-PromValue 'rate(db_pool_acquire_total[1m])'
    $acquireSecondsRate = Get-PromValue 'rate(db_pool_acquire_duration_seconds_total[1m])'
    $avgAcquireMs = $null
    if ($null -ne $acquireRate -and $acquireRate -gt 0 -and $null -ne $acquireSecondsRate) {
        # Average time per Acquire over the rolling 1-minute window, in milliseconds.
        $avgAcquireMs = 1000.0 * $acquireSecondsRate / $acquireRate
    }

    return [pscustomobject]@{
        timestamp = (Get-Date).ToString('o')
        rate_target = $Rate
        api_cpu_pct = $cpu.api_cpu_pct
        api_mem_pct = $cpu.api_mem_pct
        api_mem_usage = $cpu.api_mem_usage
        db_cpu_pct = $cpu.db_cpu_pct
        db_mem_pct = $cpu.db_mem_pct
        db_mem_usage = $cpu.db_mem_usage
        pool_acquired = Get-PromValue 'db_pool_acquired_connections'
        pool_idle = Get-PromValue 'db_pool_idle_connections'
        pool_total = Get-PromValue 'db_pool_total_connections'
        pool_max = Get-PromValue 'db_pool_max_connections'
        pool_waits_per_sec = Get-PromValue 'rate(db_pool_empty_acquire_total[1m])'
        pool_acquire_rate_per_sec = $acquireRate
        pool_acquire_seconds_per_sec = $acquireSecondsRate
        pool_avg_acquire_ms = $avgAcquireMs
        db_wait_summary = Get-DbWaitSummary
        db_top_queries_cumulative = Get-DbTopQueries
        docker_stats_raw = $cpu.docker_stats_raw
    }
}

Write-Host "Output folder: $outDir"
Write-Host "Sampling Docker CPU/memory, Prometheus pool metrics, and PostgreSQL every $SampleSeconds seconds."
Write-Host "Starting k6 benchmark at RATE=$Rate ..."

$k6Args = @(
    'compose', '-f', $ComposeFile, '--env-file', $EnvFile,
    '--profile', 'load', 'run', '--rm', '--no-deps', 'k6',
    'run', '-e', "RATE=$Rate", $K6Script
)
$k6 = Start-Process -FilePath 'docker' -ArgumentList $k6Args -NoNewWindow -PassThru `
    -RedirectStandardOutput $k6Path -RedirectStandardError "$k6Path.err"

$rows = [System.Collections.Generic.List[object]]::new()
while (-not $k6.HasExited) {
    $row = Get-SampleRow
    $rows.Add($row)
    Write-Host ("{0} | CPU api={1}% db={2}% | pool acquired={3}, idle={4}, total={5}/{6}, waits/s={7}, avgAcquire={8}ms | DB={9}" -f `
        $row.timestamp, $row.api_cpu_pct, $row.db_cpu_pct, $row.pool_acquired, $row.pool_idle, $row.pool_total, $row.pool_max, $row.pool_waits_per_sec, $row.pool_avg_acquire_ms, $row.db_wait_summary)
    Start-Sleep -Seconds $SampleSeconds
    $k6.Refresh()
}

$rows.Add((Get-SampleRow))
$rows | Export-Csv -NoTypeInformation -Encoding UTF8 -Path $csvPath
Write-Host ''
Write-Host "k6 exit code: $($k6.ExitCode)"
Write-Host "Metrics CSV: $csvPath"
Write-Host "k6 stdout:   $k6Path"
Write-Host "k6 stderr:   $k6Path.err"
Write-Host 'Notes: pool_avg_acquire_ms is rolling average Acquire duration, not connection hold duration.'
Write-Host 'db_top_queries_cumulative contains cumulative pg_stat_statements values; compare adjacent samples for interval changes.'
Write-Host 'Null CPU fields mean Docker container names did not match api/db patterns or docker stats failed; inspect docker_stats_raw.'
