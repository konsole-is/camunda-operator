import "server-only";
import type { ClassSnapshot } from "@/components/setup/database-classes/sources";
import { settingsHref } from "@/lib/databaseservers/classes";
import type { SettingsRead } from "@/lib/databaseservers/settings-object";
import { get } from "@/lib/k8s/read";
import { readSettingsObject } from "@/lib/k8s/settings-object";
import { loadDatabaseClasses } from "../load";

/**
 * loadDatabaseClass reads the first snapshot of the page of the class
 * called name, or undefined when the class does not exist. read is the
 * read of its settings object when the fleet manager does not edit that
 * kind, and is unset for a class without settings or with a kind that it
 * edits.
 */
export async function loadDatabaseClass(
  name: string,
): Promise<{ initial: ClassSnapshot; read?: SettingsRead } | undefined> {
  const [cls, initial] = await Promise.all([
    get("DatabaseServerClass", undefined, name),
    loadDatabaseClasses(),
  ]);
  if (!cls) return undefined;
  const ref = cls.spec.parametersRef;
  if (!ref || settingsHref(ref)) return { initial };
  return { initial, read: await readSettingsObject(ref) };
}
