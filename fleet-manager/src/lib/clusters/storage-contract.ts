// This module runs in the browser and on the server.
import type { Resource } from "@/lib/k8s/kinds";

// StorageContract is the contract that spec.storage of a cluster names, in
// the namespace of the cluster. key is the field of spec.storage that names
// it, and type is the type of the storage.
type StorageContract =
  | { key: "search"; kind: "SearchConfig"; type: "elasticsearch"; name: string }
  | { key: "database"; kind: "DatabaseConfig"; type: "rdbms"; name: string };

const SEARCH = {
  key: "search",
  kind: "SearchConfig",
  type: "elasticsearch",
} as const;
const DATABASE = {
  key: "database",
  kind: "DatabaseConfig",
  type: "rdbms",
} as const;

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
  if (search) return { ...SEARCH, name: search };
  if (database) return { ...DATABASE, name: database };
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
  return storageContractOf(spec)?.type;
}

/** StorageOutputFailure says why the text of a storage output names no contract. */
export type StorageOutputFailure =
  "NotJSON" | "NotAnObject" | "NoContract" | "TwoContracts" | "NotAName";

/**
 * parseStorageOutput reads the text of the storage output of a
 * secondaryStorage section. The text is a JSON object with one key, search
 * or database, whose value is the name of the contract. Other keys do not
 * count. It returns the contract, or the failure with a message.
 */
export function parseStorageOutput(
  text: string,
):
  | { contract: StorageContract }
  | { failure: StorageOutputFailure; message: string } {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    return { failure: "NotJSON", message: "the value is not JSON" };
  }
  if (typeof value !== "object" || value === null || Array.isArray(value))
    return {
      failure: "NotAnObject",
      message: "the value is not a JSON object",
    };
  const keys = (["search", "database"] as const).filter((k) =>
    Object.hasOwn(value, k),
  );
  if (keys.length === 0)
    return {
      failure: "NoContract",
      message: "the value names neither search nor database",
    };
  if (keys.length > 1)
    return {
      failure: "TwoContracts",
      message: "the value names both search and database",
    };
  const [key] = keys;
  const name = (value as Record<string, unknown>)[key];
  if (typeof name !== "string" || name === "")
    return { failure: "NotAName", message: `the ${key} value is not a name` };
  return { contract: { ...(key === "search" ? SEARCH : DATABASE), name } };
}
