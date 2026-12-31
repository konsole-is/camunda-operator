import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Access } from "@/lib/auth/access";
import { followPodLog } from "@/lib/observe/pod-log";
import { carl } from "../../../test/fakes/people";
import { GET as getMergedLogs } from "./logs/merged/route";
import { GET as getLog } from "./logs/route";
import { GET as getWatch } from "./watch/route";

const session = vi.hoisted(() => ({ access: undefined as unknown }));
vi.mock("@/lib/auth/access", () => ({
  requireRoute: async () => session.access,
}));
vi.mock("@/lib/observe/pod-log", async (real) => ({
  ...(await real<typeof import("@/lib/observe/pod-log")>()),
  followPodLog: vi.fn(),
}));

const routes: [string, typeof getWatch, string][] = [
  // A kind that does not exist gets a failure, and the stream stays open.
  ["/api/watch", getWatch, "watch=kinds%3DNope"],
  ["/api/logs", getLog, "namespace=n&pod=p"],
  ["/api/logs/merged", getMergedLogs, "log=n%2Fp"],
];

/** open calls the route, and returns whether its answer ended, and what ends the session and the request. */
async function open([path, get, query]: (typeof routes)[number]) {
  const signOut = new AbortController();
  const leave = new AbortController();
  session.access = { person: carl, ended: signOut.signal } satisfies Access;
  const response = await get(
    new Request(`http://localhost${path}?${query}`, { signal: leave.signal }),
  );
  let ended = false;
  void response.text().then(() => (ended = true));
  return { ended: () => ended, signOut, leave };
}

beforeEach(() => {
  vi.mocked(followPodLog).mockImplementation(
    async (_, signal) =>
      new ReadableStream<string>({
        start(controller) {
          controller.enqueue("a line");
          signal.addEventListener("abort", () =>
            controller.error(new Error("aborted")),
          );
        },
      }),
  );
});

describe.each(routes)("GET %s", (...route) => {
  it("ends when the session ends", async () => {
    const stream = await open(route);
    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(stream.ended()).toBe(false);

    stream.signOut.abort();

    await vi.waitFor(() => expect(stream.ended()).toBe(true));
  });

  it("ends when the client leaves", async () => {
    const stream = await open(route);

    stream.leave.abort();

    await vi.waitFor(() => expect(stream.ended()).toBe(true));
  });

  it("ends with the session also for a client that stopped reading", async () => {
    vi.useFakeTimers();
    vi.mocked(followPodLog).mockImplementation(
      async (_, signal) =>
        new ReadableStream<string>({
          start(controller) {
            signal.addEventListener("abort", () =>
              controller.error(new Error("aborted")),
            );
          },
          pull(controller) {
            controller.enqueue("a line");
          },
        }),
    );
    try {
      const signOut = new AbortController();
      session.access = { person: carl, ended: signOut.signal };
      const [path, get, query] = route;
      const response = await get(
        new Request(`http://localhost${path}?${query}`),
      );
      await vi.advanceTimersByTimeAsync(0);
      expect(vi.getTimerCount()).toBe(1);

      signOut.abort();
      await vi.advanceTimersByTimeAsync(0);

      expect(vi.getTimerCount()).toBe(0);
      expect(await response.text()).not.toContain(": keep-alive");
    } finally {
      vi.useRealTimers();
    }
  });

  it("sends a comment every 25 s while nothing happens, and stops with the stream", async () => {
    vi.useFakeTimers();
    try {
      const signOut = new AbortController();
      session.access = { person: carl, ended: signOut.signal };
      const [path, get, query] = route;
      const response = await get(
        new Request(`http://localhost${path}?${query}`),
      );
      let text = "";
      const read = response
        .body!.pipeThrough(new TextDecoderStream())
        .pipeTo(new WritableStream({ write: (chunk) => void (text += chunk) }));
      await vi.advanceTimersByTimeAsync(24_000);
      expect(text).not.toContain(": keep-alive");

      await vi.advanceTimersByTimeAsync(27_000);
      expect(text.match(/^: keep-alive\n\n/gm)).toHaveLength(2);

      signOut.abort();
      await read;
      expect(vi.getTimerCount()).toBe(0);
    } finally {
      vi.useRealTimers();
    }
  });
});
