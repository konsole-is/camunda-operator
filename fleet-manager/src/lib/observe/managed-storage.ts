import type { StorageObject } from "@/lib/clusters/storage-contract";
import { apiVersionOf, KindMap, type Resource } from "@/lib/k8s/kinds";
import { COMPONENT_LABEL, isDNSLabel } from "@/lib/labels";
import { ownerName } from "@/lib/labels/owner-name";

type Servers = {
  searchServers: readonly Resource<"SearchServer">[];
  databaseServers: readonly Resource<"DatabaseServer">[];
};

export function blockedFromStorage(cluster: Resource<"CamundaCluster">) {
  const reason = cluster.status?.conditions?.find(
    (c) => c.type === "Ready",
  )?.reason;
  return reason === "StorageAlreadyAttached" || reason === "WaitingForHandover";
}

/** storagePublisher identifies the controller of the search or database server contract. */
export function storagePublisher(
  storage: StorageObject | undefined,
  databaseServerConfigs: readonly Resource<"DatabaseServerConfig">[],
) {
  if (!storage) return;
  const namespace = storage.metadata.namespace;
  const contract =
    storage.kind === "SearchConfig"
      ? storage
      : databaseServerConfigs.find(
          (c) =>
            c.metadata.namespace === namespace &&
            c.metadata.name === storage.spec.serverRef,
        );
  const owner = contract?.metadata.ownerReferences?.find((r) => r.controller);
  if (!contract || !owner?.uid) return;
  const kind =
    contract.kind === "SearchConfig" ? "SearchServer" : "DatabaseServer";
  if (owner.kind !== kind || owner.apiVersion !== apiVersionOf(KindMap[kind]))
    return;
  return { contract, owner };
}

/**
 * managedStorage returns the server that publishes the storage contract
 * and the selector of its instance pods. A contract without a live owner
 * has no managed storage, even if a server claims the same contract name.
 */
export function managedStorage(
  publisher: ReturnType<typeof storagePublisher>,
  servers: Servers,
) {
  if (!publisher) return;
  const { contract, owner } = publisher;
  const namespace = contract.metadata.namespace;
  const server =
    contract.kind === "SearchConfig"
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
    server.kind !== owner.kind ||
    server.metadata.name !== owner.name
  )
    return;

  const name = ownerName(owner.name);
  if (contract.kind === "SearchConfig") {
    return {
      server,
      contract,
      backend: "Elasticsearch" as const,
      selector: `camunda.io/search-server=${name},${COMPONENT_LABEL}=elasticsearch`,
    };
  }
  // During recovery both CloudNativePG clusters carry the server labels.
  // The published read-write host identifies the one serving clients.
  const suffix = `-rw.${namespace}.svc`;
  const host = contract.spec.host;
  if (!host?.endsWith(suffix)) return;
  const cluster = host.slice(0, -suffix.length);
  if (!isDNSLabel(cluster)) return;
  return {
    server,
    contract,
    backend: "PostgreSQL" as const,
    selector: `camunda.io/database-server=${name},${COMPONENT_LABEL}=postgres,cnpg.io/cluster=${cluster}`,
  };
}
