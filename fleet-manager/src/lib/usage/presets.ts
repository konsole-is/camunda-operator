// This module runs in the browser and on the server.
import type { CamundaCluster } from "@/generated/crds/camundacluster";
import type { Environment } from "@/generated/crds/environment";
import { byCodeUnit } from "@/lib/policy";

/**
 * presetUsage returns, for each preset that a cluster uses, the
 * <namespace>/<name> of each cluster whose spec.presetRef names it, sorted.
 * A preset that no cluster uses has no entry. Usage comes from the presetRef
 * of each cluster (contract 6.5, D16).
 */
export function presetUsage(
  clusters: readonly CamundaCluster[],
): Map<string, string[]> {
  const usage = new Map<string, string[]>();
  for (const cluster of clusters) {
    const preset = cluster.spec.presetRef;
    if (!preset) continue;
    const ref = `${cluster.metadata.namespace ?? ""}/${cluster.metadata.name ?? ""}`;
    const refs = usage.get(preset);
    if (refs) refs.push(ref);
    else usage.set(preset, [ref]);
  }
  for (const refs of usage.values()) refs.sort(byCodeUnit);
  return usage;
}

/** PresetKind is a kind of preset. */
export type PresetKind = "CamundaClusterPreset";

/** PresetUserKind is a kind of object that can name a preset, in the order that presetUsers sorts by. */
export type PresetUserKind = "CamundaCluster" | "CamundaClusterClaim";

/** PresetUser is one object that names a preset. */
export type PresetUser = {
  kind: PresetUserKind;
  namespace: string;
  name: string;
};

type Named = { metadata: { namespace?: string; name?: string } };
type Referring = Named & { spec: { presetRef?: string } };

/** PresetUsageSources holds the lists that presetUsers and the delete guard read, in all namespaces. */
export type PresetUsageSources = {
  clusters: readonly Referring[];
  clusterClaims: readonly Referring[];
  environments: readonly Environment[];
};

const USER_ORDER: readonly PresetUserKind[] = [
  "CamundaCluster",
  "CamundaClusterClaim",
];

// RESOURCE_KIND is the kind that each preset kind is the preset of.
const RESOURCE_KIND: Record<PresetKind, PresetUserKind> = {
  CamundaClusterPreset: "CamundaCluster",
};

/**
 * presetResources returns the clusters whose spec.presetRef is the preset
 * called name of kind. They are sorted by namespace, then name, by code
 * unit. An empty name matches nothing.
 */
export function presetResources(
  kind: PresetKind,
  name: string,
  sources: Pick<PresetUsageSources, "clusters">,
): PresetUser[] {
  if (name === "") return [];
  return sortUsers(namingUsers(RESOURCE_KIND[kind], sources.clusters, name));
}

/**
 * presetUsers returns every object that names the preset called name of
 * kind: the clusters of presetResources and the cluster claims whose
 * spec.presetRef is name. A claim names a preset this way before its
 * cluster exists. Each object is in the list once, sorted by kind in the
 * order of PresetUserKind, then namespace, then name, by code unit. An
 * empty name matches nothing.
 */
export function presetUsers(
  kind: PresetKind,
  name: string,
  sources: Pick<PresetUsageSources, "clusters" | "clusterClaims">,
): PresetUser[] {
  if (name === "") return [];
  return sortUsers([
    ...presetResources(kind, name, sources),
    ...namingUsers("CamundaClusterClaim", sources.clusterClaims, name),
  ]);
}

function namingUsers(
  userKind: PresetUserKind,
  list: readonly Referring[],
  name: string,
): PresetUser[] {
  return list
    .filter((r) => r.spec.presetRef === name)
    .map((r) => ({
      kind: userKind,
      namespace: r.metadata.namespace ?? "",
      name: r.metadata.name ?? "",
    }));
}

function sortUsers(users: PresetUser[]): PresetUser[] {
  const seen = new Set<string>();
  return users
    .filter((u) => {
      const key = `${u.kind}/${u.namespace}/${u.name}`;
      if (seen.has(key)) return false;
      seen.add(key);
      return true;
    })
    .sort(
      (a, b) =>
        USER_ORDER.indexOf(a.kind) - USER_ORDER.indexOf(b.kind) ||
        byCodeUnit(a.namespace, b.namespace) ||
        byCodeUnit(a.name, b.name),
    );
}
