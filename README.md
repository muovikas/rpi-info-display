# Info Display

Home info display for a Raspberry Pi 3B with a Waveshare 10.1" 1280×800
touch screen: clock, name day, flag day, weather, electricity price, Nysse
departures, family calendar and Yle headlines. See `Schema.md`.

![The main view: clock, name day, weather, calendar, buses, electricity price and news](docs/info.png)

| Koti: room temperatures from Home Assistant | Taivas: sun, moon, planets and aurora |
|---|---|
| ![Floor plan with room temperatures](docs/home.png) | ![The sky tab](docs/sky.png) |

The screenshots show made-up demo data (calendar, buses, rooms, news) and an
example floor plan; weather, prices and the sky are real.

The display sits in a 3D-printed case designed in code (`enclosure/`): a
frame around the panel and a back plate with the Pi, vent slots and a
keyhole for hanging it on the wall.

| Front | Back |
|---|---|
| ![The case from the front](docs/case-front.png) | ![The case from the back: vent slots, keyholes and cable notch](docs/case-back.png) |

![Exploded view: frame, panel, Pi and back plate](docs/case-exploded.png)

The Pi sits behind the screen, screwed onto the panel's own M2.5 standoffs
(49 × 58 mm), where its HDMI lines up with the panel's for Waveshare's
HDMI and USB adapters. Its power connector and the touch USB face the bottom
edge, out through the notch in the frame. The back plate covers it, with
vent slots right over the Pi.

![Inside, back plate removed: the Pi on the back of the panel](docs/case-pi-mount.png)

- `web/` – React + TypeScript page (Vite)
- `server/` – Go backend: serves the page and `/api/*`
- `scripts/` – development and deployment scripts
- `enclosure/` – the case, built with Python (CadQuery)
- `docs/` – the pictures above

Name days need `server/namedays.json` (a `{"MM-DD": ["name", …]}` map for a
whole year), which isn't included: the Finnish name day list is copyrighted
(© Helsingin yliopisto). Without it the name day shows "–".

## Development (Windows)

Needs Node.js (LTS), Go and Git.

```powershell
cd web; npm install; cd ..      # once
copy server\.env.example server\.env   # once, then fill in (calendar address)
.\scripts\dev.ps1               # backend in a new window + Vite here
```

Open http://localhost:5173. Add `?date=2026-12-06` to test another day, or
`?tab=home` to open the floor plan, `?tab=sky` for the sky, `?tab=settings` for the
brightness settings.
On the PC the brightness is only logged in the backend window (no `ddcutil`);
the settings are saved to `server/brightness.json`.

Home Assistant sensors for the floor plan: set `HA_URL` and `HA_TOKEN` in
`server\.env`, list the sensors with `.\scripts\ha-sensors.ps1`, and map them
to rooms in `server\rooms.json`.

Checks: `npm run check` in `web/`; `go vet ./...` and `go test ./...` in `server/`.

## Raspberry Pi: first-time setup

1. Flash **Raspberry Pi OS with desktop (64-bit)** with Raspberry Pi Imager.
   In the Imager's settings, set:
   - hostname, e.g. `infodisplay`
   - username and password
   - Wi-Fi (if not using a cable)
   - **Enable SSH**, with "Allow public-key authentication only" and your public key
     (create one on the PC with `ssh-keygen -t ed25519` if you don't have one)
2. Boot the Pi and check that `ssh <user>@infodisplay.local` works from the PC.
3. Copy `scripts\deploy.config.example.json` to `scripts\deploy.config.json` and
   fill in `host` and `user` (`arch` is `arm64` for the 64-bit OS, `arm` for 32-bit).
4. Deploy and configure the kiosk (asks the Pi's sudo password once):
   ```powershell
   powershell -ExecutionPolicy Bypass -File .\scripts\deploy.ps1 -Setup
   ```
5. Fill in `~/info-display/info-display.env` on the Pi (same values as
   `server\.env`: calendar address, Home Assistant token…).
6. Reboot the Pi (`ssh -t <user>@infodisplay.local sudo reboot`). It boots
   straight into the full-screen display.

`-Setup` is safe to run again, e.g. on a Pi set up before night mode was
added (it installs `ddcutil` for the screen brightness). Reboot afterwards.

`-Setup` also turns on automatic OS updates (`unattended-upgrades`): Debian's
and Raspberry Pi's packages are installed at 04:00, and the Pi restarts at
04:30 only when an update needs it. Each night's log is in
`/var/log/unattended-upgrades/` on the Pi. The app itself is updated only by
deploying.

## Updating the Pi

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\deploy.ps1
```

Builds, copies, restarts the backend and reloads the browser on the Pi.
Needs no password (SSH key; the backend is a user service).

## On the Pi

| What | Where / command |
|---|---|
| App files | `~/info-display/` |
| Settings and API keys | `~/info-display/info-display.env` |
| Backend status / logs | `systemctl --user status info-display` / `journalctl --user -u info-display -f` |
| Restart backend | `systemctl --user restart info-display` (a user service: no sudo) |
| Kiosk autostart | `~/.config/labwc/autostart` |
| Health check from the PC: power dips, temperature, memory, backend errors | `powershell -ExecutionPolicy Bypass -File .\scripts\pi-health.ps1` (`-Days 30` to look further back) |
| Screen rotation (`normal` or `180`, depending on how the case was assembled) | `SCREEN_ROTATION` in `~/info-display/info-display.env`, applied by `kiosk.sh` |
| Brightness settings | `~/info-display/brightness.json` (saved by the Settings tab) |
| Does the screen support brightness control? | `ddcutil detect`, then e.g. `ddcutil setvcp 10 50` |
