// This module runs in the browser and on the server.
import type { V1Namespace } from "@kubernetes/client-node";
import type { Environment } from "@/generated/crds/environment";
import { byCodeUnit, environmentOf } from "@/lib/policy";
import { allowedIn } from "./environments";

/** ReleaseUser is an object that names a release in spec.releaseRef. */
export type ReleaseUser = {
  metadata: { namespace?: string; name?: string };
  spec?: { releaseRef?: string; version?: string };
};

/** ReleaseUsageSources holds the objects of each kind that can use a release. */
export type ReleaseUsageSources = {
  clusters: readonly ReleaseUser[];
  elasticsearchClusters: readonly ReleaseUser[];
  searchServers: readonly ReleaseUser[];
  databaseServers: readonly ReleaseUser[];
  claims: readonly ReleaseUser[];
};

/** ReleaseUsage holds the <namespace>/<name> of each user of one release, by kind, sorted by code unit. */
export type ReleaseUsage = {
  clusters: string[];
  elasticsearchClusters: string[];
  searchServers: string[];
  databaseServers: string[];
  claims: string[];
};

/**
 * releaseUsage returns the objects of each kind whose spec.releaseRef names
 * release. A CamundaClusterClaim counts, so a release has a user before the
 * cluster of a new claim exists. An empty release name matches nothing.
 */
export function releaseUsage(
  release: string,
  sources: ReleaseUsageSources,
): ReleaseUsage {
  return {
    clusters: usersOf(release, sources.clusters),
    elasticsearchClusters: usersOf(release, sources.elasticsearchClusters),
    searchServers: usersOf(release, sources.searchServers),
    databaseServers: usersOf(release, sources.databaseServers),
    claims: usersOf(release, sources.claims),
  };
}

/** OwnVersionServers holds the <namespace>/<name> of each server of one release that sets its own version, by kind, sorted by code unit. */
export type OwnVersionServers = Pick<
  ReleaseUsage,
  "searchServers" | "databaseServers"
>;

/**
 * ownVersionServers returns the search servers and database servers of
 * release that set spec.version. Their own version wins over the release.
 */
export function ownVersionServers(
  release: string,
  sources: Pick<ReleaseUsageSources, "searchServers" | "databaseServers">,
): OwnVersionServers {
  const pinned = (servers: readonly ReleaseUser[]) =>
    usersOf(
      release,
      servers.filter((server) => (server.spec?.version ?? "") !== ""),
    );
  return {
    searchServers: pinned(sources.searchServers),
    databaseServers: pinned(sources.databaseServers),
  };
}

function usersOf(release: string, objects: readonly ReleaseUser[]): string[] {
  return release === ""
    ? []
    : objects
        .filter((object) => object.spec?.releaseRef === release)
        .map(
          (object) =>
            `${object.metadata.namespace ?? ""}/${object.metadata.name ?? ""}`,
        )
        .sort(byCodeUnit);
}

/**
 * releaseSecretNamespaces returns the namespaces whose Secrets an env entry
 * of release can name, distinct and sorted. They are the namespaces of its
 * clusters, Elasticsearch clusters, and claims. Search servers and database
 * servers read no env entry, so their namespaces do not count. A release
 * without such a user gives the namespaces of the Environments that allow
 * it, which is empty when none allows it.
 */
export function releaseSecretNamespaces(
  release: string,
  sources: ReleaseUsageSources & {
    environments: readonly Environment[];
    namespaces: readonly V1Namespace[];
  },
): string[] {
  const usage = releaseUsage(release, sources);
  let names = [
    ...usage.clusters,
    ...usage.elasticsearchClusters,
    ...usage.claims,
  ].map((ref) => ref.slice(0, ref.indexOf("/")));
  if (names.length === 0) {
    const allowing = new Set(
      allowedIn(sources.environments, "CamundaRelease", release),
    );
    names = sources.namespaces
      .filter((namespace) => {
        const name = environmentOf(namespace, sources.environments).environment
          ?.metadata.name;
        return name !== undefined && allowing.has(name);
      })
      .map((namespace) => namespace.metadata?.name ?? "");
  }
  return [...new Set(names)].sort(byCodeUnit);
}
