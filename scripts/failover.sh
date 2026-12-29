#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=$(mktemp -d)
trap 'for p in $(jobs -pr); do kill "$p" 2>/dev/null || true; done; wait || true; echo "Logs and data: $d"' EXIT
go build -o "$d/ns" .
for n in 1 2 3; do
 "$d/ns" node "$n" "$d/$n" >"$d/$n.log" 2>&1 &
 pid[$n]=$!
done
sleep 1
for n in 1 2 3; do kill -0 "${pid[$n]}"; done
export NS_CLUSTER=1
"$d/ns" put before-election
leader=$("$d/ns" request '{"Op":"health"}' | sed -n 's/.*"Leader":"\([123]\)".*/\1/p')
test -n "$leader"
echo "Stopping leader $leader"
kill -KILL "${pid[$leader]}"
wait "${pid[$leader]}" 2>/dev/null || true
"$d/ns" put after-election
res=$("$d/ns" get)
echo "$res"
grep -q before-election <<< "$res"
grep -q after-election <<< "$res"
echo "PASS: both acknowledged records survived leader replacement"
