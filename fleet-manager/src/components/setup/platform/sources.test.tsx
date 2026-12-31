// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { platformFixtures } from "./fixtures";
import { usePlatformSources } from "./sources";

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

const KINDS = [
  "CamundaPlatformConfig",
  "Environment",
  "Namespace",
  "CamundaCluster",
  "CamundaManagementCluster",
  "CamundaClusterPreset",
  "CamundaRelease",
  "CamundaManagementRelease",
  "CamundaClusterClaim",
  "CamundaManagementClusterClaim",
];

describe("usePlatformSources", () => {
  it("marks each list stale until its watch has a fresh snapshot", () => {
    watch.fresh = [];
    watch.failed = {};
    const { result, rerender } = renderHook(() =>
      usePlatformSources(platformFixtures()),
    );
    expect(result.current.stale).toEqual(KINDS);

    watch.fresh = KINDS.filter((k) => k !== "CamundaClusterPreset");
    rerender();
    expect(result.current.stale).toEqual(["CamundaClusterPreset"]);
  });

  it("marks no list stale while its first watch has not answered and is not overdue, and keeps it unfresh", () => {
    watch.fresh = KINDS.filter((k) => k !== "Environment");
    watch.waiting = ["Environment"];
    watch.failed = {};
    const { result } = renderHook(() => usePlatformSources(platformFixtures()));
    expect(result.current.stale).toEqual([]);
    expect(result.current.unfresh).toEqual(["Environment"]);
  });

  it("gives the error of each failed watch with its kind", () => {
    watch.fresh = KINDS;
    watch.failed = { CamundaManagementClusterClaim: "forbidden" };
    const { result } = renderHook(() => usePlatformSources(platformFixtures()));
    expect(result.current.errors).toEqual([
      { kind: "CamundaManagementClusterClaim", message: "forbidden" },
    ]);
  });
});
