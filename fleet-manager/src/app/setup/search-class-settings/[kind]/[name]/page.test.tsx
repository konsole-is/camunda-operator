// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import type { Change } from "@/lib/write/types";
import { applySettingsChange, previewSettingsChange } from "../../actions";
import SearchClassSettingsPage, { dynamic } from "./page";

const served = vi.hoisted(() => ({
  failing: "",
  mode: "direct" as string | undefined,
}));

vi.mock("next/navigation", () => ({
  notFound: vi.fn(() => {
    throw new Error("NEXT_NOT_FOUND");
  }),
  useRouter: () => ({ push: vi.fn() }),
}));
vi.mock("@/lib/k8s/read", async () => {
  const { searchClassFixtures } =
    await import("@/components/setup/search-classes/fixtures");
  return {
    list: vi.fn(async (kind: string) => {
      if (kind === served.failing) throw new Error(`${kind} is forbidden`);
      const lists = searchClassFixtures();
      for (const s of lists.settings) s.metadata.resourceVersion = "7";
      return (
        {
          SearchServerClass: lists.classes,
          SearchServer: lists.servers,
          ECKSettings: lists.settings,
        } as Record<string, unknown[]>
      )[kind];
    }),
  };
});
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind !== served.failing),
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind === served.failing),
  useGitSync: () => "waiting",
  useGitGone: () => "waiting",
}));
vi.mock("@/lib/write/writer", () => ({
  writeMode: vi.fn(async () => served.mode),
}));
vi.mock("../../actions", () => ({
  previewSettingsChange: vi.fn(async (change: Change) => ({
    objects: [
      {
        ref: { kind: "ECKSettings", name: "default" },
        diff: [{ op: "added", text: "  - secretName: s3" }],
        after: change.apply[0],
      },
    ],
    errors: [],
  })),
  applySettingsChange: vi.fn(async () => ({ ok: true, mode: "direct" })),
}));

afterEach(() => {
  cleanup();
  vi.mocked(applySettingsChange).mockClear();
  vi.mocked(previewSettingsChange).mockClear();
  served.failing = "";
  served.mode = "direct";
});

const params = (kind: string, name: string) => ({
  params: Promise.resolve({ kind, name }),
  searchParams: Promise.resolve({}),
});
const show = async (name = "default") =>
  render(await SearchClassSettingsPage(params("ECKSettings", name)), {
    wrapper: GitPushesProvider,
  });
const section = (title: string) =>
  screen.getByText(title, { selector: "summary" }).parentElement!;

describe("SearchClassSettingsPage", () => {
  it("shows the settings with the classes that use them and the servers that a restart reaches", async () => {
    await show();
    expect(dynamic).toBe("force-dynamic");
    expect(
      screen.getByRole("heading", { level: 1, name: "default" }),
    ).toBeTruthy();
    expect(screen.getByText("ECK settings")).toBeTruthy();
    const classes = within(screen.getByRole("region", { name: "Classes" }));
    expect(
      classes.getByRole("link", { name: "eck" }).getAttribute("href"),
    ).toBe("/setup/search-classes/eck");
    expect(classes.queryByText("eck-large")).toBeNull();
    expect(classes.getByRole("note").textContent).toMatch(
      /^A change in Scheduling, Pods, Environment, or Keystore restarts the Elasticsearch nodes of each server of these classes\..* 1 server uses them now\.$/,
    );
  });

  it("saves a keystore Secret with the resourceVersion that the page read", async () => {
    await show();
    const keystore = section("Keystore");
    fireEvent.click(
      within(keystore).getByRole("button", { name: "Add a Secret" }),
    );
    fireEvent.change(within(keystore).getByLabelText("Name of the Secret"), {
      target: { value: "s3" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const review = within(
      screen.getByRole("region", { name: "Review the settings" }),
    );
    const save = review.getByRole("button", { name: "Save" });
    await waitFor(() =>
      expect((save as HTMLButtonElement).disabled).toBe(false),
    );
    fireEvent.click(save);

    await waitFor(() => expect(applySettingsChange).toHaveBeenCalledOnce());
    const change = vi.mocked(applySettingsChange).mock.calls[0][0];
    expect(change.preconditions).toEqual({ "ECKSettings//default": "7" });
    expect(change.apply[0].spec).toEqual({
      secureSettings: [{ secretName: "s3" }],
    });
  });

  it("keeps the review closed while a keystore row has no Secret name, and names the field", async () => {
    await show();
    fireEvent.click(
      within(section("Keystore")).getByRole("button", { name: "Add a Secret" }),
    );
    expect(
      within(section("Keystore")).getByText("Enter the name of the Secret."),
    ).toBeTruthy();
    const bar = within(screen.getByRole("region", { name: "Unsaved changes" }));
    expect(
      (bar.getByRole("button", { name: "Review" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
  });

  it("disables the form without a writer", async () => {
    served.mode = undefined;
    await show();
    expect(screen.getByLabelText("Exporter image").matches(":disabled")).toBe(
      true,
    );
  });

  it("shows the read error and no form when the settings cannot be read", async () => {
    served.failing = "ECKSettings";
    await show();
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read ECKSettings: ECKSettings is forbidden",
    );
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of ECKSettings.",
      ),
    ).toBeTruthy();
    expect(screen.queryByLabelText("Exporter image")).toBeNull();
  });

  it.each([
    ["another kind", "CloudNativePGSettings", "default"],
    ["settings that do not exist", "ECKSettings", "gone"],
  ])("answers not found for %s", async (_case, kind, name) => {
    await expect(SearchClassSettingsPage(params(kind, name))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });
});
