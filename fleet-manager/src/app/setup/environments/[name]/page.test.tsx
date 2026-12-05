// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  applyEnvironmentChange,
  applyNamespaceLabel,
  previewEnvironmentChange,
  previewNamespaceLabel,
} from "@/app/setup/environments/actions";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import { writeMode } from "@/lib/write/writer";
import EnvironmentPage, { dynamic } from "./page";

const staging = {
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "Environment",
  metadata: { name: "staging" },
  spec: {},
};

const failing = vi.hoisted(() => ({ kind: "" }));
vi.mock("next/navigation", () => ({
  notFound: vi.fn(() => {
    throw new Error("NEXT_NOT_FOUND");
  }),
  useRouter: () => ({ push: vi.fn() }),
}));
vi.mock("@/lib/k8s/read", () => ({
  list: vi.fn(async (kind: string) => {
    if (kind === failing.kind) throw new Error(`${kind} is forbidden`);
    return kind === "Environment"
      ? ["staging", "new"].map((name) => ({ ...staging, metadata: { name } }))
      : [];
  }),
}));
// The watch of a kind whose server read failed has not answered yet.
vi.mock("@/lib/k8s/hooks", () => ({
  useResources: (_kind: string, _opts: unknown, initial: unknown[]) => ({
    items: initial,
  }),
  useWatchesFresh: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind !== failing.kind),
  // A watch that is not fresh here never answered and is overdue.
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map(({ kind }) => kind !== failing.kind).map((fresh) => !fresh),
  useGitSync: () => "waiting",
  useGitGone: () => "waiting",
}));
vi.mock("@/lib/write/writer", () => ({
  writeMode: vi.fn(async () => "direct"),
}));
vi.mock("@/app/setup/environments/actions", () => ({
  previewEnvironmentChange: vi.fn(),
  applyEnvironmentChange: vi.fn(),
  previewNamespaceLabel: vi.fn(),
  applyNamespaceLabel: vi.fn(),
}));
const editor = vi.hoisted(() => ({
  actions: undefined as unknown,
  // real renders the editor itself, for a test of what the user sees.
  real: false,
}));
vi.mock(
  "@/components/setup/environments/environment-editor",
  async (importOriginal) => {
    const actual =
      await importOriginal<
        typeof import("@/components/setup/environments/environment-editor")
      >();
    return {
      EnvironmentEditorLive: (
        props: Parameters<typeof actual.EnvironmentEditorLive>[0],
      ) => {
        if (editor.real) return <actual.EnvironmentEditorLive {...props} />;
        editor.actions = props.actions;
        return (
          <p>
            editor {props.name} {props.mode ?? "unknown"}
          </p>
        );
      },
    };
  },
);

afterEach(() => {
  cleanup();
  failing.kind = "";
  editor.real = false;
});

const params = (name: string) => ({
  params: Promise.resolve({ name }),
  searchParams: Promise.resolve({}),
});

describe("EnvironmentPage", () => {
  it("calls notFound for an environment that is not in the cache", async () => {
    await expect(EnvironmentPage(params("gone"))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("passes the write mode of the settings", async () => {
    vi.mocked(writeMode).mockResolvedValueOnce("git");
    render(await EnvironmentPage(params("staging")));
    expect(screen.getByText("editor staging git")).toBeTruthy();
    expect(dynamic).toBe("force-dynamic");
  });

  it("opens the editor of an Environment named new", async () => {
    render(await EnvironmentPage(params("new")));
    expect(screen.getByText("editor new direct")).toBeTruthy();
  });

  it("passes no write mode when the settings cannot be read", async () => {
    vi.mocked(writeMode).mockRejectedValueOnce(new Error("forbidden"));
    render(await EnvironmentPage(params("staging")));
    expect(screen.getByText("editor staging unknown")).toBeTruthy();
  });

  it("shows the read error and no environment when the environments cannot be read", async () => {
    failing.kind = "Environment";
    editor.real = true;
    render(await EnvironmentPage(params("staging")), {
      wrapper: GitPushesProvider,
    });
    expect(
      screen.getByRole("heading", { level: 1, name: "staging" }),
    ).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read Environment: Environment is forbidden",
    );
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of Environment.",
      ),
    ).toBeTruthy();
    expect(screen.queryByRole("group")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("gives the editor the server actions of the Environments", async () => {
    render(await EnvironmentPage(params("staging")));
    expect(editor.actions).toEqual({
      previewChange: previewEnvironmentChange,
      applyChange: applyEnvironmentChange,
      previewLabel: previewNamespaceLabel,
      applyLabel: applyNamespaceLabel,
    });
  });
});
