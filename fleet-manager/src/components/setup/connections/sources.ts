"use client";

import type { DatabaseServerConfig } from "@/generated/crds/databaseserverconfig";
import type { CamundaManagementClusterClaim } from "@/generated/crds/camundamanagementclusterclaim";
import type { ManagementAuthConfig } from "@/generated/crds/managementauthconfig";
import type { ObjectStorageConfig } from "@/generated/crds/objectstorageconfig";
import type { PluginRegistration } from "@/generated/crds/pluginregistration";
import type { PluginRequest } from "@/generated/crds/pluginrequest";
import { useAnswered } from "@/lib/k8s/answered";
import { useWatchesFresh, useWatchesOverdue } from "@/lib/k8s/hooks";
import { useLive } from "@/lib/k8s/live";
import {
  currentReadErrors,
  type ReadError,
  staleKinds,
} from "@/lib/k8s/unread";
import type { ContractUserSources } from "@/lib/usage";
import type { Change, Preview, WriteResult } from "@/lib/write/types";
import { CONNECTION_SOURCE_KINDS } from "./source-kinds";

/** ConnectionActions are the writes of the Connections pages: the server actions on the page, fakes in tests and stories. */
export type ConnectionActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
};

/**
 * ConnectionSources holds every list that the Connections pages read, in all
 * namespaces: the contracts, the objects that use them, and the requests
 * that a plugin label can name.
 */
export type ConnectionSources = ContractUserSources & {
  objectStorageConfigs: ObjectStorageConfig[];
  databaseServerConfigs: DatabaseServerConfig[];
  managementAuthConfigs: ManagementAuthConfig[];
  requests: PluginRequest[];
  planeClaims: CamundaManagementClusterClaim[];
  registrations: PluginRegistration[];
};

/**
 * ConnectionPageData is the first snapshot of a Connections page. readErrors
 * holds the error of each kind that the server could not read.
 */
export type ConnectionPageData = ConnectionSources & {
  readErrors?: ReadError[];
};

/**
 * useConnectionSources follows each list of initial live. errors holds the
 * error of each failed watch, with the kind of CONNECTION_SOURCE_KINDS, and
 * the error of initial.readErrors of each other kind until the watch of that
 * kind answers. The list of a failed watch keeps its last items, which can be
 * out of date. stale and unfresh are as SourceReads says.
 */
export function useConnectionSources(
  initial: ConnectionPageData,
): ConnectionSources & {
  errors: ReadError[];
  stale: string[];
  unfresh: string[];
} {
  const namespaces = useLive("Namespace", initial.namespaces);
  const environments = useLive("Environment", initial.environments);
  const clusters = useLive("CamundaCluster", initial.clusters);
  const clusterClaims = useLive("CamundaClusterClaim", initial.clusterClaims);
  const elasticsearchClusters = useLive(
    "ElasticsearchCluster",
    initial.elasticsearchClusters,
  );
  const elasticsearchPresets = useLive(
    "ElasticsearchClusterPreset",
    initial.elasticsearchPresets,
  );
  const searchServers = useLive("SearchServer", initial.searchServers);
  const databaseServers = useLive("DatabaseServer", initial.databaseServers);
  const databases = useLive("Database", initial.databases);
  const databaseConfigs = useLive("DatabaseConfig", initial.databaseConfigs);
  const searchConfigs = useLive("SearchConfig", initial.searchConfigs);
  const optimizes = useLive("CamundaOptimize", initial.optimizes);
  const planes = useLive("CamundaManagementCluster", initial.planes);
  const elasticsearchBackups = useLive(
    "LogicalBackupElasticsearch",
    initial.elasticsearchBackups,
  );
  const rdbmsBackups = useLive("LogicalBackupRDBMS", initial.rdbmsBackups);
  const databaseBackups = useLive("DatabaseBackup", initial.databaseBackups);
  const databaseRestores = useLive("DatabaseRestore", initial.databaseRestores);
  const pointInTimeRestores = useLive(
    "PointInTimeRestore",
    initial.pointInTimeRestores,
  );
  const objectStorageConfigs = useLive(
    "ObjectStorageConfig",
    initial.objectStorageConfigs,
  );
  const databaseServerConfigs = useLive(
    "DatabaseServerConfig",
    initial.databaseServerConfigs,
  );
  const managementAuthConfigs = useLive(
    "ManagementAuthConfig",
    initial.managementAuthConfigs,
  );
  const requests = useLive("PluginRequest", initial.requests);
  const planeClaims = useLive(
    "CamundaManagementClusterClaim",
    initial.planeClaims,
  );
  const registrations = useLive("PluginRegistration", initial.registrations);
  const sections = useLive("PluginSection", initial.sections);
  const results = {
    namespaces,
    environments,
    clusters,
    clusterClaims,
    elasticsearchClusters,
    elasticsearchPresets,
    searchServers,
    databaseServers,
    databases,
    databaseConfigs,
    searchConfigs,
    optimizes,
    planes,
    elasticsearchBackups,
    rdbmsBackups,
    databaseBackups,
    databaseRestores,
    pointInTimeRestores,
    objectStorageConfigs,
    databaseServerConfigs,
    managementAuthConfigs,
    requests,
    planeClaims,
    registrations,
    sections,
  } satisfies Record<keyof ConnectionSources, { error?: string }>;
  const liveErrors = (
    Object.keys(results) as (keyof ConnectionSources)[]
  ).flatMap((key) => {
    const error = results[key].error;
    return error
      ? [{ kind: CONNECTION_SOURCE_KINDS[key], message: error }]
      : [];
  });
  const kinds = Object.values(CONNECTION_SOURCE_KINDS);
  const answered = useAnswered(kinds);
  const lists = kinds.map((kind) => ({ kind, opts: {} }));
  const fresh = useWatchesFresh(lists);
  const overdue = useWatchesOverdue(lists);
  const errors = currentReadErrors(liveErrors, initial.readErrors, answered);
  return {
    namespaces: namespaces.items,
    environments: environments.items,
    clusters: clusters.items,
    clusterClaims: clusterClaims.items,
    elasticsearchClusters: elasticsearchClusters.items,
    elasticsearchPresets: elasticsearchPresets.items,
    searchServers: searchServers.items,
    databaseServers: databaseServers.items,
    databases: databases.items,
    databaseConfigs: databaseConfigs.items,
    searchConfigs: searchConfigs.items,
    optimizes: optimizes.items,
    planes: planes.items,
    elasticsearchBackups: elasticsearchBackups.items,
    rdbmsBackups: rdbmsBackups.items,
    databaseBackups: databaseBackups.items,
    databaseRestores: databaseRestores.items,
    pointInTimeRestores: pointInTimeRestores.items,
    objectStorageConfigs: objectStorageConfigs.items,
    databaseServerConfigs: databaseServerConfigs.items,
    managementAuthConfigs: managementAuthConfigs.items,
    requests: requests.items,
    planeClaims: planeClaims.items,
    registrations: registrations.items,
    sections: sections.items,
    errors,
    stale: staleKinds(kinds, answered, fresh, overdue),
    unfresh: kinds.filter((_, i) => !fresh[i]),
  };
}
