#!/usr/bin/env bash
# Runs ON THE PI, started by scripts/deploy.ps1 over SSH.
#
# Installs the uploaded files into ~/info-display, (re)starts the backend
# service and reloads the kiosk browser. Safe to run again and again, and
# needs no sudo: the backend runs as a systemd *user* service.
#
# With --setup it also configures the Pi as a kiosk (only needed once, asks
# for the sudo password): boot to desktop with auto-login, screen blanking
# off, user services started at boot, Chromium autostart, screen brightness
# control (night mode), automatic OS updates at night. Safe to run again.
set -euo pipefail

UPLOAD_DIR="$(cd "$(dirname "$0")" && pwd)"
APP_DIR="$HOME/info-display"
SERVICE=info-display
UNIT_DIR="$HOME/.config/systemd/user"

# systemctl --user talks to this user's own systemd; it finds it here.
export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"

log() { printf '\033[36m==> %s\033[0m\n' "$*"; }

install_app() {
  log "Installing app files to $APP_DIR"
  mkdir -p "$APP_DIR"
  rm -rf "$APP_DIR/web"
  cp -r "$UPLOAD_DIR/web" "$APP_DIR/web"
  # install replaces the program file even while the old one is running
  install -m 755 "$UPLOAD_DIR/info-display" "$APP_DIR/info-display"
  install -m 755 "$UPLOAD_DIR/kiosk.sh" "$APP_DIR/kiosk.sh"
  install -m 755 "$UPLOAD_DIR/health.sh" "$APP_DIR/health.sh"
  # Room-to-sensor mapping: edited in the repo (server/rooms.json), so it is
  # replaced on every deploy.
  install -m 644 "$UPLOAD_DIR/rooms.json" "$APP_DIR/rooms.json"
  # Name days: not in git, so a deploy from a fresh clone comes without them.
  if [ -f "$UPLOAD_DIR/namedays.json" ]; then
    install -m 644 "$UPLOAD_DIR/namedays.json" "$APP_DIR/namedays.json"
  fi

  # Settings file: created once, never overwritten (it will hold API keys).
  if [ ! -f "$APP_DIR/info-display.env" ]; then
    install -m 600 "$UPLOAD_DIR/info-display.env.example" "$APP_DIR/info-display.env"
  fi
}

install_service() {
  log "Installing and restarting the $SERVICE service"
  # systemd starts the backend at boot (thanks to "linger", see setup) and
  # restarts it if it crashes. A user service needs no sudo.
  mkdir -p "$UNIT_DIR"
  cat >"$UNIT_DIR/$SERVICE.service" <<EOF
[Unit]
Description=Info display backend

[Service]
WorkingDirectory=$APP_DIR
EnvironmentFile=$APP_DIR/info-display.env
ExecStart=$APP_DIR/info-display
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
EOF
  systemctl --user daemon-reload
  systemctl --user enable --quiet "$SERVICE"
  systemctl --user restart "$SERVICE"
}

check_backend() {
  local port
  port="$(sed -n 's/^PORT=//p' "$APP_DIR/info-display.env")"
  local url="http://127.0.0.1:${port:-3000}/"
  log "Checking the backend at $url"
  for _ in $(seq 1 15); do
    if curl -fs "$url" >/dev/null; then
      log "Backend is up"
      return
    fi
    sleep 1
  done
  echo "Backend did not respond. Status and last log lines:" >&2
  systemctl --user status "$SERVICE" --no-pager -n 20 >&2 || true
  exit 1
}

reload_kiosk() {
  # kiosk.sh restarts Chromium automatically, so stopping it reloads the page.
  if pkill -f 'chromium.*--kiosk'; then
    log "Kiosk browser restarted"
  fi
}

# raspi-config options differ a little between OS versions: warn, don't stop.
raspi() {
  sudo raspi-config nonint "$@" || echo "warning: raspi-config $* failed" >&2
}

setup_kiosk() {
  log "Configuring the Pi as a kiosk"
  if ! command -v labwc >/dev/null; then
    echo "The labwc desktop was not found. Install 'Raspberry Pi OS with desktop' (Bookworm or newer)." >&2
    exit 1
  fi
  # Chromium comes with the desktop OS; the package name varies by version.
  if ! command -v chromium >/dev/null && ! command -v chromium-browser >/dev/null; then
    sudo apt-get update
    sudo apt-get install -y chromium
  fi

  raspi do_wayland W2        # use the labwc desktop (W1 = X11)
  raspi do_boot_behaviour B4 # boot to desktop, log in automatically
  raspi do_blanking 1        # 1 = never blank the screen

  # Night mode: ddcutil changes the panel's brightness over the HDMI cable.
  # It uses the I2C bus; members of the i2c group may use it without sudo
  # (takes effect at the next login, i.e. after the reboot).
  if ! command -v ddcutil >/dev/null; then
    sudo apt-get install -y ddcutil
  fi
  raspi do_i2c 0 # 0 = enable I2C
  sudo usermod -aG i2c "$USER"

  # Start this user's services (the backend) at boot, without a login.
  sudo loginctl enable-linger "$USER"

  # Start the kiosk when the desktop starts.
  local autostart="$HOME/.config/labwc/autostart"
  local line="$APP_DIR/kiosk.sh &"
  mkdir -p "$(dirname "$autostart")"
  touch "$autostart"
  grep -qxF "$line" "$autostart" || echo "$line" >>"$autostart"
}

# Automatic OS updates at night: Debian's and Raspberry Pi's (Chromium,
# kernel, firmware) packages are installed at 04:00, and the Pi restarts at
# 04:30 only if an update needs it (e.g. a new kernel). Our own app is not
# touched; it is updated only by deploy.ps1.
setup_updates() {
  log "Setting up automatic OS updates (04:00, restart 04:30 if needed)"
  if ! dpkg -s unattended-upgrades >/dev/null 2>&1; then
    sudo apt-get update
    sudo apt-get install -y unattended-upgrades
  fi
  # The same file "dpkg-reconfigure unattended-upgrades" writes: check for
  # updates and install them every day.
  sudo tee /etc/apt/apt.conf.d/20auto-upgrades >/dev/null <<'EOF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
EOF
  # Debian's own updates are in the default config; add Raspberry Pi's.
  sudo tee /etc/apt/apt.conf.d/52info-display >/dev/null <<'EOF'
// Written by info-display's install.sh --setup.
Unattended-Upgrade::Origins-Pattern {
  "origin=Raspberry Pi Foundation,codename=${distro_codename}";
};
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "04:30";
Unattended-Upgrade::Remove-Unused-Dependencies "true";
EOF
  # Install at 04:00 sharp instead of a random time around 06:00, when
  # someone may be looking at the screen. The empty OnCalendar= clears the
  # default time first.
  sudo mkdir -p /etc/systemd/system/apt-daily-upgrade.timer.d
  sudo tee /etc/systemd/system/apt-daily-upgrade.timer.d/info-display.conf >/dev/null <<'EOF'
[Timer]
OnCalendar=
OnCalendar=*-*-* 04:00
RandomizedDelaySec=0
EOF
  sudo systemctl daemon-reload
  sudo systemctl restart apt-daily-upgrade.timer
}

install_app
if [ "${1:-}" = "--setup" ]; then
  setup_kiosk # first, so the sudo password is asked right at the start
  setup_updates
fi
install_service
check_backend
if [ "${1:-}" = "--setup" ]; then
  log "Setup done. Reboot the Pi to start the kiosk: sudo reboot"
else
  reload_kiosk
fi
rm -rf "$UPLOAD_DIR"
