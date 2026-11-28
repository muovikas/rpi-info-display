# Info Display – project guidelines

Home info display: Raspberry Pi 3B (1 GB RAM) + Waveshare 10.1" touch screen,
**1280×800 landscape**. Chromium in kiosk mode shows a React page served by a
Go backend on the Pi. Hardware details, display items and layout: see `Schema.md`.

Keep code readable and explain new concepts briefly in comments where they
first appear.

## Stack
- **Frontend (`web/`):** React + TypeScript + Vite, scaffolded with
  `npm create vite@latest` (react-ts template). Keep the template's tooling:
  oxlint for linting, its tsconfig files (plus `strict`). Prettier for
  formatting (single quotes, no semicolons, as in the template). Vitest for
  tests of pure logic.
- **Backend (`server/`):** Go, standard library only unless a dependency is
  clearly justified (`net/http` with method+path routing, `encoding/json`).
  Only dependency so far: `github.com/teambition/rrule-go` (calendar recurrence rules).
  Formatted with gofmt, checked with `go vet`, tested with `go test`.
- **Development:** Vite dev server (:5173) proxies `/api/` to the Go backend
  (127.0.0.1:3000). Start both with `scripts/dev.ps1`, which loads the backend's
  settings/secrets from `server/.env` (template: `server/.env.example`).
- **Secret iCal address** must never appear in logs or errors (see
  `internal/calendar`, which strips URLs from network errors).
- **Production:** the Go binary serves the built frontend (`WEB_DIR`) and the
  API on 127.0.0.1:3000. Built on the PC (Go cross-compiles to linux/arm64);
  nothing is compiled on the Pi.
- **Deployment:** `scripts/deploy.ps1` (PowerShell 5.1 compatible) builds,
  copies over SSH/scp and runs `scripts/pi/install.sh` on the Pi. The backend
  is a systemd **user** service, so normal deploys need no sudo. `-Setup`
  (run by the owner, asks the sudo password) configures the Pi once: labwc
  kiosk autostart, auto-login, no blanking, `loginctl enable-linger`.

## Structure
```
web/src/
  components/  one component per widget box (ClockBox.tsx, …) + Widget wrapper
  hooks/       data and timer hooks (useNow, useToday, useNameday, …)
  lib/         pure logic + tests (flagDays.ts → flagDays.test.ts)
  api/         getJson + response types mirroring the Go structs
server/
  main.go      startup, config from env vars, static file serving
  api.go       /api/* handlers and response structs (json tags)
  internal/<source>/   one package per data source, with _test.go
scripts/
  deploy.ps1, dev.ps1, deploy.config.example.json
  pi/          files that run on the Pi (install.sh, kiosk.sh, env example)
```

## Rules
- **Widgets fail independently.** Each box is wrapped in `<Widget>` (an error
  boundary). Failed fetches show "–" or the last value and retry later.
- **Backend caches** every source and serves the page from cache, with
  sensible refresh intervals (bus ~30 s, weather 15 min, prices 1 h, calendar 10 min).
  (Name days are a local file, so they need no refresh.)
  The browser calls only our own `/api/*`, never external APIs directly.
- **API types:** every response is a Go struct with json tags (in `server/api.go`,
  or in the data package that builds it, e.g. `weather.Summary`) with a matching
  TypeScript type in `web/src/api/types.ts`. Change both together.
- **Background refresh:** external sources are fetched with `internal/refresh`
  (interval + retry, keeps the last good value); handlers only read the cache.
  The page polls our API with the `usePolling` hook.
- **The sky** (Taivas tab, `internal/astro`) is calculated, not fetched: sun, moon,
  planets and seasons. Only the aurora forecast is external (NOAA, `internal/aurora`).
  Tests compare the results with USNO and JPL values. The eclipse list ends in 2030.
- **Night mode:** the backend keeps the brightness schedule and runs `ddcutil`
  (`internal/brightness`); the page only edits the settings (the only API
  route that changes something). A touch never changes the brightness.
- **Pi 3B is weak:** no heavy libraries, no animations beyond the news ticker.
  Components that tick often (the clock) are kept small so only they re-render.
- **Layout is fixed 1280×800.** Dark theme, readable from across the room.
  Colors as CSS variables in `:root` (`web/src/styles.css`).
- **Secrets** (Digitransit and Home Assistant keys, Google Calendar secret iCal URL) are env vars. On the
  Pi they live in `~/info-display/info-display.env` (never overwritten by
  deploy); `scripts/pi/info-display.env.example` lists them with placeholders.
- **Dependencies:** as few as possible; each new one must be justified.
- **Name days** come from `server/namedays.json`, typed in from a printed calendar.
  The list is © Helsingin yliopisto: never commit it or the scans. Deploy copies it
  to the Pi; without it the name day shows "–".
- **Language:** code, identifiers and comments in English. On-screen text in
  Finnish (`fi-FI` formats, Europe/Helsinki time zone).
- **Shell scripts for the Pi** must keep LF line endings (see `.gitattributes`).
- Checks before committing: `npm run check` in `web/`, and in `server/`:
  `gofmt -l .` (no output), `go vet ./...`, `go test ./...`.

## Git
- Commit only when asked.
- Never commit `.env`, `node_modules/`, `dist/`, `build/`, `scripts/deploy.config.json`
  or the hardware files.
