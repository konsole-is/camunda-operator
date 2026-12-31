import "server-only";
import { clusterOptimize } from "@/components/cluster/optimize";
import type { Resource } from "@/lib/k8s/kinds";
import { get, list } from "@/lib/k8s/read";
import { CLUSTER_LABEL } from "@/lib/labels";
import { ownerName } from "@/lib/labels/owner-name";
import { getSettings } from "@/lib/settings";
import { requestPods } from "./kube";
import { promRange } from "./prometheus";
import {
  EXPORTER_LAG,
  POD_QUERIES,
  coreMetricDefs,
  coreQueries,
  inVersionRange,
  queriesFor,
  registrationQueries,
  renderCoreQuery,
} from "./queries";
import { componentPodSelector } from "./selectors";
import type {
  ChartError,
  ExporterLagData,
  MetricDef,
  MetricsAnswer,
  MetricsComponent,
  MetricsRange,
  Series,
  TimeRange,
  Unavailable,
  VolumeCapacityAnswer,
} from "./types";
import {
  type VolumeTarget,
  podVolumes,
  storageVolumes,
  requestVolumes,
  volumeCapacity,
} from "./volume-capacity";

type ChartDef = MetricDef & { declaredBy?: string };

const ONE_LABEL = /^[A-Za-z_][A-Za-z0-9_]*="([^"]*)"$/;

/** METRICS_RANGES gives the length and the step of each MetricsRange. */
export const METRICS_RANGES: Record<
  MetricsRange,
  { seconds: number; stepSeconds: number }
> = {
  "1h": { seconds: 3600, stepSeconds: 30 },
  "6h": { seconds: 21600, stepSeconds: 120 },
  "24h": { seconds: 86400, stepSeconds: 300 },
};

/** timeRange returns range back from now, in Unix milliseconds. */
export function timeRange(range: MetricsRange, now: number): TimeRange {
  const { seconds, stepSeconds } = METRICS_RANGES[range];
  return { start: now - seconds * 1000, end: now, stepSeconds };
}

/**
 * chartsOf returns the answer of defs, where answers[i] is the Prometheus
 * answer of defs[i]. It is "unavailable" if all queries fail.
 * Otherwise each def with at least one series that
 * has a finite point gives a chart, in the order of defs, without its
 * series that have none. A series named by one label, such as
 * pod="orders-zeebe-0", takes the value of that label as its name.
 */
export function chartsOf(
  defs: readonly ChartDef[],
  answers: readonly (Series[] | Unavailable)[],
  errors: readonly ChartError[],
  capacity?: VolumeCapacityAnswer | "sizeOnly",
  exporterLag?: ExporterLagData,
): MetricsAnswer {
  const queried =
    defs.length > 0 || !!exporterLag || capacity === "unavailable";
  const noVolumeAnswer =
    capacity === "unavailable" || capacity === "unread" || !capacity;
  if (
    queried &&
    noVolumeAnswer &&
    !Array.isArray(exporterLag?.series) &&
    answers.every((a) => a === "unavailable")
  ) {
    return {
      prometheus: "unavailable",
      ...(capacity === "unread" && { volumeCapacity: capacity }),
      ...(errors.length > 0 && { errors: [...errors] }),
    };
  }
  const charts = defs.flatMap((def, i) => {
    const answer = answers[i];
    const series =
      answer === "unavailable"
        ? []
        : (answer ?? []).filter((s) =>
            s.points.some(([, value]) => Number.isFinite(value)),
          );
    if (series.length === 0) return [];
    return [
      {
        label: def.label,
        ...(def.unit && { unit: def.unit }),
        source: def.source,
        ...(def.declaredBy && { declaredBy: def.declaredBy }),
        series: series.map((s) => ({
          ...s,
          name: ONE_LABEL.exec(s.name)?.[1] ?? s.name,
        })),
      },
    ];
  });
  const volumeCapacity = capacity === "sizeOnly" ? "unavailable" : capacity;
  return {
    prometheus: "answered",
    charts,
    errors: [...errors],
    ...(volumeCapacity && { volumeCapacity }),
    ...(exporterLag && { exporterLag }),
  };
}

/**
 * componentMetrics returns charts over the range ending at now. A missing
 * cluster gives undefined. Camunda charts depend on the cluster version.
 * Brokers also report exporter lag per partition on supported versions.
 * Optimize needs a CamundaOptimize whose pods supply the metrics.
 * Brokers and managed storage include volumeCapacity. If the read of
 * persistent volume claims fails, volumeCapacity is "unread". Other cache
 * and settings errors reject the call. Without a Prometheus URL the call
 * returns "notConfigured" without reading pods.
 */
export async function componentMetrics(
  namespace: string,
  cluster: string,
  component: MetricsComponent | "storage",
  range: MetricsRange,
  now: number,
): Promise<MetricsAnswer | undefined> {
  const live = await get("CamundaCluster", namespace, cluster);
  if (!live) return undefined;
  if (!(await prometheusConfigured())) return { prometheus: "notConfigured" };

  if (component === "storage") {
    return answer(
      [],
      [],
      range,
      now,
      namespace,
      await storageVolumes(namespace, live),
    );
  }

  const name = live.metadata?.name ?? cluster;
  let optimizeUid: string | undefined;
  if (component === "optimize") {
    const optimize = clusterOptimize(
      name,
      await list("CamundaOptimize", { namespace }),
    );
    optimizeUid = optimize?.metadata?.uid;
    if (!optimizeUid) return chartsOf([], [], []);
  }
  const pods = await list("Pod", {
    namespace,
    labelSelector: componentPodSelector(
      `${CLUSTER_LABEL}=${ownerName(name)}`,
      component,
      optimizeUid,
    ),
  });
  const version = live.status?.management?.version;
  const names = podNames(pods);
  if (!names.length) return chartsOf([], [], []);
  const volumes = podVolumes(
    component === "zeebe"
      ? pods.filter(
          (pod) =>
            pod.metadata?.labels?.["camunda.io/cluster-uid"] ===
            live.metadata.uid,
        )
      : pods,
  );
  const defs = coreMetricDefs(queriesFor(component, version), namespace, {
    pods: names,
    volumes,
  });
  const result = await answer(
    defs,
    [],
    range,
    now,
    namespace,
    component === "zeebe"
      ? { backend: "Brokers", shared: false, claims: volumes }
      : undefined,
    component === "zeebe" && inVersionRange(version, EXPORTER_LAG.versions)
      ? names
      : undefined,
  );
  const hidden = coreQueries[component].some(
    (q) => !inVersionRange(version, q.versions),
  );
  return result.prometheus === "answered" && hidden
    ? { ...result, hiddenForVersion: version ? { version } : {} }
    : result;
}

/**
 * requestMetrics returns pod CPU and memory for the PluginRequest over
 * the range ending at now. Secondary storage adds volume capacity when
 * its resources can be read. A registration adds its metricQueries with
 * declaredBy set to its label or name. A bad template gives a ChartError.
 * A missing request gives undefined. Without a Prometheus URL it returns
 * "notConfigured" without reading pods. Other cache and settings errors
 * reject the call.
 */
export async function requestMetrics(
  namespace: string,
  request: string,
  range: MetricsRange,
  now: number,
): Promise<MetricsAnswer | undefined> {
  const live = await get("PluginRequest", namespace, request);
  if (!live) return undefined;
  if (!(await prometheusConfigured())) return { prometheus: "notConfigured" };

  const pods = await requestPods(live);
  const defs: ChartDef[] = coreMetricDefs(POD_QUERIES, namespace, {
    pods,
    volumes: [],
  });
  const errors: ChartError[] = [];
  const registration = await get(
    "PluginRegistration",
    undefined,
    live.spec.registration,
  );
  if (registration) {
    const declaredBy =
      registration.spec.label || (registration.metadata?.name ?? "");
    for (const q of registrationQueries(registration, live, pods)) {
      if ("error" in q) {
        errors.push({ label: q.label, declaredBy, error: q.error });
      } else {
        defs.push({ ...q, declaredBy });
      }
    }
  }
  return answer(
    defs,
    errors,
    range,
    now,
    namespace,
    await requestVolumes(namespace, live).catch((error) => {
      if (!defs.length && !errors.length) throw error;
      return undefined;
    }),
  );
}

async function answer(
  defs: readonly ChartDef[],
  errors: readonly ChartError[],
  range: MetricsRange,
  now: number,
  namespace: string,
  target?: VolumeTarget | "unread",
  lagPods?: string[],
): Promise<MetricsAnswer> {
  const window = timeRange(range, now);
  const [answers, capacity, lag] = await Promise.all([
    Promise.all(defs.map((def) => promRange(def.query, window))),
    target && target !== "unread"
      ? volumeCapacity(namespace, target, window)
      : target,
    lagPods && exporterLag(namespace, lagPods, window),
  ]);
  return chartsOf(defs, answers, errors, capacity, lag);
}

async function exporterLag(
  namespace: string,
  pods: string[],
  range: TimeRange,
): Promise<ExporterLagData> {
  // Without overlap, a counter increase between scrapes on either side
  // of a five-minute boundary can fall outside both rate calculations.
  const window = { ...range, stepSeconds: Math.min(range.stepSeconds, 150) };
  const answer = await promRange(
    renderCoreQuery(EXPORTER_LAG, namespace, pods),
    window,
  );
  if (answer === "unavailable") return { window, series: answer };
  // A range across an upgrade can include both 8.9 and 8.10 labels.
  const hasLegacyPartitions = answer.some(({ name }) =>
    /^partition="\d+"$/.test(name),
  );
  const series = answer.flatMap(({ name, points }) => {
    const labels = /^partition="(\d+)"(?:, physicalTenant="([^"]+)")?$/.exec(
      name,
    );
    if (!labels || !points.length) return [];
    const [, partition, tenant] = labels;
    const suffix =
      tenant && (tenant !== "default" || hasLegacyPartitions)
        ? ` (${tenant})`
        : "";
    return [{ name: `Partition ${partition}${suffix}`, points }];
  });
  series.sort((a, b) => a.name.localeCompare(b.name, "en", { numeric: true }));
  return { window, series };
}

async function prometheusConfigured(): Promise<boolean> {
  return Boolean((await getSettings())["prometheus.url"]);
}

function podNames(pods: readonly Resource<"Pod">[]): string[] {
  return pods.flatMap((p) => (p.metadata?.name ? [p.metadata.name] : []));
}
