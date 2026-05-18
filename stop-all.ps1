param(
  [switch]$Quiet
)

$ErrorActionPreference = "Continue"

$Root = $PSScriptRoot
$RunDir = Join-Path $Root ".run"

$Services = @(
  @{ Name = "workflow-frontend"; Port = 5173 },
  @{ Name = "workflow-backend"; Port = 8080 },
  @{ Name = "model-plunger-api"; Port = 8090 }
)

function Get-ChildProcessIds([int]$ParentId) {
  $children = Get-CimInstance Win32_Process -Filter "ParentProcessId=$ParentId" -ErrorAction SilentlyContinue
  foreach ($child in $children) {
    Get-ChildProcessIds ([int]$child.ProcessId)
    [int]$child.ProcessId
  }
}

function Stop-ProjectProcess([int]$ProcessId, [string]$Reason) {
  $process = Get-Process -Id $ProcessId -ErrorAction SilentlyContinue
  if (-not $process) {
    return
  }

  foreach ($childId in Get-ChildProcessIds $ProcessId) {
    $child = Get-Process -Id $childId -ErrorAction SilentlyContinue
    if ($child) {
      if (-not $Quiet) {
        Write-Host ("[STOP] child PID {0} ({1})" -f $childId, $Reason) -ForegroundColor Cyan
      }
      Stop-Process -Id $childId -Force -ErrorAction SilentlyContinue
    }
  }

  if (-not $Quiet) {
    Write-Host ("[STOP] PID {0} ({1})" -f $ProcessId, $Reason) -ForegroundColor Cyan
  }
  Stop-Process -Id $ProcessId -Force -ErrorAction SilentlyContinue
}

foreach ($service in $Services) {
  $pidFile = Join-Path $RunDir ($service.Name + ".pid")

  if (Test-Path $pidFile) {
    $pidText = Get-Content -Path $pidFile -ErrorAction SilentlyContinue | Select-Object -First 1
    $pidValue = 0
    if ([int]::TryParse($pidText, [ref]$pidValue)) {
      Stop-ProjectProcess $pidValue $service.Name
    }
    Remove-Item -LiteralPath $pidFile -Force -ErrorAction SilentlyContinue
  }

  $listeners = Get-NetTCPConnection -LocalPort $service.Port -State Listen -ErrorAction SilentlyContinue
  foreach ($listener in $listeners) {
    Stop-ProjectProcess ([int]$listener.OwningProcess) ("port " + $service.Port)
  }

  $netstatLines = netstat -ano | Select-String (":" + $service.Port + "\s")
  foreach ($line in $netstatLines) {
    if ($line.Line -match "LISTENING\s+(\d+)$") {
      Stop-ProjectProcess ([int]$Matches[1]) ("port " + $service.Port + " netstat")
    }
  }
}

if (-not $Quiet) {
  Write-Host "Stop requested for AI Workflow Workbench services." -ForegroundColor Green
  Write-Host ("Logs are kept in: {0}" -f $RunDir)
}
