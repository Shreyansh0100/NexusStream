# NexusStream React dashboard

The Go binary embeds the built files in web/. Run bash scripts/studio.sh from the repository root to start a local three-node demo. No Node.js installation is needed for that command.

## Editing the UI

Use Node.js 22 and npm. From the repository root run

```sh
npm --prefix frontend ci
npm --prefix frontend run build
go test ./...
```

Commit both the source and web/app.js. Restart the local studio after rebuilding. For an existing server, rebuild the Go binary and restart the studio service through your deployment process. A Git push alone only changes the repository unless deployment automation is configured.

## How it works

- app.jsx owns the selected topology and pause state.
- telemetry.js fetches GET /api/cluster, waits two seconds after completion and then polls again. The cleanup function cancels pending work on pause or topology change.
- dashboard.jsx renders the metrics, topology, progress and topic cards. The cluster response already contains partition counts. Only leaders contribute to totals. Each topic keeps its name as its React key. The previous counts remain visible when a request fails or a leader is missing.
- playground.jsx uses the original HTTP endpoints to create topics, publish, poll and commit. Changing a consumer selection clears the pending commit. Publishing selects the acknowledged partition. Poll again after committing to refresh lag.

## Quick check

Scroll to the topics and watch several updates. Counts should change without the cards disappearing. Pause and resume. Publish an event to events, poll, change the consumer group and verify that Commit is disabled. Poll again and commit. Independent mode needs its separate nine-process lab.
