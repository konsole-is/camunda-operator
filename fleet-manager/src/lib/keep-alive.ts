/** KEEP_ALIVE_MS is the time between two comment lines of a stream. Proxies close a connection that is idle for 30 to 60 s. */
export const KEEP_ALIVE_MS = 25_000;

/** keepAlive sends a comment line into an SSE stream every everyMs. The caller calls the returned function when the stream ends. */
export function keepAlive(
  controller: ReadableStreamDefaultController<Uint8Array>,
  everyMs = KEEP_ALIVE_MS,
): () => void {
  const line = new TextEncoder().encode(": keep-alive\n\n");
  const timer = setInterval(() => {
    // A full queue has data for the proxy already.
    if ((controller.desiredSize ?? 0) > 0) controller.enqueue(line);
  }, everyMs);
  return () => clearInterval(timer);
}
