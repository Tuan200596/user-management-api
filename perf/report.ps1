param([string]$Tag = "1")
$f = @("compose","-f","docker-compose.perf.yml","--env-file",".env.perf")

"=== 1. Dong thoi gian ben trong app (moi dong cach nhau 5 giay) ==="
$end = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$start = $end - 21600
function Q($q) { (Invoke-RestMethod "http://localhost:9090/api/v1/query_range?query=$([uri]::EscapeDataString($q))&start=$start&end=$end&step=5").data.result[0].values }
$rows = @{}
foreach ($v in (Q 'sum(rate(http_requests_total{job="api"}[10s]))')) { $k = [int]$v[0]; $rows[$k] = [pscustomobject]@{ t = $k; gio = [DateTimeOffset]::FromUnixTimeSeconds($k).ToLocalTime().ToString('HH:mm:ss'); rps = [math]::Round([double]$v[1],0); p95_ms = $null; dang_xu_ly = $null } }
foreach ($v in (Q 'histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket{job="api"}[10s])))')) { $k = [int]$v[0]; if ($rows.ContainsKey($k) -and $v[1] -ne 'NaN') { $rows[$k].p95_ms = [math]::Round([double]$v[1]*1000,0) } }
foreach ($v in (Q 'http_requests_in_flight{job="api"}')) { $k = [int]$v[0]; if ($rows.ContainsKey($k)) { $rows[$k].dang_xu_ly = $v[1] } }
"So diem du lieu: $($rows.Count)"
$rows.Values | Where-Object { $_.rps -gt 100 } | Sort-Object t | Select-Object -Last 20 | Select-Object gio, rps, p95_ms, dang_xu_ly | Format-Table -AutoSize

"=== 2. CPU trung binh luc co tai ==="
$d = Import-Csv "perf\stats-steady-$Tag.csv" | ForEach-Object { [pscustomobject]@{ t=$_.time; name=$_.name; cpu=[double]($_.cpu -replace '%','') } }
$load = $d | Where-Object { $_.name -like '*api-1' -and $_.cpu -gt 20 } | Select-Object -ExpandProperty t -Unique
$d | Where-Object { $load -contains $_.t } | Group-Object name | ForEach-Object { [pscustomobject]@{ container=$_.Name; cpu_avg=[math]::Round(($_.Group | Measure-Object cpu -Average).Average,1); cpu_max=($_.Group | Measure-Object cpu -Maximum).Maximum; so_mau=$_.Count } } | Sort-Object cpu_avg -Descending | Format-Table -AutoSize

"=== 3. CPU profile theo tong thoi gian (cum) ==="
go tool pprof -top -cum -nodecount=45 "perf\cpu-$Tag.pb.gz"

"=== 4. File log trong container (thoi diem xoay file) ==="
docker @f exec -T api sh -c "ls -l --full-time /app/internal/logs | head -40"
