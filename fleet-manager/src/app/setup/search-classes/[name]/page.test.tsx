// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { notReadText } from "@/components/fleet/not-read";
import { readSettingsObject } from "@/lib/k8s/settings-object";
import SearchClassPage, { dynamic } from "./page";

const served = vi.hoisted(() => ({
  lists: {} as Record<string, unknown[]>,
  read: undefined as unknown,
  failing: "",
}));

vi.mock("next/navigation", () => ({
  notFound: vi.fn(() => {
    throw new Error("NEXT_NOT_FOUND");
  }),
}));
vi.mock("@/lib/k8s/read", async () => {
  const { searchClassFixtures } =
    await import("@/components/setup/search-classes/fixtures");
  return {
    list: vi.fn(async (kind: string) => {
      if (kind === served.failing) throw new Error(`${kind} is forbidden`);
      const fixtures = searchClassFixtures();
      return (
        served.lists[kind] ??
        (
          {
            SearchServerClass: fixtures.classes,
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
    lists.map(({ kind }) => kind !== served.failing),
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind === served.failing),
}));
vi.mock("@/lib/k8s/settings-object", () => ({
  readSettingsObject: vi.fn(async () => served.read),
}));

afterEach(() => {
  cleanup();
  vi.mocked(readSettingsObject).mockClear();
  served.lists = {};
  served.read = undefined;
  served.failing = "";
});

const show = async (name: string) =>
  render(
    await SearchClassPage({
      params: Promise.resolve({ name }),
      searchParams: Promise.resolve({}),
    }),
  );
const panel = (name: string) => screen.getByRole("region", { name });
const term = (box: HTMLElement, label: string) =>
  within(box).getByText(label, { selector: "dt" }).nextElementSibling
    ?.textContent;

describe("SearchClassPage", () => {
  it("shows the controller and the server of a search class", async () => {
    await show("eck");
    expect(dynamic).toBe("force-dynamic");
    expect(screen.getByRole("heading", { level: 1, name: "eck" })).toBeTruthy();
    expect(screen.getByText("Search class, read-only")).toBeTruthy();
    expect(
      within(panel("Controller")).getByText("Accepted: True · Accepted"),
    ).toBeTruthy();
    const servers = within(panel("Servers"));
    expect(servers.getByText("orders-search")).toBeTruthy();
    expect(servers.getByText("Ready: False · SizeFormMissing")).toBeTruthy();
  });

  it("shows the facts of the ECKSettings and links its editor", async () => {
    await show("eck");
    const settings = panel("Settings");
    expect(term(settings, "Kind")).toBe("ECKSettings");
    expect(term(settings, "StorageClass")).toBe("Not set");
    expect(term(settings, "Keystore Secrets")).toBe("None");
    expect(term(settings, "Volumes on server delete")).toBe(
      "Delete, the default",
    );
    expect(
      within(settings)
        .getByRole("link", { name: "Edit the settings" })
        .getAttribute("href"),
    ).toBe("/setup/search-class-settings/ECKSettings/default");
    expect(readSettingsObject).not.toHaveBeenCalled();
  });

  it("names the ECKSettings and says it does not exist when the read list has no such object", async () => {
    await show("eck-large");
    const settings = within(panel("Settings"));
    expect(settings.getByText("large")).toBeTruthy();
    expect(settings.queryByRole("link")).toBeNull();
    expect(
      settings.getByText("The ECKSettings large does not exist."),
    ).toBeTruthy();
  });

  it("names the ECKSettings and says the list is not read when the fleet manager has no right to read it", async () => {
    served.failing = "ECKSettings";
    await show("eck");
    const settings = panel("Settings");
    expect(term(settings, "Name")).toBe("default");
    expect(
      within(settings).queryByText("Keystore Secrets", { selector: "dt" }),
    ).toBeNull();
    expect(
      within(settings)
        .getByRole("link", { name: "Edit the settings" })
        .getAttribute("href"),
    ).toBe("/setup/search-class-settings/ECKSettings/default");
    expect(
      within(settings).getByText(notReadText(["ECKSettings"])),
    ).toBeTruthy();
  });

  it("shows the read YAML of a settings kind that the fleet manager does not edit", async () => {
    served.read = {
      ref: {
        group: "example.com",
        kind: "ManagedSearchSettings",
        name: "production",
      },
      state: "read",
      yaml: "kind: ManagedSearchSettings\n",
      readAt: "2026-01-03T10:00:00Z",
    };
    await show("managed-search");
    expect(readSettingsObject).toHaveBeenCalledWith({
      group: "example.com",
      kind: "ManagedSearchSettings",
      name: "production",
    });
    const settings = within(panel("Settings"));
    expect(settings.queryByRole("link")).toBeNull();
    fireEvent.click(settings.getByRole("button", { name: "Show YAML" }));
    expect(
      settings.getByRole("region", { name: "ManagedSearchSettings YAML" })
        .textContent,
    ).toBe("kind: ManagedSearchSettings\n");
  });

  it("answers not found only when the read of the classes has no class of the name", async () => {
    await expect(show("missing")).rejects.toThrow("NEXT_NOT_FOUND");
    served.failing = "SearchServerClass";
    await show("missing");
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read SearchServerClass: SearchServerClass is forbidden",
    );
  });
});
