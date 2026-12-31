import "server-only";
import { clusterOptimize } from "@/components/cluster/optimize";
import { topologyOf } from "@/components/cluster/topology";
import { coreCamundaClusterConditionTypes } from "@/generated/conditions";
import { sectionComponents, type SectionClaim } from "@/lib/claims/sections";
import { storageContractOf } from "@/lib/clusters/storage-contract";
import { CAMUNDA_CLUSTER_PLACEMENT } from "@/lib/conditions";
import type { Resource } from "@/lib/k8s/kinds";
import { get, list } from "@/lib/k8s/read";
import { CLAIM_LABEL } from "@/lib/labels";
import { mergeCluster } from "@/lib/merge";
import { getSettings } from "@/lib/settings";
import { timeRange } from "./metrics";
import { promRange } from "./prometheus";
import { podsPattern } from "./queries";
import type {
  HealthHistoryAnswer,
  HealthInterval,
  MetricsRange,
  TimeRange,
} from "./types";

type Subject = Resource<
  | "CamundaCluster"
  | "CamundaOptimize"
  | "PluginRequest"
  | "DatabaseConfig"
  | "DatabaseServerConfig"
  | "SearchConfig"
>;
type Target = { resource: Subject; condition: string };
type RowTarget = Target & { label: string };
type Sample = { state: HealthInterval["state"] | "Disabled"; since: number };
type Samples = Map<number, Sample>;

/**
 * healthHistory returns readiness for the current topology, or undefined
 * for a missing cluster. Without a Prometheus URL it skips discovery.
 * A failed cache or settings read rejects the request.
 */
export async function healthHistory(
  namespace: string,
  name: string,
  range: MetricsRange,
  now: number,
): Promise<HealthHistoryAnswer | undefined> {
  const cluster = await get("CamundaCluster", namespace, name);
  if (!cluster) return undefined;
  if (!(await getSettings())["prometheus.url"])
    return { prometheus: "notConfigured" };

  const { visible, server } = await healthTargets(cluster, namespace, name);
  const targets: Target[] = [...visible];
  if (server) targets.push({ resource: server, condition: "Ready" });
  if (!targets.some((t) => t.condition === "GatewayReady"))
    targets.push({ resource: cluster, condition: "GatewayReady" });
  const window = { ...timeRange(range, now), stepSeconds: 30 };
  const series = await promRange(
    conditionQuery(namespace, targets),
    window,
    true,
  );
  if (series === "unavailable") return { prometheus: "unavailable" };

  const samples = targets.map((): Samples => new Map());
  for (const { labels, points } of series) {
    if (
      !labels ||
      (labels.exported_namespace || labels.namespace) !== namespace
    )
      continue;
    const index = targets.findIndex(
      ({ resource, condition }) =>
        resource.kind === labels.kind &&
        resource.metadata?.name === labels.name &&
        labels.id === `${namespace}/${labels.name}` &&
        condition === labels.condition,
    );
    if (index < 0) continue;
    // The operator id is namespace/name. A replacement keeps that id.
    const created = targets[index].resource.metadata?.creationTimestamp;
    const earliest = created ? Date.parse(created) : 0;
    const state = healthState(labels);
    for (const [at, seconds] of points) {
      const since = seconds * 1000;
      if (since <= 0 || since < earliest || since > at) continue;
      // As in the conditions dashboard, a newer transition wins when
      // scrapes from two operator replicas overlap.
      const current = samples[index].get(at);
      if (!current || since > current.since)
        samples[index].set(at, { since, state });
      else if (since === current.since && current.state !== state)
        current.state = "No data";
    }
  }

  // A reference failure can mask an explicit suspension on Ready. As in
  // endpointsStopped, check the gateway, or the brokers when it is embedded.
  const gateway =
    samples[targets.findIndex((t) => t.condition === "GatewayReady")];
  const brokers =
    samples[targets.findIndex((t) => t.condition === "ZeebeReady")];
  for (const [at, gatewaySample] of gateway) {
    const ready = samples[0].get(at);
    const serving =
      gatewaySample.state === "Disabled" ? brokers.get(at) : gatewaySample;
    if (serving?.state === "Suspended" && ready?.state === "Not ready") {
      samples[0].set(at, {
        state: "Suspended",
        since: Math.max(ready.since, gatewaySample.since, serving.since),
      });
    }
  }

  const serverSamples =
    samples[
      targets.findIndex((t) => t.resource.kind === "DatabaseServerConfig")
    ];
  const byLabel = Map.groupBy(visible, (target) => target.label);
  const rows = visible.map(({ label, resource }, i) => ({
    label:
      resource.kind === "PluginRequest" && byLabel.get(label)!.length > 1
        ? `${label} (${resource.spec.registration})`
        : label,
    intervals: intervalsOf(
      window,
      samples[i],
      samples[0],
      resource.kind === "DatabaseConfig"
        ? (serverSamples ?? new Map())
        : undefined,
    ),
  }));
  const known = rows.some((row) =>
    row.intervals.some((i) => i.state !== "No data"),
  );
  return { prometheus: "answered", range: window, rows: known ? rows : [] };
}

async function healthTargets(
  cluster: Resource<"CamundaCluster">,
  namespace: string,
  name: string,
) {
  const { presetRef, releaseRef } = cluster.spec;
  const storage = storageContractOf(cluster.spec);
  const [preset, release, optimizes, contract, sections] = await Promise.all([
    presetRef && get("CamundaClusterPreset", undefined, presetRef),
    releaseRef && get("CamundaRelease", undefined, releaseRef),
    list("CamundaOptimize", { namespace }),
    storage && get(storage.kind, namespace, storage.name),
    selectedRequests(namespace, cluster.metadata?.labels?.[CLAIM_LABEL]),
  ]);
  const { spec } = mergeCluster(
    preset ? preset.spec : undefined,
    release ? release.spec : undefined,
    cluster.spec,
  );
  const targets: RowTarget[] = [
    { label: "Cluster", resource: cluster, condition: "Ready" },
  ];
  for (const { process, label } of topologyOf(spec, [])) {
    const condition = coreCamundaClusterConditionTypes.find(
      (type) => CAMUNDA_CLUSTER_PLACEMENT[type] === process,
    );
    if (condition) targets.push({ label, resource: cluster, condition });
  }
  const optimize = clusterOptimize(name, optimizes);
  if (optimize)
    targets.push({ label: "Optimize", resource: optimize, condition: "Ready" });
  for (const { label, request, secondary } of sections) {
    if (secondary && contract) continue;
    if (request) targets.push({ label, resource: request, condition: "Ready" });
  }
  if (contract)
    targets.push({
      label: "Secondary storage",
      resource: contract,
      condition: "Ready",
    });
  const server =
    contract?.kind === "DatabaseConfig"
      ? await get("DatabaseServerConfig", namespace, contract.spec.serverRef)
      : undefined;
  return { visible: targets, server };
}

async function selectedRequests(
  namespace: string,
  claimName: string | undefined,
) {
  if (!claimName) return [];
  const claim = await get("CamundaClusterClaim", namespace, claimName);
  if (!claim?.spec.plugins?.length) return [];
  const [sections, requests] = await Promise.all([
    list("PluginSection"),
    list("PluginRequest", {
      namespace,
      labelSelector: `${CLAIM_LABEL}=${claimName}`,
    }),
  ]);
  return sectionComponents({
    claim: claim as SectionClaim,
    sections,
    requests: requests.filter(
      (r) =>
        r.spec.claimRef.kind === "CamundaClusterClaim" &&
        r.spec.claimRef.name === claimName,
    ),
  }).map((c) => ({
    ...c,
    secondary: sections.some(
      (s) =>
        s.metadata?.name === c.section && s.spec.slot === "secondaryStorage",
    ),
  }));
}

function conditionQuery(namespace: string, targets: Target[]): string {
  const kinds = Map.groupBy(targets, (t) => t.resource.kind);
  return Array.from(kinds, ([kind, rows]) => {
    const names = [...new Set(rows.map((r) => r.resource.metadata!.name!))];
    const conditions = [...new Set(rows.map((r) => r.condition))].join("|");
    // A claim can select 32 requests. Match their ids in one selector.
    const identity =
      names.length === 1
        ? `name="${names[0]}",id="${namespace}/${names[0]}"`
        : `id=~"${namespace}/(${podsPattern(names)})"`;
    const selector = `kind="${kind}",${identity},condition=~"${conditions}"`;
    // A ServiceMonitor moves the resource namespace to exported_namespace.
    const metric = `camunda_operator_controller_condition{${selector},`;
    return `${metric}exported_namespace="${namespace}"} or ${metric}exported_namespace="",namespace="${namespace}"}`;
  }).join(" or ");
}

function healthState({
  status,
  reason,
  condition,
  kind,
}: Record<string, string>): Sample["state"] {
  if (["PendingSuspension", "Suspending", "Suspended"].includes(reason))
    return "Suspended";
  if (
    kind === "CamundaCluster" &&
    condition === "Ready" &&
    ["SuspensionHeld", "StorageAlreadyAttached", "WaitingForHandover"].includes(
      reason,
    )
  )
    return "Suspended";
  if (reason === "Disabled") return "Disabled";
  if (status === "True") return "Ready";
  if (status === "False") return "Not ready";
  return "No data";
}

// A reason can change without a new lastTransitionTime. Only refine the
// sample boundary when the transition falls inside the preceding step.
function changeAt(samples: Samples, start: number, end: number): number {
  const next = samples.get(end);
  return next && next.since > start ? next.since : end;
}

function stateAt(samples: Samples, at: number): HealthInterval["state"] {
  const state = samples.get(at)?.state;
  return !state || state === "Disabled" ? "No data" : state;
}

function databaseState(
  database: HealthInterval["state"],
  server: HealthInterval["state"],
): HealthInterval["state"] {
  if (database === "Not ready" || server === "Not ready") return "Not ready";
  if (database === "Ready" && server === "Ready") return "Ready";
  return "No data";
}

function intervalsOf(
  range: TimeRange,
  samples: Samples,
  cluster: Samples,
  server?: Samples,
): HealthInterval[] {
  const intervals: HealthInterval[] = [];
  const step = range.stepSeconds * 1000;
  for (let t = range.start; t < range.end; t += step) {
    const end = t + step;
    const ownChange = changeAt(samples, t, end);
    const clusterChange = changeAt(cluster, t, end);
    const serverChange = server ? changeAt(server, t, end) : end;
    const boundaries = [
      Math.min(ownChange, clusterChange),
      Math.max(ownChange, clusterChange),
      end,
    ];
    if (serverChange < end) {
      boundaries.push(serverChange);
      boundaries.sort((a, b) => a - b);
    }
    let start = t;
    for (const until of boundaries) {
      if (until <= start) continue;
      let own = stateAt(samples, start >= ownChange ? end : t);
      if (server)
        own = databaseState(
          own,
          stateAt(server, start >= serverChange ? end : t),
        );
      const suspended =
        cluster.get(start >= clusterChange ? end : t)?.state === "Suspended";
      const state = suspended && own !== "No data" ? "Suspended" : own;
      const last = intervals.at(-1);
      if (last?.state === state) last.end = until;
      else intervals.push({ start, end: until, state });
      start = until;
    }
  }
  return intervals;
}
