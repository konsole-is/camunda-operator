import { CLAIM_LABEL, ENVIRONMENT_LABEL } from "@/lib/labels";
import type { ManagementData } from "./model";

export function managementFixtures(names = ["east"]): ManagementData {
  const versions = { identity: "8.10.7", hub: "8.10.9", keycloak: "26.6.4" };
  const claimKind = "CamundaManagementClusterClaim";
  const apiVersion = "core.camunda.io/v1";
  const fleet = "fleet.camunda.io/v1alpha1";
  const metadata = (name: string) => ({
    name,
    namespace: "prod",
    resourceVersion: "2",
    generation: 1,
    uid: name,
  });
  const apps = { identityProvider: { keycloak: {} }, identity: {}, hub: {} };
  return {
    releases: ["stable", "next"].map((name) => ({
      apiVersion,
      kind: "CamundaManagementRelease",
      metadata: { name, uid: name, resourceVersion: "1" },
      spec: {
        identity: { version: name === "stable" ? "8.10.7" : "8.10.8" },
        hub: { version: "8.10.9" },
        keycloak: { version: "26.6.4" },
        databaseServer: { version: "17" },
      },
    })),
    environments: [
      {
        apiVersion: fleet,
        kind: "Environment",
        metadata: { name: "live" },
        spec: {
          managementReleases: {
            allowed: ["stable", "next"],
            default: "stable",
          },
        },
      },
    ],
    namespaces: [
      {
        kind: "Namespace",
        apiVersion: "v1",
        metadata: { name: "prod", labels: { [ENVIRONMENT_LABEL]: "live" } },
      },
    ],
    planes: names.map((name) => ({
      apiVersion,
      kind: "CamundaManagementCluster",
      metadata: {
        ...metadata(name),
        uid: "plane-" + name,
        labels: { [CLAIM_LABEL]: name },
        ownerReferences: [
          {
            controller: true,
            apiVersion: fleet,
            kind: claimKind,
            uid: name,
            name,
          },
        ],
      },
      spec: { ...apps, releaseRef: "stable" },
      status: {
        observedGeneration: 1,
        versions: { ...versions },
        hub: { migration: "Completed" },
        conditions: [
          {
            type: "Ready",
            observedGeneration: 1,
            status: "True",
            reason: "Healthy",
          },
        ],
      },
    })),
    claims: names.map((name) => ({
      apiVersion: fleet,
      kind: claimKind,
      metadata: {
        ...metadata(name),
        labels: { team: "ops" },
        annotations: { "example.org/change": "retained" },
      },
      status: {
        observedGeneration: 1,
        conditions: [
          { type: "Ready", status: "True", reason: "Healthy" },
          { type: "RequestsReady", status: "True", reason: "Healthy" },
        ],
      },
      spec: {
        releaseRef: "stable",
        environments: ["test"],
        management: apps,
        plugins: [
          {
            section: "management-database",
            registration: "management-database-server",
          },
        ],
      },
    })),
    sections: [
      {
        apiVersion: "plugins.camunda.io/v1alpha1",
        kind: "PluginSection",
        metadata: { name: "management-database" },
        spec: { slot: "managementDatabases", appliesTo: [claimKind] },
      },
    ],
    requests: names.map((name) => ({
      apiVersion: "plugins.camunda.io/v1alpha1",
      kind: "PluginRequest",
      metadata: metadata(name + "-management-database"),
      spec: {
        claimRef: { name, kind: claimKind },
        registration: "management-database-server",
        section: "management-database",
        parameters: { releaseRef: "stable" },
      },
      status: {
        observedGeneration: 1,
        resources: [{ kind: "DatabaseServer", name: name + "-db" }],
        conditions: [{ type: "Ready", observedGeneration: 1, status: "True" }],
      },
    })),
    databaseServers: names.map((name) => ({
      apiVersion,
      kind: "DatabaseServer",
      metadata: metadata(name + "-db"),
      spec: { managementReleaseRef: "stable" },
      status: {
        observedGeneration: 1,
        version: "17",
        conditions: [{ type: "Ready", observedGeneration: 1, status: "True" }],
      },
    })),
  } as unknown as ManagementData;
}
