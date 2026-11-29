
param(
    [int[]]$Replicas = @(1, 2, 3),
    [int[]]$Rates = @(500, 1000, 1500),

    [ValidateRange(0, 300)]
    [int]$Cooldown = 15
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$compose = @(
    "-p", "user-management-api",
    "-f", "docker-compose.perf.yml",
    "--env-file", ".env.perf"
)

$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"

$resultDir = Join-Path $root "perf\results\$timestamp"

New-Item -ItemType Directory `
    -Force `
    -Path $resultDir | Out-Null

$results = @()
$totalRuns = $Replicas.Count * $Rates.Count
$currentRun = 0

function Set-ApiReplicas {
    param([int]$Count)

    Write-Host ""
    Write-Host "Scaling API to $Count replicas..." `
        -ForegroundColor Cyan

    docker compose @compose up -d `
        --no-build `
        --no-deps `
        --scale "api=$Count" api

    if ($LASTEXITCODE -ne 0) {
        throw "Failed to scale API"
    }

    $ready = $false

    for ($attempt = 0; $attempt -lt 30; $attempt++) {

        $containers = @(
            docker compose @compose ps -q api
        )

        $running = 0

        foreach ($id in $containers) {
            $state = docker inspect `
                --format '{{.State.Running}}' $id

            if ($state -eq "true") {
                $running++
            }
        }

        if ($running -eq $Count) {
            $ready = $true
            break
        }

        Start-Sleep -Seconds 2
    }

    if (-not $ready) {
        throw "API replicas did not start"
    }

    # Refresh Nginx upstream connections after scaling.
    docker compose @compose restart nginx

    if ($LASTEXITCODE -ne 0) {
        throw "Failed to restart Nginx"
    }

    Start-Sleep -Seconds 10

    Write-Host "$Count API containers are running." `
        -ForegroundColor Green
}

function Round-Metric {
    param($Value)

    if ($null -eq $Value) {
        return $null
    }

    return [math]::Round([double]$Value, 2)
}

foreach ($count in $Replicas) {
    if ($count -lt 1 -or $count -gt 10) {
        throw "Invalid replica count: $count"
    }
}

foreach ($rate in $Rates) {
    if ($rate -lt 1 -or $rate -gt 10000) {
        throw "Invalid target rate: $rate"
    }
}

foreach ($file in @(
    ".env.perf",
    "perf\k6\uuids.json",
    "perf\k6\cursors.json",
    "perf\k6\read-keyset-mix.js"
)) {
    if (-not (Test-Path $file)) {
        throw "Missing required file: $file"
    }
}

Write-Host ""
Write-Host "========================================"
Write-Host " AUTOMATED SCALING BENCHMARK"
Write-Host "========================================"
Write-Host "Replicas : $($Replicas -join ', ')"
Write-Host "Rates    : $($Rates -join ', ')"
Write-Host "Runs     : $totalRuns"
Write-Host "Results  : $resultDir"
Write-Host ""

try {

    foreach ($count in $Replicas) {

        Set-ApiReplicas -Count $count

        foreach ($rate in $Rates) {

            $currentRun++

            $runName = "replica-${count}-rate-${rate}"
            $jsonPath = Join-Path $resultDir "$runName.json"
            $logPath = Join-Path $resultDir "$runName.log"

            Write-Host ""
            Write-Host "========================================"
            Write-Host "RUN $currentRun / $totalRuns"
            Write-Host "Replicas: $count | Target rate: $rate"
            Write-Host "========================================"

            $previousPreference = $ErrorActionPreference

            try {
                $ErrorActionPreference = "Continue"

                docker compose @compose --profile load run `
                    --rm `
                    --no-deps `
                    -v "${resultDir}:/results" `
                    -e "RATE=$rate" `
                    -e "BASE_URL=http://nginx" `
                    k6 run --quiet `
                    "--summary-export=/results/$runName.json" `
                    /scripts/read-keyset-mix.js 2>&1 |
                    Tee-Object -FilePath $logPath

                $exitCode = $LASTEXITCODE
            }
            finally {
                $ErrorActionPreference = $previousPreference
            }

            $status = "INVALID"
            $actualRps = $null
            $avg = $null
            $p95 = $null
            $p99 = $null
            $errorRate = $null
            $checks = $null
            $dropped = $null
            $requests = $null
            $iterations = $null

            if (Test-Path $jsonPath) {

                $summary = Get-Content $jsonPath -Raw |
                    ConvertFrom-Json

                $m = $summary.metrics

                $requests = $m.http_reqs.count
                $iterations = $m.iterations.count

                $actualRps = Round-Metric `
                    $m.http_reqs.rate

                $avg = Round-Metric `
                    $m.http_req_duration.avg

                $p95 = Round-Metric `
                    $m.http_req_duration.'p(95)'

                $p99 = Round-Metric `
                    $m.http_req_duration.'p(99)'

                if ($null -ne $m.http_req_failed.value) {
                    $errorRate = Round-Metric (
                        $m.http_req_failed.value * 100
                    )
                }

                if ($null -ne $m.checks.value) {
                    $checks = Round-Metric (
                        $m.checks.value * 100
                    )
                }

                $dropped = 0

                if ($null -ne $m.dropped_iterations) {
                    $dropped = $m.dropped_iterations.count
                }

                # Every iteration should send one HTTP request.
                # Setup also sends one login request.
                $valid = (
                    $null -ne $requests -and
                    $null -ne $iterations -and
                    $iterations -gt 0 -and
                    $requests -ge $iterations -and
                    $null -ne $p95 -and
                    $null -ne $checks
                )

                if ($valid) {
                    if ($exitCode -eq 0) {
                        $status = "PASS"
                    }
                    elseif ($exitCode -eq 99) {
                        $status = "THRESHOLD_FAILED"
                    }
                }
            }

            $results += [PSCustomObject]@{
                Replicas       = $count
                TargetRate     = $rate
                ActualRPS      = $actualRps
                Requests       = $requests
                Iterations     = $iterations
                Avg_ms         = $avg
                P95_ms         = $p95
                P99_ms         = $p99
                ErrorRate_pct  = $errorRate
                Checks_pct     = $checks
                Dropped        = $dropped
                ExitCode       = $exitCode
                Status         = $status
            }

            # Save partial results after every run.
            $results | Export-Csv `
                -Path (Join-Path $resultDir "summary.csv") `
                -NoTypeInformation `
                -Encoding UTF8

            Write-Host ""
            Write-Host "Run status: $status"

            if ($status -eq "INVALID") {
                throw "Invalid benchmark. Review $logPath"
            }

            if ($currentRun -lt $totalRuns) {
                Write-Host "Cooldown: $Cooldown seconds"

                Start-Sleep -Seconds $Cooldown
            }
        }
    }
}
finally {

    Write-Host ""
    Write-Host "Restoring API to one replica..."

    try {
        Set-ApiReplicas -Count 1
    }
    catch {
        Write-Warning "Automatic replica restore failed."
    }

    Write-Host ""
    Write-Host "========================================"
    Write-Host " BENCHMARK SUMMARY"
    Write-Host "========================================"

    $results | Format-Table `
        Replicas, TargetRate, ActualRPS, `
        Avg_ms, P95_ms, P99_ms, `
        ErrorRate_pct, Checks_pct, `
        Dropped, Status -AutoSize

    Write-Host ""
    Write-Host "Results directory: $resultDir"
    Write-Host "Summary: $resultDir\summary.csv"
}
