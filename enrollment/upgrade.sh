#!/bin/sh
# In-place upgrade for the native Naiwa telemetry service. No enrollment code.
set -eu
umask 077
export PATH=/usr/sbin:/usr/bin:/sbin:/bin

fail() { printf '%s\n' "$*" >&2; exit 1; }
[ "$(id -u)" = 0 ] || fail 'Run as root or use sudo/doas.'
[ "$(uname -s)" = Linux ] || fail 'This updater requires Linux.'
case "${1:-linux}" in
  linux) ;;
  docker) fail 'Docker uses an image. Rebuild and replace the container with its existing read-only key mount.' ;;
  *) fail 'Usage: sh upgrade.sh [linux]' ;;
esac
[ "$#" -le 1 ] || fail 'No enrollment code is needed.'
case "$(uname -m)" in
  x86_64|amd64) arch=amd64; sum=@linux-amd64@ ;;
  aarch64|arm64) arch=arm64; sum=@linux-arm64@ ;;
  *) fail 'Supported architectures: amd64 and arm64.' ;;
esac
case "$sum" in ''|*[!a-f0-9]*) fail 'Missing release checksum.' ;; esac
[ "${#sum}" -eq 64 ] || fail 'Invalid release checksum.'

dir=/opt/naiwa-monitor
agent=$dir/agent
unit=/etc/systemd/system/naiwa-monitor.service
init=/etc/init.d/naiwa-monitor
work=$dir/.upgrade
trusted() {
  [ ! -L "$1" ] || return 1
  case "$(stat -c '%u:%a' "$1")" in
    0:[0-7][0145][0145]) return 0 ;;
    *) return 1 ;;
  esac
}
trusted /opt && trusted "$dir" && [ -d "$dir" ] || fail 'No safe native Naiwa installation found.'
[ -f "$agent" ] && [ -x "$agent" ] && trusted "$agent" ||
  fail 'No native agent. Docker installations need an image update with the existing key mount.'
[ -f "$dir/node.key" ] && [ -s "$dir/node.key" ] && trusted "$dir/node.key" ||
  fail 'Missing or unsafe node identity.'
if [ -d /run/systemd/system ] && [ -f "$unit" ] && trusted "$unit" &&
   grep -Fxq "ExecStart=$agent run %d/key" "$unit"; then
  mode=systemd
elif [ -x /sbin/openrc-run ] && [ -f "$init" ] && trusted "$init" &&
     grep -Fxq "command=$agent" "$init"; then
  mode=openrc
else
  fail 'Expected the original Naiwa systemd or OpenRC service.'
fi
control() {
  if [ "$mode" = systemd ]; then
    systemctl "$1" naiwa-monitor
  else
    rc-service naiwa-monitor "$1"
  fi
}
healthy() {
  if [ "$mode" = systemd ]; then
    systemctl is-active --quiet naiwa-monitor || return 1
    pid=$(systemctl show -p MainPID --value naiwa-monitor) || return 1
    [ "/proc/$pid/exe" -ef "$agent" ]
  else
    # supervise-daemon can stay alive while a failed child is waiting to respawn.
    control status >/dev/null || return 1
    for exe in /proc/[0-9]*/exe; do
      if [ "$exe" -ef "$agent" ]; then return 0; fi
    done
    return 1
  fi
}
checksum() {
  printf '%s  %s\n' "$sum" "$1" | sha256sum -c - >/dev/null 2>&1
}
mkdir "$work" || fail "Another upgrade is running or needs recovery. Check $work."
swapping=0
finish() {
  rc=$?
  trap - EXIT
  trap '' HUP INT TERM
  set +e
  if [ "$swapping" = 1 ] && [ ! -e "$work/new" ]; then
    rc=1
    if ! mv -f "$work/previous" "$agent"; then
      printf 'Rollback failed. Previous binary retained in %s/previous.\n' "$work" >&2
      exit 1
    fi
    if [ "$mode" = systemd ]; then systemctl reset-failed naiwa-monitor >/dev/null 2>&1; fi
    control restart || control start
    sleep 3
    if healthy; then
      echo 'Upgrade failed. Previous service restored.' >&2
    else
      echo 'Previous binary restored. Check the naiwa-monitor service manually.' >&2
    fi
  fi
  rm -f "$work/new" "$work/previous"
  rmdir "$work"
  exit "$rc"
}
trap finish EXIT
trap 'exit 1' HUP INT TERM
healthy || fail 'Service is stopped or the installation is not standard. No changes made.'
if checksum "$agent"; then echo 'Naiwa is already up to date.'; exit 0; fi
curl -q --proto '=https' --tlsv1.2 --fail --silent --show-error --connect-timeout 15 --max-time 180 \
  "https://monitor.example.com/probe/files/linux-$arch" -o "$work/new"
checksum "$work/new" || fail 'Agent checksum mismatch. No changes made.'
chmod 755 "$work/new"
healthy || fail 'Service state changed during download. No changes made.'
# Both names live on the installation filesystem. Keep the original inode for rollback.
ln "$agent" "$work/previous"
swapping=1
mv -f "$work/new" "$agent"
control restart
sleep 3
healthy || fail 'New agent failed to start.'
sleep 3
healthy && checksum "$agent" || fail 'New agent failed verification.'
swapping=0
echo 'Naiwa upgraded. Verify the latest telemetry in the dashboard.'
