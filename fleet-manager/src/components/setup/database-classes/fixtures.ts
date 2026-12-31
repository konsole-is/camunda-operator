import type { CloudNativePGSettings } from "@/generated/crds/cloudnativepgsettings";
import type { DatabaseServer } from "@/generated/crds/databaseserver";
import type { DatabaseServerClass } from "@/generated/crds/databaseserverclass";
import type { SettingsRead } from "@/lib/serverclass/settings-object";
import type { ClassSources } from "@/lib/serverclass/kinds";

const condition = (
  type: string,
  status: "True" | "False",
  reason: string,
  message = "",
) => ({
  type,
  status,
  reason,
  message,
  observedGeneration: 1,
  lastTransitionTime: "2026-11-30T09:00:00Z",
});

/** MANAGED_REF is the settings reference of the class managed-postgres of classFixtures. */
export const MANAGED_REF = {
  group: "example.com",
  kind: "ManagedPostgresSettings",
  name: "production",
};

const classes: DatabaseServerClass[] = [
  {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "cloudnative-pg", generation: 1 },
    spec: {
      controller: "camunda.io/cloudnative-pg",
      parametersRef: {
        group: "providers.camunda.io",
        kind: "CloudNativePGSettings",
        name: "default",
      },
      sizes: [
        {
          name: "small",
          description: "For development",
          size: {
            resources: {
              requests: { cpu: "250m", memory: "512Mi" },
              limits: { cpu: "1", memory: "1Gi" },
            },
          },
        },
        {
          name: "medium",
          description: "For a production cluster",
          size: {
            resources: {
              requests: { cpu: "1", memory: "2Gi" },
              limits: { cpu: "2", memory: "4Gi" },
            },
          },
        },
      ],
    },
    status: {
      observedGeneration: 1,
      conditions: [condition("Accepted", "True", "Accepted")],
    },
  },
  {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "cloudnative-pg-large", generation: 1 },
    spec: {
      controller: "camunda.io/cloudnative-pg",
      parametersRef: {
        group: "providers.camunda.io",
        kind: "CloudNativePGSettings",
        name: "default",
      },
      sizes: [
        {
          name: "large",
          size: {
            resources: {
              requests: { memory: "8Gi" },
              limits: { memory: "4Gi" },
            },
          },
        },
      ],
    },
    status: {
      observedGeneration: 1,
      conditions: [
        condition(
          "Accepted",
          "False",
          "InvalidSizes",
          'Size offer "large": the memory limit 4Gi is less than the memory request 8Gi.',
        ),
      ],
    },
  },
  {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServerClass",
    metadata: { name: "managed-postgres", generation: 1 },
    spec: {
      controller: "example.com/managed-postgres",
      parametersRef: MANAGED_REF,
      sizes: [
        {
          name: "medium",
          description: "Two vCPUs",
          size: { instanceClass: "db.t4g.medium" },
        },
      ],
    },
  },
];

const servers: DatabaseServer[] = [
  {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServer",
    metadata: { namespace: "team-a", name: "orders-db" },
    spec: { class: "cloudnative-pg", databaseServerConfig: "orders-db" },
    status: {
      version: "17",
      conditions: [condition("Ready", "True", "Healthy")],
    },
  },
  {
    apiVersion: "core.camunda.io/v1",
    kind: "DatabaseServer",
    metadata: { namespace: "team-b", name: "billing-db" },
    spec: { class: "cloudnative-pg", databaseServerConfig: "billing-db" },
    status: {
      conditions: [
        condition(
          "Ready",
          "False",
          "SizeFormMissing",
          "the class cloudnative-pg reads size.resources, and the server sets none",
        ),
      ],
    },
  },
];

const settings: CloudNativePGSettings[] = [
  {
    apiVersion: "providers.camunda.io/v1",
    kind: "CloudNativePGSettings",
    metadata: { name: "default" },
    spec: {
      imageRepository: "ghcr.io/cloudnative-pg/postgresql",
      archive: { baseBackupSchedule: "0 0 2 * * *" },
    },
  },
];

/** fullSettingsSpec is a spec of CloudNativePGSettings that sets every field. */
export const fullSettingsSpec: CloudNativePGSettings["spec"] = {
  imageRepository: "mirror.example.com/cloudnative-pg/postgresql",
  storageClassName: "fast-ssd",
  walStorageSize: "10Gi",
  scheduling: {
    tolerations: [
      {
        key: "dedicated",
        operator: "Equal",
        value: "db",
        effect: "NoSchedule",
      },
    ],
    nodeAffinity: {
      requiredDuringSchedulingIgnoredDuringExecution: {
        nodeSelectorTerms: [
          {
            matchExpressions: [
              { key: "pool", operator: "In", values: ["databases"] },
            ],
          },
        ],
      },
    },
    podAntiAffinity: {
      requiredDuringSchedulingIgnoredDuringExecution: [
        { topologyKey: "kubernetes.io/hostname" },
      ],
    },
    topologySpreadConstraints: [
      {
        maxSkew: 1,
        topologyKey: "topology.kubernetes.io/zone",
        whenUnsatisfiable: "ScheduleAnyway",
      },
    ],
  },
  podLabels: { team: "data" },
  podAnnotations: { "example.com/owner": "data-platform" },
  monitoring: {
    podMonitor: {
      enabled: true,
      labels: { release: "prometheus" },
      interval: "30s",
    },
  },
  archive: { baseBackupSchedule: "0 30 1 * * *" },
  parameters: {
    max_connections: "200",
    "pg_stat_statements.max": "10000",
    work_mem: "16MB",
  },
};

/** classFixtures returns the lists of the class pages: an accepted class, a refused class, and a class that no controller serves. */
export function classFixtures(): ClassSources<"database"> {
  return {
    classes: structuredClone(classes),
    servers: structuredClone(servers),
    settings: structuredClone(settings),
  };
}

/** managedRead is a read of the settings of managed-postgres that holds the object. */
export const managedRead: SettingsRead = {
  ref: MANAGED_REF,
  state: "read",
  yaml: [
    "apiVersion: example.com/v1",
    "kind: ManagedPostgresSettings",
    "metadata:",
    "  name: production",
    "spec:",
    "  region: eu-west-1",
    "  backupRetentionDays: 7",
    "",
  ].join("\n"),
  readAt: "2026-11-30T09:30:00Z",
};
