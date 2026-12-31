import "server-only";
import { apiVersionOf, KindMap, type KindName } from "@/lib/k8s/kinds";
import { existsError } from "./errors";
import { refOf } from "./refs";
import type { ApiError, Change, KubeObject, ObjectRef } from "./types";
import { firstExisting } from "./writer";

const MADE_BY: Partial<Record<string, KindName>> = {
  CamundaClusterClaim: "CamundaCluster",
  CamundaManagementClusterClaim: "CamundaManagementCluster",
};

/**
 * takenNameRefusals gives existsError for each claim of change that does not
 * exist yet while a cluster or a management plane has its name. The operator
 * lets a new claim take over such an object, and then the fleet manager can
 * change and delete it. It throws when a read fails.
 */
export async function takenNameRefusals(change: Change): Promise<ApiError[]> {
  const found = await Promise.all(change.apply.map(takenBy));
  return found.flatMap((ref) => (ref ? [existsError(ref)] : []));
}

async function takenBy(claim: KubeObject): Promise<ObjectRef | undefined> {
  const kind = MADE_BY[claim.kind];
  if (kind === undefined) return undefined;
  const own = refOf(claim);
  const made = { ...own, kind, apiVersion: apiVersionOf(KindMap[kind]) };
  const first = await firstExisting([own, made]);
  return first === made ? made : undefined;
}
