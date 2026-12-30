"use server";

import type { V1Namespace } from "@kubernetes/client-node";
import { requireAction } from "@/lib/auth/access";
import { environmentDeleteBlock } from "@/lib/usage";
import { type DeleteRule, deleteRefusals } from "@/lib/write/delete-refusals";
import {
  adminChangeSchema,
  namespaceLabelChangeSchema,
  runChange,
  runPreview,
} from "@/lib/write/run-change";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

const environmentSchema = adminChangeSchema(["Environment"]);

/** previewEnvironmentChange is the dry run of a create, an update, or a delete of an Environment, under the rules of applyEnvironmentChange. */
export async function previewEnvironmentChange(
  change: Change,
): Promise<Preview> {
  const person = await requireAction("admin");
  const errors = await deleteRefusals(
    change,
    environmentSchema,
    environmentRule,
  );
  if (errors.length > 0) return { objects: [], errors };
  return runPreview(person, change, environmentSchema);
}

/**
 * applyEnvironmentChange writes a create, an update, or a delete of an
 * Environment with the writer of the settings. It refuses with Forbidden
 * the whole change when environmentDeleteBlock blocks the delete of one of
 * its environments: an environment that a namespace carries, with each
 * namespace named, or any environment while the namespaces cannot be read.
 */
export async function applyEnvironmentChange(
  change: Change,
): Promise<WriteResult> {
  const person = await requireAction("admin");
  const errors = await deleteRefusals(
    change,
    environmentSchema,
    environmentRule,
  );
  if (errors.length > 0) return { ok: false, errors };
  return runChange(person, change, environmentSchema);
}

/** previewNamespaceLabel is the dry run of the environment label of one namespace. */
export async function previewNamespaceLabel(change: Change): Promise<Preview> {
  const person = await requireAction("admin");
  return runPreview(person, change, namespaceLabelChangeSchema);
}

/** applyNamespaceLabel sets the environment label of one namespace on the cluster, also in Git mode. */
export async function applyNamespaceLabel(
  change: Change,
): Promise<WriteResult> {
  const person = await requireAction("admin");
  return runChange(person, change, namespaceLabelChangeSchema);
}

const ENVIRONMENT_DELETE_KINDS = { namespaces: "Namespace" } as const;

const environmentRule: DeleteRule<typeof ENVIRONMENT_DELETE_KINDS> = {
  kinds: ENVIRONMENT_DELETE_KINDS,
  needs: () => ["Namespace"],
  // A Resource is plain JSON, so it differs from its model type only in its
  // timestamps, which environmentDeleteBlock does not read.
  blockOf: (lists, unread) => (ref) =>
    environmentDeleteBlock(
      ref.name,
      lists.namespaces as unknown as V1Namespace[],
      unread,
    ),
};
