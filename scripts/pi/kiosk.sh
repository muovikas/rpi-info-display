#!/usr/bin/env bash
# Runs ON THE PI when the desktop starts (from ~/.config/labwc/autostart).
# Waits for the backend, then shows the info display full-screen in Chromium.
# If Chromium exits or crashes (or a deploy stops it), it is started again.

APP_DIR="$(cd "$(dirname "$0")" && pwd)"
PORT="$(sed -n 's/^PORT=//p' "$APP_DIR/info-display.env" 2>/dev/null)"
URL="http://127.0.0.1:${PORT:-3000}/"
BROWSER="$(command -v chromium || command -v chromium-browser)"
PREFS="$HOME/.config/chromium/Default/Preferences"

# The desktop starts its own file manager (wallpaper, icons) and taskbar;
# they sit under the full-screen browser where nobody sees them, but take
# ~60 MB, and the taskbar's update checker keeps packagekitd (~100 MB)
# running. Stop them, restarter (lwrespawn) first so they stay stopped.
stop_desktop_extras() {
  for prog in pcmanfm-pi wf-panel-pi; do
    pkill -f "lwrespawn /usr/bin/$prog" 2>/dev/null
    pkill -f "/usr/bin/$prog" 2>/dev/null
  done
  pkill -x pcmanfm 2>/dev/null
  pkill -x wf-panel-pi 2>/dev/null
}

# At boot the desktop may start them a moment after us: check again later.
(sleep 30 && stop_desktop_extras) &

while true; do
  until curl -fs "$URL" >/dev/null; do sleep 2; done
  stop_desktop_extras

  # Screen rotation (SCREEN_ROTATION in info-display.env: normal, 90, 180,
  # 270). Read on every round, so a deploy or a Chromium restart applies a
  # changed value. 180 is done by the page itself (?rotate=180, CSS):
  # rotating the whole screen in labwc costs so much CPU on the Pi 3B that
  # the news ticker stutters. Other values rotate the screen; touch follows,
  # as labwc maps it to the screen output.
  ROTATION="$(sed -n 's/^SCREEN_ROTATION=//p' "$APP_DIR/info-display.env" 2>/dev/null)"
  PAGE="$URL"
  TRANSFORM="${ROTATION:-normal}"
  if [ "$TRANSFORM" = 180 ]; then
    PAGE="$URL?rotate=180"
    TRANSFORM=normal
  fi
  OUTPUT="$(wlr-randr 2>/dev/null | awk '/^[^ ]/ { print $1; exit }')"
  if [ -n "$OUTPUT" ]; then
    wlr-randr --output "$OUTPUT" --transform "$TRANSFORM"
  fi

  # After being stopped, Chromium would offer to "restore pages"; mark the
  # last exit as clean so it starts quietly.
  if [ -f "$PREFS" ]; then
    sed -i 's/"exited_cleanly":false/"exited_cleanly":true/; s/"exit_type":"[^"]*"/"exit_type":"Normal"/' "$PREFS"
  fi

  # The flags on the last lines keep Chromium light on the Pi 3B (1 GB RAM):
  # Raspberry Pi OS adds extensions and an always-on accessibility tree
  # (/etc/chromium.d), and a single trusted local page needs neither many
  # processes nor background updates.
  "$BROWSER" --kiosk --noerrdialogs --disable-infobars --no-first-run \
    --disable-session-crashed-bubble --disable-features=Translate,MediaRouter,OptimizationHints \
    --password-store=basic --ozone-platform=wayland \
    --check-for-update-interval=31536000 --lang=fi \
    --disable-extensions --disable-renderer-accessibility \
    --renderer-process-limit=1 --disable-site-isolation-trials \
    --disable-background-networking --disable-component-update \
    "$PAGE"
  sleep 2
done
