"use server";

import {
  APPS,
  SOURCE_KINDS,
  USAGE_KINDS,
} from "@/components/setup/management-releases/model";
import {
  moveRequest,
  planMove,
  rolloutRows,
} from "@/components/setup/management-releases/rollout";
import { requireAction } from "@/lib/auth/access";
import { equalJSON } from "@/lib/policy";
import { messageOf } from "@/lib/text";
import { deleteRefusalText, managementReleaseDeleteBlock } from "@/lib/usage";
import { refKey, refOf } from "@/lib/write/refs";
import {
  adminChangeSchema,
  changeSchema,
  issuesOf,
  runChange,
  runPreview,
} from "@/lib/write/run-change";
import type { ApiError, Change, Preview, WriteResult } from "@/lib/write/types";
import { liveLists } from "@/lib/write/live-lists";

const releaseSchema = adminChangeSchema(["CamundaManagementRelease"]);
const moveSchema = changeSchema.refine(
  (c) =>
    c.apply.length > 0 &&
    c.apply.every(
      (o) => o.kind === "CamundaManagementClusterClaim" && o.metadata.namespace,
    ) &&
    c.delete === undefined &&
    c.create === undefined &&
    c.force === undefined &&
    c.directOnly === undefined &&
    c.keep === undefined,
  { message: "A rollout changes only management plane claims." },
);

async function releaseErrors(change: Change): Promise<ApiError[]> {
  const parsed = releaseSchema.safeParse(change);
  if (!parsed.success) return issuesOf(parsed.error);
  if (!parsed.data.delete?.length) return [];
  try {
    const live = await liveLists(USAGE_KINDS);
    return parsed.data.delete.flatMap((ref): ApiError[] => {
      const block = managementReleaseDeleteBlock(ref.name, live, []);
      return block
        ? [{ code: "Forbidden", message: deleteRefusalText(block), ref }]
        : [];
    });
  } catch (error) {
    return [
      {
        code: "Unavailable",
        message: `Could not read the users of the management release. ${messageOf(error)}`,
      },
    ];
  }
}

export async function previewManagementReleaseChange(
  change: Change,
): Promise<Preview> {
  const person = await requireAction("admin");
  const errors = await releaseErrors(change);
  return errors.length
    ? { objects: [], errors }
    : runPreview(person, change, releaseSchema);
}

export async function applyManagementReleaseChange(
  change: Change,
): Promise<WriteResult> {
  const person = await requireAction("admin");
  const errors = await releaseErrors(change);
  return errors.length
    ? { ok: false, errors }
    : runChange(person, change, releaseSchema);
}

async function checkedMove(input: Change): Promise<Change | ApiError[]> {
  const parsed = moveSchema.safeParse(input);
  if (!parsed.success) return issuesOf(parsed.error);
  const change = parsed.data;
  const prefix = "CamundaManagementRelease//";
  const targets = Object.keys(change.preconditions ?? {}).filter((key) =>
    key.startsWith(prefix),
  );
  if (targets.length !== 1)
    return [{ code: "Invalid", message: "Select one management release." }];
  try {
    const data = await liveLists(SOURCE_KINDS);
    const name = targets[0].slice(prefix.length);
    const release = data.releases.find((r) => r.metadata.name === name);
    if (!release)
      return [
        {
          code: "Stale",
          message: "The target management release is gone.",
          ref: {
            apiVersion: "core.camunda.io/v1",
            kind: "CamundaManagementRelease",
            name,
          },
        },
      ];
    const rows = rolloutRows(release, data);
    const picked = [];
    for (const object of change.apply) {
      const ref = refOf(object);
      const row = rows.find((r) => r.key === `${ref.namespace}/${ref.name}`);
      if (!row?.action)
        return [
          {
            code: "Stale",
            message: row?.reason ?? "The management plane is gone.",
            ref,
          },
        ];
      const removals = change.remove?.[refKey(ref)] ?? [];
      const previous = row.claim?.spec.allowVersionDowngrade?.versions;
      const obsolete = APPS.filter(
        (app) =>
          row.action === "downgrade" && previous?.[app] && !row.target[app],
      ).map((app) => `spec.allowVersionDowngrade.versions.${app}`);
      if (removals.some((path) => !obsolete.includes(path)))
        return [
          {
            code: "Invalid",
            message:
              "Only obsolete versions in the previous downgrade confirmation can be removed.",
            ref,
          },
        ];
      picked.push(row);
    }
    const expected = planMove(picked, picked[0].action === "downgrade");
    if (!expected)
      return [
        {
          code: "Invalid",
          message:
            "Move each plane once and confirm each downgrade separately.",
        },
      ];
    if (!equalJSON(expected.preconditions, change.preconditions))
      return [
        {
          code: "Stale",
          message:
            "The management release, a plane or a claim changed. Review the move again.",
        },
      ];
    if (!equalJSON(moveRequest(expected).apply, change.apply))
      return [
        {
          code: "Invalid",
          message:
            "A move can change only the release and its exact downgrade confirmation.",
        },
      ];
    return { ...change, apply: expected.apply };
  } catch (error) {
    return [
      {
        code: "Unavailable",
        message: `Could not check the move. ${messageOf(error)}`,
      },
    ];
  }
}

export async function previewManagementMove(change: Change): Promise<Preview> {
  const person = await requireAction("admin");
  const checked = await checkedMove(change);
  return Array.isArray(checked)
    ? { objects: [], errors: checked }
    : runPreview(person, checked, moveSchema);
}

/** Recheck every selection before passing the whole batch to the direct or Git writer. */
export async function applyManagementMove(
  change: Change,
): Promise<WriteResult> {
  const person = await requireAction("admin");
  const checked = await checkedMove(change);
  return Array.isArray(checked)
    ? { ok: false, errors: checked }
    : runChange(person, checked, moveSchema);
}
