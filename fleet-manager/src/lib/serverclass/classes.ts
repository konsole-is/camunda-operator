// This module runs in the browser and on the server.
import { byCodeUnit } from "@/lib/policy/json";
import type { ServerClassKind } from "./kinds";
import type { ServerClass } from "./state";

/** SettingsRef names the settings object of a class, as spec.parametersRef does. */
export type SettingsRef = { group: string; kind: string; name: string };

/** ServerLike is the part of a server of any kind that the class pages read. */
export type ServerLike = {
  metadata: { name?: string; namespace?: string };
  spec: { class: string };
  status?: {
    conditions?: {
      type: string;
      status: "True" | "False" | "Unknown";
      reason: string;
      message: string;
    }[];
    version?: string;
  };
};

type ClassLike = {
  metadata: { name?: string };
  spec: Pick<ServerClass["spec"], "parametersRef">;
};

/**
 * serversOfClass returns the servers of the class called className, sorted
 * by namespace, then by name.
 */
export function serversOfClass<S extends ServerLike>(
  servers: readonly S[],
  className: string,
): S[] {
  return servers
    .filter((server) => server.spec.class === className)
    .sort(
      (a, b) =>
        byCodeUnit(a.metadata.namespace ?? "", b.metadata.namespace ?? "") ||
        byCodeUnit(a.metadata.name ?? "", b.metadata.name ?? ""),
    );
}

/**
 * classesOfSettings returns the classes whose parametersRef names the
 * object ref, with the same group, kind, and name, sorted by name.
 */
export function classesOfSettings<C extends ClassLike>(
  classes: readonly C[],
  ref: SettingsRef,
): C[] {
  return classes
    .filter((cls) => {
      const own = cls.spec.parametersRef;
      return (
        own?.group === ref.group &&
        own.kind === ref.kind &&
        own.name === ref.name
      );
    })
    .sort((a, b) => byCodeUnit(a.metadata.name ?? "", b.metadata.name ?? ""));
}

/** classesHref returns the path of the list of the classes of kind. */
export function classesHref(kind: ServerClassKind): string {
  return `/setup/${kind.classesSlug}`;
}

/**
 * settingsHref returns the path of the editor of the settings object ref,
 * outside the paths of the class pages, so no class name can take it.
 * Only the settings kind of kind, in its group, has an editor, so any
 * other ref gives undefined.
 */
export function settingsHref(
  kind: ServerClassKind,
  ref: SettingsRef,
): string | undefined {
  if (ref.group !== kind.settings.group || ref.kind !== kind.settings.kind)
    return undefined;
  return `/setup/${kind.settingsSlug}/${kind.settings.kind}/${encodeURIComponent(ref.name)}`;
}
