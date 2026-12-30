import type { StatusTone } from "@/components/fleet/status";
import type { CamundaClusterSpec } from "@/generated/crds/camundacluster";
import { dateTime, formatBytes } from "@/components/fleet/units";
import { storageContractOf } from "@/lib/clusters/storage-contract";
import type { Resource } from "@/lib/k8s/kinds";
import { BACKUP_SCHEDULE_LABEL } from "@/lib/labels";
import {
  type BackupKind,
  type ClusterLike,
  type RestoreKind,
  clusterBackups,
  clusterRestores,
} from "@/lib/policy/backups";

export type BackupObject =
  Resource<"LogicalBackupSearch"> | Resource<"LogicalBackupRDBMS">;
export type RestoreObject =
  | Resource<"LogicalRestoreSearch">
  | Resource<"LogicalRestoreRDBMS">
  | Resource<"PointInTimeRestore">;

/** Detail is one labelled value of an expanded backup row. */
export type Detail = { label: string; value: string };

/**
 * BackupRow is one backup as the Backups table shows it. Each text field is
 * "-" when the backup has no value for it. details holds only the values
 * that the backup has. uid is unset when the backup object has none.
 */
export type BackupRow = {
  kind: BackupKind;
  name: string;
  uid?: string;
  origin: "Scheduled" | "Manual";
  started: string;
  finished: string;
  duration: string;
  phase: string;
  tone: StatusTone;
  step: string;
  version: string;
  details: Detail[];
};

/** RestoreRow is one restore as the Restores table shows it. */
export type RestoreRow = {
  kind: RestoreKind;
  name: string;
  label: "Restore" | "Point-in-time restore";
  source: string;
  started: string;
  duration: string;
  phase: string;
  tone: StatusTone;
  running: boolean;
  failureMessage?: string;
};

/** RECENT_RESTORES is the number of finished restores that restoreRowsOf keeps. */
export const RECENT_RESTORES = 5;

const DASH = "-";
const FINAL = ["Completed", "Failed"];

/**
 * duration writes the time from from to to in its two largest units, such as
 * "12m 5s" or "2d 4h", and leaves out a second unit of zero. It writes "-"
 * when a time is unset or bad, and "0s" when to is before from.
 */
export function duration(
  from: string | undefined,
  to: string | undefined,
): string {
  const start = parse(from);
  const end = parse(to);
  if (start === undefined || end === undefined) return DASH;
  const seconds = Math.max(0, Math.floor((end - start) / 1000));
  const units: [number, string][] = [
    [Math.floor(seconds / 86400), "d"],
    [Math.floor(seconds / 3600) % 24, "h"],
    [Math.floor(seconds / 60) % 60, "m"],
    [seconds % 60, "s"],
  ];
  const first = units.findIndex(([n]) => n > 0);
  if (first === -1) return "0s";
  return units
    .slice(first, first + 2)
    .filter(([n], i) => i === 0 || n > 0)
    .map(([n, unit]) => `${n}${unit}`)
    .join(" ");
}

/**
 * backupRowsOf returns the rows of the backups of cluster, newest first,
 * then by name. A backup that is not Completed or Failed counts its
 * duration to now.
 */
export function backupRowsOf(
  cluster: ClusterLike,
  backups: readonly BackupObject[],
  now: string,
): BackupRow[] {
  return newestFirst(clusterBackups(cluster, backups)).map((b) => {
    const status = b.status ?? {};
    const created = b.metadata?.creationTimestamp;
    const phase = status.phase ?? "Pending";
    const final = FINAL.includes(phase);
    return {
      kind: b.kind,
      name: b.metadata?.name ?? "",
      ...(b.metadata?.uid ? { uid: b.metadata.uid } : {}),
      origin: b.metadata?.labels?.[BACKUP_SCHEDULE_LABEL]
        ? "Scheduled"
        : "Manual",
      started: dateTime(created),
      finished: dateTime(status.completionTime),
      duration: duration(created, final ? status.completionTime : now),
      phase,
      tone: phaseTone(phase),
      step: status.step ?? DASH,
      version: status.version ?? DASH,
      details: detailsOf(b),
    };
  });
}

/**
 * newestBackupRowOf returns the first row of backupRowsOf, or undefined
 * when cluster has no backup.
 */
export function newestBackupRowOf(
  cluster: ClusterLike,
  backups: readonly BackupObject[],
  now: string,
): BackupRow | undefined {
  const newest = newestFirst(clusterBackups(cluster, backups))[0];
  return newest ? backupRowsOf(cluster, [newest], now)[0] : undefined;
}

/**
 * restoreRowsOf returns the rows of the restores of cluster: every running
 * restore, then the RECENT_RESTORES newest finished ones. Each group is
 * newest first. A running restore counts its duration to now.
 */
export function restoreRowsOf(
  cluster: ClusterLike,
  restores: readonly RestoreObject[],
  now: string,
): RestoreRow[] {
  const rows = newestFirst(clusterRestores(cluster, restores)).map(
    (r): RestoreRow => {
      const created = r.metadata?.creationTimestamp;
      const phase = r.status?.phase ?? "Pending";
      const running = !FINAL.includes(phase);
      const pitr = r.kind === "PointInTimeRestore";
      return {
        kind: r.kind,
        name: r.metadata?.name ?? "",
        label: pitr ? "Point-in-time restore" : "Restore",
        source: pitr
          ? `To ${dateTime(r.spec.timestamp)}`
          : `Backup ${r.spec.backupRef.name}`,
        started: dateTime(created),
        duration: duration(created, running ? now : r.status?.completionTime),
        phase,
        tone: phaseTone(phase),
        running,
        failureMessage: r.status?.failureMessage || undefined,
      };
    },
  );
  return [
    ...rows.filter((r) => r.running),
    ...rows.filter((r) => !r.running).slice(0, RECENT_RESTORES),
  ];
}

/** BucketView is an ObjectStorageConfig by name. location is unset when it is not found. */
export type BucketView = { name: string; location?: string };

/** ScheduleView is one BackupSchedule of the cluster. */
export type ScheduleView = {
  name: string;
  cron: string;
  completed: number;
  failed: number;
  lastBackup?: string;
};

/**
 * RestoreInterval is a span [from, to) that a point-in-time restore can
 * reach. to is unset when the span runs to now.
 */
export type RestoreInterval = { from: string; to?: string };

/**
 * ArchiveView is the WAL archive of a DatabaseServer. state is Off for a
 * server without spec.pitr. With spec.pitr it follows the condition
 * ArchiveReady, and is unset while the server reports no such condition,
 * because only some classes report one. bucket is unset when the server
 * asks for no point-in-time recovery or names no bucket. window
 * is set only when the DatabaseServerConfig offers a rollback by the
 * operator. It holds one interval, from the later of status.reachableFrom
 * and now minus spec.pitr.retentionDays, to status.reachableUntil, or to
 * now when that is unset. An empty window has no restore point: the server
 * reports no status.reachableFrom yet, or the interval holds no point.
 */
export type ArchiveView = {
  server: string;
  state?: { tone: StatusTone; label: string; message?: string };
  bucket?: BucketView;
  window?: RestoreInterval[];
};

/**
 * ServerUse is what the Database resources of every namespace show about
 * the server of a cluster. dedicated: one Database resource on the server,
 * and it holds the database that the DatabaseConfig names. unheld: no
 * Database resource on the server holds that database. shared: more than
 * one Database resource is on the server, and other names one of the
 * others as namespace/name. unprobed: the DatabaseServerConfig of the
 * cluster has no identity from a probe of its current spec. unplaced: the
 * Database resource database reports no Ready or no collision key. unread:
 * the page has no current read of the resources that place them.
 */
export type ServerUse =
  | { state: "dedicated" }
  | { state: "unheld"; database: string }
  | { state: "shared"; other: string }
  | { state: "unprobed" }
  | { state: "unplaced"; database: string }
  | { state: "unread" };

/**
 * DatabaseView is the PostgreSQL server of a cluster. missing names the
 * DatabaseServerConfig of the DatabaseConfig when it is not found, such as
 * "DatabaseServerConfig orders-pg", and then no other field is set.
 * archive is set only when a DatabaseServer of the operator publishes the
 * DatabaseServerConfig. serverUse is set with serverConfig.
 */
export type DatabaseView = {
  missing?: string;
  serverConfig?: string;
  endpoint?: string;
  pitr?: { enabled: boolean; recovery?: string; retentionDays?: number };
  serverUse?: ServerUse;
  archive?: ArchiveView;
};

/**
 * BackupStorage is the backup storage of a cluster: none without a
 * backupStorageRef, unknown when spec.storage names no contract, else
 * search or rdbms by the contract that spec.storage names. missing
 * names that contract when it is not found, as "SearchConfig orders-es".
 * repository is set only for search, and database only for rdbms.
 */
export type BackupStorage =
  | { kind: "none"; schedules: ScheduleView[] }
  | {
      kind: "search" | "rdbms" | "unknown";
      missing?: string;
      bucket: BucketView;
      repository?: string;
      database?: DatabaseView;
      schedules: ScheduleView[];
    };

/**
 * BackupStorageInput holds what backupStorageOf reads. cluster is the live
 * object and spec its merged spec. The namespaced lists hold the objects of
 * the namespace of the cluster, and databases holds those of every
 * namespace. databases is undefined when the page has no current read of
 * the Database, DatabaseConfig, or DatabaseServerConfig resources. now is
 * the current time.
 */
export type BackupStorageInput = {
  cluster: Resource<"CamundaCluster">;
  spec: CamundaClusterSpec;
  searchConfigs: readonly Resource<"SearchConfig">[];
  objectStorage: readonly Resource<"ObjectStorageConfig">[];
  databaseConfigs: readonly Resource<"DatabaseConfig">[];
  databaseServerConfigs: readonly Resource<"DatabaseServerConfig">[];
  databaseServers: readonly Resource<"DatabaseServer">[];
  databases: readonly Resource<"Database">[] | undefined;
  schedules: readonly Resource<"BackupSchedule">[];
  now: string;
};

/**
 * bucketLocation writes where an ObjectStorageConfig points, as
 * s3://bucket/path (region r), gs://bucket/path, or
 * azure://account/container/path.
 */
export function bucketLocation(
  config: Resource<"ObjectStorageConfig">,
): string {
  const { s3, gcs, azureBlob } = config.spec;
  const path = (base: string, basePath?: string) =>
    basePath ? `${base}/${basePath}` : base;
  if (config.spec.type === "S3" && s3) {
    const location = path(`s3://${s3.bucketName}`, s3.basePath);
    return s3.region ? `${location} (region ${s3.region})` : location;
  }
  if (config.spec.type === "GCS" && gcs) {
    return path(`gs://${gcs.bucketName}`, gcs.basePath);
  }
  if (azureBlob) {
    return path(
      `azure://${azureBlob.accountName}/${azureBlob.container}`,
      azureBlob.basePath,
    );
  }
  return config.spec.type;
}

/**
 * backupStorageOf follows a cluster to its backup bucket, its snapshot
 * repository or its PostgreSQL server, and its schedules. A reference to an
 * object that is not found gives its name without the object, never an
 * error. The schedules are sorted by name.
 */
export function backupStorageOf(input: BackupStorageInput): BackupStorage {
  const name = input.cluster.metadata?.name;
  const schedules = input.schedules
    .filter((s) => s.spec.clusterRef.name === name)
    .map((s): ScheduleView => ({
      name: s.metadata?.name ?? "",
      cron: s.spec.schedule,
      // The defaults of RetainedBackups in api/v1.
      completed: s.spec.retained?.completed ?? 7,
      failed: s.spec.retained?.failed ?? 3,
      lastBackup: s.status?.lastBackupName,
    }))
    .sort((a, b) => a.name.localeCompare(b.name));
  const ref = input.spec.backupStorageRef;
  if (!ref) return { kind: "none", schedules };

  const bucket = bucketOf(input.objectStorage, ref);
  const contract = storageContractOf(input.spec);
  if (!contract) return { kind: "unknown", bucket, schedules };
  const missing = `${contract.kind} ${contract.name}`;
  if (contract.kind === "SearchConfig") {
    const search = byName(input.searchConfigs, contract.name);
    if (!search) return { kind: "search", missing, bucket, schedules };
    return {
      kind: "search",
      bucket,
      repository:
        input.cluster.status?.management?.backupRepository ||
        search.spec.snapshotRepository ||
        undefined,
      schedules,
    };
  }
  const databaseConfig = byName(input.databaseConfigs, contract.name);
  if (!databaseConfig) return { kind: "rdbms", missing, bucket, schedules };
  return {
    kind: "rdbms",
    bucket,
    database: databaseOf(input, databaseConfig),
    schedules,
  };
}

function databaseOf(
  input: BackupStorageInput,
  databaseConfig: Resource<"DatabaseConfig">,
): DatabaseView {
  const serverName = databaseConfig.spec.serverRef;
  const serverConfig = byName(input.databaseServerConfigs, serverName);
  if (!serverConfig) return { missing: `DatabaseServerConfig ${serverName}` };

  const { host, port, pitr } = serverConfig.spec;
  const view: DatabaseView = {
    serverConfig: serverName,
    endpoint: `${host}:${port}`,
    pitr: {
      enabled: pitr?.enabled ?? false,
      recovery: pitr?.recovery,
      retentionDays: pitr?.retentionPeriodDays,
    },
    serverUse: serverUseOf(input, databaseConfig, serverConfig),
  };
  // The operator rejects a second server that asks for the same config
  // (contractTaken in internal/controller/cloudnativepgserver), so only the
  // controller of the config publishes it.
  const publisher = serverConfig.metadata?.ownerReferences?.find(
    (r) => r.controller && r.kind === "DatabaseServer",
  );
  const server =
    publisher &&
    input.databaseServers.find((s) => s.metadata?.uid === publisher.uid);
  if (server) {
    const rollback = pitr?.enabled === true && pitr.recovery === "operator";
    view.archive = archiveOf(input, server, rollback);
  }
  return view;
}

/** serverUseOf checks the server against Database resources from every namespace. */
export function serverUseOf(
  input: Pick<BackupStorageInput, "databases">,
  databaseConfig: Resource<"DatabaseConfig">,
  serverConfig: Resource<"DatabaseServerConfig">,
): ServerUse {
  const { databases } = input;
  if (databases === undefined) return { state: "unread" };
  const identity = identityOfServer(serverConfig);
  if (!identity) return { state: "unprobed" };
  const sorted = [...databases].sort((a, b) =>
    nameOf(a).localeCompare(nameOf(b)),
  );
  const placed = sorted.filter((d) => ready(d) && d.status?.collisionKey);
  // The operator places a Database resource on the server of its claims
  // (dedicatedServer in internal/controller/pointintimerestore).
  // status.collisionKey is <systemIdentifier>/<databaseName>.
  const onServer = placed.filter(
    (d) => d.status?.collisionKey?.split("/")[0] === identity,
  );
  const name = databaseConfig.spec.databaseName;
  if (onServer.length > 1) {
    const other =
      onServer.find((d) => d.spec.databaseName !== name) ?? onServer[1];
    return { state: "shared", other: nameOf(other) };
  }
  // The operator holds a restore while a Database resource has no claim.
  const unplaced = sorted.find((d) => !placed.includes(d));
  if (unplaced) return { state: "unplaced", database: nameOf(unplaced) };
  const [only] = onServer;
  return only !== undefined &&
    only.spec.databaseName === name &&
    only.status?.collisionKey === `${identity}/${name}`
    ? { state: "dedicated" }
    : { state: "unheld", database: name };
}

function nameOf(database: Resource<"Database">): string {
  return `${database.metadata?.namespace ?? ""}/${database.metadata?.name ?? ""}`;
}

function ready(database: Resource<"Database">): boolean {
  return (
    database.status?.conditions?.some(
      (c) => c.type === "Ready" && c.status === "True",
    ) ?? false
  );
}

// identityOfServer gives the system identifier of the server only when the
// last probe reached the endpoint and the Secret that the spec names now, as
// DatabaseServerConfig.ProbedForCurrentSpec in api/v1 says.
function identityOfServer(
  config: Resource<"DatabaseServerConfig">,
): string | undefined {
  const { spec, status } = config;
  const ref = spec.adminCredentialsSecretRef;
  const current =
    status?.probedAt !== undefined &&
    status.probedEndpoint === `${spec.host}:${spec.port}` &&
    status.probedSecretName === ref?.name &&
    status.probedSecretKeys === `${ref?.usernameKey}/${ref?.passwordKey}`;
  return current ? status.systemIdentifier || undefined : undefined;
}

function archiveOf(
  input: BackupStorageInput,
  server: Resource<"DatabaseServer">,
  rollback: boolean,
): ArchiveView {
  const view: ArchiveView = {
    server: server.metadata?.name ?? "",
    state: { tone: "muted", label: "Off" },
  };
  const { pitr, backupStorage } = server.spec;
  if (!pitr) return view;

  delete view.state;
  const ready = server.status?.conditions?.find(
    (c) => c.type === "ArchiveReady",
  );
  const message = ready?.message || undefined;
  if (ready?.status === "True") {
    view.state = { tone: "ok", label: "Archiving" };
  } else if (ready?.status === "False") {
    view.state = { tone: "bad", label: ready.reason, message };
  } else if (ready) {
    view.state = { tone: "warn", label: ready.reason || "Waiting", message };
  }
  if (backupStorage)
    view.bucket = bucketOf(input.objectStorage, backupStorage.objectStorageRef);
  if (rollback)
    view.window = restoreWindow(server, pitr.retentionDays, input.now);
  return view;
}

// restoreWindow is the one interval that a rollback can reach without a
// break. Before reachableFrom, the archive can hold a stretch that the
// operator refuses, so the window never starts earlier.
function restoreWindow(
  server: Resource<"DatabaseServer">,
  retentionDays: number,
  now: string,
): RestoreInterval[] {
  const { reachableFrom, reachableUntil } = server.status ?? {};
  const reachable = parse(reachableFrom);
  if (reachable === undefined) return [];
  const nowMs = parse(now) ?? Date.now();
  const cutoff = nowMs - retentionDays * 86_400_000;
  const until = parse(reachableUntil);
  const end = until === undefined ? nowMs : Math.min(until, nowMs);
  if (Math.max(reachable, cutoff) >= end) return [];
  const interval: RestoreInterval = {
    from: reachable >= cutoff ? reachableFrom! : new Date(cutoff).toISOString(),
  };
  if (until !== undefined && until <= nowMs) interval.to = reachableUntil;
  return [interval];
}

function bucketOf(
  objectStorage: readonly Resource<"ObjectStorageConfig">[],
  name: string,
): BucketView {
  const config = byName(objectStorage, name);
  return config ? { name, location: bucketLocation(config) } : { name };
}

function byName<T extends { metadata?: { name?: string } }>(
  objects: readonly T[],
  name: string | undefined,
): T | undefined {
  return name ? objects.find((o) => o.metadata?.name === name) : undefined;
}

function detailsOf(backup: BackupObject): Detail[] {
  const status = backup.status ?? {};
  const es = backup.kind === "LogicalBackupSearch" ? backup.status : undefined;
  const rdbms =
    backup.kind === "LogicalBackupRDBMS" ? backup.status : undefined;
  const sizes = [
    ["Zeebe", status.storageSizes?.zeebe],
    ["Search", status.storageSizes?.search],
  ]
    .filter(([, size]) => size !== undefined && size !== "")
    .map(([name, size]) => `${name} ${quantity(size!)}`)
    .join(", ");
  const details: [string, string | number | undefined][] = [
    // backupId and partitionsCount are omitempty in Go, so 0 means unset.
    ["Backup ID", status.backupId || undefined],
    ["Object key", rdbms?.objectKey],
    ["Zeebe backup ID", rdbms?.zeebeBackupId],
    ["Repository", es?.repository],
    ["Partitions", es?.partitionsCount || undefined],
    ["Restore sizes", sizes],
    ["Failure", status.failureMessage],
    ["Resume failure", es?.resumeFailureMessage],
  ];
  return details
    .filter(([, value]) => value !== undefined && value !== "")
    .map(([label, value]) => ({ label, value: String(value) }));
}

function quantity(size: number | string): string {
  return typeof size === "number" ? formatBytes(size) : size;
}

function phaseTone(phase: string): StatusTone {
  if (phase === "Completed") return "ok";
  if (phase === "Failed") return "bad";
  return "warn";
}

function newestFirst<
  T extends { metadata?: { name?: string; creationTimestamp?: string } },
>(objects: readonly T[]): T[] {
  return [...objects].sort(
    (a, b) =>
      (parse(b.metadata?.creationTimestamp) ?? 0) -
        (parse(a.metadata?.creationTimestamp) ?? 0) ||
      (a.metadata?.name ?? "").localeCompare(b.metadata?.name ?? ""),
  );
}

function parse(iso: string | undefined): number | undefined {
  if (!iso) return undefined;
  const ms = Date.parse(iso);
  return Number.isNaN(ms) ? undefined : ms;
}
