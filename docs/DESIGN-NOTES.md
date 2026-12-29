# Design decisions and implementation notes

## Write path
An application calls put or batch. A TCP connection carries length and CRC32 followed by JSON. A pool retains up to 12 idle connections per address in each CLI process. The client caches the discovered leader. Redirects can be retried. After an ambiguous transport failure, a write may have committed. Retry it explicitly with the original ID. A batch is one ordered append to one partition. Ordering between concurrent producers follows acceptance order. A durable application should checkpoint progress after side effects and make downstream operations idempotent.

Standalone: request → authentication → journal append → fsync → state machine → acknowledgement.
Cluster: request → leader → Raft proposal → majority replication → state machine → acknowledgement.
The two modes use different storage. HashiCorp Raft and Bolt provide the replicated log. All partitions share one leader. This sacrifices horizontal write scaling in exchange for one deterministic ordering. The custom segmented journal only serves standalone mode.

## Read path
The leader verifies authority and waits for a Raft barrier before a normal read. The monitor samples local broker health and may be stale. Commit index counts Raft entries including barriers. One batch can represent 32 records, so the index and record count will often differ. The monitor's rate measures changes in retained counts. A full retention window can yield zero net change even during heavy traffic.

## Reliability limits
No exactly-once claim. A write with an ID stores a digest over operation, explicit partition, key and value. The same topic/ID with different content is rejected. This table can grow unbounded. Consumers explicitly renew 15-second leases and must refresh their epoch after membership changes. Timestamps depend on host clocks. Retention can overtake a stalled consumer. Query bounds and decide how to resume. Counts cap retained records, not memory bytes, journal size or deduplication state.

## Experiments
1. Compare 1 and 32 records per request with bash compare.sh. Inspect p99 as well as throughput. The timer includes constructing the request and waiting for acknowledgement. Each item in a batch gets the same latency. There is no batch-fill delay. The default test uses 8 workers, 256-byte values and 1,000 records per case. Run multiple trials and state hardware when publishing.
2. Run bash scripts/rehearse.sh. Read the election messages and compare leader identity before and after. Verification checks every ordered value with a unique sequence number via paged reads. It does not simulate a power cut or simultaneous loss of two machines.
3. Run NS_INTEGRATION=1 go test -race -coverprofile=coverage.out ./... and go tool cover -func=coverage.out. Optional fuzzing: go test -fuzz FuzzFrame -fuzztime 15s.
4. Trace a request through route.go → broker.go → cluster.go → codec.go → batch.go. Explain why the timestamp is assigned before the command enters Raft.

## Deployment
Use a private local development cluster only. Build with docker build -t nexusstream:local . then load that image into your local Kubernetes nodes. Have a default StorageClass and a Secret named nexus-credentials containing a token key. Run helm lint deploy/nexus, helm template ns deploy/nexus and review the manifests before installing with helm install ns deploy/nexus. Check kubectl get pods and kubectl exec ns-0 -- /ns status. The chart requests three PVCs, each 2 GiB. Peer traffic is plaintext. Only use a trusted network with NetworkPolicy enforcement. TCP probes indicate a listening process, not quorum. Actual Kubernetes/Docker runtime deployment was not validated here.
