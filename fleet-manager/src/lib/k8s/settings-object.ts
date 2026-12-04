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

type APIGroup = { preferredVersion?: { version?: string } };
type KubeObject = { metadata?: Record<string, unknown> };

/**
 * readSettingsObject reads the cluster-scoped object ref once, as the user
 * of kc, through the discovery API, so the fleet manager needs no kind of
 * its own for it. It reads the preferred version of the group. It sends no
 * request for a ref that settingsRefusal refuses. It never rejects: each
 * failure is a state of the result.
 */
export async function readSettingsObject(
  ref: SettingsRef,
  kc: KubeConfig = kubeConfig(),
): Promise<SettingsRead> {
  const refusal = settingsRefusal(ref);
  if (refusal) return { ref, state: "refused", reason: refusal };
  const get = <T>(path: string) => getJSON<T>(kc, path, READ_TIMEOUT_MS);
  try {
    const group = await unlessNotFound(get<APIGroup>(`/apis/${ref.group}`));
    const version = group?.preferredVersion?.version;
    if (!version) return { ref, state: "not-installed" };
    const base = `/apis/${ref.group}/${encodeURIComponent(version)}`;
    const discovery = await unlessNotFound(get<APIResourceList>(base));
    const resource = discovery && resourceOf(discovery, ref.kind);
    if (!resource) return { ref, state: "not-installed" };
    if (resource.namespaced) return { ref, state: "namespaced" };
    const object = await unlessNotFound(
      get<KubeObject>(
        `${base}/${encodeURIComponent(resource.name)}/${encodeURIComponent(ref.name)}`,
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
