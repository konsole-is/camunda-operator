// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import type { ReadError } from "@/lib/k8s/unread";
import type { WriteMode, WriteResult } from "@/lib/write/types";
import {
  EnvironmentEditor,
  type EnvironmentActions,
} from "./environment-editor";
import { environmentFixtures } from "./fixtures";
import type { EnvironmentSources } from "./sources";

const router = vi.hoisted(() => ({ push: vi.fn() }));
const sync = vi.hoisted(() => ({ state: "waiting" }));
vi.mock("next/navigation", () => ({ useRouter: () => router }));
vi.mock("@/lib/k8s/hooks", () => ({
  useGitSync: () => sync.state,
  useGitGone: () => sync.state,
}));

const PUSHED: WriteResult = {
  ok: true,
  mode: "git",
  commit: "4f1c3a7e9b2d8c6f0a5e1b3d4f1c3a7e9b2d8c6f",
  revisions: { "Environment//production": "abc" },
  paths: { "Environment//production": "environment/production.yaml" },
  deleted: {},
};

function setup(
  opts: {
    name?: string;
    mode?: WriteMode;
    sources?: EnvironmentSources & { stale?: string[]; unfresh?: string[] };
    result?: WriteResult;
    errors?: ReadError[];
  } = {},
) {
  const {
    name = "production",
    sources = environmentFixtures(),
    result = { ok: true, mode: "direct" },
    errors = [],
  } = opts;
  const mode = "mode" in opts ? opts.mode : "direct";
  const actions = {
    previewChange: vi.fn<EnvironmentActions["previewChange"]>(async () => ({
      objects: [],
      errors: [],
    })),
    applyChange: vi.fn<EnvironmentActions["applyChange"]>(async () => result),
    previewLabel: vi.fn(async () => ({ objects: [], errors: [] })),
    applyLabel: vi.fn(async () => ({
      ok: true as const,
      mode: "direct" as const,
    })),
  };
  const view = (s: EnvironmentSources) => (
    <GitPushesProvider>
      <EnvironmentEditor
        sources={{ ...s, errors }}
        name={name === "" ? undefined : name}
        mode={mode}
        actions={actions}
      />
    </GitPushesProvider>
  );
  const { rerender } = render(view(sources));
  return { actions, rerender: (s: EnvironmentSources) => rerender(view(s)) };
}

const displayName = () =>
  screen.getByLabelText("Display name") as HTMLInputElement;

async function saveDisplayName(value: string, confirm = "Save") {
  fireEvent.change(displayName(), { target: { value } });
  fireEvent.click(screen.getByRole("button", { name: "Review" }));
  const button = screen.getByRole("button", { name: confirm });
  await waitFor(() => expect(button).toHaveProperty("disabled", false));
  fireEvent.click(button);
}

beforeEach(() => {
  router.push.mockClear();
  sync.state = "waiting";
});
afterEach(cleanup);

describe("EnvironmentEditor", () => {
  it("shows the message of Ready=False", () => {
    const sources = environmentFixtures();
    sources.environments[0].status = {
      conditions: [
        {
          type: "Ready",
          status: "False",
          reason: "InvalidReference",
          message:
            "The spec names objects that do not exist: CamundaRelease 8.9.9",
          lastTransitionTime: "2026-11-10T10:00:00Z",
        },
      ],
    };
    setup({ sources });
    expect(screen.getByRole("alert").textContent).toBe(
      "The spec names objects that do not exist: CamundaRelease 8.9.9",
    );
    expect(document.body.textContent).toContain("Not ready");
  });

  it("offers Delete only while no namespace carries the label", () => {
    setup();
    expect(
      screen.getByText(
        "Delete is possible when no namespace carries the label of this environment.",
      ),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Review the delete" }),
    ).toBeNull();
    cleanup();
    const sources = environmentFixtures();
    sources.namespaces = sources.namespaces.filter(
      (n) => n.metadata?.name !== "team-c",
    );
    setup({ name: "staging", sources });
    expect(
      screen.getByRole("button", { name: "Review the delete" }),
    ).toBeTruthy();
  });

  it("closes the delete review when another actor deletes the environment", () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    const { rerender } = setup({ sources });
    fireEvent.change(screen.getByLabelText(/to confirm/), {
      target: { value: "production" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review the delete" }));
    expect(
      screen.getByRole("region", { name: "Review the delete" }),
    ).toBeTruthy();
    rerender({
      ...sources,
      environments: sources.environments.filter(
        (e) => e.metadata.name !== "production",
      ),
    });
    expect(
      screen.queryByRole("region", { name: "Review the delete" }),
    ).toBeNull();
  });

  it("a confirmed delete writes the delete change", async () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    const { actions } = setup({ sources });
    fireEvent.change(screen.getByLabelText(/to confirm/), {
      target: { value: "production" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review the delete" }));
    const confirm = screen.getByRole("button", {
      name: "Delete the environment",
    });
    await waitFor(() => expect(confirm).toHaveProperty("disabled", false));
    expect(actions.previewChange).toHaveBeenCalledTimes(1);
    fireEvent.click(confirm);
    await waitFor(() =>
      expect(router.push).toHaveBeenCalledWith("/setup/environments"),
    );
    expect(actions.applyChange).toHaveBeenCalledWith({
      intent: "Delete the environment production",
      apply: [],
      delete: [
        {
          apiVersion: "fleet.camunda.io/v1alpha1",
          kind: "Environment",
          name: "production",
        },
      ],
      preconditions: { "Environment//production": "12" },
    });
  });

  it("saves an edit with the resourceVersion that the form read and no force", async () => {
    const { actions } = setup();
    await saveDisplayName("Prod");
    await waitFor(() => expect(actions.applyChange).toHaveBeenCalledTimes(1));
    const saved = actions.applyChange.mock.calls[0][0];
    expect(saved).toMatchObject({
      intent: "Change the environment production",
      preconditions: { "Environment//production": "12" },
      apply: [{ spec: { displayName: "Prod" } }],
    });
    expect(saved.force).toBeUndefined();
  });

  it("a save that changes a field of kubectl shows the field and asks", async () => {
    const { actions } = setup();
    const ref = {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      name: "production",
    };
    const ownership = [
      {
        ref,
        changed: [
          {
            path: "spec.displayName",
            steps: [{ field: "spec" }, { field: "displayName" }],
            managers: [
              {
                name: "kubectl-client-side-apply",
                operation: "Update",
                kind: "other" as const,
                known: true,
              },
            ],
          },
        ],
        cleared: [],
      },
    ];
    actions.previewChange.mockImplementation(async (change) =>
      change.takeOver
        ? { objects: [], errors: [], ownership }
        : {
            objects: [],
            errors: [
              {
                code: "Conflict",
                message: 'conflict with "kubectl-client-side-apply"',
                path: "spec.displayName",
                ref,
              },
            ],
            ownership,
          },
    );
    fireEvent.change(displayName(), { target: { value: "Prod" } });
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const choice = await screen.findByRole("checkbox", {
      name: "Take over these fields",
    });
    expect(
      screen.getByRole("group", { name: "Fields that another tool set" })
        .textContent,
    ).toContain(
      "spec.displayName: kubectl-client-side-apply set it. The save changes it.",
    );
    const save = screen.getByRole("button", { name: "Save" });
    expect(save).toHaveProperty("disabled", true);

    fireEvent.click(choice);
    await waitFor(() => expect(save).toHaveProperty("disabled", false));
    fireEvent.click(save);
    await waitFor(() => expect(actions.applyChange).toHaveBeenCalledTimes(1));
    expect(actions.applyChange.mock.calls[0][0]).toMatchObject({
      takeOver: { "Environment//production": ["spec.displayName"] },
    });
    expect(actions.applyChange.mock.calls[0][0].force).toBeUndefined();
  });

  it("counts the changed fields and blocks Review with the first error", () => {
    setup();
    expect(
      screen.queryByRole("region", { name: "Unsaved changes" }),
    ).toBeNull();
    fireEvent.change(displayName(), { target: { value: "x".repeat(65) } });
    fireEvent.change(screen.getByLabelText("Color"), {
      target: { value: "#000000" },
    });
    expect(screen.getByText("2 unsaved changes")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Review" })).toHaveProperty(
      "disabled",
      true,
    );
  });

  it("Discard loads the live copy", () => {
    setup();
    fireEvent.change(displayName(), { target: { value: "Prod" } });
    fireEvent.click(screen.getByRole("button", { name: "Discard" }));
    expect(displayName().value).toBe("Production");
  });

  it("reads Push to Git in Git mode", async () => {
    setup({ mode: "git", result: PUSHED });
    fireEvent.change(displayName(), { target: { value: "Prod" } });
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    await waitFor(() =>
      expect(
        screen.getByRole("button", { name: "Push to Git" }),
      ).toHaveProperty("disabled", false),
    );
  });

  it("keeps the form disabled while a push waits for GitOps", async () => {
    const { rerender } = setup({ mode: "git", result: PUSHED });
    await saveDisplayName("Prod", "Push to Git");
    await waitFor(() =>
      expect(screen.getByText("Waiting for GitOps to apply")).toBeTruthy(),
    );
    expect(displayName().matches(":disabled")).toBe(true);
    expect(displayName().value).toBe("Prod");

    sync.state = "applied";
    const applied = environmentFixtures();
    applied.environments[0].spec.displayName = "Prod";
    applied.environments[0].metadata.resourceVersion = "13";
    applied.environments[0].metadata.annotations = {
      "fleet.camunda.io/revision": "abc",
    };
    rerender(applied);
    await waitFor(() => expect(displayName().matches(":disabled")).toBe(false));
    expect(displayName().value).toBe("Prod");
    expect(
      screen.queryByRole("region", { name: "Unsaved changes" }),
    ).toBeNull();
  });

  it("creates an environment and opens its editor once it shows in the live list", async () => {
    const { actions, rerender } = setup({ name: "" });
    fireEvent.change(screen.getByLabelText("Name"), {
      target: { value: "lab" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const save = screen.getByRole("button", { name: "Save" });
    await waitFor(() => expect(save).toHaveProperty("disabled", false));
    fireEvent.click(save);
    await waitFor(() => expect(actions.applyChange).toHaveBeenCalledTimes(1));
    expect(actions.applyChange.mock.calls[0][0]).toEqual({
      intent: "Create the environment lab",
      apply: [
        {
          apiVersion: "fleet.camunda.io/v1alpha1",
          kind: "Environment",
          metadata: { name: "lab" },
          spec: { deletionPolicy: "Delete" },
        },
      ],
      create: ["Environment//lab"],
    });
    expect(router.push).not.toHaveBeenCalled();
    const sources = environmentFixtures();
    sources.environments.push({
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      metadata: { name: "lab" },
      spec: {},
    });
    rerender(sources);
    await waitFor(() =>
      expect(router.push).toHaveBeenCalledWith("/setup/environments/lab"),
    );
  });

  it("refuses the name of an environment that exists", () => {
    setup({ name: "" });
    fireEvent.change(screen.getByLabelText("Name"), {
      target: { value: "staging" },
    });
    expect(
      screen.getAllByText("An environment with this name exists.").length,
    ).toBeGreaterThan(0);
  });

  it("offers no Delete while the namespaces cannot be read", () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    setup({
      sources,
      errors: [{ kind: "Namespace", message: "namespaces is forbidden" }],
    });
    expect(
      screen.getByText(
        "Delete is possible when the fleet manager can read the namespaces.",
      ),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Delete the environment" }),
    ).toBeNull();
  });

  it("keeps the form disabled after a direct save until the saved copy arrives", async () => {
    const { rerender } = setup();
    await saveDisplayName("Prod");
    await waitFor(() => expect(displayName().matches(":disabled")).toBe(true));
    expect(
      screen.queryByRole("region", { name: "Unsaved changes" }),
    ).toBeNull();

    const saved = environmentFixtures();
    saved.environments[0].spec.displayName = "Prod";
    saved.environments[0].metadata.resourceVersion = "13";
    rerender(saved);
    await waitFor(() => expect(displayName().matches(":disabled")).toBe(false));
    expect(displayName().value).toBe("Prod");
  });

  it("keeps the form disabled after a create until the page moves to the new environment", async () => {
    setup({ name: "" });
    fireEvent.change(screen.getByLabelText("Name"), {
      target: { value: "lab" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const save = screen.getByRole("button", { name: "Save" });
    await waitFor(() => expect(save).toHaveProperty("disabled", false));
    fireEvent.click(save);
    await waitFor(() =>
      expect(
        (screen.getByLabelText("Name") as HTMLInputElement).matches(
          ":disabled",
        ),
      ).toBe(true),
    );
    expect(
      screen.queryByRole("region", { name: "Unsaved changes" }),
    ).toBeNull();
  });

  it("unlocks the form when GitOps applied the push, also after the toast was dismissed", async () => {
    const { rerender } = setup({ mode: "git", result: PUSHED });
    await saveDisplayName("Prod", "Push to Git");
    await waitFor(() =>
      expect(screen.getByText("Waiting for GitOps to apply")).toBeTruthy(),
    );
    fireEvent.click(screen.getByRole("button", { name: "Dismiss" }));
    sync.state = "applied";
    const applied = environmentFixtures();
    applied.environments[0].spec.displayName = "Prod";
    applied.environments[0].metadata.resourceVersion = "13";
    applied.environments[0].metadata.annotations = {
      "fleet.camunda.io/revision": "abc",
    };
    rerender(applied);
    await waitFor(() => expect(displayName().matches(":disabled")).toBe(false));
  });

  it("blocks Review while a fixed label row has an error", () => {
    setup();
    const labels = screen.getByRole("group", {
      name: "Fixed labels of a new namespace",
    });
    const add = () =>
      fireEvent.click(
        within(labels).getByRole("button", { name: "Add an entry" }),
      );
    add();
    add();
    const keys = within(labels).getAllByLabelText("Key");
    const values = within(labels).getAllByLabelText("Value");
    fireEvent.change(keys[0], { target: { value: "team" } });
    fireEvent.change(values[0], { target: { value: "a" } });
    fireEvent.change(keys[1], { target: { value: "team" } });
    fireEvent.change(values[1], { target: { value: "b" } });
    expect(screen.getByRole("button", { name: "Review" })).toHaveProperty(
      "disabled",
      true,
    );
    fireEvent.click(screen.getByRole("button", { name: "Discard" }));
    fireEvent.change(displayName(), { target: { value: "Prod" } });
    expect(screen.getByRole("button", { name: "Review" })).toHaveProperty(
      "disabled",
      false,
    );
  });

  it("stays locked when the push settles before the list shows the pushed revision", async () => {
    const { rerender } = setup({ mode: "git", result: PUSHED });
    await saveDisplayName("Prod", "Push to Git");
    await waitFor(() =>
      expect(screen.getByText("Waiting for GitOps to apply")).toBeTruthy(),
    );
    sync.state = "applied";
    rerender(environmentFixtures());
    await waitFor(() =>
      expect(screen.queryByText("Waiting for GitOps to apply")).toBeNull(),
    );
    expect(displayName().matches(":disabled")).toBe(true);
    expect(displayName().value).toBe("Prod");

    const applied = environmentFixtures();
    applied.environments[0].spec.displayName = "Prod";
    applied.environments[0].metadata.resourceVersion = "13";
    applied.environments[0].metadata.annotations = {
      "fleet.camunda.io/revision": "abc",
    };
    rerender(applied);
    await waitFor(() => expect(displayName().matches(":disabled")).toBe(false));
    expect(displayName().value).toBe("Prod");
  });

  it("unlocks the form when the list shows a revision that replaced the push", async () => {
    const { rerender } = setup({ mode: "git", result: PUSHED });
    await saveDisplayName("Prod", "Push to Git");
    await waitFor(() => expect(displayName().matches(":disabled")).toBe(true));
    const later = environmentFixtures();
    later.environments[0].spec.displayName = "Later";
    later.environments[0].metadata.resourceVersion = "14";
    later.environments[0].metadata.annotations = {
      "fleet.camunda.io/revision": "def",
    };
    rerender(later);
    await waitFor(() => expect(displayName().matches(":disabled")).toBe(false));
    expect(displayName().value).toBe("Later");
  });

  it("loads the environment when it arrives after the first render", () => {
    const { rerender } = setup({
      sources: { ...environmentFixtures(), environments: [] },
    });
    expect(screen.getByRole("alert").textContent).toBe(
      "The environment production does not exist.",
    );
    rerender(environmentFixtures());
    expect(displayName().value).toBe("Production");
    expect(
      screen.queryByRole("region", { name: "Unsaved changes" }),
    ).toBeNull();
  });

  it("says in Git mode that the delete is a commit that GitOps must prune", async () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    setup({ sources, mode: "git" });
    fireEvent.change(screen.getByLabelText(/to confirm/), {
      target: { value: "production" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review the delete" }));
    expect(
      screen.getByText(
        "In Git mode the delete is a commit that removes the file of the environment. GitOps must prune the Environment to delete it from the cluster.",
      ),
    ).toBeTruthy();
    await waitFor(() =>
      expect(
        screen.getByRole("button", { name: "Push the delete to Git" }),
      ).toHaveProperty("disabled", false),
    );
  });

  it("keeps the delete off while a save waits", async () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    setup({ sources });
    await saveDisplayName("Prod");
    await waitFor(() =>
      expect(
        screen
          .getByRole("button", { name: "Review the delete" })
          .matches(":disabled"),
      ).toBe(true),
    );
  });

  it("closes the delete review when a namespace gets the label of the environment", async () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    const { rerender } = setup({ sources });
    fireEvent.change(screen.getByLabelText(/to confirm/), {
      target: { value: "production" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review the delete" }));
    expect(
      screen.getByRole("button", { name: "Delete the environment" }),
    ).toBeTruthy();
    rerender(environmentFixtures());
    expect(
      screen.queryByRole("button", { name: "Delete the environment" }),
    ).toBeNull();
  });

  it("turns changes off when the settings could not be read", () => {
    const sources = environmentFixtures();
    sources.namespaces = sources.namespaces.filter(
      (n) => n.metadata?.name === "legacy",
    );
    setup({ sources, mode: undefined });
    expect(
      screen.getByText(
        "Changes are off: the fleet manager could not read its settings.",
      ),
    ).toBeTruthy();
    expect(displayName().matches(":disabled")).toBe(true);
    expect(screen.getByLabelText("Add a namespace").matches(":disabled")).toBe(
      true,
    );
    expect(
      screen
        .getByRole("button", { name: "Review the delete" })
        .matches(":disabled"),
    ).toBe(true);
  });

  it("offers no Delete while a namespace waits in its review", () => {
    const sources = environmentFixtures();
    sources.namespaces = sources.namespaces.filter(
      (n) => n.metadata?.name === "legacy",
    );
    setup({ sources });
    fireEvent.change(screen.getByLabelText("Add a namespace"), {
      target: { value: "legacy" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Add" }));
    expect(
      screen.queryByRole("button", { name: "Review the delete" }),
    ).toBeNull();
    expect(
      screen.getByText(
        "Delete is possible when the review of the namespace is closed.",
      ),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(
      screen.getByRole("button", { name: "Review the delete" }),
    ).toBeTruthy();
  });

  it("keeps the delete review while the delete writes, also when a namespace gets the label", async () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    const { actions, rerender } = setup({ sources });
    actions.applyChange.mockImplementation(
      () => new Promise<WriteResult>(() => {}),
    );
    fireEvent.change(screen.getByLabelText(/to confirm/), {
      target: { value: "production" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Review the delete" }));
    const confirm = screen.getByRole("button", {
      name: "Delete the environment",
    });
    await waitFor(() => expect(confirm).toHaveProperty("disabled", false));
    fireEvent.click(confirm);
    await waitFor(() => expect(actions.applyChange).toHaveBeenCalled());
    rerender(environmentFixtures());
    expect(
      screen.getByRole("button", { name: "Delete the environment" }),
    ).toBeTruthy();
    expect(displayName().matches(":disabled")).toBe(true);
  });

  it("offers no Delete while the first watch of the namespaces has not answered", () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    setup({ sources: { ...sources, unfresh: ["Namespace"] } });
    expect(
      screen.getByText(
        "Delete is possible when the fleet manager has the current lists.",
      ),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Review the delete" }),
    ).toBeNull();
  });

  it("offers no Delete while the namespace list is not fresh", () => {
    const sources = environmentFixtures();
    sources.namespaces = [];
    setup({ sources: { ...sources, stale: ["Namespace"] } });
    expect(
      screen.getByText(
        "Delete is possible when the fleet manager can read the namespaces.",
      ),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Review the delete" }),
    ).toBeNull();
  });

  it("says in the impact note and in the review that a list could not be read, and not new claims only", async () => {
    setup({
      errors: [{ kind: "CamundaClusterClaim", message: "forbidden" }],
    });
    const unread =
      "The fleet manager has no current list of CamundaClusterClaim, so the claims that this change touches can be more than this note names.";
    fireEvent.change(displayName(), { target: { value: "Prod" } });
    const note = screen.getByRole("note", { name: "Impact" });
    expect(note.textContent).toContain(unread);
    expect(note.textContent).not.toContain("new claims only");
    fireEvent.click(screen.getByRole("button", { name: "Review" }));
    const review = screen.getByRole("region", {
      name: "Review the environment",
    });
    await waitFor(() => expect(review.textContent).toContain(unread));
    expect(review.textContent).not.toContain("new claims only");
  });

  it("says that the environment can be old while its list is not current", () => {
    setup({ sources: { ...environmentFixtures(), stale: ["Environment"] } });
    expect(
      screen.getByText(
        "This is the environment as the page last read it. It can be old.",
      ),
    ).toBeTruthy();
    expect(displayName()).toBeTruthy();
  });

  it("does not say that the environment can be old while its list is current", () => {
    setup({ sources: { ...environmentFixtures(), stale: ["Namespace"] } });
    expect(screen.queryByText(/It can be old\./)).toBeNull();
  });

  it("disables the form when the environment was deleted", () => {
    const { rerender } = setup();
    rerender({ ...environmentFixtures(), environments: [] });
    expect(screen.getByRole("alert").textContent).toBe(
      "The environment production was deleted.",
    );
    expect(
      (screen.getByLabelText("Add a namespace") as HTMLSelectElement).matches(
        ":disabled",
      ),
    ).toBe(true);
  });
});
