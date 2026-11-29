
$ErrorActionPreference = "Stop"

$nginx = "shopping-cart-perf-nginx-1"

$containers = @(
    "shopping-cart-perf-api-1",
    "shopping-cart-perf-api-2"
)

foreach ($container in $containers) {
    $ip = docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' $container

    if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($ip)) {
        throw "Khong lay duoc IP cua $container"
    }

    $url = "http://${ip}:9100/metrics"
    $lines = docker exec $nginx wget -qO- $url 2>&1

    if ($LASTEXITCODE -ne 0) {
        throw "Khong doc duoc metrics cua $container tai $ip"
    }

    $total = 0.0

    foreach ($line in $lines) {
        if ($line -match '^http_requests_total\{.*\}\s+([0-9.eE+-]+)$') {
            $total += [double]::Parse(
                $Matches[1],
                [System.Globalization.CultureInfo]::InvariantCulture
            )
        }
    }

    Write-Output "$container,$ip,$total"
}
