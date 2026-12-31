import "server-only";
import { list } from "@/lib/k8s/read";

/**
 * listSecretRefs returns the Secrets of namespace by name, each with the
 * sorted names of its keys, from the cache. It returns no value.
 */
export async function listSecretRefs(
  namespace: string,
): Promise<{ name: string; keys: string[] }[]> {
  const secrets = await list("Secret", { namespace });
  return secrets.map((s) => ({ name: s.metadata.name ?? "", keys: s.keys }));
}

/**
 * listSecretRefsIn returns the Secret refs of each namespace, keyed by
 * namespace. A namespace whose read fails has no entry, so a caller does not
 * take a failed read for a namespace without the Secret.
 */
export async function listSecretRefsIn(
  namespaces: readonly string[],
): Promise<Record<string, { name: string; keys: string[] }[]>> {
  const reads = await Promise.allSettled(namespaces.map(listSecretRefs));
  const byNamespace: Record<string, { name: string; keys: string[] }[]> = {};
  reads.forEach((read, i) => {
    if (read.status === "fulfilled") byNamespace[namespaces[i]] = read.value;
  });
  return byNamespace;
}
