# NexusStream Control Center

The Go-embedded control center is a local operator and recruiter demo interface. It is served by `./ns studio` on `127.0.0.1:8787` and talks to the running broker processes. It is not a public admin API.

## What is live

- Cluster topology and replica telemetry come from broker `health` requests. The UI shows node role, Raft term, commit index and applied index.
- Topic counts come from the leader state for each Raft group. Counts are retained records, not lifetime throughput.
- Publishing calls the broker's existing `put` operation. A keyed event is routed by the broker's partition hash; the UI displays the actual partition and offset returned by the broker.
- Consumer polling and commits use the existing `poll`, `lag` and `commit` operations. The demo consumer group is `recruiter-demo` by default.
- Independent-partition mode is read/write against the existing `events` topic only. Creating topics is disabled in that mode because the partition experiment exposes a fixed topic layout.

## Start

```bash
bash scripts/studio.sh
```

Open <http://127.0.0.1:8787>. The script builds the Go binary, starts a fresh three-process shared Raft group, starts sample traffic, and serves the dashboard. The script uses a temporary directory and cleans up its child processes when stopped.

For a clean playground, start the cluster without generated traffic by following `docs/DEMO.md` and launch `./ns studio` with `NS_CLUSTER=1` and the same `NS_TOKEN` as the broker processes.

## Safety boundary

The server binds only to loopback and rejects non-loopback Host values. The UI exposes topic creation, event publishing, consumer polling and offset commits because those are normal broker operations useful in a local demo. It does not expose process termination, arbitrary shell execution, credential changes, or unrestricted node administration. Do not remove the loopback restriction or publish this server directly to the internet. The broker protocol, Raft peer listeners and metrics endpoints are not a hardened public service boundary.

## Reproducible failover

The UI copies `bash scripts/rehearse.sh`. Stop `scripts/studio.sh` first because both demos use the same local broker and Raft ports. Then run the rehearsal from the repository root. It creates isolated temporary data, kills the elected leader process, writes through the surviving cluster, restarts the failed node, and verifies order after a cold restart. It is a single-machine failure experiment, not a multi-host chaos test.
