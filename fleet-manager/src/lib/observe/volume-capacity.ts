import "server-only";
import { identityOfServer } from "@/components/cluster/backups";
import { storageContractOf } from "@/lib/clusters/storage-contract";
import type { Resource } from "@/lib/k8s/kinds";
import { get, list } from "@/lib/k8s/read";
import { CLAIM_LABEL } from "@/lib/labels";
import {
  blockedFromStorage,
  managedStorage,
  storagePublisher,
} from "./managed-storage";
import { promRange } from "./prometheus";
import { podsPattern } from "./queries";
import type {
  Series,
  TimeRange,
  Unavailable,
  VolumeCapacityAnswer,
  VolumeCapacityData,
} from "./types";

/** VolumeTarget identifies the mounted claims of one component in a single namespace. */
export type VolumeTarget = Pick<VolumeCapacityData, "backend" | "shared"> & {
  claims: string[];
};

/** podVolumes lists the distinct claims mounted by these pods in a single namespace. */
export function podVolumes(pods: readonly Resource<"Pod">[]): string[] {
  const claims = new Set<string>();
  for (const { spec } of pods) {
    if (!spec) continue;
    const containers = [...spec.containers, ...(spec.initContainers ?? [])];
    const mounted = new Set(
      containers.flatMap((c) => (c.volumeMounts ?? []).map((m) => m.name)),
    );
    for (const volume of spec.volumes ?? []) {
      const claim = volume.persistentVolumeClaim?.claimName;
      if (claim && mounted.has(volume.name)) claims.add(claim);
    }
  }
  return [...claims].sort();
}

/** storageVolumes follows the live cluster to the mounted claims of its storage server. */
export async function storageVolumes(
  namespace: string,
  cluster: Resource<"CamundaCluster">,
): Promise<VolumeTarget | undefined> {
  const ref = storageContractOf(cluster.spec);
  if (!ref || blockedFromStorage(cluster)) return;
  const storage = await get(ref.kind, namespace, ref.name);
  if (!storage) return;
  const search = storage.kind === "SearchConfig";
  const databaseServerConfigs = search
    ? []
    : await list("DatabaseServerConfig");
  const publisher = storagePublisher(storage, databaseServerConfigs);
  if (!publisher) return;
  const managed = managedStorage(publisher, {
    searchServers: search ? await list("SearchServer", { namespace }) : [],
    databaseServers: search ? [] : await list("DatabaseServer", { namespace }),
  });
  if (!managed) return;
  const pods = await list("Pod", {
    namespace,
    labelSelector: managed.selector,
  });
  const claims = podVolumes(pods);
  if (!claims.length) return;
  const shared =
    storage.kind === "DatabaseConfig" &&
    managed.contract.kind === "DatabaseServerConfig"
      ? await sharedDatabase(
          cluster,
          storage,
          managed.contract,
          databaseServerConfigs,
        )
      : (await list("CamundaCluster", { namespace })).some(
          (c) =>
            c.metadata.name !== cluster.metadata.name &&
            c.spec.storage?.search === ref.name &&
            !blockedFromStorage(c),
        );
  return { backend: managed.backend, shared, claims };
}

async function sharedDatabase(
  cluster: Resource<"CamundaCluster">,
  storage: Resource<"DatabaseConfig">,
  server: Resource<"DatabaseServerConfig">,
  contracts: readonly Resource<"DatabaseServerConfig">[],
) {
  const identity = identityOfServer(server);
  const servers = new Set([
    `${storage.metadata.namespace}/${storage.spec.serverRef}`,
  ]);
  if (identity) {
    for (const contract of contracts) {
      if (identityOfServer(contract) === identity)
        servers.add(`${contract.metadata.namespace}/${contract.metadata.name}`);
    }
  }
  const aliases = new Set<string>();
  for (const config of await list("DatabaseConfig")) {
    if (!servers.has(`${config.metadata.namespace}/${config.spec.serverRef}`))
      continue;
    if (config.spec.databaseName !== storage.spec.databaseName) return true;
    aliases.add(`${config.metadata.namespace}/${config.metadata.name}`);
  }
  for (const other of await list("CamundaCluster")) {
    if (
      other.metadata.namespace === cluster.metadata.namespace &&
      other.metadata.name === cluster.metadata.name
    )
      continue;
    const ref = other.spec.storage?.database;
    if (
      ref &&
      aliases.has(`${other.metadata.namespace}/${ref}`) &&
      !blockedFromStorage(other)
    )
      return true;
  }
  if (!identity) return false;
  return (await list("Database")).some(
    ({ status }) =>
      status?.collisionKey?.startsWith(identity + "/") &&
      status.collisionKey !== identity + "/" + storage.spec.databaseName &&
      status.conditions?.some((c) => c.type === "Ready" && c.status === "True"),
  );
}

/** requestVolumes reads storage only for the secondary storage selection of a live cluster. */
export async function requestVolumes(
  namespace: string,
  request: Resource<"PluginRequest">,
) {
  const { claimRef, target, section } = request.spec;
  if (
    claimRef.kind !== "CamundaClusterClaim" ||
    target.kind !== "CamundaCluster"
  )
    return;
  if (
    (await get("PluginSection", undefined, section))?.spec.slot !==
    "secondaryStorage"
  )
    return;
  try {
    const cluster = await get("CamundaCluster", namespace, target.name);
    if (!cluster || cluster.metadata.labels?.[CLAIM_LABEL] !== claimRef.name)
      return;
    return await storageVolumes(namespace, cluster);
  } catch {
    return "unread" as const;
  }
}

/**
 * volumeCapacity limits readings to the lifetime of each mounted claim.
 * If both usage queries fail, only "sizeOnly" means capacity answered.
 */
export async function volumeCapacity(
  namespace: string,
  target: VolumeTarget,
  window: TimeRange,
): Promise<VolumeCapacityAnswer | "sizeOnly" | undefined> {
  if (!target.claims.length) return;
  const live = await list("PersistentVolumeClaim", { namespace }).catch(
    () => undefined,
  );
  if (!live) return "unread";
  const mounted = new Set(target.claims);
  const created = new Map<string, number>();
  for (const { metadata } of live) {
    const name = metadata?.name;
    if (!name || !mounted.has(name)) continue;
    const start = Date.parse(metadata?.creationTimestamp ?? "");
    if (Number.isFinite(start)) created.set(name, start);
  }
  if (!created.size) return;
  const claims = `persistentvolumeclaim=~"${podsPattern([...created.keys()])}"`;
  const thresholds = [...created]
    .map(
      ([name, time]) =>
        `label_replace(vector(${time / 1000}), "persistentvolumeclaim", "${name}", "", "")`,
    )
    .join(" or ");
  function read(stat: "used" | "available" | "capacity") {
    const metric = `kubelet_volume_stats_${stat}_bytes`;
    const aggregate = stat === "available" ? "min" : "max";
    // A scrape target can supply its own namespace. In that case Prometheus
    // moves the namespace of the claim to exported_namespace.
    const direct = `${metric}{namespace="${namespace}", exported_namespace="", ${claims}}`;
    const exported = `${metric}{exported_namespace="${namespace}", ${claims}}`;
    const timestamps = `(timestamp(${direct}) or timestamp(${exported}))`;
    const current = `${timestamps} >= on(persistentvolumeclaim) group_left() (${thresholds})`;
    return promRange(
      `${aggregate} by (persistentvolumeclaim) ((${direct} or ${exported}) and (${current}))`,
      window,
    );
  }
  const [used, free, capacity] = await Promise.all([
    read("used"),
    read("available"),
    read("capacity"),
  ]);
  if (used === "unavailable" && free === "unavailable")
    return capacity === "unavailable" ? "unavailable" : "sizeOnly";
  const failed: NonNullable<VolumeCapacityData["failed"]> = [];
  if (used === "unavailable") failed.push("used");
  if (free === "unavailable") failed.push("available");
  if (capacity === "unavailable") failed.push("capacity");
  function points(series: Series[] | Unavailable, name: string, start: number) {
    if (series === "unavailable") return [];
    return (
      series
        .find((s) => s.name === `persistentvolumeclaim="${name}"`)
        ?.points.filter(([time]) => time >= start) ?? []
    );
  }
  return {
    backend: target.backend,
    shared: target.shared,
    window,
    ...(failed.length > 0 && { failed }),
    volumes: [...created].map(([name, start]) => ({
      name,
      used: points(used, name, start),
      free: points(free, name, start),
      capacity: points(capacity, name, start).find(
        ([t]) => t === window.end,
      )?.[1],
    })),
  };
}
