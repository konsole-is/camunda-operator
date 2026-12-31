import type { Snapshot } from "@/lib/k8s/snapshot";
import type { SourceReads } from "@/lib/k8s/unread";
import type { Change, Preview, WriteResult } from "@/lib/write/types";

export const USAGE_KINDS = {
  planes: "CamundaManagementCluster",
  claims: "CamundaManagementClusterClaim",
  databaseServers: "DatabaseServer",
  namespaces: "Namespace",
  environments: "Environment",
} as const;

export const SOURCE_KINDS = {
  ...USAGE_KINDS,
  releases: "CamundaManagementRelease",
  requests: "PluginRequest",
  sections: "PluginSection",
} as const;

export type ManagementSnapshot = Snapshot<typeof SOURCE_KINDS>;
export type ManagementData = Omit<ManagementSnapshot, "readErrors"> &
  SourceReads;
export type Release = ManagementData["releases"][number];
export type Plane = ManagementData["planes"][number];
export type Claim = ManagementData["claims"][number];

export type ManagementActions = {
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
  previewMove: (change: Change) => Promise<Preview>;
  applyMove: (change: Change) => Promise<WriteResult>;
};

export const LIST_HREF = "/setup/management-releases";
export const hrefOf = (name: string) =>
  `${LIST_HREF}/${encodeURIComponent(name)}`;

export const APP_LABELS = {
  identity: "Identity",
  keycloak: "Keycloak",
  console: "Console",
  webModeler: "Web Modeler",
  hub: "Hub",
} as const;
export type App = keyof typeof APP_LABELS;
export const APPS = Object.keys(APP_LABELS) as App[];
