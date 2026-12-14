// @vitest-environment jsdom
import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { SearchServer } from "@/generated/crds/searchserver";
import { connectionFixtures } from "./fixtures";
import { CONNECTION_SOURCE_KINDS } from "./source-kinds";
import { useConnectionSources } from "./sources";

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

const KINDS = [...new Set(Object.values(CONNECTION_SOURCE_KINDS))];

beforeEach(() => {
  watch.fresh = [];
  watch.waiting = [];
});

describe("useConnectionSources", () => {
  it("marks no list stale while no watch has answered and none is overdue, and keeps each unfresh", () => {
    watch.waiting = KINDS;
    const { result } = renderHook(() =>
      useConnectionSources(connectionFixtures()),
    );
    expect(result.current.stale).toEqual([]);
    expect([...result.current.unfresh].sort()).toEqual([...KINDS].sort());
  });

  it("marks each list stale whose watch never answered and is overdue", () => {
    watch.fresh = KINDS.filter((k) => k !== "PluginRequest");
    const { result } = renderHook(() =>
      useConnectionSources(connectionFixtures()),
    );
    expect(result.current.stale).toEqual(["PluginRequest"]);
  });

  it("follows the list of SearchServers", () => {
    const server = {
      apiVersion: "core.camunda.io/v1",
      kind: "SearchServer",
      metadata: { namespace: "team-a", name: "orders-search" },
      spec: { class: "eck", backupStorage: { objectStorageRef: "backups" } },
    } as SearchServer;
    watch.fresh = KINDS.filter((k) => k !== "SearchServer");
    const { result } = renderHook(() =>
      useConnectionSources({
        ...connectionFixtures(),
        searchServers: [server],
      }),
    );
    expect(result.current.searchServers).toEqual([server]);
    expect(result.current.stale).toEqual(["SearchServer"]);
  });
});
