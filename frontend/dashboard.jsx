import React from "react";
import { useTelemetry } from "./telemetry";

const fmt = (n) => (n == null ? "—" : n.toLocaleString("en-US"));
const sum = (values) => values.reduce((total, n) => total + n, 0);

function Topology({ nodes, groups }) {
  return (
    <div id="topology" className="topology-grid">
      {Array.from({ length: groups }, (_, i) => {
        const replicas = nodes.filter((n) => n.Group === i);
        return (
          <div className="raft-group" key={i}>
            <div className="raft-heading">
              <b>{groups === 1 ? "SHARED RAFT GROUP" : "PARTITION " + i}</b>
              <span>
                {replicas.filter((n) => n.Role !== "Unavailable").length}/3
                ONLINE
              </span>
            </div>
            <div className="replica-row">
              {replicas.map((n) => {
                const offline = n.Role === "Unavailable";
                return (
                  <div
                    key={n.Node}
                    className={
                      "replica-node " +
                      (offline
                        ? "is-offline"
                        : n.Role === "Leader"
                          ? "is-leader"
                          : "is-follower")
                    }
                  >
                    <div className="replica-name">N{n.Node}</div>
                    <b className="replica-role">
                      {offline ? "OFFLINE" : n.Role.toUpperCase()}
                    </b>
                    <small>
                      {offline
                        ? "No response"
                        : "TERM " + fmt(n.Term) + " · COMMIT " + fmt(n.Commit)}
                    </small>
                  </div>
                );
              })}
            </div>
          </div>
        );
      })}
    </div>
  );
}

function Topics({ topics }) {
  return (
    <div id="topics" className="topic-grid">
      {topics.length === 0 && (
        <p className="empty-state">No topic data available yet.</p>
      )}
      {topics.map(([name, parts]) => (
        <div className="topic-card" key={name}>
          <div className="topic-top">
            <b>{name}</b>
            <span>{fmt(sum(parts))} records</span>
          </div>
          <div className="partition-bars">
            {parts.map((count, i) => (
              <div key={i} className="partition-stat">
                <small>P{i}</small>
                <div className="partition-track">
                  <i
                    style={{
                      width: (100 * count) / Math.max(1, ...parts) + "%",
                    }}
                  />
                </div>
                <b>{fmt(count)}</b>
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}

export default function Dashboard({ mode, paused, onMode }) {
  const { nodes, topics, transport, time, stale } = useTelemetry(mode, paused);
  const groups = mode === "shared" ? 1 : 3;
  const online = nodes.filter((n) => n.Role !== "Unavailable");
  const leaders = nodes.filter((n) => n.Role === "Leader");
  const healthy = online.length === groups * 3 && !stale;
  const disconnected = transport === "Disconnected";
  const status = disconnected
    ? "Disconnected · showing last sample"
    : !time
      ? "Connecting to brokers…"
      : healthy
        ? "All replicas reachable"
        : online.length +
          " / " +
          nodes.length +
          " replicas reachable · check node roles";
  const metrics = [
    [
      "Online replicas",
      online.length + " / " + nodes.length,
      "reachable broker processes",
    ],
    ["Active leaders", leaders.length + " / " + groups, "one per Raft group"],
    [
      "Retained records",
      stale ? "—" : fmt(sum(topics.map(([, parts]) => sum(parts)))),
      "sum of leader partition counts",
    ],
    [
      "Apply backlog",
      online.length
        ? fmt(sum(online.map((n) => Math.max(0, n.Commit - n.Applied))))
        : "—",
      "commit index − applied index",
    ],
  ];
  return (
    <section className="section section-dark" id="cluster">
      <div className="shell">
        <div className="section-heading">
          <div>
            <div className="eyebrow">02 — LIVE TELEMETRY</div>
            <h2>See the cluster breathe.</h2>
          </div>
          <div className="cluster-controls">
            <label htmlFor="mode">TOPOLOGY</label>
            <select
              id="mode"
              value={mode}
              onChange={(event) => onMode(event.target.value)}
            >
              <option value="shared">Shared Raft group · 3 nodes</option>
              <option value="split">Independent partitions · 9 nodes</option>
            </select>
          </div>
        </div>
        <div className="status-strip">
          <div>
            <span
              id="health-indicator"
              className={
                "status-indicator " +
                (disconnected || !online.length
                  ? "offline"
                  : healthy
                    ? "healthy"
                    : "degraded")
              }
            />
            <b id="status">{status}</b>
          </div>
          <span id="updated-at">
            {paused
              ? "Paused"
              : time
                ? "Updated " + time
                : "Waiting for first sample"}
          </span>
        </div>
        <div className="metric-grid" id="stats">
          {metrics.map(([name, value, desc]) => (
            <div key={name} className="metric">
              <span>{name}</span>
              <b>{time ? value : "—"}</b>
              <small>{desc}</small>
            </div>
          ))}
        </div>
        <div className="cluster-layout">
          <article className="surface topology-surface">
            <div className="surface-head">
              <div>
                <span className="eyebrow">REPLICATION MAP</span>
                <h3>Broker topology</h3>
              </div>
              <span className="tiny-live">
                <i></i>{" "}
                {paused ? "PAUSED" : disconnected ? "OFFLINE" : "HTTP · 2 SEC"}
              </span>
            </div>
            <Topology nodes={nodes} groups={groups} />
            <div className="legend">
              <span>
                <i className="legend-leader"></i>Leader
              </span>
              <span>
                <i className="legend-follower"></i>Follower
              </span>
              <span>
                <i className="legend-offline"></i>Unavailable
              </span>
            </div>
          </article>
          <article className="surface log-surface">
            <div className="surface-head">
              <div>
                <span className="eyebrow">COMMITTED STATE</span>
                <h3>Replica progress</h3>
              </div>
              <span className="table-tag">PER NODE</span>
            </div>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Node</th>
                    <th>Role</th>
                    <th>Term</th>
                    <th>Commit</th>
                    <th>Applied</th>
                  </tr>
                </thead>
                <tbody id="nodes">
                  {nodes.map((n) => (
                    <tr key={n.Group + "-" + n.Node}>
                      <td>
                        {groups === 3 ? "P" + n.Group + " · " : ""}N{n.Node}
                      </td>
                      <td
                        className={
                          n.Role === "Leader"
                            ? "role-leader"
                            : n.Role === "Unavailable"
                              ? "role-offline"
                              : ""
                        }
                      >
                        {n.Role}
                      </td>
                      {[n.Term, n.Commit, n.Applied].map((value, i) => (
                        <td key={i}>
                          {n.Role === "Unavailable" ? "—" : fmt(value)}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <div className="log-foot">
              <span>Commit index tracks replicated log progress.</span>
              <span>Applied index tracks state-machine progress.</span>
            </div>
          </article>
        </div>
        <article className="surface topic-surface">
          <div className="surface-head">
            <div>
              <span className="eyebrow">STREAM INVENTORY</span>
              <h3>Topics & partition depth</h3>
            </div>
            <span className="table-tag">
              {stale ? "AWAITING FRESH COUNTS" : "RETAINED RECORDS"}
            </span>
          </div>
          <Topics topics={topics} />
        </article>
      </div>
    </section>
  );
}
