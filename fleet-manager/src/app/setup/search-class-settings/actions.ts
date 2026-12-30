"use server";

import { requireAction } from "@/lib/auth/access";
import { runChange, runPreview } from "@/lib/write/run-change";
import { settingsChangeSchema } from "@/lib/write/settings-schema";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

/** previewSettingsChange is the dry run of a change of ECKSettings, under the rules of applySettingsChange. */
export async function previewSettingsChange(change: Change): Promise<Preview> {
  const person = await requireAction("admin");
  return runPreview(person, change, settingsChangeSchema("ECKSettings"));
}

/**
 * applySettingsChange writes a change of ECKSettings with the writer of the
 * settings. It refuses a change that writes another kind, a create, a
 * delete, and an update without a resourceVersion precondition. It takes a
 * field of another tool only through the take-over lists of the change.
 */
export async function applySettingsChange(
  change: Change,
): Promise<WriteResult> {
  const person = await requireAction("admin");
  return runChange(person, change, settingsChangeSchema("ECKSettings"));
}
