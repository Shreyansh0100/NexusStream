#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
unset NS_SERVICE NS_READER NS_PRODUCER NS_TLS NS_CLUSTER NS_ADDR NS_METRICS_PORT NS_TOKEN NS_GZIP
go version
go vet ./...
NS_INTEGRATION=1 go test -count=1 -race -cover ./...
go test -run "^$" -bench BenchmarkTimestampSeek -benchtime=200ms -benchmem
go build -o ns .
bash scripts/demo.sh
bash scripts/rehearse.sh
bash compare.sh
if [[ "${NEXUSSTREAM_RUN_PARTITION_LAB:-0}" == "1" ]]; then
  bash scripts/partitions.sh
fi
echo "PASS: NexusStream verification"
