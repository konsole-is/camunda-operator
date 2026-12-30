import type { StorageObject } from "@/lib/clusters/storage-contract";
import { apiVersionOf, KindMap, type Resource } from "@/lib/k8s/kinds";
import { COMPONENT_LABEL } from "@/lib/labels";
import { ownerName } from "@/lib/labels/owner-name";

type Servers = {
  searchServers: readonly Resource<"SearchServer">[];
  databaseServers: readonly Resource<"DatabaseServer">[];
  databaseServerConfigs: readonly Resource<"DatabaseServerConfig">[];
};

/**
 * managedStorage returns the server that publishes the storage contract
 * and the selector of its instance pods. A contract without a live owner
 * has no managed storage, even if a server claims the same contract name.
 */
export function managedStorage(
  storage: StorageObject | undefined,
  servers: Servers,
) {
  if (!storage) return;
  const namespace = storage.metadata.namespace;
  const contract =
    storage.kind === "SearchConfig"
      ? storage
      : servers.databaseServerConfigs.find(
          (c) =>
            c.metadata.namespace === namespace &&
            c.metadata.name === storage.spec.serverRef,
        );
  const owner = contract?.metadata.ownerReferences?.find((r) => r.controller);
  if (!contract || !owner?.uid) return;
  const server =
    storage.kind === "SearchConfig"
      ? servers.searchServers.find(
          (s) =>
            s.metadata.uid === owner.uid &&
            s.spec.searchConfig === contract.metadata.name,
        )
      : servers.databaseServers.find(
          (s) =>
            s.metadata.uid === owner.uid &&
            s.spec.databaseServerConfig === contract.metadata.name,
        );
  if (
    !server ||
    server.metadata.namespace !== namespace ||
    server.metadata.name !== owner.name ||
    server.kind !== owner.kind ||
    owner.apiVersion !== apiVersionOf(KindMap[server.kind])
  )
    return;

  const search = server.kind === "SearchServer";
  const label = search
    ? "camunda.io/search-server"
    : "camunda.io/database-server";
  const component = search ? "elasticsearch" : "postgres";
  return {
    server,
    contract,
    backend: search ? ("Elasticsearch" as const) : ("PostgreSQL" as const),
    selector: `${label}=${ownerName(owner.name)},${COMPONENT_LABEL}=${component}`,
  };
}
