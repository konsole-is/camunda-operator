import { beforeEach, describe, expect, it, vi } from "vitest";
import { loadCreateCluster } from "./load";

const k8s = vi.hoisted(() => ({
  lists: [] as { kind: string; opts: unknown }[],
  failing: "",
}));
vi.mock("@/lib/k8s/read", () => ({
  list: async (kind: string, opts: unknown) => {
    k8s.lists.push({ kind, opts });
    if (kind === k8s.failing) throw new Error(`${kind} is forbidden`);
    return [{ kind, metadata: { name: "x" } }];
  },
}));

beforeEach(() => {
  k8s.lists = [];
  k8s.failing = "";
});

const listOf = (kind: string) => k8s.lists.find((l) => l.kind === kind)?.opts;

describe("loadCreateCluster", () => {
  it("lists the access requests of every namespace by their section", async () => {
    await loadCreateCluster();
    expect(listOf("PluginRequest")).toEqual({
      labelSelector: "plugins.camunda.io/section=access",
    });
  });

  it("lists the other kinds in every namespace", async () => {
    await loadCreateCluster();
    for (const kind of [
      "Environment",
      "Namespace",
      "CamundaClusterClaim",
      "CamundaCluster",
      "CamundaClusterPreset",
      "PluginSection",
      "PluginRegistration",
      "ElasticsearchClusterPreset",
      "SearchServerClass",
      "DatabaseServerClass",
      "SearchConfig",
      "DatabaseConfig",
      "ObjectStorageConfig",
      "CamundaRelease",
      "CamundaPlatformConfig",
      "ManagementAuthConfig",
    ]) {
      expect(listOf(kind)).toEqual({});
    }
  });

  it("gives no objects of a kind whose list fails", async () => {
    k8s.failing = "CamundaCluster";
    const data = await loadCreateCluster();
    expect(data.clusters).toEqual([]);
    expect(data.claims).toHaveLength(1);
  });

  it("gives no SearchServerClass objects and a read error when their list fails", async () => {
    k8s.failing = "SearchServerClass";
    const data = await loadCreateCluster();
    expect(data.searchServerClasses).toEqual([]);
    expect(data.readErrors).toEqual([
      { kind: "SearchServerClass", message: "SearchServerClass is forbidden" },
    ]);
  });

  it("gives no read errors when every list reads", async () => {
    const data = await loadCreateCluster();
    expect(data.readErrors).toEqual([]);
  });

  it("gives the read error of each list", async () => {
    for (const kind of [
      "Environment",
      "Namespace",
      "CamundaClusterClaim",
      "CamundaCluster",
      "CamundaClusterPreset",
      "PluginSection",
      "PluginRegistration",
      "PluginRequest",
      "ElasticsearchClusterPreset",
      "SearchServerClass",
      "DatabaseServerClass",
      "SearchConfig",
      "DatabaseConfig",
      "ObjectStorageConfig",
      "CamundaRelease",
      "CamundaPlatformConfig",
      "ManagementAuthConfig",
    ]) {
      k8s.failing = kind;
      const data = await loadCreateCluster();
      expect(data.readErrors).toEqual([
        { kind, message: `${kind} is forbidden` },
      ]);
    }
  });

  it("gives the presets and storage configs that step 2 lists", async () => {
    const data = await loadCreateCluster();
    expect([
      data.elasticsearchPresets,
      data.searchServerClasses,
      data.databaseServerClasses,
      data.searchConfigs,
      data.databaseConfigs,
      data.objectStorageConfigs,
    ]).toEqual(
      [
        "ElasticsearchClusterPreset",
        "SearchServerClass",
        "DatabaseServerClass",
        "SearchConfig",
        "DatabaseConfig",
        "ObjectStorageConfig",
      ].map((kind) => [{ kind, metadata: { name: "x" } }]),
    );
  });

  it("gives the releases, platform configs, and ManagementAuthConfigs that steps 3 and 4 list", async () => {
    const data = await loadCreateCluster();
    expect([
      data.releases,
      data.platformConfigs,
      data.managementAuthConfigs,
    ]).toEqual(
      ["CamundaRelease", "CamundaPlatformConfig", "ManagementAuthConfig"].map(
        (kind) => [{ kind, metadata: { name: "x" } }],
      ),
    );
  });
});
