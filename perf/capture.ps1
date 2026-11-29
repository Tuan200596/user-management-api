param([string]$Tag = "1", [int]$Delay = 40, [int]$CpuSeconds = 30)
$f = @("compose","-f","docker-compose.perf.yml","--env-file",".env.perf")
$sql = "SELECT state, wait_event_type, wait_event, count(*) FROM pg_stat_activity WHERE datname='project-shopping-cart' GROUP BY 1,2,3 ORDER BY 4 DESC;"
Start-Sleep -Seconds $Delay
docker @f exec -T db psql -U root -d project-shopping-cart -c $sql | Out-File -Encoding ascii "perf\pg-$Tag-a.txt"
docker @f exec -T api sh -c "wget -qO /tmp/cpu.pb.gz 'http://localhost:9100/debug/pprof/profile?seconds=$CpuSeconds'"
docker @f exec -T api sh -c "wget -qO /tmp/gor.txt 'http://localhost:9100/debug/pprof/goroutine?debug=1'"
docker @f exec -T db psql -U root -d project-shopping-cart -c $sql | Out-File -Encoding ascii "perf\pg-$Tag-b.txt"
docker @f cp api:/tmp/cpu.pb.gz "perf\cpu-$Tag.pb.gz"
docker @f cp api:/tmp/gor.txt "perf\goroutine-$Tag.txt"
"Xong capture $Tag"
