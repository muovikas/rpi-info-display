<#
.SYNOPSIS
  Shows the Raspberry Pi's health: power dips (under-voltage), temperature,
  memory, backend errors and SD card use.

.DESCRIPTION
  Runs ~/info-display/health.sh on the Pi over SSH (installed by deploy.ps1).
  Read-only. The Pi's address comes from scripts\deploy.config.json.

.EXAMPLE
  powershell -ExecutionPolicy Bypass -File .\scripts\pi-health.ps1
  powershell -ExecutionPolicy Bypass -File .\scripts\pi-health.ps1 -Days 30
#>
param(
  # How many days back to look for power dips.
  [int]$Days = 7,
  [string]$Config = (Join-Path $PSScriptRoot 'deploy.config.json')
)
$ErrorActionPreference = 'Stop'

if (-not (Test-Path $Config)) {
  throw "Missing $Config. Copy deploy.config.example.json to deploy.config.json and fill in your Pi's details."
}
$cfg = Get-Content $Config -Raw | ConvertFrom-Json
$target = "$($cfg.user)@$($cfg.host)"

ssh $target "bash ~/info-display/health.sh $Days"
