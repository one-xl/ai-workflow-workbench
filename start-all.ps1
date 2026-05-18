param(
  [switch]$Restart,
  [switch]$SkipModelPlunger,
  [switch]$Visible
)

$ErrorActionPreference = "Stop"

$Root = $PSScriptRoot
$RunDir = Join-Path $Root ".run"
New-Item -ItemType Directory -Force -Path $RunDir | Out-Null

$Services = @()

if (-not $SkipModelPlunger) {
  $Services += @{
    Name = "model-plunger-api"
    Title = "Model Plunger API :8090"
    WorkDir = Join-Path $Root "model-plunger"
    Command = "npm run dev --workspace apps/api"
    Port = 8090
    Health = "http://127.0.0.1:8090/health"
    Url = "http://localhost:8090/health"
    Optional = $true
  }
}

$Services += @(
  @{
    Name = "workflow-backend"
    Title = "AI Workflow Backend :8080"
    WorkDir = Join-Path $Root "backend"
    Command = '$env:GOCACHE = Join-Path (Get-Location) ".gocache"; New-Item -ItemType Directory -Force -Path $env:GOCACHE | Out-Null; go run ./cmd/server'
    Port = 8080
    Health = "http://127.0.0.1:8080/health"
    Url = "http://localhost:8080/health"
    Optional = $false
  },
  @{
    Name = "workflow-frontend"
    Title = "AI Workflow Frontend :5173"
    WorkDir = Join-Path $Root "frontend"
    Command = "npm run dev"
    Port = 5173
    Health = "http://127.0.0.1:5173"
    Url = "http://localhost:5173"
    Optional = $false
  }
)

function Test-HttpOk([string]$Url) {
  try {
    $response = Invoke-WebRequest -Uri $Url -UseBasicParsing -TimeoutSec 1
    return [int]$response.StatusCode -ge 200 -and [int]$response.StatusCode -lt 500
  } catch {
    return $false
  }
}

function Test-PortListening([int]$Port) {
  $listener = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1
  return $null -ne $listener
}

function Quote-ForPowerShell([string]$Value) {
  return "'" + $Value.Replace("'", "''") + "'"
}

function Write-LogTail([hashtable]$Service) {
  $outLog = Join-Path $RunDir ($Service.Name + ".log")

  if (Test-Path $outLog) {
    Write-Host ("  log: {0}" -f $outLog) -ForegroundColor DarkGray
    Get-Content -Path $outLog -Tail 8 -ErrorAction SilentlyContinue | ForEach-Object {
      Write-Host ("    " + $_) -ForegroundColor DarkGray
    }
  }
}

function Wait-ForService([hashtable]$Service) {
  for ($i = 1; $i -le 45; $i++) {
    if (Test-HttpOk $Service.Health) {
      Write-Host ("[OK] {0} -> {1}" -f $Service.Name, $Service.Health) -ForegroundColor Green
      return $true
    }

    if ($Service.ContainsKey("ProcessId")) {
      $process = Get-Process -Id ([int]$Service.ProcessId) -ErrorAction SilentlyContinue
      if (-not $process) {
        Write-Host ("[ERROR] {0} exited before health check passed." -f $Service.Name) -ForegroundColor Red
        Write-LogTail $Service
        return $false
      }
    }

    Start-Sleep -Seconds 1
  }

  $level = "WARN"
  $color = "Yellow"
  if (-not $Service.Optional) {
    $level = "ERROR"
    $color = "Red"
  }

  Write-Host ("[{0}] {1} health check timed out: {2}" -f $level, $Service.Name, $Service.Health) -ForegroundColor $color
  Write-LogTail $Service
  return $false
}

function Start-ServiceProcess([hashtable]$Service) {
  $pidFile = Join-Path $RunDir ($Service.Name + ".pid")
  $outLog = Join-Path $RunDir ($Service.Name + ".log")

  if (-not (Test-Path $Service.WorkDir)) {
    Write-Host ("[SKIP] {0} workdir missing: {1}" -f $Service.Name, $Service.WorkDir) -ForegroundColor Yellow
    return $false
  }

  if (Test-PortListening $Service.Port) {
    Write-Host ("[SKIP] {0} already listens on port {1}" -f $Service.Name, $Service.Port) -ForegroundColor Cyan
    Wait-ForService $Service | Out-Null
    return $true
  }

  Remove-Item -LiteralPath $outLog -Force -ErrorAction SilentlyContinue

  $title = Quote-ForPowerShell $Service.Title
  $workDir = Quote-ForPowerShell $Service.WorkDir
  $command = '$Host.UI.RawUI.WindowTitle = ' + $title + '; Set-Location -LiteralPath ' + $workDir + '; $env:FORCE_COLOR = "1"; ' + $Service.Command

  Write-Host ("[START] {0}" -f $Service.Name) -ForegroundColor Cyan

  if ($Visible) {
    $process = Start-Process `
      -FilePath "powershell.exe" `
      -ArgumentList @("-NoExit", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", $command) `
      -PassThru
  } else {
    $log = Quote-ForPowerShell $outLog
    $loggedCommand = $command + ' *>&1 | Tee-Object -FilePath ' + $log
    $process = Start-Process `
      -FilePath "powershell.exe" `
      -ArgumentList @("-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", $loggedCommand) `
      -WindowStyle Hidden `
      -PassThru
  }

  Set-Content -Path $pidFile -Value $process.Id -Encoding ASCII
  $Service.ProcessId = $process.Id
  return (Wait-ForService $Service)
}

if ($Restart) {
  & (Join-Path $Root "stop-all.ps1") -Quiet
  Start-Sleep -Seconds 2
}

$failed = @()
foreach ($service in $Services) {
  $ok = Start-ServiceProcess $service
  if (-not $ok -and -not $service.Optional) {
    $failed += $service.Name
  }
}

Write-Host ""
if ($failed.Count -gt 0) {
  Write-Host ("Project started with failures: {0}" -f ($failed -join ", ")) -ForegroundColor Red
} else {
  Write-Host "Project services are ready." -ForegroundColor Green
}

Write-Host "Frontend:          http://localhost:5173"
Write-Host "Backend health:    http://localhost:8080/health"
if (-not $SkipModelPlunger) {
  Write-Host "Model Plunger API: http://localhost:8090/health"
}
Write-Host ("Logs:              {0}" -f $RunDir)
Write-Host ""
Write-Host "Tips:"
Write-Host "  Restart: .\start-all.ps1 -Restart"
Write-Host "  Visible windows: .\start-all.ps1 -Visible"
Write-Host "  Skip Model Plunger: .\start-all.ps1 -SkipModelPlunger"
Write-Host "  Stop: .\stop-all.ps1"

if ($failed.Count -gt 0) {
  exit 1
}
