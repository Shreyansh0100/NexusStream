import React, { useState } from "react";

async function post(path, mode, body) {
  const response = await fetch("/api/" + path + "?mode=" + mode, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(12000),
  });
  const result = await response.json();
  if (!response.ok) throw Error(result.error || "Request failed");
  return result;
}
const example = '{"type":"order.created","orderId":"ord-1042","amount":2499}';

export default function Playground({ mode }) {
  const split = mode === "split";
  const [topic, setTopic] = useState("events");
  const [busy, setBusy] = useState(false);
  const [ack, setAck] = useState({ text: "Waiting for your first publish…" });
  const [selection, setSelection] = useState({
    topic: "events",
    part: 0,
    group: "recruiter-demo",
  });
  const [batch, setBatch] = useState(null);
  const [message, setMessage] = useState(
    "Commit only after processing the records.",
  );
  function select(change) {
    setSelection({ ...selection, ...change });
    setBatch(null);
    setMessage("Poll to load the current selection.");
  }
  async function produce(event, create = false) {
    event.preventDefault();
    if (busy) return;
    const name = create
      ? window.prompt("New topic name")?.trim()
      : topic.trim();
    if (!name) return;
    setBusy(true);
    setAck({ text: create ? "Creating topic…" : "Sending event…" });
    try {
      if (create) {
        const result = await post("topics", mode, { topic: name, count: 3 });
        setTopic(name);
        select({ topic: name, part: 0 });
        setAck({
          style: "success",
          text:
            "Created " + name + " with " + result.partitions + " partitions.",
        });
      } else {
        const form = new FormData(event.currentTarget);
        const result = await post("publish", mode, {
          topic: name,
          key: form.get("key"),
          value: form.get("value"),
          id: "ui-" + (crypto.randomUUID?.() ?? String(Date.now())),
        });
        setAck({
          style: "success",
          text:
            "ACK · topic " +
            name +
            " · partition " +
            result.partition +
            " · offset " +
            result.offset,
        });
        select({ topic: name, part: result.partition });
      }
    } catch (error) {
      setAck({ style: "error", text: error.message });
    } finally {
      setBusy(false);
    }
  }
  async function poll(event) {
    event.preventDefault();
    if (busy) return;
    setBusy(true);
    setBatch(null);
    setMessage("Polling…");
    try {
      const result = await post("consume", mode, selection);
      setBatch(result);
      setMessage(
        result.records?.length
          ? "Commit after processing these records."
          : "No new records in this partition.",
      );
    } catch (error) {
      setMessage("Poll failed · " + error.message);
    } finally {
      setBusy(false);
    }
  }
  async function commit() {
    if (busy || !batch?.records?.length) return;
    setBusy(true);
    try {
      const result = await post("commit", mode, {
        ...selection,
        offset: batch.nextOffset,
      });
      setBatch({ nextOffset: result.committed });
      setMessage(
        "Committed next offset " +
          result.committed +
          ". Poll again to refresh lag.",
      );
    } catch (error) {
      setMessage("Commit failed · " + error.message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <section className="section shell" id="playground">
      <div className="section-heading">
        <div>
          <div className="eyebrow">03 — HANDS-ON WORKFLOW</div>
          <h2>Send a real event.</h2>
        </div>
        <p>
          Publish an event, poll the matching partition and commit the next
          offset.
        </p>
      </div>
      <div className="playground-grid">
        <article className="surface playground-card">
          <div className="surface-head">
            <div>
              <span className="eyebrow">PRODUCER CONSOLE</span>
              <h3>Publish event</h3>
            </div>
            <span className="step-pill">01 / WRITE</span>
          </div>
          <form id="publish-form" onSubmit={produce}>
            <label htmlFor="topic-input">TOPIC</label>
            <div className="input-row">
              <input
                id="topic-input"
                value={topic}
                onChange={(e) => setTopic(e.target.value)}
                maxLength={64}
                readOnly={split || busy}
                required
              />
              <button
                id="create-topic"
                className="button button-quiet"
                type="button"
                disabled={busy || split}
                onClick={(e) => produce(e, true)}
              >
                + New topic
              </button>
            </div>
            <label htmlFor="event-key">
              MESSAGE KEY <span>(optional · partition routing)</span>
            </label>
            <input
              id="event-key"
              name="key"
              placeholder="customer-1042"
              maxLength={256}
            />
            <label htmlFor="event-value">
              EVENT VALUE <span>(JSON or plain text · max 8 KB)</span>
            </label>
            <textarea
              id="event-value"
              name="value"
              rows={5}
              maxLength={8192}
              spellCheck={false}
              defaultValue={example}
              required
            />
            <div className="form-bottom">
              <span className="helper-text">
                Keyed messages map consistently to a partition.
              </span>
              <button
                className="button button-primary"
                type="submit"
                disabled={busy}
              >
                Publish event <span>↗</span>
              </button>
            </div>
          </form>
          <div
            id="publish-result"
            className={"result-box " + (ack.style || "")}
            aria-live="polite"
          >
            {ack.text}
          </div>
        </article>
        <article className="surface playground-card">
          <div className="surface-head">
            <div>
              <span className="eyebrow">CONSUMER CONSOLE</span>
              <h3>Read &amp; acknowledge</h3>
            </div>
            <span className="step-pill">02 / CONSUME</span>
          </div>
          <form id="consume-form" onSubmit={poll}>
            <label htmlFor="consumer-topic">TOPIC</label>
            <input
              id="consumer-topic"
              value={selection.topic}
              onChange={(e) => select({ topic: e.target.value })}
              readOnly={split || busy}
              maxLength={64}
              required
            />
            <label htmlFor="consumer-group">CONSUMER GROUP</label>
            <input
              id="consumer-group"
              value={selection.group}
              onChange={(e) => select({ group: e.target.value })}
              readOnly={busy}
              maxLength={64}
              required
            />
            <div className="consume-controls">
              <div>
                <label htmlFor="consumer-part">PARTITION</label>
                <select
                  id="consumer-part"
                  value={selection.part}
                  disabled={busy}
                  onChange={(e) => select({ part: Number(e.target.value) })}
                >
                  {[0, 1, 2].map((i) => (
                    <option key={i} value={i}>
                      Partition {i}
                    </option>
                  ))}
                </select>
              </div>
              <button
                className="button button-primary"
                type="submit"
                disabled={busy}
              >
                Poll records <span>↓</span>
              </button>
            </div>
          </form>
          <div className="consumer-summary">
            <span>CONSUMER LAG</span>
            <b id="consumer-lag">{batch?.lag ?? "—"}</b>
            <span>
              NEXT OFFSET <b id="consumer-offset">{batch?.nextOffset ?? "—"}</b>
            </span>
          </div>
          <div id="records" className="records-list">
            {batch?.records?.length ? (
              batch.records.map((record, i) => (
                <div className="record-row" key={i}>
                  <div className="record-head">
                    <b>OFFSET {batch.nextOffset - batch.records.length + i}</b>
                    <span>
                      {record.Key ? "KEY · " + record.Key : "UNKEYED"}
                    </span>
                  </div>
                  <pre>{record.Value}</pre>
                </div>
              ))
            ) : (
              <div className="empty-state">
                Poll a partition to inspect its records.
              </div>
            )}
          </div>
          <button
            id="commit-button"
            className="button button-quiet commit-button"
            type="button"
            onClick={commit}
            disabled={busy || !batch?.records?.length}
          >
            Commit next offset
          </button>
          <div id="consume-result" className="helper-text" aria-live="polite">
            {message}
          </div>
        </article>
      </div>
      <div className="playground-foot">
        <span className="note-icon">i</span>
        <p>
          {split
            ? "Independent partitions use the existing events topic."
            : "After publishing, the consumer selects the topic and partition from the acknowledgement."}
        </p>
      </div>
    </section>
  );
}
