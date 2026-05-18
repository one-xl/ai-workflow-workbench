#!/usr/bin/env pwsh
# demo-status-overview-telemetry.ps1
# End-to-end demo: Status Overview + Telemetry mode
# Creates a workflow via template, simulates agent progress, and opens Status Overview.

param(
    [string]$BaseUrl = "http://localhost:8080",
    [string]$Prompt = "帮我做一个个人订阅管理系统",
    [string]$AgentName = "MiMo"
)

$ErrorActionPreference = "Stop"

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " Status Overview + Telemetry Demo" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# --- Step 1: Health check ---
Write-Host "[1/8] Checking Workbench health..." -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$BaseUrl/health" -Method Get -TimeoutSec 5
    Write-Host "  OK: Backend is running" -ForegroundColor Green
} catch {
    Write-Host "  FAIL: Cannot reach $BaseUrl/health" -ForegroundColor Red
    Write-Host "  Start the backend first: cd backend && go run ./cmd/server" -ForegroundColor Gray
    exit 1
}

# --- Step 2: workflow_entry ---
Write-Host "[2/8] Calling workflow_entry..." -ForegroundColor Yellow
$entryBody = @{
    user_prompt = $Prompt
    agent_name  = $AgentName
    agent_source = "api"
} | ConvertTo-Json -Depth 3

$entry = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflow-entry" -Method Post -ContentType "application/json" -Body $entryBody -TimeoutSec 10
Write-Host "  Task type: $($entry.data.detected_task_type)" -ForegroundColor Green
Write-Host "  Recommended: $($entry.data.recommended_delivery_type) / $($entry.data.recommended_agent_control_style)" -ForegroundColor Green

# --- Step 3: create_workflow_from_prompt ---
Write-Host "[3/8] Creating workflow from prompt..." -ForegroundColor Yellow
$createBody = @{
    user_prompt    = $Prompt
    agent_name     = $AgentName
    agent_source   = "api"
} | ConvertTo-Json -Depth 3

$created = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflows/create-from-prompt" -Method Post -ContentType "application/json" -Body $createBody -TimeoutSec 15
$workflowId = $created.data.workflow.workflow_id
$token = $created.data.token
$webUrl = $created.data.workflow.web_url

Write-Host "  Workflow ID: $workflowId" -ForegroundColor Green
Write-Host "  Display mode: $($created.data.workflow.display_mode)" -ForegroundColor Green
Write-Host "  Agent control style: $($created.data.workflow.agent_control_style)" -ForegroundColor Green
Write-Host "  Token: $($token.Substring(0, 8))..." -ForegroundColor Green

$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type"  = "application/json"
}

# --- Step 4: Get nodes ---
Write-Host "[4/8] Reading workflow nodes..." -ForegroundColor Yellow
$nodesResp = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflows/$workflowId/nodes" -Method Get -Headers $headers -TimeoutSec 10
$nodes = $nodesResp.data.nodes
Write-Host "  Found $($nodes.Count) nodes" -ForegroundColor Green
foreach ($n in $nodes) {
    Write-Host "    [$($n.id)] $($n.title) ($($n.node_type)) - $($n.status)" -ForegroundColor Gray
}

# --- Step 5: report_progress (simulate 4 stages) ---
Write-Host "[5/8] Reporting progress..." -ForegroundColor Yellow

$progressStages = @(
    @{ nodeIndex = 0; progress = 20; message = "正在分析需求" },
    @{ nodeIndex = 1; progress = 40; message = "正在设计架构" },
    @{ nodeIndex = 4; progress = 70; message = "正在生成后端代码" },
    @{ nodeIndex = 7; progress = 90; message = "正在打包交付" }
)

foreach ($stage in $progressStages) {
    $node = $nodes[$stage.nodeIndex]
    if (-not $node) { continue }

    $progressBody = @{
        node_id       = $node.id
        status        = "running"
        progress      = $stage.progress
        message       = $stage.message
        agent_name    = $AgentName
        executor_type = "external_mimo"
    } | ConvertTo-Json -Depth 3

    $null = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflows/$workflowId/telemetry/progress" -Method Post -Headers $headers -Body $progressBody -TimeoutSec 10
    Write-Host "  Node [$($node.id)] $($node.title): $($stage.progress)% - $($stage.message)" -ForegroundColor Green
    Start-Sleep -Milliseconds 500
}

# --- Step 6: complete_node (backend code generation) ---
Write-Host "[6/8] Completing backend code node..." -ForegroundColor Yellow

$backendNode = $nodes | Where-Object { $_.node_type -eq "code_generation" } | Select-Object -First 1
if ($backendNode) {
    $completeBody = @{
        node_id        = $backendNode.id
        status         = "completed"
        output_summary = "后端代码生成完成：main.go, handler, model, middleware 共 9 个文件"
        workspace      = @{
            mode = "local_folder"
            path = "C:\Users\demo\Desktop\todo-api"
        }
        delivery       = @{
            open_mode = "open_folder"
        }
        artifacts      = @(
            @{
                artifact_type = "code_file"
                title         = "main.go"
                content_text  = "package main`n`nimport (`n`t`"log`"`n`t`"os`"`n)`n`nfunc main() {`n`tlog.Println(`"Todo API Server`")`n`}"
                format        = "go"
            },
            @{
                artifact_type = "code_file"
                title         = "README.md"
                content_text  = "# Todo List API`n`nA simple RESTful API for managing todo items.`n`n## Quick Start`n````ngo run ./cmd/server`n```"
                format        = "markdown"
            }
        )
        agent_name     = $AgentName
        executor_type  = "external_mimo"
    } | ConvertTo-Json -Depth 5

    $null = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflows/$workflowId/telemetry/complete" -Method Post -Headers $headers -Body $completeBody -TimeoutSec 10
    Write-Host "  Node [$($backendNode.id)] $($backendNode.title) completed with 2 artifacts" -ForegroundColor Green
} else {
    Write-Host "  Skipped: no code_generation node found" -ForegroundColor Yellow
}

# --- Step 7: Verify state ---
Write-Host "[7/8] Verifying workflow state..." -ForegroundColor Yellow
$state = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflows/$workflowId/state" -Method Get -Headers $headers -TimeoutSec 10
Write-Host "  Status: $($state.data.status)" -ForegroundColor Green
Write-Host "  Progress: $($state.data.progress)%" -ForegroundColor Green
Write-Host "  Delivery: $($state.data.delivery_status)" -ForegroundColor Green

$arts = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflows/$workflowId/artifacts" -Method Get -Headers $headers -TimeoutSec 10
Write-Host "  Artifacts: $($arts.data.total)" -ForegroundColor Green

# --- Step 8: Print Web URL ---
Write-Host "[8/8] Done!" -ForegroundColor Yellow
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " Open Status Overview in browser:" -ForegroundColor Cyan
Write-Host " $webUrl" -ForegroundColor White
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Or open full canvas:" -ForegroundColor Gray
Write-Host " $BaseUrl/workflows/$workflowId?view=full_canvas" -ForegroundColor White
Write-Host ""
