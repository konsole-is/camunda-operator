"use client";

import { useAnswered } from "@/lib/k8s/answered";
import { useWatchesFresh, useWatchesOverdue } from "@/lib/k8s/hooks";
import { useLive } from "@/lib/k8s/live";
import { currentReadErrors, staleKinds } from "@/lib/k8s/unread";
import {
  SOURCE_KINDS,
  type ManagementData,
  type ManagementSnapshot,
} from "./model";

export function useManagementSources(
  initial: ManagementSnapshot,
): ManagementData {
  const results = {
    releases: useLive("CamundaManagementRelease", initial.releases),
    claims: useLive("CamundaManagementClusterClaim", initial.claims),
    planes: useLive("CamundaManagementCluster", initial.planes),
    environments: useLive("Environment", initial.environments),
    databaseServers: useLive("DatabaseServer", initial.databaseServers),
    namespaces: useLive("Namespace", initial.namespaces),
    requests: useLive("PluginRequest", initial.requests),
    sections: useLive("PluginSection", initial.sections),
  };
  const kinds = Object.values(SOURCE_KINDS);
  const lists = kinds.map((kind) => ({ kind, opts: {} }));
  const answered = useAnswered(kinds);
  const fresh = useWatchesFresh(lists);
  const overdue = useWatchesOverdue(lists);
  const errors = (Object.keys(results) as (keyof typeof results)[]).flatMap(
    (key) => {
      const message = results[key].error;
      return message ? [{ kind: SOURCE_KINDS[key], message }] : [];
    },
  );
  return {
    releases: results.releases.items,
    claims: results.claims.items,
    planes: results.planes.items,
    environments: results.environments.items,
    databaseServers: results.databaseServers.items,
    namespaces: results.namespaces.items,
    requests: results.requests.items,
    sections: results.sections.items,
    errors: currentReadErrors(errors, initial.readErrors, answered),
    stale: staleKinds(kinds, answered, fresh, overdue),
    unfresh: kinds.filter((_, i) => !fresh[i]),
  };
}
