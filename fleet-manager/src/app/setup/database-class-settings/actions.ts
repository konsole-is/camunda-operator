"use server";

import {
  adminChangeSchema,
  runChange,
  runPreview,
} from "@/lib/write/run-change";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

// The operator creates the settings, and a class can point to them, so the
// app only updates them.
const settingsSchema = adminChangeSchema(["CloudNativePGSettings"]).refine(
  (c) => !c.create?.length && !c.delete?.length,
  { message: "The change must only update CloudNativePGSettings." },
);

/** previewSettingsChange is the dry run of a change of CloudNativePGSettings, under the rules of applySettingsChange. */
export async function previewSettingsChange(change: Change): Promise<Preview> {
  return runPreview(change, settingsSchema);
}

/**
 * applySettingsChange writes a change of CloudNativePGSettings with the
 * writer of the settings. It refuses a change that writes another kind, a
 * create, a delete, and an update without a resourceVersion precondition.
 * It takes a field of another tool only through the take-over lists of the
 * change.
 */
export async function applySettingsChange(
  change: Change,
): Promise<WriteResult> {
  return runChange(change, settingsSchema);
}
