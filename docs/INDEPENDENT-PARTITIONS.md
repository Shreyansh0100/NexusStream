# Independent partition replication

The default cluster mode uses a shared Raft leader. This optional experiment runs three independent Raft groups. Each owns one partition of events and has three voting replicas. Replica IDs are logical node numbers. All nine processes run on the same machine. Do not present this as a nine-machine benchmark.

## From the project root

    bash scripts/verify.sh

Requires Go 1.23+, race toolchain, curl and bash. Stop earlier test clusters first. The new client ports are 17401–17403, 17411–17413 and 17421–17423. Raft uses the corresponding ports plus 100. No credentials are needed for the local demo.

    bash scripts/partitions.sh demo

Starts isolated data directories. Kills the current partition 0 leader, confirms replacement, then kills a second voter in the same group. Checks that the client cannot discover a leader for P0 and that P1 and P2 still acknowledge writes. Expect about ten seconds with no output during the leader discovery timeout. Restarts the voters, retries a previous ID and checks the ordered records via each leader. Health checks require every replica to report the right count and zero local commit-to-apply gap. This does not compare follower payloads or simulate a full machine outage.

## Interactive mode

Terminal A:
    go build -o ns .
    bash scripts/partitions.sh serve

Terminal B, in the same directory:
    ./ns topology
    ./ns shard '{"Op":"put","Part":1,"Value":"order created","ID":"order42"}'
    ./ns shard '{"Op":"get","Part":1,"Offset":0}'
    ./ns shard '{"Op":"put","Key":"alice","ID":"message1","Value":"keyed event"}'
    ./ns shard '{"Op":"bounds","Part":1}'

Ctrl+C stops the launcher. It keeps data in data/partitioned. A key overrides Part on single writes. Use the returned partition for reads. Each group has its own election term, snapshots, deduplication IDs, offsets and Bolt-backed Raft log. Identical IDs in two different partitions are independent. No ordering or atomic commit across partitions. Use the same key, ID and payload on retries. An ambiguous transport failure is returned to the caller. Redirects can be retried because the wrong leader explicitly declined the operation.

Only shard and topology address this mode. Existing commands such as bench, watch and put still use standalone or NS_CLUSTER=1. Do not attribute their throughput to the new mode. The new mode has a fixed events topic with three partitions, manual poll/commit and no shared membership coordinator, partition migration or Kubernetes mode. It retains records in RAM and restores from snapshots and logs. Independent leaders improve failure isolation but add election, connection and memory overhead. The archive tool remains standalone-only.
