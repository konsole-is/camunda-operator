import type { Config, Draft } from "./settings-data";
import { CircleAlert, Database, TriangleAlert } from "lucide-react";

export const environments = ["Production", "Staging", "Development"] as const;
export type Environment = (typeof environments)[number];

export type Cluster = {
  name: string;
  namespace: string;
  environment: Environment;
  version: string;
  config?: Config;
  draft?: Draft;
  cpu: number;
  memory: number;
  issue?: "broker" | "backup" | "memory";
};

export const clusters: Cluster[] = [
  {
    name: "orders",
    namespace: "team-orders",
    environment: "Production",
    version: "8.9.23",
    cpu: 38,
    memory: 68,
  },
  {
    name: "returns",
    namespace: "team-orders",
    environment: "Production",
    version: "8.9.23",
    cpu: 52,
    memory: 71,
    issue: "broker",
  },
  {
    name: "billing",
    namespace: "team-billing",
    environment: "Production",
    version: "8.9.23",
    cpu: 29,
    memory: 51,
    issue: "backup",
  },
  {
    name: "payments",
    namespace: "team-payments",
    environment: "Production",
    version: "8.9.23",
    cpu: 46,
    memory: 63,
  },
  {
    name: "checkout",
    namespace: "team-store",
    environment: "Staging",
    version: "8.9.24",
    cpu: 62,
    memory: 82,
    issue: "memory",
  },
  {
    name: "reporting",
    namespace: "team-data",
    environment: "Staging",
    version: "8.9.24",
    cpu: 27,
    memory: 54,
  },
  {
    name: "fulfillment",
    namespace: "team-store",
    environment: "Development",
    version: "8.9.24",
    cpu: 19,
    memory: 43,
  },
  {
    name: "sandbox",
    namespace: "team-platform",
    environment: "Development",
    version: "8.9.24",
    cpu: 13,
    memory: 38,
  },
];

export const busyFleet: Cluster[] = [
  ...clusters,
  ...[
    "refunds",
    "invoicing",
    "inventory",
    "delivery",
    "insights",
    "portal",
  ].map((name, i) => ({
    ...clusters[[2, 4, 1, 2, 4, 2][i]],
    name,
    namespace: "team-" + name,
  })),
];

export const issues = {
  broker: {
    icon: CircleAlert,
    title: "Broker not ready",
    age: "12 min",
    color: "text-bad",
  },
  backup: {
    icon: Database,
    title: "Backup failed",
    detail: "The snapshot repository is read-only.",
    age: "2 hr",
    color: "text-bad",
  },
  memory: {
    icon: TriangleAlert,
    title: "High memory usage",
    detail: "A broker uses 86% of its memory limit.",
    age: "24 min",
    color: "text-warn",
  },
};

export function issueOf(cluster: Cluster) {
  if (!cluster.issue) return;
  if (cluster.issue !== "broker") return issues[cluster.issue];
  const count = cluster.config?.cluster?.zeebe?.replicas ?? 3;
  return {
    ...issues.broker,
    detail: `Only ${count - 1} of ${count} brokers are ready.`,
  };
}

export const clusterTabs = [
  "Overview",
  "Backups",
  "Endpoints",
  "Claim",
  "Settings",
] as const;
export type ClusterTab = (typeof clusterTabs)[number];
export const clusterPages = [
  ...clusterTabs,
  "Topology",
  "Component",
  "Component settings",
  "Claim diff",
  "Review changes",
] as const;
export type ClusterPageName = (typeof clusterPages)[number];
export const views = [
  "Fleet overview",
  "Management planes",
  "Management plane",
  "Needs attention",
  "New cluster",
  ...clusterPages,
] as const;
export type View = (typeof views)[number];

export const isReady = (cluster: Cluster) =>
  !cluster.config?.suspend && cluster.issue !== "broker";

export type OpenCluster = (cluster: Cluster, view?: ClusterPageName) => void;
