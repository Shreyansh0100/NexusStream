#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=$(mktemp -d)
trap 'for p in $(jobs -pr); do kill "$p" 2>/dev/null || true; done; wait || true; echo "Test logs: $d"' EXIT
unset NS_SERVICE NS_TLS NS_METRICS_PORT NS_READER NS_PRODUCER
export NS_CLUSTER=1 NS_TOKEN="test-$$" NS_GZIP=1
go build -o "$d/ns" .
ns(){ "$d/ns" "$@"; }
start(){
 "$d/ns" node "$1" "$d/$1" >>"$d/$1.log" 2>&1 &
 pid[$1]=$!
}
boot(){
 for n in 1 2 3; do start "$n"; done
 sleep 1
 for n in 1 2 3; do kill -0 "${pid[$n]}" || { echo 'Ports busy or startup failure'; exit 1; }; done
 ns status
}
boot
ns request '{"Op":"create","Topic":"audit","Count":1}'
ns audit write audit 0 1024
ns audit check audit 0 1024
ns watch once
leader=$(ns request '{"Op":"health"}' | sed -n 's/.*"Leader":"\([123]\)".*/\1/p')
test -n "$leader"
echo "Killing leader $leader"
kill -KILL "${pid[$leader]}"
wait "${pid[$leader]}" 2>/dev/null || true
ns audit write audit 1024 1024
ns audit write audit 0 1024
ns audit check audit 0 2048
start "$leader"
sleep 2
kill -0 "${pid[$leader]}"
ns watch once
for i in 1 2 3; do kill "${pid[$i]}"; done
wait
echo 'Cold restart'
boot
ns audit check audit 0 2048
ns watch once
echo "PASS: leader loss, replay of 32 batches, full restart and exact order"
