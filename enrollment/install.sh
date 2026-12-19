#!/bin/sh
set -eu
umask 077
[ "$(id -u)" = 0 ] || { echo 'Use root or sudo.' >&2; exit 1; }
case "$(uname -m)" in
 x86_64|amd64) arch=amd64; sum=@linux-amd64@;;
 aarch64|arm64) arch=arm64; sum=@linux-arm64@;;
 *) echo 'Supported: Linux amd64 or arm64.' >&2; exit 1;;
esac
dir=/opt/naiwa-monitor
unit=/etc/systemd/system/naiwa-monitor.service
init=/etc/init.d/naiwa-monitor
export PATH=/usr/sbin:/usr/bin:/sbin:/bin:$PATH
if [ -e "$init" ] || [ -L "$init" ];then echo 'OpenRC service already exists';exit 1;fi
if [ -e "$dir" ] || [ -L "$dir" ] || [ -e "$unit" ]; then echo 'Existing Naiwa installation. No changes made.' >&2;exit 1; fi
mode=$1
case "$mode" in
 linux)
  if [ -d /run/systemd/system ];then
   if [ "$(systemctl --version|awk 'NR==1{print $2}')" -lt 247 ];then echo 'Requires systemd 247+ or use Docker';exit 1;fi
  elif [ -f /etc/alpine-release ] && [ -x /sbin/openrc-run ];then
   for cmd in rc-service rc-update supervise-daemon addgroup adduser install;do command -v "$cmd" >/dev/null || { echo "Required: $cmd";exit 1; };done
   mode=openrc
   if id naiwamon >/dev/null 2>&1 || grep -q '^naiwamon:' /etc/group;then echo 'Existing naiwamon account; no changes made.';exit 1;fi
  else
   echo 'Requires Alpine OpenRC, systemd 247+ or Docker' >&2;exit 1
  fi;;
 docker) docker info >/dev/null
  if docker container inspect naiwa-monitor >/dev/null 2>&1;then echo 'Container exists';exit 1;fi;;
 *) exit 1;;
esac
[ -d /opt ] || mkdir -m755 /opt
work=$(mktemp -d /opt/.naiwa.XXXXXX)
trap 'rm -f "$work/agent" "$work/Dockerfile" "$work/certs" "$work/key"; rmdir "$work" || true' EXIT
curl --fail --silent --show-error --max-time 180 "https://monitor.example.com/probe/files/linux-$arch" -o "$work/agent"
printf '%s  %s\n' "$sum" "$work/agent" | sha256sum -c -
chmod 755 "$work/agent"
if [ "$mode" = docker ];then
 for ca in /etc/ssl/certs/ca-certificates.crt /etc/pki/tls/certs/ca-bundle.crt /etc/ssl/cert.pem;do
  if [ -s "$ca" ];then cp "$ca" "$work/certs";break;fi
 done
 chmod 644 "$work/certs"
 cat >"$work/Dockerfile" <<'DOCKER'
FROM scratch
COPY agent /agent
COPY certs /etc/ssl/certs/ca-certificates.crt
USER 65532:65532
ENTRYPOINT ["/agent","run","/node.key"]
DOCKER
 docker build --network=none -q -t naiwa-monitor:1 "$work" </dev/null
fi
"$work/agent" enroll "$work/key"
mkdir -m 700 "$dir"
install -m600 "$work/key" "$dir/node.key"
if [ "$mode" = docker ];then
 chown 65532:65532 "$dir/node.key"
 docker run -d --name naiwa-monitor --restart unless-stopped --read-only --security-opt=no-new-privileges --cap-drop=ALL --pids-limit=96 --memory=128m --mount "type=bind,src=$dir/node.key,dst=/node.key,readonly" naiwa-monitor:1
elif [ "$mode" = openrc ];then
 addgroup -S naiwamon
 adduser -S -D -H -G naiwamon -s /sbin/nologin naiwamon
 install -m755 "$work/agent" "$dir/agent"
 chgrp naiwamon "$dir" "$dir/node.key"
 chmod 750 "$dir"
 chmod 640 "$dir/node.key"
 cat >"$init" <<'OPENRC'
#!/sbin/openrc-run
description="Naiwa metrics only agent"
supervisor=supervise-daemon
command=/opt/naiwa-monitor/agent
command_args="run /opt/naiwa-monitor/node.key"
command_user="naiwamon:naiwamon"
pidfile="/run/naiwa-monitor.pid"
respawn_delay=12
respawn_max=0
umask=077
depend() {
    need net
    after firewall
}
OPENRC
 chmod 755 "$init"
 rc-update add naiwa-monitor default
 rc-service naiwa-monitor start
 sleep 2
 rc-service naiwa-monitor status
else
 install -m755 "$work/agent" "$dir/agent"
 chmod 755 "$dir"
 cat >"$unit" <<'UNIT'
[Unit]
Description=Naiwa metrics only agent
After=network-online.target
Wants=network-online.target
[Service]
DynamicUser=yes
LoadCredential=key:/opt/naiwa-monitor/node.key
ExecStart=/opt/naiwa-monitor/agent run %d/key
Restart=always
RestartSec=12
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=true
PrivateTmp=yes
PrivateDevices=yes
ProtectKernelTunables=yes
ProtectControlGroups=yes
CapabilityBoundingSet=
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK
[Install]
WantedBy=multi-user.target
UNIT
 chmod 644 "$unit"
 systemctl daemon-reload
 systemctl enable --now naiwa-monitor
 systemctl is-active naiwa-monitor
fi
echo 'Service started. Check the reporting status in Naiwa.'
