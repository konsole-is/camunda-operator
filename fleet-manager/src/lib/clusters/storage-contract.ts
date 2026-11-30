// This module runs in the browser and on the server.
import type { Resource } from "@/lib/k8s/kinds";

/**
 * StorageContract names the storage contract of a cluster: the SearchConfig
 * or the DatabaseConfig in the namespace of the cluster.
 */
export type StorageContract = {
  kind: "SearchConfig" | "DatabaseConfig";
  name: string;
};

/** StorageObject is a contract that spec.storage of a cluster can name. */
export type StorageObject =
  Resource<"SearchConfig"> | Resource<"DatabaseConfig">;

/**
 * storageContractOf returns the contract that spec.storage names, or
 * undefined when it names none. The API server refuses a spec.storage that
 * names both, so search comes first only for an object that it did not
 * check.
 */
export function storageContractOf(spec: {
  storage?: { database?: string; search?: string };
}): StorageContract | undefined {
  const { search, database } = spec.storage ?? {};
  if (search) return { kind: "SearchConfig", name: search };
  if (database) return { kind: "DatabaseConfig", name: database };
  return undefined;
}

/**
 * storageTypeOf returns the type of the storage that spec.storage names:
 * elasticsearch for a SearchConfig, rdbms for a DatabaseConfig, and
 * undefined when it names none.
 */
export function storageTypeOf(spec: {
  storage?: { database?: string; search?: string };
}): "elasticsearch" | "rdbms" | undefined {
  const contract = storageContractOf(spec);
  if (!contract) return undefined;
  return contract.kind === "SearchConfig" ? "elasticsearch" : "rdbms";
}
