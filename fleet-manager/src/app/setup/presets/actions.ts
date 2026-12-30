"use server";

import { PRESET_SOURCE_KINDS } from "@/components/setup/presets/source-kinds";
import type { Environment } from "@/generated/crds/environment";
import { requireAction } from "@/lib/auth/access";
import {
  PRESET_DELETE_KINDS,
  type PresetKind,
  presetDeleteChecks,
} from "@/lib/usage";
import { type DeleteRule, deleteRefusals } from "@/lib/write/delete-refusals";
import {
  adminChangeSchema,
  runChange,
  runPreview,
} from "@/lib/write/run-change";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

const presetSchema = adminChangeSchema(["CamundaClusterPreset"]);

/** previewPresetChange is the dry run of a create, an update, or a delete of presets, under the rules of applyPresetChange. */
export async function previewPresetChange(change: Change): Promise<Preview> {
  const person = await requireAction("admin");
  const errors = await deleteRefusals(change, presetSchema, presetRule);
  if (errors.length > 0) return { objects: [], errors };
  return runPreview(person, change, presetSchema);
}

/**
 * applyPresetChange writes a create, an update, or a delete of presets with
 * the writer of the settings. It refuses with Forbidden the
 * whole change when presetDeleteChecks blocks the delete of one of its presets:
 * a preset in use or allowed in an environment, with each user named, or a
 * preset whose users cannot be read.
 */
export async function applyPresetChange(change: Change): Promise<WriteResult> {
  const person = await requireAction("admin");
  const errors = await deleteRefusals(change, presetSchema, presetRule);
  if (errors.length > 0) return { ok: false, errors };
  return runChange(person, change, presetSchema);
}

const presetRule: DeleteRule<typeof PRESET_SOURCE_KINDS> = {
  kinds: PRESET_SOURCE_KINDS,
  needs: (ref) => PRESET_DELETE_KINDS[ref.kind as PresetKind],
  blockOf: (lists, unread) => {
    // A Resource is plain JSON, so it differs from its model type only in its
    // timestamps, which presetDeleteChecks does not read.
    const checkOf = presetDeleteChecks(
      {
        ...lists,
        environments: lists.environments as unknown as Environment[],
      },
      unread,
    );
    return (ref) => checkOf(ref.kind as PresetKind, ref.name).block;
  },
};
