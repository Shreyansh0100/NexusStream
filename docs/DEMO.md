# Three-minute recruiter walkthrough

This walkthrough is designed to show a real broker workflow, not just a dashboard full of numbers. Run it locally from the repository root. Stop other NexusStream processes first.

## 1. Start the live Control Center

```bash
bash scripts/studio.sh
```

Open <http://127.0.0.1:8787>. The script starts three local broker processes and generates sample orders, payments and shipments. Point out:

- the elected leader and follower replicas;
- each node's role, Raft term, commit index and applied index;
- topic and retained-record counts;
- the distinction between a live health sample and a durable broker acknowledgement.

## 2. Publish and consume a real event

In the Producer Console, publish a small JSON event to a topic. Use a key if you want the broker to route it consistently. Explain the acknowledgement's topic, partition and offset.

In the Consumer Console, poll the same topic and partition using the `recruiter-demo` group. Inspect the returned record, then commit the next offset. Poll again and show how the committed checkpoint affects what the consumer reads next.

These controls call the broker operations; the UI does not invent publish acknowledgements or consumer records.

## 3. Explain recovery

Stop the studio with `Ctrl+C`. Then run:

```bash
bash scripts/rehearse.sh
```

The script starts its own isolated three-process cluster, writes ordered records, terminates the elected leader, continues after a replacement is elected, restarts the failed process and verifies the ordered data after a cold restart. This is a single-machine process-failure exercise—not a multi-machine outage test.

## 4. Close with architecture

Use [Architecture and data flow](ARCHITECTURE.md) to trace a producer request through routing, the broker and the replicated state machine. Be ready to distinguish standalone journal durability from clustered Raft replication. Use [Design decisions and limitations](DESIGN-NOTES.md) for trade-offs and guarantees.

## Optional follow-up

The independent partition experiment is more advanced. See [Independent partition replication](INDEPENDENT-PARTITIONS.md). It runs nine processes on one machine and demonstrates partition-level quorum isolation; do not describe it as a nine-server deployment.
