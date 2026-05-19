Write-Host "=== Integration Test: Full Pipeline ==="
$required = @("orchestrator", "collector", "similarity", "generator", "evaluator", "llm_agent", "web_monitor")
foreach ($s in $required) {
    $cnt = docker ps --filter "name=$s" -q
    if (-not $cnt) {
        Write-Error "Container $s not running"
        exit 1
    }
}
Write-Host "All containers running."

$taskResp = Invoke-RestMethod -Uri "http://localhost:8080/task" -Method Post -ContentType "application/json" -Body '{"user_id":"test_int"}'
$taskId = $taskResp.task_id
Write-Host "Created task: $taskId"

Write-Host "Waiting for pipeline to complete..."
Start-Sleep -Seconds 15

$evalCount = docker exec lab_13-redis-1 redis-cli GET tasks_evaluated
if ($evalCount -gt 0) {
    Write-Host "OK: tasks_evaluated = $evalCount"
} else {
    Write-Error "FAIL: tasks_evaluated is $evalCount (expected >0)"
    exit 1
}

$llmOut = docker exec lab_13-redis-1 redis-cli GET last_llm_output
if ($llmOut) {
    Write-Host "OK: LLM output present"
} else {
    Write-Host "WARN: no LLM output (maybe pending)"
}

$jaegerUrl = "http://localhost:16686/api/traces?service=orchestrator&limit=1"
$traces = Invoke-RestMethod -Uri $jaegerUrl
if ($traces.data.Count -gt 0) {
    Write-Host "OK: Jaeger traces found"
} else {
    Write-Host "WARN: no traces in Jaeger"
}

Write-Host "=== Integration test PASSED ==="