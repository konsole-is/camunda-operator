// @vitest-environment jsdom
import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fakeSession } from "../../../test/fakes/session";
import {
  failureOf,
  SESSION_ENDED,
  sessionEnded,
  useSessionEnded,
  useSessionRenewals,
} from "./browser-session";

const HOUR = 60 * 60 * 1000;

let session: ReturnType<typeof fakeSession> | undefined;

beforeEach(() => {
  vi.useFakeTimers({ now: 0 });
});
afterEach(() => {
  session?.stop();
  session = undefined;
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

const page = () =>
  renderHook(() => ({
    ended: useSessionEnded(),
    renewals: useSessionRenewals(),
  })).result;
const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

describe("a page with a session", () => {
  it("knows the end of the session when its time passes", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.end();
    await pass(HOUR - 1);
    expect(result.current.ended).toBe(false);
    await pass(1);
    expect(result.current.ended).toBe(true);
  });

  it("does not end a session that the server still has at that time, and learns of its end later", async () => {
    session = fakeSession(HOUR);
    const result = page();
    await pass(HOUR);
    expect(result.current.ended).toBe(false);
    session.end();
    await pass(HOUR);
    expect(result.current.ended).toBe(true);
  });

  it("asks when the tab gets the focus", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.end();
    await session.focus();
    expect(result.current.ended).toBe(true);
  });

  it("knows that the person signed in again, and counts it", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.end();
    const { renewals } = result.current;
    await session.focus();
    expect(result.current).toEqual({ ended: true, renewals });
    session.renew();
    await session.focus();
    expect(result.current).toEqual({ ended: false, renewals: renewals + 1 });
    await session.focus();
    expect(result.current.renewals).toBe(renewals + 1);
  });

  it("learns of a new sign-in without the focus", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.end();
    await pass(HOUR);
    session.renew();
    await pass(HOUR);
    expect(result.current.ended).toBe(false);
  });

  it("learns of a new sign-in without the focus also when the session ended early", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.end();
    await act(() => sessionEnded());
    expect(result.current.ended).toBe(true);
    session.renew();
    await pass(60_000);
    expect(result.current.ended).toBe(false);
  });

  it("changes nothing when the server does not answer", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.lose();
    await session.focus();
    expect(result.current.ended).toBe(false);
    session.end();
    await session.focus();
    session.lose();
    await session.focus();
    expect(result.current.ended).toBe(true);
  });

  it("names the end of the session as the reason of a failed action", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.end();
    let failure: unknown;
    await act(async () => {
      failure = await failureOf(new Error("An unexpected response"));
    });
    expect(failure).toEqual({ code: "Unavailable", message: SESSION_ENDED });
    expect(result.current.ended).toBe(true);
  });

  it("keeps the reason of an action that failed with a session", async () => {
    session = fakeSession(HOUR);
    expect(await failureOf(new Error("network down"))).toEqual({
      code: "Unavailable",
      message: "Error: network down",
    });
    expect(await failureOf(new Error("network down"), "No answer.")).toEqual({
      code: "Unavailable",
      message: "No answer.",
    });
  });

  it("asks no more after the page left", async () => {
    session = fakeSession(HOUR);
    const result = page();
    session.end();
    await session.focus();
    session.stop();
    expect(result.current.ended).toBe(false);
    session.asked.mockClear();
    await session.focus();
    await pass(2 * HOUR);
    expect(session.asked).not.toHaveBeenCalled();
  });
});

describe("a page without login", () => {
  it("never asks for a session", async () => {
    session = fakeSession(null);
    session.end();
    const result = page();
    await session.focus();
    expect(await sessionEnded()).toBe(false);
    expect((await failureOf(new Error("down"))).message).toBe("Error: down");
    expect(result.current.ended).toBe(false);
    expect(session.asked).not.toHaveBeenCalled();
  });
});
