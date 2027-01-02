import {
  Boxes,
  AppWindow,
  Database,
  Globe,
  HardDrive,
  Network,
  Server,
  type LucideIcon,
} from "lucide-react";
import { type Cluster, isReady } from "./fixtures";

import type { Process } from "../cluster/topology";
import { configOf, workloads, replicasOf, pluginValues } from "./settings-data";

export type Pod = {
  id: string;
  name: string;
  node: string;
  ready: boolean;
  restarts: number;
  cpu: number;
  memory: number;
};

export type Part = {
  name: string;
  component?: Process;
  icon: LucideIcon;
  color: string;
  kind: string;
  pods: Pod[];
  apps?: string[];
  facts?: [string, string][];
};

export const ready = (part: Part) => part.pods.every((pod) => pod.ready);
export const warning = (part: Part) =>
  part.pods.some((pod) => pod.memory >= 75);
export const podCount = (part: Part) =>
  part.pods.filter((p) => p.ready).length + " / " + part.pods.length;

export function partsOf(c: Cluster) {
  function pod(
    id: string,
    node: number,
    cpu: number,
    memory: number,
    healthy = true,
  ): Pod {
    return {
      id,
      name: c.name + "-" + id,
      node: "pool-a-" + node,
      ready: healthy,
      restarts: healthy ? 0 : 4,
      cpu,
      memory,
    };
  }

  const config = configOf(c);
  const layout = workloads(config);
  const embedded = (host: string) =>
    layout.find((w) => w.process === host)?.embedded.map((e) => e.label);
  const brokers: Part = {
    component: "zeebe",
    apps: embedded("zeebe"),
    name: "Brokers",
    icon: Server,
    color: "text-[var(--violet)]",
    kind: "StatefulSet",
    pods: [
      pod("zeebe-0", 1, c.cpu, c.memory - 10),
      pod("zeebe-1", 2, c.cpu + 6, c.memory + (c.issue === "memory" ? 4 : 1)),
      pod("zeebe-2", 3, c.cpu - 7, c.memory - 6, isReady(c)),
    ],
  };
  const replicas = (name: string, n: number) =>
    Array.from({ length: n }, (_, i) =>
      pod(
        name + "-" + String.fromCharCode(97 + i),
        (i % 3) + 1,
        20 + i * 3,
        40 + i * 3,
      ),
    );
  const gateway: Part = {
    name: "Gateway",
    component: "gateway",
    icon: Network,
    color: "text-info",
    kind: "Deployment",
    pods: replicas("gateway-7d9f", replicasOf(config, "gateway")),
    apps: embedded("gateway"),
  };
  const connectors: Part | undefined = layout.some(
    (w) => w.process === "connectors",
  )
    ? {
        name: "Connectors",
        component: "connectors",
        icon: Boxes,
        color: "text-info",
        kind: "Deployment",
        pods: replicas("connectors-4a1e", replicasOf(config, "connectors")),
      }
    : undefined;
  const brokerCount = replicasOf(config, "zeebe");
  brokers.pods = brokers.pods.slice(0, brokerCount);
  for (let i = 3; i < brokerCount; i++)
    brokers.pods.push(pod("zeebe-" + i, i + 1, 36, 49));
  const apps: Part[] = layout
    .filter((w) => ["operate", "tasklist", "admin"].includes(w.process))
    .map((w) => ({
      name: w.label,
      component: w.process,
      icon: AppWindow,
      color: "text-info",
      kind: w.workload,
      pods: replicas(w.process + "-7a8b", replicasOf(config, w.process)),
    }));
  const standaloneGateway = layout.some((w) => w.process === "gateway");
  const services = standaloneGateway ? [gateway, ...apps] : apps;
  const [search, ingress, bucket] = pluginValues(config);
  const access: Part = {
    name: "Access",
    icon: Globe,
    color: "text-info",
    kind: "Gateway access",
    pods: [],
    facts: [
      ["Host", ingress],
      ["Service", c.name + (standaloneGateway ? "-gateway" : "-zeebe")],
      ["Request", c.name + "-access"],
    ],
  };
  const storage: Part = {
    name: "Secondary storage",
    icon: Database,
    color: "text-[var(--violet)]",
    kind: "Elasticsearch",
    pods: [],
    facts: [
      ["SearchConfig", search],
      ["Snapshot repository", "camunda-backups"],
      ["Request", c.name + "-secondary-storage"],
    ],
  };
  const backup: Part = {
    name: "Backup storage",
    icon: HardDrive,
    color: "text-[var(--violet)]",
    kind: "S3 bucket",
    pods: [],
    facts: [
      ["Bucket", bucket],
      ["Base path", c.name],
      ["Region", "eu-west-1"],
      ["Last backup", c.issue === "backup" ? "Failed" : "Completed"],
    ],
  };
  const all = [
    brokers,
    ...services,
    ...(connectors ? [connectors] : []),
    access,
    storage,
    backup,
  ];
  const optimize = config.attachments?.optimize ? "Enabled" : "Not enabled";
  if (config.suspend) {
    for (const part of all) part.pods = [];
  }
  return {
    brokers,
    services,
    connectors,
    access,
    storage,
    backup,
    optimize,
    all,
  };
}

export type Parts = ReturnType<typeof partsOf>;
export const podsOf = (parts: Parts) => parts.all.flatMap((p) => p.pods);
export type Inspect = (part: Part, pod?: Pod, app?: string) => void;
