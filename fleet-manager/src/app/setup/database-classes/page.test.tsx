// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { list } from "@/lib/k8s/read";
import DatabaseClassesPage, { dynamic } from "./page";

const failing = vi.hoisted(() => ({ kind: "", stale: "" }));
const served = vi.hoisted(() => ({ lists: {} as Record<string, unknown[]> }));
vi.mock("@/lib/k8s/read", () => ({
  list: vi.fn(async (kind: string) => {
    if (kind === failing.kind) throw new Error(`${kind} is forbidden`);
    return served.lists[kind] ?? [];
  }),
}));
// The watch of a kind whose server read failed has not answered yet.
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind !== failing.kind && kind !== failing.stale),
  // A watch that is not fresh here never answered and is overdue.
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists
      .map(({ kind }) => kind !== failing.kind && kind !== failing.stale)
      .map((fresh) => !fresh),
}));

const databaseClass = (
  name: string,
  controller: string,
  extra: Record<string, unknown> = {},
) => ({
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseServerClass",
  metadata: { name },
  spec: { controller },
  ...extra,
});

const server = (namespace: string, name: string, className: string) => ({
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseServer",
  metadata: { namespace, name },
  spec: { class: className, databaseServerConfig: name },
});

const table = () => screen.getByRole("region", { name: "Database classes" });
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

describe("DatabaseClassesPage", () => {
  it("reads the classes, their servers, and the CloudNativePG settings from the cache", async () => {
    render(await DatabaseClassesPage());
    expect(vi.mocked(list).mock.calls.map(([kind]) => kind)).toEqual([
      "DatabaseServerClass",
      "DatabaseServer",
      "CloudNativePGSettings",
    ]);
    expect(dynamic).toBe("force-dynamic");
  });

  it("lists each class with its controller, its state, and its numbers of size offers and servers", async () => {
    served.lists = {
      DatabaseServerClass: [
        databaseClass("managed-postgres", "example.com/managed-postgres"),
        databaseClass("cloudnative-pg", "camunda.io/cloudnative-pg", {
          spec: {
            controller: "camunda.io/cloudnative-pg",
            sizes: [{ name: "small", size: {} }],
          },
          status: {
            conditions: [
              {
                type: "Accepted",
                status: "True",
                reason: "Accepted",
                message: "",
                lastTransitionTime: "2026-11-30T09:00:00Z",
              },
            ],
          },
        }),
      ],
      DatabaseServer: [
        server("team-a", "orders", "cloudnative-pg"),
        server("team-b", "billing", "cloudnative-pg"),
      ],
    };
    render(await DatabaseClassesPage());
    expect(
      screen.getByRole("heading", { level: 1, name: "Database classes" }),
    ).toBeTruthy();
    expect(rows()).toEqual([
      ["cloudnative-pg", "camunda.io/cloudnative-pg", "Accepted", "1", "2"],
      [
        "managed-postgres",
        "example.com/managed-postgres",
        "No controller accepted the class",
        "0",
        "0",
      ],
    ]);
    expect(
      within(table()).getByRole("link", { name: "managed-postgres" }),
    ).toHaveProperty(
      "href",
      expect.stringMatching(/\/setup\/database-classes\/managed-postgres$/),
    );
  });

  it("offers no create of a class", async () => {
    render(await DatabaseClassesPage());
    expect(screen.queryByRole("link", { name: /new/i })).toBeNull();
    expect(
      screen.queryByRole("button", { name: /new|create|delete/i }),
    ).toBeNull();
  });

  it("says that there is no class yet", async () => {
    render(await DatabaseClassesPage());
    expect(screen.getByText("No database class yet.")).toBeTruthy();
  });

  it("shows the read error, and does not call the list empty", async () => {
    failing.kind = "DatabaseServerClass";
    render(await DatabaseClassesPage());
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read DatabaseServerClass: DatabaseServerClass is forbidden",
    );
    expect(screen.queryByText("No database class yet.")).toBeNull();
  });

  it("does not count the servers while their list is not read", async () => {
    failing.kind = "DatabaseServer";
    served.lists = {
      DatabaseServerClass: [
        databaseClass("cloudnative-pg", "camunda.io/cloudnative-pg"),
      ],
    };
    render(await DatabaseClassesPage());
    expect(rows()[0][4]).toBe("Not known");
  });

  it("keeps the rows of a list that is not current, and says so", async () => {
    failing.stale = "DatabaseServerClass";
    served.lists = {
      DatabaseServerClass: [
        databaseClass("cloudnative-pg", "camunda.io/cloudnative-pg"),
      ],
    };
    render(await DatabaseClassesPage());
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of DatabaseServerClass.",
      ),
    ).toBeTruthy();
    expect(rows()[0][0]).toBe("cloudnative-pg");
  });

  it("shows no error of the settings, which the list does not use", async () => {
    failing.kind = "CloudNativePGSettings";
    render(await DatabaseClassesPage());
    expect(screen.queryByRole("alert")).toBeNull();
  });
});
