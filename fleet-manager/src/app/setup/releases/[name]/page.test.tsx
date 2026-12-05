// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { listSecretRefsIn } from "@/lib/secrets";
import ReleasePage, { dynamic } from "./page";

const fixtures = vi.hoisted(() => ({
  releases: [
    {
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaRelease",
      metadata: { name: "camunda-8-9-0" },
      spec: { version: "8.9.0" },
    },
  ],
  clusters: [
    {
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaCluster",
      metadata: { namespace: "team-orders", name: "orders" },
      spec: { releaseRef: "camunda-8-9-0" },
    },
  ],
}));
const failing = vi.hoisted(() => ({
  bundled: false,
  kind: "",
  cachedEmpty: "",
}));
const seen = vi.hoisted(() => ({
  props: undefined as unknown,
  // real renders the detail itself, for a test of what the user sees.
  real: false,
}));

vi.mock("next/navigation", () => ({
  notFound: vi.fn(() => {
    throw new Error("NEXT_NOT_FOUND");
  }),
  useRouter: () => ({ push: vi.fn() }),
}));
vi.mock("@/lib/k8s/read", () => ({
  list: vi.fn(async (kind: string) => {
    if (kind === failing.kind) throw new Error(`${kind} is forbidden`);
    return kind === "CamundaRelease"
      ? fixtures.releases
      : kind === "CamundaCluster"
        ? fixtures.clusters
        : [];
  }),
  get: vi.fn(async (kind: string, _ns: unknown, name: string) => {
    if (kind === failing.kind) throw new Error(`${kind} is forbidden`);
    return fixtures.releases.find((r) => r.metadata.name === name);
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
  writeMode: vi.fn(async () => "direct"),
}));
vi.mock("@/lib/bundled", () => ({
  getBundledData: vi.fn(async () => {
    if (failing.bundled) throw new Error("no table");
    return { imagesTable: { schemaVersion: 1, minors: { "8.9": {} } } };
  }),
}));
vi.mock("@/lib/secrets", () => ({
  listSecretRefsIn: vi.fn(async () => ({ "team-orders": [] })),
}));
vi.mock("@/app/setup/releases/actions", () => ({
  previewReleaseChange: vi.fn(),
  applyReleaseChange: vi.fn(),
  previewReleaseMove: vi.fn(),
  applyReleaseMove: vi.fn(),
}));
vi.mock(
  "@/components/setup/releases/release-detail",
  async (importOriginal) => {
    const actual =
      await importOriginal<
        typeof import("@/components/setup/releases/release-detail")
      >();
    return {
      ReleaseDetailLive: (
        props: Parameters<typeof actual.ReleaseDetailLive>[0],
      ) => {
        if (seen.real) return <actual.ReleaseDetailLive {...props} />;
        seen.props = props;
        return (
          <p>
            release {props.data.name} {props.tab}
          </p>
        );
      },
    };
  },
);

afterEach(() => {
  cleanup();
  failing.bundled = false;
  failing.kind = "";
  failing.cachedEmpty = "";
  seen.real = false;
  vi.mocked(listSecretRefsIn).mockClear();
});

const params = (name: string, tab?: string) => ({
  params: Promise.resolve({ name }),
  searchParams: Promise.resolve(tab === undefined ? {} : { tab }),
});

const data = () =>
  (seen.props as { data: { imagesTable: unknown; secrets: unknown } }).data;

describe("ReleasePage", () => {
  it("shows not found for a release that does not exist", async () => {
    await expect(ReleasePage(params("gone"))).rejects.toThrow("NEXT_NOT_FOUND");
  });

  it("reads the Secret refs of the namespaces of the users", async () => {
    render(await ReleasePage(params("camunda-8-9-0")));
    expect(listSecretRefsIn).toHaveBeenCalledWith(["team-orders"]);
    expect(data().secrets).toEqual({ "team-orders": [] });
    expect(dynamic).toBe("force-dynamic");
  });

  it("passes the images table of the bundled data", async () => {
    render(await ReleasePage(params("camunda-8-9-0")));
    expect(data().imagesTable).toEqual({
      schemaVersion: 1,
      minors: { "8.9": {} },
    });
  });

  it("passes an empty images table when the table cannot be read", async () => {
    failing.bundled = true;
    render(await ReleasePage(params("camunda-8-9-0")));
    expect(data().imagesTable).toEqual({ schemaVersion: 1, minors: {} });
  });

  it("shows the read error and no release when the releases cannot be read", async () => {
    failing.kind = "CamundaRelease";
    seen.real = true;
    render(await ReleasePage(params("camunda-8-9-0")), {
      wrapper: GitPushesProvider,
    });
    expect(
      screen.getByRole("heading", { level: 1, name: "camunda-8-9-0" }),
    ).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read CamundaRelease: CamundaRelease is forbidden",
    );
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of CamundaRelease.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("tab")).toBeNull();
    expect(screen.queryByText(/does not exist/)).toBeNull();
  });

  it("shows the release of the server while an older cached list misses it and the watch has not answered", async () => {
    failing.cachedEmpty = "CamundaRelease";
    seen.real = true;
    render(await ReleasePage(params("camunda-8-9-0")), {
      wrapper: GitPushesProvider,
    });
    expect(screen.getByRole("tab", { name: "Settings" })).toBeTruthy();
    expect(screen.queryByText(/was deleted|does not exist/)).toBeNull();
  });

  it("selects the Settings tab for an unknown tab", async () => {
    render(await ReleasePage(params("camunda-8-9-0", "nope")));
    expect(screen.getByText("release camunda-8-9-0 settings")).toBeTruthy();
  });
});
