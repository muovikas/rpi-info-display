# Loads server\.env (KEY=value lines) into this PowerShell session's
# environment, so programs started from here see the settings.
# Used by dev.ps1 and ha-sensors.ps1:  . (Join-Path $PSScriptRoot 'load-env.ps1')

$envFile = Join-Path (Split-Path $PSScriptRoot -Parent) 'server\.env'
if (Test-Path $envFile) {
  foreach ($line in Get-Content $envFile) {
    if ($line -match '^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=(.*)$') {
      [Environment]::SetEnvironmentVariable($Matches[1], $Matches[2].Trim(), 'Process')
    }
  }
  Write-Host "Loaded settings from server\.env"
} else {
  Write-Host "No server\.env found (see server\.env.example)" -ForegroundColor Yellow
}
