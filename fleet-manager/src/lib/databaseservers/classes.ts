// This module runs in the browser and on the server.
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import { byCodeUnit } from "@/lib/policy/json";

/** KNOWN_SETTINGS_KIND is the settings kind that the fleet manager can edit. */
export const KNOWN_SETTINGS_KIND = "CloudNativePGSettings";

/** KNOWN_SETTINGS_GROUP is the API group of KNOWN_SETTINGS_KIND. */
export const KNOWN_SETTINGS_GROUP = "providers.camunda.io";

/** SettingsRef names the settings object of a class, as spec.parametersRef does. */
export type SettingsRef = { group: string; kind: string; name: string };

type ServerLike = {
  metadata: { name?: string; namespace?: string };
  spec: { class: string };
};

type ClassLike = {
  metadata: { name?: string };
  spec: Pick<DatabaseServerClass["spec"], "parametersRef">;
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

/** CLASSES_SLUG is the first segment under /setup of the list and the pages of the classes. */
export const CLASSES_SLUG = "database-classes";

/** CLASSES_HREF is the path of the list of the classes. */
export const CLASSES_HREF = `/setup/${CLASSES_SLUG}`;

/** CLASS_SETTINGS_SLUG is the first segment under /setup of the editor of a settings object. */
export const CLASS_SETTINGS_SLUG = "database-class-settings";

/**
 * settingsHref returns the path of the editor of the settings object ref,
 * outside the paths of the class pages, so no class name can take it.
 * Only a CloudNativePGSettings of providers.camunda.io has an editor, so
 * any other ref gives undefined.
 */
export function settingsHref(ref: SettingsRef): string | undefined {
  if (ref.group !== KNOWN_SETTINGS_GROUP || ref.kind !== KNOWN_SETTINGS_KIND)
    return undefined;
  return `/setup/${CLASS_SETTINGS_SLUG}/${KNOWN_SETTINGS_KIND}/${encodeURIComponent(ref.name)}`;
}
