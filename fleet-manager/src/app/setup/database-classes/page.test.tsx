// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { list } from "@/lib/k8s/read";
import DatabaseClassesPage, { dynamic } from "./page";

const failing = vi.hoisted(() => ({ kind: "" }));
const served = vi.hoisted(() => ({ lists: {} as Record<string, unknown[]> }));
vi.mock("@/lib/k8s/read", () => ({
  list: vi.fn(async (kind: string) => {
    if (kind === failing.kind) throw new Error(`${kind} is forbidden`);
    return served.lists[kind] ?? [];
  }),
}));

const databaseClass = (name: string, controller: string) => ({
  apiVersion: "core.camunda.io/v1",
  kind: "DatabaseServerClass",
  metadata: { name },
  spec: { controller },
});

const table = () => screen.getByRole("region", { name: "Database classes" });

afterEach(() => {
  cleanup();
  vi.mocked(list).mockClear();
  failing.kind = "";
  served.lists = {};
});

describe("DatabaseClassesPage", () => {
  it("reads the classes from the cache", async () => {
    render(await DatabaseClassesPage());
    expect(vi.mocked(list).mock.calls.map(([kind]) => kind)).toEqual([
      "DatabaseServerClass",
    ]);
    expect(dynamic).toBe("force-dynamic");
  });

  it("lists each class by name with its controller", async () => {
    served.lists = {
      DatabaseServerClass: [
        databaseClass("managed-postgres", "example.com/managed-postgres"),
        databaseClass("cloudnative-pg", "camunda.io/cloudnative-pg"),
      ],
    };
    render(await DatabaseClassesPage());
    expect(
      screen.getByRole("heading", { level: 1, name: "Database classes" }),
    ).toBeTruthy();
    const rows = within(table())
      .getAllByRole("row")
      .slice(1)
      .map((row) =>
        within(row)
          .getAllByRole("cell")
          .map((cell) => cell.textContent),
      );
    expect(rows).toEqual([
      ["cloudnative-pg", "camunda.io/cloudnative-pg"],
      ["managed-postgres", "example.com/managed-postgres"],
    ]);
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
});
