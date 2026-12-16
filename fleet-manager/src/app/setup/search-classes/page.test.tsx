// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { list } from "@/lib/k8s/read";
import SearchClassesPage, { dynamic } from "./page";

const failing = vi.hoisted(() => ({ kind: "", stale: "" }));
const served = vi.hoisted(() => ({ lists: {} as Record<string, unknown[]> }));
vi.mock("@/lib/k8s/read", async () => {
  const { searchClassFixtures } =
    await import("@/components/setup/search-classes/fixtures");
  return {
    list: vi.fn(async (kind: string) => {
      if (kind === failing.kind) throw new Error(`${kind} is forbidden`);
      const fixtures = searchClassFixtures();
      return (
        served.lists[kind] ??
        (
          {
            SearchServerClass: fixtures.classes.slice(0, 1),
            SearchServer: fixtures.servers,
            ECKSettings: fixtures.settings,
          } as Record<string, unknown[]>
        )[kind]
      );
    }),
  };
});
// The watch of a kind whose server read failed has not answered yet.
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind !== failing.kind && kind !== failing.stale),
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists
      .map(({ kind }) => kind !== failing.kind && kind !== failing.stale)
      .map((fresh) => !fresh),
}));

const table = () => screen.getByRole("region", { name: "Search classes" });
const rows = () =>
  within(table())
    .getAllByRole("row")
    .slice(1)
    .map((row) =>
      within(row)
        .getAllByRole("cell")
        .map((cell) => cell.textContent),
    );

afterEach(() => {
  cleanup();
  vi.mocked(list).mockClear();
  failing.kind = "";
  failing.stale = "";
  served.lists = {};
});

describe("SearchClassesPage", () => {
  it("reads the search classes, their servers, and the ECK settings from the cache", async () => {
    render(await SearchClassesPage());
    expect(vi.mocked(list).mock.calls.map(([kind]) => kind)).toEqual([
      "SearchServerClass",
      "SearchServer",
      "ECKSettings",
    ]);
    expect(dynamic).toBe("force-dynamic");
  });

  it("lists each search class with its state and its numbers of size offers and servers", async () => {
    render(await SearchClassesPage());
    expect(
      screen.getByRole("heading", { level: 1, name: "Search classes" }),
    ).toBeTruthy();
    expect(
      screen.getByText(
        "A class names the controller that runs a search server, and the sizes that a new server can take.",
      ),
    ).toBeTruthy();
    expect(rows()).toEqual([["eck", "camunda.io/eck", "Accepted", "0", "1"]]);
    expect(within(table()).getByRole("link", { name: "eck" })).toHaveProperty(
      "href",
      expect.stringMatching(/\/setup\/search-classes\/eck$/),
    );
  });

  it("says that there is no search class yet", async () => {
    served.lists = { SearchServerClass: [] };
    render(await SearchClassesPage());
    expect(screen.getByText("No search class yet.")).toBeTruthy();
  });

  it("lists no settings error and says Not known for the servers while SearchServer is not read", async () => {
    failing.kind = "SearchServer";
    render(await SearchClassesPage());
    expect(rows()[0][4]).toBe("Not known");
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read SearchServer: SearchServer is forbidden",
    );
  });

  it("shows no error of the ECK settings, which the list does not use", async () => {
    failing.kind = "ECKSettings";
    render(await SearchClassesPage());
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
