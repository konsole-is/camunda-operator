// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { environmentFixtures } from "./fixtures";
import { SOURCE_KINDS } from "./source-kinds";
import { useEnvironmentSources } from "./sources";

// A watch that is not fresh is overdue, unless its kind is in waiting.
const watch = vi.hoisted(() => ({
  fresh: [] as string[],
  waiting: [] as string[],
}));
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => watch.fresh.includes(kind)),
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map(
      ({ kind }) =>
        !watch.fresh.includes(kind) && !watch.waiting.includes(kind),
    ),
}));

beforeEach(() => {
  watch.waiting = [];
});

describe("useEnvironmentSources", () => {
  it("marks no list stale while its first watch has not answered and is not overdue, and keeps it unfresh", () => {
    watch.fresh = [];
    watch.waiting = Object.values(SOURCE_KINDS);
    const { result } = renderHook(() =>
      useEnvironmentSources(environmentFixtures()),
    );
    expect(result.current.stale).toEqual([]);
    expect(result.current.unfresh).toContain("Namespace");
  });

  it("marks a list stale until its watch has a fresh snapshot", () => {
    watch.fresh = [];
    const { result, rerender } = renderHook(() =>
      useEnvironmentSources(environmentFixtures()),
    );
    expect(result.current.stale).toContain("Namespace");
    expect(result.current.stale).toContain("CamundaClusterClaim");
    watch.fresh = ["Namespace"];
    rerender();
    expect(result.current.stale).not.toContain("Namespace");
    expect(result.current.stale).toContain("CamundaClusterClaim");
  });
});
