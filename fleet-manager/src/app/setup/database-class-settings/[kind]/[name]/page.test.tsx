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
import DatabaseClassSettingsPage, { dynamic } from "./page";

const served = vi.hoisted(() => ({
  // failing is a kind whose read fails, stale a kind whose watch is overdue
  // while the cache still holds its objects, and waiting a kind whose watch
  // has not answered yet and is not overdue.
  failing: "",
  stale: "",
  waiting: "",
  mode: "direct" as string | undefined,
}));

vi.mock("next/navigation", () => ({
  notFound: vi.fn(() => {
    throw new Error("NEXT_NOT_FOUND");
  }),
  useRouter: () => ({ push: vi.fn() }),
}));
vi.mock("@/lib/k8s/read", async () => {
  const { classFixtures } =
    await import("@/components/setup/database-classes/fixtures");
  return {
    list: vi.fn(async (kind: string) => {
      if (kind === served.failing) throw new Error(`${kind} is forbidden`);
      const lists = classFixtures();
      for (const s of lists.settings) s.metadata.resourceVersion = "7";
      return (
        {
          DatabaseServerClass: lists.classes,
          DatabaseServer: lists.servers,
          CloudNativePGSettings: lists.settings,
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
    lists.map(
      ({ kind }) =>
        ![served.failing, served.stale, served.waiting]
          .filter(Boolean)
          .includes(kind),
    ),
  useWatchesOverdue: (lists: { kind: string }[]) =>
    lists.map(({ kind }) =>
      [served.failing, served.stale].filter(Boolean).includes(kind),
    ),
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
        ref: { kind: "CloudNativePGSettings", name: "default" },
        diff: [{ op: "added", text: "  work_mem: 16MB" }],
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
  served.stale = "";
  served.waiting = "";
  served.mode = "direct";
});

const params = (kind: string, name: string) => ({
  params: Promise.resolve({ kind, name }),
  searchParams: Promise.resolve({}),
});
const show = async (name = "default") =>
  render(
    await DatabaseClassSettingsPage(params("CloudNativePGSettings", name)),
    {
      wrapper: GitPushesProvider,
    },
  );
const section = (title: string) =>
  screen.getByText(title, { selector: "summary" }).parentElement!;

describe("DatabaseClassSettingsPage", () => {
  it("shows the settings with the classes that use them and the servers that a restart reaches", async () => {
    await show();
    expect(dynamic).toBe("force-dynamic");
    expect(
      screen.getByRole("heading", { level: 1, name: "default" }),
    ).toBeTruthy();
    const classes = within(screen.getByRole("region", { name: "Classes" }));
    expect(
      classes
        .getByRole("link", { name: "cloudnative-pg" })
        .getAttribute("href"),
    ).toBe("/setup/database-classes/cloudnative-pg");
    expect(classes.getByText("Accepted: True · Accepted")).toBeTruthy();
    expect(classes.getByText("Accepted: False · InvalidSizes")).toBeTruthy();
    expect(classes.queryByText("managed-postgres")).toBeNull();
    expect(classes.getByRole("note").textContent).toBe(
      "A change of some PostgreSQL parameters restarts the instances of each server of these classes. 2 servers use them now.",
    );
    expect(
      (screen.getByLabelText("Base backup schedule") as HTMLInputElement).value,
    ).toBe("0 0 2 * * *");
  });

  it.each([
    ["another kind", "ManagedPostgresSettings", "default"],
    ["settings that do not exist", "CloudNativePGSettings", "gone"],
  ])("answers not found for %s", async (_case, kind, name) => {
    await expect(DatabaseClassSettingsPage(params(kind, name))).rejects.toThrow(
      "NEXT_NOT_FOUND",
    );
  });

  it("keeps the review closed while a parameter breaks a rule, and names the field", async () => {
    await show();
    const parameters = section("PostgreSQL parameters");
    fireEvent.click(
      within(parameters).getByRole("button", { name: "Add a parameter" }),
    );
    fireEvent.change(within(parameters).getByLabelText("Name"), {
      target: { value: "wal_level" },
    });
    expect(
      within(parameters).getByText(
        "Parameter wal_level belongs to the operator or the provider and cannot be set.",
      ),
    ).toBeTruthy();
    const bar = within(screen.getByRole("region", { name: "Unsaved changes" }));
    expect(bar.getByText("Fix 1 field before review.")).toBeTruthy();
    expect(
      (bar.getByRole("button", { name: "Review" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
  });

  it("says under the schedule that CloudNativePG reads the first of five fields as seconds", async () => {
    await show();
    fireEvent.change(screen.getByLabelText("Base backup schedule"), {
      target: { value: "0 2 * * *" },
    });
    expect(
      screen.getByText(/^The schedule has five fields\. CloudNativePG reads/),
    ).toBeTruthy();
  });

  it("saves a parameter with the resourceVersion that the page read", async () => {
    await show();
    const parameters = section("PostgreSQL parameters");
    fireEvent.click(
      within(parameters).getByRole("button", { name: "Add a parameter" }),
    );
    fireEvent.change(within(parameters).getByLabelText("Name"), {
      target: { value: "work_mem" },
    });
    fireEvent.change(within(parameters).getByLabelText("Value"), {
      target: { value: "16MB" },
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
    expect(change.preconditions).toEqual({
      "CloudNativePGSettings//default": "7",
    });
    expect(change.apply[0].spec).toMatchObject({
      parameters: { work_mem: "16MB" },
    });
  });

  it("disables the form without a writer", async () => {
    served.mode = undefined;
    await show();
    expect(
      screen.getByLabelText("Base backup schedule").matches(":disabled"),
    ).toBe(true);
  });

  it("shows the read error and no form when the settings cannot be read", async () => {
    served.failing = "CloudNativePGSettings";
    await show();
    expect(screen.getByRole("alert").textContent).toBe(
      "Could not read CloudNativePGSettings: CloudNativePGSettings is forbidden",
    );
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of CloudNativePGSettings.",
      ),
    ).toBeTruthy();
    expect(screen.queryByLabelText("Base backup schedule")).toBeNull();
  });

  it("says that the settings can be old while their watch is overdue", async () => {
    served.stale = "CloudNativePGSettings";
    await show();
    expect(
      screen.getByText(
        "This is the settings object as the page last read it. It can be old.",
      ),
    ).toBeTruthy();
  });

  it("says of no list that it is not current while the first watches have not answered", async () => {
    served.waiting = "CloudNativePGSettings";
    await show();
    expect(screen.queryByText(/It can be old|Not known:/)).toBeNull();
    expect(
      within(screen.getByRole("region", { name: "Classes" })).getByRole("note")
        .textContent,
    ).toMatch(/1 server uses|2 servers use/);
  });

  it("answers not found only when the read of the settings has no object of the name", async () => {
    served.failing = "CloudNativePGSettings";
    await show("gone");
    expect(
      screen.getByText(
        "Not known: the fleet manager has no current list of CloudNativePGSettings.",
      ),
    ).toBeTruthy();
  });

  it("shows no classes and no number of servers while their lists are not current", async () => {
    served.stale = "DatabaseServerClass";
    await show();
    const classes = within(screen.getByRole("region", { name: "Classes" }));
    expect(classes.queryByText("cloudnative-pg")).toBeNull();
    expect(
      classes.getByText(
        "Not known: the fleet manager has no current list of DatabaseServerClass.",
      ),
    ).toBeTruthy();
    cleanup();

    served.stale = "DatabaseServer";
    await show();
    expect(
      within(screen.getByRole("region", { name: "Classes" })).getByRole("note")
        .textContent,
    ).toBe(
      "A change of some PostgreSQL parameters restarts the instances of each server of these classes.",
    );
  });
});
