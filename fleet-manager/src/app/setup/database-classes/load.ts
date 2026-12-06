import "server-only";
import { CLASS_SOURCE_KINDS } from "@/components/setup/database-classes/source-kinds";
import type { ClassSnapshot } from "@/components/setup/database-classes/sources";
import { loadSnapshot } from "@/lib/k8s/snapshot";

/**
 * loadDatabaseClasses reads the first snapshot of the database class pages,
 * as loadSnapshot does.
 */
export async function loadDatabaseClasses(): Promise<ClassSnapshot> {
  // A Resource is plain JSON, so it differs from its model type only in its
  // timestamps, which the class pages only check for being set.
  return (await loadSnapshot(CLASS_SOURCE_KINDS)) as unknown as ClassSnapshot;
}
