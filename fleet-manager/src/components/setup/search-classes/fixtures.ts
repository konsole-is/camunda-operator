import type { ECKSettings } from "@/generated/crds/ecksettings";
import type { SearchServer } from "@/generated/crds/searchserver";
import type { SearchServerClass } from "@/generated/crds/searchserverclass";
import type { ClassSources } from "@/lib/serverclass/kinds";
import type { SettingsRead } from "@/lib/serverclass/settings-object";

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

/** MANAGED_SEARCH_REF is the settings reference of the class managed-search of searchClassFixtures. */
export const MANAGED_SEARCH_REF = {
  group: "example.com",
  kind: "ManagedSearchSettings",
  name: "production",
};

const classes: SearchServerClass[] = [
  {
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServerClass",
    metadata: { name: "eck", generation: 1 },
    spec: {
      controller: "camunda.io/eck",
      parametersRef: {
        group: "providers.camunda.io",
        kind: "ECKSettings",
        name: "default",
      },
    },
    status: {
      observedGeneration: 1,
      conditions: [condition("Accepted", "True", "Accepted")],
    },
  },
  {
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServerClass",
    metadata: { name: "eck-large", generation: 1 },
    spec: {
      controller: "camunda.io/eck",
      parametersRef: {
        group: "providers.camunda.io",
        kind: "ECKSettings",
        name: "large",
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
    kind: "SearchServerClass",
    metadata: { name: "managed-search", generation: 1 },
    spec: {
      controller: "example.com/managed-search",
      parametersRef: MANAGED_SEARCH_REF,
      sizes: [
        {
          name: "medium",
          description: "Two vCPUs",
          size: { instanceClass: "search.m5.large" },
        },
      ],
    },
  },
];

const servers: SearchServer[] = [
  {
    apiVersion: "core.camunda.io/v1",
    kind: "SearchServer",
    metadata: { namespace: "team-a", name: "orders-search" },
    spec: {
      class: "eck",
      engine: "elasticsearch",
      searchConfig: "orders-search",
    },
    status: {
      conditions: [
        condition(
          "Ready",
          "False",
          "SizeFormMissing",
          "the class eck reads size.resources, and the server sets none",
        ),
      ],
    },
  },
];

const settings: ECKSettings[] = [
  {
    apiVersion: "providers.camunda.io/v1",
    kind: "ECKSettings",
    metadata: { name: "default" },
    spec: {},
  },
];

/** fullECKSettingsSpec is a spec of ECKSettings that sets every field. */
export const fullECKSettingsSpec: ECKSettings["spec"] = {
  storageClassName: "fast-ssd",
  scheduling: {
    tolerations: [
      {
        key: "dedicated",
        operator: "Equal",
        value: "search",
        effect: "NoSchedule",
      },
    ],
    nodeAffinity: {
      requiredDuringSchedulingIgnoredDuringExecution: {
        nodeSelectorTerms: [
          {
            matchExpressions: [
              { key: "pool", operator: "In", values: ["search"] },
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
  podLabels: { team: "search" },
  podAnnotations: { "example.com/owner": "search-platform" },
  monitoring: {
    serviceMonitor: { enabled: true, labels: { release: "prometheus" } },
    exporter: {
      image:
        "mirror.example.com/prometheuscommunity/elasticsearch-exporter:v1.9.0",
      resources: { requests: { cpu: "50m", memory: "64Mi" } },
    },
  },
  extraEnv: [{ name: "ES_JAVA_OPTS", value: "-Xms2g -Xmx2g" }],
  extraEnvFrom: [{ configMapRef: { name: "search-env" } }],
  secureSettings: [
    {
      secretName: "s3-credentials",
      entries: [
        { key: "access-key", path: "s3.client.default.access_key" },
        { key: "secret-key", path: "s3.client.default.secret_key" },
      ],
    },
  ],
  persistentVolumeClaimRetentionPolicy: { whenDeleted: "Retain" },
};

/**
 * searchClassFixtures returns the lists of the search class pages: the
 * accepted class eck with its server, a refused class whose settings do not
 * exist, and a class that no controller serves.
 */
export function searchClassFixtures(): ClassSources<"search"> {
  return {
    classes: structuredClone(classes),
    servers: structuredClone(servers),
    settings: structuredClone(settings),
  };
}

/** managedSearchRead is a read of the settings of managed-search that holds the object. */
export const managedSearchRead: SettingsRead = {
  ref: MANAGED_SEARCH_REF,
  state: "read",
  yaml: [
    "apiVersion: example.com/v1",
    "kind: ManagedSearchSettings",
    "metadata:",
    "  name: production",
    "spec:",
    "  region: eu-west-1",
    "",
  ].join("\n"),
  readAt: "2026-11-30T09:30:00Z",
};
