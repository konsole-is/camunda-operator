import "server-only";
import { settingsHref } from "@/lib/serverclass/classes";
import {
  type ClassKindName,
  type ClassSnapshot,
  type ServerClassKind,
  sourceKindsOf,
} from "@/lib/serverclass/kinds";
import type { SettingsRead } from "@/lib/serverclass/settings-object";
import { readSettingsObject } from "./settings-object";
import { knownAbsent, loadSnapshot } from "./snapshot";

/**
 * loadClassSnapshot reads the first snapshot of the class pages of kind,
 * as loadSnapshot does.
 */
export async function loadClassSnapshot<N extends ClassKindName>(
  kind: ServerClassKind<N>,
): Promise<ClassSnapshot<N>> {
  // A Resource is plain JSON, so it differs from its model type only in its
  // timestamps, which the class pages only check for being set.
  return (await loadSnapshot(
    sourceKindsOf(kind),
  )) as unknown as ClassSnapshot<N>;
}

/**
 * loadClassPage reads the first snapshot of the page of the class of kind
 * called name. It gives undefined only when the classes were read and none
 * has the name. When the read of the classes failed, it gives the snapshot
 * with its read error and no read. read is the read of the settings object
 * of the class when the fleet manager does not edit that kind, and is unset
 * for a class without settings or with the kind that it edits.
 */
export async function loadClassPage<N extends ClassKindName>(
  kind: ServerClassKind<N>,
  name: string,
): Promise<{ initial: ClassSnapshot<N>; read?: SettingsRead } | undefined> {
  const initial = await loadClassSnapshot(kind);
  const { classes, readErrors } = initial;
  if (knownAbsent(readErrors, kind.classKind, classes, name)) {
    return undefined;
  }
  const cls = classes.find((c) => c.metadata.name === name);
  const ref = cls?.spec.parametersRef;
  if (!ref || settingsHref(kind, ref)) return { initial };
  return { initial, read: await readSettingsObject(ref) };
}
