// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  applyPresetChange,
  previewPresetChange,
} from "@/app/setup/presets/actions";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { list } from "@/lib/k8s/read";
import { listSecretRefsIn } from "@/lib/secrets";
import { writeMode } from "@/lib/write/writer";
import PresetPage, { dynamic } from "./page";

const failing = vi.hoisted(() => ({ kind: "", cachedEmpty: "" }));
const standard = vi.hoisted(() => ({
  kind: "ElasticsearchClusterPreset",
  metadata: { name: "standard" },
  spec: {},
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
    return kind === "ElasticsearchClusterPreset" ? [standard] : [];
  }),
}));
// The watch of a kind whose server read failed has not answered yet.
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
vi.mock("@/lib/secrets", () => ({
  listSecretRefsIn: vi.fn(async () => ({
    search: [{ name: "es-credentials", keys: ["password"] }],
  })),
}));
vi.mock("@/lib/write/writer", () => ({
  writeMode: vi.fn(async () => "direct"),
}));
vi.mock("@/app/setup/presets/actions", () => ({
  previewPresetChange: vi.fn(),
  applyPresetChange: vi.fn(),
}));
const detail = vi.hoisted(() => ({
  actions: undefined as unknown,
  secrets: undefined as unknown,
  // real renders the detail itself, for a test of what the user sees.
  real: false,
}));
vi.mock("@/components/setup/presets/preset-detail", async (importOriginal) => {
  const actual =
    await importOriginal<
      typeof import("@/components/setup/presets/preset-detail")
    >();
  return {
    PresetDetailLive: (
      props: Parameters<typeof actual.PresetDetailLive>[0],
    ) => {
      if (detail.real) return <actual.PresetDetailLive {...props} />;
      detail.actions = props.actions;
      detail.secrets = props.secrets;
      return (
        <p>
          detail {props.kind} {props.name} {props.mode ?? "unknown"}
        </p>
      );
    },
  };
});

afterEach(() => {
  cleanup();
  failing.kind = "";
  failing.cachedEmpty = "";
  detail.real = false;
});

const params = (kind: string, name: string) => ({
  params: Promise.resolve({ kind, name }),
  searchParams: Promise.resolve({}),
});

describe("PresetPage", () => {
  it("is not found for an unknown kind segment", async () => {
    await expect(PresetPage(params("redis", "x"))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("is not found for a preset that does not exist", async () => {
    await expect(PresetPage(params("elasticsearch", "gone"))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("is not found for a name that only a preset of another kind has", async () => {
    await expect(PresetPage(params("cluster", "standard"))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("opens the detail of the preset of the kind of the path", async () => {
    vi.mocked(writeMode).mockResolvedValueOnce("git");
    render(await PresetPage(params("elasticsearch", "standard")));
    expect(
      screen.getByText("detail ElasticsearchClusterPreset standard git"),
    ).toBeTruthy();
    expect(dynamic).toBe("force-dynamic");
  });

  it("passes no write mode when the settings cannot be read", async () => {
    vi.mocked(writeMode).mockRejectedValueOnce(new Error("forbidden"));
    render(await PresetPage(params("elasticsearch", "standard")));
    expect(
      screen.getByText("detail ElasticsearchClusterPreset standard unknown"),
    ).toBeTruthy();
  });

  it("gives the detail the server actions of the presets", async () => {
    render(await PresetPage(params("elasticsearch", "standard")));
    expect(detail.actions).toEqual({
      previewChange: previewPresetChange,
      applyChange: applyPresetChange,
    });
  });

  it("shows the read error and no preset when the presets of the kind cannot be read", async () => {
    failing.kind = "ElasticsearchClusterPreset";
    detail.real = true;
    render(await PresetPage(params("elasticsearch", "standard")), {
      wrapper: GitPushesProvider,
    });
    expect(
      screen.getByRole("heading", { level: 1, name: "standard" }),
    ).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read ElasticsearchClusterPreset: ElasticsearchClusterPreset is forbidden",
    );
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of ElasticsearchClusterPreset.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("group")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("shows the preset of the server while an older cached list misses it and the watch has not answered", async () => {
    failing.cachedEmpty = "ElasticsearchClusterPreset";
    detail.real = true;
    render(await PresetPage(params("elasticsearch", "standard")), {
      wrapper: GitPushesProvider,
    });
    expect(
      screen.getByRole("heading", { level: 1, name: "standard" }),
    ).toBeTruthy();
    expect(screen.queryByText(/was deleted|does not exist/)).toBeNull();
  });

  it("gives the detail the Secrets of the namespaces that use the preset", async () => {
    vi.mocked(list).mockImplementation((async (kind: string) =>
      kind === "ElasticsearchCluster"
        ? [
            {
              kind,
              metadata: { namespace: "search", name: "logs" },
              spec: { presetRef: "standard" },
            },
          ]
        : kind === "ElasticsearchClusterPreset"
          ? [standard]
          : []) as unknown as typeof list);
    render(await PresetPage(params("elasticsearch", "standard")));
    expect(vi.mocked(listSecretRefsIn)).toHaveBeenCalledWith(["search"]);
    expect(detail.secrets).toEqual({
      search: [{ name: "es-credentials", keys: ["password"] }],
    });
  });
});
