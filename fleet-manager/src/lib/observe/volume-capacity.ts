import "server-only";
import { serverUseOf } from "@/components/cluster/backups";
import { storageContractOf } from "@/lib/clusters/storage-contract";
import type { Resource } from "@/lib/k8s/kinds";
import { get, list } from "@/lib/k8s/read";
import { CLAIM_LABEL } from "@/lib/labels";
import { managedStorage } from "./managed-storage";
import { promRange } from "./prometheus";
import { podsPattern } from "./queries";
import type {
  Series,
  TimeRange,
  Unavailable,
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
  if (!ref) return;
  const storage = await get(ref.kind, namespace, ref.name);
  if (!storage) return;
  const search = storage.kind === "SearchConfig";
  const managed = managedStorage(storage, {
    searchServers: search ? await list("SearchServer", { namespace }) : [],
    databaseServers: search ? [] : await list("DatabaseServer", { namespace }),
    databaseServerConfigs: search
      ? []
      : await list("DatabaseServerConfig", { namespace }),
  });
  if (!managed) return;
  const pods = await list("Pod", {
    namespace,
    labelSelector: managed.selector,
  });
  const claims = podVolumes(pods);
  if (!claims.length) return;
  const clusters = await list("CamundaCluster", { namespace });
  const otherContracts = new Set(
    clusters
      .filter((c) => c.metadata.name !== cluster.metadata.name)
      .map((c) => c.spec.storage?.[ref.key]),
  );
  let shared = otherContracts.has(ref.name);
  if (
    !shared &&
    storage.kind === "DatabaseConfig" &&
    managed.contract.kind === "DatabaseServerConfig"
  ) {
    const configs = await list("DatabaseConfig", { namespace });
    shared =
      configs.some(
        (c) =>
          c.spec.serverRef === storage.spec.serverRef &&
          (c.spec.databaseName !== storage.spec.databaseName ||
            otherContracts.has(c.metadata.name)),
      ) ||
      serverUseOf(
        { databases: await list("Database") },
        storage,
        managed.contract,
      ).state === "shared";
  }
  return { backend: managed.backend, shared, claims };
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
  const cluster = await get("CamundaCluster", namespace, target.name);
  if (!cluster || cluster.metadata.labels?.[CLAIM_LABEL] !== claimRef.name)
    return;
  return storageVolumes(namespace, cluster);
}

/**
 * volumeCapacity returns one row per mounted claim, even with no readings.
 * It returns unavailable if none of the kubelet queries answered.
 */
export async function volumeCapacity(
  namespace: string,
  target: VolumeTarget,
  window: TimeRange,
): Promise<VolumeCapacityData | Unavailable | undefined> {
  if (!target.claims.length) return;
  const claims = `persistentvolumeclaim=~"${podsPattern(target.claims)}"`;
  function read(stat: "used" | "available" | "capacity") {
    const metric = `kubelet_volume_stats_${stat}_bytes`;
    const aggregate = stat === "available" ? "min" : "max";
    // A scrape target can supply its own namespace. In that case Prometheus
    // moves the namespace of the claim to exported_namespace.
    return promRange(
      `${aggregate} by (persistentvolumeclaim) (${metric}{namespace="${namespace}", exported_namespace="", ${claims}} or ${metric}{exported_namespace="${namespace}", ${claims}})`,
      window,
    );
  }
  const [used, free, capacity] = await Promise.all([
    read("used"),
    read("available"),
    read("capacity"),
  ]);
  if (
    used === "unavailable" &&
    free === "unavailable" &&
    capacity === "unavailable"
  )
    return "unavailable";
  function points(series: Series[] | Unavailable, name: string) {
    if (series === "unavailable") return [];
    return (
      series.find((s) => s.name === `persistentvolumeclaim="${name}"`)
        ?.points ?? []
    );
  }
  return {
    backend: target.backend,
    shared: target.shared,
    window,
    volumes: target.claims.map((name) => ({
      name,
      used: points(used, name),
      free: points(free, name),
      capacity: points(capacity, name).find(([t]) => t === window.end)?.[1],
    })),
  };
}
