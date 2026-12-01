import type { KindName } from "@/lib/k8s/kinds";

/** PRESET_SOURCE_KINDS is the kind of each list that the preset pages read. */
export const PRESET_SOURCE_KINDS = {
  clusterPresets: "CamundaClusterPreset",
  elasticsearchPresets: "ElasticsearchClusterPreset",
  environments: "Environment",
  namespaces: "Namespace",
  clusters: "CamundaCluster",
  elasticsearchClusters: "ElasticsearchCluster",
  clusterClaims: "CamundaClusterClaim",
  planeClaims: "CamundaManagementClusterClaim",
  requests: "PluginRequest",
  sections: "PluginSection",
  registrations: "PluginRegistration",
  releases: "CamundaRelease",
  platformConfigs: "CamundaPlatformConfig",
} as const satisfies Record<string, KindName>;
