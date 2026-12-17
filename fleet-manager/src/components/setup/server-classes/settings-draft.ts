import type { V1ObjectMeta as ObjectMeta } from "@kubernetes/client-node";
import { apiVersionOf, KindMap } from "@/lib/k8s/kinds";
import { LAST_APPLIED_ANNOTATION } from "@/lib/labels";
import { equalJSON } from "@/lib/policy";
import type { ClassSettings } from "@/lib/serverclass/kinds";
import { refKey } from "@/lib/write/refs";
import type { Change, KubeObject } from "@/lib/write/types";

/**
 * Control is one control of a settings editor: the fields of the draft D
 * that it edits, the path in the spec that it writes, and the value that it
 * writes there, undefined when the user cleared it.
 */
export type Control<D> = {
  draft: readonly (keyof D)[];
  path: readonly string[];
  value: (draft: D) => unknown;
};

/**
 * specFromControls returns the spec that a save of draft writes over base,
 * by one rule at every depth: a field whose control draft leaves as start
 * holds it stays as base holds it, also inside a block whose other field
 * changed. A field whose control the user changed takes the value of the
 * control, and a field that the user cleared is absent. start is the draft
 * of base, so a draft without an edit gives base. A field of base that no
 * control edits stays. base does not change.
 */
export function specFromControls<S, D>(
  base: S,
  draft: D,
  start: D,
  controls: readonly Control<D>[],
): S {
  const spec = structuredClone(base) as Record<string, unknown>;
  for (const control of controls) {
    if (control.draft.every((k) => equalJSON(draft[k], start[k]))) continue;
    setAt(spec, control.path, control.value(draft));
  }
  return spec as S;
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

/** changeCount counts the top-level fields of the spec that differ between before and after. */
export function changeCount(before: object, after: object): number {
  const a = before as Record<string, unknown>;
  const b = after as Record<string, unknown>;
  const keys = new Set([...Object.keys(a), ...Object.keys(b)]);
  return [...keys].filter((k) => !equalJSON(a[k], b[k])).length;
}

/**
 * settingsUpdateChange applies the settings object base of kind with spec,
 * with the resourceVersion of base as its precondition, and without force.
 * It keeps the labels and the annotations of base, without the last applied
 * file of kubectl. intent is the intent of the change.
 */
export function settingsUpdateChange(
  kind: ClassSettings["kind"],
  base: { metadata: ObjectMeta; spec: object },
  spec: object,
  intent: string,
): Change {
  const name = base.metadata.name ?? "";
  const { labels, annotations, resourceVersion } = base.metadata;
  const kept = Object.fromEntries(
    Object.entries(annotations ?? {}).filter(
      ([key]) => key !== LAST_APPLIED_ANNOTATION,
    ),
  );
  const object: KubeObject = {
    apiVersion: apiVersionOf(KindMap[kind]),
    kind,
    metadata: {
      name,
      ...(labels && { labels }),
      ...(Object.keys(kept).length > 0 && { annotations: kept }),
    },
    spec,
  };
  return {
    intent,
    apply: [object],
    ...(resourceVersion !== undefined && {
      preconditions: { [refKey({ kind, name })]: resourceVersion },
    }),
  };
}

/**
 * StorageClassMode says which storageClassName the settings hold: none
 * ("default"), an empty one ("none"), or the name in the draft ("named").
 */
export type StorageClassMode = "default" | "none" | "named";

/** STORAGE_CLASS_MODES holds each StorageClassMode with the text of its option. */
export const STORAGE_CLASS_MODES: readonly (readonly [
  StorageClassMode,
  string,
])[] = [
  ["default", "The default StorageClass of the cluster"],
  ["none", "No StorageClass: only volumes without a class"],
  ["named", "A StorageClass by name"],
];

/** storageClassModeOf returns the mode of the storageClassName value. */
export function storageClassModeOf(
  value: string | undefined,
): StorageClassMode {
  if (value === undefined) return "default";
  return value === "" ? "none" : "named";
}

/** storageClassOf returns the storageClassName of mode, with name for the mode "named". */
export function storageClassOf(
  mode: StorageClassMode,
  name: string,
): string | undefined {
  return { default: undefined, none: "", named: name }[mode];
}

/** copyMap returns a copy of m, or undefined without m. */
export function copyMap(
  m?: Record<string, string>,
): Record<string, string> | undefined {
  return m && { ...m };
}

/** filledMap returns m when it has a key, and undefined otherwise. */
export function filledMap(
  m?: Record<string, string>,
): Record<string, string> | undefined {
  return m && Object.keys(m).length > 0 ? m : undefined;
}
