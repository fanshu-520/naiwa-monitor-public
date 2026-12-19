#!/bin/sh
set -eu
cd "$(dirname "$0")"
src=${1:?Pass the absolute path to the upstream Nezha Agent v2.12.0 source tree}
# Keep failures visible. GitHub's Go matcher treats "filename.go: OK" as an error.
(cd "$src" && sha256sum --quiet -c - <<'SUM'
020a853a4d79a72499d322d7aa79388d1e8deb03e3bae5e21cca1549a7e63287  go.mod
b601ade68007c1618035660bd5ba4e404d7fc8b6204b0327e06f6ac31de217d5  go.sum
ac7b7eb38eef0e2f6bb00e55204ea9771a3c62c67180c79ce610511d7f2c9afd  proto/nezha.pb.go
b913779c149dd09d5873b0b8c00c631de608ec3d68d9891d2246c1dc82210b11  proto/nezha_grpc.pb.go
SUM
)
echo 'Verified all four upstream module and protocol files.'
mkdir -p proto
cp "$src/go.mod" "$src/go.sum" .
cp "$src/proto/nezha.pb.go" "$src/proto/nezha_grpc.pb.go" proto/
go mod edit -require=github.com/oschwald/maxminddb-golang@v1.13.1
# Pin the additional reader independently of the upstream agent module.
cat >>go.sum <<'SUM'
github.com/oschwald/maxminddb-golang v1.13.1 h1:G3wwjdN9JmIK2o/ermkHM+98oX5fS+k5MbwsmL4MRQE=
github.com/oschwald/maxminddb-golang v1.13.1/go.mod h1:K4pgV9N/GcK694KSTmVSDTODk4IsCNThNdTmnaBZ/F8=
SUM
go mod download github.com/oschwald/maxminddb-golang@v1.13.1
