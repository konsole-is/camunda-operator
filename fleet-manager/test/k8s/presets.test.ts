import { randomUUID } from "node:crypto";
import { KubeConfig, KubernetesObjectApi } from "@kubernetes/client-node";
import { beforeAll, describe, expect, inject, it } from "vitest";
import {
  presetDraftOf,
  presetUpdateChange,
} from "@/components/setup/presets/draft";
import type { PresetObject } from "@/components/setup/presets/kinds";
import { withTakeOver } from "@/lib/write/ownership";
import type { KubeObject } from "@/lib/write/types";
import { directWriter, readObject } from "@/lib/write/writer";

const kc = new KubeConfig();
kc.loadFromFile(inject("kubeconfig"));
const api = KubernetesObjectApi.makeApiClient(kc);
const writer = directWriter(kc);

// The dry run of the review is the check of a preset body against the CRD.
describe.each([
  {
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaClusterPreset",
    spec: { cluster: { zeebe: { replicas: 3, storageSize: "64Gi" } } },
    typo: {
      zeebe: { replicas: 3, storageSize: "64Gi", storgeClassName: "fast" },
    },
    typoField: "storgeClassName",
  },
])("an update of a $kind", ({ apiVersion, kind, spec, typo, typoField }) => {
  const name = `typo-${randomUUID().slice(0, 8)}`;
  const ref = { apiVersion, kind, name };
  let live: PresetObject;

  beforeAll(async () => {
    await api.create({
      apiVersion,
      kind,
      metadata: { name },
      spec,
    } as KubeObject);
    live = (await readObject(kc, ref)) as unknown as PresetObject;
  });

  it("refuses a misspelled field in the preview and never writes it", async () => {
    const change = presetUpdateChange(live, {
      ...presetDraftOf(live),
      body: typo,
    });

    const preview = await writer.preview(change);
    expect(preview.errors).not.toEqual([]);
    expect(
      preview.errors.map((e) => `${e.path ?? ""} ${e.message}`).join("\n"),
    ).toMatch(typoField);

    const result = await writer.apply(change);
    expect(result.ok).toBe(false);
    const after = await readObject(kc, ref);
    expect(after?.spec).toEqual(spec);
    expect(after?.metadata.resourceVersion).toBe(live.metadata.resourceVersion);
  });

  // The test created the preset under another field manager, so the save
  // takes the storage size over, as the review does after the choice.
  it("writes a body that the CRD knows", async () => {
    const change = presetUpdateChange(live, {
      ...presetDraftOf(live),
      body: { zeebe: { ...spec.cluster.zeebe, storageSize: "80Gi" } },
    });
    const preview = await writer.preview(change);
    expect(
      (preview.ownership ?? []).flatMap((o) => o.changed.map((f) => f.path)),
    ).toEqual(["spec.cluster.zeebe.storageSize"]);
    const taken = withTakeOver(change, preview.ownership ?? []);
    expect((await writer.preview(taken)).errors).toEqual([]);
    expect((await writer.apply(taken)).ok).toBe(true);
    const after = await readObject(kc, ref);
    expect(
      (after?.spec as { cluster: { zeebe: { storageSize: string } } }).cluster
        .zeebe.storageSize,
    ).toBe("80Gi");
  });
});
