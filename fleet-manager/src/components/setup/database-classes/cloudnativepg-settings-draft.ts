import type { Toleration } from "@/components/fleet/scheduling-editor";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import {
  type ParameterRow,
  parameterRowError,
  parametersError,
} from "@/lib/databaseservers/parameters";
import { byCodeUnit } from "@/lib/policy";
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

type Spec = CloudNativePGSettings["spec"];
type Scheduling = NonNullable<Spec["scheduling"]>;

/**
 * CloudNativePGSettingsDraft is the spec of one CloudNativePGSettings as
 * the editor holds it, one field for each control of the editor. An empty
 * string is not set. podMonitorEnabled is false also while the settings do
 * not set enabled. parameters keeps the rows as the user typed them, so a
 * row without a name or a name in two rows stays until
 * cloudNativePGDraftErrors reports it.
 */
export type CloudNativePGSettingsDraft = {
  imageRepository: string;
  storageClassMode: StorageClassMode;
  storageClassName: string;
  walStorageSize?: string;
  tolerations?: Toleration[];
  nodeAffinity?: Scheduling["nodeAffinity"];
  podAffinity?: Scheduling["podAffinity"];
  podAntiAffinity?: Scheduling["podAntiAffinity"];
  topologySpreadConstraints?: Scheduling["topologySpreadConstraints"];
  podLabels?: Record<string, string>;
  podAnnotations?: Record<string, string>;
  podMonitorEnabled: boolean;
  podMonitorLabels?: Record<string, string>;
  podMonitorAnnotations?: Record<string, string>;
  podMonitorInterval: string;
  baseBackupSchedule: string;
  parameters: ParameterRow[];
};

// CONTROLS holds each control of the editor. cloudNativePGSpecOf writes a
// path of the spec only through its control.
const CONTROLS: readonly Control<CloudNativePGSettingsDraft>[] = [
  {
    draft: ["imageRepository"],
    path: ["imageRepository"],
    value: (d) => d.imageRepository || undefined,
  },
  {
    draft: ["storageClassMode", "storageClassName"],
    path: ["storageClassName"],
    value: (d) => storageClassOf(d.storageClassMode, d.storageClassName),
  },
  {
    draft: ["walStorageSize"],
    path: ["walStorageSize"],
    value: (d) => d.walStorageSize || undefined,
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
    draft: ["podMonitorEnabled"],
    path: ["monitoring", "podMonitor", "enabled"],
    value: (d) => d.podMonitorEnabled,
  },
  {
    draft: ["podMonitorLabels"],
    path: ["monitoring", "podMonitor", "labels"],
    value: (d) => filledMap(d.podMonitorLabels),
  },
  {
    draft: ["podMonitorAnnotations"],
    path: ["monitoring", "podMonitor", "annotations"],
    value: (d) => filledMap(d.podMonitorAnnotations),
  },
  {
    draft: ["podMonitorInterval"],
    path: ["monitoring", "podMonitor", "interval"],
    value: (d) => d.podMonitorInterval || undefined,
  },
  {
    draft: ["baseBackupSchedule"],
    path: ["archive", "baseBackupSchedule"],
    value: (d) => d.baseBackupSchedule.trim() || undefined,
  },
  {
    draft: ["parameters"],
    path: ["parameters"],
    value: (d) =>
      d.parameters.length > 0
        ? Object.fromEntries(d.parameters.map((p) => [p.name, p.value]))
        : undefined,
  },
];

// The Pattern of PodMonitorSpec.Interval in api/v1/workload_types.go.
const INTERVAL =
  /^(0|(([0-9]+)y)?(([0-9]+)w)?(([0-9]+)d)?(([0-9]+)h)?(([0-9]+)m)?(([0-9]+)s)?(([0-9]+)ms)?)$/;

// The descriptors of BaseBackupSchedule in
// api/providers/v1/cloudnativepgsettings_types.go.
const DESCRIPTOR =
  /^@((year|annual|month|week|dai|hour)ly|midnight|every (\d{1,6}(\.\d{1,6})?[hms])+)$/;

/**
 * cloudNativePGDraftOf returns the draft of settings, with the parameters
 * sorted by name, or an empty draft without settings.
 */
export function cloudNativePGDraftOf(
  settings: CloudNativePGSettings | undefined,
): CloudNativePGSettingsDraft {
  const spec: Spec = settings?.spec ?? {};
  const monitor = spec.monitoring?.podMonitor;
  return {
    imageRepository: spec.imageRepository ?? "",
    storageClassMode: storageClassModeOf(spec.storageClassName),
    storageClassName: spec.storageClassName ?? "",
    walStorageSize:
      spec.walStorageSize === undefined
        ? undefined
        : String(spec.walStorageSize),
    tolerations: structuredClone(spec.scheduling?.tolerations),
    nodeAffinity: structuredClone(spec.scheduling?.nodeAffinity),
    podAffinity: structuredClone(spec.scheduling?.podAffinity),
    podAntiAffinity: structuredClone(spec.scheduling?.podAntiAffinity),
    topologySpreadConstraints: structuredClone(
      spec.scheduling?.topologySpreadConstraints,
    ),
    podLabels: copyMap(spec.podLabels),
    podAnnotations: copyMap(spec.podAnnotations),
    podMonitorEnabled: monitor?.enabled ?? false,
    podMonitorLabels: copyMap(monitor?.labels),
    podMonitorAnnotations: copyMap(monitor?.annotations),
    podMonitorInterval: monitor?.interval ?? "",
    baseBackupSchedule: spec.archive?.baseBackupSchedule ?? "",
    parameters: Object.entries(spec.parameters ?? {})
      .map(([name, value]) => ({ name, value }))
      .sort((a, b) => byCodeUnit(a.name, b.name)),
  };
}

/**
 * cloudNativePGSpecOf returns the spec that a save of draft writes over
 * base, by one rule at every depth: a field whose control draft leaves as
 * cloudNativePGDraftOf gave it stays as base holds it, also inside a block
 * whose other field changed. A field whose control the user changed takes
 * the value of draft, and a field that the user cleared is absent. So a
 * draft without an edit gives base. The schedule is written without its
 * outer spaces. A field of base that no control edits stays.
 */
export function cloudNativePGSpecOf(
  base: Spec,
  draft: CloudNativePGSettingsDraft,
): Spec {
  const start = cloudNativePGDraftOf({ spec: base } as CloudNativePGSettings);
  return specFromControls(base, draft, start, CONTROLS);
}

/**
 * cloudNativePGScheduleError returns why value is not a base backup
 * schedule of CloudNativePG, or undefined. An empty value is not an error:
 * the API server then sets its default. A five-field value gets its own
 * message, because CloudNativePG reads its first field as seconds. The dry
 * run of the review checks the bounds of each field.
 */
export function cloudNativePGScheduleError(value: string): string | undefined {
  const text = value.trim();
  if (text === "") return undefined;
  if (text.startsWith("@"))
    return DESCRIPTOR.test(text)
      ? undefined
      : "Use a descriptor such as @daily or @every 1h30m.";
  const fields = text.split(/\s+/).length;
  if (fields === 6) return undefined;
  if (fields === 5)
    return "The schedule has five fields. CloudNativePG reads the first field as seconds, so the backup runs at another time. Add the seconds first, as in 0 0 2 * * *.";
  return "Use six fields, with the seconds first, as in 0 0 2 * * *, or a descriptor such as @daily.";
}

/**
 * cloudNativePGDraftErrors returns one error for each rule that draft
 * breaks, with the spec path of the field: a named StorageClass without a
 * name, the base backup schedule (cloudNativePGScheduleError), the
 * PodMonitor interval, each parameter row at spec.parameters.<row>, counted
 * from 0, and the parameters as one map at spec.parameters. The editors of
 * the other fields report their own errors. The dry run of the review
 * checks the rules again.
 */
export function cloudNativePGDraftErrors(
  draft: CloudNativePGSettingsDraft,
): ValidationError[] {
  const errors: ValidationError[] = [];
  if (draft.storageClassMode === "named" && draft.storageClassName === "")
    errors.push({
      path: "spec.storageClassName",
      message: "Enter the name of the StorageClass.",
    });
  const schedule = cloudNativePGScheduleError(draft.baseBackupSchedule);
  if (schedule)
    errors.push({ path: "spec.archive.baseBackupSchedule", message: schedule });
  if (draft.podMonitorInterval && !INTERVAL.test(draft.podMonitorInterval))
    errors.push({
      path: "spec.monitoring.podMonitor.interval",
      message: "Use a Prometheus duration such as 30s or 1m30s.",
    });
  draft.parameters.forEach((row, index) => {
    const message = parameterRowError(row);
    if (message) errors.push({ path: `spec.parameters.${index}`, message });
  });
  const map = parametersError(draft.parameters);
  if (map) errors.push({ path: "spec.parameters", message: map });
  return errors;
}

/**
 * cloudNativePGUpdateChange applies base with the spec of
 * cloudNativePGSpecOf, with the resourceVersion of base as its
 * precondition, and without force. It keeps the labels and the annotations
 * of base, without the last applied file of kubectl.
 */
export function cloudNativePGUpdateChange(
  base: CloudNativePGSettings,
  draft: CloudNativePGSettingsDraft,
): Change {
  return settingsUpdateChange(
    "CloudNativePGSettings",
    base,
    cloudNativePGSpecOf(base.spec, draft),
    `Change the CloudNativePG settings ${base.metadata.name ?? ""}`,
  );
}
