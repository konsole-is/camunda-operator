import type {
  EventsV1Event,
  KubernetesObject,
  V1Namespace,
  V1PersistentVolumeClaim,
  V1Pod,
  V1Service,
} from "@kubernetes/client-node";
import type { BackupSchedule } from "@/generated/crds/backupschedule";
import type { CamundaCluster } from "@/generated/crds/camundacluster";
import type { CamundaClusterClaim } from "@/generated/crds/camundaclusterclaim";
import type { CamundaClusterPreset } from "@/generated/crds/camundaclusterpreset";
import type { CamundaManagementCluster } from "@/generated/crds/camundamanagementcluster";
import type { CamundaManagementClusterClaim } from "@/generated/crds/camundamanagementclusterclaim";
import type { CamundaOptimize } from "@/generated/crds/camundaoptimize";
import type { CamundaPlatformConfig } from "@/generated/crds/camundaplatformconfig";
import type { CamundaRelease } from "@/generated/crds/camundarelease";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import type { Database } from "@/generated/crds/database";
import type { DatabaseBackup } from "@/generated/crds/databasebackup";
import type { DatabaseConfig } from "@/generated/crds/databaseconfig";
import type { DatabaseRestore } from "@/generated/crds/databaserestore";
import type { DatabaseServer } from "@/generated/crds/databaseserver";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import type { DatabaseServerConfig } from "@/generated/crds/databaseserverconfig";
import type { ECKSettings } from "@/generated/crds/ecksettings";
import type { ElasticsearchCluster } from "@/generated/crds/elasticsearchcluster";
import type { ElasticsearchClusterPreset } from "@/generated/crds/elasticsearchclusterpreset";
import type { Environment } from "@/generated/crds/environment";
import type { Grant } from "@/generated/crds/grant";
import type { LogicalBackupElasticsearch } from "@/generated/crds/logicalbackupelasticsearch";
import type { LogicalBackupRDBMS } from "@/generated/crds/logicalbackuprdbms";
import type { LogicalRestoreElasticsearch } from "@/generated/crds/logicalrestoreelasticsearch";
import type { LogicalRestoreRDBMS } from "@/generated/crds/logicalrestorerdbms";
import type { ManagementAuthConfig } from "@/generated/crds/managementauthconfig";
import type { ObjectStorageConfig } from "@/generated/crds/objectstorageconfig";
import type { PluginRegistration } from "@/generated/crds/pluginregistration";
import type { PluginRequest } from "@/generated/crds/pluginrequest";
import type { PluginSection } from "@/generated/crds/pluginsection";
import type { PointInTimeRestore } from "@/generated/crds/pointintimerestore";
import type { SearchConfig } from "@/generated/crds/searchconfig";
import type { SearchServer } from "@/generated/crds/searchserver";
import type { SearchServerClass } from "@/generated/crds/searchserverclass";
import type { SecretSummary } from "./strip-secret";

export type Scope = "Namespaced" | "Cluster";

/** KindInfo is where the API server serves a kind. */
export interface KindInfo {
  /** group is "" for the core group. */
  group: string;
  version: string;
  plural: string;
  scope: Scope;
}

/**
 * KindTypes maps each kind that the fleet manager reads to its type. A
 * Secret is a SecretSummary, because the cache never holds Secret values.
 */
export interface KindTypes {
  BackupSchedule: BackupSchedule;
  CamundaCluster: CamundaCluster;
  CamundaClusterPreset: CamundaClusterPreset;
  CamundaManagementCluster: CamundaManagementCluster;
  CamundaOptimize: CamundaOptimize;
  CamundaPlatformConfig: CamundaPlatformConfig;
  CamundaRelease: CamundaRelease;
  Database: Database;
  DatabaseBackup: DatabaseBackup;
  DatabaseConfig: DatabaseConfig;
  DatabaseRestore: DatabaseRestore;
  DatabaseServer: DatabaseServer;
  DatabaseServerConfig: DatabaseServerConfig;
  DatabaseServerClass: DatabaseServerClass;
  CloudNativePGSettings: CloudNativePGSettings;
  SearchServer: SearchServer;
  SearchServerClass: SearchServerClass;
  ECKSettings: ECKSettings;
  ElasticsearchCluster: ElasticsearchCluster;
  ElasticsearchClusterPreset: ElasticsearchClusterPreset;
  LogicalBackupElasticsearch: LogicalBackupElasticsearch;
  LogicalBackupRDBMS: LogicalBackupRDBMS;
  LogicalRestoreElasticsearch: LogicalRestoreElasticsearch;
  LogicalRestoreRDBMS: LogicalRestoreRDBMS;
  ManagementAuthConfig: ManagementAuthConfig;
  ObjectStorageConfig: ObjectStorageConfig;
  PointInTimeRestore: PointInTimeRestore;
  SearchConfig: SearchConfig;
  Environment: Environment;
  CamundaClusterClaim: CamundaClusterClaim;
  CamundaManagementClusterClaim: CamundaManagementClusterClaim;
  PluginSection: PluginSection;
  PluginRegistration: PluginRegistration;
  PluginRequest: PluginRequest;
  Grant: Grant;
  Namespace: V1Namespace;
  Pod: V1Pod;
  Service: V1Service;
  PersistentVolumeClaim: V1PersistentVolumeClaim;
  Secret: SecretSummary;
  Event: EventsV1Event;
  HTTPRoute: KubernetesObject;
  GRPCRoute: KubernetesObject;
  ExternalSecret: KubernetesObject;
}

export type KindName = keyof KindTypes;

/**
 * Resource is an object of kind as the cache and /api/watch give it: plain
 * JSON, so a timestamp such as metadata.creationTimestamp is a string, not
 * the Date of the client models.
 */
export type Resource<K extends KindName> = JSONValue<KindTypes[K]>;

// The mapped type over an array keeps a tuple a tuple, so a list with
// minItems stays assignable to its generated CRD type.
type JSONValue<T> = T extends Date
  ? string
  : T extends readonly unknown[]
    ? { [I in keyof T]: JSONValue<T[I]> }
    : T extends object
      ? { [P in keyof T]: JSONValue<T[P]> }
      : T;

const core = "core.camunda.io";
const plugins = "plugins.camunda.io";
const providers = "providers.camunda.io";
const gateway = "gateway.networking.k8s.io";

/**
 * KindMap is every kind that the fleet manager reads. A new kind needs an
 * entry here, a type in KindTypes, and get, list, and watch in the
 * ClusterRole of deploy/chart. kinds.test.ts checks the CRDs and the role.
 */
export const KindMap = {
  BackupSchedule: {
    group: core,
    version: "v1",
    plural: "backupschedules",
    scope: "Namespaced",
  },
  CamundaCluster: {
    group: core,
    version: "v1",
    plural: "camundaclusters",
    scope: "Namespaced",
  },
  CamundaClusterPreset: {
    group: core,
    version: "v1",
    plural: "camundaclusterpresets",
    scope: "Cluster",
  },
  CamundaManagementCluster: {
    group: core,
    version: "v1",
    plural: "camundamanagementclusters",
    scope: "Namespaced",
  },
  CamundaOptimize: {
    group: core,
    version: "v1",
    plural: "camundaoptimizes",
    scope: "Namespaced",
  },
  CamundaPlatformConfig: {
    group: core,
    version: "v1",
    plural: "camundaplatformconfigs",
    scope: "Cluster",
  },
  CamundaRelease: {
    group: core,
    version: "v1",
    plural: "camundareleases",
    scope: "Cluster",
  },
  Database: {
    group: core,
    version: "v1",
    plural: "databases",
    scope: "Namespaced",
  },
  DatabaseBackup: {
    group: core,
    version: "v1",
    plural: "databasebackups",
    scope: "Namespaced",
  },
  DatabaseConfig: {
    group: core,
    version: "v1",
    plural: "databaseconfigs",
    scope: "Namespaced",
  },
  DatabaseRestore: {
    group: core,
    version: "v1",
    plural: "databaserestores",
    scope: "Namespaced",
  },
  DatabaseServer: {
    group: core,
    version: "v1",
    plural: "databaseservers",
    scope: "Namespaced",
  },
  DatabaseServerConfig: {
    group: core,
    version: "v1",
    plural: "databaseserverconfigs",
    scope: "Namespaced",
  },
  DatabaseServerClass: {
    group: core,
    version: "v1",
    plural: "databaseserverclasses",
    scope: "Cluster",
  },
  CloudNativePGSettings: {
    group: providers,
    version: "v1",
    plural: "cloudnativepgsettings",
    scope: "Cluster",
  },
  SearchServer: {
    group: core,
    version: "v1",
    plural: "searchservers",
    scope: "Namespaced",
  },
  SearchServerClass: {
    group: core,
    version: "v1",
    plural: "searchserverclasses",
    scope: "Cluster",
  },
  ECKSettings: {
    group: providers,
    version: "v1",
    plural: "ecksettings",
    scope: "Cluster",
  },
  ElasticsearchCluster: {
    group: providers,
    version: "v1",
    plural: "elasticsearchclusters",
    scope: "Namespaced",
  },
  ElasticsearchClusterPreset: {
    group: providers,
    version: "v1",
    plural: "elasticsearchclusterpresets",
    scope: "Cluster",
  },
  LogicalBackupElasticsearch: {
    group: core,
    version: "v1",
    plural: "logicalbackupelasticsearches",
    scope: "Namespaced",
  },
  LogicalBackupRDBMS: {
    group: core,
    version: "v1",
    plural: "logicalbackuprdbmses",
    scope: "Namespaced",
  },
  LogicalRestoreElasticsearch: {
    group: core,
    version: "v1",
    plural: "logicalrestoreelasticsearches",
    scope: "Namespaced",
  },
  LogicalRestoreRDBMS: {
    group: core,
    version: "v1",
    plural: "logicalrestorerdbmses",
    scope: "Namespaced",
  },
  ManagementAuthConfig: {
    group: core,
    version: "v1",
    plural: "managementauthconfigs",
    scope: "Cluster",
  },
  ObjectStorageConfig: {
    group: core,
    version: "v1",
    plural: "objectstorageconfigs",
    scope: "Namespaced",
  },
  PointInTimeRestore: {
    group: core,
    version: "v1",
    plural: "pointintimerestores",
    scope: "Namespaced",
  },
  SearchConfig: {
    group: core,
    version: "v1",
    plural: "searchconfigs",
    scope: "Namespaced",
  },
  Environment: {
    group: "fleet.camunda.io",
    version: "v1alpha1",
    plural: "environments",
    scope: "Cluster",
  },
  CamundaClusterClaim: {
    group: "fleet.camunda.io",
    version: "v1alpha1",
    plural: "camundaclusterclaims",
    scope: "Namespaced",
  },
  CamundaManagementClusterClaim: {
    group: "fleet.camunda.io",
    version: "v1alpha1",
    plural: "camundamanagementclusterclaims",
    scope: "Namespaced",
  },
  PluginSection: {
    group: plugins,
    version: "v1alpha1",
    plural: "pluginsections",
    scope: "Cluster",
  },
  PluginRegistration: {
    group: plugins,
    version: "v1alpha1",
    plural: "pluginregistrations",
    scope: "Cluster",
  },
  PluginRequest: {
    group: plugins,
    version: "v1alpha1",
    plural: "pluginrequests",
    scope: "Namespaced",
  },
  Grant: {
    group: plugins,
    version: "v1alpha1",
    plural: "grants",
    scope: "Namespaced",
  },
  Namespace: {
    group: "",
    version: "v1",
    plural: "namespaces",
    scope: "Cluster",
  },
  Pod: { group: "", version: "v1", plural: "pods", scope: "Namespaced" },
  Service: {
    group: "",
    version: "v1",
    plural: "services",
    scope: "Namespaced",
  },
  PersistentVolumeClaim: {
    group: "",
    version: "v1",
    plural: "persistentvolumeclaims",
    scope: "Namespaced",
  },
  Secret: { group: "", version: "v1", plural: "secrets", scope: "Namespaced" },
  Event: {
    group: "events.k8s.io",
    version: "v1",
    plural: "events",
    scope: "Namespaced",
  },
  HTTPRoute: {
    group: gateway,
    version: "v1",
    plural: "httproutes",
    scope: "Namespaced",
  },
  GRPCRoute: {
    group: gateway,
    version: "v1",
    plural: "grpcroutes",
    scope: "Namespaced",
  },
  ExternalSecret: {
    group: "external-secrets.io",
    version: "v1",
    plural: "externalsecrets",
    scope: "Namespaced",
  },
} as const satisfies Record<KindName, KindInfo>;

/** isKindName reports whether value names a kind of KindMap. */
export function isKindName(value: string): value is KindName {
  return Object.hasOwn(KindMap, value);
}

/** apiVersionOf returns the apiVersion of the objects of a kind. */
export function apiVersionOf(info: KindInfo): string {
  return info.group === "" ? info.version : `${info.group}/${info.version}`;
}

/** collectionPath returns the path of all objects of a kind, in every namespace. */
export function collectionPath(info: KindInfo): string {
  return `${versionPath(info)}/${info.plural}`;
}

/**
 * objectPath returns the path of one object. namespace must be set for a
 * Namespaced kind and unset for a Cluster kind.
 */
export function objectPath(
  info: KindInfo,
  namespace: string | undefined,
  name: string,
): string {
  const scope =
    namespace === undefined ? "" : `/namespaces/${pathSegment(namespace)}`;
  return `${versionPath(info)}${scope}/${info.plural}/${pathSegment(name)}`;
}

/**
 * pathSegment encodes value as one segment of a request path. It throws for
 * "", ".", and "..", which a URL resolves as no segment or a step up.
 */
export function pathSegment(value: string): string {
  if (value === "" || value === "." || value === "..") {
    throw new Error(`The path segment ${JSON.stringify(value)} is not valid`);
  }
  return encodeURIComponent(value);
}

function versionPath(info: KindInfo): string {
  return info.group === ""
    ? `/api/${info.version}`
    : `/apis/${info.group}/${info.version}`;
}
