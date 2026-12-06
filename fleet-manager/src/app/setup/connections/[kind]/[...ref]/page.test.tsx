// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  applyContractChange,
  previewContractChange,
} from "@/app/setup/connections/actions";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { writeMode } from "@/lib/write/writer";
import ConnectionPage, { dynamic } from "./page";

const failing = vi.hoisted(() => ({ kind: "", cachedEmpty: "" }));
vi.mock("next/navigation", () => ({
  notFound: vi.fn(() => {
    throw new Error("NEXT_NOT_FOUND");
  }),
  useRouter: () => ({ push: vi.fn() }),
  useSearchParams: () => new URLSearchParams(),
}));
vi.mock("@/lib/k8s/read", () => ({
  list: vi.fn(async (kind: string) => {
    if (kind === failing.kind) throw new Error(`${kind} is forbidden`);
    if (kind === "ObjectStorageConfig")
      return [
        { kind, metadata: { namespace: "team-a", name: "backups" }, spec: {} },
      ];
    if (kind === "ManagementAuthConfig")
      return [{ kind, metadata: { name: "plane-a" } }];
    return [];
  }),
}));
// failing.cachedEmpty is a kind whose list from an earlier visit is empty
// and whose watch has not answered yet.
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (kind: string, _opts: unknown, initial: unknown[]) => ({
    items: kind === failing.cachedEmpty ? [] : initial,
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(
      ({ kind }) => kind !== failing.kind && kind !== failing.cachedEmpty,
    ),
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind === failing.kind),
  useGitSync: () => "waiting",
  useGitGone: () => "waiting",
}));
vi.mock("@/lib/write/writer", () => ({
  writeMode: vi.fn(async () => "git"),
}));
vi.mock("@/app/setup/connections/actions", () => ({
  previewContractChange: vi.fn(),
  applyContractChange: vi.fn(),
}));
const passed = vi.hoisted(() => ({
  props: undefined as unknown,
  // real renders the detail itself, for a test of what the user sees.
  real: false,
}));
vi.mock(
  "@/components/setup/connections/connection-detail",
  async (importOriginal) => {
    const actual =
      await importOriginal<
        typeof import("@/components/setup/connections/connection-detail")
      >();
    return {
      ConnectionDetailLive: (
        props: Parameters<typeof actual.ConnectionDetailLive>[0],
      ) => {
        if (passed.real) return <actual.ConnectionDetailLive {...props} />;
        passed.props = props;
        return (
          <p>
            detail {props.target.kind} {props.target.namespace ?? "-"}{" "}
            {props.target.name}
          </p>
        );
      },
    };
  },
);

afterEach(() => {
  cleanup();
  failing.kind = "";
  failing.cachedEmpty = "";
  passed.real = false;
});

const params = (kind: string, ref: string[]) => ({
  params: Promise.resolve({ kind, ref }),
  searchParams: Promise.resolve({}),
});

describe("ConnectionPage", () => {
  it("opens a namespaced contract from its namespace and name", async () => {
    render(
      await ConnectionPage(params("object-storage", ["team-a", "backups"])),
    );
    expect(
      screen.getByText("detail ObjectStorageConfig team-a backups"),
    ).toBeTruthy();
    expect(dynamic).toBe("force-dynamic");
  });

  it("passes the write mode and the actions", async () => {
    render(
      await ConnectionPage(params("object-storage", ["team-a", "backups"])),
    );
    expect(passed.props).toMatchObject({
      mode: "git",
      actions: {
        previewChange: previewContractChange,
        applyChange: applyContractChange,
      },
    });
  });

  it("opens the page without a write mode when the settings cannot be read", async () => {
    vi.mocked(writeMode).mockRejectedValueOnce(new Error("no settings"));
    render(
      await ConnectionPage(params("object-storage", ["team-a", "backups"])),
    );
    expect((passed.props as { mode?: string }).mode).toBeUndefined();
  });

  it("opens a Management Identity contract from its name", async () => {
    render(await ConnectionPage(params("management-identity", ["plane-a"])));
    expect(
      screen.getByText("detail ManagementAuthConfig - plane-a"),
    ).toBeTruthy();
  });

  it("shows the read error and no contract when the contracts of the kind cannot be read", async () => {
    failing.kind = "ObjectStorageConfig";
    passed.real = true;
    render(
      await ConnectionPage(params("object-storage", ["team-a", "orders"])),
      { wrapper: GitPushesProvider },
    );
    expect(
      screen.getByRole("heading", { level: 1, name: "orders" }),
    ).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read ObjectStorageConfig: ObjectStorageConfig is forbidden",
    );
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of ObjectStorageConfig.",
      ),
    ).toBeTruthy();
    expect(screen.queryByText(/does not exist/)).toBeNull();
  });

  it("shows the contract of the server while an older cached list misses it and the watch has not answered", async () => {
    failing.cachedEmpty = "ObjectStorageConfig";
    passed.real = true;
    render(
      await ConnectionPage(params("object-storage", ["team-a", "backups"])),
      { wrapper: GitPushesProvider },
    );
    expect(
      screen.getByRole("heading", { level: 1, name: "backups" }),
    ).toBeTruthy();
    expect(screen.queryByText(/was deleted|does not exist/)).toBeNull();
  });

  it.each<[string, string[]]>([
    ["buckets", ["team-a", "backups"]],
    ["object-storage", ["backups"]],
    ["management-identity", ["team-a", "plane-a"]],
    ["object-storage", ["team-a", "gone"]],
    ["object-storage", ["team-b", "backups"]],
  ])("is not found for the tab %j and the segments %j", async (kind, ref) => {
    await expect(ConnectionPage(params(kind, ref))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });
});
