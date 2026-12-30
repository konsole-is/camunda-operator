"use server";

import { requireAction } from "@/lib/auth/access";
import {
  claimChangeSchema,
  previewClaimDelete,
  runChange,
  runClaimDelete,
  runPreview,
} from "@/lib/write/run-change";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

const KIND = "CamundaManagementClusterClaim";

/** previewPlaneClaimChange is the dry run of a change of one plane claim. */
export async function previewPlaneClaimChange(
  change: Change,
): Promise<Preview> {
  const person = await requireAction("cluster-manager");
  return runPreview(person, change, claimChangeSchema(KIND));
}

/** applyPlaneClaimChange writes a change of one plane claim with the writer of the settings. */
export async function applyPlaneClaimChange(
  change: Change,
): Promise<WriteResult> {
  const person = await requireAction("cluster-manager");
  return runChange(person, change, claimChangeSchema(KIND));
}

/** previewPlaneClaimDelete is the dry run of the delete of one plane claim, as previewClaimDelete of run-change gives it. */
export async function previewPlaneClaimDelete(
  change: Change,
): Promise<Preview> {
  const person = await requireAction("cluster-manager");
  return previewClaimDelete(person, change, KIND);
}

/** applyPlaneClaimDelete deletes one plane claim with runClaimDelete. */
export async function applyPlaneClaimDelete(
  change: Change,
): Promise<WriteResult> {
  const person = await requireAction("cluster-manager");
  return runClaimDelete(person, change, KIND);
}
