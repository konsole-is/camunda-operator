import "server-only";
import { loadSnapshot, type Snapshot } from "@/lib/k8s/snapshot";

const DATABASE_CLASS_KINDS = { classes: "DatabaseServerClass" } as const;

/** DatabaseClassSnapshot is the first snapshot of the database classes list. */
export type DatabaseClassSnapshot = Snapshot<typeof DATABASE_CLASS_KINDS>;

/**
 * loadDatabaseClasses reads the first snapshot of the database classes list,
 * as loadSnapshot does.
 */
export function loadDatabaseClasses(): Promise<DatabaseClassSnapshot> {
  return loadSnapshot(DATABASE_CLASS_KINDS);
}
