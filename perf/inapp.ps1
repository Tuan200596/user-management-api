param(
    [int]$Window = 150,
    [string]$At = "",
    [string]$Date = (Get-Date -Format "yyyy-MM-dd")
)

if ($At -eq "") {
    $unix = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
}
else {
    $dt = [datetime]::ParseExact(
        "$Date $At",
        "yyyy-MM-dd HH:mm:ss",
        [System.Globalization.CultureInfo]::InvariantCulture
    )
    $unix = ([DateTimeOffset]$dt).ToUnixTimeSeconds()
}

function IQ($q) {
    $q = $q.Replace('WIN', "$($Window)s")
    $url = "http://localhost:9090/api/v1/query?query=$([uri]::EscapeDataString($q))&time=$unix"

    try {
        $r = (Invoke-RestMethod -Uri $url -ErrorAction Stop).data.result
    }
    catch {
        return "Loi truy van Prometheus: $($_.Exception.Message)"
    }

    if (@($r).Count -eq 0) {
        return "khong co du lieu"
    }

    $x = [double]$r[0].value[1]

    if ([double]::IsNaN($x)) {
        return "NaN"
    }

    return [math]::Round($x, 2)
}

"Cua so do: $Window giay"
"Thoi diem ket thuc: $([DateTimeOffset]::FromUnixTimeSeconds($unix).ToLocalTime())"

"Scrape samples: " + (IQ 'count_over_time(up{job="api"}[WIN])')

"Tong requests: " + (IQ 'sum(increase(http_requests_total{job="api"}[WIN]))')

"Latency TB (ms): " + (IQ 'sum(increase(http_request_duration_seconds_sum{job="api"}[WIN])) / sum(increase(http_request_duration_seconds_count{job="api"}[WIN])) * 1000')

"p50 (ms): " + (IQ 'histogram_quantile(0.50, sum by (le) (increase(http_request_duration_seconds_bucket{job="api"}[WIN]))) * 1000')

"p95 (ms): " + (IQ 'histogram_quantile(0.95, sum by (le) (increase(http_request_duration_seconds_bucket{job="api"}[WIN]))) * 1000')

"p99 (ms): " + (IQ 'histogram_quantile(0.99, sum by (le) (increase(http_request_duration_seconds_bucket{job="api"}[WIN]))) * 1000')

"Requests in flight (max): " + (IQ 'max(max_over_time(http_requests_in_flight{job="api"}[WIN]))')

"Goroutines (max): " + (IQ 'max(max_over_time(go_goroutines{job="api"}[WIN]))')
