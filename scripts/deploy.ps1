<#
.SYNOPSIS
  Builds the info display and deploys it to the Raspberry Pi over SSH.

.DESCRIPTION
  1. Runs the checks (unless -SkipChecks), builds the React app and
     cross-compiles the Go backend for the Pi.
  2. Copies everything to the Pi with scp.
  3. Runs install.sh on the Pi, which installs the files and (re)starts the
     backend service and the kiosk browser.

  With -Setup, install.sh also configures the Pi itself (only needed once):
  boot to desktop with auto-login, screen blanking off, Chromium kiosk autostart,
  automatic OS updates at night. Safe to run again.

  The Pi's address comes from scripts\deploy.config.json
  (copy deploy.config.example.json and fill it in).

.EXAMPLE
  .\scripts\deploy.ps1 -Setup     # first time
  .\scripts\deploy.ps1            # every update after that
#>
param(
  [switch]$Setup,
  [switch]$SkipChecks,
  [string]$Config = (Join-Path $PSScriptRoot 'deploy.config.json')
)

$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$stage = Join-Path $root 'build\deploy'
$remoteUpload = 'info-display-upload'   # folder in the Pi user's home

# Runs an external program and stops the script if it fails.
function Invoke-Step([string]$What, [scriptblock]$Command) {
  Write-Host "==> $What" -ForegroundColor Cyan
  & $Command
  if ($LASTEXITCODE -ne 0) { throw "$What failed (exit code $LASTEXITCODE)" }
}

# ---------- Configuration ----------
if (-not (Test-Path $Config)) {
  throw "Missing $Config. Copy deploy.config.example.json to deploy.config.json and fill in your Pi's details."
}
$cfg = Get-Content $Config -Raw | ConvertFrom-Json
if ($cfg.arch -notin @('arm64', 'arm')) {
  throw "arch in $Config must be 'arm64' (64-bit Raspberry Pi OS) or 'arm' (32-bit)."
}
$target = "$($cfg.user)@$($cfg.host)"
Write-Host "Deploying to $target ($($cfg.arch))" -ForegroundColor Green

# ---------- Checks ----------
if (-not $SkipChecks) {
  Push-Location (Join-Path $root 'web')
  try { Invoke-Step 'Frontend checks' { npm.cmd run check } } finally { Pop-Location }
  Push-Location (Join-Path $root 'server')
  try { Invoke-Step 'Backend tests' { go test ./... } } finally { Pop-Location }
}

# ---------- Build ----------
if (Test-Path $stage) { Remove-Item -Recurse -Force $stage }
New-Item -ItemType Directory -Force $stage | Out-Null

Push-Location (Join-Path $root 'web')
try { Invoke-Step 'Build web app' { npm.cmd run build } } finally { Pop-Location }
Copy-Item -Recurse (Join-Path $root 'web\dist') (Join-Path $stage 'web')

# Go builds a Linux ARM program right here on Windows ("cross-compiling").
Push-Location (Join-Path $root 'server')
$env:GOOS = 'linux'
$env:GOARCH = $cfg.arch
$env:CGO_ENABLED = '0'
if ($cfg.arch -eq 'arm') { $env:GOARM = '7' }
try {
  Invoke-Step 'Build backend for the Pi' {
    go build -trimpath -ldflags '-s -w' -o (Join-Path $stage 'info-display') .
  }
} finally {
  Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED, Env:GOARM -ErrorAction SilentlyContinue
  Pop-Location
}

Copy-Item (Join-Path $root 'server\rooms.json') $stage   # room-to-sensor mapping
# Name days: not in git (copyrighted list), so a fresh clone doesn't have them.
$namedays = Join-Path $root 'server\namedays.json'
if (Test-Path $namedays) {
  Copy-Item $namedays $stage
} else {
  Write-Warning 'server\namedays.json not found: the Pi keeps the list it has'
}
Copy-Item (Join-Path $PSScriptRoot 'pi\*') $stage
# Linux scripts break with Windows line endings (CRLF), so convert to LF.
Get-ChildItem $stage -File | Where-Object { $_.Extension -in '.sh', '.example' } | ForEach-Object {
  $text = [IO.File]::ReadAllText($_.FullName) -replace "`r`n", "`n"
  [IO.File]::WriteAllText($_.FullName, $text)
}

# ---------- Upload and install ----------
Invoke-Step 'Prepare upload folder on the Pi' { ssh $target "rm -rf ~/$remoteUpload" }
Invoke-Step 'Copy files to the Pi' { scp -r -q $stage "${target}:$remoteUpload" }

$installArgs = if ($Setup) { '--setup' } else { '' }
Invoke-Step 'Install on the Pi' { ssh -t $target "bash ~/$remoteUpload/install.sh $installArgs" }

Write-Host 'Deploy finished.' -ForegroundColor Green
