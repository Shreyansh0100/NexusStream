#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
go build -o ns .
trap 'for p in $(jobs -pr); do kill "$p" 2>/dev/null || true; done; wait || true' EXIT
for n in 1 2 3; do
 NS_METRICS_PORT="920$n" ./ns node "$n" "data/node$n" &
done
sleep 1
echo 'In another terminal run NS_CLUSTER=1 ./ns watch'
wait
