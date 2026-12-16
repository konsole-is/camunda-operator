import "server-only";
import type { ClassSnapshot } from "@/components/setup/database-classes/sources";
import { loadClassSnapshot } from "@/lib/k8s/class-snapshot";
import { DATABASE_CLASSES } from "@/lib/serverclass/kinds";

/**
 * loadDatabaseClasses reads the first snapshot of the database class pages,
 * as loadSnapshot does.
 */
export async function loadDatabaseClasses(): Promise<ClassSnapshot> {
  return loadClassSnapshot(DATABASE_CLASSES);
}
