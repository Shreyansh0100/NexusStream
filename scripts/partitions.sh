#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
unset NS_SERVICE NS_METRICS_PORT NS_CLUSTER
mode=${1:-demo}
case "$mode" in
  demo) d=$(mktemp -d);unset NS_READER NS_PRODUCER NS_TLS;export NS_TOKEN="demo-$$";;
  serve) d=data/partitioned;mkdir -p "$d";;
  *) echo 'Use demo or serve';exit 1;;
esac
trap 'for pid in $(jobs -pr); do kill "$pid" 2>/dev/null || true; done; wait || true; echo "Data and logs: $d"' EXIT
go build -o "$d/ns" .
ns(){ "$d/ns" "$@"; }
start(){
 local p=$1 i=$2
 "$d/ns" replica "$p" "$i" "$d" >>"$d/$p-$i.log" 2>&1 &
 pids[$((p*10+i))]=$!
}
stop(){
 local pid=${pids[$(($1*10+$2))]}
 kill -KILL "$pid";wait "$pid" 2>/dev/null || true
}
for p in 0 1 2;do for i in 1 2 3; do start "$p" "$i";done;done
sleep 1
for pid in "${pids[@]}";do kill -0 "$pid" || { echo "Check port availability and $d/*.log";exit 1; };done
for p in 0 1 2;do ns shard "{\"Op\":\"bounds\",\"Part\":$p}";done
ns topology
if [ "$mode" = serve ];then
 echo 'Run ./ns topology and ./ns shard in another terminal. Ctrl+C stops this cluster.'
 wait
 exit 0
fi
leader(){ ns shard "{\"Op\":\"health\",\"Part\":$1}" | sed -n 's/.*"Leader":"\([123]\)".*/\1/p'; }
put(){ ns shard "{\"Op\":\"put\",\"Part\":$1,\"ID\":\"$2\",\"Value\":\"$2\"}"; }
for p in 0 1 2;do put "$p" "before-$p";done
old=$(leader 0); test -n "$old"
echo "Stopping P0 leader (replica $old)"
stop 0 "$old"
put 1 during-election
put 2 during-election
new=$(leader 0);test -n "$new";test "$new" != "$old"
put 0 replacement
echo "PASS: P0 changed leader from $old to $new and P1/P2 acknowledged writes"
other=$((6-old-new))
stop 0 "$other"
sleep 2
echo 'P0 has only one voter left'
ns topology
put 1 during-quorum-loss
put 2 during-quorum-loss
if put 0 must-fail >"$d/rejection" 2>&1;then echo "Unexpected acknowledgement from P0";exit 1;fi
cat "$d/rejection"
grep -q "no reachable leader" "$d/rejection"
echo "PASS: P0 unavailable without majority while P1 and P2 accepted writes"
start 0 "$old";start 0 "$other"
put 0 recovered
put 0 replacement
ns shardcheck
ns topology
echo 'PASS: partition isolation, election, quorum loss, retry and recovery'
