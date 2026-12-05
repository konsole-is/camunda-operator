import type { Toleration } from "@/components/fleet/scheduling-editor";
import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import {
  type ParameterRow,
  parameterRowError,
  parametersError,
} from "@/lib/databaseservers/parameters";
import { apiVersionOf, KindMap } from "@/lib/k8s/kinds";
import { LAST_APPLIED_ANNOTATION } from "@/lib/labels";
import { byCodeUnit, equalJSON } from "@/lib/policy";
import type { ValidationError } from "@/lib/schema";
import { refKey } from "@/lib/write/refs";
import type { Change, KubeObject } from "@/lib/write/types";

const KIND = "CloudNativePGSettings";
const API_VERSION = apiVersionOf(KindMap[KIND]);

type Spec = CloudNativePGSettings["spec"];

/**
 * StorageClassMode says which storageClassName the settings hold: none
 * ("default"), an empty one ("none"), or the name in the draft ("named").
 * The storageClassName of the draft counts only in the mode "named".
 */
export type StorageClassMode = "default" | "none" | "named";
type Scheduling = NonNullable<Spec["scheduling"]>;

/**
 * SettingsDraft is the spec of one CloudNativePGSettings as the editor
 * holds it, one field for each control of the editor. An empty string is
 * not set. podMonitorEnabled is false also while the settings do not set
 * enabled. parameters keeps the rows as the user typed them, so a row
 * without a name or a name in two rows stays until draftErrors reports it.
 */
export type SettingsDraft = {
  imageRepository: string;
  storageClassMode: StorageClassMode;
  storageClassName: string;
  walStorageSize?: string;
  tolerations?: Toleration[];
  nodeAffinity?: Scheduling["nodeAffinity"];
  podAffinity?: Scheduling["podAffinity"];
  podLabels?: Record<string, string>;
  podAnnotations?: Record<string, string>;
  podMonitorEnabled: boolean;
  podMonitorLabels?: Record<string, string>;
  podMonitorAnnotations?: Record<string, string>;
  podMonitorInterval: string;
  baseBackupSchedule: string;
  parameters: ParameterRow[];
};

// Control is one control of the editor: the fields of the draft that it
// edits, the path in the spec that it writes, and the value that it writes
// there, undefined when the user cleared it.
type Control = {
  draft: readonly (keyof SettingsDraft)[];
  path: readonly string[];
  value: (draft: SettingsDraft) => unknown;
};

// CONTROLS holds each control of the editor. specOf writes a path of the
// spec only through its control.
const CONTROLS: readonly Control[] = [
  {
    draft: ["imageRepository"],
    path: ["imageRepository"],
    value: (d) => d.imageRepository || undefined,
  },
  {
    draft: ["storageClassMode", "storageClassName"],
    path: ["storageClassName"],
    value: storageClassOf,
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
    draft: ["podLabels"],
    path: ["podLabels"],
    value: (d) => filled(d.podLabels),
  },
  {
    draft: ["podAnnotations"],
    path: ["podAnnotations"],
    value: (d) => filled(d.podAnnotations),
  },
  {
    draft: ["podMonitorEnabled"],
    path: ["monitoring", "podMonitor", "enabled"],
    value: (d) => d.podMonitorEnabled,
  },
  {
    draft: ["podMonitorLabels"],
    path: ["monitoring", "podMonitor", "labels"],
    value: (d) => filled(d.podMonitorLabels),
  },
  {
    draft: ["podMonitorAnnotations"],
    path: ["monitoring", "podMonitor", "annotations"],
    value: (d) => filled(d.podMonitorAnnotations),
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
 * draftOf returns the draft of settings, with the parameters sorted by
 * name, or an empty draft without settings.
 */
export function draftOf(
  settings: CloudNativePGSettings | undefined,
): SettingsDraft {
  const spec: Spec = settings?.spec ?? {};
  const monitor = spec.monitoring?.podMonitor;
  return {
    imageRepository: spec.imageRepository ?? "",
    storageClassMode:
      spec.storageClassName === undefined
        ? "default"
        : spec.storageClassName === ""
          ? "none"
          : "named",
    storageClassName: spec.storageClassName ?? "",
    walStorageSize:
      spec.walStorageSize === undefined
        ? undefined
        : String(spec.walStorageSize),
    tolerations: structuredClone(spec.scheduling?.tolerations),
    nodeAffinity: structuredClone(spec.scheduling?.nodeAffinity),
    podAffinity: structuredClone(spec.scheduling?.podAffinity),
    podLabels: copy(spec.podLabels),
    podAnnotations: copy(spec.podAnnotations),
    podMonitorEnabled: monitor?.enabled ?? false,
    podMonitorLabels: copy(monitor?.labels),
    podMonitorAnnotations: copy(monitor?.annotations),
    podMonitorInterval: monitor?.interval ?? "",
    baseBackupSchedule: spec.archive?.baseBackupSchedule ?? "",
    parameters: Object.entries(spec.parameters ?? {})
      .map(([name, value]) => ({ name, value }))
      .sort((a, b) => byCodeUnit(a.name, b.name)),
  };
}

/**
 * specOf returns the spec that a save of draft writes over base, by one
 * rule at every depth: a field whose control draft leaves as draftOf gave
 * it stays as base holds it, also inside a block whose other field changed.
 * A field whose control the user changed takes the value of draft, and a
 * field that the user cleared is absent. So a draft without an edit gives
 * base. The schedule is written without its outer spaces. A field of base
 * that no control edits stays.
 */
export function specOf(base: Spec, draft: SettingsDraft): Spec {
  const start = draftOf({ spec: base } as CloudNativePGSettings);
  const spec = structuredClone(base) as Record<string, unknown>;
  for (const control of CONTROLS) {
    if (control.draft.every((k) => equalJSON(draft[k], start[k]))) continue;
    setAt(spec, control.path, control.value(draft));
  }
  return spec as Spec;
}

// setAt sets the field at path of object to value, and removes it for an
// undefined value. It adds the blocks above the field only to set a value.
function setAt(
  object: Record<string, unknown>,
  path: readonly string[],
  value: unknown,
): void {
  let at = object;
  for (const step of path.slice(0, -1)) {
    const next = at[step];
    if (typeof next !== "object" || next === null || Array.isArray(next)) {
      if (value === undefined) return;
      at[step] = {};
    }
    at = at[step] as Record<string, unknown>;
  }
  const last = path[path.length - 1];
  if (value === undefined) delete at[last];
  else at[last] = value;
}

function storageClassOf(draft: SettingsDraft): string | undefined {
  return { default: undefined, none: "", named: draft.storageClassName }[
    draft.storageClassMode
  ];
}

/**
 * scheduleError returns why value is not a base backup schedule of
 * CloudNativePG, or undefined. An empty value is not an error: the API
 * server then sets its default. A five-field value gets its own message,
 * because CloudNativePG reads its first field as seconds. The dry run of
 * the review checks the bounds of each field.
 */
export function scheduleError(value: string): string | undefined {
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
 * draftErrors returns one error for each rule that draft breaks, with the
 * spec path of the field: a named StorageClass without a name, the base
 * backup schedule (scheduleError), the PodMonitor interval, each parameter row at spec.parameters.<row>, counted
 * from 0, and the parameters as one map at spec.parameters. The editors of
 * the other fields report their own errors. The dry run of the review
 * checks the rules again.
 */
export function draftErrors(draft: SettingsDraft): ValidationError[] {
  const errors: ValidationError[] = [];
  if (draft.storageClassMode === "named" && draft.storageClassName === "")
    errors.push({
      path: "spec.storageClassName",
      message: "Enter the name of the StorageClass.",
    });
  const schedule = scheduleError(draft.baseBackupSchedule);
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

/** changeCount counts the top-level fields of the spec that differ between before and after. */
export function changeCount(before: Spec, after: Spec): number {
  const a = before as Record<string, unknown>;
  const b = after as Record<string, unknown>;
  const keys = new Set([...Object.keys(a), ...Object.keys(b)]);
  return [...keys].filter((k) => !equalJSON(a[k], b[k])).length;
}

/**
 * updateChange applies base with the spec of specOf, with the
 * resourceVersion of base as its precondition, and without force. It keeps
 * the labels and the annotations of base, without the last applied file of
 * kubectl.
 */
export function updateChange(
  base: CloudNativePGSettings,
  draft: SettingsDraft,
): Change {
  const name = base.metadata.name ?? "";
  const { labels, annotations, resourceVersion } = base.metadata;
  const kept = Object.fromEntries(
    Object.entries(annotations ?? {}).filter(
      ([key]) => key !== LAST_APPLIED_ANNOTATION,
    ),
  );
  const object: KubeObject = {
    apiVersion: API_VERSION,
    kind: KIND,
    metadata: {
      name,
      ...(labels && { labels }),
      ...(Object.keys(kept).length > 0 && { annotations: kept }),
    },
    spec: specOf(base.spec, draft),
  };
  return {
    intent: `Change the CloudNativePG settings ${name}`,
    apply: [object],
    ...(resourceVersion !== undefined && {
      preconditions: { [refKey({ kind: KIND, name })]: resourceVersion },
    }),
  };
}

function copy(
  map: Record<string, string> | undefined,
): Record<string, string> | undefined {
  return map && { ...map };
}

function filled(
  map: Record<string, string> | undefined,
): Record<string, string> | undefined {
  return map && Object.keys(map).length > 0 ? map : undefined;
}
