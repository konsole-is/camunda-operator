import { vi } from "vitest";

/**
 * captureWriteLog catches what the server logs from now on, and returns a
 * function that gives each line with the event write so far, parsed.
 */
export function captureWriteLog(): () => Record<string, unknown>[] {
  const log = vi.spyOn(console, "log").mockReset();
  return () =>
    log.mock.calls
      .map(([line]) => JSON.parse(String(line)) as Record<string, unknown>)
      .filter((line) => line.event === "write");
}
