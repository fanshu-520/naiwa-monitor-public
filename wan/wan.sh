#!/bin/busybox sh
set -eu
umask 077
BB=/bin/busybox
test "${#NAIWA_KEY}" = 32
test "${#NAIWA_UUID}" = 36
catcfg=/tmp/agent.yml
$BB cat >"$catcfg" <<CONFIG
server: 127.0.0.1:38173
client_secret: "$NAIWA_KEY"
uuid: "$NAIWA_UUID"
tls: false
disable_auto_update: true
disable_force_update: true
disable_command_execute: true
disable_nat: true
disable_send_query: true
skip_procs_count: true
skip_connection_count: true
report_delay: 3
CONFIG
unset NAIWA_KEY NAIWA_UUID
/cloudflared access tcp --hostname report.example.com --url 127.0.0.1:38173 &
proxy=$!
$BB sleep 2
kill -0 $proxy
/agent -c "$catcfg" &
probe=$!
trap 'kill "$probe" "$proxy" 2>/dev/null || true;exit 0' TERM INT
while kill -0 "$proxy" && kill -0 "$probe"; do $BB sleep 10; done
exit 1
