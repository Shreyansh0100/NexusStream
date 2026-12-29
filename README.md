# NexusStream

**A Go-based event broker lab featuring durable standalone storage, Raft-replicated clustering, partitioned streams, consumer groups, and a live Control Center.**

NexusStream is an educational systems project. It is designed to make broker internals observable and reproducible on a developer machine—not to claim production-grade, multi-region operation.

## Highlights

- TCP broker protocol with framed, checksummed requests.
- Standalone append-only journal with durable writes.
- Three-process shared Raft group using HashiCorp Raft and BoltDB.
- Topic partitions, keyed routing, batching, retry IDs and duplicate detection.
- Consumer groups, polling, checkpoints, lag and retention.
- Offline journal archive and indexed lookup.
- Optional independent Raft replication experiment for three partitions.
- Go-embedded Control Center with live topology, replica telemetry, event publishing, consumer polling and offset commits.
- Reproducible integration, restart and leader-failure exercises.

## Quick start

**Requirements:** Go 1.23+, macOS or Linux, Bash and curl. Dependencies are vendored, so the project can build without downloading Go modules. Race tests may require a C compiler.

```bash
# Run the test suite and local verification workflow
bash scripts/verify.sh

# Start the interactive three-process lab
bash scripts/studio.sh
```

Open <http://127.0.0.1:8787> for the Control Center. The studio script starts three local broker processes, generates sample events and serves the dashboard. Press `Ctrl+C` to stop it.

## Repository map

```text
NexusStream/
├── .github/workflows/       # CI verification
├── deploy/nexus/            # Experimental Helm chart
├── docs/                    # Architecture, design, demo and interview notes
├── scripts/                 # Local cluster, demo, failover and verification scripts
├── vendor/                  # Vendored Go dependencies
├── web/                     # Embedded Control Center assets
├── *_test.go                # Unit, integration and benchmark tests
├── *.go                     # Broker, storage, Raft, routing and CLI implementation
├── Dockerfile
├── compose.yaml
├── go.mod / go.sum
└── README.md
```

The Go implementation and its tests stay at the repository root because this is one Go executable built from a single `main` package. Tests are kept beside the implementation they exercise. The UI, operational scripts, deployment experiments and explanatory material are separated into their own directories.

## Documentation

- [Architecture and data flow](docs/ARCHITECTURE.md)
- [Three-minute recruiter demo](docs/DEMO.md)
- [Control Center guide and safety boundary](docs/CONTROL_CENTER.md)
- [Design decisions and limitations](docs/DESIGN-NOTES.md)
- [Interview preparation](docs/INTERVIEW.md)
- [Independent partition experiment](docs/INDEPENDENT-PARTITIONS.md)
- [Publishing and deployment notes](docs/DEPLOYMENT.md)

## Verify

```bash
bash scripts/verify.sh
```

The script runs `go vet`, race-enabled tests, a timestamp benchmark, a standalone demo, a three-process failover/restart rehearsal and a batching comparison. It uses local ports; stop other NexusStream labs before running it. The optional independent-partition lab is separate: run `bash scripts/partitions.sh demo` when you want to explore it. The failure exercises run multiple broker processes on one machine and do not simulate independent machine or data-center failures.

## Run the broker manually

Start the shared three-node cluster:

```bash
bash scripts/cluster.sh
```

In another terminal:

```bash
export NS_CLUSTER=1
./ns put hello
./ns get
./ns status
```

See the architecture and demo guides for consumer groups, partitions, storage, and recovery examples.

## Important limitations

- The default cluster demos run on one machine and share one hardware failure domain.
- Shared-leader mode serializes writes through one Raft group; independent partition replication is an optional fixed three-partition experiment.
- This is not a production-hardened public service. The Control Center intentionally binds to loopback. Do not expose broker, Raft or metrics ports directly to the public internet.
- Do not claim exactly-once processing, production-scale throughput, multi-host fault tolerance or a production deployment. Read the design notes before describing guarantees.

## Project provenance

This is an AI-assisted educational project. Understand and be able to explain the code you present; describe your own changes and experiments accurately. The interview guide identifies important implementation paths and limitations.
