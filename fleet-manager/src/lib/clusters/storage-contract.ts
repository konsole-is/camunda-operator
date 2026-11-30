// This module runs in the browser and on the server.
import type { Resource } from "@/lib/k8s/kinds";

// StorageContract is the contract that spec.storage of a cluster names, in
// the namespace of the cluster. key is the field of spec.storage that names
// it.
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
 * secondaryStorage section. The text is a JSON object that names one
 * contract by the key search or database. Other keys do not count. It
 * returns the contract, or the failure with a message.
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
  // The claim controller sorts the keys (slotField.value of
  // pkg/claimpolicy) and decodes the text into v1.ClusterStorage with
  // encoding/json: a key matches its field without regard to case, the last
  // match wins, null leaves the field as it is, and "" unsets it.
  const object = value as Record<string, unknown>;
  const names: Partial<Record<"search" | "database", string>> = {};
  for (const field of Object.keys(object).sort()) {
    const key = storageKeyOf(field);
    const name = object[field];
    if (key === undefined || name === null) continue;
    if (typeof name !== "string")
      return { failure: "NotAName", message: `the ${key} value is not a name` };
    names[key] = name;
  }
  const found = (["search", "database"] as const).flatMap((key) => {
    const name = names[key];
    return name ? [{ key, name }] : [];
  });
  if (found.length === 0)
    return {
      failure: "NoContract",
      message: "the value names neither search nor database",
    };
  if (found.length > 1)
    return {
      failure: "TwoContracts",
      message: "the value names both search and database",
    };
  const [{ key, name }] = found;
  return { contract: { ...(key === "search" ? SEARCH : DATABASE), name } };
}

/**
 * storageOutputNames returns each contract that the text of a storage output
 * names under a key that matches search or database without regard to case,
 * also when parseStorageOutput refuses the text. It returns none for a text
 * that is not a JSON object.
 */
export function storageOutputNames(
  text: string,
): { kind: "SearchConfig" | "DatabaseConfig"; name: string }[] {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    return [];
  }
  if (typeof value !== "object" || value === null || Array.isArray(value))
    return [];
  return Object.entries(value).flatMap(([field, name]) => {
    const key = storageKeyOf(field);
    if (key === undefined || typeof name !== "string" || name === "") return [];
    return [{ kind: key === "search" ? SEARCH.kind : DATABASE.kind, name }];
  });
}

// storageKeyOf folds case as encoding/json does, where the long s (U+017F)
// matches s.
function storageKeyOf(field: string): "search" | "database" | undefined {
  const folded = field.replaceAll("\u017f", "s").toLowerCase();
  return folded === "search" || folded === "database" ? folded : undefined;
}
