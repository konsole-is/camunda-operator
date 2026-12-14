// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { releaseFixtures } from "./fixtures";
import { useReleaseSources } from "./sources";

// A watch that is not fresh is overdue, unless its kind is in waiting.
const watch = vi.hoisted(() => ({
  fresh: [] as string[],
  waiting: [] as string[],
  failed: {} as Record<string, string>,
}));
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
    ...(watch.failed[kind] && { error: watch.failed[kind] }),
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

describe("useReleaseSources", () => {
  it("marks each list stale until its watch has a fresh snapshot", () => {
    watch.fresh = [];
    watch.failed = {};
    const { result, rerender } = renderHook(() =>
      useReleaseSources(releaseFixtures()),
    );
    expect(result.current.stale).toEqual([
      "CamundaRelease",
      "Environment",
      "Namespace",
      "CamundaCluster",
      "ElasticsearchCluster",
      "SearchServer",
      "DatabaseServer",
      "CamundaClusterClaim",
    ]);
    watch.fresh = [
      "CamundaRelease",
      "Environment",
      "Namespace",
      "CamundaCluster",
      "ElasticsearchCluster",
      "SearchServer",
      "DatabaseServer",
    ];
    rerender();
    expect(result.current.stale).toEqual(["CamundaClusterClaim"]);
  });

  it("marks no list stale while its first watch has not answered and is not overdue, and keeps it unfresh", () => {
    watch.fresh = [];
    watch.waiting = ["CamundaRelease", "Environment", "Namespace"];
    watch.failed = {};
    const { result } = renderHook(() => useReleaseSources(releaseFixtures()));
    expect(result.current.stale).toEqual([
      "CamundaCluster",
      "ElasticsearchCluster",
      "SearchServer",
      "DatabaseServer",
      "CamundaClusterClaim",
    ]);
    expect(result.current.unfresh).toContain("Environment");
  });

  it("gives the error of each failed watch with its kind", () => {
    watch.fresh = [];
    watch.failed = { CamundaClusterClaim: "forbidden" };
    const { result } = renderHook(() => useReleaseSources(releaseFixtures()));
    expect(result.current.errors).toEqual([
      { kind: "CamundaClusterClaim", message: "forbidden" },
    ]);
  });
});
