#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
unset NS_TLS NS_SERVICE NS_READER NS_PRODUCER NS_METRICS_PORT NS_ADDR NS_GZIP
export NS_CLUSTER=1 NS_TOKEN="local-studio-$$"
d=$(mktemp -d)
trap 'for p in $(jobs -pr); do kill "$p" 2>/dev/null || true; done; wait || true; echo "Studio data: $d"' EXIT
go build -o ns .
for n in 1 2 3; do
 ./ns node "$n" "$d/$n" >"$d/node$n.log" 2>&1 &
 pid[$n]=$!
done
sleep 1
for n in 1 2 3; do kill -0 "${pid[$n]}" || { echo "Stop other brokers first";exit 1; };done
./ns status
./ns traffic 300 >"$d/traffic.log" 2>&1 &
echo 'Five minutes of generated sample traffic. Ctrl+C stops this lab.'
./ns studio
