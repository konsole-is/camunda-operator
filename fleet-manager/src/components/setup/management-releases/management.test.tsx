import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { GitPushesProvider } from "@/components/fleet/git-pushes";
import type { WriteResult } from "@/lib/write/types";
import { draftErrors } from "./draft";
import { managementFixtures } from "./fixtures";
import { ManagementSettings } from "./settings";
import { ManagementRollout } from "./rollout-tab";
import type { ManagementActions } from "./model";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));
vi.mock("@/lib/k8s/hooks", () => ({
  useGitSync: () => "waiting",
  useGitGone: () => "waiting",
}));

afterEach(cleanup);

function actions(result: WriteResult = { ok: true, mode: "direct" }) {
  return {
    previewChange: vi.fn<ManagementActions["previewChange"]>(async () => ({
      objects: [],
      errors: [],
    })),
    applyChange: vi.fn<ManagementActions["applyChange"]>(async () => result),
    previewMove: vi.fn<ManagementActions["previewMove"]>(async () => ({
      objects: [],
      errors: [],
    })),
    applyMove: vi.fn<ManagementActions["applyMove"]>(async () => result),
  };
}
const set = (label: string, value: string) =>
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
const click = (name: string) =>
  fireEvent.click(screen.getByRole("button", { name }));
async function confirm(name: string) {
  const button = await screen.findByRole("button", { name });
  await waitFor(() => expect(button).toHaveProperty("disabled", false));
  fireEvent.click(button);
}

it("requires a tag or digest on a pin and permits dotted release names", () => {
  const draft = {
    name: "plane-8.10",
    spec: {
      identity: { version: "8.10.7" },
      images: { identity: "registry.example:5000/identity" },
    },
  };
  expect(draftErrors(draft, [])).toEqual({
    "image.identity": expect.stringMatching(/tag or digest/),
  });
  draft.spec.images.identity += "@sha256:" + "a".repeat(32);
  expect(draftErrors(draft, [])).toEqual({
    "image.identity": expect.stringMatching(/tag or digest/),
  });
  draft.spec.images.identity += "a".repeat(32);
  expect(draftErrors(draft, [])).toEqual({});
});

it.each([
  "https://mirror.example.com/camunda/identity:8.10.7",
  "mirror.example.com//identity:8.10.7",
  "mirror.example.com/Identity:8.10.7",
  "registry:port/identity:8.10.7",
])("rejects a malformed image repository in %s", (identity) => {
  const spec = { identity: { version: "8.10.7" }, images: { identity } };
  expect(draftErrors({ name: "plane", spec }, [])).toHaveProperty([
    "image.identity",
  ]);
});

it.each([
  "registry.example:5000/camunda/identity:8.10.7",
  "[2001:db8::1]:5000/team_1/my--image:RC-1",
  "camunda/identity:8.10.7@sha256:" + "a".repeat(64),
])("accepts a pinned image %s", (identity) => {
  const spec = { identity: { version: "8.10.7" }, images: { identity } };
  expect(draftErrors({ name: "plane", spec }, [])).toEqual({});
});

it("creates a management release with per-process pins and variables", async () => {
  const writes = actions();
  render(
    <GitPushesProvider>
      <ManagementSettings
        data={managementFixtures()}
        mode="direct"
        actions={writes}
        secrets={{}}
      />
    </GitPushesProvider>,
  );
  set("Management release name", "canary");
  set("Identity version", "8.10.7");
  set("Hub version", "8.10.9");
  set("Hub REST API image", "mirror.example.com/hub:8.10.9");
  const variables = within(
    screen.getByRole("group", { name: "Variables of Hub REST API" }),
  );
  fireEvent.click(variables.getByText("Add a variable"));
  fireEvent.change(variables.getByLabelText("Name"), {
    target: { value: "JAVA_TOOL_OPTIONS" },
  });
  fireEvent.change(variables.getByLabelText("Value"), {
    target: { value: "-Duser.timezone=UTC" },
  });
  set("extraEnvFrom of Hub WebSockets", "- configMapRef:\n    name: hub-env");
  expect(screen.queryByLabelText("extraEnvFrom of Keycloak")).toBeNull();
  click("Review");
  await confirm("Create");
  await waitFor(() => expect(writes.applyChange).toHaveBeenCalledTimes(1));
  expect(writes.applyChange.mock.calls[0][0]).toMatchObject({
    create: ["CamundaManagementRelease//canary"],
    apply: [
      {
        kind: "CamundaManagementRelease",
        metadata: { name: "canary" },
        spec: {
          identity: { version: "8.10.7" },
          images: { hubRestapi: "mirror.example.com/hub:8.10.9" },
          hub: {
            version: "8.10.9",
            restapi: {
              extraEnv: [
                { name: "JAVA_TOOL_OPTIONS", value: "-Duser.timezone=UTC" },
              ],
            },
            websockets: {
              extraEnvFrom: [{ configMapRef: { name: "hub-env" } }],
            },
          },
        },
      },
    ],
  });
});
it("warns before saving in place and keeps deletes off when the release is used", async () => {
  const data = managementFixtures();
  data.planes[0].spec.identity.version = "8.10.10";
  const writes = actions();
  render(
    <GitPushesProvider>
      <ManagementSettings
        data={data}
        name="stable"
        mode="direct"
        actions={writes}
        secrets={{}}
      />
    </GitPushesProvider>,
  );
  expect(
    screen.queryByRole("button", { name: "Review the delete" }),
  ).toBeNull();
  set("PostgreSQL major", "18");
  click("Review");
  expect(screen.getAllByText(/prod\/east.*inline/).length).toBeGreaterThan(0);
  expect(
    screen.getAllByText(/prod\/east-db.*PostgreSQL 17/).length,
  ).toBeGreaterThan(0);
  await confirm("Save");
  await waitFor(() => expect(writes.applyChange).toHaveBeenCalledTimes(1));
  expect(writes.applyChange.mock.calls[0][0].preconditions).toEqual({
    "CamundaManagementRelease//stable": "1",
  });
});
it("selects only eligible claims in the source filter and reports partial direct writes", async () => {
  const data = managementFixtures(["east", "west", "central"]);
  data.planes[2].status!.versions!.identity = "8.10.10";
  data.claims[0].metadata.annotations = { history: "x".repeat(8192) };
  const writes = actions({
    ok: false,
    errors: [
      {
        code: "Stale",
        message: "Claim changed",
        ref: {
          apiVersion: "fleet.camunda.io/v1alpha1",
          kind: "CamundaManagementClusterClaim",
          namespace: "prod",
          name: "west",
        },
      },
    ],
  });
  const view = () => (
    <GitPushesProvider>
      <ManagementRollout
        data={data}
        release={data.releases[1]}
        mode="direct"
        actions={writes}
      />
    </GitPushesProvider>
  );
  const { rerender } = render(view());
  set("Current release", "stable");
  click("Select all eligible");
  expect(
    screen.getByRole("checkbox", { name: "Select prod/central" }),
  ).toHaveProperty("disabled", true);
  click("Move selected (2)");
  await confirm("Move claims");
  await waitFor(() => expect(writes.applyMove).toHaveBeenCalledTimes(1));
  expect(
    writes.applyMove.mock.calls[0][0].apply.map((o) => o.metadata.name),
  ).toEqual(["east", "west"]);
  for (const action of [writes.previewMove, writes.applyMove]) {
    expect(action.mock.calls[0][0].apply[0]).toEqual({
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "CamundaManagementClusterClaim",
      metadata: { namespace: "prod", name: "east" },
      spec: { releaseRef: "next" },
    });
  }
  data.claims[0].spec.releaseRef = "next";
  rerender(view());
  expect(screen.getByText(/prod\/east.*moved/i)).toBeTruthy();
  expect(screen.getByText(/prod\/west.*remaining/i)).toBeTruthy();
  data.stale = ["CamundaManagementClusterClaim"];
  rerender(view());
  expect(screen.getByText(/prod\/west.*unknown/i)).toBeTruthy();
});

it("blocks a process pin without a version and an Identity variable reserved for the plane", async () => {
  const data = managementFixtures();
  data.releases[1].spec.images = {
    console: "mirror.example.com/console:8.9.4",
  };
  render(
    <GitPushesProvider>
      <ManagementSettings
        data={data}
        name="next"
        mode="direct"
        actions={actions()}
        secrets={{}}
      />
    </GitPushesProvider>,
  );
  set("Identity version", "8.10.11");
  expect(screen.getByRole("button", { name: "Review" })).toHaveProperty(
    "disabled",
    true,
  );
  set("Console image", "");
  const variables = within(
    screen.getByRole("group", { name: "Variables of Identity" }),
  );
  fireEvent.click(variables.getByText("Add a variable"));
  fireEvent.change(variables.getByLabelText("Name"), {
    target: { value: "KEYCLOAK_URL" },
  });
  expect(screen.getByRole("button", { name: "Review" })).toHaveProperty(
    "disabled",
    true,
  );
  fireEvent.change(variables.getByLabelText("Name"), {
    target: { value: "EXTRA" },
  });
  await waitFor(() =>
    expect(screen.getByRole("button", { name: "Review" })).toHaveProperty(
      "disabled",
      false,
    ),
  );
});
