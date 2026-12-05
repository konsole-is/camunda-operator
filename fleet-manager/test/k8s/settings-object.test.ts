import path from "node:path";
import type { KubeConfig } from "@kubernetes/client-node";
import { afterAll, beforeAll, describe, expect, it, vi } from "vitest";
import { CLASS_SETTINGS_READ_LABEL } from "@/lib/databaseservers/settings-object";
import { readSettingsObject } from "@/lib/k8s/settings-object";
import { type Envtest, startEnvtest } from "../envtest/envtest";
import { kubeRequest } from "../scenarios/kube";
import { bindChartRBAC } from "../scenarios/rbac";

// CHART_USER holds the rules of the chart and no ClusterRole of a plugin.
// PLUGIN_USER also holds the ClusterRole of a plugin. envtest runs no
// aggregation controller, so that role is bound to PLUGIN_USER directly.
const CHART_USER = "class-settings-chart-only";
const PLUGIN_USER = "class-settings-reader";
const PLUGIN_ROLE = "managed-postgres-settings-reader";
const NAMESPACE = "class-settings";
const RBAC = "/apis/rbac.authorization.k8s.io/v1";

const ref = {
  group: "example.com",
  kind: "ManagedPostgresSettings",
  name: "production",
};

// This file needs users of its own and the CRDs of a plugin, so it starts
// an envtest of its own.
let envtest: Envtest;
const user = (name: string): KubeConfig => envtest.users[name].kubeConfig;

beforeAll(async () => {
  envtest = await startEnvtest({
    users: [{ name: CHART_USER }, { name: PLUGIN_USER }],
    crdDirs: [path.resolve("test/fixtures/class-settings")],
  });
  const admin = envtest.kubeConfig;
  await kubeRequest(admin, "POST", "/api/v1/namespaces", {
    apiVersion: "v1",
    kind: "Namespace",
    metadata: { name: NAMESPACE },
  });
  await bindChartRBAC(admin, CHART_USER, NAMESPACE);
  await bindChartRBAC(admin, PLUGIN_USER, NAMESPACE);
  await bindPluginRole(admin, PLUGIN_USER);
  await kubeRequest(
    admin,
    "POST",
    "/apis/example.com/v1/managedpostgressettings",
    {
      apiVersion: "example.com/v1",
      kind: "ManagedPostgresSettings",
      metadata: { name: ref.name },
      spec: { instanceClass: "db.t4g.medium" },
    },
  );
  // RBAC reaches the authorizer a moment after the write.
  await vi.waitFor(
    async () => {
      const read = await readSettingsObject(ref, user(PLUGIN_USER));
      if (read.state !== "read") throw new Error(`The read is ${read.state}`);
    },
    { timeout: 10_000, interval: 200 },
  );
}, 120_000);

afterAll(async () => {
  await envtest?.stop();
});

// bindPluginRole gives the user called name a ClusterRole with the label of
// the chart and get on the settings kind, as a plugin chart adds it.
async function bindPluginRole(admin: KubeConfig, name: string): Promise<void> {
  await kubeRequest(admin, "POST", `${RBAC}/clusterroles`, {
    apiVersion: "rbac.authorization.k8s.io/v1",
    kind: "ClusterRole",
    metadata: {
      name: PLUGIN_ROLE,
      labels: { [CLASS_SETTINGS_READ_LABEL]: "true" },
    },
    rules: [
      {
        apiGroups: ["example.com"],
        resources: ["managedpostgressettings"],
        verbs: ["get"],
      },
    ],
  });
  await kubeRequest(admin, "POST", `${RBAC}/clusterrolebindings`, {
    apiVersion: "rbac.authorization.k8s.io/v1",
    kind: "ClusterRoleBinding",
    metadata: { name: PLUGIN_ROLE },
    roleRef: {
      apiGroup: "rbac.authorization.k8s.io",
      kind: "ClusterRole",
      name: PLUGIN_ROLE,
    },
    subjects: [{ apiGroup: "rbac.authorization.k8s.io", kind: "User", name }],
  });
}

describe("readSettingsObject against envtest", () => {
  it("says that the fleet manager has no right without a ClusterRole of the plugin", async () => {
    expect(await readSettingsObject(ref, user(CHART_USER))).toEqual({
      ref,
      state: "forbidden",
    });
  });

  it("reads the object with a ClusterRole that has the label and get on the kind", async () => {
    const read = await readSettingsObject(ref, user(PLUGIN_USER));

    expect(read.state).toBe("read");
    if (read.state !== "read") return;
    expect(read.yaml).toContain("instanceClass: db.t4g.medium");
    expect(read.yaml).not.toContain("managedFields");
  });

  it("says that a group that the API server does not serve is not installed", async () => {
    expect(
      await readSettingsObject(
        { ...ref, group: "other.example.com" },
        user(PLUGIN_USER),
      ),
    ).toMatchObject({ state: "not-installed" });
  });

  it("says that an object that does not exist is missing", async () => {
    expect(
      await readSettingsObject({ ...ref, name: "staging" }, user(PLUGIN_USER)),
    ).toMatchObject({ state: "missing" });
  });

  it("does not read an object of a namespaced kind", async () => {
    expect(
      await readSettingsObject(
        { ...ref, kind: "TeamSettings" },
        user(PLUGIN_USER),
      ),
    ).toMatchObject({ state: "namespaced" });
  });

  it("refuses a Secret, also for the admin, whose read would succeed", async () => {
    const admin = envtest.kubeConfig;
    const value = "s3cret-value";
    await kubeRequest(
      admin,
      "POST",
      `/api/v1/namespaces/${NAMESPACE}/secrets`,
      {
        apiVersion: "v1",
        kind: "Secret",
        metadata: { name: "postgres-admin" },
        stringData: { password: value },
      },
    );

    const read = await readSettingsObject(
      { group: "", kind: "Secret", name: "postgres-admin" },
      admin,
    );

    expect(read.state).toBe("refused");
    expect(JSON.stringify(read)).not.toContain(value);
    expect(JSON.stringify(read)).not.toContain(
      Buffer.from(value).toString("base64"),
    );
  });
});
