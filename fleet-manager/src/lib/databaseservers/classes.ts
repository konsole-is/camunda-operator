// This module runs in the browser and on the server.
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import { byCodeUnit } from "@/lib/policy/json";

/** NOT_ACCEPTED_TEXT is the state of a class whose status has no Accepted condition. */
export const NOT_ACCEPTED_TEXT = "No controller accepted the class";

/** MISSING_CLASS_TEXT is the state of a class that does not exist. */
export const MISSING_CLASS_TEXT = "The class does not exist";

/**
 * ClassState is what a page says about a DatabaseServerClass. accepted is
 * true only while the Accepted condition of the class is True. text is
 * "Accepted", the message of the condition (else its reason) when it is not
 * True, NOT_ACCEPTED_TEXT without the condition, and MISSING_CLASS_TEXT
 * without a class.
 */
export type ClassState = { accepted: boolean; text: string };

/** classState returns the state of cls, a DatabaseServerClass or its model. */
export function classState(
  cls: Pick<DatabaseServerClass, "status"> | undefined,
): ClassState {
  if (!cls) return { accepted: false, text: MISSING_CLASS_TEXT };
  const condition = cls.status?.conditions?.find((c) => c.type === "Accepted");
  if (!condition) return { accepted: false, text: NOT_ACCEPTED_TEXT };
  if (condition.status === "True") return { accepted: true, text: "Accepted" };
  return { accepted: false, text: condition.message || condition.reason };
}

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
