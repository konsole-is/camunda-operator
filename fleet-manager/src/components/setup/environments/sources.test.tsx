// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { environmentFixtures } from "./fixtures";
import { useEnvironmentSources } from "./sources";

const watch = vi.hoisted(() => ({ fresh: [] as string[] }));
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => watch.fresh.includes(kind)),
  // A watch that is not fresh here never answered and is overdue.
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => watch.fresh.includes(kind)).map((fresh) => !fresh),
}));

describe("useEnvironmentSources", () => {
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
