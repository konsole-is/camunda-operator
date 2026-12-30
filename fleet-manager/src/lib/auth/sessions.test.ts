import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ada } from "../../../test/fakes/people";
import { endSession, SESSION_MS, sessionOf, startSession } from "./sessions";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("sessions", () => {
  it("finds the person of a session by its id", () => {
    const { id, session } = startSession(ada);
    expect(sessionOf(id)).toBe(session);
    expect(session.person).toEqual(ada);
    expect(session.endsAt).toBe(Date.now() + SESSION_MS);
    expect(session.ended.aborted).toBe(false);
  });

  it("gives each session its own id of 256 random bits", () => {
    const first = startSession(ada).id;
    const second = startSession(ada).id;
    expect(first).not.toBe(second);
    expect(first).toMatch(/^[\w-]{43}$/);
  });

  it.each([undefined, "", "unknown", "__proto__"])(
    "finds no session for the id %j",
    (id) => {
      expect(sessionOf(id)).toBeUndefined();
    },
  );

  it("ends a session after 8 hours", () => {
    const { id, session } = startSession(ada);
    vi.advanceTimersByTime(8 * 60 * 60 * 1000 - 1);
    expect(sessionOf(id)).toBe(session);
    vi.advanceTimersByTime(1);
    expect(sessionOf(id)).toBeUndefined();
    expect(session.ended.aborted).toBe(true);
  });

  it("finds no session past its end, also when its timer is late", () => {
    const { id, session } = startSession(ada);
    vi.setSystemTime(session.endsAt);
    expect(sessionOf(id)).toBeUndefined();
    expect(session.ended.aborted).toBe(true);
  });

  it("ends only the session of the id", () => {
    const first = startSession(ada);
    const second = startSession(ada);
    endSession(first.id);
    expect(sessionOf(first.id)).toBeUndefined();
    expect(first.session.ended.aborted).toBe(true);
    expect(sessionOf(second.id)).toBe(second.session);
    expect(second.session.ended.aborted).toBe(false);
  });

  it("ends no session for an unknown id", () => {
    expect(() => endSession("unknown")).not.toThrow();
    expect(() => endSession(undefined)).not.toThrow();
  });

  it("shares the sessions with a second copy of the module", async () => {
    const { id } = startSession(ada);
    vi.resetModules();
    const copy = await import("./sessions");
    expect(copy.sessionOf(id)?.person).toEqual(ada);
  });
});
