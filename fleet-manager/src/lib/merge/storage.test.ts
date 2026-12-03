import { describe, expect, it } from "vitest";
import type { ElasticsearchClusterSpec } from "@/generated/crds/elasticsearchcluster";
import type { ElasticsearchClusterPresetSpec } from "@/generated/crds/elasticsearchclusterpreset";
import { mergeElasticsearch } from "./storage";

function deepFreeze<T>(value: T): T {
  if (typeof value === "object" && value !== null) {
    Object.values(value).forEach(deepFreeze);
    Object.freeze(value);
  }
  return value;
}

const esPreset: ElasticsearchClusterPresetSpec = {
  cluster: {
    replicas: 3,
    snapshotStorageRef: "preset-snapshots",
    resources: { requests: { cpu: "1", memory: "2Gi" } },
    extraEnv: [{ name: "A", value: "preset" }],
    podLabels: { "app.kubernetes.io/part-of": "camunda" },
  },
};

describe("mergeElasticsearch", () => {
  it("replaces a block as a whole, with one source for the block", () => {
    const { spec, source } = mergeElasticsearch(esPreset, {
      resources: { limits: { memory: "4Gi" } },
    });

    expect(spec.resources).toEqual({ limits: { memory: "4Gi" } });
    expect(source["spec.resources"]).toBe("overrides");
    expect(
      Object.keys(source).filter((p) => p.startsWith("spec.resources.")),
    ).toEqual([]);
  });

  it("keeps the preset list or map for an empty one, with the preset as source", () => {
    const { spec, source } = mergeElasticsearch(esPreset, {
      extraEnv: [],
      podLabels: {},
    });

    expect(spec.extraEnv).toEqual([{ name: "A", value: "preset" }]);
    expect(spec.podLabels).toEqual({ "app.kubernetes.io/part-of": "camunda" });
    expect(source["spec.extraEnv"]).toBe("preset");
    expect(source["spec.podLabels"]).toBe("preset");
  });

  it("a pointer zero replaces the preset value", () => {
    const { spec, source } = mergeElasticsearch(esPreset, { replicas: 0 });

    expect(spec.replicas).toBe(0);
    expect(source["spec.replicas"]).toBe("overrides");
  });

  it("an empty value field keeps the preset value", () => {
    const { spec, source } = mergeElasticsearch(esPreset, {
      snapshotStorageRef: "",
    });

    expect(spec.snapshotStorageRef).toBe("preset-snapshots");
    expect(source["spec.snapshotStorageRef"]).toBe("preset");
  });

  it("takes the instance-bound fields from the overrides only", () => {
    const preset: ElasticsearchClusterPresetSpec = {
      cluster: { suspend: true, searchConfig: "preset-config" },
    };

    const { spec, source } = mergeElasticsearch(preset, {
      searchConfig: "mine",
    });

    expect(spec).toEqual({ searchConfig: "mine" });
    expect(source).toEqual({ "spec.searchConfig": "overrides" });
  });

  it("without a preset, every value comes from the overrides", () => {
    const { spec, source } = mergeElasticsearch(undefined, {
      version: "9.2.4",
      replicas: 3,
    });

    expect(spec).toEqual({ version: "9.2.4", replicas: 3 });
    expect(source).toEqual({
      "spec.version": "overrides",
      "spec.replicas": "overrides",
    });
  });

  it("does not change its inputs or share memory with them", () => {
    const preset = deepFreeze(structuredClone(esPreset));
    const overrides: ElasticsearchClusterSpec = deepFreeze({
      version: "9.2.4",
    });

    const { spec } = mergeElasticsearch(preset, overrides);

    expect(() => {
      spec.extraEnv![0].value = "changed";
      spec.podLabels!.team = "changed";
    }).not.toThrow();
  });
});
