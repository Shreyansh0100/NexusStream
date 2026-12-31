import { useState, useEffect } from "react";

// Each partition has its own leader in split mode. Never sum follower copies.
function getTopics(nodes, mode) {
  const topics = new Map();
  const groups = mode === "split" ? 3 : 1;
  for (let i = 0; i < groups; i++) {
    const leaders = nodes.filter((n) => n.Group === i && n.Role === "Leader");
    if (leaders.length !== 1 || !leaders[0].Topics) return null;
    for (const [name, parts] of Object.entries(leaders[0].Topics)) {
      if (mode === "shared") topics.set(name, parts);
      else {
        if (!topics.has(name)) topics.set(name, [0, 0, 0]);
        topics.get(name)[i] = parts[i] ?? 0;
      }
    }
  }
  return [...topics].sort(([a], [b]) => a.localeCompare(b));
}

export function useTelemetry(mode, paused) {
  const [sample, setSample] = useState({
    nodes: [],
    topics: [],
    transport: "Connecting",
  });
  useEffect(() => {
    if (paused) return;
    const controller = new AbortController();
    let timer;
    async function poll() {
      try {
        const response = await fetch("/api/cluster?mode=" + mode, {
          signal: AbortSignal.any([
            controller.signal,
            AbortSignal.timeout(12000),
          ]),
        });
        if (!response.ok) throw Error();
        const nodes = await response.json();
        if (controller.signal.aborted) return;
        const topics = getTopics(nodes, mode);
        setSample((previous) => ({
          nodes,
          topics: topics ?? previous.topics,
          stale: !topics,
          transport: "HTTP",
          time: new Date().toLocaleTimeString(),
        }));
      } catch {
        if (!controller.signal.aborted)
          setSample((previous) => ({
            ...previous,
            transport: "Disconnected",
            stale: true,
          }));
      } finally {
        // Schedule only after the previous request finishes.
        if (!controller.signal.aborted) timer = setTimeout(poll, 2000);
      }
    }
    poll();
    return () => {
      controller.abort();
      clearTimeout(timer);
    };
  }, [mode, paused]);
  return sample;
}
