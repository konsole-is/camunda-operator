import { randomUUID } from "node:crypto";
import {
  KubeConfig,
  KubernetesObjectApi,
  type V1Secret,
} from "@kubernetes/client-node";
import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import { defaultCache } from "@/lib/k8s/cache";
import { listSecretRefs } from "@/lib/secrets";

// The data layer reads KUBECONFIG through kubeConfig, on its first call.
process.env.KUBECONFIG = inject("kubeconfig");

const kc = new KubeConfig();
kc.loadFromFile(inject("kubeconfig"));
const api = KubernetesObjectApi.makeApiClient(kc);
const namespace = `secrets-${randomUUID().slice(0, 8)}`;
const id = randomUUID().slice(0, 8);

const secret = (name: string, values: Record<string, string>): V1Secret => ({
  apiVersion: "v1",
  kind: "Secret",
  metadata: { name, namespace },
  stringData: values,
});

beforeAll(async () => {
  await api.create({
    apiVersion: "v1",
    kind: "Namespace",
    metadata: { name: namespace },
  });
});
afterAll(async () => {
  await defaultCache().stop();
});

describe("listSecretRefs against envtest", () => {
  it("returns key names and no values", async () => {
    await api.create(secret("db", { password: "pw-" + id, user: "u-" + id }));

    await expect
      .poll(() => listSecretRefs(namespace))
      .toContainEqual({ name: "db", keys: ["password", "user"] });
    const text = JSON.stringify(await listSecretRefs(namespace));
    expect(text).not.toContain("pw-" + id);
    expect(text).not.toContain(Buffer.from("pw-" + id).toString("base64"));
  });

  it("is empty for a namespace without Secrets", async () => {
    const empty = `secrets-${randomUUID().slice(0, 8)}`;
    await api.create({
      apiVersion: "v1",
      kind: "Namespace",
      metadata: { name: empty },
    });

    expect(await listSecretRefs(empty)).toEqual([]);
  });
});
