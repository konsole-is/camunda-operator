// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { DATABASE_CLASSES, sourceKindsOf } from "@/lib/serverclass/kinds";
import { classFixtures } from "../database-classes/fixtures";
import { useClassSources } from "./sources";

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

const KINDS = Object.values(sourceKindsOf(DATABASE_CLASSES));

beforeEach(() => {
  watch.fresh = [];
  watch.waiting = [];
  watch.failed = {};
});

describe("useClassSources", () => {
  it("marks no list stale while no watch has answered and none is overdue", () => {
    watch.waiting = KINDS;
    const { result } = renderHook(() =>
      useClassSources(DATABASE_CLASSES, classFixtures()),
    );
    expect(result.current.stale).toEqual([]);
  });

  it("marks each list stale whose watch never answered and is overdue", () => {
    watch.fresh = KINDS.filter((k) => k !== "CloudNativePGSettings");
    const { result } = renderHook(() =>
      useClassSources(DATABASE_CLASSES, classFixtures()),
    );
    expect(result.current.stale).toEqual(["CloudNativePGSettings"]);
  });

  it("gives the error of each failed watch with its kind", () => {
    watch.fresh = KINDS;
    watch.failed = { DatabaseServer: "forbidden" };
    const { result } = renderHook(() =>
      useClassSources(DATABASE_CLASSES, classFixtures()),
    );
    expect(result.current.errors).toEqual([
      { kind: "DatabaseServer", message: "forbidden" },
    ]);
  });
});
