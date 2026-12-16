import "server-only";
import type { ClassSnapshot } from "@/components/setup/database-classes/sources";
import { loadClassPage } from "@/lib/k8s/class-snapshot";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";
import type { SettingsRead } from "@/lib/serverclass/settings-object";

/** loadDatabaseClass reads the first snapshot of the page of the database class called name, as loadClassPage does. */
export async function loadDatabaseClass(
  name: string,
): Promise<{ initial: ClassSnapshot; read?: SettingsRead } | undefined> {
  return loadClassPage(DATABASE_CLASSES, name);
}
