import "server-only";
import { KindMap, apiVersionOf, type KindName } from "@/lib/k8s/kinds";
import type { Snapshot } from "@/lib/k8s/snapshot";
import { listObjects } from "./writer";

/** liveLists reads directly from the API for a write. Kubernetes leaves kind
 * and apiVersion off list items, so restore them before checking ownership. */
export async function liveLists<T extends Record<string, KindName>>(
  kinds: T,
): Promise<Omit<Snapshot<T>, "readErrors">> {
  const lists = await Promise.all(
    Object.entries(kinds).map(async ([key, kind]) => [
      key,
      (await listObjects(kind)).map((item) => ({
        ...item,
        apiVersion: apiVersionOf(KindMap[kind]),
        kind,
      })),
    ]),
  );
  return Object.fromEntries(lists) as Omit<Snapshot<T>, "readErrors">;
}
