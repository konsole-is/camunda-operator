import type { ElasticsearchClusterSpec } from "@/generated/crds/elasticsearchcluster";
import type { ElasticsearchClusterPresetSpec } from "@/generated/crds/elasticsearchclusterpreset";
import { asObject, mergeLayers, type Merged, type RulesOf } from "./engine";

/** elasticsearchRules is the rule of each field of ElasticsearchCluster, by MergeSpec of pkg/components/elasticsearchcluster. */
export const elasticsearchRules = {
  presetRef: { instance: "value" },
  releaseRef: { instance: "value" },
  version: "value",
  replicas: "pointer",
  resources: "block",
  storageSize: "pointer",
  storageClassName: "pointer",
  serviceAccount: "block",
  extraEnv: "collection",
  extraEnvFrom: "collection",
  podLabels: "collection",
  podAnnotations: "collection",
  scheduling: "block",
  snapshotStorageRef: "value",
  secureSettings: "collection",
  searchConfig: { instance: "value" },
  monitoring: "block",
  persistentVolumeClaimRetentionPolicy: "block",
  suspend: { instance: "value" },
} as const satisfies RulesOf<ElasticsearchClusterSpec>;

/**
 * mergeElasticsearch merges the overrides of an ElasticsearchCluster over
 * spec.cluster of its preset, by the rules of MergeSpec in
 * pkg/components/elasticsearchcluster. It takes no release, so the version
 * comes from the overrides only and no source is release. A preset of
 * undefined is empty.
 */
export function mergeElasticsearch(
  preset: ElasticsearchClusterPresetSpec | undefined,
  overrides: ElasticsearchClusterSpec,
): Merged<ElasticsearchClusterSpec> {
  const { value, source } = mergeLayers(
    elasticsearchRules,
    [
      ["preset", asObject(preset?.cluster)],
      ["overrides", asObject(overrides)],
    ],
    "spec",
  );
  return { spec: value as ElasticsearchClusterSpec, source };
}
