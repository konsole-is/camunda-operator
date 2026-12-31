/**
 * Unavailable is a value, not an error: the cluster has no metrics server,
 * or the app has no Prometheus. A page hides the column or the chart.
 */
export type Unavailable = "unavailable";

/** PodUsage is the live CPU and memory of one pod, with its requests and limits. */
export type PodUsage = {
  pod: string;
  cpu: { usedCores: number; requestCores?: number; limitCores?: number };
  memory: { usedBytes: number; requestBytes?: number; limitBytes?: number };
};

/** Series is one Prometheus range series. A point is a Unix time in milliseconds and a value. */
export type Series = { name: string; points: [time: number, value: number][] };

/**
 * LogLine is one log line. A JSON line gives time, level, message, logger,
 * request, and the rest of its fields. Another line has only raw and
 * message. pod is set by the stream hooks: the pod whose log has the line.
 */
export type LogLine = {
  raw: string;
  pod?: string;
  time?: string;
  level?: string;
  message: string;
  logger?: string;
  request?: string;
  fields: Record<string, unknown>;
};

/** TimeRange is the range of a Prometheus query. start and end are Unix times in milliseconds. */
export type TimeRange = { start: number; end: number; stepSeconds: number };

/** CoreComponent is a value of the label camunda.io/component on the pods of a cluster. */
export type CoreComponent =
  "zeebe" | "gateway" | "operate" | "tasklist" | "admin" | "connectors";

/**
 * MetricDef is one chart: a rendered PromQL query. source names where the
 * query comes from: the documentation of its metric, or a registration.
 */
export type MetricDef = {
  label: string;
  query: string;
  unit?: string;
  source: string;
};

/** QueryError is a metric query of a registration that does not render, with the reason. */
export type QueryError = { label: string; source: string; error: string };

/**
 * VersionRange is a range of Camunda versions MAJOR.MINOR.PATCH: min is in
 * it, below is not. Without below, the range has no upper bound.
 */
export type VersionRange = { min: string; below?: string };

/** MetricsComponent is a core component, or "optimize" for the pods of a CamundaOptimize. */
export type MetricsComponent = CoreComponent | "optimize";

/**
 * CoreQuery is a fixed query of a core component. query is a template that
 * can use {{ .namespace }} and {{ .pods }}. metric is the documented metric
 * that it reads, and source is the address of that documentation. versions
 * is the range of Camunda versions that the source covers. A query without
 * versions applies to every version. With over "volumes", {{ .pods }} holds
 * the PersistentVolumeClaim names of the pods, not the pod names.
 */
export type CoreQuery = {
  label: string;
  query: string;
  unit?: string;
  metric: string;
  source: string;
  versions?: VersionRange;
  over?: "volumes";
};

/** MetricsRange is a time range of the charts, back from now. */
export type MetricsRange = "1h" | "6h" | "24h";

/** HealthInterval spans Unix milliseconds. No data includes an unknown condition. */
export type HealthInterval = {
  start: number;
  end: number;
  state: "Ready" | "Not ready" | "Suspended" | "No data";
};

/** The cluster comes first. An empty list means no row had a known state. */
export type HealthHistoryAnswer =
  | { prometheus: "notConfigured" }
  | { prometheus: "unavailable" }
  | {
      prometheus: "answered";
      range: TimeRange;
      rows: { label: string; intervals: HealthInterval[] }[];
    };

/**
 * MetricsRef names a cluster component or a PluginRequest in a namespace.
 * The browser uses storageKey to discard old charts on a storage cutover.
 * Only the server chooses the volumes to query.
 */
export type MetricsRef = (
  | { cluster: string; component: MetricsComponent | "storage" }
  | { request: string }
) & { storageKey?: string };

/**
 * MetricChartData is one chart that has data. It has at least one series.
 * declaredBy is the label of the registration that declared the query; a
 * fixed query has none.
 */
export type MetricChartData = {
  label: string;
  unit?: string;
  source: string;
  declaredBy?: string;
  series: Series[];
};

/** ChartError is a query of a registration that does not render, with the reason. */
export type ChartError = { label: string; declaredBy: string; error: string };

/**
 * VolumeCapacityData holds the used and available bytes of each mounted
 * claim over the query window. Capacity is the size in bytes at the end
 * of the window, absent when the kubelet gave no reading at that time.
 */
export type VolumeCapacityData = {
  backend: "Brokers" | "Elasticsearch" | "PostgreSQL";
  shared: boolean;
  failed?: ("used" | "available" | "capacity")[];
  window: TimeRange;
  volumes: {
    name: string;
    used: Series["points"];
    free: Series["points"];
    capacity?: number;
  }[];
};

/** VolumeCapacityAnswer distinguishes unread storage resources from unavailable Prometheus readings. */
export type VolumeCapacityAnswer = VolumeCapacityData | Unavailable | "unread";

/**
 * ExporterLagData gives the five-minute mean delay in seconds per partition.
 * The window identifies missing steps, including gaps at either end.
 * An empty list means no samples. "unavailable" means the query failed.
 */
export type ExporterLagData = {
  window: TimeRange;
  series: Series[] | Unavailable;
};

/**
 * MetricsAnswer is the answer of the charts of a MetricsRef. "notConfigured"
 * means that the app has no Prometheus URL, and "unavailable" that
 * Prometheus answered no query. Only charts with finite points appear in
 * charts. For broker pods on supported versions, exporterLag also reports
 * empty or failed queries. With pods, hiddenForVersion names the version
 * that excludes a chart. It is empty if the cluster reports no version.
 */
export type MetricsAnswer =
  | { prometheus: "notConfigured" }
  | {
      prometheus: "unavailable";
      volumeCapacity?: "unread";
      errors?: ChartError[];
    }
  | {
      prometheus: "answered";
      charts: MetricChartData[];
      errors: ChartError[];
      volumeCapacity?: VolumeCapacityAnswer;
      exporterLag?: ExporterLagData;
      hiddenForVersion?: { version?: string };
    };

/**
 * PartitionHealthState is the zeebe_health value of a partition. It is
 * "unknown" when Prometheus gives no value for the partition.
 */
export type PartitionHealthState = "healthy" | "unhealthy" | "dead" | "unknown";

/**
 * PartitionHealth is one partition of a cluster. leader and followers are
 * pod names. A partition that no answering broker leads has no leader.
 */
export type PartitionHealth = {
  partition: number;
  leader?: string;
  followers: string[];
  processorPhase?: string;
  health: PartitionHealthState;
};
