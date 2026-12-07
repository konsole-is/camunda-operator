import "server-only";
import type { ClassSnapshot } from "@/components/setup/database-classes/sources";
import { settingsHref } from "@/lib/databaseservers/classes";
import type { SettingsRead } from "@/lib/databaseservers/settings-object";
import { readSettingsObject } from "@/lib/k8s/settings-object";
import { knownAbsent } from "@/lib/k8s/snapshot";
import { loadDatabaseClasses } from "../load";

/**
 * loadDatabaseClass reads the first snapshot of the page of the class
 * called name. It gives undefined only when the classes were read and none
 * has the name. When the read of the classes failed, it gives the snapshot
 * with its read error and no read. read is the read of the settings object
 * of the class when the fleet manager does not edit that kind, and is unset
 * for a class without settings or with a kind that it edits.
 */
export async function loadDatabaseClass(
  name: string,
): Promise<{ initial: ClassSnapshot; read?: SettingsRead } | undefined> {
  const initial = await loadDatabaseClasses();
  const { classes, readErrors } = initial;
  if (knownAbsent(readErrors, "DatabaseServerClass", classes, name)) {
    return undefined;
  }
  const cls = classes.find((c) => c.metadata.name === name);
  const ref = cls?.spec.parametersRef;
  if (!ref || settingsHref(ref)) return { initial };
  return { initial, read: await readSettingsObject(ref) };
}
