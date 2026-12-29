#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
unset NS_TOKEN NS_TLS NS_METRICS_PORT
d=$(mktemp -d)
trap 'for p in $(jobs -pr); do kill "$p" 2>/dev/null || true; done; wait || true; echo "Test data and logs: $d"' EXIT
go build -o "$d/ns" .
for n in 1 2 3; do
 "$d/ns" node "$n" "$d/$n" >"$d/$n.log" 2>&1 &
 pid[$n]=$!
done
sleep 1
for n in 1 2 3; do kill -0 "${pid[$n]}" || { echo "Stop your previous cluster first"; exit 1; }; done
export NS_CLUSTER=1
"$d/ns" status | grep -F '"events":[0]'
for size in 1 32; do "$d/ns" bench 1000 "$size"; done
"$d/ns" status | grep -F '"events":[2000]'
echo 'PASS: 2000 records across the two workloads'
