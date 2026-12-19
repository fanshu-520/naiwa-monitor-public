#!/bin/sh
# Run inside the staging directory containing client, gateway, go.mod, go.sum
# and the agent v2.12.0 proto directory.
set -eu
mkdir -p out
export CGO_ENABLED=0 GOMAXPROCS=2
go mod verify
go build -mod=readonly -trimpath -o gateway-bin ./gateway
for target in linux-arm64 linux-amd64 windows-amd64 windows-arm64; do
 GOOS=${target%-*} GOARCH=${target#*-} go build -mod=readonly -trimpath -ldflags '-s -w' -o "out/$target" ./client
done
python3 - <<'PY'
import hashlib,pathlib as p
for file in ('install.sh','install.ps1','upgrade.sh'):
 s=p.Path(file).read_text()
 for name in ('linux-amd64','linux-arm64','windows-amd64','windows-arm64'):
  s=s.replace('@'+name+'@',hashlib.sha256(p.Path('out',name).read_bytes()).hexdigest())
 p.Path('out',file).write_text(s)
ui=p.Path('../web/enroll.js')
if ui.is_file():
 digest=hashlib.sha256(p.Path('out/upgrade.sh').read_bytes()).hexdigest()
 import re
 result,n=re.subn(r"const upgradeHash='(?:@upgrade-sha256@|[a-f0-9]{64})'", "const upgradeHash='"+digest+"'", ui.read_text())
 if n!=1: raise SystemExit('Upgrade hash marker not found')
 ui.write_text(result)
PY
sh -n out/install.sh
sh -n out/upgrade.sh
sha256sum out/*
