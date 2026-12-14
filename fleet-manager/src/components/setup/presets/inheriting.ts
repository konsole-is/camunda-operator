import type { ConditionLike } from "@/components/fleet/status";
import { clusterFields } from "@/lib/fields";
import type { KindName, Resource } from "@/lib/k8s/kinds";
import type { ReadError } from "@/lib/k8s/unread";
import { CLAIM_LABEL } from "@/lib/labels";
import { mergeCluster } from "@/lib/merge";
import { byCodeUnit, environmentNameOf } from "@/lib/policy";
import { type PresetKind, presetResources } from "@/lib/usage";
import type { PresetObject } from "./kinds";
import { cannotSet } from "./merge-rules";
import type { PresetSources } from "./sources";

/** OwnField is a field that a resource sets over its preset. filledBy is the label of the section whose slot fills it. */
export type OwnField = { path: string; filledBy?: string };

/**
 * InheritingRow is one cluster that inherits a preset. environment is the
 * display name, else the name, of the Environment of its namespace. href is
 * the path of the cluster page.
 */
export type InheritingRow = {
  kind: "CamundaCluster";
  namespace: string;
  name: string;
  environment?: string;
  ownFields: OwnField[];
  ready?: ConditionLike;
  href: string;
};

/**
 * inheritingRows returns the clusters whose spec.presetRef names preset,
 * in the order of presetResources. Own fields are the fields that a
 * cluster sets over the preset, and each field that a slot of a section
 * that its claim selects fills. A field that a
 * preset cannot set is not an own field. Paths start below spec and are
 * sorted by code unit.
 */
export function inheritingRows(
  preset: PresetObject,
  sources: PresetSources,
): InheritingRow[] {
  const kind = preset.kind as PresetKind;
  const blocked = cannotSet(kind);
  return presetResources(kind, preset.metadata.name ?? "", sources).flatMap(
    (user) => {
      const object = sources.clusters.find(
        (o) =>
          (o.metadata.namespace ?? "") === user.namespace &&
          o.metadata.name === user.name,
      );
      if (object === undefined) return [];
      const own = ownFields(preset, object, sources);
      const ready = object.status?.conditions?.find((c) => c.type === "Ready");
      const namespace = sources.namespaces.find(
        (n) => n.metadata?.name === user.namespace,
      );
      const envName =
        namespace && environmentNameOf(namespace, sources.environments);
      const environment = sources.environments.find(
        (e) => e.metadata.name === envName,
      );
      return [
        {
          kind: "CamundaCluster",
          namespace: user.namespace,
          name: user.name,
          ...(environment && {
            environment:
              environment.spec.displayName || (environment.metadata.name ?? ""),
          }),
          ownFields: [...own]
            .filter(([path]) => !blocked.some((b) => isAtOrUnder(path, b)))
            .sort(([a], [b]) => byCodeUnit(a, b))
            .map(([path, filledBy]) => ({
              path,
              ...(filledBy !== undefined && { filledBy }),
            })),
          ...(ready && { ready }),
          href: `/fleet/clusters/${encodeURIComponent(user.namespace)}/${encodeURIComponent(user.name)}`,
        },
      ];
    },
  );
}

const INHERITING_KIND: Record<PresetKind, InheritingRow["kind"]> = {
  CamundaClusterPreset: "CamundaCluster",
};

/**
 * inheritingUnread returns the kind of the resources that inherit a preset
 * of kind when it is in errors (not read) or stale (not current), else
 * an empty list. inheritingRows does not know the users then.
 */
export function inheritingUnread(
  kind: PresetKind,
  errors: readonly ReadError[],
  stale: readonly KindName[],
): KindName[] {
  const inheriting = INHERITING_KIND[kind];
  return stale.includes(inheriting) || errors.some((e) => e.kind === inheriting)
    ? [inheriting]
    : [];
}

// ownFields maps each own field path, below spec, to the label of the
// section that fills it, or undefined.
function ownFields(
  preset: PresetObject,
  cluster: Resource<"CamundaCluster">,
  sources: PresetSources,
): Map<string, string | undefined> {
  const own = new Map<string, string | undefined>();
  const merged = mergeCluster(preset.spec, undefined, cluster.spec);
  for (const [path, layer] of Object.entries(merged.source))
    if (layer === "overrides") own.set(belowSpec(path), undefined);
  const claimName = cluster.metadata.labels?.[CLAIM_LABEL];
  const claim = sources.clusterClaims.find(
    (c) =>
      c.metadata.namespace === cluster.metadata.namespace &&
      c.metadata.name === claimName,
  );
  for (const field of clusterFields({
    cluster,
    merged,
    claim,
    sections: sources.sections,
    registrations: sources.registrations,
  })) {
    if (
      field.state.kind === "filled" &&
      field.target.kind === "CamundaCluster"
    ) {
      const path = belowSpec(field.path);
      for (const key of own.keys()) if (isAtOrUnder(key, path)) own.delete(key);
      own.set(path, field.state.sectionLabel);
    }
  }
  return own;
}

function belowSpec(path: string): string {
  return path.startsWith("spec.") ? path.slice("spec.".length) : path;
}

function isAtOrUnder(path: string, parent: string): boolean {
  return (
    path === parent ||
    path.startsWith(`${parent}.`) ||
    path.startsWith(`${parent}[`)
  );
}
