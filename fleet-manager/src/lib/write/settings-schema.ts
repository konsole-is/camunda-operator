import "server-only";
import type { z } from "zod";
import { adminChangeSchema } from "./run-change";
import type { Change } from "./types";

/**
 * settingsChangeSchema is the schema of a change of the settings kind
 * kind: adminChangeSchema for that kind only, which only updates. The
 * operator creates the settings, and a class can point to them, so the
 * app neither creates nor deletes them.
 */
export function settingsChangeSchema(
  kind: "CloudNativePGSettings" | "ECKSettings",
): z.ZodType<Change> {
  return adminChangeSchema([kind]).refine(
    (c) => !c.create?.length && !c.delete?.length,
    { message: `The change must only update ${kind}.` },
  );
}
