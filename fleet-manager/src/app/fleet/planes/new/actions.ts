"use server";

import { requireAction } from "@/lib/auth/access";
import {
  createChangeSchema,
  createClaim,
  runPreview,
} from "@/lib/write/run-change";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

/** previewPlaneCreate is the dry run of the create change of a plane. */
export async function previewPlaneCreate(change: Change): Promise<Preview> {
  const person = await requireAction("cluster-manager");
  return runPreview(person, change, createChangeSchema);
}

/** createPlane writes the create change of a plane with the writer of the settings. */
export async function createPlane(change: Change): Promise<WriteResult> {
  const person = await requireAction("cluster-manager");
  return createClaim(person, change);
}
