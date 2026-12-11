#!/usr/bin/env bash
set -euo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
WORK=$(mktemp -d "$HERE/scratch.XXXXXX")
trap 'tmshutdown -y >/dev/null 2>&1 || true; tmipcrm -y >/dev/null 2>&1 || true; rm -rf "$WORK"' EXIT

if [[ -z "${TUXDIR:-}" ]]; then
  echo "TUXDIR is not set" >&2; exit 1
fi
export TUXDIR=$(cd "$TUXDIR" && pwd -P)
export PATH="$TUXDIR/bin:$PATH"
export LD_LIBRARY_PATH="$TUXDIR/lib:${LD_LIBRARY_PATH:-}"
export CGO_CFLAGS="-I$TUXDIR/include"
export CGO_LDFLAGS="-L$TUXDIR/lib -Wl,-rpath,$TUXDIR/lib"

HOST=$(hostname)
export TUXCONFIG="$WORK/tuxconfig"
export QMCONFIG="$WORK/QUE"
export APPDIR="$WORK"
echo "QMCONFIG=$QMCONFIG" > "$WORK/env"
export FLDTBLDIR32="$(cd "$HERE/../testdata" && pwd -P)"
export FIELDTBLS32="fields"
export FIELDTBLS="fields"

cat > "$WORK/ubb" <<EOF
*RESOURCES
IPCKEY 45678
MASTER fuxapp
MODEL SHM
LDBAL N
BLOCKTIME 3

*MACHINES
"$HOST" LMID=fuxapp APPDIR="$WORK" TUXCONFIG="$TUXCONFIG" TUXDIR="$TUXDIR" ENVFILE="$WORK/env" TLOGDEVICE="$WORK/tlog"

*GROUPS
G1 LMID=fuxapp GRPNO=1 TMSNAME=TMS TMSCOUNT=2
QGROUP1 LMID=fuxapp GRPNO=2 OPENINFO="TUXEDO/QM:$QMCONFIG:QSPACE"

*SERVERS
goserver SRVGRP=G1 SRVID=1
TMQUEUE SRVGRP=QGROUP1 SRVID=10 CLOPT="-s QSPACE:TMQUEUE"

*SERVICES
TOUPPER
ECHO_FML
EOF

go build -o "$WORK/goserver" "$HERE/server"
go build -o "$WORK/goclient" "$HERE/client"

mkdir -p "$WORK/tlog"
tmloadcf -y "$WORK/ubb"
qmadmin <<EOF
qspacecreate QSPACE 63890 400 2 20 20 2 "" y 16
qopen QSPACE
qcreate QNAME time none 1 1 100% 0% ""
EOF

tmboot -y
"$WORK/goclient"
tmshutdown -y
