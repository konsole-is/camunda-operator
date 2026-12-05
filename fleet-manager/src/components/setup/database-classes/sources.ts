"use client";

import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import type { DatabaseServer } from "@/generated/crds/databaseserver";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import { useAnswered } from "@/lib/k8s/answered";
import { useWatchesFresh, useWatchesOverdue } from "@/lib/k8s/hooks";
import { useLive } from "@/lib/k8s/live";
import {
  currentReadErrors,
  type ReadError,
  staleKinds,
} from "@/lib/k8s/unread";
import { CLASS_SOURCE_KINDS } from "./source-kinds";

/** ClassSources holds every list that the database class pages read, in all namespaces. */
export type ClassSources = {
  classes: DatabaseServerClass[];
  servers: DatabaseServer[];
  settings: CloudNativePGSettings[];
};

/**
 * ClassSnapshot is the first snapshot of the database class pages.
 * readErrors holds the error of each kind that the server could not read.
 */
export type ClassSnapshot = ClassSources & { readErrors?: ReadError[] };

/**
 * useClassSources follows each list of initial live. errors holds the error
 * of each failed watch, and the error of initial.readErrors of each other
 * kind until the watch of that kind answers. stale holds the kind of each
 * list that is not current (staleKinds).
 */
export function useClassSources(
  initial: ClassSnapshot,
): ClassSources & { errors: ReadError[]; stale: string[] } {
  const results = {
    classes: useLive("DatabaseServerClass", initial.classes),
    servers: useLive("DatabaseServer", initial.servers),
    settings: useLive("CloudNativePGSettings", initial.settings),
  };
  const keys = Object.keys(results) as (keyof ClassSources)[];
  const kinds = keys.map((key) => CLASS_SOURCE_KINDS[key]);
  const lists = kinds.map((kind) => ({ kind, opts: {} }));
  const fresh = useWatchesFresh(lists);
  const overdue = useWatchesOverdue(lists);
  const answered = useAnswered(kinds);
  const live = keys.flatMap((key) => {
    const error = results[key].error;
    return error ? [{ kind: CLASS_SOURCE_KINDS[key], message: error }] : [];
  });
  return {
    classes: results.classes.items,
    servers: results.servers.items,
    settings: results.settings.items,
    errors: currentReadErrors(live, initial.readErrors, answered),
    stale: staleKinds(kinds, answered, fresh, overdue),
  };
}
