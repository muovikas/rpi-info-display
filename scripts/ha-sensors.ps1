# Lists Home Assistant's temperature and humidity sensors, switches (smart
# plugs) and power sensors, to help fill in server\rooms.json.
# Uses HA_URL and HA_TOKEN from server\.env.
#   .\scripts\ha-sensors.ps1

. (Join-Path $PSScriptRoot 'load-env.ps1')
Push-Location (Join-Path (Split-Path $PSScriptRoot -Parent) 'server')
try {
  go run . -ha-sensors
} finally {
  Pop-Location
}
