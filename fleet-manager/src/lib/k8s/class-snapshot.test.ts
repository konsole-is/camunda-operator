import { beforeEach, describe, expect, it, vi } from "vitest";
import { DATABASE_CLASSES, SEARCH_CLASSES } from "@/lib/serverclass/kinds";
import { loadClassPage, loadClassSnapshot } from "./class-snapshot";
import { list } from "./read";
import { readSettingsObject } from "./settings-object";

const k8s = vi.hoisted(() => ({
  failing: [] as string[],
  lists: {} as Record<string, unknown[]>,
}));
vi.mock("./read", () => ({
  list: vi.fn(async (kind: string) => {
    if (k8s.failing.includes(kind)) throw new Error(`${kind} is forbidden`);
    return k8s.lists[kind] ?? [];
  }),
}));
vi.mock("./settings-object", () => ({
  readSettingsObject: vi.fn(async () => ({ state: "missing" })),
}));

beforeEach(() => {
  k8s.failing = [];
  k8s.lists = {};
  vi.mocked(list).mockClear();
  vi.mocked(readSettingsObject).mockClear();
});

const searchClass = (name: string, ref?: Record<string, string>) => ({
  kind: "SearchServerClass",
  metadata: { name },
  spec: { controller: "camunda.io/eck", ...(ref && { parametersRef: ref }) },
});

describe("loadClassSnapshot", () => {
  it("reads the search kinds for SEARCH_CLASSES", async () => {
    await loadClassSnapshot(SEARCH_CLASSES);
    expect(vi.mocked(list).mock.calls.map(([kind]) => kind)).toEqual([
      "SearchServerClass",
      "SearchServer",
      "ECKSettings",
    ]);
  });

  it("reads the database kinds for DATABASE_CLASSES", async () => {
    await loadClassSnapshot(DATABASE_CLASSES);
    expect(vi.mocked(list).mock.calls.map(([kind]) => kind)).toEqual([
      "DatabaseServerClass",
      "DatabaseServer",
      "CloudNativePGSettings",
    ]);
  });
});

describe("loadClassPage", () => {
  it("gives undefined only when the classes were read and none has the name", async () => {
    expect(await loadClassPage(SEARCH_CLASSES, "eck")).toBeUndefined();
    k8s.failing = ["SearchServerClass"];
    expect(await loadClassPage(SEARCH_CLASSES, "eck")).toMatchObject({
      initial: {
        readErrors: [
          {
            kind: "SearchServerClass",
            message: "SearchServerClass is forbidden",
          },
        ],
      },
    });
  });

  it("reads no settings object of a kind that the page edits", async () => {
    k8s.lists = {
      SearchServerClass: [
        searchClass("eck", {
          group: "providers.camunda.io",
          kind: "ECKSettings",
          name: "default",
        }),
      ],
    };
    const page = await loadClassPage(SEARCH_CLASSES, "eck");
    expect(page?.read).toBeUndefined();
    expect(readSettingsObject).not.toHaveBeenCalled();
  });

  it("reads the settings object of another kind once", async () => {
    const ref = {
      group: "example.com",
      kind: "ManagedSearchSettings",
      name: "production",
    };
    k8s.lists = { SearchServerClass: [searchClass("managed-search", ref)] };
    const page = await loadClassPage(SEARCH_CLASSES, "managed-search");
    expect(page?.read).toEqual({ state: "missing" });
    expect(readSettingsObject).toHaveBeenCalledWith(ref);
  });
});
