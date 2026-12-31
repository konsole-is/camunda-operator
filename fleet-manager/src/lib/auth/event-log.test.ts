import { afterEach, expect, it, vi } from "vitest";
import { logEvent } from "./event-log";

afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
});

it("logEvent writes one JSON line with the time, the event, and the fields", () => {
  vi.useFakeTimers({ now: new Date("2026-12-30T10:00:00Z") });
  const log = vi.spyOn(console, "log").mockImplementation(() => {});
  logEvent("signed-in", { name: "Ada\nAdmin" });
  const [line] = log.mock.calls[0] as [string];
  expect(line).not.toContain("\n");
  expect(JSON.parse(line)).toEqual({
    time: "2026-12-30T10:00:00.000Z",
    event: "signed-in",
    name: "Ada\nAdmin",
  });
});

it("logEvent keeps its own time and event when a field has their name", () => {
  const log = vi.spyOn(console, "log").mockImplementation(() => {});
  logEvent("signed-in", { event: "other", time: "never" });
  const line = JSON.parse(log.mock.calls[0][0] as string);
  expect(line.event).toBe("signed-in");
  expect(line.time).not.toBe("never");
});
