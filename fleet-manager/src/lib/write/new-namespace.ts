import "server-only";
import type { Environment } from "@/generated/crds/environment";
import { hasRole, type Person } from "@/lib/auth/person";
import { syncedNamespace } from "@/lib/clusters/draft";
import { apiVersionOf, KindMap } from "@/lib/k8s/kinds";
import { ENVIRONMENT_LABEL } from "@/lib/labels";
import { refOf } from "./refs";
import type { ApiError, Change, KubeObject } from "./types";
import { readLive } from "./writer";

/**
 * newNamespaceRefusals gives one Forbidden for each Namespace of change that
 * person cannot write, because the live Environment that its label names
 * does not let the create flow make it: spec.namespaceCreation is not
 * allowed, or the Namespace holds anything besides its name and exactly the
 * labels of syncedNamespace, with a value for each required key. An admin
 * gets none. It throws when it cannot read an Environment.
 */
export async function newNamespaceRefusals(
  person: Person,
  change: Change,
): Promise<ApiError[]> {
  if (hasRole(person, "admin")) return [];
  const refusals: ApiError[] = [];
  for (const object of change.apply) {
    if (object.kind !== "Namespace" || (await fitsEnvironment(object)))
      continue;
    const { name } = object.metadata;
    refusals.push({
      code: "Forbidden",
      message: `The rules of its environment do not allow the new namespace ${name}. Reload the page to see the current rules.`,
      ref: refOf(object),
    });
  }
  return refusals;
}

async function fitsEnvironment(object: KubeObject): Promise<boolean> {
  const { name, labels } = object.metadata;
  if (
    object.apiVersion !== "v1" ||
    Object.keys(object).length > 3 ||
    Object.keys(object.metadata).length > 2 ||
    !isStringMap(labels) ||
    !labels[ENVIRONMENT_LABEL]
  )
    return false;
  const environment = (await readLive({
    apiVersion: apiVersionOf(KindMap.Environment),
    kind: "Environment",
    name: labels[ENVIRONMENT_LABEL],
  })) as Environment | undefined;
  const creation = environment?.spec.namespaceCreation;
  if (!creation?.allowed) return false;
  const choice = { kind: "new" as const, name, labels };
  return (
    syncedNamespace(choice, environment) === choice &&
    (creation.requiredLabelKeys ?? []).every(
      (key) =>
        Object.hasOwn(creation.labels ?? {}, key) ||
        (Object.hasOwn(labels, key) && labels[key]),
    )
  );
}

function isStringMap(value: unknown): value is Record<string, string> {
  return (
    typeof value === "object" &&
    value !== null &&
    !Array.isArray(value) &&
    Object.values(value).every((v) => typeof v === "string")
  );
}
