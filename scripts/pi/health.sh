#!/usr/bin/env bash
# Runs ON THE PI (started by scripts/pi-health.ps1 over SSH): a quick health
# report. Read-only, needs no sudo (the user is in the adm group, which may
# read the system log).

DAYS="${1:-7}"
SERVICE=info-display
export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"

section() { printf '\n\033[36m== %s\033[0m\n' "$*"; }

section "Pi"
echo "$(hostname), $(uptime -p), $(vcgencmd measure_temp)"

section "Power dips (under-voltage), last $DAYS days"
# The kernel logs each dip with its time; the log is kept across reboots.
dips="$(journalctl -k --since "-$DAYS days" --no-pager -q 2>/dev/null | grep -i 'undervoltage detected')"
if [ -n "$dips" ]; then
  echo "$dips"
  echo "($(echo "$dips" | wc -l) dips)"
else
  echo "none"
fi
# get_throttled: bits 0-3 = happening now, 16-19 = has happened since boot.
throttled="$(vcgencmd get_throttled | cut -d= -f2)"
now=$((throttled & 0xF))
echo "now: $([ "$now" -eq 0 ] && echo "OK" || echo "LOW VOLTAGE / THROTTLED ($throttled)")"

section "Memory (MB)"
free -m | sed -n 1,3p

section "Backend"
echo "service: $(systemctl --user is-active "$SERVICE")"
echo "errors and retries, last 24 h (ddcutil's own notes left out):"
journalctl _SYSTEMD_USER_UNIT="$SERVICE.service" --since "-24 h" --no-pager -q 2>/dev/null |
  grep -v ddcutil | grep -i -E 'error|fail|retry|HTTP [45]' | tail -8 || true

section "SD card"
df -h / | sed -n 2p | awk '{print $3 " used of " $2 " (" $5 ")"}'
