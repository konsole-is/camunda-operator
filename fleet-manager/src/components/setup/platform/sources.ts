"use client";

import type { V1Namespace } from "@kubernetes/client-node";
import type { CamundaCluster } from "@/generated/crds/camundacluster";
import type { CamundaClusterClaim } from "@/generated/crds/camundaclusterclaim";
import type { CamundaClusterPreset } from "@/generated/crds/camundaclusterpreset";
import type { CamundaManagementCluster } from "@/generated/crds/camundamanagementcluster";
import type { CamundaManagementClusterClaim } from "@/generated/crds/camundamanagementclusterclaim";
import type { CamundaManagementRelease } from "@/generated/crds/camundamanagementrelease";
import type { CamundaPlatformConfig } from "@/generated/crds/camundaplatformconfig";
import type { CamundaRelease } from "@/generated/crds/camundarelease";
import type { Environment } from "@/generated/crds/environment";
import { useAnswered } from "@/lib/k8s/answered";
import { useWatchesFresh, useWatchesOverdue } from "@/lib/k8s/hooks";
import { useLive } from "@/lib/k8s/live";
import {
  currentReadErrors,
  type ReadError,
  staleKinds,
} from "@/lib/k8s/unread";
import type { Change, Preview, WriteResult } from "@/lib/write/types";
import { PLATFORM_SOURCE_KINDS } from "./source-kinds";

/** PlatformActions are the writes of the Platform pages: the server actions on the page, fakes in tests and stories. */
export type PlatformActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
};

/** PlatformSources holds every list that the Platform pages read, in all namespaces. */
export type PlatformSources = {
  platformConfigs: CamundaPlatformConfig[];
  environments: Environment[];
  namespaces: V1Namespace[];
  clusters: CamundaCluster[];
  planes: CamundaManagementCluster[];
  clusterPresets: CamundaClusterPreset[];
  releases: CamundaRelease[];
  managementReleases: CamundaManagementRelease[];
  clusterClaims: CamundaClusterClaim[];
  planeClaims: CamundaManagementClusterClaim[];
};

/**
 * PlatformSnapshot is the first snapshot of the Platform pages. readErrors
 * holds the error of each kind that the server could not read.
 */
export type PlatformSnapshot = PlatformSources & { readErrors?: ReadError[] };

/**
 * usePlatformSources follows each list of initial live. errors holds the error
 * of each failed watch, and the error of initial.readErrors of each other kind
 * until the watch of that kind answers. The lists then keep their last items,
 * which can be out of date. stale and unfresh are as SourceReads says.
 */
export function usePlatformSources(
  initial: PlatformSnapshot,
): PlatformSources & {
  errors: ReadError[];
  stale: string[];
  unfresh: string[];
} {
  const results = {
    platformConfigs: useLive("CamundaPlatformConfig", initial.platformConfigs),
    environments: useLive("Environment", initial.environments),
    namespaces: useLive("Namespace", initial.namespaces),
    clusters: useLive("CamundaCluster", initial.clusters),
    planes: useLive("CamundaManagementCluster", initial.planes),
    clusterPresets: useLive("CamundaClusterPreset", initial.clusterPresets),
    releases: useLive("CamundaRelease", initial.releases),
    managementReleases: useLive(
      "CamundaManagementRelease",
      initial.managementReleases,
    ),
    clusterClaims: useLive("CamundaClusterClaim", initial.clusterClaims),
    planeClaims: useLive("CamundaManagementClusterClaim", initial.planeClaims),
  };
  const keys = Object.keys(results) as (keyof PlatformSources)[];
  const kinds = keys.map((key) => PLATFORM_SOURCE_KINDS[key]);
  const lists = kinds.map((kind) => ({ kind, opts: {} }));
  const fresh = useWatchesFresh(lists);
  const overdue = useWatchesOverdue(lists);
  const answered = useAnswered(kinds);
  const live = keys.flatMap((key) => {
    const error = results[key].error;
    return error ? [{ kind: PLATFORM_SOURCE_KINDS[key], message: error }] : [];
  });
  const errors = currentReadErrors(live, initial.readErrors, answered);
  return {
    platformConfigs: results.platformConfigs.items,
    environments: results.environments.items,
    namespaces: results.namespaces.items,
    clusters: results.clusters.items,
    planes: results.planes.items,
    clusterPresets: results.clusterPresets.items,
    releases: results.releases.items,
    managementReleases: results.managementReleases.items,
    clusterClaims: results.clusterClaims.items,
    planeClaims: results.planeClaims.items,
    errors,
    stale: staleKinds(kinds, answered, fresh, overdue),
    unfresh: kinds.filter((_, i) => !fresh[i]),
  };
}
