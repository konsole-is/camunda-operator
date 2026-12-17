import { randomUUID } from "node:crypto";
import { KubeConfig, KubernetesObjectApi } from "@kubernetes/client-node";
import { beforeAll, describe, expect, inject, it } from "vitest";
import {
  applySettingsChange,
  previewSettingsChange,
} from "@/app/setup/database-class-settings/actions";
import {
  cloudNativePGDraftOf,
  type CloudNativePGSettingsDraft,
  cloudNativePGUpdateChange,
} from "@/components/setup/database-classes/cloudnativepg-settings-draft";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import { requestJSON } from "@/lib/k8s/client";
import {
  APP_FIELD_MANAGER,
  fieldManagers,
  type ManagedObject,
} from "@/lib/merge";
import { offered, withTakeOver } from "@/lib/write/ownership";
import type { Change, Preview } from "@/lib/write/types";

// Each case creates settings as the operator creates its settings default,
// then saves an edit of the editor through the server actions of its page,
// as a review does.

// The data layer reads KUBECONFIG through kubeConfig, on its first call.
process.env.KUBECONFIG = inject("kubeconfig");

const kc = new KubeConfig();
kc.loadFromFile(inject("kubeconfig"));
const api = KubernetesObjectApi.makeApiClient(kc);
const namespace = `settings-take-over-${randomUUID().slice(0, 8)}`;
const path = "/apis/providers.camunda.io/v1/cloudnativepgsettings";
// The operator creates the settings with a plain create and no field
// manager of its own, so the API server names the manager after the binary.
const OPERATOR_CREATE = "manager";
const SCHEDULE = "spec.archive.baseBackupSchedule";

beforeAll(async () => {
  await api.create({
    apiVersion: "v1",
    kind: "Namespace",
    metadata: { name: namespace },
  });
  // The settings of the app live in this namespace. It has none, so the
  // writer is direct.
  process.env.FLEET_NAMESPACE = namespace;
  delete process.env.FLEET_SETTINGS_GIT_REPOSITORY;
});

// shipped creates settings with an empty spec, as the operator creates its
// settings default, and returns them as the API server keeps them. With
// spec and manager, another tool creates settings with spec.
async function shipped(
  spec: CloudNativePGSettings["spec"] = {},
  manager = OPERATOR_CREATE,
): Promise<CloudNativePGSettings> {
  const name = `default-${randomUUID().slice(0, 8)}`;
  return requestJSON<CloudNativePGSettings>(kc, {
    method: "POST",
    path: `${path}?fieldManager=${manager}`,
    body: {
      apiVersion: "providers.camunda.io/v1",
      kind: "CloudNativePGSettings",
      metadata: { name },
      spec,
    },
  });
}

const read = (name: string) =>
  requestJSON<CloudNativePGSettings>(kc, {
    method: "GET",
    path: `${path}/${name}`,
  });

const edit = (
  live: CloudNativePGSettings,
  change: (draft: CloudNativePGSettingsDraft) => void,
) => {
  const draft = cloudNativePGDraftOf(live);
  change(draft);
  return cloudNativePGUpdateChange(live, draft);
};

describe("a save of the CloudNativePG settings editor against the API server", () => {
  it("the first change of the defaulted schedule of the shipped settings asks for the take-over and saves with it", async () => {
    const live = await shipped();
    expect(live.spec.archive?.baseBackupSchedule).toBe("0 0 2 * * *");
    const change = edit(live, (draft) => {
      draft.baseBackupSchedule = "0 0 3 * * *";
    });

    const preview = await previewSettingsChange(change);
    const fields = (preview.ownership ?? []).flatMap((o) => o.changed);
    expect(fields).toEqual([
      expect.objectContaining({
        path: SCHEDULE,
        managers: [
          expect.objectContaining({ name: OPERATOR_CREATE, kind: "other" }),
        ],
      }),
    ]);
    expect(offered(fields[0])).toBe(true);
    expect(preview.errors).toEqual([
      expect.objectContaining({ code: "Conflict", path: SCHEDULE }),
    ]);

    expect(await applySettingsChange(change)).toMatchObject({
      ok: false,
      errors: [{ code: "Conflict" }],
    });
    expect((await read(live.metadata.name!)).metadata.resourceVersion).toBe(
      live.metadata.resourceVersion,
    );

    const chosen = withTakeOver(change, preview.ownership ?? []);
    expect((await previewSettingsChange(chosen)).errors).toEqual([]);
    expect(await applySettingsChange(chosen)).toEqual({
      ok: true,
      mode: "direct",
    });
    const after = await read(live.metadata.name!);
    expect(after.spec.archive?.baseBackupSchedule).toBe("0 0 3 * * *");
    expect(fieldManagers(after as unknown as ManagedObject)[SCHEDULE]).toBe(
      APP_FIELD_MANAGER,
    );
  });

  it("a change of the parameters alone saves without a take-over", async () => {
    const live = await shipped();
    const change = edit(live, (draft) => {
      draft.parameters = [{ name: "work_mem", value: "16MB" }];
    });

    const preview = await previewSettingsChange(change);
    expect(preview.errors).toEqual([]);
    expect(await applySettingsChange(change)).toEqual({
      ok: true,
      mode: "direct",
    });
    const after = await read(live.metadata.name!);
    expect(after.spec.parameters).toEqual({ work_mem: "16MB" });
    expect(after.spec.archive?.baseBackupSchedule).toBe("0 0 2 * * *");
  });

  it("a save after another writer changed the settings fails with Stale and writes nothing", async () => {
    const live = await shipped();
    const change = edit(live, (draft) => {
      draft.parameters = [{ name: "work_mem", value: "16MB" }];
    });
    const moved = await requestJSON<CloudNativePGSettings>(kc, {
      method: "PATCH",
      path: `${path}/${live.metadata.name}?fieldManager=kubectl-edit`,
      body: { spec: { storageClassName: "fast" } },
      contentType: "application/merge-patch+json",
    });

    expect(await applySettingsChange(change)).toMatchObject({
      ok: false,
      errors: [{ code: "Stale" }],
    });
    expect((await read(live.metadata.name!)).metadata.resourceVersion).toBe(
      moved.metadata.resourceVersion,
    );
  });

  it("refuses a create and a delete of settings", async () => {
    const live = await shipped();
    const name = `other-${randomUUID().slice(0, 8)}`;
    const create = await applySettingsChange({
      intent: "Create settings",
      apply: [
        {
          apiVersion: "providers.camunda.io/v1",
          kind: "CloudNativePGSettings",
          metadata: { name },
          spec: {},
        },
      ],
      create: [`CloudNativePGSettings//${name}`],
    });
    expect(create).toMatchObject({ ok: false, errors: [{ code: "Invalid" }] });

    const remove = await applySettingsChange({
      intent: "Delete settings",
      apply: [],
      delete: [
        {
          apiVersion: "providers.camunda.io/v1",
          kind: "CloudNativePGSettings",
          name: live.metadata.name!,
        },
      ],
      preconditions: {
        [`CloudNativePGSettings//${live.metadata.name}`]:
          live.metadata.resourceVersion!,
      },
    });
    expect(remove).toMatchObject({ ok: false, errors: [{ code: "Invalid" }] });
    expect((await read(live.metadata.name!)).metadata.uid).toBe(
      live.metadata.uid,
    );
  });
});

// Settings that kubectl wrote with empty values. A removal that the user
// chose is offered as a take-over and saves with it. An empty value that the
// user did not touch stays and is not offered.
describe("a removal of an empty value that another tool set", () => {
  const KUBECTL = "kubectl-create";
  const clearedPaths = (preview: Preview) =>
    (preview.ownership ?? []).flatMap((o) => o.cleared.map((f) => f.path));

  // save previews the change, takes over what it offers, and applies it.
  const save = async (change: Change) => {
    const preview = await previewSettingsChange(change);
    const chosen = withTakeOver(change, preview.ownership ?? []);
    expect((await previewSettingsChange(chosen)).errors).toEqual([]);
    expect(await applySettingsChange(chosen)).toEqual({
      ok: true,
      mode: "direct",
    });
    return preview;
  };

  it.each([
    [
      "the empty StorageClass, back to the default",
      { storageClassName: "" },
      (draft: CloudNativePGSettingsDraft) => {
        draft.storageClassMode = "default";
      },
      "spec.storageClassName",
    ],
    [
      "a parameter with an empty value",
      { parameters: { search_path: "", work_mem: "16MB" } },
      (draft: CloudNativePGSettingsDraft) => {
        draft.parameters = draft.parameters.filter(
          (p) => p.name !== "search_path",
        );
      },
      "spec.parameters.search_path",
    ],
    [
      "a pod label with an empty value",
      { podLabels: { tier: "", team: "data" } },
      (draft: CloudNativePGSettingsDraft) => {
        draft.podLabels = { team: "data" };
      },
      "spec.podLabels.tier",
    ],
    [
      "a PodMonitor annotation with an empty value",
      { monitoring: { podMonitor: { annotations: { note: "" } } } },
      (draft: CloudNativePGSettingsDraft) => {
        draft.podMonitorAnnotations = undefined;
      },
      "spec.monitoring.podMonitor.annotations",
    ],
  ] as const)(
    "offers %s and removes it with the choice",
    async (_case, spec, change, field) => {
      const live = await shipped(spec, KUBECTL);

      const preview = await save(edit(live, change));

      // The review names the topmost field that the save leaves out.
      expect(
        clearedPaths(preview).some(
          (path) => field === path || field.startsWith(`${path}.`),
        ),
      ).toBe(true);
      const after = (await read(live.metadata.name!)) as unknown as {
        spec: Record<string, unknown>;
      };
      const steps = field.split(".").slice(1);
      const parent = steps
        .slice(0, -1)
        .reduce<unknown>(
          (at, step) => (at as Record<string, unknown> | undefined)?.[step],
          after.spec,
        ) as Record<string, unknown> | undefined;
      expect(parent ?? {}).not.toHaveProperty(steps[steps.length - 1]);
    },
  );

  it("keeps the empty values of the fields that the user did not change, and offers none of them", async () => {
    const empty = {
      storageClassName: "",
      podLabels: {},
      scheduling: { tolerations: [] },
      monitoring: { podMonitor: { labels: {}, interval: "" } },
      parameters: { search_path: "" },
    };
    const live = await shipped(empty, KUBECTL);

    const preview = await save(
      edit(live, (draft) => {
        draft.baseBackupSchedule = "0 0 3 * * *";
        draft.podMonitorEnabled = true;
        draft.parameters = [
          ...draft.parameters,
          { name: "work_mem", value: "16MB" },
        ];
      }),
    );

    expect(clearedPaths(preview)).toEqual([]);
    const after = await read(live.metadata.name!);
    expect(after.spec).toMatchObject({
      storageClassName: "",
      podLabels: {},
      scheduling: { tolerations: [] },
      monitoring: { podMonitor: { enabled: true, labels: {}, interval: "" } },
      parameters: { search_path: "", work_mem: "16MB" },
    });
  });
});
