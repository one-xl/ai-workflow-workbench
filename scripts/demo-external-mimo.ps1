#!/usr/bin/env pwsh
# demo-external-mimo.ps1
# One-click demo: external MiMo mode for AI Workflow Workbench
# This script checks health, creates a demo workflow, generates an external token,
# runs external-agent-mock in MiMo mode, triggers delivery, and prints the results.

param(
    [string]$BaseUrl = "http://localhost:8080",
    [string]$Jwt = "",
    [string]$MimoApiKey = "",
    [string]$MimoModel = "MiMo-7B-RL",
    [int]$WorkflowId = 0,
    [switch]$SkipCreate
)

$ErrorActionPreference = "Stop"

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " AI Workflow Workbench - External MiMo Demo" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# --- Step 1: Check health ---
Write-Host "[1/7] Checking Workbench health..." -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$BaseUrl/health" -Method Get -TimeoutSec 5
    Write-Host "  OK: Backend is running" -ForegroundColor Green
} catch {
    Write-Host "  FAIL: Cannot reach $BaseUrl/health" -ForegroundColor Red
    Write-Host "  Start the backend first: cd backend && go run ./cmd/server" -ForegroundColor Gray
    exit 1
}

# --- Step 2: Check external-agent-mock ---
Write-Host "[2/7] Checking external-agent-mock..." -ForegroundColor Yellow
$mockBin = Join-Path $PSScriptRoot "..\tools\external-agent-mock\external-agent-mock.exe"
if (-not (Test-Path $mockBin)) {
    $mockBin = Join-Path $PSScriptRoot "..\tools\external-agent-mock\external-agent-mock"
    if (-not (Test-Path $mockBin)) {
        Write-Host "  Building external-agent-mock..." -ForegroundColor Gray
        Push-Location (Join-Path $PSScriptRoot "..\tools\external-agent-mock")
        go build -o external-agent-mock.exe . 2>$null
        if ($LASTEXITCODE -ne 0) { go build -o external-agent-mock . }
        Pop-Location
        $mockBin = Join-Path $PSScriptRoot "..\tools\external-agent-mock\external-agent-mock.exe"
        if (-not (Test-Path $mockBin)) {
            $mockBin = Join-Path $PSScriptRoot "..\tools\external-agent-mock\external-agent-mock"
        }
    }
}
if (-not (Test-Path $mockBin)) {
    Write-Host "  FAIL: Cannot find external-agent-mock binary" -ForegroundColor Red
    Write-Host "  Run: cd tools/external-agent-mock && go build ." -ForegroundColor Gray
    exit 1
}
Write-Host "  OK: Found $mockBin" -ForegroundColor Green

# --- Step 3: Check MIMO_API_KEY ---
Write-Host "[3/7] Checking MiMo configuration..." -ForegroundColor Yellow
if (-not $MimoApiKey) { $MimoApiKey = $env:MIMO_API_KEY }
if (-not $MimoApiKey) {
    Write-Host "  FAIL: MIMO_API_KEY is required" -ForegroundColor Red
    Write-Host "  Set it: `$env:MIMO_API_KEY = 'sk-your-key'" -ForegroundColor Gray
    exit 1
}
Write-Host "  OK: MiMo API key configured (model: $MimoModel)" -ForegroundColor Green

# --- Step 4: Check JWT ---
Write-Host "[4/7] Checking authentication..." -ForegroundColor Yellow
if (-not $Jwt) { $Jwt = $env:WORKBENCH_JWT }
if (-not $Jwt) {
    Write-Host "  No JWT provided. Attempting login as 'local' user..." -ForegroundColor Gray
    try {
        $loginResp = Invoke-RestMethod -Uri "$BaseUrl/auth/login" -Method Post -ContentType "application/json" -Body '{"username":"local","password":"local"}' -TimeoutSec 5
        $Jwt = $loginResp.data.token
        if (-not $Jwt) { $Jwt = $loginResp.token }
        Write-Host "  OK: Logged in as 'local'" -ForegroundColor Green
    } catch {
        Write-Host "  WARN: Auto-login failed. Set `$env:WORKBENCH_JWT" -ForegroundColor Yellow
    }
}

# --- Step 5: Create or reuse workflow ---
Write-Host "[5/7] Preparing demo workflow..." -ForegroundColor Yellow
$headers = @{ "Authorization" = "Bearer $Jwt"; "Content-Type" = "application/json" }

if ($WorkflowId -gt 0) {
    Write-Host "  Using existing workflow #$WorkflowId" -ForegroundColor Gray
} elseif ($SkipCreate) {
    Write-Host "  No workflow ID and --SkipCreate set. Please provide -WorkflowId." -ForegroundColor Red
    exit 1
} else {
    Write-Host "  Creating demo workflow via analyze..." -ForegroundColor Gray
    $body = @{
        original_requirement = "Build a simple REST API for user management with CRUD operations, validation, and error handling. Include code, tests, and API documentation."
        model_provider_id = 1
    } | ConvertTo-Json -Depth 3
    try {
        $resp = Invoke-RestMethod -Uri "$BaseUrl/api/workflows/analyze" -Method Post -Headers $headers -Body $body -TimeoutSec 60
        $wf = $resp.data
        if (-not $wf) { $wf = $resp }
        $workflowId = $wf.workflow.id
        if (-not $workflowId) { $workflowId = $wf.id }
        Write-Host "  OK: Created workflow #$workflowId" -ForegroundColor Green
    } catch {
        Write-Host "  FAIL: Could not create workflow: $_" -ForegroundColor Red
        exit 1
    }
}

# Resolve workflow ID for token generation
if ($WorkflowId -le 0) {
    $WorkflowId = $workflowId
}

# --- Step 6: Generate external control token ---
Write-Host "[6/7] Generating external control token..." -ForegroundColor Yellow
$tokenBody = @{
    read_only = $false
    external_orchestrator_name = "MiMo Demo"
    external_orchestrator_source = "mimo"
    expires_in_hours = 1
    scopes = @("read_state","read_nodes","request_context","write_output","write_artifact","trigger_delivery")
} | ConvertTo-Json -Depth 3

try {
    $tokenResp = Invoke-RestMethod -Uri "$BaseUrl/api/workflows/$WorkflowId/external-control/enable" -Method Post -Headers $headers -Body $tokenBody -TimeoutSec 10
    $extToken = $tokenResp.data.token
    if (-not $extToken) { $extToken = $tokenResp.token }
    $apiBase = $tokenResp.data.api_base
    if (-not $apiBase) { $apiBase = "/api/external/workflows/$WorkflowId" }
    Write-Host "  OK: Token generated (read-only: false)" -ForegroundColor Green
    Write-Host "  Scopes: $($tokenResp.data.scopes -join ', ')" -ForegroundColor Gray
} catch {
    Write-Host "  FAIL: Could not generate token: $_" -ForegroundColor Red
    exit 1
}

# --- Step 7: Run external-agent-mock in MiMo mode ---
Write-Host "[7/7] Running external-agent-mock (MiMo mode)..." -ForegroundColor Yellow
$env:WORKBENCH_BASE_URL = $BaseUrl
$env:WORKBENCH_WORKFLOW_ID = "$WorkflowId"
$env:WORKBENCH_EXTERNAL_TOKEN = $extToken
$env:MIMO_API_KEY = $MimoApiKey
$env:MIMO_MODEL = $MimoModel

try {
    & $mockBin run -provider mimo
    Write-Host "  OK: MiMo execution completed" -ForegroundColor Green
} catch {
    Write-Host "  WARN: MiMo execution encountered an issue: $_" -ForegroundColor Yellow
}

# --- Trigger delivery ---
Write-Host ""
Write-Host "Triggering delivery package..." -ForegroundColor Yellow
$delBody = '{"external_trace_id":"demo-mimo"}' 
try {
    $delResp = Invoke-RestMethod -Uri "$BaseUrl/api/external/workflows/$WorkflowId/delivery/package" -Method Post -Headers @{"Authorization"="Bearer $extToken";"Content-Type"="application/json"} -Body $delBody -TimeoutSec 10
    Write-Host "  OK: Delivery packaged" -ForegroundColor Green
} catch {
    Write-Host "  WARN: Delivery packaging issue: $_" -ForegroundColor Yellow
}

# --- Summary ---
Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host " Demo Complete!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "  Workflow:       #$WorkflowId" -ForegroundColor White
Write-Host "  Web Canvas:     $BaseUrl/workflows/$WorkflowId" -ForegroundColor White
Write-Host "  DeliveryCenter: $BaseUrl/workflows/$WorkflowId (Delivery tab)" -ForegroundColor White
Write-Host "  External API:   $BaseUrl$apiBase" -ForegroundColor White
Write-Host ""
Write-Host "Open the Web Canvas in your browser to see the results." -ForegroundColor Gray
