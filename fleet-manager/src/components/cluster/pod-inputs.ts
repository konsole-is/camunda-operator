import type { CamundaClusterSpec } from "@/generated/crds/camundacluster";
import {
  type StorageObject,
  storageContractOf,
} from "@/lib/clusters/storage-contract";
import type { Resource } from "@/lib/k8s/kinds";
import type { Process } from "./topology";

/**
 * PodContext is the platform config of a cluster and the storage contract
 * that its spec.storage names. Each one is optional: without it, podInputs
 * keeps each setting that it could render.
 */
export type PodContext = {
  platform?: Resource<"CamundaPlatformConfig">;
  storage?: StorageObject;
};

/**
 * podInputs returns the settings of a merged cluster spec that the
 * operator renders into the pod template of process p, through its
 * environment, its config hash, or its service account. When the results
 * for the spec before and after a change differ, the pods of p restart.
 */
export function podInputs(
  spec: CamundaClusterSpec,
  ctx: PodContext,
  p: Process,
): unknown {
  const method = ctx.platform
    ? (ctx.platform.spec.auth?.method ?? "basic")
    : undefined;
  const oidc = method === "basic" ? undefined : oidcOf(spec, ctx.platform);

  // The config hash of every process takes the digest of this Secret, under
  // either method.
  const secret = spec.auth?.clientSecretRef;

  if (p === "connectors")
    return {
      gatewayEmbedded: spec.gateway?.mode === "Embedded",
      secret,
      client: oidc && [oidc.clientId, oidc.audience, oidc.secret],
      // A new passwordRotation gives a new admin password, and the config
      // hash of the connectors takes the hash of that password.
      rotation:
        method === "oidc" ? undefined : spec.auth?.basic?.passwordRotation,
    };

  return {
    identity: [
      spec.zeebe?.replicas ?? 1,
      spec.zeebe?.partitions ?? 1,
      spec.zeebe?.replicationFactor ?? 1,
    ],
    indexReplicas: indexReplicas(spec, ctx.storage),
    oidc: oidc && {
      ...oidc,
      redirect: spec.externalUrl?.replace(/\/+$/, ""),
      connectorsClient:
        oidc.connectorsClaim && spec.connectors?.enabled === true,
    },
    secret,
    account: accountOf(spec),
    // A changed value in a Secret of the file store restarts no pod, so
    // only the spec counts.
    secrets: spec.secrets,
    buckets: [spec.backupStorageRef, spec.documentStorageRef],
    backup: backupOf(spec, p),
  };
}

// accountOf follows serviceAccountHash in
// pkg/components/camundacluster/mutations.go and identityPodLabels in
// components.go. The operator rolls the pods for the annotations of an
// account that it creates, and for an Azure client ID on any account.
function accountOf(spec: CamundaClusterSpec): unknown {
  const account = spec.serviceAccount;
  if (!account) return undefined;
  return {
    name: account.name,
    creates: account.create !== false,
    annotations: account.create === false ? undefined : account.annotations,
    azure: Object.hasOwn(
      account.annotations ?? {},
      "azure.workload.identity/client-id",
    ),
  };
}

// oidcOf follows ResolveAuth in pkg/components/camundacluster/input.go.
function oidcOf(
  spec: CamundaClusterSpec,
  platform: Resource<"CamundaPlatformConfig"> | undefined,
) {
  const base = platform?.spec.auth?.oidc;
  if (platform && !base) return undefined;
  const own = spec.auth;
  let clientId = base?.clientId;
  let audience = base?.audience;
  let secret: unknown = base?.clientSecretRef;
  if (own?.clientId) {
    clientId = own.clientId;
    audience = undefined;
    secret = undefined;
  }
  if (own?.audience) audience = own.audience;
  if (own?.clientSecretRef) secret = own.clientSecretRef;
  return {
    clientId,
    audience: audience || clientId,
    secret,
    admin: own?.admin,
    connectorsClaim: !platform || Boolean(base?.clientIdClaim),
  };
}

// indexReplicas follows IndexReplicas of SearchConfigSpec in api/v1.
function indexReplicas(
  spec: CamundaClusterSpec,
  storage: StorageObject | undefined,
): number | undefined {
  if (storageContractOf(spec)?.kind === "DatabaseConfig") return undefined;
  const nodes =
    storage?.kind === "SearchConfig" ? storage.spec.nodeCount : undefined;
  return (
    spec.indexReplicas ??
    (nodes === undefined ? undefined : Math.min(1, nodes - 1))
  );
}

// backupOf follows backupEnv in pkg/components/camundacluster/backup.go and
// the defaults of PrimaryStorageBackup.
function backupOf(spec: CamundaClusterSpec, p: Process): unknown {
  if (!spec.backupStorageRef) return undefined;
  if (storageContractOf(spec)?.kind === "SearchConfig") return undefined;
  const ps = spec.backup?.primaryStorage ?? {};
  const schedule = ps.schedule || "PT1H";
  const idMode = [
    ps.continuous ?? schedule !== "none",
    schedule,
    ps.checkpointInterval || "PT15M",
  ];
  if (p === "gateway") return idMode;
  if (p !== "zeebe") return undefined;
  return [
    ...idMode,
    ps.retention?.window || "P7D",
    ps.retention?.cleanupSchedule || "PT1H",
  ];
}
