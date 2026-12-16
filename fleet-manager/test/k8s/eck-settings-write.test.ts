import { randomUUID } from "node:crypto";
import { KubeConfig, KubernetesObjectApi } from "@kubernetes/client-node";
import { beforeAll, describe, expect, inject, it } from "vitest";
import { applySettingsChange } from "@/app/setup/search-class-settings/actions";
import {
  eckDraftOf,
  type ECKSettingsDraft,
  eckUpdateChange,
} from "@/components/setup/search-classes/eck-settings-draft";
import type { ECKSettings } from "@/generated/crds/ecksettings";
import { requestJSON } from "@/lib/k8s/client";
import {
  APP_FIELD_MANAGER,
  fieldManagers,
  type ManagedObject,
} from "@/lib/merge";

// Each case creates settings as the operator creates its settings default,
// then saves an edit of the ECKSettings editor through the server action of
// its page, as a review does.

// The data layer reads KUBECONFIG through kubeConfig, on its first call.
process.env.KUBECONFIG = inject("kubeconfig");

const kc = new KubeConfig();
kc.loadFromFile(inject("kubeconfig"));
const api = KubernetesObjectApi.makeApiClient(kc);
const namespace = `eck-settings-${randomUUID().slice(0, 8)}`;
const path = "/apis/providers.camunda.io/v1/ecksettings";
// The operator creates the settings with a plain create and no field
// manager of its own, so the API server names the manager after the binary.
const OPERATOR_CREATE = "manager";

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

// shipped creates ECKSettings with an empty spec, as the operator creates
// its settings default, and returns them as the API server keeps them.
async function shipped(): Promise<ECKSettings> {
  return requestJSON<ECKSettings>(kc, {
    method: "POST",
    path: `${path}?fieldManager=${OPERATOR_CREATE}`,
    body: {
      apiVersion: "providers.camunda.io/v1",
      kind: "ECKSettings",
      metadata: { name: `default-${randomUUID().slice(0, 8)}` },
      spec: {},
    },
  });
}

const read = (name: string) =>
  requestJSON<ECKSettings>(kc, { method: "GET", path: `${path}/${name}` });

const edit = (live: ECKSettings, change: (draft: ECKSettingsDraft) => void) => {
  const draft = eckDraftOf(live);
  change(draft);
  return eckUpdateChange(live, draft);
};

describe("a save of the ECKSettings editor against the API server", () => {
  it("saves a keystore Secret and a retention policy without a take-over, under the field manager of the app", async () => {
    const live = await shipped();
    const change = edit(live, (draft) => {
      draft.secureSettings = [
        {
          secretName: "s3",
          entries: [
            { key: "access-key", path: "s3.client.default.access_key" },
          ],
        },
      ];
      draft.whenDeleted = "Retain";
    });

    expect(await applySettingsChange(change)).toEqual({
      ok: true,
      mode: "direct",
    });
    const after = await read(live.metadata.name!);
    expect(after.spec.secureSettings).toEqual([
      {
        secretName: "s3",
        entries: [{ key: "access-key", path: "s3.client.default.access_key" }],
      },
    ]);
    expect(after.spec.persistentVolumeClaimRetentionPolicy).toEqual({
      whenDeleted: "Retain",
    });
    const managers = fieldManagers(after as unknown as ManagedObject);
    expect(
      managers["spec.persistentVolumeClaimRetentionPolicy.whenDeleted"],
    ).toBe(APP_FIELD_MANAGER);
  });

  it("a save after another writer changed the settings fails with Stale and writes nothing", async () => {
    const live = await shipped();
    const change = edit(live, (draft) => {
      draft.exporterImage = "exporter:mine";
    });
    const moved = await requestJSON<ECKSettings>(kc, {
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

  it("refuses a change of CloudNativePGSettings", async () => {
    const name = `other-${randomUUID().slice(0, 8)}`;
    const result = await applySettingsChange({
      intent: "Change other settings",
      apply: [
        {
          apiVersion: "providers.camunda.io/v1",
          kind: "CloudNativePGSettings",
          metadata: { name, resourceVersion: "1" },
          spec: {},
        },
      ],
      preconditions: { [`CloudNativePGSettings//${name}`]: "1" },
    });
    expect(result).toMatchObject({ ok: false, errors: [{ code: "Invalid" }] });
  });
});
