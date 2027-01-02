import {
  modeOf,
  PROCESS_LABEL,
  topologyOf,
  type Process,
} from "@/components/cluster/topology";
import type { CamundaClusterSpec } from "@/generated/crds/camundacluster";
import type { CamundaClusterClaimSpec } from "@/generated/crds/camundaclusterclaim";
import { pathFrom, type SchemaGroup, type Step } from "@/lib/fields";
import type { Resource } from "@/lib/k8s/kinds";
import { mergeCluster } from "@/lib/merge";
import { valueAt, setValue, type Session } from "@/lib/session";
import { CLAIM_LABEL } from "@/lib/labels";
import type { ClusterChangeInput } from "../cluster/impacts";
import { MODE_PROCESSES } from "../cluster/topology-change";
import type { Cluster } from "./fixtures";

export const processes = MODE_PROCESSES;
export const versions = ["8.9.24", "8.9.23"];
export const presets = ["small", "medium", "large"] as const;
export const maxPreviewReplicas = 6;
export const components = [
  "zeebe",
  "gateway",
  "operate",
  "tasklist",
  "admin",
  "connectors",
] as const;
export const labels = {
  ...PROCESS_LABEL,
  cluster: "Whole cluster",
  optimize: "Optimize",
};
export type Configure = (group: SchemaGroup) => void;
export type Config = CamundaClusterClaimSpec;
export type Write = (steps: Step[], value?: unknown) => void;
export type Edit = {
  draft: Config;
  update: (path: string, value?: unknown) => void;
};

export function defaultsFor(c: Cluster): Config {
  return {
    releaseRef: releaseName(c.version),
    presetRef: "medium",
    deletionPolicy: "Orphan",
    plugins: [
      {
        section: "secondary-storage",
        registration: "existing-search",
        parameters: { name: c.name + "-storage" },
      },
      {
        section: "access",
        registration: "gateway-access",
        parameters: { host: c.name + ".example.com" },
      },
      {
        section: "backup-storage",
        registration: "existing-bucket",
        parameters: { name: "acme-backups" },
      },
    ],
    attachments: { backupSchedule: standardSchedule },
    ...(c.name === "payments"
      ? { cluster: { gateway: { replicas: 3 }, connectors: { replicas: 2 } } }
      : c.environment === "Development"
        ? { cluster: { gateway: { replicas: 1 } } }
        : {}),
  };
}
export const configOf = (c: Cluster) => c.config ?? defaultsFor(c);
export const releaseName = (version: string) =>
  "camunda-" + version.replaceAll(".", "-");
export const versionOf = (config: Config) =>
  config.releaseRef!.slice(8).replaceAll("-", ".");
export const claimOf = (
  { name, namespace }: Cluster,
  spec: Config,
): Resource<"CamundaClusterClaim"> => ({
  apiVersion: "fleet.camunda.io/v1alpha1",
  kind: "CamundaClusterClaim",
  metadata: { name, namespace },
  spec,
});
export const stepsOf = (path: string) =>
  path.split(".").map((field) => ({ field }));
export type Draft = Session<Resource<"CamundaClusterClaim">>;
export function sessionFor(c: Cluster): Draft {
  return (
    c.draft ?? {
      claim: claimOf(c, configOf(c)),
      pending: new Map(),
      locks: () => undefined,
    }
  );
}
export function writeClaim(session: Draft, steps: Step[], value?: unknown) {
  const clearAuth =
    value === undefined &&
    pathFrom("", steps) === "spec.attachments.optimize.managementAuthConfigRef";
  const result = setValue(session, steps, clearAuth ? "" : value);
  return "session" in result ? result.session : session;
}
export function sampleDraft(
  c: Cluster,
  stage: "Topology" | "Component settings" | "Claim" | "Review changes",
) {
  let draft = writeClaim(
    sessionFor(c),
    stepsOf("spec.cluster.operate.mode"),
    "Standalone",
  );
  if (stage !== "Topology")
    draft = writeClaim(draft, stepsOf("spec.cluster.operate.extraEnv"), [
      { name: "TZ", value: "UTC" },
    ]);
  if (stage === "Claim" || stage === "Review changes") {
    draft = writeClaim(draft, stepsOf("spec.cluster.zeebe.extraEnv"), [
      {
        name: "DB_USERNAME",
        valueFrom: { secretKeyRef: { name: "orders-db", key: "username" } },
      },
    ]);
    draft = writeClaim(draft, stepsOf("spec.cluster.operate.replicas"), 2);
    draft = writeClaim(draft, stepsOf("spec.cluster.operate.podLabels"), {
      team: "fulfillment",
    });
    draft = writeClaim(
      draft,
      stepsOf("spec.attachments.backupSchedule.schedule"),
      "0 3 * * *",
    );
    draft = writeClaim(
      draft,
      stepsOf("spec.attachments.backupSchedule.retained.completed"),
      14,
    );
  }
  return draft;
}
export function liveOf(cluster: Cluster): Resource<"CamundaCluster"> {
  const { name, namespace } = cluster;
  const {
    cluster: overrides,
    presetRef,
    releaseRef,
    platformConfigRef,
    suspend,
  } = configOf(cluster);
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaCluster",
    metadata: { name, namespace, labels: { [CLAIM_LABEL]: name } },
    spec: { ...overrides, presetRef, releaseRef, platformConfigRef, suspend },
  };
}
export function changeInput(c: Cluster): ClusterChangeInput {
  return {
    session: sessionFor(c),
    live: liveOf(c),
    presets: presets.map((name) => ({
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaClusterPreset",
      metadata: { name },
      spec: { cluster: presetOf(name) },
    })),
    releases: versions.map((version) => ({
      apiVersion: "core.camunda.io/v1",
      kind: "CamundaRelease",
      metadata: { name: releaseName(version) },
      spec: { version },
    })),
    sections: [],
  };
}
export function mode(config: Config, process: (typeof processes)[number]) {
  return modeOf(config.cluster ?? {}, process);
}
export function workloads(config: Config) {
  return topologyOf(
    {
      ...config.cluster,
      connectors: { enabled: true, ...config.cluster?.connectors },
    },
    [],
  );
}

export function inherited(preset: string, component: Process) {
  const scale = preset === "small" ? 0.5 : preset === "large" ? 2 : 1;
  const broker = component === "zeebe";
  return {
    cpu: (broker ? 1 : 0.5) * scale + " vCPU",
    memory: (broker ? 4 : 2) * scale + " GiB",
  };
}
export function quantity(value: string) {
  return value.replace(" GiB", "Gi").replace(" vCPU", "");
}
export function presetOf(preset: string): CamundaClusterSpec {
  const workload = (name: Process, replicas = 1) => {
    const { cpu, memory } = inherited(preset, name);
    return {
      replicas,
      resources: { requests: { cpu: quantity(cpu), memory: quantity(memory) } },
    };
  };
  return {
    zeebe: {
      ...workload("zeebe", 3),
      partitions: 3,
      replicationFactor: 3,
      storageSize: "32Gi",
    },
    gateway: workload("gateway", 2),
    connectors: { ...workload("connectors"), enabled: true },
    operate: workload("operate"),
    tasklist: workload("tasklist"),
    admin: workload("admin"),
  };
}
export const mergedOf = (config: Config) =>
  mergeCluster(
    { cluster: presetOf(config.presetRef) },
    undefined,
    config.cluster ?? {},
  );
export const replicasOf = (config: Config, component: Process) =>
  config.cluster?.[component]?.replicas ??
  presetOf(config.presetRef)[component]!.replicas!;
export function requests(config: Config, component: Process) {
  const base = inherited(config.presetRef, component);
  const own = config.cluster?.[component]?.resources?.requests;
  return {
    cpu:
      own?.cpu != null
        ? String(own.cpu).replace(/^(\d+)m$/, (_, m) =>
            String(Number(m) / 1000),
          ) + " vCPU"
        : base.cpu,
    memory:
      own?.memory != null
        ? String(own.memory).replace(/([KMGT]i)$/, " $1B")
        : base.memory,
  };
}

export const standardSchedule = {
  schedule: "0 2 * * *",
  retained: { completed: 7, failed: 3 },
};

const months = "jan feb mar apr may jun jul aug sep oct nov dec".split(" ");
const weekdays = "sun mon tue wed thu fri sat".split(" ");
const daysInMonth = [31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

function cronField(
  field: string,
  min: number,
  max: number,
  names: string[] = [],
) {
  const value = (token: string) =>
    /^\d+$/.test(token)
      ? Number(token)
      : min + names.indexOf(token.toLowerCase());
  const values = new Set<number>();
  let wildcard = false;
  for (const item of field.split(",")) {
    const match = /^([*?]|\d+|[a-z]{3})(?:-(\d+|[a-z]{3}))?(?:\/(\d+))?$/i.exec(
      item,
    );
    if (!match) return;
    const [, from, to, interval] = match;
    const step = Number(interval ?? 1);
    if (!Number.isSafeInteger(step) || step < 1) return;
    const all = from === "*" || from === "?";
    if (all && to) return;
    if (all && step === 1) wildcard = true;
    const first = all ? min : value(from);
    const last = to ? value(to) : all || interval ? max : first;
    if (first < min || last > max || first > last) return;
    for (let n = first; n <= last; n += step) values.add(n);
  }
  return { values, wildcard };
}

export function scheduleError(cron: string) {
  const fields = cron.trim().split(/\s+/);
  if (fields.length !== 5)
    return "Enter a five-field backup schedule on the Claim tab.";
  const [minute, hour, day, month, weekday] = fields;
  if (!cronField(minute, 0, 59) || !cronField(hour, 0, 23))
    return "Use minutes from 0 to 59 and hours from 0 to 23 in the backup schedule.";
  const days = cronField(day, 1, 31);
  if (!days) return "Use days from 1 to 31 in the backup schedule.";
  const selectedMonths = cronField(month, 1, 12, months);
  if (!selectedMonths)
    return "Use months from 1 to 12 or Jan to Dec in the backup schedule.";
  const selectedWeekdays = cronField(weekday, 0, 6, weekdays);
  if (!selectedWeekdays)
    return "Use weekdays from 0 to 6 or Sun to Sat in the backup schedule.";

  // Cron matches either day field when both restrict the date.
  const firstDay = Math.min(...days.values);
  if (
    selectedWeekdays.wildcard &&
    ![...selectedMonths.values].some((m) => firstDay <= daysInMonth[m - 1])
  )
    return "Choose a day that occurs in a month of the backup schedule.";
}

export function scheduleLabel(config: Config) {
  const cron = config.attachments?.backupSchedule?.schedule;
  if (!cron) return "Off";
  if (scheduleError(cron)) return cron + " UTC";
  const daily = /^(\d+) (\d+) \* \* \*$/.exec(cron);
  return daily
    ? "Daily at " +
        daily[2].padStart(2, "0") +
        ":" +
        daily[1].padStart(2, "0") +
        " UTC"
    : cron + " UTC";
}
export const policyLabel = (config: Config) =>
  config.deletionPolicy === "Delete" ? "Delete resources" : "Keep resources";

const names: Record<string, string> = {
  replicas: "Replicas",
  resources: "Resource requests and limits",
  enabled: "Enabled",
  podAnnotations: "Pod annotations",
  podLabels: "Pod labels",
  extraEnv: "Environment variables",
  extraEnvFrom: "Environment sources",
};
export function fieldTitle(label: string) {
  if (!label) return "";
  const words = label
    .replace(/^scheduling\./, "")
    .replace(/^podDisruptionBudget\./, "disruptionBudget.")
    .split(".")
    .map((part) => {
      if (names[part]) return names[part];
      const words = part
        .replace(/([a-z])([A-Z])/g, (_, a, b) => a + " " + b.toLowerCase())
        .replace(/\b(id|url|ttl|aws|gcp)\b/g, (term) => term.toUpperCase());
      return words.charAt(0).toUpperCase() + words.slice(1);
    })
    .join(" · ");
  return words;
}

const titles: Record<string, string> = {
  releaseRef: "Camunda release",
  presetRef: "Preset",
  platformConfigRef: "Platform config",
  deletionPolicy: "Deletion policy",
  suspend: "Suspend cluster",
  "attachments.backupSchedule": "Scheduled backups",
  "attachments.optimize": "Optimize",
  "attachments.backupSchedule.schedule": "Backup schedule (UTC)",
  "attachments.backupSchedule.retained.completed": "Completed backups to keep",
  "attachments.backupSchedule.retained.failed": "Failed backups to keep",
};
function labelOf(key: string) {
  if (titles[key]) return titles[key];
  const [root, name, ...rest] = key.split(".");
  if (root === "plugins")
    return (
      ["Secondary storage", "Access", "Backup storage"][Number(name)] +
      " · " +
      rest.at(-1)
    );
  if (root === "attachments") return "Optimize · " + fieldTitle(rest.join("."));
  const group = components.find((c) => c === name);
  if (!group) return "Cluster · " + fieldTitle([name, ...rest].join("."));
  const field = rest.join(".");
  if (field === "mode") return labels[group] + " mode";
  if (field === "replicas")
    return (group === "zeebe" ? "Broker" : labels[group]) + " replicas";
  const resources: Record<string, string> = {
    "resources.requests.cpu": "CPU request",
    "resources.requests.memory": "Memory request",
    "resources.limits.cpu": "CPU limit",
    "resources.limits.memory": "Memory limit",
  };
  return labels[group] + " · " + (resources[field] ?? fieldTitle(field));
}
export function changesOf(session: Draft, draft: Config) {
  function display(config: Config, key: string, steps: Step[]): unknown {
    if (key === "attachments.backupSchedule.schedule")
      return scheduleLabel(config);
    if (key === "deletionPolicy") return policyLabel(config);
    if (key === "releaseRef") return versionOf(config);
    if (key === "suspend") return config.suspend ? "Yes" : "No";
    if (key === "platformConfigRef")
      return config.platformConfigRef ?? "Environment default";
    const process = processes.find((p) => key === "cluster." + p + ".mode");
    if (process) return mode(config, process);
    return valueAt({ spec: config }, steps);
  }
  function side(config: Config, key: string, steps: Step[]) {
    const value = display(config, key, steps);
    if (value !== undefined) return { value, preset: false };
    const inherited = valueAt(
      { spec: { cluster: presetOf(config.presetRef) } },
      steps,
    );
    return { value: inherited, preset: inherited !== undefined };
  }
  return [...session.pending.values()].map(({ path, steps }) => {
    const key = path.slice(5);
    return {
      key,
      steps,
      label: labelOf(key.replace(/\[(\d+)\]/g, ".$1")),
      before: side(session.claim.spec, key, steps),
      after: side(draft, key, steps),
    };
  });
}
export type Changes = ReturnType<typeof changesOf>;
export const pluginValues = (config: Config) =>
  config.plugins!.map(({ parameters, section }) =>
    String(
      valueAt(parameters, [{ field: section === "access" ? "host" : "name" }]),
    ),
  );
