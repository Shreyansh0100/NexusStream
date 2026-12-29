#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=$(mktemp -d)
export NS_ADDR=127.0.0.1:17400 NS_TOKEN=local-demo NS_METRICS_PORT=19200
unset NS_CLUSTER NS_TLS
go build -o ns .
trap 'for p in $(jobs -pr); do kill "$p" 2>/dev/null || true; done; wait || true; echo "Demo data: $d"' EXIT
start(){
 ./ns serve "$d" >"$d/server.log" 2>&1 &
 pid=$!
 sleep 1
 kill -0 "$pid"
}
start
./ns request '{"Op":"create","Topic":"dead","Count":1}'
./ns put '{"order":42}'
./ns put bad-json
./ns process events 0 demo
./ns request '{"Op":"get","Topic":"dead"}' | grep bad-json
./ns request '{"Op":"lag","Topic":"events","Group":"demo"}' | grep '"Info":0'
if NS_TOKEN=wrong ./ns status 2>/dev/null; then exit 1; fi
curl -fsS http://127.0.0.1:19200/metrics | grep nexus_denied_total
kill "$pid"; wait "$pid"
start
./ns get | grep order
./ns bench 100
echo "PASS: publish, dead letter, checkpoint, auth, restart and load"
