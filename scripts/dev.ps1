# Starts the development setup: the Go backend in a new window and the Vite
# dev server in this one. Then open http://localhost:5173
# Stop with Ctrl+C here, and Ctrl+C in the backend window before closing it.
#
# Settings and secrets for the backend are read from server\.env
# (KEY=value lines; see server\.env.example).

$root = Split-Path $PSScriptRoot -Parent

# A backend or Vite left running from an earlier start would keep the port,
# and the new one would fail to start (or the page would talk to the old one).
foreach ($port in 3000, 5173) {
  $listener = Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue |
    Select-Object -First 1
  if (-not $listener) { continue }
  $proc = Get-Process -Id $listener.OwningProcess -ErrorAction SilentlyContinue
  Write-Host ("Port {0} is already in use by {1} (pid {2}, started {3})." -f
    $port, $proc.ProcessName, $proc.Id, $proc.StartTime) -ForegroundColor Yellow
  $answer = Read-Host 'Stop it and continue? (y/n)'
  if ($answer -notmatch '^[yYkK]') {
    Write-Host 'Not started: the port is still in use.'
    exit 1
  }
  Stop-Process -Id $proc.Id -Force
  Start-Sleep -Seconds 1
}

# The backend window started below inherits these settings.
. (Join-Path $PSScriptRoot 'load-env.ps1')

Start-Process powershell -ArgumentList '-NoExit', '-Command', 'go run .' -WorkingDirectory (Join-Path $root 'server')
Set-Location (Join-Path $root 'web')
npm.cmd run dev
