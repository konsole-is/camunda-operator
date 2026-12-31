import type { Toleration } from "@/components/fleet/scheduling-editor";
import type { ECKSettings } from "@/generated/crds/ecksettings";
import type { ValidationError } from "@/lib/schema";
import type { Change } from "@/lib/write/types";
import {
  type Control,
  copyMap,
  filledMap,
  settingsUpdateChange,
  specFromControls,
  type StorageClassMode,
  storageClassModeOf,
  storageClassOf,
} from "../server-classes/settings-draft";

type Spec = ECKSettings["spec"];
type Scheduling = NonNullable<Spec["scheduling"]>;

/** KeystoreEntry is one key of a Secret and the keystore entry that it becomes. */
export type KeystoreEntry = { key: string; path: string };

/**
 * SecureSettingsRow is one keystore Secret as the editor holds it, with its
 * entries in the order of the settings. One key can name more than one
 * entry. Without entries, ECK loads every key of the Secret under its own
 * name.
 */
export type SecureSettingsRow = {
  secretName: string;
  entries: KeystoreEntry[];
};

/**
 * EXTRA_ENV_SCHEMA is the schema that the editor checks extraEnv against.
 * It refuses only values that the CRD refuses. The review's dry run checks
 * the rest.
 */
// hack/tsfielddocs keeps no full schema of extraEnv: the field of the claim
// has a rule that the field of the backup dump lacks, so the two differ.
export const EXTRA_ENV_SCHEMA = {
  type: "array",
  items: {
    type: "object",
    required: ["name"],
    properties: { name: { type: "string" } },
  },
};

/**
 * ECKSettingsDraft is the spec of one ECKSettings as the editor holds it,
 * one field for each control of the editor. An empty string is not set.
 * serviceMonitorEnabled is false also while the settings do not set
 * enabled. The storageClassName counts only in the mode "named".
 */
export type ECKSettingsDraft = {
  storageClassMode: StorageClassMode;
  storageClassName: string;
  whenDeleted: "" | "Delete" | "Retain";
  tolerations?: Toleration[];
  nodeAffinity?: Scheduling["nodeAffinity"];
  podAffinity?: Scheduling["podAffinity"];
  podAntiAffinity?: Scheduling["podAntiAffinity"];
  topologySpreadConstraints?: Scheduling["topologySpreadConstraints"];
  podLabels?: Record<string, string>;
  podAnnotations?: Record<string, string>;
  serviceMonitorEnabled: boolean;
  serviceMonitorLabels?: Record<string, string>;
  serviceMonitorAnnotations?: Record<string, string>;
  exporterImage: string;
  extraEnv?: Spec["extraEnv"];
  extraEnvFrom?: Spec["extraEnvFrom"];
  secureSettings: SecureSettingsRow[];
};

// CONTROLS holds each control of the editor. eckSpecOf writes a path of the
// spec only through its control.
const CONTROLS: readonly Control<ECKSettingsDraft>[] = [
  {
    draft: ["storageClassMode", "storageClassName"],
    path: ["storageClassName"],
    value: (d) => storageClassOf(d.storageClassMode, d.storageClassName),
  },
  {
    // The policy has no field but whenDeleted, so Not set removes it.
    draft: ["whenDeleted"],
    path: ["persistentVolumeClaimRetentionPolicy"],
    value: (d) => (d.whenDeleted ? { whenDeleted: d.whenDeleted } : undefined),
  },
  {
    draft: ["tolerations"],
    path: ["scheduling", "tolerations"],
    value: (d) => (d.tolerations?.length ? d.tolerations : undefined),
  },
  {
    draft: ["nodeAffinity"],
    path: ["scheduling", "nodeAffinity"],
    value: (d) => d.nodeAffinity,
  },
  {
    draft: ["podAffinity"],
    path: ["scheduling", "podAffinity"],
    value: (d) => d.podAffinity,
  },
  {
    // An empty map turns the default rule off, so it is a value.
    draft: ["podAntiAffinity"],
    path: ["scheduling", "podAntiAffinity"],
    value: (d) => d.podAntiAffinity,
  },
  {
    draft: ["topologySpreadConstraints"],
    path: ["scheduling", "topologySpreadConstraints"],
    value: (d) =>
      d.topologySpreadConstraints?.length
        ? d.topologySpreadConstraints
        : undefined,
  },
  {
    draft: ["podLabels"],
    path: ["podLabels"],
    value: (d) => filledMap(d.podLabels),
  },
  {
    draft: ["podAnnotations"],
    path: ["podAnnotations"],
    value: (d) => filledMap(d.podAnnotations),
  },
  {
    draft: ["serviceMonitorEnabled"],
    path: ["monitoring", "serviceMonitor", "enabled"],
    value: (d) => d.serviceMonitorEnabled,
  },
  {
    draft: ["serviceMonitorLabels"],
    path: ["monitoring", "serviceMonitor", "labels"],
    value: (d) => filledMap(d.serviceMonitorLabels),
  },
  {
    draft: ["serviceMonitorAnnotations"],
    path: ["monitoring", "serviceMonitor", "annotations"],
    value: (d) => filledMap(d.serviceMonitorAnnotations),
  },
  {
    draft: ["exporterImage"],
    path: ["monitoring", "exporter", "image"],
    value: (d) => d.exporterImage || undefined,
  },
  {
    draft: ["extraEnv"],
    path: ["extraEnv"],
    value: (d) => (d.extraEnv?.length ? d.extraEnv : undefined),
  },
  {
    draft: ["extraEnvFrom"],
    path: ["extraEnvFrom"],
    value: (d) => (d.extraEnvFrom?.length ? d.extraEnvFrom : undefined),
  },
  {
    draft: ["secureSettings"],
    path: ["secureSettings"],
    value: (d) =>
      d.secureSettings.length > 0
        ? d.secureSettings.map(secureSettingsSource)
        : undefined,
  },
];

function secureSettingsSource(
  row: SecureSettingsRow,
): NonNullable<Spec["secureSettings"]>[number] {
  return {
    secretName: row.secretName,
    ...(row.entries.length > 0 && {
      entries: row.entries.map(({ key, path }) => ({ key, path })),
    }),
  };
}

/** eckDraftOf returns the draft of settings, or an empty draft without settings. */
export function eckDraftOf(
  settings: ECKSettings | undefined,
): ECKSettingsDraft {
  const spec: Spec = settings?.spec ?? {};
  const monitor = spec.monitoring?.serviceMonitor;
  return {
    storageClassMode: storageClassModeOf(spec.storageClassName),
    storageClassName: spec.storageClassName ?? "",
    whenDeleted: spec.persistentVolumeClaimRetentionPolicy?.whenDeleted ?? "",
    tolerations: structuredClone(spec.scheduling?.tolerations),
    nodeAffinity: structuredClone(spec.scheduling?.nodeAffinity),
    podAffinity: structuredClone(spec.scheduling?.podAffinity),
    podAntiAffinity: structuredClone(spec.scheduling?.podAntiAffinity),
    topologySpreadConstraints: structuredClone(
      spec.scheduling?.topologySpreadConstraints,
    ),
    podLabels: copyMap(spec.podLabels),
    podAnnotations: copyMap(spec.podAnnotations),
    serviceMonitorEnabled: monitor?.enabled ?? false,
    serviceMonitorLabels: copyMap(monitor?.labels),
    serviceMonitorAnnotations: copyMap(monitor?.annotations),
    exporterImage: spec.monitoring?.exporter?.image ?? "",
    extraEnv: structuredClone(spec.extraEnv),
    extraEnvFrom: structuredClone(spec.extraEnvFrom),
    secureSettings: (spec.secureSettings ?? []).map((source) => ({
      secretName: source.secretName,
      entries: (source.entries ?? []).map(({ key, path }) => ({ key, path })),
    })),
  };
}

/**
 * eckSpecOf returns the spec that a save of draft writes over base: a field
 * whose control the user did not change stays as base holds it, at every
 * depth, and a field that the user cleared is absent. So a draft without an
 * edit gives base. A field of base that no control edits, such as
 * monitoring.exporter.resources, stays.
 */
export function eckSpecOf(base: Spec, draft: ECKSettingsDraft): Spec {
  return specFromControls(
    base,
    draft,
    eckDraftOf({ spec: base } as ECKSettings),
    CONTROLS,
  );
}

/**
 * eckDraftErrors returns one error for each rule that draft breaks, with
 * the spec path of the field: a named StorageClass without a name, and for
 * each keystore row, counted from 0, a row without a Secret name and a row
 * with an entry that lacks its key or its keystore entry. The editors of
 * the other fields report their own errors. The dry run of the review
 * checks the rules again.
 */
export function eckDraftErrors(draft: ECKSettingsDraft): ValidationError[] {
  const errors: ValidationError[] = [];
  if (draft.storageClassMode === "named" && draft.storageClassName === "")
    errors.push({
      path: "spec.storageClassName",
      message: "Enter the name of the StorageClass.",
    });
  draft.secureSettings.forEach((row, index) => {
    if (row.secretName.trim() === "")
      errors.push({
        path: `spec.secureSettings.${index}.secretName`,
        message: "Enter the name of the Secret.",
      });
    if (row.entries.some((e) => e.key.trim() === "" || e.path.trim() === ""))
      errors.push({
        path: `spec.secureSettings.${index}.entries`,
        message: "Enter the key and the keystore entry of each entry.",
      });
  });
  return errors;
}

/**
 * eckUpdateChange applies base with the spec of eckSpecOf, with the
 * resourceVersion of base as its precondition, as settingsUpdateChange
 * does.
 */
export function eckUpdateChange(
  base: ECKSettings,
  draft: ECKSettingsDraft,
): Change {
  return settingsUpdateChange(
    "ECKSettings",
    base,
    eckSpecOf(base.spec, draft),
    `Change the ECK settings ${base.metadata.name ?? ""}`,
  );
}

/**
 * eckRestartNote says which changes restart the Elasticsearch nodes of the
 * servers of the classes, and that the StorageClass changes no server whose
 * ECK resource exists. servers is the number of those servers, or undefined
 * while the servers are not read.
 */
export function eckRestartNote(servers: number | undefined): string {
  const note =
    "A change in Scheduling, Pods, Environment, or Keystore restarts the Elasticsearch nodes of each server of these classes. ECK restarts one node at a time. A change in Monitoring, or in what happens to the volumes when a server is deleted, restarts no node. A new StorageClass reaches only a server whose ECK resource does not exist yet.";
  if (servers === undefined) return note;
  return `${note} ${servers === 1 ? "1 server uses" : `${servers} servers use`} them now.`;
}
