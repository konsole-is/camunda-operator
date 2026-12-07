"use client";
import { useAnswered } from "./answered";
import { useResources } from "./hooks";
import type { KindName, Resource } from "./kinds";

/**
 * useLive is useResources of kind in every namespace, for a page that
 * holds the objects as their model type T. A Resource is plain JSON, so it
 * differs from T only in its timestamps, which are strings, not Dates: such
 * a page may only check whether one is set. Until the watch of kind first
 * answers, items is initial and never the list of an earlier visit.
 */
export function useLive<K extends KindName, T>(
  kind: K,
  initial: readonly T[],
): { items: T[]; error?: string } {
  const { items, error } = useResources(
    kind,
    {},
    initial as unknown as Resource<K>[],
  );
  const answered = useAnswered([kind]).has(kind);
  return {
    items: answered ? (items as unknown as T[]) : (initial as T[]),
    ...(error && { error }),
  };
}
