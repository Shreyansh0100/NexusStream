# Architecture and boundaries

## Write and replay

    CLI / producer
         |
    route.go + pool.go     discover leader, reuse TCP connections
         |
    broker.go              length + CRC32 + JSON, deadline and handler limit
         |
    admin.go / policy.go   optional TLS and credential checks
         |
         +-- standalone --> journal.go --> segment append and sync --------+
         |                                                               |
         +-- cluster -----> cluster.go --> Raft majority and Bolt log -----+
                                                                         |
                                               deterministic state machine
                                               codec.go / batch.go / groups.go
                                                                         |
                                               reply with partition and offset

Standalone replays journal frames on start. Cluster recovery uses Raft snapshots and its log. The segmented journal does not store Raft writes. Both modes keep active records in RAM.

## Consumer

    poll at group offset -> write JSON lines -> commit next offset
           ^                                          |
           +---------------- next page ---------------+

consume uses a bounded number of pages for one unmanaged group. A page has at most 100 records and a byte cap. Output failure stops before commit. A successful write to stdout does not guarantee durable downstream storage. Do not run multiple unmanaged consumers on the same group and partition.

## Live monitoring

    Browser -> local Go HTTP server on 8787 -> health reads / broker requests
            <- replica telemetry, publish acknowledgements and consumer pages

Each shared-group health sample reads three processes. Independent mode reads nine. The browser refreshes telemetry every two seconds. The chart sums retained counts once per leader. Gaps during elections reset its history. The local Control Center can publish events and poll/commit consumer offsets through broker operations; it does not expose process termination or arbitrary shell execution. It is loopback-only, not an internet-facing authentication boundary.

## What is deliberately small
- A single machine runs the demo. Independent mode is a fixed three-partition experiment.
- No automatic shard movement, multi-region protection, external side-effect transactions or disk-size guarantees.
- The sparse archive index belongs to the offline export. Online time lookup operates on retained memory.
- Read docs/DESIGN-NOTES.md for deployment limits and docs/INDEPENDENT-PARTITIONS.md for the optional failure isolation demo.
