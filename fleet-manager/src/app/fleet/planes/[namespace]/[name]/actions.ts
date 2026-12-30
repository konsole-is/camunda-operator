"use server";

import {
  claimChangeSchema,
  issuesOf,
  previewClaimDelete,
  runChange,
  runClaimDelete,
  runPreview,
} from "@/lib/write/run-change";
import { ENVIRONMENT_LABEL } from "@/lib/labels";
import { runningOfClaim } from "@/lib/planes/components";
import { equalJSON } from "@/lib/policy";
import { releaseErrorsOf, type PlaneClaim } from "@/lib/session/plane";
import { messageOf } from "@/lib/text";
import { liveLists } from "@/lib/write/live-lists";
import { refKey, refOf } from "@/lib/write/refs";
import { readLive } from "@/lib/write/writer";
import type { ApiError, Change, Preview, WriteResult } from "@/lib/write/types";

const KIND = "CamundaManagementClusterClaim";
const editSchema = claimChangeSchema(KIND);

async function checkedEdit(input: Change): Promise<Change | ApiError[]> {
  const parsed = editSchema.safeParse(input);
  if (!parsed.success) return issuesOf(parsed.error);
  const change = parsed.data;
  const ref = refOf(change.apply[0]);
  try {
    const live = (await readLive(ref)) as unknown as PlaneClaim | undefined;
    if (!live)
      return [
        { code: "Stale", message: "The plane claim no longer exists.", ref },
      ];
    const after = change.apply[0] as unknown as PlaneClaim;
    if (
      after.spec.allowVersionDowngrade &&
      !equalJSON(
        after.spec.allowVersionDowngrade,
        live.spec.allowVersionDowngrade,
      )
    )
      return [
        {
          code: "Forbidden",
          message:
            "Confirm a downgrade on the management release rollout page.",
          ref,
        },
      ];
    if (
      live.spec.releaseRef === after.spec.releaseRef &&
      equalJSON(
        runningOfClaim(live.spec.management),
        runningOfClaim(after.spec.management),
      )
    )
      return change;
    if (
      !live.metadata.resourceVersion ||
      change.preconditions?.[refKey(ref)] !== live.metadata.resourceVersion
    )
      return [
        {
          code: "Stale",
          message: "The plane claim changed. Review it again.",
          ref,
        },
      ];
    const data = await liveLists({
      namespaces: "Namespace",
      environments: "Environment",
      planes: "CamundaManagementCluster",
      releases: "CamundaManagementRelease",
      requests: "PluginRequest",
      databaseServers: "DatabaseServer",
    } as const);
    const host = data.namespaces.find((n) => n.metadata?.name === ref.namespace)
      ?.metadata?.labels?.[ENVIRONMENT_LABEL];
    const environment = data.environments.find((e) => e.metadata.name === host);
    const plane = data.planes.find(
      (p) =>
        p.metadata.namespace === ref.namespace && p.metadata.name === ref.name,
    );
    const requests = data.requests.filter(
      (r) =>
        r.metadata.namespace === ref.namespace &&
        r.spec.claimRef.kind === KIND &&
        r.spec.claimRef.name === ref.name,
    );
    const errors = releaseErrorsOf(live.spec, after, {
      ...data,
      environment,
      plane,
      requests,
    });
    if (errors.length)
      return errors.map(({ message }) => ({ code: "Invalid", message, ref }));
    const target =
      after.spec.releaseRef || environment?.spec.managementReleases?.default;
    const release = data.releases.find((r) => r.metadata.name === target);
    if (
      !release?.metadata.resourceVersion ||
      release.metadata.deletionTimestamp
    )
      return [
        {
          code: "Stale",
          message: "The management release is unavailable.",
          ref,
        },
      ];
    return {
      ...change,
      preconditions: {
        ...change.preconditions,
        [refKey({ kind: release.kind, name: target! })]:
          release.metadata.resourceVersion,
      },
    };
  } catch (error) {
    return [
      {
        code: "Unavailable",
        message: `Could not check the plane claim. ${messageOf(error)}`,
        ref,
      },
    ];
  }
}

/** previewPlaneClaimChange is the dry run of a change of one plane claim. */
export async function previewPlaneClaimChange(
  change: Change,
): Promise<Preview> {
  const checked = await checkedEdit(change);
  return Array.isArray(checked)
    ? { objects: [], errors: checked }
    : runPreview(checked, editSchema);
}

/** applyPlaneClaimChange writes a change of one plane claim with the writer of the settings. */
export async function applyPlaneClaimChange(
  change: Change,
): Promise<WriteResult> {
  const checked = await checkedEdit(change);
  return Array.isArray(checked)
    ? { ok: false, errors: checked }
    : runChange(checked, editSchema);
}

/** previewPlaneClaimDelete is the dry run of the delete of one plane claim, as previewClaimDelete of run-change gives it. */
export async function previewPlaneClaimDelete(
  change: Change,
): Promise<Preview> {
  return previewClaimDelete(change, KIND);
}

/** applyPlaneClaimDelete deletes one plane claim with runClaimDelete. */
export async function applyPlaneClaimDelete(
  change: Change,
): Promise<WriteResult> {
  return runClaimDelete(change, KIND);
}
