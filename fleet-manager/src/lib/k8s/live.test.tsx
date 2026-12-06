// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useLive } from "./live";

// cached is the list that useResources gives, such as the cache of an
// earlier visit.
const watch = vi.hoisted(() => ({
  cached: [] as unknown[],
  fresh: false,
  failed: undefined as string | undefined,
}));
vi.mock("./hooks", () => ({
  useResources: () => ({
    items: watch.cached,
    ...(watch.failed && { error: watch.failed }),
  }),
  useWatchesFresh: (lists: unknown[]) => lists.map(() => watch.fresh),
}));

const SNAPSHOT = [{ metadata: { name: "staging" } }];

beforeEach(() => {
  watch.cached = [];
  watch.fresh = false;
  watch.failed = undefined;
});

describe("useLive", () => {
  it("gives the snapshot of the server, not an older cached list, until the watch answers", () => {
    const { result } = renderHook(() => useLive("Environment", SNAPSHOT));
    expect(result.current.items).toEqual(SNAPSHOT);
  });

  it("gives the snapshot of the server and the error when the watch fails before it answers", () => {
    watch.failed = "forbidden";
    const { result } = renderHook(() => useLive("Environment", SNAPSHOT));
    expect(result.current).toEqual({ items: SNAPSHOT, error: "forbidden" });
  });

  it("gives the list of the watch once it answered, also after it stops being fresh", () => {
    const { result, rerender } = renderHook(() =>
      useLive("Environment", SNAPSHOT),
    );
    watch.fresh = true;
    rerender();
    expect(result.current.items).toEqual([]);
    watch.fresh = false;
    watch.failed = "connection lost";
    rerender();
    expect(result.current).toEqual({ items: [], error: "connection lost" });
  });
});
