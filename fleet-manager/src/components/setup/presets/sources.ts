"use client";

import { useAnswered } from "@/lib/k8s/answered";
import { useWatchesFresh, useWatchesOverdue } from "@/lib/k8s/hooks";
import { useLive } from "@/lib/k8s/live";
import type { KindName, Resource } from "@/lib/k8s/kinds";
import {
  currentReadErrors,
  type ReadError,
  staleKinds,
} from "@/lib/k8s/unread";
import type { Change, Preview, WriteResult } from "@/lib/write/types";
import { PRESET_SOURCE_KINDS } from "./source-kinds";

/** PresetSources holds every list that the preset pages read, in all namespaces. */
export type PresetSources = {
  -readonly [K in keyof typeof PRESET_SOURCE_KINDS]: Resource<
    (typeof PRESET_SOURCE_KINDS)[K]
  >[];
};

/** PresetSnapshot is the first read of the preset pages on the server: the lists, and the error of each list that could not be read. */
export type PresetSnapshot = PresetSources & { readErrors: ReadError[] };

/** PresetActions are the writes of the preset pages: the server actions on the page, fakes in tests and stories. */
export type PresetActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
};

/**
 * usePresetSources follows each list of initial live. errors holds each
 * failed watch, and a failed server read until its watch sends a list, in
 * the order of the lists. pending holds each other kind whose list is not
 * current (staleKinds), and unfresh each kind whose watch is not fresh
 * (freshKey), for the guard of a delete.
 */
export function usePresetSources(initial: PresetSnapshot): PresetSources & {
  errors: ReadError[];
  pending: KindName[];
  unfresh: KindName[];
} {
  const lists = {
    clusterPresets: useLive("CamundaClusterPreset", initial.clusterPresets),
    elasticsearchPresets: useLive(
      "ElasticsearchClusterPreset",
      initial.elasticsearchPresets,
    ),
    environments: useLive("Environment", initial.environments),
    namespaces: useLive("Namespace", initial.namespaces),
    clusters: useLive("CamundaCluster", initial.clusters),
    elasticsearchClusters: useLive(
      "ElasticsearchCluster",
      initial.elasticsearchClusters,
    ),
    clusterClaims: useLive("CamundaClusterClaim", initial.clusterClaims),
    planeClaims: useLive("CamundaManagementClusterClaim", initial.planeClaims),
    requests: useLive("PluginRequest", initial.requests),
    sections: useLive("PluginSection", initial.sections),
    registrations: useLive("PluginRegistration", initial.registrations),
    releases: useLive("CamundaRelease", initial.releases),
    platformConfigs: useLive("CamundaPlatformConfig", initial.platformConfigs),
  };
  const keys = Object.keys(PRESET_SOURCE_KINDS) as (keyof PresetSources)[];
  const kinds = keys.map((key) => PRESET_SOURCE_KINDS[key]);
  const watched = kinds.map((kind) => ({ kind, opts: {} }));
  const fresh = useWatchesFresh(watched);
  const overdue = useWatchesOverdue(watched);
  const answered = useAnswered(kinds);
  const live = keys.flatMap((key, i): ReadError[] => {
    const { error } = lists[key];
    return error ? [{ kind: kinds[i], message: error }] : [];
  });
  const order = (e: ReadError) => (kinds as string[]).indexOf(e.kind);
  const errors = currentReadErrors(
    live,
    initial.readErrors.filter((e) => order(e) >= 0),
    answered,
  ).sort((a, b) => order(a) - order(b));
  const pending = staleKinds(kinds, answered, fresh, overdue).filter(
    (kind) => !errors.some((e) => e.kind === kind),
  );
  const items = Object.fromEntries(
    keys.map((key) => [key, lists[key].items]),
  ) as PresetSources;
  const unfresh = kinds.filter((_, i) => !fresh[i]);
  return { ...items, errors, pending, unfresh };
}
