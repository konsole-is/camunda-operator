import "server-only";
import type { KubeConfig } from "@kubernetes/client-node";
import { stringify } from "yaml";
import type { SettingsRef } from "@/lib/databaseservers/classes";
import {
  type APIResourceList,
  type SettingsRead,
  resourceOf,
  settingsRefusal,
} from "@/lib/databaseservers/settings-object";
import { messageOf } from "@/lib/text";
import {
  KubernetesRequestError,
  getJSON,
  kubeConfig,
  unlessNotFound,
} from "./client";

const READ_TIMEOUT_MS = 10_000;

type APIGroup = {
  preferredVersion?: { version?: string };
  versions?: { version?: string }[];
};
type KubeObject = { metadata?: Record<string, unknown> };

/**
 * readSettingsObject reads the cluster-scoped object ref once, as the user
 * of kc, through the discovery API, so the fleet manager needs no kind of
 * its own for it. It sends no request for a ref that settingsRefusal
 * refuses. It gives the state failed when the answers of the API server
 * take longer than timeoutMs in all. It never rejects: each failure is a
 * state of the result.
 */
export async function readSettingsObject(
  ref: SettingsRef,
  kc: KubeConfig = kubeConfig(),
  timeoutMs: number = READ_TIMEOUT_MS,
): Promise<SettingsRead> {
  const refusal = settingsRefusal(ref);
  if (refusal) return { ref, state: "refused", reason: refusal };
  const deadline = Date.now() + timeoutMs;
  const get = <T>(path: string): Promise<T> => {
    const left = deadline - Date.now();
    if (left <= 0) {
      return Promise.reject(
        new Error(`The API server did not answer within ${timeoutMs} ms`),
      );
    }
    return getJSON<T>(kc, path, left);
  };
  try {
    const group = await unlessNotFound(get<APIGroup>(`/apis/${ref.group}`));
    const preferred = group?.preferredVersion?.version;
    const versions = [
      ...(preferred ? [preferred] : []),
      ...(group?.versions ?? [])
        .map((v) => v.version)
        .filter((v): v is string => Boolean(v) && v !== preferred),
    ];
    let found: { base: string; name: string; namespaced: boolean } | undefined;
    for (const version of versions) {
      const base = `/apis/${ref.group}/${encodeURIComponent(version)}`;
      const discovery = await unlessNotFound(get<APIResourceList>(base));
      const resource = discovery && resourceOf(discovery, ref.kind);
      if (resource) {
        found = { base, ...resource };
        break;
      }
    }
    if (!found) return { ref, state: "not-installed" };
    if (found.namespaced) return { ref, state: "namespaced" };
    const object = await unlessNotFound(
      get<KubeObject>(
        `${found.base}/${encodeURIComponent(found.name)}/${encodeURIComponent(ref.name)}`,
      ),
    );
    if (!object) return { ref, state: "missing" };
    const metadata = { ...object.metadata };
    delete metadata.managedFields;
    return {
      ref,
      state: "read",
      yaml: stringify({ ...object, metadata }),
      readAt: new Date().toISOString().replace(/\.\d+Z$/, "Z"),
    };
  } catch (error) {
    if (error instanceof KubernetesRequestError && error.statusCode === 403) {
      return { ref, state: "forbidden" };
    }
    return { ref, state: "failed", message: messageOf(error) };
  }
}
