# Explaining NexusStream in a fresher interview

## A 45-second introduction

NexusStream is a Go event broker I worked on to understand what happens between a producer sending an event and a consumer processing it. In standalone mode it stores messages in checksummed, append-only segments. In clustered mode I integrated HashiCorp Raft and Bolt to replicate commands across three local processes. I tested killing a leader, replaying batches and checking every record after restart. The most useful experiment was comparing one write per request with 32 records per request. Batching shares communication and replication overhead, but it also makes a producer wait for the batch.

Adapt this to your own contribution. Be candid that the implementation was AI-assisted. Only claim parts you can trace, change and demonstrate. Do not claim to have implemented Raft or operated a production deployment.

## Learn in this order

1. Run the standalone broker. Follow a put through main.go, broker.go, journal.go and codec.go. Find where Sync occurs relative to the acknowledgement.
2. Read groups.go and consume.go. Draw a five-record log and mark the next unread offset after two records.
3. Follow the replicated path in route.go and cluster.go. Locate the library calls responsible for election, proposal and committed reads.
4. Read batch.go and load.go. Explain why a benchmark of 1,000 records in groups of 32 sends 32 write requests, including an eight-record final batch.
5. Run scripts/rehearse.sh. Point to the leader change, replay and cold restart. Then demonstrate scripts/studio.sh and explain what the chart measures.
6. Optional advanced discussion: show docs/INDEPENDENT-PARTITIONS.md and the independent partition demo. Start with the shared leader model unless asked about scaling.

## Common follow-up questions

**Why Go?** Goroutines make it convenient to serve several connections. The broker still needs a cap on open handlers and a mutex around shared mutable state. Find the channel of 128 slots in broker.go.

**What happens if a reply is lost?** The client cannot infer whether a write committed. A retry with the same ID and same content returns the previous result. Reusing that ID with different content is rejected. Deduplication metadata consumes memory.

**Why three voters?** A majority is two. Losing one leaves enough votes to elect a leader and keep committing. Losing two leaves the surviving replica unable to form a majority. Three processes on one Mac still share one hardware failure domain.

**What does an offset mean?** It is a position within one partition. A committed consumer offset names the next record to read. Order across partitions is undefined.

**What if the consumer crashes?** If output succeeded but the checkpoint did not, a page may be replayed. This is at-least-once processing under retries while data remains available. External effects must be idempotent.

**How is time lookup faster?** On append, remember the absolute position of the latest backward timestamp. If that position is at or before the retained start, the remaining timestamps are sorted and binary search is valid. Otherwise scan from the beginning for the earliest match. The fast path is O(log n), fallback O(n). TestSeekAgainstScan compares with a simple scan through retention and snapshot restores.

**Why can commit index exceed the number of events?** A Raft command can represent a whole batch. Other entries can represent metadata and read barriers. The dashboard measures retained counts and local commit minus applied, not consumer lag or throughput.

**Where is the bottleneck?** Standalone syncs each journal command. Cluster commits involve majority replication. A shared leader also serializes writes. Measure before assigning a cause. The data set and ID table are memory-resident, and the standalone journal has no online physical compactor.

## Historical batching measurement (not a final-release benchmark)

A previous development run on Apple Silicon with Go 1.27.5, a local three-process shared group, 8 workers, 256-byte values and 1,000 acknowledged records per case. These figures are historical development data, not a benchmark of this cleaned release.

| Records/request | Records per second | p50 | p99 |
| --- | ---: | ---: | ---: |
| 1 | 137.4 | 56.71 ms | 83.48 ms |
| 32 | 6,078.1 | 38.77 ms | 54.19 ms |

That is about 44.2 times the throughput in one short run. It is not sustained throughput, and it does not establish a general improvement in latency. The benchmark assigns batch completion time to each record and omits batch-fill delay. Re-run `bash compare.sh` on the exact release and machine you intend to discuss before putting any performance figures on your resume.

## Practice without memorizing
- Predict what the dashboard shows if a follower lags by three entries. Check the calculation in web/app.js.
- Change the consumer page limit, add a test and describe how replay size changes.
- Explain the two storage paths without using the phrases “Kafka clone” or “exactly once.”
