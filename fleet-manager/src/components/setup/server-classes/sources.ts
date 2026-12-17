"use client";

import { useAnswered } from "@/lib/k8s/answered";
import { useWatchesFresh, useWatchesOverdue } from "@/lib/k8s/hooks";
import { useLive } from "@/lib/k8s/live";
import {
  currentReadErrors,
  type ReadError,
  staleKinds,
} from "@/lib/k8s/unread";
import {
  type ClassKindName,
  type ClassSnapshot,
  type ClassSources,
  type ServerClassKind,
  sourceKindsOf,
} from "@/lib/serverclass/kinds";

/**
 * useClassSources follows each list of initial live, with the kinds of
 * kind. errors holds the error of each failed watch, and the error of
 * initial.readErrors of each other kind until the watch of that kind
 * answers. stale holds the kind of each list that is not current
 * (staleKinds).
 */
export function useClassSources<N extends ClassKindName>(
  kind: ServerClassKind<N>,
  initial: ClassSnapshot<N>,
): ClassSources<N> & { errors: ReadError[]; stale: string[] } {
  const sourceKinds = sourceKindsOf(kind);
  const results = {
    classes: useLive(sourceKinds.classes, initial.classes),
    servers: useLive(sourceKinds.servers, initial.servers),
    settings: useLive(sourceKinds.settings, initial.settings),
  };
  const keys = Object.keys(results) as (keyof ClassSources)[];
  const kinds = keys.map((key) => sourceKinds[key]);
  const lists = kinds.map((k) => ({ kind: k, opts: {} }));
  const fresh = useWatchesFresh(lists);
  const overdue = useWatchesOverdue(lists);
  const answered = useAnswered(kinds);
  const live = keys.flatMap((key) => {
    const error = results[key].error;
    return error ? [{ kind: sourceKinds[key], message: error }] : [];
  });
  return {
    classes: results.classes.items,
    servers: results.servers.items,
    settings: results.settings.items,
    errors: currentReadErrors(live, initial.readErrors, answered),
    stale: staleKinds(kinds, answered, fresh, overdue),
  };
}
