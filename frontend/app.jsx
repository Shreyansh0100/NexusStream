import React, { useState } from "react";
import { createRoot } from "react-dom/client";
import Dashboard from "./dashboard";
import Playground from "./playground";
function App() {
  const [mode, setMode] = useState("shared");
  const [paused, setPaused] = useState(false);
  const [copyStatus, setCopyStatus] = useState(
    "Stop the studio first, then run from the project root.",
  );
  async function copyCommand() {
    try {
      await navigator.clipboard.writeText("bash scripts/rehearse.sh");
      setCopyStatus("Copied. Stop the studio before running the command.");
    } catch {
      setCopyStatus("Run bash scripts/rehearse.sh from the project root.");
    }
  }
  return (
    <>
      {" "}
      <header className="site-header">
        <a className="brand" href="#top">
          <span className="brand-mark">
            <i></i>
            <i></i>
            <i></i>
          </span>
          <span>
            NEXUS<span className="brand-light">STREAM</span>
          </span>
        </a>
        <nav>
          <a href="#architecture">Architecture</a>
          <a href="#cluster">Live cluster</a>
          <a href="#playground">Event playground</a>
          <a href="#failure">Failure drill</a>
        </nav>
        <div className="header-right">
          <span className="live-dot"></span>
          <span id="connection-label">
            {paused ? "Updates paused" : "Cluster monitor"}
          </span>
          <button
            className="icon-button"
            id="pause"
            type="button"
            onClick={() => setPaused(!paused)}
          >
            {paused ? "Resume" : "Pause"}
          </button>
        </div>
      </header>
      <main id="top">
        <section className="hero shell">
          <div className="hero-copy">
            <div className="eyebrow">
              <span className="eyebrow-line"></span> A DISTRIBUTED SYSTEMS
              PROJECT
            </div>
            <h1>
              Events in.
              <br />
              <span>Reliability out.</span>
            </h1>
            <p className="hero-lede">
              NexusStream is a Go-based event streaming broker exploring durable
              logs, partitioned topics, consumer groups and Raft-backed
              replication.
            </p>
            <div className="hero-actions">
              <a className="button button-primary" href="#playground">
                Explore the live system <span>↗</span>
              </a>
              <a className="text-link" href="#architecture">
                How it works <span>↓</span>
              </a>
            </div>
            <div className="hero-meta">
              <span>
                <b>Go</b> · Broker & control plane
              </span>
              <span>
                <b>Raft</b> · Replicated state
              </span>
              <span>
                <b>TCP</b> · Framed protocol
              </span>
            </div>
          </div>
          <div
            className="hero-art"
            aria-label="Illustration of a replicated event stream"
          >
            <div className="orbit orbit-one"></div>
            <div className="orbit orbit-two"></div>
            <div className="core">
              <div className="core-symbol">
                N<span>↗</span>
              </div>
              <small>EVENT LOG</small>
            </div>
            <div className="orbit-node node-a">
              <b>01</b>
              <span>LEADER</span>
            </div>
            <div className="orbit-node node-b">
              <b>02</b>
              <span>FOLLOWER</span>
            </div>
            <div className="orbit-node node-c">
              <b>03</b>
              <span>FOLLOWER</span>
            </div>
            <div className="stream-line line-a"></div>
            <div className="stream-line line-b"></div>
            <div className="stream-line line-c"></div>
            <div className="art-caption">
              ONE COMMITTED LOG · THREE REPLICAS
            </div>
          </div>
        </section>
        <section className="ticker">
          <div className="ticker-inner">
            <span>01 / APPEND-ONLY JOURNAL</span>
            <span>02 / PARTITIONED TOPICS</span>
            <span>03 / CONSUMER OFFSETS</span>
            <span>04 / RAFT REPLICATION</span>
            <span>05 / RECOVERY & REPLAY</span>
          </div>
        </section>
        <section className="section shell" id="architecture">
          <div className="section-heading">
            <div>
              <div className="eyebrow">01 — SYSTEM MODEL</div>
              <h2>One stream. Multiple responsibilities.</h2>
            </div>
            <p>
              Follow an event from the producer, through the broker and
              replicated log, to a consumer that commits its progress.
            </p>
          </div>
          <div className="architecture-grid">
            <article className="architecture-card">
              <div className="step-num">01</div>
              <div className="arch-icon">↗</div>
              <h3>Producer</h3>
              <p>
                Submits keyed or unkeyed events over the framed TCP protocol.
                Stable IDs support safe retry workflows.
              </p>
              <span className="code-label">PUT / BATCH</span>
            </article>
            <div className="flow-arrow">→</div>
            <article className="architecture-card featured">
              <div className="step-num">02</div>
              <div className="arch-icon">▤</div>
              <h3>Broker & log</h3>
              <p>
                Validates requests, appends durable entries and applies
                committed operations to the in-memory state machine.
              </p>
              <span className="code-label">JOURNAL / RAFT</span>
            </article>
            <div className="flow-arrow">→</div>
            <article className="architecture-card">
              <div className="step-num">03</div>
              <div className="arch-icon">◉</div>
              <h3>Consumer</h3>
              <p>
                Polls a partition, processes records and commits the next offset
                so work can resume after restart.
              </p>
              <span className="code-label">POLL / COMMIT</span>
            </article>
          </div>
          <div className="architecture-note">
            <span className="note-icon">i</span>
            <p>
              <b>Know the boundary:</b> the shared-leader lab runs three broker
              processes on one machine. It demonstrates replication and leader
              recovery, not multi-region production deployment.
            </p>
          </div>
        </section>
        <Dashboard
          key={mode}
          mode={mode}
          paused={paused}
          onMode={(value) => {
            setMode(value);
            setPaused(false);
          }}
        />
        <Playground key={"forms-" + mode} mode={mode} />{" "}
        <section className="section failure-section" id="failure">
          <div className="shell failure-layout">
            <div>
              <div className="eyebrow">04 — RESILIENCE EXPERIMENT</div>
              <h2>
                Break the leader.
                <br />
                <span>Keep the stream.</span>
              </h2>
              <p>
                The included rehearsal script identifies the elected leader,
                terminates that process, writes more records through the
                surviving cluster, restarts the failed node and verifies ordered
                recovery after a cold restart.
              </p>
              <div className="failure-actions">
                <button
                  className="button button-primary"
                  id="copy-drill"
                  onClick={copyCommand}
                  type="button"
                >
                  Copy failover command <span>⧉</span>
                </button>
                <a className="text-link" href="/docs/DEPLOYMENT.md">
                  GitHub publishing steps ↗
                </a>
              </div>
              <div id="copy-status" className="helper-text" aria-live="polite">
                {copyStatus}
              </div>
            </div>
            <div className="terminal-card">
              <div className="terminal-top">
                <span>
                  <i></i>
                  <i></i>
                  <i></i>
                </span>
                <b>TERMINAL · REHEARSAL</b>
                <span>bash</span>
              </div>
              <div className="terminal-body">
                <p>
                  <span className="prompt">$</span> bash scripts/rehearse.sh
                </p>
                <p className="terminal-muted">
                  → Build an isolated three-node cluster
                </p>
                <p className="terminal-muted">
                  → Write and verify an ordered sequence
                </p>
                <p className="terminal-muted">
                  → Detect and stop the elected leader
                </p>
                <p className="terminal-muted">
                  → Continue writes through the new leader
                </p>
                <p className="terminal-muted">
                  → Restart node and verify full replay
                </p>
                <p className="terminal-success">
                  PASS · failover + replay + cold restart
                </p>
              </div>
              <div className="terminal-foot">
                Uses temporary test data · Does not touch your normal data/node*
                directories
              </div>
            </div>
          </div>
        </section>
        <section className="section shell docs-section">
          <div className="section-heading">
            <div>
              <div className="eyebrow">05 — GO DEEPER</div>
              <h2>Understand what you’re seeing.</h2>
            </div>
            <p>
              Use the source and the reproducible demo to explain the
              implementation—not just the dashboard.
            </p>
          </div>
          <div className="docs-grid">
            <article className="doc-card">
              <span>↗</span>
              <b>Source repository</b>
              <small>
                Go broker, tests, scripts and deployment manifests live in this
                project folder.
              </small>
            </article>
            <a className="doc-card" href="/docs/ARCHITECTURE.md">
              <span>⌘</span>
              <b>Architecture notes</b>
              <small>Write path, Raft, state machine and consumer flow</small>
            </a>
            <a className="doc-card" href="/docs/DEMO.md">
              <span>▶</span>
              <b>Demo walkthrough</b>
              <small>Five-minute hands-on presentation plan</small>
            </a>
            <a className="doc-card" href="/docs/INTERVIEW.md">
              <span>✳</span>
              <b>Interview notes</b>
              <small>Trade-offs, boundaries and discussion prompts</small>
            </a>
            <a className="doc-card" href="/docs/DEPLOYMENT.md">
              <span>⌁</span>
              <b>GitHub & deployment</b>
              <small>Publishing commands and hosting safety boundary</small>
            </a>
          </div>
        </section>
      </main>
      <footer className="site-footer">
        <div className="shell">
          <a className="brand" href="#top">
            <span className="brand-mark">
              <i></i>
              <i></i>
              <i></i>
            </span>
            <span>
              NEXUS<span className="brand-light">STREAM</span>
            </span>
          </a>
          <span>
            Built to explore distributed systems, one committed event at a time.
          </span>
          <span>REACT · CONTROL CENTER</span>
        </div>
      </footer>
    </>
  );
}
createRoot(document.getElementById("root")).render(<App />);
