#!/usr/bin/env bash
set -euo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
WORK=$(mktemp -d "$HERE/scratch.XXXXXX")
trap 'if (( $? != 0 )); then tail -20 "$WORK"/ULOG.* 2>/dev/null; fi; tmshutdown -y >/dev/null 2>&1 || true; tmipcrm -y >/dev/null 2>&1 || true; rm -rf "$WORK"' EXIT

if [[ -z "${TUXDIR:-}" ]]; then
  echo "TUXDIR is not set" >&2; exit 1
fi
export TUXDIR=$(cd "$TUXDIR" && pwd -P)
export PATH="$TUXDIR/bin:$PATH"
export LD_LIBRARY_PATH="$TUXDIR/lib:${LD_LIBRARY_PATH:-}"
export CGO_CFLAGS="-I$TUXDIR/include"
export CGO_LDFLAGS="-L$TUXDIR/lib -Wl,-rpath,$TUXDIR/lib"
if [[ -f "$TUXDIR/lib/libtirpc.so" ]]; then
  CGO_LDFLAGS="$CGO_LDFLAGS -ltirpc"
  export CGO_LDFLAGS
fi

HOST=$(hostname)
IPCKEY=$(( (RANDOM % 20000) + 40000 ))
QMKEY=$(( (RANDOM % 20000) + 55000 ))
export TUXCONFIG="$WORK/tuxconfig"
export QMCONFIG="$WORK/QUE"
if [[ -x "$TUXDIR/bin/fux" ]]; then
  mkdir -p "$QMCONFIG"
fi
export APPDIR="$WORK"
echo "QMCONFIG=$QMCONFIG" > "$WORK/env"
export FLDTBLDIR32="$(cd "$HERE/../testdata" && pwd -P):$TUXDIR/udataobj"
export FIELDTBLS32="fields,Usysfl32,tpadm"
export FIELDTBLS="fields"

cat > "$WORK/ubb" <<EOF
*RESOURCES
IPCKEY $IPCKEY
MASTER fuxapp
SECURITY NONE
MODEL SHM
LDBAL N
BLOCKTIME 3

*MACHINES
"$HOST" LMID=fuxapp APPDIR="$WORK" TUXCONFIG="$TUXCONFIG" TUXDIR="$TUXDIR" ENVFILE="$WORK/env" TLOGDEVICE="$WORK/tlog"

*GROUPS
G1 LMID=fuxapp GRPNO=1 TMSNAME=TMS TMSCOUNT=2
QGROUP1 LMID=fuxapp GRPNO=2 TMSNAME=TMS_QM TMSCOUNT=2 OPENINFO="TUXEDO/QM:$QMCONFIG:QSPACE"

*SERVERS
goserver SRVGRP=G1 SRVID=1
TMQUEUE SRVGRP=QGROUP1 SRVID=10 CLOPT="-s QSPACE:TMQUEUE"

*SERVICES
TOUPPER
ECHO_FML
FAIL_WITH_REPLY
EOF

go build -o "$WORK/goserver" "$HERE/server"
go build -o "$WORK/goclient" "$HERE/client"

tmloadcf -y "$WORK/ubb"
tmadmin <<EOF
crdl -z "$WORK/tlog" -b 500
crlog -m fuxapp
EOF
if [[ -x "$TUXDIR/bin/fux" ]]; then
  QM_INIT=""
else
  QM_INIT="crdl $QMCONFIG 0 2000"
fi
qmadmin <<EOF
$QM_INIT
qspacecreate QSPACE $QMKEY 400 2 20 20 2 "" y 16
qopen QSPACE
qcreate QNAME time none 1 1 100% 0% ""
EOF

tmboot -y
"$WORK/goclient"
tmshutdown -y
